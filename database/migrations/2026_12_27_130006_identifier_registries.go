package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createIdentifierRegistryTable(ctx context.Context) error {
	return schema.Create(ctx, "identifier_registries", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("variant_id").References("variants")
		t.String("namespace").Length(16).Default("")
		t.String("lookup_key").Length(128).Default("")
		t.BigInteger("reference_id").Unsigned().Default(0)
		t.String("status").Length(24).Default("")
		t.Timestamps()
		t.Unique("business_id", "namespace", "lookup_key").Name("inv_6_0_uq")
		t.Index("business_id", "variant_id", "id").Name("inv_6_1_ix")
	})
}
