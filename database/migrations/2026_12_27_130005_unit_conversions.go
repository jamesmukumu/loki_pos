package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createUnitConversionTable(ctx context.Context) error {
	return schema.Create(ctx, "unit_conversions", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("variant_id").References("variants")
		t.String("code").Length(24).Default("")
		t.ForeignID("unit_id").References("inventory_units")
		t.Decimal("factor", 20, 6).Default(0)
		t.BigInteger("version").Default(0)
		t.String("status").Length(24).Default("")
		t.Timestamps()
		t.Unique("business_id", "variant_id", "code", "version").Name("inv_5_0_uq")
	})
}
