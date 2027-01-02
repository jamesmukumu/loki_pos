package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func paymentConnections(ctx context.Context) error {
	return schema.Create(ctx, "payment_connections", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("payment_connection_ref").Unsigned().Unique()
		t.ForeignID("business_id").Constrained().RestrictOnDelete()
		t.Enum("provider", "stripe", "paypal", "paystack", "pesapal", "mpesa-daraja", "flutterwave", "instasend", "other")
		t.String("merchant_ref").Length(100).Default("").Index()
		t.Enum("environment", "test", "live").Default("test")
		t.Text("credentials").Nullable()
		t.Boolean("is_active").Default(false)
		t.Enum("verification_status", "unverified", "verified", "failed").Default("unverified")
		t.Timestamp("last_checked_at").Nullable()
		t.BigInteger("created_by").Unsigned().Index()
		t.BigInteger("updated_by").Unsigned().Index()
		t.Timestamps()
		t.Unique("business_id", "provider")
	})
}
