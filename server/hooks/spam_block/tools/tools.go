package tools

import (
	"html"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

func Trim(src string) string {
	return strings.ReplaceAll(strings.ReplaceAll(src, "\r", ""), "\n", "")
}

var (
	tags    = regexp.MustCompile(`<[\S\s]+?>`)
	styles  = regexp.MustCompile(`<style[\S\s]+?</style>`)
	scripts = regexp.MustCompile(`<script[\S\s]+?</script>`)
	spaces  = regexp.MustCompile(`\s{2,}`)
)

func TrimHtml(src string) string {
	src = tags.ReplaceAllStringFunc(src, strings.ToLower)
	src = styles.ReplaceAllString(src, "")
	src = scripts.ReplaceAllString(src, "")
	src = tags.ReplaceAllString(src, "\n")
	return strings.TrimSpace(spaces.ReplaceAllString(src, "\n"))
}

// MailBody is shared by the read-only exporter and the v2 inference hook.
func MailBody(markup, plain string) string {
	body := strings.TrimSpace(html.UnescapeString(TrimHtml(markup)))
	if body == "" {
		return strings.TrimSpace(plain)
	}
	return body
}

var linkPattern = regexp.MustCompile(`(?i)https?://[^\s<>"']+`)
var hostPattern = regexp.MustCompile(`^[a-z0-9.-]+$`)

func Domain(address string) *string {
	i := strings.LastIndexByte(address, '@')
	if i < 0 {
		return nil
	}
	host := strings.ToLower(strings.Trim(address[i+1:], " >"))
	if !hostPattern.MatchString(host) {
		return nil
	}
	return &host
}

func LinkDomains(s string) []string {
	unique := make(map[string]bool)
	hosts := []string{}
	for _, raw := range linkPattern.FindAllString(s, -1) {
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}
		host := strings.ToLower(u.Hostname())
		if hostPattern.MatchString(host) && !unique[host] {
			hosts = append(hosts, host)
			unique[host] = true
		}
	}
	sort.Strings(hosts)
	return hosts
}
