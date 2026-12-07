package imap_server

import (
	"bytes"
	"crypto/tls"
	"net/mail"
	"testing"

	"github.com/Jinnrry/pmail/db"
	"github.com/Jinnrry/pmail/models"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func TestFetchReplyToHeaders(t *testing.T) {
	var user models.User
	if found, err := db.Instance.Where("account=?", "testCase").Get(&user); err != nil || !found {
		t.Fatalf("get mailbox owner: found=%v err=%v", found, err)
	}
	msg := models.Email{Subject: "reply addresses", FromAddress: "sender@example.org",
		ReplyTo: `[{"Name":"Support, Team","EmailAddress":"support@example.org"},{"EmailAddress":"other@example.org"}]`}
	if _, err := db.Instance.Insert(&msg); err != nil {
		t.Fatal(err)
	}
	defer db.Instance.ID(msg.Id).Delete(&models.Email{})
	link := models.UserEmail{UserID: user.ID, EmailID: msg.Id}
	if _, err := db.Instance.Insert(&link); err != nil {
		t.Fatal(err)
	}
	defer db.Instance.ID(link.ID).Delete(&models.UserEmail{})

	client, err := imapclient.DialTLS(imapTestAddr, &imapclient.Options{TLSConfig: &tls.Config{InsecureSkipVerify: true}})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := client.Login("testCase", "testCase").Wait(); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	for _, fields := range [][]string{nil, {"Reply-To"}} {
		section := &imap.FetchItemBodySection{Specifier: imap.PartSpecifierHeader, HeaderFields: fields, Peek: true}
		messages, err := client.Fetch(imap.UIDSetNum(imap.UID(link.ID)), &imap.FetchOptions{
			BodySection: []*imap.FetchItemBodySection{section},
		}).Collect()
		if err != nil || len(messages) != 1 {
			t.Fatalf("fetch %v: %d messages, err=%v", fields, len(messages), err)
		}
		header, err := mail.ReadMessage(bytes.NewReader(messages[0].FindBodySection(section)))
		if err != nil {
			t.Fatal(err)
		}
		addrs, err := header.Header.AddressList("Reply-To")
		if err != nil || len(addrs) != 2 || addrs[0].Name != "Support, Team" || addrs[0].Address != "support@example.org" || addrs[1].Address != "other@example.org" {
			t.Fatalf("fetch %v: unexpected Reply-To: %q (%v)", fields, header.Header.Get("Reply-To"), err)
		}
	}
}
