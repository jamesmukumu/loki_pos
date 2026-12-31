package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCreditAdjustmentTable(ctx context.Context) error {
	return schema.Create(ctx, "credit_adjustments", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("customer_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.BigInteger("invoice_id").Unsigned().Default(0)
		t.BigInteger("sale_id").Unsigned().Default(0)
		t.String("kind").Length(255).Default("")
		t.BigInteger("amount_minor").Default(0)
		t.String("reason").Length(255).Default("")
		t.String("status").Length(255).Default("")
		t.BigInteger("approval_id").Unsigned().Default(0)
		t.BigInteger("revision").Default(0)
		t.BigInteger("created_by").Unsigned().Default(0)
		t.String("document_date").Length(10).Default("")
		t.Timestamps()
		t.Index("business_id", "customer_id", "id").Name("batch3_11_0_ix")
	})
}
