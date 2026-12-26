package applications

import (
	"go.laravel.com/web"

	"app/models"
)

func AfterLogin(r *web.Request) *web.Response {
	application, err := Find(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if application == nil || !application.IsApplicationComplete {
		return web.RedirectRoute("applications.show")
	}
	return web.RedirectRoute("home")
}

type RedirectIncomplete struct{}

func (RedirectIncomplete) Handle(r *web.Request, next web.Next) *web.Response {
	if models.CurrentUser(r) == nil {
		return next(r)
	}
	application, err := Find(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if application == nil || !application.IsApplicationComplete {
		return web.RedirectRoute("applications.show")
	}
	return next(r)
}
