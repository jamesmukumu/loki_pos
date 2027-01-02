package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func paymentSettingsPermissions(ctx context.Context) error {
	const permission = "payments.settings.manage"
	permissionID, err := nextPaymentPermissionID(ctx, "permissions")
	if err != nil {
		return err
	}
	if _, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"key": permission}, db.Values{
		"id": permissionID, "module": "payments", "description": "payments settings manage",
	}); err != nil {
		return err
	}
	for roles, err := range model.Query[models.Role]().WhereIn("key", []string{"owner", "administrator"}).OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, role := range roles {
			if !role.IsOwner && (role.Key != "administrator" || role.Revision != 1) {
				continue
			}
			grantID, err := nextPaymentPermissionID(ctx, "role_permissions")
			if err != nil {
				return err
			}
			_, _, err = model.FirstOrCreate[models.RolePermission](ctx, db.Values{
				"business_id": role.BusinessID, "role_id": role.ID, "permission_key": permission,
			}, db.Values{"id": grantID})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// Migrations run before application services are available.
func nextPaymentPermissionID(ctx context.Context, table string) (int64, error) {
	highest, err := db.Table(table).Max[*int64](ctx, "id")
	if err != nil {
		return 0, err
	}
	if highest == nil {
		return 1, nil
	}
	return *highest + 1, nil
}
