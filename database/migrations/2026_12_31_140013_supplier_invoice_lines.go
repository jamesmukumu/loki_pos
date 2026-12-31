package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSupplierInvoiceLineTable(ctx context.Context) error {
	return schema.Create(ctx, "supplier_invoice_lines", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("invoice_id").Unsigned().Default(0)
		t.BigInteger("receipt_line_id").Unsigned().Default(0)
		t.Decimal("quantity", 20, 6).Default(0)
		t.BigInteger("amount_minor").Default(0)
		t.Timestamps()
		t.Index("business_id", "receipt_line_id", "id").Name("batch3_13_0_ix")
		t.Unique("business_id", "invoice_id", "receipt_line_id").Name("batch3_13_0_uq")
	})
}
