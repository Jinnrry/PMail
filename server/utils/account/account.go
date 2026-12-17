package account

import (
	"errors"
	"strings"

	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/models"
	"xorm.io/xorm"
)

// ManagedDomains returns deduplicated managed domains in priority order,
// starting with config.Instance.Domain followed by config.Instance.Domains.
func ManagedDomains() []string {
	if config.Instance == nil {
		return nil
	}
	var res []string
	seen := map[string]struct{}{}
	add := func(raw string) {
		d := strings.TrimSpace(raw)
		if d == "" {
			return
		}
		key := strings.ToLower(d)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		res = append(res, d)
	}
	add(config.Instance.Domain)
	for _, d := range config.Instance.Domains {
		add(d)
	}
	return res
}

// MatchManagedDomain checks whether domain matches any configured managed domain (case-insensitive)
// and returns the canonical configured domain string.
func MatchManagedDomain(domain string) (string, bool) {
	d := strings.TrimSpace(domain)
	if d == "" {
		return "", false
	}
	for _, managed := range ManagedDomains() {
		if strings.EqualFold(d, managed) {
			return managed, true
		}
	}
	return "", false
}

// IsManagedDomain reports whether domain belongs to this server's managed domains.
func IsManagedDomain(domain string) bool {
	_, ok := MatchManagedDomain(domain)
	return ok
}

// Parse parses a login or account string into local-part and optional domain.
func Parse(raw string) (local, domain string, hasDomain bool, err error) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.ContainsAny(s, " \t\r\n") {
		return "", "", false, errors.New("invalid account format")
	}
	atCount := strings.Count(s, "@")
	if atCount == 0 {
		return s, "", false, nil
	}
	if atCount > 1 {
		return "", "", false, errors.New("invalid account format")
	}
	parts := strings.SplitN(s, "@", 2)
	local = strings.TrimSpace(parts[0])
	domain = strings.TrimSpace(parts[1])
	if local == "" || domain == "" {
		return "", "", false, errors.New("invalid account format")
	}
	return local, domain, true, nil
}

// IsDomainScoped reports whether an account identifier is bound to a specific domain (contains '@').
func IsDomainScoped(acc string) bool {
	return strings.Contains(strings.TrimSpace(acc), "@")
}

// LocalPart returns the local part of an account identifier.
func LocalPart(acc string) string {
	s := strings.TrimSpace(acc)
	if idx := strings.Index(s, "@"); idx >= 0 {
		return s[:idx]
	}
	return s
}

// DomainPart returns the domain part of an account identifier, or "" for legacy prefix-only accounts.
func DomainPart(acc string) string {
	s := strings.TrimSpace(acc)
	if idx := strings.Index(s, "@"); idx >= 0 {
		return s[idx+1:]
	}
	return ""
}

// NormalizeStorageAccount validates and normalizes an account string for persistence.
// Legacy prefix-only accounts are kept as-is; domain-scoped accounts require a managed domain
// and are lowercased using the canonical configured domain name.
func NormalizeStorageAccount(raw string) (string, error) {
	local, domain, hasDomain, err := Parse(raw)
	if err != nil {
		return "", err
	}
	if !hasDomain {
		return local, nil
	}
	canonical, ok := MatchManagedDomain(domain)
	if !ok {
		return "", errors.New("domain is not managed")
	}
	return strings.ToLower(local) + "@" + strings.ToLower(canonical), nil
}

// AllowedDomainsForAccount returns the domains a user account is permitted to see/select.
func AllowedDomainsForAccount(acc string) []string {
	if IsDomainScoped(acc) {
		domain := DomainPart(acc)
		if canonical, ok := MatchManagedDomain(domain); ok {
			return []string{canonical}
		}
		if domain != "" {
			return []string{domain}
		}
		return nil
	}
	return ManagedDomains()
}

