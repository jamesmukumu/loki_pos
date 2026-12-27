package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createInventoryUnitTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_units", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("code").Length(24).Default("")
		t.String("name").Length(80).Default("")
		t.String("dimension").Length(24).Default("")
		t.Integer("precision").Default(0)
		t.Timestamps()
		t.Unique("business_id", "code").Name("inv_2_0_uq")
	})
}
