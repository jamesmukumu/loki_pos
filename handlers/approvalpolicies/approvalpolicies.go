package approvalpolicies

import (
	"strconv"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[access.PolicyInput]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := strconv.ParseInt(r.PathValue("policy"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	err = access.SaveApprovalPolicy(r, models.CurrentUser(r).ID, access.From(r).Business.ID, id, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
