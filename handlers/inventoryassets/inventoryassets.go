package inventoryassets

import (
	"app/access"
	"app/catalogue"
	"app/handlers/inventoryhttp"
	"app/inventoryjobs"
	"app/models"
	"app/stock"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
	"net/http"
)

func Store(r *web.Request) *web.Response {
	user, business, id := models.CurrentUser(r).ID, access.From(r).Business.ID, inventoryhttp.ID(r, "record")
	switch r.PathValue("resource") {
	case "job-retries":
		actor := access.From(r)
		if !actor.Can("catalogue.manage", 0) {
			return web.Abort(403)
		}
		event, err := model.Query[models.InventoryOutbox]().WhereEq("business_id", business).WhereEq("id", id).WhereIn("event_type", []string{"media.process", "labels.render", "catalogue.import"}).First(r)
		if err != nil {
			return web.Abort(404)
		}
		if event.EventType == "media.process" && !actor.Can("catalogue.media.manage", 0) || event.EventType == "catalogue.import" && !actor.Can("catalogue.import", 0) {
			return web.Abort(403)
		}
		err = inventoryjobs.Retry(r, business, id)
		if err == nil {
			inventoryhttp.Wake(r)
		}
		return inventoryhttp.Reply(map[string]string{"state": "pending"}, err)
	case "import-corrections":
		return inventoryhttp.Form[catalogue.ImportRow](r, func(f catalogue.ImportRow) (stock.Result, error) {
			return catalogue.CorrectImportRow(r, user, business, id, f)
		})
	case "lot-recalls":
		return inventoryhttp.Form[struct {
			Reason string `json:"reason"`
		}](r, func(f struct {
			Reason string `json:"reason"`
		}) (stock.Result, error) {
			return stock.RecallLot(r, user, business, id, f.Reason)
		})
	case "media":
		return inventoryhttp.Form[catalogue.MediaInput](r, func(f catalogue.MediaInput) (stock.Result, error) { return catalogue.StartUpload(r, user, business, f) })
	case "barcodes":
		return inventoryhttp.Form[catalogue.BarcodeInput](r, func(f catalogue.BarcodeInput) (stock.Result, error) {
			return catalogue.AssignBarcode(r, user, business, id, f)
		})
	case "conversions":
		return inventoryhttp.Form[catalogue.ConversionInput](r, func(f catalogue.ConversionInput) (stock.Result, error) {
			f.Code = ""
			return catalogue.AddConversion(r, user, business, id, f)
		})
	case "product-gallery", "variant-gallery":
		return inventoryhttp.Form[catalogue.GalleryInput](r, func(f catalogue.GalleryInput) (stock.Result, error) {
			return catalogue.SaveGallery(r, user, business, id, r.PathValue("resource") == "variant-gallery", f)
		})
	case "evidence":
		return inventoryhttp.Form[struct {
			AssetID int64  `json:"asset_id,string"`
			Kind    string `json:"kind"`
		}](r, func(f struct {
			AssetID int64  `json:"asset_id,string"`
			Kind    string `json:"kind"`
		}) (stock.Result, error) {
			return catalogue.AttachEvidence(r, user, business, id, f.AssetID, f.Kind)
		})
	case "restorations":
		result, err := catalogue.RestoreMedia(r, user, business, id)
		return inventoryhttp.Reply(result, err)
	case "import-confirmations":
		return inventoryhttp.Form[struct {
			Revision int64 `json:"revision"`
		}](r, func(f struct {
			Revision int64 `json:"revision"`
		}) (stock.Result, error) {
			return catalogue.ConfirmImport(r, user, business, id, f.Revision, r.Header.Get("Idempotency-Key"))
		})
	case "printed", "label-cancellations":
		result, err := catalogue.LabelMarker(r, user, business, id, r.PathValue("resource") == "label-cancellations")
		return inventoryhttp.Reply(result, err)
	}
	return web.Abort(404)
}
func Update(r *web.Request) *web.Response {
	err := catalogue.UploadContent(r, access.From(r), inventoryhttp.ID(r, "record"), r.Body)
	if err == nil {
		inventoryhttp.Wake(r)
	}
	return inventoryhttp.Reply(map[string]string{"state": "uploaded"}, err)
}
func Show(r *web.Request) *web.Response {
	actor, id := access.From(r), inventoryhttp.ID(r, "record")
	switch r.PathValue("resource") {
	case "lots", "serials":
		result, err := stock.Trace(r, actor, r.PathValue("resource"), id)
		return inventoryhttp.Reply(result, err)
	case "media":
		asset, err := model.Query[models.MediaAsset]().WhereEq("business_id", actor.Business.ID).WhereEq("id", id).WhereEq("status", "ready").WhereNull("deleted_at").First(r)
		if err != nil {
			return web.Abort(404)
		}
		if asset.DocumentID == 0 {
			if !actor.CanAny("catalogue.view") {
				return web.Abort(403)
			}
		} else {
			doc, err := stock.Document(r, actor.Business.ID, asset.DocumentID, false)
			if err != nil || !stock.CanReadDocument(r, actor, doc) {
				return web.Abort(403)
			}
		}
		size := r.URL.Query().Get("size")
		if size != "96" && size != "1280" {
			size = "320"
		}
		data, err := storage.Get(r, asset.StorageKey+"/"+size+".png")
		if err != nil {
			return web.Abort(404)
		}
		return (&web.Response{Status: 200, Body: data, Header: make(http.Header)}).WithHeader("Content-Type", "image/png").WithHeader("Cache-Control", "private, no-store").WithHeader("X-Content-Type-Options", "nosniff")
	case "label-jobs":
		job, err := model.Query[models.LabelJob]().WhereEq("business_id", actor.Business.ID).WhereEq("id", id).WhereEq("status", "ready").First(r)
		if err != nil {
			return web.Abort(404)
		}
		if !actor.Can("barcode.print", job.BranchID) || !job.ExpiresAt.After(date.Now(r)) {
			return web.Abort(403)
		}
		data, err := storage.Get(r, job.StorageKey)
		if err != nil {
			return web.Abort(404)
		}
		return (&web.Response{Status: 200, Body: data, Header: make(http.Header)}).WithHeader("Content-Type", "application/pdf").WithHeader("Content-Disposition", "inline; filename=labels-"+stock.Ref(id)+".pdf").WithHeader("Cache-Control", "private, no-store")
	}
	return web.Abort(404)
}
