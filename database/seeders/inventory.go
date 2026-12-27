package seeders

import (
	"app/models"
	"app/services"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func seedInventory(ctx context.Context) error {
	if err := seedAccess(ctx); err != nil {
		return err
	}
	for businesses, err := range model.Query[models.Business]().OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, business := range businesses {
			if err := models.EnsureInventoryDefaults(ctx, business.ID); err != nil {
				return err
			}
			roles, err := model.Query[models.Role]().WhereEq("business_id", business.ID).WhereIn("key", []string{"administrator", "inventory-manager"}).WhereEq("revision", 1).Get(ctx)
			if err != nil {
				return err
			}
			for _, role := range roles {
				for _, key := range []string{"inventory.opening.create", "inventory.opening.approve", "inventory.opening.post"} {
					if _, _, err := model.FirstOrCreate[models.RolePermission](ctx, db.Values{"business_id": business.ID, "role_id": role.ID, "permission_key": key}, db.Values{"id": services.From(ctx).Snowflake.Generate().Int64()}); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}
