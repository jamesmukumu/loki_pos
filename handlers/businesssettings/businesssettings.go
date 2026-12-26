package businesssettings

import (
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[access.BusinessInput]()
	if err != nil {
		return web.Fail(err)
	}
	err = access.SaveBusiness(r, models.CurrentUser(r).ID, access.From(r).Business.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
