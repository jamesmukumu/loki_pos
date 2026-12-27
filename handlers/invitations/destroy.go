package invitations

import (
	"strconv"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("invitation"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	if err := access.CancelInvitation(r, models.CurrentUser(r).ID, access.From(r).Business.ID, id); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
