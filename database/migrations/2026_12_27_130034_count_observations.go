package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCountObservationTable(ctx context.Context) error {
	return schema.Create(ctx, "count_observations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("session_id").References("count_sessions")
		t.String("client_event_id").Length(80).Default("")
		t.BigInteger("sequence").Default(0)
		t.String("payload_hash").Length(64).Default("")
		t.ForeignID("variant_id").References("variants")
		t.BigInteger("lot_id").Unsigned().Default(0)
		t.BigInteger("serial_id").Unsigned().Default(0)
		t.ForeignID("conversion_id").References("unit_conversions")
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("base_quantity", 20, 6).Default(0)
		t.String("mode").Length(24).Default("")
		t.String("input_method").Length(24).Default("")
		t.String("raw_code").Length(256).Default("")
		t.BigInteger("reversal_of_id").Unsigned().Default(0)
		t.BigInteger("generation").Default(0)
		t.Timestamps()
		t.Unique("business_id", "session_id", "client_event_id").Name("inv_34_0_uq")
		t.Unique("business_id", "session_id", "sequence").Name("inv_34_1_uq")
		t.Index("business_id", "variant_id", "serial_id", "id").Name("inv_34_2_ix")
	})
}
