package main

import (
	"encoding/json"
	"github.com/Jinnrry/pmail/dto/parsemail"
	"github.com/Jinnrry/pmail/hooks/spam_block/tools"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Jinnrry/pmail/utils/context"
)

func TestSettingsPage(t *testing.T) {
	s := &SpamBlock{cfg: SpamBlockConfig{
		ApiURL:     `https://model.example/predict?key=private&value="><script>`,
		ApiTimeout: 4200, Threshold: 75.12345678,
	}}
	page := s.SettingsHtml(&context.Context{}, "SpamBlock/index.html", "")
	if strings.Contains(page, "private") || strings.Contains(page, "<form") || !strings.Contains(page, "管理员") {
		t.Fatal("non-admin page should only show an access notice")
	}
	page = s.SettingsHtml(&context.Context{IsAdmin: true}, "SpamBlock/index.html", "")
	for _, want := range []string{
		`value="https://model.example/predict?key=private&amp;value=&#34;&gt;&lt;script&gt;"`,
		`value="4200"`, `value="75.12345678"`, `value="v1" checked`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("missing or incorrectly escaped value %q", want)
		}
	}
}

func TestSettingsSaveAndReload(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("plugins", 0700); err != nil {
		t.Fatal(err)
	}
	ctx := &context.Context{IsAdmin: true}
	s := NewSpamBlockHook()
	data := `{"url":"https://model.example/predict","timeout":"5000","threshold":"80.75","modelVersion":"v2"}`
	if result := s.SettingsHtml(ctx, "SpamBlock/save", data); result != "success" {
		t.Fatal(result)
	}
	reloaded := NewSpamBlockHook()
	want := SpamBlockConfig{ApiURL: "https://model.example/predict", ApiTimeout: 5000, Threshold: 80.75, ModelVersion: "v2"}
	if s.cfg != want || reloaded.cfg != want {
		t.Fatal("saved and reloaded settings must match the form")
	}
	if !strings.Contains(reloaded.SettingsHtml(ctx, "SpamBlock/index.html", ""), `value="v2" checked`) {
		t.Fatal("saved model version missing from form")
	}
}

func TestSettingsHtmlRejectsNonAdminSave(t *testing.T) {
	s := &SpamBlock{}
	result := s.SettingsHtml(&context.Context{}, "SpamBlock/save", `{"url":"https://model.example.com/predict"}`)
	if result != "No Access Privileges" {
		t.Fatalf("non-admin save result = %q, want access denial", result)
	}
	if s.cfg.ApiURL != "" {
		t.Fatal("non-admin save changed the configuration")
	}
}

func TestModelRequests(t *testing.T) {
	email := &parsemail.Email{
		Subject: "财务通知 123456", Size: 45678,
		From:        &parsemail.User{EmailAddress: "user@EXAMPLE.org"},
		ReplyTo:     []*parsemail.User{{EmailAddress: "test@reply.net"}},
		HTML:        []byte(`<p>Hello &amp; hi</p><a href="https://z.example.org/?key=private">点击</a><p>验证码为 112233</p>`),
		Text:        []byte("should not be used"),
		Attachments: []*parsemail.Attachment{{Filename: "confidential"}},
	}
	if data, err := requestBody(email, "unknown"); err == nil || data != nil {
		t.Fatal("unknown version fell back to raw mail")
	}
	req, err := requestBody(email, "v2")
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Instances []tools.V2Instance `json:"instances"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(req)))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&parsed); err != nil {
		t.Fatal(err)
	}
	want := tools.V2Instance{Subject: "财务通知 [NUM]", Body: "Hello & hi 点击 验证码为 [SECRET]",
		From: "example.org", Reply: "reply.net", Links: "z.example.org", Size: 45678, Attachments: 1}
	if len(parsed.Instances) != 1 || parsed.Instances[0] != want {
		t.Fatalf("unexpected v2 request %s", req)
	}
	plain := &parsemail.Email{Subject: "Title", Text: []byte("first\r\nsecond")}
	req, err = requestBody(plain, "")
	if err != nil || string(req) != `{"instances":[{"token":["Title firstsecond"]}]}` {
		t.Fatalf("v1: %s %v", req, err)
	}
	req, err = requestBody(plain, "v2")
	if err != nil || !strings.Contains(string(req), `"body":"first second"`) {
		t.Fatalf("v2: %s %v", req, err)
	}
}

func TestModelDecisions(t *testing.T) {
	for _, tc := range []struct {
		name, version, response string
		status, want            int
	}{
		{"normal", "v2", `{"predictions":[[0.9,0.06,0.04]]}`, 200, 1},
		{"ad", "v2", `{"predictions":[[0.05,0.9,0.05]]}`, 200, 5},
		{"fraud", "v2", `{"predictions":[[0,0.1,0.9]]}`, 200, 3},
		{"threshold", "v2", `{"predictions":[[0.1,0.1,0.8]]}`, 200, 1},
		{"legacy sigmoid", "v1", `{"predictions":[[0.2,0.85,0.6]]}`, 200, 5},
		{"bad sum", "v2", `{"predictions":[[0.2,0.85,0.6]]}`, 200, 1},
		{"http error", "v2", `{"predictions":[[0,0,1]]}`, 500, 1},
		{"wrong shape", "v2", `{"predictions":[[0,1]]}`, 200, 1},
		{"null", "v2", `{"predictions":[[null,0,1]]}`, 200, 1},
		{"bad score", "v2", `{"predictions":[[-1,0,2]]}`, 200, 1},
		{"invalid json", "v2", "not-json", 200, 1},
		{"oversized", "v2", `{"predictions":[[0,0,1]]}` + strings.Repeat(" ", 4096), 200, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
					t.Error("bad request")
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.response)
			}))
			defer server.Close()
			s := &SpamBlock{cfg: SpamBlockConfig{ApiURL: server.URL, Threshold: 80, ModelVersion: tc.version}, hc: server.Client()}
			email := &parsemail.Email{Status: 1, Subject: "Hello"}
			s.ReceiveParseAfter(&context.Context{}, email)
			if email.Status != tc.want {
				t.Fatalf("status %d want %d", email.Status, tc.want)
			}
		})
	}
}

func TestSettingsVersion(t *testing.T) {
	s := &SpamBlock{cfg: SpamBlockConfig{ModelVersion: "v2", ApiURL: `test"><script>`}}
	admin := &context.Context{IsAdmin: true}
	page := s.SettingsHtml(admin, "index.html", "")
	if !strings.Contains(page, `value="v2" checked`) || strings.Contains(page, "%!") || strings.Contains(page, s.cfg.ApiURL) {
		t.Fatal("invalid settings page")
	}
	if got := s.SettingsHtml(admin, "save", `{"threshold":"NaN"}`); got == "success" {
		t.Error("accepted invalid threshold")
	}
}

// Optional integration test against a locally mounted candidate. Only synthetic mail is sent.
func TestLocalServing(t *testing.T) {
	url := os.Getenv("PMAIL_TEST_SERVING_URL")
	if url == "" {
		t.Skip("no local test server")
	}
	cfg := SpamBlockConfig{ModelVersion: "v2", ApiURL: url, ApiTimeout: 3000}
	mail := &parsemail.Email{Subject: "周会安排", Text: []byte("本周会议改到周五下午，请提前准备讨论材料。"),
		From: &parsemail.User{EmailAddress: "person@example.org"}, Size: 960}
	start := time.Now()
	class, score, err := infer(modelClient(cfg), cfg, mail)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("class=%d score=%.6f duration=%s", class, score, time.Since(start))
}
