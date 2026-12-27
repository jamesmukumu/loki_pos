package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCountAssignmentTable(ctx context.Context) error {
	return schema.Create(ctx, "count_assignments", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("count_id").References("stock_documents")
		t.String("zone").Length(80).Default("")
		t.Integer("pass").Default(0)
		t.ForeignID("assignee_id").References("memberships")
		t.String("status").Length(24).Default("")
		t.BigInteger("revision").Default(0)
		t.BigInteger("generation").Default(0)
		t.Timestamps()
		t.Unique("business_id", "count_id", "zone", "pass").Name("inv_32_0_uq")
		t.Index("business_id", "assignee_id", "status", "id").Name("inv_32_1_ix")
	})
}
