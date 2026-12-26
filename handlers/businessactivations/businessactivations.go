package businessactivations

import (
	"strconv"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[access.Activation]()
	if err != nil {
		return web.Fail(err)
	}
	business, err := access.Activate(r, models.CurrentUser(r).ID, form)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Put("business_id", strconv.FormatInt(business.ID, 10))
	return web.Redirect("/businesses/" + strconv.FormatInt(business.ID, 10) + "/access/staff")
}
