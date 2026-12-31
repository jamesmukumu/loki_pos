package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCustomerReceiptTable(ctx context.Context) error {
	return schema.Create(ctx, "customer_receipts", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("customer_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.BigInteger("amount_minor").Default(0)
		t.BigInteger("allocated_minor").Default(0)
		t.String("reference").Length(255).Default("")
		t.String("status").Length(255).Default("")
		t.BigInteger("reversal_of_id").Unsigned().Default(0)
		t.String("document_date").Length(10).Default("")
		t.BigInteger("created_by").Unsigned().Default(0)
		t.Timestamps()
		t.Index("business_id", "customer_id", "id").Name("batch3_7_0_ix")
		t.Unique("business_id", "branch_id", "reference").Name("batch3_7_0_uq")
	})
}
