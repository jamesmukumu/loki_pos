package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCategoryTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("name").Length(120).Default("")
		t.String("code").Length(64).Default("")
		t.String("status").Length(24).Default("")
		t.Timestamps()
		t.Unique("business_id", "code").Name("inv_0_0_uq")
		t.Index("business_id", "status", "id").Name("inv_0_1_ix")
	})
}
