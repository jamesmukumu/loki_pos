package branches

import (
	"strconv"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[access.BranchInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.SaveBranch(r, models.CurrentUser(r).ID, access.From(r).Business.ID, 0, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[access.BranchInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := strconv.ParseInt(r.PathValue("branch"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	err = access.SaveBranch(r, models.CurrentUser(r).ID, access.From(r).Business.ID, id, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
