package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createReportJobTable(ctx context.Context) error {
	return schema.Create(ctx, "report_jobs", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.BigInteger("requested_by").Unsigned().Default(0)
		t.String("kind").Length(255).Default("")
		t.Text("filters")
		t.String("status").Length(255).Default("")
		t.String("path").Length(255).Default("")
		t.String("error").Length(255).Default("")
		t.Timestamp("data_through")
		t.Timestamp("expires_at")
		t.Boolean("cost_visible").Default(false)
		t.Boolean("margin_visible").Default(false)
		t.Timestamps()
		t.Index("business_id", "requested_by", "id").Name("batch3_20_0_ix")
	})
}
