package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCatalogueImportRowTable(ctx context.Context) error {
	return schema.Create(ctx, "catalogue_import_rows", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("import_id").References("catalogue_imports")
		t.Integer("row_number").Default(0)
		t.Text("payload")
		t.String("status").Length(24).Default("")
		t.Text("error")
		t.BigInteger("variant_id").Unsigned().Default(0)
		t.Timestamps()
		t.Unique("business_id", "import_id", "row_number").Name("inv_15_0_uq")
		t.Index("business_id", "import_id", "status", "id").Name("inv_15_1_ix")
	})
}
