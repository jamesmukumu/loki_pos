package applications

import (
	"app/access"
	"go.laravel.com/web"

	"app/models"
)

func AfterLogin(r *web.Request) *web.Response {
	if token, ok := r.Session().Value[string]("pending_invitation"); ok && token != "" {
		if _, err := access.FindInvitation(r, token); err == nil {
			return web.Redirect("/invitations/" + token)
		}
		r.Session().Put("pending_invitation", "")
	}
	workspaces, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(workspaces) > 0 {
		return web.Redirect("/admin")
	}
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
	workspaces, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(workspaces) > 0 {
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
