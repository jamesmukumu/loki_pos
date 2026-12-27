package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/models"
	"app/services"
)

func seedAccess(ctx context.Context) error {
	if err := access.SyncPermissions(ctx); err != nil {
		return err
	}
	for owners, err := range model.Query[models.Role]().WhereEq("is_owner", true).OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, owner := range owners {
			if err := db.Transaction(ctx, func(ctx context.Context) error {
				if _, err := model.Query[models.Business]().WhereEq("id", owner.BusinessID).LockForUpdate().First(ctx); err != nil {
					return err
				}
				changed := false
				for _, key := range access.PermissionKeys {
					_, created, err := model.FirstOrCreate[models.RolePermission](ctx, db.Values{"business_id": owner.BusinessID, "role_id": owner.ID, "permission_key": key}, db.Values{"id": services.From(ctx).Snowflake.Generate().Int64()})
					if err != nil {
						return err
					}
					changed = changed || created
				}
				if changed {
					_, err := db.Table("businesses").WhereEq("id", owner.BusinessID).Update(ctx, db.Values{"authz_revision": db.Raw("authz_revision + 1")})
					return err
				}
				return nil
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
