package catalogue

import (
	"app/models"
	"app/stock"
	"context"
	"encoding/json"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"strings"
)

func CorrectImportRow(ctx context.Context, userID, businessID, rowID int64, form ImportRow) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "catalogue.import", 0, "import.row.correct", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.manage", 0) {
			return stock.Result{}, auth.Deny("Catalogue management permission is required.")
		}
		row, err := model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("id", rowID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		job, err := model.Query[models.CatalogueImport]().WhereEq("business_id", businessID).WhereEq("id", row.ImportID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if job.Kind == "media" || row.Status == "posted" || (job.Status != "preview" && job.Status != "partial" && job.Status != "failed") {
			return stock.Result{}, stock.Conflict("INVALID_STATE", "Only unposted product rows in a preview or finished import can be corrected.")
		}
		form.Name = strings.TrimSpace(form.Name)
		form.SKU = strings.ToUpper(strings.TrimSpace(form.SKU))
		if form.Name == "" || len(form.Name) > 255 || !skuPattern.MatchString(form.SKU) || !alphanumeric.MatchString(form.SKU) || len(form.Variant) > 255 {
			return stock.Result{}, stock.Invalid("Enter a valid name, variant and SKU.")
		}
		if _, err := unit(ctx, businessID, form.Unit); err != nil {
			return stock.Result{}, err
		}
		if form.Tracking != "none" && form.Tracking != "lot" && form.Tracking != "serial" || form.Tracking == "serial" && form.Unit != "each" {
			return stock.Result{}, stock.Invalid("Invalid tracking / unit combination.")
		}
		if count, err := model.Query[models.IdentifierRegistry]().WhereEq("business_id", businessID).WhereEq("namespace", "sku").WhereEq("lookup_key", form.SKU).Count(ctx); err != nil {
			return stock.Result{}, err
		} else if count > 0 {
			return stock.Result{}, stock.Conflict("IDENTIFIER_RESERVED", "SKU is already reserved.")
		}
		barcodeKey := ""
		if form.Barcode != "" {
			if !actor.Can("catalogue.identifiers.manage", 0) {
				return stock.Result{}, auth.Deny("Identifier permission is required.")
			}
			barcodeKey, err = BarcodeKey(form.Barcode, form.Format)
			if err != nil {
				return stock.Result{}, err
			}
			if count, err := model.Query[models.IdentifierRegistry]().WhereEq("business_id", businessID).WhereEq("namespace", "barcode").WhereEq("lookup_key", barcodeKey).Count(ctx); err != nil {
				return stock.Result{}, err
			} else if count > 0 {
				return stock.Result{}, stock.Conflict("IDENTIFIER_RESERVED", "Barcode is already reserved.")
			}
		}
		others, err := model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("import_id", job.ID).WhereEq("status", "valid").Where("id", "!=", row.ID).Get(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		for _, other := range others {
			var input ImportRow
			_ = json.Unmarshal([]byte(other.Payload), &input)
			key, _ := BarcodeKey(input.Barcode, input.Format)
			if input.SKU == form.SKU || barcodeKey != "" && key == barcodeKey {
				return stock.Result{}, stock.Conflict("IDENTIFIER_RESERVED", "Another valid row already uses this SKU or barcode.")
			}
		}
		payload, _ := json.Marshal(form)
		row.Payload = string(payload)
		row.Status = "valid"
		row.Error = ""
		if err := model.Save(ctx, &row); err != nil {
			return stock.Result{}, err
		}
		job.Revision++
		job.Status = "preview"
		if err := model.Save(ctx, &job); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, 0, "catalogue.import_row_corrected", "catalogue_import_row", row.ID, "Unposted row corrected for explicit reconfirmation", map[string]string{"import_id": stock.Ref(job.ID)}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: row.ID, State: "valid", Revision: job.Revision}, nil
	})
}
