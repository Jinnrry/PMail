package domain

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testItems() []*DNSItem {
	return []*DNSItem{
		{Type: "A", Host: "smtp", Value: "203.0.113.7", TTL: 3600},
		{Type: "MX", Host: "@", Value: "smtp.example.test", TTL: 3600},
		{Type: "TXT", Host: "@", Value: "v=spf1 a mx ~all", TTL: 3600},
	}
}

func TestCreateDodomainSession(t *testing.T) {
	var gotAuth string
	var got dodomainSession
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.Write([]byte(`{"id":"s1","connectUrl":"https://app.dodomain.io/connect/dd_sess_x"}`))
	}))
	defer srv.Close()
	old := dodomainSessionsURL
	dodomainSessionsURL = srv.URL
	defer func() { dodomainSessionsURL = old }()

	url, err := CreateDodomainSession("dd_sk_test", "example.test", testItems(), "http://mail.example.test/")
	if err != nil {
		t.Fatal(err)
	}
	if url != "https://app.dodomain.io/connect/dd_sess_x" {
		t.Fatalf("unexpected url %q", url)
	}
	if gotAuth != "Bearer dd_sk_test" {
		t.Fatalf("unexpected Authorization header %q", gotAuth)
	}
	if got.Domain != "example.test" || got.ReturnURL != "http://mail.example.test/" || len(got.Records) != 3 {
		t.Fatalf("unexpected session %+v", got)
	}
	if got.Records[1].Type != "MX" || got.Records[1].Priority != 10 || got.Records[0].Priority != 0 {
		t.Fatalf("only the MX record carries a priority: %+v", got.Records)
	}
}

func TestCreateDodomainSessionErrors(t *testing.T) {
	status := http.StatusPaymentRequired
	body := `{"error":"quota_exceeded"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	defer srv.Close()
	old := dodomainSessionsURL
	dodomainSessionsURL = srv.URL
	defer func() { dodomainSessionsURL = old }()

	_, err := CreateDodomainSession("dd_sk_secret", "example.test", testItems(), "")
	if err == nil || !strings.Contains(err.Error(), "monthly limit") {
		t.Fatalf("want a monthly limit error, got %v", err)
	}
	if strings.Contains(err.Error(), "dd_sk_secret") {
		t.Fatal("the secret key must not appear in errors")
	}

	status = http.StatusUnauthorized
	_, err = CreateDodomainSession("dd_sk_secret", "example.test", testItems(), "")
	if err == nil || !strings.Contains(err.Error(), "dodomainSecretKey") {
		t.Fatalf("want a bad key error, got %v", err)
	}

	status = http.StatusBadRequest
	_, err = CreateDodomainSession("dd_sk_secret", "example.test", testItems(), "")
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Fatalf("want a 400 error, got %v", err)
	}

	status, body = http.StatusOK, `{"connectUrl":"http://not-secure.example/"}`
	if _, err := CreateDodomainSession("dd_sk_secret", "example.test", testItems(), ""); err == nil {
		t.Fatal("a connect url that is not https must be refused")
	}

	for _, value := range []string{"", "[Your Server IP]"} {
		items := append(testItems(), &DNSItem{Type: "A", Host: "imap", Value: value})
		if _, err := CreateDodomainSession("dd_sk_secret", "example.test", items, ""); err == nil {
			t.Fatalf("an A record with the value %q must be refused", value)
		}
	}
}

func TestSameHostReturnURL(t *testing.T) {
	host := "mail.example.test:8443"
	for _, ok := range []string{"https://mail.example.test:8443/#/list", "http://mail.example.test:8443/"} {
		if got := SameHostReturnURL(ok, host); got != ok {
			t.Errorf("%q should be kept, got %q", ok, got)
		}
	}
	for _, bad := range []string{
		"",
		"https://evil.test/",
		"https://mail.example.test:8443@evil.test/",
		"http://evil.test@mail.example.test:8443/",
		"//mail.example.test:8443/x",
		"javascript://mail.example.test:8443/%0aalert(1)",
		"ftp://mail.example.test:8443/",
		"https://mail.example.test/",
	} {
		if got := SameHostReturnURL(bad, host); got != "" {
			t.Errorf("%q should be dropped, got %q", bad, got)
		}
	}
}
