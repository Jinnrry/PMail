package http_server

import (
	"testing"

	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/dto"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/utils/password"
)

func TestHTTPMultiDomainAccountIsolation(t *testing.T) {
	oldConfig := config.Instance
	config.Instance = &config.Config{
		DbType:  config.DBTypeSQLite,
		Domain:  "pansoo.net",
		Domains: []string{"pansoo.net", "mail.echocode.pro"},
	}
	t.Cleanup(func() { config.Instance = oldConfig })

	f := newAuthFixture(t)
	if err := f.db.Sync2(&models.Email{}, &models.UserEmail{}, &models.Group{}, &models.Rule{}); err != nil {
		t.Fatal(err)
	}

	adminPansoo := models.User{Account: "admin@pansoo.net", Name: "Pansoo", Password: password.Encode("pw-pansoo"), IsAdmin: 1}
	adminEcho := models.User{Account: "admin@mail.echocode.pro", Name: "Echo", Password: password.Encode("pw-echo"), IsAdmin: 1}
	if _, err := f.db.Insert(&adminPansoo, &adminEcho); err != nil {
		t.Fatal(err)
	}

	mailPansoo := models.Email{Subject: "Pansoo Inquiry", FromAddress: "ext@test.com", To: `[{"EmailAddress":"admin@pansoo.net"}]`}
	mailEcho := models.Email{Subject: "Echocode Verification", FromAddress: "admin@mail.echocode.pro", Type: 1, To: `[{"EmailAddress":"user@qq.com"}]`}
	if _, err := f.db.Insert(&mailPansoo, &mailEcho); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Insert(
		&models.UserEmail{UserID: adminPansoo.ID, EmailID: mailPansoo.Id, Status: 0},
		&models.UserEmail{UserID: adminEcho.ID, EmailID: mailEcho.Id, Status: 1},
	); err != nil {
		t.Fatal(err)
	}

	// Unmanaged domain login is rejected
	if res := f.call(t, f.server.Client(), "/api/login", map[string]any{
		"account": "admin@unknown.example", "password": "initial-password",
	}); res.ErrorNo == 0 {
		t.Fatalf("expected unmanaged domain login failure, got %+v", res)
	}

	// Login as admin@pansoo.net and verify scoped domains & isolated mailbox
	clientPansoo := f.login(t, "admin@pansoo.net", "pw-pansoo")
	infoRes := f.call(t, clientPansoo, "/api/user/info", map[string]any{})
	if infoRes.ErrorNo != 0 {
		t.Fatalf("user/info failed: %+v", infoRes)
	}
	infoMap := infoRes.Data.(map[string]any)
	if infoMap["account"] != "admin@pansoo.net" {
		t.Fatalf("account = %v, want admin@pansoo.net", infoMap["account"])
	}
	domains := infoMap["domains"].([]any)
	if len(domains) != 1 || domains[0] != "pansoo.net" {
		t.Fatalf("domains = %v, want [pansoo.net]", domains)
	}

	// List inbox: only sees mailPansoo, never mailEcho
	listRes := f.call(t, clientPansoo, "/api/email/list", map[string]any{
		"tag": dto.SearchTag{Status: -1, Type: -1, GroupId: -1}.ToString(), "current_page": 1, "page_size": 20,
	})
	if listRes.ErrorNo != 0 {
		t.Fatalf("email/list failed: %+v", listRes)
	}
	rows := listRes.Data.(map[string]any)["list"].([]any)
	if len(rows) != 1 || int(rows[0].(map[string]any)["id"].(float64)) != mailPansoo.Id {
		t.Fatalf("pansoo email list = %+v, want only id %d", rows, mailPansoo.Id)
	}

	// Domain-scoped admin@pansoo.net must NOT read admin@mail.echocode.pro's email detail
	if detailRes := f.call(t, clientPansoo, "/api/email/detail", map[string]any{"id": mailEcho.Id}); detailRes.ErrorNo == 0 {
		t.Fatalf("expected domain-scoped admin to be denied cross-domain email detail, got %+v", detailRes)
	}

	// Domain-scoped admin@pansoo.net must NOT send using mail.echocode.pro
	if sendRes := f.call(t, clientPansoo, "/api/email/send", map[string]any{
		"from":    map[string]any{"name": "Pansoo", "email": "admin@mail.echocode.pro"},
		"to":      []map[string]any{{"name": "", "email": "ext@test.com"}},
		"subject": "Spoof",
	}); sendRes.ErrorNo == 0 {
		t.Fatalf("expected cross-domain send to be rejected, got %+v", sendRes)
	}

	// /api/user/create validates managed domain and normalizes storage account
	if badCreate := f.call(t, clientPansoo, "/api/user/create", map[string]any{
		"account": "support@evil.example", "username": "Support", "password": "pw",
	}); badCreate.ErrorNo == 0 {
		t.Fatalf("expected unmanaged domain user create to fail, got %+v", badCreate)
	}
	goodCreate := f.call(t, clientPansoo, "/api/user/create", map[string]any{
		"account": "Support@Pansoo.Net", "username": "Support", "password": "pw",
	})
	if goodCreate.ErrorNo != 0 {
		t.Fatalf("expected managed domain user create to succeed, got %+v", goodCreate)
	}
	if createdAcc := goodCreate.Data.(map[string]any)["Account"]; createdAcc != "support@pansoo.net" {
		t.Fatalf("created Account = %v, want support@pansoo.net", createdAcc)
	}
}
