package controllers

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/Jinnrry/pmail/config"
	"github.com/Jinnrry/pmail/dto/response"
	"github.com/Jinnrry/pmail/services/domain"
	"github.com/Jinnrry/pmail/utils/context"
	log "github.com/sirupsen/logrus"
)

// GetDNSRecords 返回所有域名需要配置的 DNS 记录，仅管理员可用
func GetDNSRecords(ctx *context.Context, w http.ResponseWriter, req *http.Request) {
	if !ctx.IsAdmin {
		response.NewErrorResponse(response.NoAccessPrivileges, "No Access Privileges", "").FPrint(w)
		return
	}

	records, err := domain.GetDNSSettings(ctx, config.Instance, config.Instance.Domains)
	if err != nil {
		response.NewErrorResponse(response.ServerError, err.Error(), "").FPrint(w)
		return
	}

	response.NewSuccessResponse(records).FPrint(w)
}

// DodomainStatus tells the DNS records page whether to show the doDomain button.
func DodomainStatus(ctx *context.Context, w http.ResponseWriter, req *http.Request) {
	if !ctx.IsAdmin {
		response.NewErrorResponse(response.NoAccessPrivileges, "No Access Privileges", "").FPrint(w)
		return
	}

	response.NewSuccessResponse(map[string]bool{"enabled": config.Instance.DodomainSecretKey != ""}).FPrint(w)
}

type dodomainConnectRequest struct {
	Domain    string `json:"domain"`
	ReturnURL string `json:"returnUrl"`
}

// DodomainConnect sends the DNS records of one domain to doDomain and returns the page to open.
func DodomainConnect(ctx *context.Context, w http.ResponseWriter, req *http.Request) {
	if !ctx.IsAdmin {
		response.NewErrorResponse(response.NoAccessPrivileges, "No Access Privileges", "").FPrint(w)
		return
	}

	var reqData dodomainConnectRequest
	if err := json.NewDecoder(req.Body).Decode(&reqData); err != nil {
		response.NewErrorResponse(response.ParamsError, err.Error(), "").FPrint(w)
		return
	}

	returnURL := domain.SameHostReturnURL(reqData.ReturnURL, req.Host)

	cfg := config.Instance
	if cfg.DodomainSecretKey == "" || !slices.Contains(cfg.Domains, reqData.Domain) {
		response.NewErrorResponse(response.ParamsError, "doDomain is not set up for this domain", "").FPrint(w)
		return
	}

	records, err := domain.GetDNSSettings(ctx, cfg, []string{reqData.Domain})
	if err != nil {
		response.NewErrorResponse(response.ServerError, err.Error(), "").FPrint(w)
		return
	}

	connectURL, err := domain.CreateDodomainSession(cfg.DodomainSecretKey, reqData.Domain, records[reqData.Domain], returnURL)
	if err != nil {
		log.WithContext(ctx).Errorf("doDomain: %v", err)
		response.NewErrorResponse(response.ServerError, err.Error(), "").FPrint(w)
		return
	}

	response.NewSuccessResponse(map[string]string{"url": connectURL}).FPrint(w)
}
