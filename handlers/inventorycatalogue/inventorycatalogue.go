package inventorycatalogue

import (
	"app/access"
	"app/catalogue"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"go.laravel.com/web"
	"io"
)

func Store(r *web.Request) *web.Response { return save(r, 0) }
func Update(r *web.Request) *web.Response {
	id := inventoryhttp.ID(r, "record")
	if id <= 0 {
		return web.Abort(404)
	}
	return save(r, id)
}
func save(r *web.Request, id int64) *web.Response {
	user, business := models.CurrentUser(r).ID, access.From(r).Business.ID
	switch r.PathValue("resource") {
	case "products":
		return inventoryhttp.Form[catalogue.ProductInput](r, func(f catalogue.ProductInput) (stock.Result, error) {
			for i := range f.Variants {
				f.Variants[i].SKU = ""
			}
			return catalogue.SaveProduct(r, user, business, id, f)
		})
	case "variants":
		return inventoryhttp.Form[struct {
			catalogue.VariantInput
			ProductID int64 `json:"product_id,string"`
			Revision  int64 `json:"revision"`
		}](r, func(f struct {
			catalogue.VariantInput
			ProductID int64 `json:"product_id,string"`
			Revision  int64 `json:"revision"`
		}) (stock.Result, error) {
			f.SKU = ""
			return catalogue.SaveVariant(r, user, business, f.ProductID, id, f.Revision, f.VariantInput)
		})
	case "categories", "brands":
		return inventoryhttp.Form[catalogue.MasterInput](r, func(f catalogue.MasterInput) (stock.Result, error) {
			return catalogue.SaveMaster(r, user, business, id, r.PathValue("resource"), f)
		})
	case "suppliers":
		return inventoryhttp.Form[catalogue.SupplierInput](r, func(f catalogue.SupplierInput) (stock.Result, error) {
			return catalogue.SaveSupplier(r, user, business, id, f)
		})
	case "supplier-products":
		return inventoryhttp.Form[struct {
			catalogue.SupplierProductInput
			SupplierID int64 `json:"supplier_id,string"`
		}](r, func(f struct {
			catalogue.SupplierProductInput
			SupplierID int64 `json:"supplier_id,string"`
		}) (stock.Result, error) {
			return catalogue.MapSupplierProduct(r, user, business, f.SupplierID, f.SupplierProductInput)
		})
	case "scanners":
		return inventoryhttp.Form[catalogue.ScannerInput](r, func(f catalogue.ScannerInput) (stock.Result, error) {
			return catalogue.SaveScanner(r, user, business, id, f)
		})
	case "parsers":
		return inventoryhttp.Form[catalogue.ParserInput](r, func(f catalogue.ParserInput) (stock.Result, error) {
			return catalogue.SaveParser(r, user, business, id, f)
		})
	case "assortments":
		return inventoryhttp.Form[catalogue.AssortmentInput](r, func(f catalogue.AssortmentInput) (stock.Result, error) {
			return catalogue.SaveAssortment(r, user, business, f)
		})
	case "label-templates":
		return inventoryhttp.Form[catalogue.LabelTemplateInput](r, func(f catalogue.LabelTemplateInput) (stock.Result, error) {
			return catalogue.SaveLabelTemplate(r, user, business, f)
		})
	case "label-jobs":
		return inventoryhttp.Form[catalogue.LabelJobInput](r, func(f catalogue.LabelJobInput) (stock.Result, error) {
			return catalogue.CreateLabelJob(r, user, business, r.Header.Get("Idempotency-Key"), f)
		})
	case "imports":
		data, err := io.ReadAll(io.LimitReader(r.Body, 5*1024*1024+1))
		if err != nil {
			return web.Fail(err)
		}
		result, err := catalogue.PreviewImport(r, user, business, data)
		return inventoryhttp.Reply(result, err)
	case "media-manifests":
		data, err := io.ReadAll(io.LimitReader(r.Body, 5*1024*1024+1))
		if err != nil {
			return web.Fail(err)
		}
		result, err := catalogue.PreviewManifest(r, user, business, data)
		return inventoryhttp.Reply(result, err)
	}
	return web.Abort(404)
}

func Show(r *web.Request) *web.Response {
	f, err := r.Validate[catalogue.ScanInput]()
	if err != nil {
		return web.Fail(err)
	}
	result, err := catalogue.Resolve(r, access.From(r), f)
	return inventoryhttp.Reply(result, err)
}
