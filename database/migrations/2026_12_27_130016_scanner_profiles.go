package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createScannerProfileTable(ctx context.Context) error {
	return schema.Create(ctx, "scanner_profiles", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.String("name").Length(120).Default("")
		t.String("mode").Length(24).Default("")
		t.String("locale").Length(32).Default("")
		t.String("suffix").Length(16).Default("")
		t.String("prefix").Length(32).Default("")
		t.Text("formats")
		t.BigInteger("parser_id").Unsigned().Default(0)
		t.BigInteger("label_template_id").Unsigned().Default(0)
		t.Boolean("certified").Default(false)
		t.Text("certification")
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Index("business_id", "branch_id", "id").Name("inv_16_0_ix")
	})
}
