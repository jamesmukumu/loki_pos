package applicationcompletions

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	application, err := model.Query[models.Application]().WhereEq("users_id", models.CurrentUser(r).ID).With("plan").First(r)
	if db.IsNotFound(err) {
		return web.RedirectRoute("applications.show")
	}
	if err != nil {
		return web.Fail(err)
	}
	if !application.IsApplicationComplete {
		return web.RedirectRoute("applications.show")
	}
	return inertia.Render("Applications/Complete", inertia.Props{"application": application})
}
