package imap_server

import (
	"github.com/Jinnrry/pmail/db"
	accountutil "github.com/Jinnrry/pmail/utils/account"
	"github.com/Jinnrry/pmail/utils/password"
	"github.com/emersion/go-imap/v2"
	log "github.com/sirupsen/logrus"
)

func (s *serverSession) Login(username, pwd string) error {
	user, err := accountutil.FindActiveUserForLogin(db.Instance, username)
	if err != nil {
		log.WithContext(s.ctx).Errorf("%+v", err)
	}

	encodePwd := password.Encode(pwd)
	if user != nil && user.ID > 0 && user.Password == encodePwd {
		s.status = AUTHORIZED

		s.ctx.UserID = user.ID
		s.ctx.UserName = user.Name
		s.ctx.UserAccount = user.Account
		log.WithContext(s.ctx).Debug("Login successful")

		return nil
	}

	log.WithContext(s.ctx).Info("user not found")
	return &imap.Error{
		Type: imap.StatusResponseTypeNo,
		Code: imap.ResponseCodeAuthenticationFailed,
		Text: "Invalid credentials (Failure)",
	}
}
