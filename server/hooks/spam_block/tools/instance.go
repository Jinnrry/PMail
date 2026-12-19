package tools

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// V2Instance matches mail_data.instance. Only send bounded text and domain names,
// never full addresses, URL query strings, attachment contents or review data.
type V2Instance struct {
	Subject     string `json:"subject"`
	Body        string `json:"body"`
	From        string `json:"from_domain"`
	Reply       string `json:"reply_to_domain"`
	Links       string `json:"link_domains"`
	Size        int    `json:"size"`
	Attachments int    `json:"attachment_count"`
}

var (
	invisible   = regexp.MustCompile(`[\x00-\x1f\x7f\x{ad}\x{34f}\x{61c}\x{180e}\x{200b}-\x{200f}\x{202a}-\x{202e}\x{2060}-\x{206f}\x{feff}\x{fe0f}]`)
	urls        = regexp.MustCompile(`(?i)(?:https?://|\bwww\.)[^\s<>]+`)
	emails      = regexp.MustCompile(`[\p{L}\p{N}_.+%-]{1,100}@[\p{L}\p{N}_.-]+\.[\p{L}\p{N}_]+`)
	ips         = regexp.MustCompile(`(?:\p{Nd}+\.){3}\p{Nd}+`)
	privateKeys = regexp.MustCompile(`(?i)-----BEGIN [^-]*PRIVATE KEY-----.*?(?:-----END [^-]*PRIVATE KEY-----|$)`)
	secrets     = regexp.MustCompile(`(?i)((?:api[_-]?key|key|password|passwd|pwd|secret|token|密码|密钥)["']?\s*[:：=]\s*["']?)[^"'\s,;，。]{3,}`)
	codes       = regexp.MustCompile(`(?i)\b[A-Z0-9]{4,6}(?:-[A-Z0-9]{4,6}){2,}\b`)
	passwords   = regexp.MustCompile(`(?i)((?:密码|密钥|验证码|password|passcode|otp|token|secret)\s*(?:为|是|is\b|[:：=])\s*)[a-z0-9_./+=!@#$%-]{4,}`)
	identifiers = regexp.MustCompile(`[A-Za-z0-9_+/=-]{24,}`)
	projectName = regexp.MustCompile(`^[a-z-]+/[a-z-]+$`)
	numbers     = regexp.MustCompile(`\p{Nd}{4,}`)
)

// Python regex word boundaries are Unicode-aware. Go's RE2 treats Han as non-word.
func word(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

func replaceWords(s string, pattern *regexp.Regexp, replacement string) string {
	var result strings.Builder
	start := 0
	for _, match := range pattern.FindAllStringIndex(s, -1) {
		before, _ := utf8.DecodeLastRuneInString(s[:match[0]])
		after, _ := utf8.DecodeRuneInString(s[match[1]:])
		if pattern == urls {
			if strings.EqualFold(s[match[0]:match[0]+4], "www.") && word(before) {
				continue
			}
		} else if word(before) || word(after) {
			continue
		}
		result.WriteString(s[start:match[0]])
		result.WriteString(replacement)
		start = match[1]
	}
	if start == 0 {
		return s
	}
	result.WriteString(s[start:])
	return result.String()
}

func Scrub(s string) string {
	s = strings.Join(strings.Fields(invisible.ReplaceAllString(s, " ")), " ")
	s = replaceWords(s, urls, "[URL]")
	s = emails.ReplaceAllString(s, "[EMAIL]")
	s = ips.ReplaceAllStringFunc(s, func(ip string) string {
		for _, part := range strings.Split(ip, ".") {
			if utf8.RuneCountInString(part) > 3 {
				return ip
			}
		}
		return "[IP]"
	})
	s = privateKeys.ReplaceAllString(s, "[KEY]")
	s = secrets.ReplaceAllString(s, "${1}[SECRET]")
	s = replaceWords(s, codes, "[ID]")
	s = passwords.ReplaceAllString(s, "${1}[SECRET]")
	s = identifiers.ReplaceAllStringFunc(s, func(value string) string {
		if projectName.MatchString(value) {
			return value
		}
		return "[ID]"
	})
	return strings.TrimSpace(numbers.ReplaceAllString(s, "[NUM]"))
}

func clip(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	r := []rune(s)
	return string(r[:limit/2]) + " " + string(r[len(r)-limit/2+1:])
}

func host(address string) string {
	if domain := Domain(address); domain != nil {
		return *domain
	}
	return ""
}

func Instance(subject, markup, plain, from, reply string, size, attachments int) V2Instance {
	body := MailBody(markup, plain)
	links := LinkDomains(markup + " " + body)
	if len(links) > 24 {
		links = links[:24]
	}
	return V2Instance{
		Subject: clip(Scrub(subject), 256), Body: clip(Scrub(body), 16384),
		From: host(from), Reply: host(reply), Links: strings.Join(links, " "),
		Size: max(size, 0), Attachments: max(attachments, 0),
	}
}
