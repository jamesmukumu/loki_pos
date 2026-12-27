package catalogue

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"app/models"
	"app/stock"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
)

type ImportRow struct {
	Name     string `json:"name"`
	Variant  string `json:"variant"`
	SKU      string `json:"sku"`
	Unit     string `json:"base_unit"`
	Tracking string `json:"tracking"`
	Barcode  string `json:"barcode"`
	Format   string `json:"format"`
}

func PreviewImport(ctx context.Context, userID, businessID int64, data []byte) (stock.Result, error) {
	if len(data) > 5*1024*1024 {
		return stock.Result{}, stock.Invalid("CSV imports are limited to 5 MB.")
	}
	return stock.Change(ctx, userID, businessID, "catalogue.import", 0, "import.preview", "", nil, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.manage", 0) {
			return stock.Result{}, auth.Deny("Catalogue management is required to import products.")
		}
		reader := csv.NewReader(bytes.NewReader(data))
		reader.FieldsPerRecord = -1
		header, err := reader.Read()
		if err != nil {
			return stock.Result{}, stock.Invalid("Upload a CSV with a header row.")
		}
		allowed := map[string]bool{"name": true, "variant": true, "sku": true, "base_unit": true, "tracking": true, "barcode": true, "format": true}
		indexes := map[string]int{}
		for i, key := range header {
			key = strings.TrimSpace(strings.ToLower(strings.TrimPrefix(key, "\ufeff")))
			if !allowed[key] {
				return stock.Result{}, stock.Invalid("Unknown CSV column. Quantity and remote image URLs are not catalogue import fields.")
			}
			if _, exists := indexes[key]; exists {
				return stock.Result{}, stock.Invalid("Duplicate CSV header.")
			}
			indexes[key] = i
		}
		if _, ok := indexes["name"]; !ok {
			return stock.Result{}, stock.Invalid("CSV needs a name column.")
		}
		inputRows, err := reader.ReadAll()
		if err != nil {
			return stock.Result{}, stock.Invalid("Malformed CSV row.")
		}
		if len(inputRows) > 5000 {
			return stock.Result{}, stock.Invalid("An import is limited to 5,000 rows.")
		}
		keys := []string{}
		for _, cells := range inputRows {
			if i, ok := indexes["sku"]; ok && i < len(cells) {
				keys = append(keys, strings.ToUpper(strings.TrimSpace(cells[i])))
			}
			if i, ok := indexes["barcode"]; ok && i < len(cells) && cells[i] != "" {
				format := "CODE128"
				if j, ok := indexes["format"]; ok && j < len(cells) && cells[j] != "" {
					format = strings.ToUpper(strings.TrimSpace(cells[j]))
				}
				key, err := BarcodeKey(strings.TrimSpace(cells[i]), format)
				if err == nil {
					keys = append(keys, key)
				}
			}
		}
		reserved := map[string]bool{}
		for start := 0; start < len(keys); start += 500 {
			end := min(start+500, len(keys))
			items, err := model.Query[models.IdentifierRegistry]().WhereEq("business_id", businessID).WhereIn("lookup_key", keys[start:end]).Get(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			for _, item := range items {
				reserved[item.Namespace+":"+item.LookupKey] = true
			}
		}
		job := models.CatalogueImport{BusinessID: businessID, CreatedBy: actor.Membership.ID, Kind: "products", Status: "preview", Revision: 1}
		if err := model.Create(ctx, &job); err != nil {
			return stock.Result{}, err
		}
		seenSKU, seenBarcode := map[string]bool{}, map[string]bool{}
		for index, cells := range inputRows {
			number := index + 1
			if number > 5000 {
				return stock.Result{}, stock.Invalid("An import is limited to 5,000 rows.")
			}
			get := func(key string) string {
				if i, ok := indexes[key]; ok && i < len(cells) {
					return strings.TrimSpace(cells[i])
				}
				return ""
			}
			row := ImportRow{Name: get("name"), Variant: get("variant"), SKU: strings.ToUpper(get("sku")), Unit: get("base_unit"), Tracking: get("tracking"), Barcode: get("barcode"), Format: strings.ToUpper(get("format"))}
			if row.Unit == "" {
				row.Unit = "each"
			}
			if row.Tracking == "" {
				row.Tracking = "none"
			}
			if row.Format == "" {
				row.Format = "CODE128"
			}
			problems := []string{}
			if row.Name == "" || len(row.Name) > 255 || len(row.Variant) > 255 {
				problems = append(problems, "name or variant is invalid")
			}
			switch row.Unit {
			case "each", "kg", "g", "l", "ml", "m":
			default:
				problems = append(problems, "unknown base unit")
			}
			if row.Tracking != "none" && row.Tracking != "lot" && row.Tracking != "serial" {
				problems = append(problems, "tracking must be none, lot or serial")
			}
			if row.Tracking == "serial" && row.Unit != "each" {
				problems = append(problems, "serial tracking requires each")
			}
			if row.SKU != "" {
				if !skuPattern.MatchString(row.SKU) || !alphanumeric.MatchString(row.SKU) {
					problems = append(problems, "invalid SKU")
				}
				if seenSKU[row.SKU] {
					problems = append(problems, "duplicate SKU in CSV")
				}
				seenSKU[row.SKU] = true
				if reserved["sku:"+row.SKU] {
					problems = append(problems, "SKU is already reserved; imports never merge or rename products")
				}
			}
			if row.Barcode != "" {
				if !actor.Can("catalogue.identifiers.manage", 0) {
					problems = append(problems, "identifier permission is required for imported barcodes")
				}
				key, err := BarcodeKey(row.Barcode, row.Format)
				if err != nil {
					problems = append(problems, err.Error())
				} else {
					if seenBarcode[key] {
						problems = append(problems, "duplicate equivalent barcode in CSV")
					}
					seenBarcode[key] = true
					if reserved["barcode:"+key] {
						problems = append(problems, "barcode is already reserved")
					}
				}
			}
			payload, _ := json.Marshal(row)
			item := models.CatalogueImportRow{BusinessID: businessID, ImportID: job.ID, RowNumber: number, Payload: string(payload), Status: "valid", Error: strings.Join(problems, "; ")}
			if len(problems) > 0 {
				item.Status = "rejected"
				job.Rejected++
			}
			if err := model.Create(ctx, &item); err != nil {
				return stock.Result{}, err
			}
			job.Total++
		}
		if job.Total == 0 {
			return stock.Result{}, stock.Invalid("CSV contains no product rows.")
		}
		if err := model.Save(ctx, &job); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: job.ID, State: "preview", Revision: job.Revision}, nil
	})
}

