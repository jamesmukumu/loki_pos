package locations

import (
	"strconv"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[access.LocationInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.SaveLocation(r, models.CurrentUser(r).ID, access.From(r).Business.ID, 0, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[access.LocationInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := strconv.ParseInt(r.PathValue("location"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	err = access.SaveLocation(r, models.CurrentUser(r).ID, access.From(r).Business.ID, id, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
