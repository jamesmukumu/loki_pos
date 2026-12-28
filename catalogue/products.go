package catalogue

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/stock"
)

var skuPattern = regexp.MustCompile(`^[A-Z0-9._-]{1,64}$`)
var alphanumeric = regexp.MustCompile(`[A-Z0-9]`)

type VariantInput struct {
	Name       string `json:"name"`
	SKU        string `json:"sku"`
	BaseUnit   string `json:"base_unit"`
	Tracking   string `json:"tracking"`
	Attributes string `json:"attributes"`
	Status     string `json:"status"`
	ABCGrade   string `json:"abc_grade"`
}
type ProductInput struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	CategoryID  int64          `json:"category_id,string"`
	BrandID     int64          `json:"brand_id,string"`
	Status      string         `json:"status"`
	Revision    int64          `json:"revision"`
	Variants    []VariantInput `json:"variants"`
}

func unit(ctx context.Context, businessID int64, code string) (models.InventoryUnit, error) {
	dimension, precision := "count", 0
	switch code {
	case "each":
	case "kg", "g":
		dimension = "mass"
		precision = 6
	case "l", "ml":
		dimension = "volume"
		precision = 6
	case "m":
		dimension = "length"
		precision = 6
	default:
		return models.InventoryUnit{}, stock.Invalid("Choose each, kg, g, l, ml or m as the base unit.")
	}
	item, _, err := model.FirstOrCreate[models.InventoryUnit](ctx, db.Values{"business_id": businessID, "code": code}, db.Values{"id": stock.NewID(ctx), "name": code, "dimension": dimension, "precision": precision})
	return item, err
}

func SaveProduct(ctx context.Context, userID, businessID, id int64, form ProductInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "catalogue.manage", 0, "product.save", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		form.Name = strings.TrimSpace(form.Name)
		if form.Name == "" || len(form.Name) > 255 || len(form.Description) > 10000 {
			return stock.Result{}, stock.Invalid("Enter a product name up to 255 characters and a description up to 10,000 characters.")
		}
		if form.Status == "" {
			form.Status = "active"
		}
		if form.Status != "active" && form.Status != "archived" {
			return stock.Result{}, stock.Invalid("Invalid product status.")
		}
		if form.CategoryID != 0 {
			if _, err := model.Query[models.Category]().WhereEq("business_id", businessID).WhereEq("id", form.CategoryID).First(ctx); err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
		}
		if form.BrandID != 0 {
			if _, err := model.Query[models.Brand]().WhereEq("business_id", businessID).WhereEq("id", form.BrandID).First(ctx); err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
		}
		product := models.Product{BusinessID: businessID, Revision: 1, CreatedBy: actor.Membership.ID}
		if id != 0 {
			var err error
			product, err = model.Query[models.Product]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
			if product.Revision != form.Revision {
				return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Product changed. Reload before saving.")
			}
			product.Revision++
		}
		product.Name = form.Name
		product.Description = form.Description
		product.CategoryID = form.CategoryID
		product.BrandID = form.BrandID
		product.Status = form.Status
		product.UpdatedBy = actor.Membership.ID
		var saveErr error
		if id == 0 {
			saveErr = model.Create(ctx, &product)
		} else {
			saveErr = model.Save(ctx, &product)
		}
		if err := saveErr; err != nil {
			return stock.Result{}, err
		}
		if id == 0 {
			if len(form.Variants) == 0 {
				form.Variants = []VariantInput{{Name: "Default", BaseUnit: "each", Tracking: "none"}}
			}
			if len(form.Variants) > 100 {
				return stock.Result{}, stock.Invalid("A product can have up to 100 variants per request.")
			}
			for _, item := range form.Variants {
				if _, err := createVariant(ctx, actor, product, item); err != nil {
					return stock.Result{}, err
				}
			}
		}
		if err := stock.Audit(ctx, actor, 0, "catalogue.product_saved", "product", product.ID, "Product catalogue updated", map[string]any{"name": product.Name, "status": product.Status, "revision": product.Revision}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: product.ID, State: product.Status, Revision: product.Revision}, nil
	})
}

func reserveIdentifier(ctx context.Context, businessID, variantID int64, namespace, key string, ref int64, status string) error {
	item, created, err := model.FirstOrCreate[models.IdentifierRegistry](ctx, db.Values{"business_id": businessID, "namespace": namespace, "lookup_key": key}, db.Values{"id": stock.NewID(ctx), "variant_id": variantID, "reference_id": ref, "status": status})
	if err != nil {
		return err
	}
	if item.VariantID != variantID {
		return stock.Conflict("IDENTIFIER_RESERVED", "This identifier is already reserved for another variant, including archived aliases.")
	}
	if !created {
		item.ReferenceID = ref
		item.Status = status
		return model.Save(ctx, &item)
	}
	return nil
}

