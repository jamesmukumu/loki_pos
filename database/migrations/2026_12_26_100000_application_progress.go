package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func applicationProgress(ctx context.Context) error {
	for _, column := range []string{"users_id", "application_ref"} {
		duplicates, err := db.Table("applications").Select(column).GroupBy(column).HavingRaw("COUNT(*) > 1").Get[struct {
			UsersID        int64
			ApplicationRef int64
		}](ctx)
		if err != nil {
			return err
		}
		if len(duplicates) > 0 {
			return fmt.Errorf("applications contains duplicate %s values; resolve them before migrating", column)
		}
	}
	if err := schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
		table.BigInteger("plans_id").Unsigned().Nullable().Change()
	}); err != nil {
		return err
	}
	for _, column := range []string{"completed_step", "revision"} {
		exists, err := schema.HasColumn(ctx, "applications", column)
		if err != nil {
			return err
		}
		if !exists {
			if err := schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
				table.SmallInteger(column).Default(0)
			}); err != nil {
				return err
			}
		}
	}
	for _, column := range []string{"users_id", "application_ref"} {
		exists, err := schema.HasUnique(ctx, "applications", column)
		if err != nil {
			return err
		}
		if !exists {
			if err := schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
				table.Unique(column)
			}); err != nil {
				return err
			}
		}
	}
	_, err := db.Table("applications").WhereEq("is_application_complete", true).Update(ctx, db.Values{"completed_step": 3})
	return err
}
