package profiles

import (
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type Details struct {
	ID          int64     `json:"id,string"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
}

func Show(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	businesses, err := access.Workspaces(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"profile": Details{ID: user.ID, Name: user.Name, Email: user.Email, PhoneNumber: user.PhoneNumber, CreatedAt: user.CreatedAt}, "can_edit_profile": false, "businesses": businesses}
	if len(businesses) > 0 {
		selected, _ := r.Session().Value[string]("business_id")
		business := businesses[0]
		for _, candidate := range businesses {
			if strconv.FormatInt(candidate.ID, 10) == selected {
				business = candidate
				break
			}
		}
		actor, err := models.LoadWorkspaceAccess(r, user.ID, business.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["workspace"] = actor.Visible()
		props["active_branch_id"] = access.SelectedBranch(r, actor)
		props["can_edit_profile"] = access.CanEditProfile(actor)
	}
	return inertia.Render("Admin/Profile", props)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[access.ProfileInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := access.SaveProfile(r, models.CurrentUser(r).ID, access.From(r).Business.ID, form); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/profile").With("status", "Profile updated successfully.")
}
