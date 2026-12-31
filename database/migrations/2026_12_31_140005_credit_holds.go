package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCreditHoldTable(ctx context.Context) error {
	return schema.Create(ctx, "credit_holds", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("customer_id").Unsigned().Default(0)
		t.BigInteger("sale_id").Unsigned().Default(0)
		t.BigInteger("amount_minor").Default(0)
		t.BigInteger("remaining_minor").Default(0)
		t.String("status").Length(255).Default("")
		t.Timestamp("expires_at")
		t.BigInteger("deposit_minor").Default(0)
		t.BigInteger("remaining_deposit_minor").Default(0)
		t.BigInteger("approval_id").Unsigned().Default(0)
		t.BigInteger("commercial_revision").Default(0)
		t.Timestamps()
		t.Index("business_id", "status", "expires_at", "id").Name("batch3_5_0_ix")
		t.Unique("business_id", "sale_id").Name("batch3_5_0_uq")
	})
}
