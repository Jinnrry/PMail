package smtp_server

import (
	"bytes"
	"net"
	"net/netip"
	"testing"

	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/consts"
	"github.com/Jinnrry/pmail/dto/parsemail"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/utils/context"
	"github.com/Jinnrry/pmail/utils/password"
)

func TestSMTPMultiDomainAuthAndRoutingIsolation(t *testing.T) {
	engine, _ := newAuditTestEngine(t)
	config.Instance.Domain = "domain-a.test"
	config.Instance.Domains = []string{"domain-a.test", "domain-b.test"}

	uA := models.User{Account: "admin@domain-a.test", Name: "AdminA", Password: password.Encode("pass-a"), IsAdmin: 1}
	uB := models.User{Account: "admin@domain-b.test", Name: "AdminB", Password: password.Encode("pass-b"), IsAdmin: 1}
	uLegacy := models.User{Account: "legacy", Name: "Legacy", Password: password.Encode("pass-legacy")}
	for _, u := range []*models.User{&uA, &uB, &uLegacy} {
		if _, err := engine.Insert(u); err != nil {
			t.Fatal(err)
		}
	}

	// AuthPlain checks domain strictly
	sBadDom := &Session{Ctx: &context.Context{}}
	if err := sBadDom.AuthPlain("legacy@unknown.test", "pass-legacy"); err == nil {
		t.Fatal("expected AuthPlain with unmanaged domain to fail")
	}

	sWrongPw := &Session{Ctx: &context.Context{}}
	if err := sWrongPw.AuthPlain("admin@domain-a.test", "pass-b"); err == nil {
		t.Fatal("expected AuthPlain with wrong domain password to fail")
	}

	sA := &Session{Ctx: &context.Context{}}
	if err := sA.AuthPlain("admin@domain-a.test", "pass-a"); err != nil {
		t.Fatalf("AuthPlain domain-a failed: %v", err)
	}
	if sA.Ctx.UserID != uA.ID || sA.Ctx.UserAccount != "admin@domain-a.test" {
		t.Fatalf("unexpected AuthPlain context: %+v", sA.Ctx)
	}

	// Outgoing SMTP must reject cross-domain From even for domain-scoped admin
	crossDomainRaw := "From: <admin@domain-b.test>\r\nTo: <ext@other.test>\r\nSubject: spoof\r\n\r\nhi\r\n"
	if err := sA.Data(bytes.NewReader([]byte(crossDomainRaw))); err == nil || err.Error() != "No Auth" {
		t.Fatalf("expected No Auth for cross-domain sender, got %v", err)
	}

	unmanagedRaw := "From: <admin@unknown.test>\r\nTo: <ext@other.test>\r\nSubject: spoof\r\n\r\nhi\r\n"
	if err := sA.Data(bytes.NewReader([]byte(unmanagedRaw))); err == nil || err.Error() != "No Auth" {
		t.Fatalf("expected No Auth for unmanaged sender domain, got %v", err)
	}

	// Inbound recipient matching delivers strictly to matching domain user
	inboundA := &parsemail.Email{
		From: &parsemail.User{EmailAddress: "sender@external.test"},
		To:   []*parsemail.User{{EmailAddress: "admin@domain-a.test"}},
	}
	usersA, dropA, err := resolveIncomingUsers(&context.Context{}, inboundA, int(consts.EmailTypeReceive), []string{"admin@domain-a.test"}, true, true)
	if err != nil || dropA || len(usersA) != 1 || usersA[0].ID != uA.ID {
		t.Fatalf("inbound domain-a resolved = (%+v, drop=%v, err=%v), want userID %d", usersA, dropA, err, uA.ID)
	}

	// Unknown recipient on domain-b with DKIM pass falls back only to domain-b admin, not domain-a admin
	inboundUnknownB := &parsemail.Email{
		From: &parsemail.User{EmailAddress: "sender@external.test"},
		To:   []*parsemail.User{{EmailAddress: "nobody@domain-b.test"}},
	}
	usersUnknownB, dropB, err := resolveIncomingUsers(&context.Context{}, inboundUnknownB, int(consts.EmailTypeReceive), []string{"nobody@domain-b.test"}, true, true)
	if err != nil || dropB || len(usersUnknownB) != 1 || usersUnknownB[0].ID != uB.ID {
		t.Fatalf("unknown recipient domain-b resolved = (%+v, drop=%v, err=%v), want adminB %d", usersUnknownB, dropB, err, uB.ID)
	}

	// Confirm remote address helper compatibility is unused here, keep netip imported only if needed
	_ = net.TCPAddrFromAddrPort(netip.AddrPort{})
}
