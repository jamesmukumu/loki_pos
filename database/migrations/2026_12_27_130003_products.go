package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createProductTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("name").Length(255).Default("")
		t.Text("description")
		t.BigInteger("category_id").Unsigned().Default(0)
		t.BigInteger("brand_id").Unsigned().Default(0)
		t.String("status").Length(24).Default("")
		t.BigInteger("revision").Default(0)
		t.BigInteger("created_by").Unsigned().Default(0)
		t.BigInteger("updated_by").Unsigned().Default(0)
		t.Timestamps()
		t.Index("business_id", "status", "id").Name("inv_3_0_ix")
		t.Index("business_id", "category_id", "status", "id").Name("inv_3_1_ix")
	})
}
