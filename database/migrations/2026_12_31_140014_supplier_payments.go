package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSupplierPaymentTable(ctx context.Context) error {
	return schema.Create(ctx, "supplier_payments", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("supplier_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.String("reference").Length(255).Default("")
		t.BigInteger("amount_minor").Default(0)
		t.String("document_date").Length(10).Default("")
		t.BigInteger("created_by").Unsigned().Default(0)
		t.Timestamps()
		t.Index("business_id", "supplier_id", "id").Name("batch3_14_0_ix")
		t.Unique("business_id", "supplier_id", "reference").Name("batch3_14_0_uq")
	})
}
