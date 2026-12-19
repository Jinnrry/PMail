package account

import (
	"reflect"
	"testing"

	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/utils/password"
	_ "modernc.org/sqlite"
	"xorm.io/xorm"
)

func newAccountTestEngine(t *testing.T) *xorm.Engine {
	t.Helper()
	engine, err := xorm.NewEngine("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { engine.Close() })
	if err := engine.Sync2(&models.User{}); err != nil {
		t.Fatal(err)
	}
	return engine
}

func withManagedConfig(t *testing.T, primary string, domains []string) {
	t.Helper()
	old := config.Instance
	config.Instance = &config.Config{
		Domain:  primary,
		Domains: domains,
	}
	t.Cleanup(func() { config.Instance = old })
}

func TestManagedDomainsAndParse(t *testing.T) {
	old := config.Instance
	config.Instance = nil
	if got := ManagedDomains(); got != nil {
		t.Fatalf("ManagedDomains() with nil config = %v, want nil", got)
	}
	config.Instance = old

	withManagedConfig(t, "Pansoo.Net", []string{"pansoo.net", "mail.echocode.pro", "pansoo.cn", "MAIL.ECHOCODE.PRO"})
	got := ManagedDomains()
	want := []string{"Pansoo.Net", "mail.echocode.pro", "pansoo.cn"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ManagedDomains() = %v, want %v", got, want)
	}

	if canonical, ok := MatchManagedDomain("pansoo.net"); !ok || canonical != "Pansoo.Net" {
		t.Fatalf("MatchManagedDomain = (%q, %v), want (Pansoo.Net, true)", canonical, ok)
	}
	if IsManagedDomain("evil.example") {
		t.Fatal("IsManagedDomain should reject unmanaged domain")
	}

	local, dom, hasDom, err := Parse(" admin@pansoo.net ")
	if err != nil || !hasDom || local != "admin" || dom != "pansoo.net" {
		t.Fatalf("Parse valid failed: %q %q %v %v", local, dom, hasDom, err)
	}
	for _, bad := range []string{"", " ", "a@b@c", "@domain.com", "user@", "a b@c.com", "a\r\n@c.com"} {
		if _, _, _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) should fail", bad)
		}
	}
}

func TestNormalizeAndAllowedDomainsAndCanSendAs(t *testing.T) {
	withManagedConfig(t, "pansoo.net", []string{"pansoo.net", "mail.echocode.pro"})

	if got, err := NormalizeStorageAccount("legacyUser"); err != nil || got != "legacyUser" {
		t.Fatalf("Normalize legacy = (%q, %v)", got, err)
	}
	if got, err := NormalizeStorageAccount("Admin@Pansoo.Net"); err != nil || got != "admin@pansoo.net" {
		t.Fatalf("Normalize scoped = (%q, %v)", got, err)
	}
	if _, err := NormalizeStorageAccount("admin@other.org"); err == nil {
		t.Fatal("expected error for unmanaged domain")
	}

	if got := AllowedDomainsForAccount("admin@PANSOO.NET"); !reflect.DeepEqual(got, []string{"pansoo.net"}) {
		t.Fatalf("AllowedDomains scoped = %v", got)
	}
	if got := AllowedDomainsForAccount("legacy"); !reflect.DeepEqual(got, []string{"pansoo.net", "mail.echocode.pro"}) {
		t.Fatalf("AllowedDomains legacy = %v", got)
	}

	if !CanSendAs("admin", true, "other", "mail.echocode.pro") {
		t.Fatal("legacy admin should send from any prefix in managed domain")
	}
	if CanSendAs("admin", true, "other", "unmanaged.example") {
		t.Fatal("legacy admin must not send from unmanaged domain")
	}
	if !CanSendAs("admin@pansoo.net", true, "noreply", "pansoo.net") {
		t.Fatal("domain-scoped admin should send from another prefix in same domain")
	}
	if CanSendAs("admin@pansoo.net", true, "admin", "mail.echocode.pro") {
		t.Fatal("domain-scoped admin must not send from another managed domain")
	}
	if !CanSendAs("alice@pansoo.net", false, "Alice", "PANSOO.NET") {
		t.Fatal("domain-scoped member should send from own address case-insensitively")
	}
	if CanSendAs("alice@pansoo.net", false, "bob", "pansoo.net") {
		t.Fatal("domain-scoped member must not send from another prefix")
	}
	if CanSendAs("alice@pansoo.net", false, "alice", "mail.echocode.pro") {
		t.Fatal("domain-scoped member must not send from another domain")
	}
}

func TestFindActiveUserForLoginAndRecipient(t *testing.T) {
	withManagedConfig(t, "pansoo.net", []string{"pansoo.net", "mail.echocode.pro"})
	engine := newAccountTestEngine(t)

	pwdLegacy := password.Encode("legacy-pw")
	pwdPansoo := password.Encode("pansoo-pw")
	pwdDisabled := password.Encode("disabled-pw")

	users := []*models.User{
		{Account: "admin", Name: "Legacy", Password: pwdLegacy, IsAdmin: 1},
		{Account: "admin@pansoo.net", Name: "Pansoo", Password: pwdPansoo, IsAdmin: 1},
		{Account: "disabled@pansoo.net", Name: "DisabledScoped", Password: pwdDisabled, Disabled: 1},
		{Account: "disabled", Name: "ActiveLegacy", Password: pwdLegacy},
	}
	for _, u := range users {
		if _, err := engine.Insert(u); err != nil {
			t.Fatal(err)
		}
	}

	// Unmanaged domain rejected even when legacy admin exists
	if u, err := FindActiveUserForLogin(engine, "admin@unknown.example"); err != nil || u != nil {
		t.Fatalf("unmanaged login should fail, got %+v, %v", u, err)
	}

	// Exact domain-scoped user beats legacy admin
	if u, err := FindActiveUserForLogin(engine, "ADMIN@PANSOO.NET"); err != nil || u == nil || u.Account != "admin@pansoo.net" {
		t.Fatalf("exact domain login failed, got %+v, %v", u, err)
	}

	// Disabled exact domain-scoped user must NOT fall back to active legacy account
	if u, err := FindActiveUserForLogin(engine, "disabled@pansoo.net"); err != nil || u != nil {
		t.Fatalf("disabled exact login must not fall back to legacy, got %+v, %v", u, err)
	}

	// Managed domain without exact account falls back to legacy account
	if u, err := FindActiveUserForLogin(engine, "admin@mail.echocode.pro"); err != nil || u == nil || u.Account != "admin" {
		t.Fatalf("legacy fallback login failed, got %+v, %v", u, err)
	}

	// Recipient resolution precedence and disabled exact non-fallthrough
	if u, err := FindUserForRecipient(engine, "admin", "pansoo.net", true); err != nil || u == nil || u.Account != "admin@pansoo.net" {
		t.Fatalf("recipient exact match failed, got %+v, %v", u, err)
	}
	if u, err := FindUserForRecipient(engine, "disabled", "pansoo.net", true); err != nil || u != nil {
		t.Fatalf("disabled exact recipient activeOnly=true should not fall back, got %+v, %v", u, err)
	}
	if u, err := FindUserForRecipient(engine, "disabled", "pansoo.net", false); err != nil || u == nil || u.Account != "disabled@pansoo.net" {
		t.Fatalf("disabled exact recipient activeOnly=false should return exact disabled row, got %+v, %v", u, err)
	}
}
