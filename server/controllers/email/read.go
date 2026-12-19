package email

import (
	"encoding/json"
	"net/http"

	"github.com/Jinnrry/pmail/db"
	"github.com/Jinnrry/pmail/dto/response"
	"github.com/Jinnrry/pmail/models"
	"github.com/Jinnrry/pmail/utils/context"
)

type flagsRequest struct {
	IDs     []int `json:"ids"`
	Unread  bool  `json:"unread"`
	Starred bool  `json:"starred"`
}

func MarkRead(ctx *context.Context, w http.ResponseWriter, req *http.Request) {
	updateFlag(ctx, w, req, "is_read")
}
func Star(ctx *context.Context, w http.ResponseWriter, req *http.Request) {
	updateFlag(ctx, w, req, "starred")
}

func updateFlag(ctx *context.Context, w http.ResponseWriter, req *http.Request, column string) {
	var args flagsRequest
	if json.NewDecoder(req.Body).Decode(&args) != nil || len(args.IDs) == 0 {
		response.NewErrorResponse(response.ParamsError, "Invalid message IDs", "").FPrint(w)
		return
	}
	value := 0
	if (column == "is_read" && !args.Unread) || (column == "starred" && args.Starred) {
		value = 1
	}
	_, err := db.Instance.Table(&models.UserEmail{}).Where("user_id=?", ctx.UserID).In("email_id", args.IDs).Update(map[string]any{column: value})
	if err != nil {
		response.NewErrorResponse(response.ServerError, "Update failed", "").FPrint(w)
		return
	}
	response.NewSuccessResponse("success").FPrint(w)
}

func Counts(ctx *context.Context, w http.ResponseWriter, req *http.Request) {
	var rows []struct {
		GroupId int `xorm:"group_id" json:"group_id"`
		Status  int `json:"status"`
		Total   int `json:"total"`
	}
	err := db.Instance.SQL("SELECT group_id,status,count(*) as total FROM user_email WHERE user_id=? AND (status=4 OR (is_read=0 AND status IN (0,5))) GROUP BY group_id,status", ctx.UserID).Find(&rows)
	if err != nil {
		response.NewErrorResponse(response.ServerError, "Count failed", "").FPrint(w)
		return
	}
	response.NewSuccessResponse(rows).FPrint(w)
}
