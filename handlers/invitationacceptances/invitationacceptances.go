package invitationacceptances

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	invitation, err := access.FindInvitation(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Put("pending_invitation", r.PathValue("token"))
	business, err := model.Find[models.Business](r, invitation.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Invitation", inertia.Props{"invitation": invitation, "business_name": business.Name, "token": r.PathValue("token")})
}
func Store(r *web.Request) *web.Response {
	form, err := r.Bind[access.AcceptanceInput]()
	if err != nil {
		return web.Fail(err)
	}
	var userID int64
	if current := models.CurrentUser(r); current != nil {
		userID = current.ID
	}
	user, member, err := access.AcceptInvitation(r, userID, r.PathValue("token"), form)
	if err != nil {
		return web.Fail(err)
	}
	if userID == 0 {
		if err := auth.Login(r, &user, false); err != nil {
			return web.Fail(err)
		}
	}
	r.Session().Put("business_id", strconv.FormatInt(member.BusinessID, 10))
	r.Session().Put("pending_invitation", "")
	return web.Redirect("/admin")
}
