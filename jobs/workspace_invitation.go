package jobs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/models"
)

type SendWorkspaceInvitation struct {
	InvitationID   int64
	EncryptedToken string
}

func (j SendWorkspaceInvitation) Handle(ctx context.Context) error {
	item, err := model.Find[models.Invitation](ctx, j.InvitationID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if item.Status != "pending" || !item.ExpiresAt.After(date.Now(ctx)) {
		return nil
	}
	token, err := crypt.DecryptString(ctx, j.EncryptedToken)
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(token))
	if hex.EncodeToString(sum[:]) != item.TokenDigest {
		return nil
	}
	member, err := model.Find[models.Membership](ctx, item.InvitedBy)
	if err != nil {
		return err
	}
	actor, err := models.LoadWorkspaceAccess(ctx, member.UserID, item.BusinessID)
	if err != nil || !actor.Can("staff.manage", 0) {
		_, updateErr := db.Table("invitations").WhereEq("id", item.ID).Update(ctx, db.Values{"delivery_status": "blocked"})
		return updateErr
	}
	link := strings.TrimRight(config.From(ctx).App.URL, "/") + "/invitations/" + token
	err = mail.To(mail.Addr(item.Email)).Send(ctx, mail.Message{Subject: "Join " + actor.Business.Name + " on LokiPOS", Text: fmt.Sprintf("You have been invited to %s. Accept within 48 hours: %s\nIf you were not expecting this invitation, ignore it.", actor.Business.Name, link)})
	status := "sent"
	if err != nil {
		status = "failed"
	}
	_, updateErr := db.Table("invitations").WhereEq("id", item.ID).WhereEq("token_digest", item.TokenDigest).Update(ctx, db.Values{"delivery_status": status})
	if err != nil {
		return err
	}
	return updateErr
}
