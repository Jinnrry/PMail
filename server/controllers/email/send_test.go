package email

import (
	"bytes"
	"encoding/json"
	stdmail "net/mail"
	"testing"

	"github.com/Jinnrry/pmail/dto/parsemail"
)

func TestApplyReplyHeaders(t *testing.T) {
	t.Run("sets In-Reply-To and References from bare msg_id", func(t *testing.T) {
		e := &parsemail.Email{}
		applyReplyHeaders(e, "abc.123@example.com", nil)

		if got := e.Headers.Get("In-Reply-To"); got != "<abc.123@example.com>" {
			t.Fatalf("In-Reply-To = %q, want %q", got, "<abc.123@example.com>")
		}
		if got := e.Headers.Get("References"); got != "<abc.123@example.com>" {
			t.Fatalf("References = %q, want %q", got, "<abc.123@example.com>")
		}
	})

	t.Run("deduplicates References and appends In-Reply-To", func(t *testing.T) {
		e := &parsemail.Email{}
		applyReplyHeaders(e, "<parent@example.com>", []string{"root@example.com", "<root@example.com>", "parent@example.com"})

		if got := e.Headers.Get("In-Reply-To"); got != "<parent@example.com>" {
			t.Fatalf("In-Reply-To = %q, want %q", got, "<parent@example.com>")
		}
		if got := e.Headers.Get("References"); got != "<root@example.com> <parent@example.com>" {
			t.Fatalf("References = %q, want %q", got, "<root@example.com> <parent@example.com>")
		}
	})

	t.Run("ignores empty and malformed CRLF values", func(t *testing.T) {
		e := &parsemail.Email{}
		applyReplyHeaders(e, "bad@example.com\r\nBcc: evil@example.com", []string{"", "also bad@example.com"})

		if e.Headers != nil {
			t.Fatalf("expected nil headers for invalid values, got %+v", e.Headers)
		}
	})
}

func TestSendRequestBuildBytesIncludesReplyHeaders(t *testing.T) {
	payload := `{
		"from": {"name": "Admin", "email": "admin@example.com"},
		"to": [{"name": "Alice", "email": "alice@test.com"}],
		"cc": [{"name": "User", "email": "user@example.com"}],
		"subject": "Re: Thread",
		"text": "Reply body",
		"html": "<p>Reply body</p>",
		"in_reply_to": "orig-101@test.com",
		"references": ["root-100@test.com", "orig-101@test.com"]
	}`
	var reqData sendRequest
	if err := json.Unmarshal([]byte(payload), &reqData); err != nil {
		t.Fatalf("unmarshal sendRequest: %v", err)
	}

	e := &parsemail.Email{
		From:    &parsemail.User{Name: reqData.From.Name, EmailAddress: reqData.From.Email},
		To:      []*parsemail.User{{Name: reqData.To[0].Name, EmailAddress: reqData.To[0].Email}},
		Cc:      []*parsemail.User{{Name: reqData.Cc[0].Name, EmailAddress: reqData.Cc[0].Email}},
		Subject: reqData.Subject,
		Text:    []byte(reqData.Text),
		HTML:    []byte(reqData.HTML),
		MsgID:   "reply-101@example.com",
	}
	applyReplyHeaders(e, reqData.InReplyTo, reqData.References)

	raw := e.BuildBytes(nil, false)
	msg, err := stdmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("read built message: %v", err)
	}
	if got := msg.Header.Get("From"); got == "" {
		t.Fatal("missing From header")
	}
	if got := msg.Header.Get("To"); got == "" {
		t.Fatal("missing To header")
	}
	if got := msg.Header.Get("Cc"); got == "" {
		t.Fatal("missing Cc header")
	}
	if got := msg.Header.Get("In-Reply-To"); got != "<orig-101@test.com>" {
		t.Fatalf("In-Reply-To = %q, want %q", got, "<orig-101@test.com>")
	}
	if got := msg.Header.Get("References"); got != "<root-100@test.com> <orig-101@test.com>" {
		t.Fatalf("References = %q, want %q", got, "<root-100@test.com> <orig-101@test.com>")
	}
}
