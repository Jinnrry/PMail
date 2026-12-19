package pop3_server

import (
	"bytes"
	"fmt"
	"github.com/Jinnrry/gopop"
	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/db"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/utils/context"
	"github.com/Jinnrry/pmail/utils/password"
	"github.com/emersion/go-message/mail"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestPOP3ThreadHeaders(t *testing.T) {
	setupPOP3TestDB(t)
	msg := models.Email{
		FromAddress: "sender@example.org",
		MsgID:       "child@example.org",
		InReplyTo:   "<parent@example.org>",
		References:  "<root@example.org> <parent@example.org>",
	}
	if _, err := db.Instance.Insert(&msg); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Instance.Insert(&models.UserEmail{UserID: 1, EmailID: msg.Id}); err != nil {
		t.Fatal(err)
	}

	a := action{}
	session := &gopop.Session{Ctx: &context.Context{UserID: 1}}
	retr, _, err := a.Retr(session, int64(msg.Id))
	if err != nil {
		t.Fatal(err)
	}
	top, err := a.Top(session, int64(msg.Id), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(top, "\r\n") || strings.Contains(top, "\r\n\r\n") {
		t.Fatal("TOP 0 should end at the header separator once gopop appends CRLF")
	}
	oneLine, err := a.Top(session, int64(msg.Id), 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, body, ok := strings.Cut(oneLine, "\r\n\r\n"); !ok || body == "" || strings.Contains(body, "\r\n") {
		t.Fatal("TOP 1 should include exactly one body line")
	}
	for cmd, raw := range map[string]string{"RETR": retr, "TOP": top} {
		r, err := mail.CreateReader(strings.NewReader(raw + "\r\n"))
		if err != nil {
			t.Fatalf("%s: %v", cmd, err)
		}
		if r.Header.Get("Message-ID") != "<"+msg.MsgID+">" ||
			r.Header.Get("In-Reply-To") != msg.InReplyTo || r.Header.Get("References") != msg.References {
			t.Fatalf("%s: unexpected thread headers: %s", cmd, raw)
		}
		r.Close()
	}
}

func Test_email(t *testing.T) {
	var b bytes.Buffer

	// Create our mail header
	var h mail.Header

	// Create a new mail writer
	mw, _ := mail.CreateWriter(&b, h)

	// Create a text part
	tw, _ := mw.CreateInline()

	var html mail.InlineHeader

	html.Header.Set("Content-Transfer-Encoding", "base64")
	w, _ := tw.CreatePart(html)

	io.WriteString(w, "=")

	w.Close()

	tw.Close()

	fmt.Printf("%s", b.String())

}

func setupPOP3TestDB(t *testing.T) {
	t.Helper()
	oldDB := db.Instance
	oldConfig := config.Instance
	t.Cleanup(func() {
		db.Instance = oldDB
		config.Instance = oldConfig
	})

	config.Instance = &config.Config{
		DbType:  config.DBTypeSQLite,
		DbDSN:   filepath.Join(t.TempDir(), "pop3.db"),
		Domain:  "domain-a.test",
		Domains: []string{"domain-a.test", "domain-b.test"},
	}
	if err := db.Init(""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Instance.Close() })
}

func TestPOP3MultiDomainAuth(t *testing.T) {
	setupPOP3TestDB(t)
	uA := models.User{Account: "same@domain-a.test", Name: "A", Password: password.Encode("pass-a")}
	uB := models.User{Account: "same@domain-b.test", Name: "B", Password: password.Encode("pass-b")}
	if _, err := db.Instance.Insert(&uA, &uB); err != nil {
		t.Fatal(err)
	}

	a := action{}

	// Unmanaged domain rejected
	sBad := &gopop.Session{}
	if err := a.User(sBad, "same@unknown.test"); err != nil {
		t.Fatal(err)
	}
	if err := a.Pass(sBad, "pass-a"); err == nil {
		t.Fatal("expected POP3 Pass with unmanaged domain to fail")
	}

	// Domain-A succeeds only with pass-a and binds to uA.ID
	sA := &gopop.Session{}
	if err := a.User(sA, "same@domain-a.test"); err != nil {
		t.Fatal(err)
	}
	if err := a.Pass(sA, "pass-b"); err == nil {
		t.Fatal("expected domain-a Pass with domain-b password to fail")
	}
	if err := a.Pass(sA, "pass-a"); err != nil {
		t.Fatalf("expected domain-a Pass to succeed, got %v", err)
	}
	if sA.Ctx.(*context.Context).UserID != uA.ID {
		t.Fatalf("POP3 UserID = %d, want %d", sA.Ctx.(*context.Context).UserID, uA.ID)
	}

	// APOP respects domain scope
	sApop := &gopop.Session{}
	if err := a.Apop(sApop, "same@domain-b.test", password.Md5Encode(uB.Password)); err != nil {
		t.Fatalf("expected APOP domain-b to succeed, got %v", err)
	}
	if sApop.Ctx.(*context.Context).UserID != uB.ID {
		t.Fatalf("APOP UserID = %d, want %d", sApop.Ctx.(*context.Context).UserID, uB.ID)
	}
}
