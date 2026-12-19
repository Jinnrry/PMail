package smtp_server

import (
	"bytes"
	"net/mail"
	"strings"
	"testing"

	"github.com/Jinnrry/pmail/consts"
	"github.com/Jinnrry/pmail/dto/parsemail"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/utils/context"
)

func TestSMTPThreadHeadersRoundTrip(t *testing.T) {
	engine, _ := newAuditTestEngine(t)
	if _, err := engine.Insert(&models.User{Account: "recipient", Name: "Recipient"}); err != nil {
		t.Fatal(err)
	}
	const raw = "From: sender@example.net\r\nTo: recipient@example.com\r\n" +
		"Message-ID: <child@example.net>\r\n" +
		"In-Reply-To: <parent@example.net>\r\n" +
		"References: <root@example.net> (original)\r\n\t<parent@example.net>\r\n\r\nhello"
	to := []string{"recipient@example.com"}
	for _, typ := range []int{int(consts.EmailTypeReceive), int(consts.EmailTypeSend)} {
		email := parsemail.NewEmailFromReader(to, strings.NewReader(raw), len(raw))
		_, saved, err := saveEmail(&context.Context{}, len(raw), email, 1, typ, to, true, true)
		if err != nil || saved == nil {
			t.Fatalf("saveEmail type=%d: saved=%v err=%v", typ, saved, err)
		}
		var stored models.Email
		if found, err := engine.ID(saved.Id).Get(&stored); err != nil || !found {
			t.Fatalf("read email: found=%v err=%v", found, err)
		}
		rebuilt := parsemail.NewEmailFromModel(stored).BuildBytes(nil, false)
		msg, err := mail.ReadMessage(bytes.NewReader(rebuilt))
		if err != nil {
			t.Fatal(err)
		}
		if msg.Header.Get("Message-ID") != "<child@example.net>" ||
			msg.Header.Get("In-Reply-To") != "<parent@example.net>" ||
			msg.Header.Get("References") != "<root@example.net> <parent@example.net>" {
			t.Fatalf("type=%d: unexpected thread headers: %v", typ, msg.Header)
		}
	}
}