// DefaultEmailAddress returns a full email address for acc, appending the first managed domain
// only when acc does not already contain '@'.
func DefaultEmailAddress(acc string) string {
	s := strings.TrimSpace(acc)
	if s == "" {
		return ""
	}
	if strings.Contains(s, "@") {
		return s
	}
	domains := ManagedDomains()
	if len(domains) == 0 {
		return s
	}
	return s + "@" + domains[0]
}

// DefaultDomain returns the domain for acc, falling back to the first managed domain for legacy accounts.
func DefaultDomain(acc string) string {
	if d := DomainPart(acc); d != "" {
		return d
	}
	domains := ManagedDomains()
	if len(domains) == 0 {
		return ""
	}
	return domains[0]
}

// CanSendAs validates whether the authenticated user (userAccount, isAdmin) may send with fromLocal@fromDomain.
func CanSendAs(userAccount string, isAdmin bool, fromLocal, fromDomain string) bool {
	fromLocal = strings.TrimSpace(fromLocal)
	fromDomain = strings.TrimSpace(fromDomain)
	if fromLocal == "" || !IsManagedDomain(fromDomain) {
		return false
	}
	uLocal, uDomain, hasDomain, err := Parse(userAccount)
	if err != nil {
		return false
	}
	if isAdmin {
		if hasDomain {
			return strings.EqualFold(fromDomain, uDomain)
		}
		return true
	}
	if hasDomain {
		return strings.EqualFold(fromLocal, uLocal) && strings.EqualFold(fromDomain, uDomain)
	}
	return strings.EqualFold(fromLocal, uLocal)
}

// FindActiveUserForLogin resolves a login identifier to an active user.
// When rawLogin includes '@domain', domain must be a managed domain; an exact local@domain
// account takes precedence (and if disabled, will NOT fall back to a legacy prefix-only account).
func FindActiveUserForLogin(engine *xorm.Engine, rawLogin string) (*models.User, error) {
	if engine == nil {
		return nil, nil
	}
	local, domain, hasDomain, err := Parse(rawLogin)
	if err != nil {
		return nil, nil
	}
	if hasDomain {
		if !IsManagedDomain(domain) {
			return nil, nil
		}
		var exact models.User
		found, err := engine.Where("LOWER(account) = ?", strings.ToLower(local+"@"+domain)).Get(&exact)
		if err != nil {
			return nil, err
		}
		if found {
			if exact.Disabled != 0 {
				return nil, nil
			}
			return &exact, nil
		}
		var legacy models.User
		found, err = engine.Where("LOWER(account) = ? AND disabled = 0", strings.ToLower(local)).Get(&legacy)
		if err != nil {
			return nil, err
		}
		if found {
			return &legacy, nil
		}
		return nil, nil
	}

	var user models.User
	found, err := engine.Where("LOWER(account) = ? AND disabled = 0", strings.ToLower(local)).Get(&user)
	if err != nil {
		return nil, err
	}
	if found {
		return &user, nil
	}
	return nil, nil
}

// FindUserForRecipient resolves an inbound recipient local@domain to a local user.
// Exact local@domain accounts take precedence over legacy prefix-only accounts; if an exact
// disabled match exists and activeOnly is true, it does not fall back to legacy.
func FindUserForRecipient(engine *xorm.Engine, local, domain string, activeOnly bool) (*models.User, error) {
	if engine == nil {
		return nil, nil
	}
	local = strings.TrimSpace(local)
	domain = strings.TrimSpace(domain)
	if local == "" || !IsManagedDomain(domain) {
		return nil, nil
	}
	var exact models.User
	found, err := engine.Where("LOWER(account) = ?", strings.ToLower(local+"@"+domain)).Get(&exact)
	if err != nil {
		return nil, err
	}
	if found {
		if activeOnly && exact.Disabled != 0 {
			return nil, nil
		}
		return &exact, nil
	}

	query := engine.Where("LOWER(account) = ?", strings.ToLower(local))
	if activeOnly {
		query = query.And("disabled = 0")
	}
	var legacy models.User
	found, err = query.Get(&legacy)
	if err != nil {
		return nil, err
	}
	if found {
		return &legacy, nil
	}
	return nil, nil
}
