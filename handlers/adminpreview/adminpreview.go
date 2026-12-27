package adminpreview

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	businesses, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"businesses": businesses}
	selected, _ := r.Session().Value[string]("business_id")
	for _, business := range businesses {
		if selected == strconv.FormatInt(business.ID, 10) {
			actor, err := models.LoadWorkspaceAccess(r, models.CurrentUser(r).ID, business.ID)
			if err != nil {
				return web.Fail(err)
			}
			props["workspace"] = actor.Visible()
			props["active_branch_id"] = access.SelectedBranch(r, actor)
			return inertia.Render("Admin/Inventory", props)
		}
	}
	if len(businesses) > 0 {
		actor, err := models.LoadWorkspaceAccess(r, models.CurrentUser(r).ID, businesses[0].ID)
		if err != nil {
			return web.Fail(err)
		}
		props["workspace"] = actor.Visible()
		props["active_branch_id"] = access.SelectedBranch(r, actor)
	}
	return inertia.Render("Admin/Inventory", props)
}
