package invitationresends

import (
	"strconv"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[access.InvitationInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := strconv.ParseInt(r.PathValue("invitation"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	err = access.Invite(r, models.CurrentUser(r).ID, access.From(r).Business.ID, id, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