func ConfirmImport(ctx context.Context, userID, businessID, id, revision int64, key string) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "catalogue.import", 0, "import.confirm:"+stock.Ref(id), key, revision, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.manage", 0) {
			return stock.Result{}, auth.Deny("Catalogue management is required.")
		}
		job, err := model.Query[models.CatalogueImport]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		if job.Revision != revision {
			return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Import changed. Reload its preview.")
		}
		if job.Status != "preview" && job.Status != "partial" && job.Status != "failed" {
			return stock.Result{}, stock.Conflict("INVALID_STATE", "This import cannot be confirmed.")
		}
		job.Status = "queued"
		job.Revision++
		now := date.Now(ctx)
		job.ConfirmedAt = &now
		if err := model.Save(ctx, &job); err != nil {
			return stock.Result{}, err
		}
		if err := Enqueue(ctx, businessID, id, "catalogue.import"); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, 0, "catalogue.import_confirmed", "catalogue_import", id, "CSV preview explicitly confirmed", map[string]int{"total": job.Total, "rejected": job.Rejected}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: id, State: "queued", Revision: job.Revision}, nil
	})
}

func ProcessImport(ctx context.Context, businessID, id int64) error {
	job, err := model.Query[models.CatalogueImport]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if err != nil {
		return err
	}
	if job.Kind == "media" {
		return ProcessManifest(ctx, job)
	}
	if job.Status == "completed" {
		return nil
	}
	member, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("id", job.CreatedBy).First(ctx)
	if err != nil {
		return err
	}
	for rows, err := range model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("import_id", id).WhereEq("status", "valid").OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, row := range rows {
			_, err := stock.Change(ctx, member.UserID, businessID, "catalogue.import", 0, "import.row:"+stock.Ref(row.ID), "row-"+stock.Ref(row.ID), row.Payload, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
				if !actor.Can("catalogue.manage", 0) {
					return stock.Result{}, auth.Deny("Catalogue management permission was revoked.")
				}
				current, err := model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("id", row.ID).LockForUpdate().First(ctx)
				if err != nil {
					return stock.Result{}, err
				}
				if current.Status == "posted" {
					return stock.Result{DocumentID: current.VariantID, State: "posted"}, nil
				}
				var input ImportRow
				if err := json.Unmarshal([]byte(current.Payload), &input); err != nil {
					return stock.Result{}, err
				}
				product := models.Product{BusinessID: businessID, Name: input.Name, Status: "active", Revision: 1, CreatedBy: actor.Membership.ID, UpdatedBy: actor.Membership.ID}
				if err := model.Create(ctx, &product); err != nil {
					return stock.Result{}, err
				}
				variant, err := createVariant(ctx, actor, product, VariantInput{Name: input.Variant, SKU: input.SKU, BaseUnit: input.Unit, Tracking: input.Tracking})
				if err != nil {
					return stock.Result{}, err
				}
				if input.Barcode != "" {
					conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", variant.ID).WhereEq("factor", 1).First(ctx)
					if err != nil {
						return stock.Result{}, err
					}
					if _, err := AssignBarcode(ctx, member.UserID, businessID, variant.ID, BarcodeInput{Value: input.Barcode, Format: input.Format, ConversionID: conversion.ID}); err != nil {
						return stock.Result{}, err
					}
				}
				current.Status = "posted"
				current.VariantID = variant.ID
				current.Error = ""
				if err := model.Save(ctx, &current); err != nil {
					return stock.Result{}, err
				}
				return stock.Result{DocumentID: variant.ID, State: "posted"}, nil
			})
			if err != nil {
				if stop := stopImportOnPermission(err); stop != nil {
					return stop
				}
				if db.FailureOf(err) == db.Deadlock || db.FailureOf(err) == db.LockTimeout {
					return err
				}
				_, updateErr := model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("id", row.ID).Update(ctx, db.Values{"status": "rejected", "error": fmt.Sprintf("Row could not be imported: %s", publicImportError(err))})
				if updateErr != nil {
					return updateErr
				}
			}
		}
	}
	posted, err := model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("import_id", id).WhereEq("status", "posted").Count(ctx)
	if err != nil {
		return err
	}
	rejected, err := model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("import_id", id).WhereEq("status", "rejected").Count(ctx)
	if err != nil {
		return err
	}
	state := "completed"
	if rejected > 0 {
		state = "partial"
	}
	_, err = model.Query[models.CatalogueImport]().WhereEq("business_id", businessID).WhereEq("id", id).Update(ctx, db.Values{"status": state, "posted": posted, "rejected": rejected})
	return err
}

