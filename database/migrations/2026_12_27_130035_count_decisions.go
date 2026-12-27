package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCountDecisionTable(ctx context.Context) error {
	return schema.Create(ctx, "count_decisions", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("count_id").References("stock_documents")
		t.ForeignID("document_line_id").References("stock_document_lines")
		t.String("zone").Length(80).Default("")
		t.Integer("pass").Default(0)
		t.Decimal("quantity", 20, 6).Default(0)
		t.ForeignID("reviewer_id").References("memberships")
		t.Text("reason")
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Unique("business_id", "count_id", "document_line_id", "zone").Name("inv_35_0_uq")
	})
}
