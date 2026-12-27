package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCatalogueImportTable(ctx context.Context) error {
	return schema.Create(ctx, "catalogue_imports", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("created_by").References("memberships")
		t.String("status").Length(24).Default("")
		t.BigInteger("revision").Default(0)
		t.Integer("total").Default(0)
		t.Integer("posted").Default(0)
		t.Integer("rejected").Default(0)
		t.Timestamp("confirmed_at").Nullable()
		t.Timestamps()
		t.Index("business_id", "status", "id").Name("inv_14_0_ix")
	})
}
