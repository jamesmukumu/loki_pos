package pendingactions

import (
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type Filters struct {
	Page     int    `json:"page"`
	Category string `json:"category"`
}

func Index(r *web.Request) *web.Response {
	businesses, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(businesses) == 0 {
		filters, err := r.Query[Filters]()
		if err != nil {
			return web.Fail(err)
		}
		if filters.Category != "" && filters.Category != "invitations" && filters.Category != "approvals" && filters.Category != "setup" && filters.Category != "inventory" {
			return web.Abort(422)
		}
		href, description := "/applications", "Complete your application to create a workspace."
		application, err := model.Query[models.Application]().WhereEq("users_id", models.CurrentUser(r).ID).First(r)
		if err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
		if application.IsApplicationComplete {
			href = "/admin/activation"
			description = "Create your business, first branch and owner access."
		}
		summary := access.ActionSummary{Total: 1, Counts: map[string]int64{"setup": 1}, Page: 1, GeneratedAt: date.Now(r), Items: []access.PendingAction{{Key: "workspace-setup", Category: "setup", Title: "Set up your workspace", Description: description, CreatedAt: date.Now(r), Href: href, Label: "Continue setup", Severity: "attention"}}}
		if filters.Category != "" && filters.Category != "setup" && filters.Category != "inventory" {
			summary.Total = 0
			summary.Items = []access.PendingAction{}
		}
		return inertia.Render("Admin/Actions", inertia.Props{"businesses": businesses, "action_summary": summary, "action_category": filters.Category})
	}
	selected, _ := r.Session().Value[string]("business_id")
	for _, business := range businesses {
		if strconv.FormatInt(business.ID, 10) == selected {
			return web.Redirect("/businesses/" + selected + "/actions")
		}
	}
	return web.Redirect("/businesses/" + strconv.FormatInt(businesses[0].ID, 10) + "/actions")
}

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.Page > 10000 || (filters.Category != "" && filters.Category != "invitations" && filters.Category != "approvals" && filters.Category != "setup" && filters.Category != "inventory") {
		return web.Abort(422)
	}
	actor := access.From(r)
	branchID, _ := strconv.ParseInt(access.SelectedBranch(r, actor), 10, 64)
	summary, err := access.LoadActions(r, actor, branchID, filters.Page, 25, filters.Category)
	if err != nil {
		return web.Fail(err)
	}
	businesses, err := access.Workspaces(r, actor.Membership.UserID)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Put("business_id", strconv.FormatInt(actor.Business.ID, 10))
	return inertia.Render("Admin/Actions", inertia.Props{"workspace": actor.Visible(), "businesses": businesses, "active_branch_id": access.SelectedBranch(r, actor), "action_summary": summary, "action_category": filters.Category})
}

func Summary(r *web.Request) *web.Response {
	actor := access.From(r)
	branchID, _ := strconv.ParseInt(access.SelectedBranch(r, actor), 10, 64)
	summary, err := access.LoadActions(r, actor, branchID, 1, 5, "")
	if err != nil {
		return web.Fail(err)
	}
	progress, err := access.GuideProgress(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	dashboardProgress, err := access.GuideProgressFor(r, actor, access.DashboardGuide)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"summary": summary, "guide_progress": progress, "dashboard_guide_progress": dashboardProgress}).WithHeader("Cache-Control", "no-store")
}
