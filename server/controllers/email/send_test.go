package email

import (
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
