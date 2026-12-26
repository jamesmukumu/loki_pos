package access

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type RoleInput struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	Revision    int64    `json:"revision"`
}

func (f *RoleInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)), rule.Field(&f.Permissions, rule.Required, rule.Min(1), rule.Max(100)), rule.Field(&f.Revision, rule.Min(0)))
}
func SaveRole(ctx context.Context, userID, businessID, id int64, form RoleInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	return Change(ctx, userID, businessID, "roles.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		role := models.Role{ID: newID(ctx), BusinessID: businessID, Revision: 1}
		role.Key = "custom-" + strconv.FormatInt(role.ID, 10)
		var before any
		if id != 0 {
			var err error
			role, err = model.Query[models.Role]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
			if db.IsNotFound(err) {
				return auth.DenyAsNotFound()
			}
			if err != nil {
				return err
			}
			if role.IsOwner {
				return auth.Deny("The owner role is protected.")
			}
			count, err := model.Query[models.RoleAssignment]().WhereEq("business_id", businessID).WhereEq("role_id", id).WhereEq("membership_id", actor.Membership.ID).Count(ctx)
			if err != nil {
				return err
			}
			if count > 0 {
				return auth.Deny("Another authorized administrator must edit roles assigned to you.")
			}
			if role.Revision != form.Revision {
				return Invalid("revision", "This role changed. Reload before editing.")
			}
			existing, err := model.Query[models.RolePermission]().WhereEq("role_id", id).WhereEq("business_id", businessID).Get(ctx)
			if err != nil {
				return err
			}
			for _, grant := range existing {
				if !actor.Can(grant.PermissionKey, 0) {
					return auth.Deny("You cannot modify a role beyond your own authority.")
				}
			}
			before = map[string]any{"role": role, "permissions": existing}
			role.Revision++
		}
		for _, key := range form.Permissions {
			if !slices.Contains(PermissionKeys, key) {
				return Invalid("permissions", "Unknown permission.")
			}
			if OwnerOnlyPermission(key) {
				return Invalid("permissions", "This permission is reserved for the owner role.")
			}
			if !actor.Can(key, 0) {
				return auth.Deny("You cannot grant permissions beyond your authority.")
			}
		}
		role.Name = form.Name
		if id == 0 {
			if err := model.Create(ctx, &role); err != nil {
				return err
			}
		} else {
			if err := model.Save(ctx, &role); err != nil {
				return err
			}
			if _, err := model.Query[models.RolePermission]().WhereEq("business_id", businessID).WhereEq("role_id", id).Delete(ctx); err != nil {
				return err
			}
		}
		keys := slices.Clone(form.Permissions)
		slices.Sort(keys)
		keys = slices.Compact(keys)
		for _, key := range keys {
			grant := models.RolePermission{ID: newID(ctx), BusinessID: businessID, RoleID: role.ID, PermissionKey: key}
			if err := model.Create(ctx, &grant); err != nil {
				return err
			}
		}
		if err := revise(ctx, businessID); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "role.saved", "role", role.ID, "Role permissions updated", map[string]any{"before": before, "after": form})
	})
}

type AssignmentInput struct {
	RoleID   int64 `json:"role_id,string"`
	BranchID int64 `json:"branch_id,string"`
}
type MemberInput struct {
	Status   string            `json:"status"`
	Revision int64             `json:"revision"`
	Grants   []AssignmentInput `json:"grants"`
	Reason   string            `json:"reason"`
}

