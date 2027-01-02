package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func paymentMethods(ctx context.Context) error {
	return schema.Create(ctx, "payment_methods", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("payment_method_ref").Unsigned().Unique()
		t.ForeignID("business_id").Constrained().RestrictOnDelete()
		t.Enum("method", "cash", "mpesa", "card", "bank_transfer")
		t.String("label").Length(80)
		t.Enum("mode", "manual", "integrated").Default("manual")
		t.Boolean("is_enabled").Default(false)
		t.Integer("display_order").Default(0)
		t.BigInteger("payment_connection_ref").Unsigned().Nullable().Index()
		t.Foreign("payment_connection_ref").References("payment_connections", "payment_connection_ref").RestrictOnDelete()
		t.BigInteger("created_by").Unsigned().Index()
		t.BigInteger("updated_by").Unsigned().Index()
		t.Timestamps()
		t.Unique("business_id", "method")
	})
}
