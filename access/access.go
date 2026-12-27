package access

import (
	"context"
	"encoding/json"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func newID(ctx context.Context) int64 { return services.From(ctx).Snowflake.Generate().Int64() }

func RecordAudit(ctx context.Context, actor models.WorkspaceAccess, branchID int64, operation, resource string, id int64, reason string, changes any) error {
	return audit(ctx, actor, branchID, operation, resource, id, reason, changes)
}

func Invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

func Validate[T any](ctx context.Context, form *T) error {
	fields, err := validation.Validate(ctx, form)
	if err != nil {
		return err
	}
	if len(fields) > 0 {
		return &web.InputError{Fields: fields}
	}
	return nil
}

func Change(ctx context.Context, userID, businessID int64, permission string, branchID int64, action func(context.Context, models.WorkspaceAccess) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Business]().WhereEq("id", businessID).LockForUpdate().First(ctx); db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		} else if err != nil {
			return err
		}
		actor, err := models.LoadWorkspaceAccess(ctx, userID, businessID)
		if err != nil {
			return err
		}
		if !actor.Can(permission, branchID) {
			return auth.Deny("You do not have permission for this operation.")
		}
		return action(ctx, actor)
	})
}

func audit(ctx context.Context, actor models.WorkspaceAccess, branchID int64, operation, resource string, id int64, reason string, changes any) error {
	encoded, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	event := models.AuditEvent{ID: newID(ctx), BusinessID: actor.Business.ID, ActorID: actor.Membership.ID, BranchID: branchID, Operation: operation, ResourceType: resource, ResourceRef: strconv.FormatInt(id, 10), Reason: reason, Changes: string(encoded), CorrelationID: strconv.FormatInt(newID(ctx), 10)}
	return model.Create(ctx, &event)
}

func revise(ctx context.Context, businessID int64) error {
	_, err := db.Table("businesses").WhereEq("id", businessID).Update(ctx, db.Values{"authz_revision": db.Raw("authz_revision + 1")})
	return err
}

func branch(ctx context.Context, businessID, branchID int64) error {
	if branchID == 0 {
		return nil
	}
	_, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", branchID).WhereEq("status", "active").First(ctx)
	if db.IsNotFound(err) {
		return auth.DenyAsNotFound()
	}
	return err
}

func eligibleRole(ctx context.Context, actor models.WorkspaceAccess, roleID, branchID int64) (models.Role, error) {
	role, err := model.Query[models.Role]().WhereEq("business_id", actor.Business.ID).WhereEq("id", roleID).First(ctx)
	if db.IsNotFound(err) {
		return role, auth.DenyAsNotFound()
	}
	if err != nil {
		return role, err
	}
	if role.IsOwner {
		return role, auth.Deny("Use ownership transfer to assign ownership.")
	}
	if err := branch(ctx, actor.Business.ID, branchID); err != nil {
		return role, err
	}
	grants, err := model.Query[models.RolePermission]().WhereEq("business_id", actor.Business.ID).WhereEq("role_id", role.ID).Get(ctx)
	if err != nil {
		return role, err
	}
	for _, grant := range grants {
		if !actor.Can(grant.PermissionKey, branchID) {
			return role, auth.Deny("You cannot grant permissions or scope you do not possess.")
		}
	}
	return role, nil
}
