package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type PermissionGrant struct {
	Key      string `json:"key"`
	BranchID int64  `json:"branch_id,string"`
}

type WorkspaceAccess struct {
	Business   Business          `json:"business"`
	Membership Membership        `json:"membership"`
	Grants     []PermissionGrant `json:"grants"`
	Branches   []Branch          `json:"branches"`
	Owner      bool              `json:"owner"`
}

func (a WorkspaceAccess) Visible() WorkspaceAccess {
	visible := a
	visible.Branches = []Branch{}
	for _, branch := range a.Branches {
		allowed := a.CanAny("inventory.view_other_branches")
		for _, grant := range a.Grants {
			if grant.BranchID == 0 || grant.BranchID == branch.ID {
				allowed = true
				break
			}
		}
		if allowed {
			visible.Branches = append(visible.Branches, branch)
		}
	}
	return visible
}

func (a WorkspaceAccess) Can(permission string, branchID int64) bool {
	if a.Membership.Status != "active" || a.Business.Status != "active" {
		return false
	}
	if branchID != 0 {
		active := false
		for _, branch := range a.Branches {
			if branch.ID == branchID && branch.Status == "active" {
				active = true
				break
			}
		}
		if !active {
			return false
		}
	}
	for _, grant := range a.Grants {
		if grant.Key == permission && (grant.BranchID == 0 || branchID != 0 && grant.BranchID == branchID) {
			return true
		}
	}
	return false
}

func (a WorkspaceAccess) CanAny(permission string) bool {
	if a.Can(permission, 0) {
		return true
	}
	for _, branch := range a.Branches {
		if a.Can(permission, branch.ID) {
			return true
		}
	}
	return false
}

func LoadWorkspaceAccess(ctx context.Context, userID, businessID int64) (WorkspaceAccess, error) {
	var result WorkspaceAccess
	business, err := model.Query[Business]().WhereEq("id", businessID).WhereEq("status", "active").First(ctx)
	if db.IsNotFound(err) {
		return result, auth.DenyAsNotFound()
	}
	if err != nil {
		return result, err
	}
	member, err := model.Query[Membership]().WhereEq("business_id", businessID).WhereEq("user_id", userID).WhereEq("status", "active").First(ctx)
	if db.IsNotFound(err) {
		return result, auth.DenyAsNotFound()
	}
	if err != nil {
		return result, err
	}
	grants, err := db.Table("role_assignments as a").Join("roles as r", "r.id", "=", "a.role_id").Join("role_permissions as p", "p.role_id", "=", "r.id").
		WhereEq("a.business_id", businessID).WhereEq("r.business_id", businessID).WhereEq("p.business_id", businessID).WhereEq("a.membership_id", member.ID).
		Select("p.permission_key as key", "a.branch_id").Get[PermissionGrant](ctx)
	if err != nil {
		return result, err
	}
	ownerCount, err := db.Table("role_assignments as a").Join("roles as r", "r.id", "=", "a.role_id").WhereEq("a.business_id", businessID).WhereEq("r.business_id", businessID).WhereEq("a.membership_id", member.ID).WhereEq("a.branch_id", 0).WhereEq("r.is_owner", true).Count(ctx)
	if err != nil {
		return result, err
	}
	branches, err := model.Query[Branch]().WhereEq("business_id", businessID).WhereEq("status", "active").OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return result, err
	}
	result = WorkspaceAccess{Business: business, Membership: member, Grants: grants, Branches: branches, Owner: ownerCount > 0}
	return result, nil
}

func WorkspacePermission(businessID int64, permission string, branchID int64) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		access, err := LoadWorkspaceAccess(ctx, user.ID, businessID)
		if err != nil {
			return err
		}
		return auth.Allow(access.Can(permission, branchID))
	}
}
