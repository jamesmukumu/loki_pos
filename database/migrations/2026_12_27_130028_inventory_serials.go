package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createInventorySerialTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_serials", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("variant_id").References("variants")
		t.String("code").Length(128).Default("")
		t.BigInteger("location_id").Unsigned().Default(0)
		t.BigInteger("transit_id").Unsigned().Default(0)
		t.String("bucket").Length(24).Default("")
		t.String("status").Length(24).Default("")
		t.BigInteger("receipt_line_id").Unsigned().Default(0)
		t.Timestamps()
		t.Unique("business_id", "variant_id", "code").Name("inv_28_0_uq")
		t.Index("business_id", "location_id", "status", "id").Name("inv_28_1_ix")
	})
}