func (f *MemberInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In("active", "suspended", "removed")), rule.Field(&f.Reason, rule.Required, rule.Max(1000)), rule.Field(&f.Revision, rule.Min(1)))
}
func SaveMember(ctx context.Context, userID, businessID, id int64, form MemberInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	if len(form.Grants) > 50 {
		return Invalid("grants", "At most 50 role assignments are allowed.")
	}
	return Change(ctx, userID, businessID, "staff.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		member, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
		if db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		}
		if err != nil {
			return err
		}
		if member.ID == actor.Membership.ID {
			return auth.Deny("Another administrator must change your own access.")
		}
		if member.AuthzRevision != form.Revision {
			return Invalid("revision", "This membership changed. Reload before editing.")
		}
		targetGrants, err := db.Table("role_assignments as a").Join("role_permissions as p", "p.role_id", "=", "a.role_id").WhereEq("a.business_id", businessID).WhereEq("p.business_id", businessID).WhereEq("a.membership_id", member.ID).Select("p.permission_key as key", "a.branch_id").Get[models.PermissionGrant](ctx)
		if err != nil {
			return err
		}
		ownerCount, err := db.Table("role_assignments as a").Join("roles as r", "r.id", "=", "a.role_id").WhereEq("a.business_id", businessID).WhereEq("r.business_id", businessID).WhereEq("a.membership_id", member.ID).WhereEq("r.is_owner", true).Count(ctx)
		if err != nil {
			return err
		}
		if ownerCount > 0 {
			return auth.Deny("Use ownership transfer before changing an owner's membership.")
		}
		if !actor.Owner {
			for _, grant := range targetGrants {
				if !actor.Can(grant.Key, grant.BranchID) {
					return auth.Deny("You cannot change a member beyond your authority.")
				}
			}
		}
		if form.Status == "active" && len(form.Grants) == 0 {
			return Invalid("grants", "Assign at least one role to an active member.")
		}
		for _, grant := range form.Grants {
			if _, err := eligibleRole(ctx, actor, grant.RoleID, grant.BranchID); err != nil {
				return err
			}
		}
		if _, err := model.Query[models.RoleAssignment]().WhereEq("business_id", businessID).WhereEq("membership_id", id).Delete(ctx); err != nil {
			return err
		}
		seen := map[AssignmentInput]bool{}
		for _, grant := range form.Grants {
			if seen[grant] {
				continue
			}
			seen[grant] = true
			assignment := models.RoleAssignment{ID: newID(ctx), BusinessID: businessID, MembershipID: id, RoleID: grant.RoleID, BranchID: grant.BranchID}
			if err := model.Create(ctx, &assignment); err != nil {
				return err
			}
		}
		before := map[string]any{"membership": member, "permissions": targetGrants}
		member.Status = form.Status
		member.AuthzRevision++
		if err := model.Save(ctx, &member); err != nil {
			return err
		}
		if err := revise(ctx, businessID); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "membership.updated", "membership", id, form.Reason, map[string]any{"before": before, "after": form})
	})
}

func TransferOwnership(ctx context.Context, userID, businessID, targetID int64, reason string) error {
	if len(reason) < 3 || len(reason) > 1000 {
		return Invalid("reason", "Give a reason between 3 and 1000 characters.")
	}
	return Change(ctx, userID, businessID, "ownership.transfer", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		if !actor.Owner {
			return auth.Deny("Only an owner can transfer ownership.")
		}
		if targetID == actor.Membership.ID {
			return Invalid("membership_id", "Choose another active member.")
		}
		target, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("id", targetID).WhereEq("status", "active").First(ctx)
		if db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		}
		if err != nil {
			return err
		}
		owner, err := model.Query[models.Role]().WhereEq("business_id", businessID).WhereEq("is_owner", true).First(ctx)
		if err != nil {
			return err
		}
		if _, _, err := model.FirstOrCreate[models.RoleAssignment](ctx, db.Values{"business_id": businessID, "membership_id": target.ID, "role_id": owner.ID, "branch_id": 0}, db.Values{"id": newID(ctx)}); err != nil {
			return err
		}
		if _, err := model.Query[models.RoleAssignment]().WhereEq("business_id", businessID).WhereEq("membership_id", actor.Membership.ID).WhereEq("role_id", owner.ID).Delete(ctx); err != nil {
			return err
		}
		administrator, err := model.Query[models.Role]().WhereEq("business_id", businessID).WhereEq("key", "administrator").First(ctx)
		if err != nil {
			return err
		}
		if _, _, err := model.FirstOrCreate[models.RoleAssignment](ctx, db.Values{"business_id": businessID, "membership_id": actor.Membership.ID, "role_id": administrator.ID, "branch_id": 0}, db.Values{"id": newID(ctx)}); err != nil {
			return err
		}
		if err := revise(ctx, businessID); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "ownership.transferred", "membership", target.ID, reason, map[string]any{"previous_owner": actor.Membership.ID, "new_owner": target.ID})
	})
}