func createVariant(ctx context.Context, actor models.WorkspaceAccess, product models.Product, form VariantInput) (models.Variant, error) {
	item := models.Variant{ID: stock.NewID(ctx), BusinessID: actor.Business.ID, ProductID: product.ID, Name: strings.TrimSpace(form.Name), Attributes: form.Attributes, Tracking: form.Tracking, Status: "active", Revision: 1, StockTracked: true}
	if item.Name == "" {
		item.Name = "Default"
	}
	if form.ABCGrade == "" {
		form.ABCGrade = "C"
	}
	if form.ABCGrade != "A" && form.ABCGrade != "B" && form.ABCGrade != "C" {
		return item, stock.Invalid("ABC grade must be A, B or C.")
	}
	item.ABCGrade = form.ABCGrade
	if len(item.Name) > 255 || len(form.Attributes) > 4000 {
		return item, stock.Invalid("Variant details are too long.")
	}
	if form.BaseUnit == "" {
		form.BaseUnit = "each"
	}
	u, err := unit(ctx, actor.Business.ID, form.BaseUnit)
	if err != nil {
		return item, err
	}
	item.BaseUnitID = u.ID
	if item.Tracking == "" {
		item.Tracking = "none"
	}
	if item.Tracking != "none" && item.Tracking != "lot" && item.Tracking != "serial" {
		return item, stock.Invalid("Tracking must be none, lot or serial.")
	}
	if item.Tracking == "serial" && u.Precision != 0 {
		return item, stock.Invalid("Serial tracking requires whole units.")
	}
	item.SKU = strings.ToUpper(strings.TrimSpace(form.SKU))
	if item.SKU == "" {
		item.SKU, err = models.NewBusinessCode(ctx, actor.Business, "variants")
		if err != nil {
			return item, err
		}
	}
	if !skuPattern.MatchString(item.SKU) || !alphanumeric.MatchString(item.SKU) {
		return item, stock.Invalid("SKU must contain 1–64 letters, digits, hyphens, underscores or dots.")
	}
	if err := model.Create(ctx, &item); err != nil {
		if db.IsUniqueViolation(err) {
			err = stock.Conflict("IDENTIFIER_RESERVED", "SKU already exists in this business.")
		}
		return item, err
	}
	if err := reserveIdentifier(ctx, item.BusinessID, item.ID, "sku", item.SKU, item.ID, "active"); err != nil {
		return item, err
	}
	conversion := models.UnitConversion{BusinessID: item.BusinessID, VariantID: item.ID, Code: form.BaseUnit, UnitID: u.ID, Factor: numeric.FromInt(1), Version: 1, Status: "active"}
	if err := model.Create(ctx, &conversion); err != nil {
		return item, err
	}
	barcode := models.Barcode{ID: stock.NewID(ctx), BusinessID: item.BusinessID, VariantID: item.ID, Format: "CODE128", ConversionID: conversion.ID, Version: 1, Status: "active"}
	barcode.Value, err = models.NewBusinessCode(ctx, actor.Business, "barcodes")
	if err != nil {
		return item, err
	}
	barcode.LookupKey = "code:" + barcode.Value
	if err := model.Create(ctx, &barcode); err != nil {
		return item, err
	}
	if err := reserveIdentifier(ctx, item.BusinessID, item.ID, "barcode", barcode.LookupKey, barcode.ID, "active"); err != nil {
		return item, err
	}
	return item, nil
}

