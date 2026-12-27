package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createBrandTable(ctx context.Context) error {
	return schema.Create(ctx, "brands", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("name").Length(120).Default("")
		t.String("code").Length(64).Default("")
		t.String("status").Length(24).Default("")
		t.Timestamps()
		t.Unique("business_id", "code").Name("inv_1_0_uq")
		t.Index("business_id", "status", "id").Name("inv_1_1_ix")
	})
}
