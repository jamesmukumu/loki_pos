package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ResetQuery struct {
	Email string `json:"email"`
}

func Edit(r *web.Request) *web.Response {
	query, err := r.Query[ResetQuery]()
	if err != nil {
		return web.Fail(err)
	}
	token := r.PathValue("token")
	user, err := auth.ValidateResetToken[models.User](r, query.Email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "status", "This password reset link is invalid or has expired. Request a new one.")
		return web.RedirectRoute("password.request")
	}
	return inertia.Render("Auth/ResetPassword", inertia.Props{"token": token, "email": query.Email})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Your password has been reset. You can now log in.")
	return web.RedirectRoute("login")
}

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}
