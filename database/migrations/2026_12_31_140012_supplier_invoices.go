package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSupplierInvoiceTable(ctx context.Context) error {
	return schema.Create(ctx, "supplier_invoices", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("supplier_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.String("reference").Length(255).Default("")
		t.String("status").Length(255).Default("")
		t.BigInteger("revision").Default(0)
		t.BigInteger("amount_minor").Default(0)
		t.BigInteger("balance_minor").Default(0)
		t.String("due_on").Length(10).Default("")
		t.String("document_date").Length(10).Default("")
		t.String("currency").Length(255).Default("")
		t.String("reason").Length(255).Default("")
		t.BigInteger("created_by").Unsigned().Default(0)
		t.Timestamps()
		t.Index("business_id", "branch_id", "status", "id").Name("batch3_12_0_ix")
		t.Unique("business_id", "supplier_id", "reference").Name("batch3_12_0_uq")
	})
}
