package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockJournalTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_journals", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("document_id").References("stock_documents")
		t.String("action").Length(32).Default("")
		t.BigInteger("sequence").Default(0)
		t.ForeignID("posted_by").References("memberships")
		t.String("correlation_id").Length(64).Default("")
		t.BigInteger("reversal_of_id").Unsigned().Default(0)
		t.String("business_date").Length(10).Default("")
		t.String("timezone").Length(64).Default("")
		t.Text("reason")
		t.Timestamps()
		t.Unique("business_id", "document_id", "action", "sequence").Name("inv_23_0_uq")
		t.Index("business_id", "created_at", "id").Name("inv_23_1_ix")
	})
}