func SaveVariant(ctx context.Context, userID, businessID, productID, id, revision int64, form VariantInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "catalogue.manage", 0, "variant.save", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		product, err := model.Query[models.Product]().WhereEq("business_id", businessID).WhereEq("id", productID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		if product.Status != "active" {
			return stock.Result{}, stock.Conflict("INACTIVE_ITEM", "Reactivate the product before adding or changing variants.")
		}
		var item models.Variant
		if id == 0 {
			item, err = createVariant(ctx, actor, product, form)
		} else {
			item, err = model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("product_id", productID).WhereEq("id", id).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
			if item.Revision != revision {
				return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Variant changed. Reload before saving.")
			}
			if strings.TrimSpace(form.Name) == "" || len(form.Name) > 255 {
				return stock.Result{}, stock.Invalid("Enter a variant name.")
			}
			if form.SKU != "" && strings.ToUpper(strings.TrimSpace(form.SKU)) != item.SKU {
				if !actor.Can("catalogue.identifiers.manage", 0) {
					return stock.Result{}, auth.Deny("Identifier permission is required to rename an SKU.")
				}
				sku := strings.ToUpper(strings.TrimSpace(form.SKU))
				if !skuPattern.MatchString(sku) || !alphanumeric.MatchString(sku) {
					return stock.Result{}, stock.Invalid("Invalid SKU.")
				}
				if err := reserveIdentifier(ctx, businessID, item.ID, "sku", sku, item.ID, "active"); err != nil {
					return stock.Result{}, err
				}
				item.SKU = sku
			}
			if form.BaseUnit != "" || form.Tracking != "" {
				u, err := model.Find[models.InventoryUnit](ctx, item.BaseUnitID)
				if err != nil {
					return stock.Result{}, err
				}
				if (form.BaseUnit != "" && form.BaseUnit != u.Code) || (form.Tracking != "" && form.Tracking != item.Tracking) {
					return stock.Result{}, stock.Invalid("Base unit and tracking mode are fixed after variant creation. Create a new variant instead.")
				}
			}
			if form.Status != "active" && form.Status != "archived" {
				return stock.Result{}, stock.Invalid("Invalid variant status.")
			}
			item.Name = strings.TrimSpace(form.Name)
			item.Status = form.Status
			item.Attributes = form.Attributes
			if form.ABCGrade != "" {
				if form.ABCGrade != "A" && form.ABCGrade != "B" && form.ABCGrade != "C" {
					return stock.Result{}, stock.Invalid("ABC grade must be A, B or C.")
				}
				item.ABCGrade = form.ABCGrade
			}
			item.Revision++
			err = model.Save(ctx, &item)
		}
		if err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, 0, "catalogue.variant_saved", "variant", item.ID, "Variant updated", map[string]string{"sku": item.SKU, "status": item.Status}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: item.Status, Revision: item.Revision}, nil
	})
}

type ConversionInput struct {
	Code         string `json:"code"`
	ConversionID int64  `json:"conversion_id,string"`
	Unit         string `json:"unit"`
	Factor       string `json:"factor"`
}

func AddConversion(ctx context.Context, userID, businessID, variantID int64, form ConversionInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "catalogue.manage", 0, "conversion.create", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.identifiers.manage", 0) {
			return stock.Result{}, auth.Deny("Identifier permission is required.")
		}
		variant, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", variantID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		factor, err := stock.Q(form.Factor)
		if err != nil || factor.Sign() <= 0 {
			return stock.Result{}, stock.Invalid("Conversion factor must be positive with at most six decimal places.")
		}
		code := strings.TrimSpace(form.Code)
		if form.ConversionID != 0 {
			previous, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", variantID).WhereEq("id", form.ConversionID).WhereEq("status", "active").First(ctx)
			if err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
			code = previous.Code
		}
		if code == "" {
			code, err = models.NewBusinessCode(ctx, actor.Business, "unit_conversions")
			if err != nil {
				return stock.Result{}, err
			}
		}
		if code == "" || len(code) > 24 {
			return stock.Result{}, stock.Invalid("Enter a conversion code up to 24 characters.")
		}
		base, err := model.Find[models.InventoryUnit](ctx, variant.BaseUnitID)
		if err != nil {
			return stock.Result{}, err
		}
		if code == base.Code {
			return stock.Result{}, stock.Invalid("The base-unit conversion is fixed. Use a different code for packs.")
		}
		if base.Precision == 0 && !factor.Equal(factor.Round(0)) {
			return stock.Result{}, stock.Invalid("Whole-unit products require whole pack quantities.")
		}
		u := base
		if form.Unit != "" {
			u, err = unit(ctx, businessID, form.Unit)
			if err != nil {
				return stock.Result{}, err
			}
			if u.Dimension != base.Dimension {
				return stock.Result{}, stock.Invalid("The conversion unit must have the same dimension as the base unit.")
			}
		}
		old, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", variantID).WhereEq("code", code).OrderByDesc("version").Get(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		version := int64(1)
		if len(old) > 0 {
			version = old[0].Version + 1
		}
		item := models.UnitConversion{BusinessID: businessID, VariantID: variantID, Code: code, UnitID: u.ID, Factor: factor, Version: version, Status: "active"}
		if err := model.Create(ctx, &item); err != nil {
			return stock.Result{}, err
		}
		if _, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", variantID).WhereEq("code", code).Where("id", "!=", item.ID).Update(ctx, db.Values{"status": "superseded"}); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, 0, "catalogue.conversion_added", "unit_conversion", item.ID, "New conversion version", form); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: "active", Revision: version}, nil
	})
}
