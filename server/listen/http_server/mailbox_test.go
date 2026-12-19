package http_server

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Jinnrry/pmail/consts"
	"github.com/Jinnrry/pmail/dto"
	"github.com/Jinnrry/pmail/dto/parsemail"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/services/rule"
	"github.com/Jinnrry/pmail/utils/context"
)

type testMailbox struct {
	*authFixture
	client *http.Client
}

func newTestMailbox(t *testing.T, n int) *testMailbox {
	t.Helper()
	f := newAuthFixture(t)
	f.db.SetMaxOpenConns(1)
	if err := f.db.Sync2(&models.Email{}, &models.UserEmail{}, &models.Group{}, &models.Rule{}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= n; i++ {
		msg := models.Email{Subject: fmt.Sprintf("Message %02d", i), FromAddress: "team@example.org"}
		if _, err := f.db.Insert(&msg); err != nil {
			t.Fatal(err)
		}
		if _, err := f.db.Insert(&models.UserEmail{UserID: f.member.ID, EmailID: msg.Id}); err != nil {
			t.Fatal(err)
		}
	}
	return &testMailbox{f, f.login(t, "member", "initial-password")}
}

func (m *testMailbox) post(t *testing.T, path string, body any) any {
	t.Helper()
	r := m.call(t, m.client, "/api/"+path, body)
	if r.ErrorNo != 0 {
		t.Fatalf("%s failed: %+v", path, r)
	}
	return r.Data
}

func (m *testMailbox) ids(t *testing.T, tag dto.SearchTag, page, size int) ([]int, int) {
	t.Helper()
	args := map[string]any{"tag": tag.ToString(), "current_page": page}
	if size > 0 {
		args["page_size"] = size
	}
	data := m.post(t, "email/list", args).(map[string]any)
	rows, _ := data["list"].([]any)
	var ids []int
	for _, row := range rows {
		ids = append(ids, int(row.(map[string]any)["id"].(float64)))
	}
	return ids, int(data["total_page"].(float64))
}

func TestEmailListDefaultPageSize(t *testing.T) {
	m := newTestMailbox(t, 33)
	tag := dto.SearchTag{Status: -1, Type: 0}
	explicit, pages := m.ids(t, tag, 2, 15)
	if pages != 3 || len(explicit) != 15 || explicit[0] != 18 {
		t.Fatalf("control: page 2 = %v total pages %d", explicit, pages)
	}
	implicit, _ := m.ids(t, tag, 2, 0)
	if len(implicit) != len(explicit) || implicit[0] != explicit[0] {
		t.Errorf("page 2 without page_size = %v, want %v", implicit, explicit)
	}
}

func TestEmailListMoveToFolder(t *testing.T) {
	for _, src := range []struct {
		name   string
		code   int
		status int8
	}{{"inbox", 0, 0}, {"trash", models.Deleted, consts.EmailStatusDel}, {"junk", models.Junk, consts.EmailStatusJunk}} {
		t.Run(src.name, func(t *testing.T) {
			m := newTestMailbox(t, 1)
			dest := int(m.post(t, "group/add", map[string]any{"name": "Archive", "parent_id": 0}).(float64))
			move := func(id int) { m.post(t, "email/move", map[string]any{"ids": []int{1}, "group_id": id}) }
			if src.code != 0 {
				move(src.code)
				before, _ := m.ids(t, dto.SearchTag{Status: src.status, Type: -1}, 1, 15)
				if len(before) != 1 {
					t.Fatalf("could not prepare source folder %v", before)
				}
			}
			move(dest)
			found, _ := m.ids(t, dto.SearchTag{Status: -1, Type: -1, GroupId: dest}, 1, 15)
			if src.code != 0 {
				old, _ := m.ids(t, dto.SearchTag{Status: src.status, Type: -1}, 1, 15)
				if len(old) != 0 {
					t.Errorf("source folder still contains %v", old)
				}
			}
			if len(found) != 1 || found[0] != 1 {
				t.Errorf("move returned success but Archive contains %v, want [1]", found)
			}
		})
	}
}

func TestMovePreservesDeliveryStatus(t *testing.T) {
	m := newTestMailbox(t, 1)
	dest := m.post(t, "group/add", map[string]any{"name": "Archive"})
	if _, err := m.db.ID(1).Update(&models.UserEmail{Status: consts.EmailStatusDeliveryPending}); err != nil {
		t.Fatal(err)
	}
	m.post(t, "email/move", map[string]any{"ids": []int{1}, "group_id": dest})
	var link models.UserEmail
	if ok, err := m.db.ID(1).Get(&link); !ok || err != nil || link.Status != consts.EmailStatusDeliveryPending {
		t.Fatalf("unexpected delivery status after move: %+v, %v", link, err)
	}
}

func TestIncomingRulePriority(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second int
		wantFirst     bool
	}{
		{"higher priority created first", 100, 1, true},
		{"higher priority created last", 1, 100, false},
		{"equal priority", 10, 10, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestMailbox(t, 1)
			add := func(name string, priority int, action dto.RuleType, params string) {
				m.post(t, "rule/add", map[string]any{
					"name": name, "sort": priority, "action": action, "params": params,
					"rules": []map[string]string{{"field": "Subject", "type": "contains", "rule": "Message"}},
				})
			}
			first := int(m.post(t, "group/add", map[string]any{"name": "First"}).(float64))
			second := int(m.post(t, "group/add", map[string]any{"name": "Second"}).(float64))
			add("move first", tc.first, dto.MOVE, fmt.Sprint(first))
			add("move second", tc.second, dto.MOVE, fmt.Sprint(second))
			add("delete", 0, dto.DELETE, "")
			add("mark read", 0, dto.READ, "")

			ctx := &context.Context{UserID: m.member.ID}
			rule.ApplyRules(ctx, &parsemail.Email{Subject: "Message 01", MessageId: 1}, &m.member, nil)
			var link models.UserEmail
			if ok, err := m.db.Where("email_id=? AND user_id=?", 1, m.member.ID).Get(&link); !ok || err != nil {
				t.Fatal("missing user email", err)
			}
			want := second
			if tc.wantFirst {
				want = first
			}
			if link.GroupId != want || link.Status == consts.EmailStatusDel || link.IsRead != 1 {
				t.Errorf("expected read mail in folder %d, got %+v", want, link)
			}
		})
	}
}