func publicImportError(err error) string {
	if _, ok := err.(*stock.Error); ok {
		return err.Error()
	}
	if db.IsUniqueViolation(err) {
		return "identifier is already reserved"
	}
	return "validation or authorization failed; review this row"
}

func EscapeCSV(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if value != "" && (strings.ContainsRune("=+-@\t\r\n", rune(value[0])) || trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0]))) {
		return "'" + value
	}
	return value
}

func CleanupMedia(ctx context.Context) error {
	for assets, err := range model.Query[models.MediaAsset]().Where("expires_at", "<=", date.Now(ctx)).WhereIn("status", []string{"initiated", "uploaded", "rejected", "deleted"}).ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, asset := range assets {
			evidence, err := model.Query[models.StockEvidence]().WhereEq("business_id", asset.BusinessID).WhereEq("asset_id", asset.ID).Where("retain_until", ">", date.Now(ctx)).Count(ctx)
			if err != nil {
				return err
			}
			if evidence > 0 {
				continue
			}
			refs := 0
			for _, table := range []string{"product_media", "variant_media"} {
				count, err := db.Table(table).WhereEq("business_id", asset.BusinessID).WhereEq("asset_id", asset.ID).Count(ctx)
				if err != nil {
					return err
				}
				refs += count
			}
			if refs > 0 {
				continue
			}
			for _, name := range []string{"original", "96.png", "320.png", "1280.png"} {
				if err := storage.Delete(ctx, asset.StorageKey+"/"+name); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			if _, err := model.Query[models.MediaAsset]().WhereEq("id", asset.ID).Update(ctx, db.Values{"status": "purged", "error": "", "deleted_at": date.Now(ctx)}); err != nil {
				return err
			}
		}
	}
	return nil
}

func importExpiry() time.Duration { return 24 * time.Hour }
