package approvals

import (
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[access.ApprovalInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.RequestApproval(r, models.CurrentUser(r).ID, access.From(r).Business.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
