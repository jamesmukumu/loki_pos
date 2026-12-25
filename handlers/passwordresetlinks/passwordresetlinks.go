package passwordresetlinks

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Create(r *web.Request) *web.Response { return inertia.Render("Auth/ForgotPassword") }

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ResetLink]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "If that email has an account, we've sent it a reset link.")
	return web.RedirectRoute("password.request")
}

type ResetLink struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ResetLink) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}
