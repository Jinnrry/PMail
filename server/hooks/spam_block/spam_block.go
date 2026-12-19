package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Jinnrry/pmail/dto/parsemail"
	"github.com/Jinnrry/pmail/hooks/framework"
	"github.com/Jinnrry/pmail/hooks/spam_block/tools"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/utils/context"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cast"
)

type SpamBlock struct {
	mu  sync.RWMutex
	cfg SpamBlockConfig
	hc  *http.Client
}

func (s *SpamBlock) SendBefore(ctx *context.Context, email *parsemail.Email) {

}

func (s *SpamBlock) SendAfter(ctx *context.Context, email *parsemail.Email, err map[string]error) {

}

func (s *SpamBlock) ReceiveParseBefore(ctx *context.Context, email *[]byte) {

}

// GetName 获取插件名称
func (s *SpamBlock) GetName(ctx *context.Context) string {
	return "SpamBlock"
}

//go:embed static/index.html
var index string

var settingsPage = template.Must(template.New("SpamBlock").Parse(index))

//go:embed static/jquery.js
var jquery string

// SettingsHtml 插件页面
func (s *SpamBlock) SettingsHtml(ctx *context.Context, url string, requestData string) string {

	if strings.Contains(url, "jquery.js") {
		return jquery
	}

	if strings.Contains(url, "index.html") {
		view := struct {
			Admin  bool
			Config SpamBlockConfig
		}{Admin: ctx.IsAdmin}
		if view.Admin {
			s.mu.RLock()
			view.Config = s.cfg
			s.mu.RUnlock()
		}
		var page strings.Builder
		if err := settingsPage.Execute(&page, view); err != nil {
			log.WithContext(ctx).Errorf("Render SpamBlock settings: %v", err)
			return "Unable to load SpamBlock settings."
		}
		return page.String()
	}
	if !ctx.IsAdmin {
		return "No Access Privileges"
	}

	var cfg SpamBlockConfig
	var tempCfg map[string]string
	err := json.Unmarshal([]byte(requestData), &tempCfg)
	if err != nil {
		return err.Error()
	}
	cfg.ApiURL = tempCfg["url"]
	cfg.ModelVersion = tempCfg["modelVersion"]
	if cfg.ModelVersion != "" && cfg.ModelVersion != "v1" && cfg.ModelVersion != "v2" {
		return "模型版本无效"
	}
	cfg.Threshold, err = cast.ToFloat64E(tempCfg["threshold"])
	if err != nil || math.IsNaN(cfg.Threshold) || cfg.Threshold < 0 || cfg.Threshold > 100 {
		return "阈值必须在 0 到 100 之间"
	}
	cfg.ApiTimeout = cast.ToInt(tempCfg["timeout"])
	if cfg.ApiTimeout <= 0 {
		cfg.ApiTimeout = 3000
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err = saveConfig(cfg)
	if err != nil {
		return err.Error()
	}

	s.cfg = cfg
	s.hc = modelClient(cfg)

	return "success"

}

type ModelResponse struct {
	Predictions [][]*float64 `json:"predictions"`
}

func requestBody(email *parsemail.Email, version string) ([]byte, error) {
	var item any
	switch version {
	case "v2":
		var from, reply string
		if email.From != nil {
			from = email.From.EmailAddress
		}
		if len(email.ReplyTo) > 0 && email.ReplyTo[0] != nil {
			reply = email.ReplyTo[0].EmailAddress
		}
		item = tools.Instance(email.Subject, string(email.HTML), string(email.Text), from, reply, email.Size, len(email.Attachments))
	case "", "v1":
		// Keep the legacy wire format and preprocessing for existing installations.
		content := tools.Trim(tools.TrimHtml(string(email.HTML)))
		if content == "" {
			content = tools.Trim(string(email.Text))
		}
		item = map[string][]string{"token": {email.Subject + " " + content}}
	default:
		return nil, fmt.Errorf("unknown model version")
	}
	return json.Marshal(map[string]any{"instances": []any{item}})
}

func infer(hc *http.Client, cfg SpamBlockConfig, email *parsemail.Email) (int, float64, error) {
	payload, err := requestBody(email, cfg.ModelVersion)
	if err != nil {
		return 0, 0, err
	}
	resp, err := hc.Post(cfg.ApiURL, "application/json", bytes.NewReader(payload))
	if err != nil {
		return 0, 0, fmt.Errorf("model request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("model HTTP %d", resp.StatusCode)
	}
	const limit = 4096
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	var result ModelResponse
	if err != nil || len(body) > limit || json.Unmarshal(body, &result) != nil ||
		len(result.Predictions) != 1 || len(result.Predictions[0]) != 3 {
		return 0, 0, fmt.Errorf("invalid model response")
	}
	var best int
	var score, sum float64
	for i, p := range result.Predictions[0] {
		if p == nil || *p < 0 || *p > 1 {
			return 0, 0, fmt.Errorf("invalid model score")
		}
		sum += *p
		if *p > score {
			best, score = i, *p
		}
	}
	if cfg.ModelVersion == "v2" && math.Abs(sum-1) > 1e-4 {
		return 0, 0, fmt.Errorf("invalid probability sum")
	}
	return best, score, nil
}

func (s *SpamBlock) ReceiveParseAfter(ctx *context.Context, email *parsemail.Email) {
	s.mu.RLock()
	cfg, hc := s.cfg, s.hc
	s.mu.RUnlock()
	if cfg.ApiURL == "" {
		return
	}
	predicted, score, err := infer(hc, cfg, email)
	if err != nil {
		log.WithContext(ctx).Errorf("Spam check: %v", err)
		return
	}
	log.WithContext(ctx).Infof("Spam check class=%d score=%.4f", predicted, score)
	if score > cfg.Threshold/100 {
		switch predicted {
		case 1:
			email.Status = 5
		case 2:
			email.Status = 3
		}
	}
}

func (s *SpamBlock) ReceiveSaveAfter(ctx *context.Context, email *parsemail.Email, ue []*models.UserEmail) {

}

type SpamBlockConfig struct {
	ModelVersion string  `json:"modelVersion,omitempty"`
	ApiURL       string  `json:"apiURL"`
	ApiTimeout   int     `json:"apiTimeout"` // 单位毫秒
	Threshold    float64 `json:"threshold"`
}

func modelClient(cfg SpamBlockConfig) *http.Client {
	return &http.Client{Timeout: time.Duration(cfg.ApiTimeout) * time.Millisecond,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func NewSpamBlockHook() *SpamBlock {

	pluginConfig := SpamBlockConfig{Threshold: 20}
	if _, err := os.Stat("./plugins/spam_block_config.json"); err == nil {
		cfgData, err := os.ReadFile("./plugins/spam_block_config.json")
		if err == nil {
			json.Unmarshal(cfgData, &pluginConfig)
		}
	}

	if pluginConfig.ApiTimeout == 0 {
		pluginConfig.ApiTimeout = 3000
	}

	return &SpamBlock{
		cfg: pluginConfig,
		hc:  modelClient(pluginConfig),
	}
}

func saveConfig(cfg SpamBlockConfig) error {
	data, _ := json.Marshal(cfg)
	err := os.WriteFile("./plugins/spam_block_config.json", data, 0600)
	return err
}

func main() {
	log.Infof("SpamBlockPlug Star Success")
	instance := NewSpamBlockHook()
	if instance == nil {
		return
	}
	framework.CreatePlugin("spam_block", instance).Run()
}
