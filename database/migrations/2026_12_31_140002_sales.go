package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSaleTable(ctx context.Context) error {
	return schema.Create(ctx, "sales", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.BigInteger("location_id").Unsigned().Default(0)
		t.BigInteger("customer_id").Unsigned().Default(0)
		t.String("reference").Length(255).Default("")
		t.String("status").Length(255).Default("")
		t.BigInteger("revision").Default(0)
		t.BigInteger("created_by").Unsigned().Default(0)
		t.BigInteger("total_minor").Default(0)
		t.BigInteger("fulfilled_minor").Default(0)
		t.BigInteger("credit_minor").Default(0)
		t.BigInteger("deposit_minor").Default(0)
		t.BigInteger("paid_minor").Default(0)
		t.String("currency").Length(255).Default("")
		t.String("document_date").Length(10).Default("")
		t.Timestamps()
		t.Index("business_id", "branch_id", "status", "id").Name("batch3_2_0_ix")
		t.Unique("business_id", "reference").Name("batch3_2_0_uq")
	})
}
