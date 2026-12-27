package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createConsumedEventTable(ctx context.Context) error {
	return schema.Create(ctx, "consumed_events", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("event_id").References("inventory_outboxes")
		t.String("consumer").Length(80).Default("")
		t.Timestamps()
		t.Unique("business_id", "event_id", "consumer").Name("inv_38_0_uq")
	})
}
