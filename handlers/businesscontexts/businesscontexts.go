package businesscontexts

import (
	"strconv"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type ContextInput struct {
	BusinessID int64 `json:"business_id,string"`
	BranchID   int64 `json:"branch_id,string"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[ContextInput]()
	if err != nil {
		return web.Fail(err)
	}
	actor, err := models.LoadWorkspaceAccess(r, models.CurrentUser(r).ID, form.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	if form.BranchID != 0 {
		allowed := false
		for _, branch := range actor.Visible().Branches {
			if branch.ID == form.BranchID {
				allowed = true
				break
			}
		}
		if !allowed {
			return web.Abort(404)
		}
	}
	r.Session().Put("business_id", strconv.FormatInt(form.BusinessID, 10))
	r.Session().Put("branch_id", strconv.FormatInt(form.BranchID, 10))
	return web.Redirect("/admin")
}
func Show(r *web.Request) *web.Response { return access.Landing(r) }
