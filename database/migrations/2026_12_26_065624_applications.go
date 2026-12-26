package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func applications(ctx context.Context) error {
	return schema.Create(ctx, "applications", func(table *schema.Blueprint) {
		table.ID()
		table.String("institution_name").Unique()
		table.String("institution_email").Unique()
		table.String("institution_primary_phone").Unique()
		table.String("institution_secondary_phone").Nullable()
		table.SmallInteger("institution_number_of_employees").Default(0)
		table.Enum("business_type", "Hotel Industry", "Wines and Spirits", "Carwash", "Other").Default("Other")
		table.ForeignID("plans_id").Constrained().CascadeOnDelete()
		table.ForeignID("users_id").Constrained().CascadeOnDelete()
		table.Boolean("is_application_complete").Default(false)
		table.Boolean("has_requested_demo").Default(false)
		table.Timestamp("created_at")
		table.Timestamp("updated_at")
		table.Enum("common_payment_option_used", "Mpesa", "Cash", "Card", "Bank Transfer").Default("Mpesa")
		table.BigInteger("application_ref").Index()

	})

}
