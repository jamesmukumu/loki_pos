package applicationsteps

import (
	"go.laravel.com/web"

	"app/applications"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	userID := models.CurrentUser(r).ID
	switch r.PathValue("step") {
	case "1":
		form, err := r.Validate[applications.Business]()
		if err != nil {
			return web.Fail(err)
		}
		if err := applications.SaveBusiness(r, userID, form); err != nil {
			return web.Fail(err)
		}
	case "2":
		form, err := r.Validate[applications.Operations]()
		if err != nil {
			return web.Fail(err)
		}
		if err := applications.SaveOperations(r, userID, form); err != nil {
			return web.Fail(err)
		}
	default:
		return web.Abort(404)
	}
	return web.RedirectRoute("applications.show")
}
