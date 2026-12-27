package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createLocationControlTable(ctx context.Context) error {
	return schema.Create(ctx, "location_controls", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("location_id").References("locations")
		t.BigInteger("freeze_document_id").Unsigned().Default(0)
		t.BigInteger("generation").Default(0)
		t.Timestamps()
		t.Unique("business_id", "location_id").Name("inv_22_0_uq")
	})
}
