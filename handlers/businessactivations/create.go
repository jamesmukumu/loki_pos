package businessactivations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/applications"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	businesses, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	application, err := applications.Find(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Activation", inertia.Props{"businesses": businesses, "application": application})
}
