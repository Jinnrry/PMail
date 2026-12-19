package http_server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/controllers"
	"github.com/Jinnrry/pmail/dto/response"
	"github.com/Jinnrry/pmail/signal"
)

func TestManualSSLSetupFinishesResponseBeforeShutdown(t *testing.T) {
	oldRoot, oldInit, oldServer := config.ROOT_PATH, config.IsInit, setupServer
	config.ROOT_PATH, config.IsInit = t.TempDir()+string(filepath.Separator), false
	t.Cleanup(func() {
		config.ROOT_PATH, config.IsInit, setupServer = oldRoot, oldInit, oldServer
	})

	// Keep the success response in net/http's buffer until shutdown starts.
	closing := make(chan struct{})
	handler := contextIterceptor(controllers.Setup)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
		select {
		case <-closing:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(server.Close)
	setupServer = server.Config
	setupServer.RegisterOnShutdown(func() { close(closing) })

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		select {
		case <-signal.InitChan:
			SetupStop()
		case <-t.Context().Done():
		}
	}()
	t.Cleanup(func() { <-stopped })

	certDir, err := filepath.Abs("../../config/ssl")
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(certDir, "private.key")
	crtPath := filepath.Join(certDir, "public.crt")
	body, err := json.Marshal(map[string]string{
		"action": "set", "step": "ssl", "ssl_type": config.SSLTypeUser,
		"key_path": keyPath, "crt_path": crtPath,
	})
	if err != nil {
		t.Fatal(err)
	}
	client := server.Client()
	client.Timeout = 5 * time.Second
	res, err := client.Post(server.URL+"/api/setup", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var result response.Response
	if err := json.Unmarshal(data, &result); err != nil || res.StatusCode != http.StatusOK || result.ErrorNo != 0 || result.Data != "Succ" {
		t.Fatalf("incomplete setup response: status=%d body=%q err=%v", res.StatusCode, data, err)
	}
	cfg, err := config.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.IsInit || cfg.SSLType != config.SSLTypeUser || cfg.SSLPrivateKeyPath != keyPath || cfg.SSLPublicKeyPath != crtPath {
		t.Fatal("manual SSL setup was not saved")
	}
}
