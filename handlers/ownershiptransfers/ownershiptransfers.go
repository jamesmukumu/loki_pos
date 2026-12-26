package ownershiptransfers

import (
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type TransferInput struct {
	MembershipID int64  `json:"membership_id,string"`
	Reason       string `json:"reason"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[TransferInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := access.TransferOwnership(r, models.CurrentUser(r).ID, access.From(r).Business.ID, form.MembershipID, form.Reason); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
