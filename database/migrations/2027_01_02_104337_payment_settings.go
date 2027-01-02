package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func paymentSettings(ctx context.Context) error {
	return schema.Create(ctx, "payment_settings", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("payment_settings_ref").Unsigned().Unique()
		t.ForeignID("business_id").Constrained().RestrictOnDelete()
		t.Unique("business_id")
		t.Enum("default_method", "cash", "mpesa", "card", "bank_transfer").Default("cash")
		t.Boolean("allow_split_payments").Default(false)
		t.Boolean("require_manual_reference").Default(true)
		t.BigInteger("created_by").Unsigned().Index()
		t.BigInteger("updated_by").Unsigned().Index()
		t.Timestamps()
	})
}
