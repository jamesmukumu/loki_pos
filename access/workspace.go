package access

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type workspaceKey struct{}

func From(ctx context.Context) models.WorkspaceAccess {
	value, _ := ctx.Value(workspaceKey{}).(models.WorkspaceAccess)
	return value
}

func SelectedBranch(r *web.Request, actor models.WorkspaceAccess) string {
	selected, _ := r.Session().Value[string]("branch_id")
	for _, branch := range actor.Visible().Branches {
		if strconv.FormatInt(branch.ID, 10) == selected {
			return selected
		}
	}
	return "0"
}

type Workspace struct{}

func (Workspace) Handle(r *web.Request, next web.Next) *web.Response {
	businessID, err := strconv.ParseInt(r.PathValue("business"), 10, 64)
	if err != nil || businessID <= 0 {
		return web.Abort(404)
	}
	actor, err := models.LoadWorkspaceAccess(r, models.CurrentUser(r).ID, businessID)
	if err != nil {
		return web.Fail(err)
	}
	return next(r.WithContext(context.WithValue(r.Context(), workspaceKey{}, actor)))
}

func Workspaces(ctx context.Context, userID int64) ([]models.Business, error) {
	return model.Query[models.Business]().WhereEq("status", "active").WhereIn("id", db.Table("memberships").Select("business_id").WhereEq("user_id", userID).WhereEq("status", "active")).OrderBy("name").OrderBy("id").Get(ctx)
}

func Landing(r *web.Request) *web.Response {
	businesses, err := Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(businesses) == 0 {
		return web.Redirect("/admin/activation")
	}
	selected, _ := r.Session().Value[string]("business_id")
	for _, business := range businesses {
		if strconv.FormatInt(business.ID, 10) == selected {
			actor, err := models.LoadWorkspaceAccess(r, models.CurrentUser(r).ID, business.ID)
			if err != nil {
				return web.Fail(err)
			}
			if !actor.Can("staff.manage", 0) {
				return web.Redirect("/admin")
			}
			return web.Redirect("/businesses/" + selected + "/access/staff")
		}
	}
	r.Session().Put("business_id", strconv.FormatInt(businesses[0].ID, 10))
	actor, err := models.LoadWorkspaceAccess(r, models.CurrentUser(r).ID, businesses[0].ID)
	if err != nil {
		return web.Fail(err)
	}
	if !actor.Can("staff.manage", 0) {
		return web.Redirect("/admin")
	}
	return web.Redirect("/businesses/" + strconv.FormatInt(businesses[0].ID, 10) + "/access/staff")
}

func Need(r *web.Request, permission string) error {
	actor := From(r)
	if !actor.CanAny(permission) {
		return auth.Deny("You do not have access to this page.")
	}
	return nil
}

type Directory struct {
	Members         []MemberSummary         `json:"members"`
	Roles           []models.Role           `json:"roles"`
	RolePermissions []models.RolePermission `json:"role_permissions"`
	Assignments     []models.RoleAssignment `json:"assignments"`
	Branches        []models.Branch         `json:"branches"`
}
type MemberSummary struct {
	ID            int64  `json:"id,string"`
	UserID        int64  `json:"user_id,string"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	Status        string `json:"status"`
	AuthzRevision int64  `json:"authz_revision,string"`
}

// LoadDirectory overlaps only independent, authorized reads; callers never use it inside a write transaction.
func LoadDirectory(ctx context.Context, businessID int64, search, status string, page int) (Directory, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		kind        int
		members     []MemberSummary
		roles       []models.Role
		permissions []models.RolePermission
		assignments []models.RoleAssignment
		branches    []models.Branch
		err         error
	}
	results := make(chan result, 3)
	go func() {
		q := db.Table("memberships as m").Join("users as u", "u.id", "=", "m.user_id").WhereEq("m.business_id", businessID).WhereNull("u.deleted_at").WhereContainsIf(search != "", "u.email", search).WhereEqIf(status != "", "m.status", status).OrderBy("m.id").Offset((page-1)*25).Limit(26).Select("m.id", "m.user_id", "u.name", "u.email", "m.status", "m.authz_revision")
		items, err := q.Get[MemberSummary](ctx)
		results <- result{kind: 0, members: items, err: err}
	}()
	go func() {
		roles, err := model.Query[models.Role]().WhereEq("business_id", businessID).OrderBy("name").OrderBy("id").Get(ctx)
		var permissions []models.RolePermission
		if err == nil {
			permissions, err = model.Query[models.RolePermission]().WhereEq("business_id", businessID).Get(ctx)
		}
		results <- result{kind: 1, roles: roles, permissions: permissions, err: err}
	}()
	go func() {
		branches, err := model.Query[models.Branch]().WhereEq("business_id", businessID).OrderBy("name").OrderBy("id").Get(ctx)
		results <- result{kind: 2, branches: branches, err: err}
	}()
	var data Directory
	var firstErr error
	for range 3 {
		item := <-results
		if item.err != nil && firstErr == nil {
			firstErr = item.err
			cancel()
		}
		switch item.kind {
		case 0:
			data.Members = item.members
		case 1:
			data.Roles = item.roles
			data.RolePermissions = item.permissions
		case 2:
			data.Branches = item.branches
		}
	}
	if firstErr != nil {
		return data, firstErr
	}
	ids := make([]int64, 0, len(data.Members))
	for _, member := range data.Members {
		ids = append(ids, member.ID)
	}
	assignments, err := model.Query[models.RoleAssignment]().WhereEq("business_id", businessID).WhereIn("membership_id", ids).Get(ctx)
	data.Assignments = assignments
	return data, err
}
