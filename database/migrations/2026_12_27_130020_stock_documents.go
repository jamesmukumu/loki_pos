package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockDocumentTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_documents", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("kind").Length(32).Default("")
		t.String("reference").Length(64).Default("")
		t.String("status").Length(32).Default("")
		t.ForeignID("branch_id").References("branches")
		t.BigInteger("destination_branch_id").Unsigned().Default(0)
		t.BigInteger("location_id").Unsigned().Default(0)
		t.BigInteger("destination_location_id").Unsigned().Default(0)
		t.BigInteger("supplier_id").Unsigned().Default(0)
		t.BigInteger("parent_id").Unsigned().Default(0)
		t.BigInteger("revision").Default(0)
		t.BigInteger("commercial_revision").Default(0)
		t.ForeignID("created_by").References("memberships")
		t.BigInteger("updated_by").Unsigned().Default(0)
		t.BigInteger("posted_by").Unsigned().Default(0)
		t.Text("reason")
		t.Text("notes")
		t.String("document_date").Length(10).Default("")
		t.String("expected_on").Length(10).Default("")
		t.String("business_date").Length(10).Default("")
		t.String("timezone").Length(64).Default("")
		t.String("currency").Length(3).Default("")
		t.BigInteger("amount_minor").Default(0)
		t.BigInteger("approval_id").Unsigned().Default(0)
		t.String("approval_hash").Length(64).Default("")
		t.BigInteger("generation").Default(0)
		t.Boolean("blind").Default(false)
		t.Text("scope")
		t.Timestamp("frozen_at").Nullable()
		t.Timestamp("posted_at").Nullable()
		t.Timestamps()
		t.Unique("business_id", "reference").Name("inv_20_0_uq")
		t.Index("business_id", "kind", "branch_id", "status", "id").Name("inv_20_1_ix")
		t.Index("business_id", "parent_id", "kind", "id").Name("inv_20_2_ix")
	})
}
