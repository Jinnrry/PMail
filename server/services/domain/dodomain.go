package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Jinnrry/pmail/utils/errors"
)

// The doDomain sessions endpoint. A variable so tests can point it at a local server.
var dodomainSessionsURL = "https://app.dodomain.io/api/v1/sessions"

var dodomainClient = &http.Client{Timeout: 10 * time.Second}

type dodomainRecord struct {
	Type     string `json:"type"`
	Host     string `json:"host"`
	Value    string `json:"value"`
	Priority int    `json:"priority,omitempty"`
}

type dodomainSession struct {
	Domain    string           `json:"domain"`
	Records   []dodomainRecord `json:"records"`
	ReturnURL string           `json:"returnUrl,omitempty"`
}

// SameHostReturnURL returns raw when it is an http(s) link to host without credentials,
// and "" otherwise, so people are only ever sent back to this server.
func SameHostReturnURL(raw, host string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Host != host {
		return ""
	}
	return raw
}

// CreateDodomainSession sends the DNS records a domain needs to doDomain and returns the
// page where the user adds and checks them. returnURL is optional.
func CreateDodomainSession(secretKey, domain string, items []*DNSItem, returnURL string) (string, error) {
	session := dodomainSession{Domain: domain, ReturnURL: returnURL}
	for _, item := range items {
		if item.Value == "" || (item.Type == "A" && net.ParseIP(item.Value) == nil) {
			// GetDNSSettings shows a placeholder when the server's IP could not be looked up.
			return "", fmt.Errorf("no usable value for the %s record %s", item.Type, item.Host)
		}
		record := dodomainRecord{Type: item.Type, Host: item.Host, Value: item.Value}
		if item.Type == "MX" {
			record.Priority = 10
		}
		session.Records = append(session.Records, record)
	}

	body, err := json.Marshal(session)
	if err != nil {
		return "", errors.Wrap(err)
	}
	req, err := http.NewRequest(http.MethodPost, dodomainSessionsURL, bytes.NewReader(body))
	if err != nil {
		return "", errors.Wrap(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+secretKey)

	resp, err := dodomainClient.Do(req)
	if err != nil {
		return "", errors.Wrap(err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", errors.Wrap(err)
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return "", fmt.Errorf("doDomain did not accept the key (401), check dodomainSecretKey")
	case resp.StatusCode == http.StatusPaymentRequired:
		return "", fmt.Errorf("the monthly limit of this doDomain plan is used up (402)")
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return "", fmt.Errorf("doDomain answered %d", resp.StatusCode)
	}

	var result struct {
		ConnectURL string `json:"connectUrl"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", errors.Wrap(err)
	}
	if !strings.HasPrefix(result.ConnectURL, "https://") {
		return "", fmt.Errorf("doDomain did not return a connect page")
	}
	return result.ConnectURL, nil
}
