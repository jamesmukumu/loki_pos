package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createLabelJobTable(ctx context.Context) error {
	return schema.Create(ctx, "label_jobs", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("requested_by").References("memberships")
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.ForeignID("template_id").References("label_templates")
		t.Text("snapshot")
		t.String("storage_key").Length(255).Default("")
		t.String("status").Length(24).Default("")
		t.Integer("quantity").Default(0)
		t.String("error").Length(255).Default("")
		t.Boolean("printed").Default(false)
		t.BigInteger("reprint_of_id").Unsigned().Default(0)
		t.Timestamp("expires_at")
		t.Timestamps()
		t.Index("business_id", "requested_by", "status", "id").Name("inv_19_0_ix")
		t.Index("status", "id").Name("inv_19_1_ix")
	})
}
