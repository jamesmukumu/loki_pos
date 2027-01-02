package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

func paymentSettingsPermissions(ctx context.Context) error {
	const permission = "payments.settings.manage"
	if _, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"key": permission}, db.Values{
		"id": services.From(ctx).Snowflake.Generate().Int64(), "module": "payments", "description": "payments settings manage",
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
			_, created, err := model.FirstOrCreate[models.RolePermission](ctx, db.Values{
				"business_id": role.BusinessID, "role_id": role.ID, "permission_key": permission,
			}, db.Values{"id": services.From(ctx).Snowflake.Generate().Int64()})
			if err != nil {
				return err
			}
			if created {
				if _, err := db.Table("businesses").WhereEq("id", role.BusinessID).Update(ctx, db.Values{"authz_revision": db.Raw("authz_revision + 1")}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
