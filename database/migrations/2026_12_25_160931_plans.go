package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func plans(ctx context.Context) error {
	return schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Text("description")
		table.JSONB("inclusions")
		table.JSONB("exclusions")
		table.Boolean("is_published")
		table.Enum("payment_plan", "free", "monthly", "quartely", "semi_annually", "annually")
		table.MediumInteger("plan_fee_annually").Nullable()
		table.Boolean("is_discounted").Default(false)
		table.Float("discount_percentage").Nullable()
		table.String("currency").Default("KES")
		table.Timestamp("created_at")
		table.Timestamp("updated_at")
		table.SoftDeletes()
	})
}
