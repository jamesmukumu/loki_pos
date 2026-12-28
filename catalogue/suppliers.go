package catalogue

import (
	"context"
	"net/mail"
	"strings"

	"app/models"
	"app/stock"
	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type MasterInput struct {
	Name   string `json:"name"`
	Code   string `json:"code"`
	Status string `json:"status"`
}

func SaveMaster(ctx context.Context, userID, businessID, id int64, kind string, form MasterInput) (stock.Result, error) {
	if kind != "categories" && kind != "brands" {
		return stock.Result{}, stock.Invalid("Unknown catalogue resource.")
	}
	return stock.Change(ctx, userID, businessID, "catalogue.manage", 0, "catalogue.master.save", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		form.Name = strings.TrimSpace(form.Name)
		if len(form.Name) == 0 || len(form.Name) > 120 {
			return stock.Result{}, stock.Invalid("Enter a name up to 120 characters.")
		}
		if form.Status == "" {
			form.Status = "active"
		}
		if form.Status != "active" && form.Status != "archived" {
			return stock.Result{}, stock.Invalid("Invalid status.")
		}
		if kind == "categories" {
			item := models.Category{BusinessID: businessID}
			if id != 0 {
				var err error
				item, err = model.Query[models.Category]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
				if err != nil {
					return stock.Result{}, auth.DenyAsNotFound()
				}
			}
			item.Name = form.Name
			if id == 0 {
				code, err := models.NewBusinessCode(ctx, actor.Business, "categories")
				if err != nil {
					return stock.Result{}, err
				}
				item.Code = code
			}
			item.Status = form.Status
			var saveErr error
			if item.ID == 0 {
				saveErr = model.Create(ctx, &item)
			} else {
				saveErr = model.Save(ctx, &item)
			}
			if err := saveErr; err != nil {
				return stock.Result{}, err
			}
			id = item.ID
		} else {
			item := models.Brand{BusinessID: businessID}
			if id != 0 {
				var err error
				item, err = model.Query[models.Brand]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
				if err != nil {
					return stock.Result{}, auth.DenyAsNotFound()
				}
			}
			item.Name = form.Name
			if id == 0 {
				code, err := models.NewBusinessCode(ctx, actor.Business, "brands")
				if err != nil {
					return stock.Result{}, err
				}
				item.Code = code
			}
			item.Status = form.Status
			var saveErr error
			if item.ID == 0 {
				saveErr = model.Create(ctx, &item)
			} else {
				saveErr = model.Save(ctx, &item)
			}
			if err := saveErr; err != nil {
				return stock.Result{}, err
			}
			id = item.ID
		}
		if err := stock.Audit(ctx, actor, 0, "catalogue."+kind+"_saved", kind, id, "Catalogue classification updated", form); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: id, State: form.Status}, nil
	})
}

type SupplierInput struct {
	Name      string `json:"name"`
	Code      string `json:"code"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Address   string `json:"address"`
	TermsDays int    `json:"terms_days"`
	Status    string `json:"status"`
	Revision  int64  `json:"revision"`
}

func SaveSupplier(ctx context.Context, userID, businessID, id int64, form SupplierInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "suppliers.manage", 0, "supplier.save", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		form.Name = strings.TrimSpace(form.Name)
		if len(form.Name) == 0 || len(form.Name) > 255 || len(form.Phone) > 80 || len(form.Address) > 4000 || form.TermsDays < 0 || form.TermsDays > 3650 {
			return stock.Result{}, stock.Invalid("Check the supplier name, contact details and terms.")
		}
		if form.Email != "" {
			if address, err := mail.ParseAddress(form.Email); err != nil || address.Address != form.Email || len(form.Email) > 255 {
				return stock.Result{}, stock.Invalid("Enter a valid supplier email.")
			}
		}
		if form.Status == "" {
			form.Status = "active"
		}
		if form.Status != "active" && form.Status != "archived" {
			return stock.Result{}, stock.Invalid("Invalid supplier status.")
		}
		item := models.Supplier{BusinessID: businessID, Revision: 1}
		if id != 0 {
			var err error
			item, err = model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
			if item.Revision != form.Revision {
				return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Supplier changed. Reload before saving.")
			}
			item.Revision++
		}
		item.Name = form.Name
		if id == 0 {
			code, err := models.NewBusinessCode(ctx, actor.Business, "suppliers")
			if err != nil {
				return stock.Result{}, err
			}
			item.Code = code
		}
		item.Email = form.Email
		item.Phone = form.Phone
		item.Address = form.Address
		item.TermsDays = form.TermsDays
		item.Status = form.Status
		var saveErr error
		if item.ID == 0 {
			saveErr = model.Create(ctx, &item)
		} else {
			saveErr = model.Save(ctx, &item)
		}
		if err := saveErr; err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, 0, "supplier.saved", "supplier", item.ID, "Supplier details updated", map[string]string{"name": item.Name, "status": item.Status}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: item.Status, Revision: item.Revision}, nil
	})
}

type SupplierProductInput struct {
	VariantID     int64  `json:"variant_id,string"`
	ConversionID  int64  `json:"conversion_id,string"`
	SupplierSKU   string `json:"supplier_sku"`
	UnitCost      string `json:"unit_cost"`
	MOQ           string `json:"moq"`
	OrderMultiple string `json:"order_multiple"`
	LeadTimeDays  int    `json:"lead_time_days"`
}

func MapSupplierProduct(ctx context.Context, userID, businessID, supplierID int64, form SupplierProductInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "suppliers.manage", 0, "supplier.product", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", supplierID).First(ctx); err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", form.VariantID).WhereEq("id", form.ConversionID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		cost, err := stock.Cost(form.UnitCost)
		if err != nil {
			return stock.Result{}, err
		}
		moq, err := stock.Q(form.MOQ)
		if err != nil || moq.Sign() < 0 {
			return stock.Result{}, stock.Invalid("MOQ must be nonnegative.")
		}
		multiple, err := stock.Q(form.OrderMultiple)
		if err != nil || multiple.Sign() <= 0 {
			return stock.Result{}, stock.Invalid("Order multiple must be positive.")
		}
		if len(form.SupplierSKU) > 128 || form.LeadTimeDays < 0 || form.LeadTimeDays > 3650 {
			return stock.Result{}, stock.Invalid("Check supplier SKU and lead time.")
		}
		item, _, err := model.UpdateOrCreate[models.SupplierProduct](ctx, mapValues("business_id", businessID, "supplier_id", supplierID, "variant_id", form.VariantID), mapValues("supplier_sku", form.SupplierSKU, "conversion_id", conversion.ID, "unit_cost", cost.Div(conversion.Factor, 8), "moq", moq.Mul(conversion.Factor), "order_multiple", multiple.Mul(conversion.Factor), "lead_time_days", form.LeadTimeDays))
		if err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, 0, "supplier.product_mapped", "supplier_product", item.ID, "Supplier product mapping updated", map[string]string{"variant_id": stock.Ref(form.VariantID)}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: "saved"}, nil
	})
}
