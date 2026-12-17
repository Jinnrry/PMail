package imap_server

import (
	"crypto/tls"
	"mime"
	"testing"

	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/db"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/utils/password"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message/charset"
)

func TestIMAPMultiDomainAccountIsolation(t *testing.T) {
	oldDomain := config.Instance.Domain
	oldDomains := append([]string(nil), config.Instance.Domains...)
	config.Instance.Domain = "domain-a.test"
	config.Instance.Domains = []string{"domain-a.test", "domain-b.test", "test.domain"}
	t.Cleanup(func() {
		config.Instance.Domain = oldDomain
		config.Instance.Domains = oldDomains
	})

	uA := models.User{Account: "same@domain-a.test", Name: "SameA", Password: password.Encode("pass-a"), IsAdmin: 1}
	uB := models.User{Account: "same@domain-b.test", Name: "SameB", Password: password.Encode("pass-b"), IsAdmin: 1}
	uLegacy := models.User{Account: "legacyiso", Name: "Legacy", Password: password.Encode("pass-legacy")}
	for _, u := range []*models.User{&uA, &uB, &uLegacy} {
		if _, err := db.Instance.Insert(u); err != nil {
			t.Fatal(err)
		}
	}

	eA := models.Email{Subject: "Only Domain A", FromAddress: "alice@external.test", To: `[{"EmailAddress":"same@domain-a.test"}]`}
	eB := models.Email{Subject: "Only Domain B", FromAddress: "bob@external.test", To: `[{"EmailAddress":"same@domain-b.test"}]`}
	eLegacy := models.Email{Subject: "Only Legacy", FromAddress: "carol@external.test", To: `[{"EmailAddress":"legacyiso@domain-a.test"}]`}
	for _, e := range []*models.Email{&eA, &eB, &eLegacy} {
		if _, err := db.Instance.Insert(e); err != nil {
			t.Fatal(err)
		}
	}
	ueA := models.UserEmail{UserID: uA.ID, EmailID: eA.Id, Status: 0}
	ueB := models.UserEmail{UserID: uB.ID, EmailID: eB.Id, Status: 0}
	ueL := models.UserEmail{UserID: uLegacy.ID, EmailID: eLegacy.Id, Status: 0}
	for _, ue := range []*models.UserEmail{&ueA, &ueB, &ueL} {
		if _, err := db.Instance.Insert(ue); err != nil {
			t.Fatal(err)
		}
	}

	t.Cleanup(func() {
		_, _ = db.Instance.ID(ueA.ID).Delete(&models.UserEmail{})
		_, _ = db.Instance.ID(ueB.ID).Delete(&models.UserEmail{})
		_, _ = db.Instance.ID(ueL.ID).Delete(&models.UserEmail{})
		_, _ = db.Instance.ID(eA.Id).Delete(&models.Email{})
		_, _ = db.Instance.ID(eB.Id).Delete(&models.Email{})
		_, _ = db.Instance.ID(eLegacy.Id).Delete(&models.Email{})
		_, _ = db.Instance.ID(uA.ID).Delete(&models.User{})
		_, _ = db.Instance.ID(uB.ID).Delete(&models.User{})
		_, _ = db.Instance.ID(uLegacy.ID).Delete(&models.User{})
	})

	dial := func(t *testing.T) *imapclient.Client {
		t.Helper()
		c, err := imapclient.DialTLS(imapTestAddr, &imapclient.Options{
			WordDecoder: &mime.WordDecoder{CharsetReader: charset.Reader},
			TLSConfig:   &tls.Config{InsecureSkipVerify: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		return c
	}

	// Unmanaged domain must be rejected even if local part matches an existing legacy user
	if err := dial(t).Login("legacyiso@unknown.test", "pass-legacy").Wait(); err == nil {
		t.Fatal("expected login with unmanaged domain to fail")
	}

	// Cross-password login must fail (no fallback)
	if err := dial(t).Login("same@domain-a.test", "pass-b").Wait(); err == nil {
		t.Fatal("expected domain-a login with domain-b password to fail")
	}

	// Domain A sees only Domain A email
	cA := dial(t)
	if err := cA.Login("same@domain-a.test", "pass-a").Wait(); err != nil {
		t.Fatalf("login domain-a failed: %v", err)
	}
	selA, err := cA.Select("INBOX", nil).Wait()
	if err != nil {
		t.Fatal(err)
	}
	if selA.NumMessages != 1 {
		t.Fatalf("domain-a INBOX NumMessages = %d, want 1", selA.NumMessages)
	}
	uidSetA := imap.UIDSet{imap.UIDRange{Start: imap.UID(ueA.ID), Stop: imap.UID(ueA.ID)}}
	msgsA, err := cA.Fetch(uidSetA, &imap.FetchOptions{Envelope: true}).Collect()
	if err != nil || len(msgsA) != 1 || msgsA[0].Envelope.Subject != "Only Domain A" {
		t.Fatalf("domain-a fetch got %+v, err=%v", msgsA, err)
	}
	// Attempting to fetch Domain B UID from Domain A session must return 0 messages
	uidSetB := imap.UIDSet{imap.UIDRange{Start: imap.UID(ueB.ID), Stop: imap.UID(ueB.ID)}}
	crossMsgs, err := cA.Fetch(uidSetB, &imap.FetchOptions{Envelope: true}).Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(crossMsgs) != 0 {
		t.Fatalf("domain-a fetched domain-b message: %+v", crossMsgs)
	}

	// Domain B sees only Domain B email
	cB := dial(t)
	if err := cB.Login("same@domain-b.test", "pass-b").Wait(); err != nil {
		t.Fatalf("login domain-b failed: %v", err)
	}
	selB, err := cB.Select("INBOX", nil).Wait()
	if err != nil {
		t.Fatal(err)
	}
	if selB.NumMessages != 1 {
		t.Fatalf("domain-b INBOX NumMessages = %d, want 1", selB.NumMessages)
	}
	msgsB, err := cB.Fetch(uidSetB, &imap.FetchOptions{Envelope: true}).Collect()
	if err != nil || len(msgsB) != 1 || msgsB[0].Envelope.Subject != "Only Domain B" {
		t.Fatalf("domain-b fetch got %+v, err=%v", msgsB, err)
	}

	// Legacy user logging in with managed domain succeeds
	cL := dial(t)
	if err := cL.Login("legacyiso@domain-a.test", "pass-legacy").Wait(); err != nil {
		t.Fatalf("legacy login with managed domain failed: %v", err)
	}
	selL, err := cL.Select("INBOX", nil).Wait()
	if err != nil {
		t.Fatal(err)
	}
	if selL.NumMessages != 1 {
		t.Fatalf("legacy INBOX NumMessages = %d, want 1", selL.NumMessages)
	}
}
