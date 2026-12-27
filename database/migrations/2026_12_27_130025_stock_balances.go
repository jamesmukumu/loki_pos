package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockBalanceTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_balances", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("variant_id").References("variants")
		t.ForeignID("branch_id").References("branches")
		t.BigInteger("location_id").Unsigned().Default(0)
		t.BigInteger("transit_id").Unsigned().Default(0)
		t.String("tracking_key").Length(100).Default("")
		t.BigInteger("lot_id").Unsigned().Default(0)
		t.BigInteger("serial_id").Unsigned().Default(0)
		t.String("bucket").Length(24).Default("")
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("reserved", 20, 6).Default(0)
		t.Decimal("value", 24, 8).Default(0)
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Unique("business_id", "variant_id", "location_id", "transit_id", "tracking_key", "bucket").Name("inv_25_0_uq")
		t.Index("business_id", "branch_id", "variant_id", "bucket", "id").Name("inv_25_1_ix")
	})
}
