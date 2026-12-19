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
	"testing"
)

func Test_action_Retr(t *testing.T) {
	config.Init()
	config.Instance.DbType = config.DBTypeSQLite
	config.Instance.DbDSN = config.ROOT_PATH + "./config/pmail_temp.db"
	db.Init("")

	a := action{}
	session := &gopop.Session{
		Ctx: &context.Context{
			UserID: 1,
		},
	}
	got, got1, err := a.Retr(session, 301)

	_, _, _ = got, got1, err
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

func TestPOP3MultiDomainAuth(t *testing.T) {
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
