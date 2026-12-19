package email

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Jinnrry/pmail/consts"
	"github.com/Jinnrry/pmail/db"
	"github.com/Jinnrry/pmail/dto/response"
	"github.com/Jinnrry/pmail/models"
	accountutil "github.com/Jinnrry/pmail/utils/account"
	"github.com/Jinnrry/pmail/utils/context"
	"xorm.io/xorm"
)

// SaveDraft never schedules delivery or runs outgoing hooks. Only drafts created
// by this user through the web editor may be overwritten.
func SaveDraft(ctx *context.Context, w http.ResponseWriter, req *http.Request) {
	var args struct {
		sendRequest
		ID int `json:"id"`
	}
	if json.NewDecoder(req.Body).Decode(&args) != nil {
		response.NewErrorResponse(response.ParamsError, "Invalid draft", "").FPrint(w)
		return
	}
	local, domain, bound, err := accountutil.Parse(args.From.Email)
	if err != nil || !bound || !accountutil.CanSendAs(ctx.UserAccount, ctx.IsAdmin, local, domain) {
		response.NewErrorResponse(response.ParamsError, "Invalid sender", "").FPrint(w)
		return
	}
	msg, err := args.message(ctx)
	if err != nil {
		response.NewErrorResponse(response.ParamsError, "Invalid attachment", "").FPrint(w)
		return
	}
	draft := outgoingModel(ctx, msg)
	draft.Type = consts.EmailTypeReceive // PMail's Drafts tag uses type 0 and mailbox status 4.
	draft.Status = consts.EmailStatusDrafts
	_, err = db.Instance.Transaction(func(tx *xorm.Session) (any, error) {
		if args.ID == 0 {
			if _, err := tx.Insert(&draft); err != nil {
				return nil, err
			}
			_, err := tx.Insert(&models.UserEmail{UserID: ctx.UserID, EmailID: draft.Id, Status: consts.EmailStatusDrafts, IsRead: 1})
			return nil, err
		}
		var existing models.Email
		found, err := tx.Table("email").Where("id=? AND send_user_id=? AND status=? AND id IN (SELECT email_id FROM user_email WHERE user_id=? AND status=?)", args.ID, ctx.UserID, consts.EmailStatusDrafts, ctx.UserID, consts.EmailStatusDrafts).Get(&existing)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, errors.New("draft unavailable")
		}
		draft.Id = existing.Id
		_, err = tx.ID(existing.Id).Cols("subject", "from_name", "from_address", "to", "cc", "bcc", "text", "html", "sender", "attachments", "send_date", "in_reply_to", "msg_references").Update(&draft)
		return nil, err
	})
	if err != nil {
		response.NewErrorResponse(response.ServerError, "Unable to save draft", "").FPrint(w)
		return
	}
	response.NewSuccessResponse(draft.Id).FPrint(w)
}
