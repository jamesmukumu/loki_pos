package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSupplierCreditTable(ctx context.Context) error {
	return schema.Create(ctx, "supplier_credits", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("supplier_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.BigInteger("invoice_id").Unsigned().Default(0)
		t.BigInteger("return_id").Unsigned().Default(0)
		t.BigInteger("amount_minor").Default(0)
		t.String("reason").Length(255).Default("")
		t.String("document_date").Length(10).Default("")
		t.BigInteger("created_by").Unsigned().Default(0)
		t.BigInteger("available_minor").Default(0)
		t.Timestamps()
		t.Unique("business_id", "return_id").Name("batch3_17_0_uq")
	})
}
