package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createPayableEntryTable(ctx context.Context) error {
	return schema.Create(ctx, "payable_entries", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("supplier_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.BigInteger("invoice_id").Unsigned().Default(0)
		t.String("source_type").Length(255).Default("")
		t.BigInteger("source_id").Unsigned().Default(0)
		t.BigInteger("amount_minor").Default(0)
		t.String("document_date").Length(10).Default("")
		t.BigInteger("created_by").Unsigned().Default(0)
		t.Index("business_id", "invoice_id", "document_date", "id").Name("ap_invoice_date_ix")
		t.Timestamps()
		t.Index("business_id", "supplier_id", "id").Name("batch3_16_0_ix")
		t.Unique("business_id", "source_type", "source_id", "invoice_id").Name("batch3_16_0_uq")
	})
}
