package parsemail

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Jinnrry/pmail/utils/context"
)

func TestReplyToRoundTrip(t *testing.T) {
	for _, replyTo := range [][]*User{nil, {
		{Name: "Support, Team", EmailAddress: "support@example.org"},
		{EmailAddress: "help@example.org"},
	}} {
		email := Email{From: &User{EmailAddress: "sender@example.org"}, MsgID: "msg@example.org", ReplyTo: replyTo}
		data := email.BuildBytes(&context.Context{}, false)
		if bytes.Contains(data, []byte("\r\nReply-To:")) != (len(replyTo) > 0) {
			t.Fatalf("unexpected presence of Reply-To for %v", replyTo)
		}
		parsed := NewEmailFromReader(nil, bytes.NewReader(data), len(data))
		if !reflect.DeepEqual(parsed.ReplyTo, replyTo) {
			t.Fatalf("Reply-To did not survive encoding and parsing: %+v", parsed.ReplyTo)
		}
	}
}
