package invitations

import (
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[access.InvitationInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.Invite(r, models.CurrentUser(r).ID, access.From(r).Business.ID, 0, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
