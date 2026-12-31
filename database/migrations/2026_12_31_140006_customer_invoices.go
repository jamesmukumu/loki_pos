package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCustomerInvoiceTable(ctx context.Context) error {
	return schema.Create(ctx, "customer_invoices", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("customer_id").Unsigned().Default(0)
		t.BigInteger("sale_id").Unsigned().Default(0)
		t.BigInteger("document_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.String("status").Length(255).Default("")
		t.BigInteger("total_minor").Default(0)
		t.BigInteger("balance_minor").Default(0)
		t.String("due_on").Length(10).Default("")
		t.String("document_date").Length(10).Default("")
		t.String("currency").Length(255).Default("")
		t.Timestamps()
		t.Index("business_id", "branch_id", "due_on", "id").Name("batch3_6_0_ix")
		t.Unique("business_id", "document_id").Name("batch3_6_0_uq")
	})
}
