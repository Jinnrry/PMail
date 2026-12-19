package tools

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRedaction(t *testing.T) {
	for input, want := range map[string]string{
		"Password Expired":    "Password Expired",
		"password = abc12345": "password = [SECRET]",
		`"token": "example"`:  `"token": "[SECRET]"`,
		"请访问https://example.com/?q=abc 甲 <user@example.org> 123456 10.0.0.1": "请访问[URL] 甲 <[EMAIL]> [NUM] [IP]",
		"验证码为 123456":                  "验证码为 [SECRET]",
		"中\u200b文 \r\n ABCD-1234-AAAA": "中 文 [ID]",
	} {
		if actual := Scrub(input); actual != want {
			t.Errorf("%q != %q", actual, want)
		}
	}
	body := strings.Repeat("文", 18000) + "末尾"
	row := Instance("通知", "<style>ignore</style>", body, "", "", -1, 0)
	if utf8.RuneCountInString(row.Body) != 16384 || !strings.HasSuffix(row.Body, "末尾") || row.Size != 0 {
		t.Fatal("bad clipping or fallback")
	}
}
