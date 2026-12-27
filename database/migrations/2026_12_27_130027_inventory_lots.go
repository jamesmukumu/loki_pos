package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createInventoryLotTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_lots", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("variant_id").References("variants")
		t.String("code").Length(100).Default("")
		t.String("expires_on").Length(10).Default("")
		t.BigInteger("supplier_id").Unsigned().Default(0)
		t.BigInteger("receipt_line_id").Unsigned().Default(0)
		t.String("status").Length(24).Default("")
		t.Timestamps()
		t.Unique("business_id", "variant_id", "code").Name("inv_27_0_uq")
		t.Index("business_id", "status", "expires_on", "id").Name("inv_27_1_ix")
	})
}
