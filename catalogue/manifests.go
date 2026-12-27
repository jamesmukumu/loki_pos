package catalogue

import (
	"app/models"
	"app/stock"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"strconv"
	"strings"
)

type ManifestRow struct {
	SKU      string `json:"sku"`
	AssetID  int64  `json:"asset_id,string"`
	Filename string `json:"filename"`
	Alt      string `json:"alt"`
	Primary  bool   `json:"primary"`
}

func PreviewManifest(ctx context.Context, userID, businessID int64, data []byte) (stock.Result, error) {
	if len(data) > 5*1024*1024 {
		return stock.Result{}, stock.Invalid("Manifest exceeds 5 MB.")
	}
	return stock.Change(ctx, userID, businessID, "catalogue.import", 0, "media.manifest.preview", "", nil, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.media.manage", 0) || !actor.Can("catalogue.manage", 0) {
			return stock.Result{}, auth.Deny("Catalogue and media management permissions are required.")
		}
		reader := csv.NewReader(bytes.NewReader(data))
		cells, err := reader.ReadAll()
		if err != nil || len(cells) < 2 || len(cells) > 5001 {
			return stock.Result{}, stock.Invalid("Use a manifest with a header and up to 5,000 image rows.")
		}
		header := strings.Join(cells[0], ",")
		if header != "sku,asset_id,filename,alt,primary" {
			return stock.Result{}, stock.Invalid("Manifest columns must be sku,asset_id,filename,alt,primary.")
		}
		job := models.CatalogueImport{BusinessID: businessID, CreatedBy: actor.Membership.ID, Kind: "media", Status: "preview", Revision: 1}
		if err := model.Create(ctx, &job); err != nil {
			return stock.Result{}, err
		}
		seen := map[string]bool{}
		for index, cells := range cells[1:] {
			if len(cells) != 5 {
				return stock.Result{}, stock.Invalid("Every manifest row must have five columns.")
			}
			assetID, err := strconv.ParseInt(cells[1], 10, 64)
			if err != nil {
				return stock.Result{}, stock.Invalid("Asset IDs must be decimal references.")
			}
			row := ManifestRow{SKU: strings.ToUpper(strings.TrimSpace(cells[0])), AssetID: assetID, Filename: strings.TrimSpace(cells[2]), Alt: cells[3], Primary: cells[4] == "true"}
			problem := ""
			variantID := int64(0)
			identity, err := model.Query[models.IdentifierRegistry]().WhereEq("business_id", businessID).WhereEq("namespace", "sku").WhereEq("lookup_key", row.SKU).First(ctx)
			if db.IsNotFound(err) {
				problem = "SKU was not found"
			} else if err != nil {
				return stock.Result{}, err
			} else {
				variantID = identity.VariantID
			}
			asset, err := model.Query[models.MediaAsset]().WhereEq("business_id", businessID).WhereEq("document_id", 0).WhereEq("id", assetID).WhereEq("status", "ready").WhereNull("deleted_at").First(ctx)
			if err != nil {
				if !db.IsNotFound(err) {
					return stock.Result{}, err
				}
				problem = "Image must finish private validation before attachment"
			}
			_ = asset
			key := stock.Ref(variantID) + ":" + stock.Ref(assetID)
			if seen[key] {
				problem = "Duplicate variant / asset mapping"
			}
			seen[key] = true
			if len(row.Filename) == 0 || len(row.Filename) > 255 || strings.ContainsAny(row.Filename, "/\\") || len(row.Alt) > 255 || (cells[4] != "true" && cells[4] != "false") {
				problem = "Use a plain filename, alt text under 255 characters and true/false for primary"
			}
			payload, _ := json.Marshal(row)
			item := models.CatalogueImportRow{BusinessID: businessID, ImportID: job.ID, RowNumber: index + 1, Payload: string(payload), VariantID: variantID, Status: "valid", Error: problem}
			if problem != "" {
				item.Status = "rejected"
				job.Rejected++
			}
			if err := model.Create(ctx, &item); err != nil {
				return stock.Result{}, err
			}
			job.Total++
		}
		if err := model.Save(ctx, &job); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: job.ID, State: job.Status, Revision: job.Revision}, nil
	})
}
func ProcessManifest(ctx context.Context, job models.CatalogueImport) error {
	if job.Status == "completed" {
		return nil
	}
	member, err := model.Query[models.Membership]().WhereEq("business_id", job.BusinessID).WhereEq("id", job.CreatedBy).First(ctx)
	if err != nil {
		return err
	}
	for batch, err := range model.Query[models.CatalogueImportRow]().WhereEq("business_id", job.BusinessID).WhereEq("import_id", job.ID).WhereEq("status", "valid").OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, row := range batch {
			_, err := stock.Change(ctx, member.UserID, job.BusinessID, "catalogue.import", 0, "manifest.row:"+stock.Ref(row.ID), "row-"+stock.Ref(row.ID), row.Payload, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
				if !actor.Can("catalogue.media.manage", 0) || !actor.Can("catalogue.manage", 0) {
					return stock.Result{}, auth.Deny("Media permissions revoked.")
				}
				var input ManifestRow
				if err := json.Unmarshal([]byte(row.Payload), &input); err != nil {
					return stock.Result{}, err
				}
				links, err := model.Query[models.VariantMedia]().WhereEq("business_id", job.BusinessID).WhereEq("variant_id", row.VariantID).OrderBy("position").Get(ctx)
				if err != nil {
					return stock.Result{}, err
				}
				images := []MediaAttachment{}
				primary := int64(0)
				exists := false
				for _, link := range links {
					images = append(images, MediaAttachment{AssetID: link.AssetID, Alt: link.Alt})
					if link.Primary {
						primary = link.AssetID
					}
					if link.AssetID == input.AssetID {
						exists = true
					}
				}
				if !exists {
					images = append(images, MediaAttachment{AssetID: input.AssetID, Alt: input.Alt})
				}
				if input.Primary {
					primary = input.AssetID
				}
				if _, err := SaveGallery(ctx, member.UserID, job.BusinessID, row.VariantID, true, GalleryInput{Images: images, PrimaryID: primary}); err != nil {
					return stock.Result{}, err
				}
				if _, err := model.Query[models.CatalogueImportRow]().WhereEq("id", row.ID).Update(ctx, db.Values{"status": "posted", "error": ""}); err != nil {
					return stock.Result{}, err
				}
				return stock.Result{DocumentID: row.VariantID, State: "posted"}, nil
			})
			if err != nil {
				if err := stopImportOnPermission(err); err != nil {
					return err
				}
				if _, updateErr := model.Query[models.CatalogueImportRow]().WhereEq("id", row.ID).Update(ctx, db.Values{"status": "rejected", "error": publicImportError(err)}); updateErr != nil {
					return updateErr
				}
			}
		}
	}
	return finishImport(ctx, job.BusinessID, job.ID)
}
func finishImport(ctx context.Context, businessID, id int64) error {
	posted, err := model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("import_id", id).WhereEq("status", "posted").Count(ctx)
	if err != nil {
		return err
	}
	rejected, err := model.Query[models.CatalogueImportRow]().WhereEq("business_id", businessID).WhereEq("import_id", id).WhereEq("status", "rejected").Count(ctx)
	if err != nil {
		return err
	}
	status := "completed"
	if rejected > 0 {
		status = "partial"
	}
	_, err = model.Query[models.CatalogueImport]().WhereEq("business_id", businessID).WhereEq("id", id).Update(ctx, db.Values{"status": status, "posted": posted, "rejected": rejected})
	return err
}
func stopImportOnPermission(err error) error {
	if db.FailureOf(err) == db.Deadlock || db.FailureOf(err) == db.LockTimeout {
		return err
	}
	if status, ok := err.(interface{ StatusCode() int }); ok && (status.StatusCode() == 403 || status.StatusCode() == 404) {
		return err
	}
	return nil
}
