package http_server

import (
	"fmt"
	"testing"

	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/dto"
)

func TestMailFlagsAndPreview(t *testing.T) {
	m := newTestMailbox(t, 3)
	tag := dto.SearchTag{Status: -1, Unread: true, OldestFirst: true}
	check := func(expected string) {
		t.Helper()
		ids, _ := m.ids(t, tag, 1, 10)
		if fmt.Sprint(ids) != expected {
			t.Fatalf("got %v, expected %s, filter %+v", ids, expected, tag)
		}
	}
	m.post(t, "email/detail", map[string]any{"id": 1, "preview": true})
	check("[1 2 3]")
	m.post(t, "email/detail", map[string]any{"id": 1})
	check("[2 3]")
	m.post(t, "email/star", map[string]any{"ids": []int{1, 3}, "starred": true})
	tag.Starred = true
	check("[3]")
	m.post(t, "email/read", map[string]any{"ids": []int{1}, "unread": true})
	check("[1 3]")
	m.post(t, "email/read", map[string]any{"ids": []int{1, 3}})
	check("[]")
	tag.Unread = false
	check("[1 3]")
	data := m.post(t, "email/counts", nil).([]any)
	if len(data) != 1 || data[0].(map[string]any)["total"] != float64(1) {
		t.Fatalf("counts %v", data)
	}
	admin := m.login(t, "admin", "initial-password")
	m.call(t, admin, "/api/email/star", map[string]any{"ids": []int{1, 3}, "starred": false})
	check("[1 3]")
	m.post(t, "email/del", map[string]any{"ids": []int{3}})
	check("[1]")
}

func TestMailDraftLifecycle(t *testing.T) {
	old := config.Instance
	config.Instance = &config.Config{DbType: config.DBTypeSQLite, Domain: "example.test", Domains: []string{"example.test"}}
	t.Cleanup(func() { config.Instance = old })
	m := newTestMailbox(t, 1)
	payload := map[string]any{
		"from":    map[string]string{"email": "member@example.test"},
		"to":      []map[string]string{{"email": "tester@example.org"}},
		"subject": "original", "text": "draft body", "html": "<p>draft</p>",
		"attrs": []map[string]string{{"name": "note.txt", "data": "data:text/plain;base64,YWJj"}},
	}
	id := int(m.post(t, "email/draft", payload).(float64))
	payload["id"] = id
	payload["subject"] = "updated"
	if int(m.post(t, "email/draft", payload).(float64)) != id {
		t.Fatal("ID changed")
	}
	tag := dto.SearchTag{Status: 4, HasAttachments: true}
	ids, _ := m.ids(t, tag, 1, 15)
	if len(ids) != 1 || ids[0] != id {
		t.Fatalf("draft IDs %v", ids)
	}
	info := m.post(t, "email/detail", map[string]any{"id": id}).(map[string]any)
	if info["subject"] != "updated" || info["attachments"].([]any)[0].(map[string]any)["Size"] != float64(3) {
		t.Fatalf("draft detail %+v", info)
	}
	if r := m.call(t, m.login(t, "admin", "initial-password"), "/api/email/draft", payload); r.ErrorNo == 0 {
		t.Fatal("foreign update accepted")
	}
	payload["id"] = 1
	if r := m.call(t, m.client, "/api/email/draft", payload); r.ErrorNo == 0 {
		t.Fatal("normal message overwritten")
	}
	sent, _ := m.ids(t, dto.SearchTag{Type: 1, Status: -1}, 1, 15)
	if len(sent) != 0 {
		t.Fatalf("draft was queued for delivery: %v", sent)
	}
}
