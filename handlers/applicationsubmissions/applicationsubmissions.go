package applicationsubmissions

import (
	"go.laravel.com/web"

	"app/applications"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[applications.Submission]()
	if err != nil {
		return web.Fail(err)
	}
	if err := applications.Submit(r, models.CurrentUser(r).ID, form); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("applications.complete")
}
