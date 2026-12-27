package catalogue

import (
	"context"
	"strconv"
	"strings"

	"app/models"
	"app/stock"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func mapValues(pairs ...any) db.Values {
	result := db.Values{}
	for i := 0; i < len(pairs); i += 2 {
		result[pairs[i].(string)] = pairs[i+1]
	}
	return result
}

func BarcodeKey(value, format string) (string, error) {
	if len(value) == 0 || len(value) > 128 || strings.TrimSpace(value) != value {
		return "", stock.Invalid("Barcode must contain between 1 and 128 characters without surrounding whitespace.")
	}
	if format == "EAN8" || format == "EAN13" || format == "UPCA" {
		length := map[string]int{"EAN8": 8, "EAN13": 13, "UPCA": 12}[format]
		if len(value) != length {
			return "", stock.Invalid("Barcode length does not match its format.")
		}
		sum := 0
		for i := len(value) - 2; i >= 0; i-- {
			if value[i] < '0' || value[i] > '9' {
				return "", stock.Invalid("GTIN codes must contain digits only.")
			}
			weight := 3
			if (len(value)-2-i)%2 == 1 {
				weight = 1
			}
			sum += int(value[i]-'0') * weight
		}
		if value[len(value)-1] < '0' || value[len(value)-1] > '9' || int(value[len(value)-1]-'0') != (10-sum%10)%10 {
			return "", stock.Invalid("GTIN check digit is invalid.")
		}
		return "gtin:" + strings.Repeat("0", 14-len(value)) + value, nil
	}
	if format != "CODE128" {
		return "", stock.Invalid("Supported formats are EAN8, EAN13, UPCA and CODE128.")
	}
	for _, r := range value {
		if r < 32 || r > 126 {
			return "", stock.Invalid("Code 128 identifiers must use printable ASCII.")
		}
	}
	return "code:" + value, nil
}

type BarcodeInput struct {
	Value        string `json:"value"`
	Format       string `json:"format"`
	ConversionID int64  `json:"conversion_id,string"`
	Status       string `json:"status"`
}

func AssignBarcode(ctx context.Context, userID, businessID, variantID int64, form BarcodeInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "catalogue.manage", 0, "barcode.assign", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.identifiers.manage", 0) {
			return stock.Result{}, auth.Deny("Identifier permission is required.")
		}
		variant, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", variantID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", variant.ID).WhereEq("id", form.ConversionID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		key, err := BarcodeKey(form.Value, form.Format)
		if err != nil {
			return stock.Result{}, err
		}
		if form.Status == "" {
			form.Status = "active"
		}
		if form.Status != "active" && form.Status != "inactive" {
			return stock.Result{}, stock.Invalid("Invalid barcode status.")
		}
		profiles, err := model.Query[models.BarcodeParser]().WhereEq("business_id", businessID).WhereEq("enabled", true).Get(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		for _, profile := range profiles {
			if strings.HasPrefix(form.Value, profile.Prefix) {
				return stock.Result{}, stock.Conflict("AMBIGUOUS_CODE", "This code overlaps an enabled variable-measure prefix.")
			}
		}
		previous, err := model.Query[models.Barcode]().WhereEq("business_id", businessID).WhereEq("lookup_key", key).OrderByDesc("version").Get(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		version := int64(1)
		if len(previous) > 0 {
			version = previous[0].Version + 1
		}
		item := models.Barcode{BusinessID: businessID, VariantID: variantID, Value: form.Value, Format: form.Format, LookupKey: key, ConversionID: conversion.ID, Version: version, Status: form.Status}
		if err := model.Create(ctx, &item); err != nil {
			return stock.Result{}, err
		}
		if err := reserveIdentifier(ctx, businessID, variantID, "barcode", key, item.ID, form.Status); err != nil {
			return stock.Result{}, err
		}
		if _, err := model.Query[models.Barcode]().WhereEq("business_id", businessID).WhereEq("lookup_key", key).Where("id", "!=", item.ID).Update(ctx, db.Values{"status": "superseded"}); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, 0, "catalogue.barcode_assigned", "barcode", item.ID, "Barcode mapping version updated", map[string]string{"variant_id": stock.Ref(variantID), "status": form.Status}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: item.Status, Revision: item.Version}, nil
	})
}

type ScanInput struct {
	RawCode    string `json:"raw_code"`
	Context    string `json:"context"`
	DocumentID int64  `json:"document_id,string"`
	BranchID   int64  `json:"branch_id,string"`
}
type ScanResult struct {
	Status       string `json:"status"`
	VariantID    int64  `json:"variant_id,string"`
	Name         string `json:"name"`
	SKU          string `json:"sku"`
	Tracking     string `json:"tracking"`
	BarcodeID    int64  `json:"barcode_id,string"`
	ConversionID int64  `json:"conversion_id,string"`
	Unit         string `json:"unit"`
	Factor       string `json:"factor"`
	Quantity     string `json:"quantity"`
	MediaURL     string `json:"media_url"`
	Lot          string `json:"lot"`
	Serial       string `json:"serial"`
	ExpiresOn    string `json:"expires_on"`
}

func Resolve(ctx context.Context, actor models.WorkspaceAccess, form ScanInput) (ScanResult, error) {
	result := ScanResult{Status: "RESOLVED", Quantity: "1"}
	raw := strings.TrimSuffix(strings.TrimSuffix(form.RawCode, "\n"), "\r")
	if len(raw) == 0 || len(raw) > 256 {
		return result, stock.Invalid("Enter a barcode or SKU up to 256 characters.")
	}
	permissions := map[string]string{"lookup": "catalogue.view", "receiving": "receiving.post", "dispatch": "transfers.dispatch", "transfer_receipt": "transfers.receive", "count": "counts.enter"}
	permission, ok := permissions[form.Context]
	if !ok {
		return result, stock.Invalid("Unsupported scan context.")
	}
	if form.Context == "lookup" {
		if !actor.CanAny("catalogue.view") && !actor.CanAny("inventory.view") {
			return result, auth.Deny("Catalogue visibility is required.")
		}
	} else {
		doc, err := stock.Document(ctx, actor.Business.ID, form.DocumentID, false)
		if err != nil {
			return result, err
		}
		branchID := doc.BranchID
		if form.Context == "transfer_receipt" {
			branchID = doc.DestinationBranchID
		}
		if !actor.Can(permission, branchID) {
			return result, auth.Deny("You cannot scan in this workflow or branch.")
		}
		if form.Context == "count" {
			count, err := db.Table("count_assignments as a").WhereEq("a.business_id", actor.Business.ID).WhereEq("a.count_id", doc.ID).WhereEq("a.assignee_id", actor.Membership.ID).WhereIn("a.status", []string{"assigned", "counting"}).Count(ctx)
			if err != nil {
				return result, err
			}
			if count == 0 {
				return result, auth.Deny("An active count assignment is required.")
			}
		}
	}
	key := "code:" + raw
	for format, length := range map[string]int{"EAN8": 8, "UPCA": 12, "EAN13": 13} {
		if len(raw) == length {
			if candidate, err := BarcodeKey(raw, format); err == nil {
				key = candidate
				break
			}
		}
	}
	registry, err := model.Query[models.IdentifierRegistry]().WhereEq("business_id", actor.Business.ID).WhereEq("namespace", "barcode").WhereEq("lookup_key", key).First(ctx)
	if db.IsNotFound(err) {
		registry, err = model.Query[models.IdentifierRegistry]().WhereEq("business_id", actor.Business.ID).WhereEq("namespace", "sku").WhereEq("lookup_key", strings.ToUpper(raw)).First(ctx)
		if db.IsNotFound(err) {
			return resolveVariable(ctx, actor, form, raw)
		}
	}
	if err != nil {
		return result, err
	}
	if registry.Status != "active" {
		return result, &stock.Error{Code: "INACTIVE_ITEM", Message: "This identifier is inactive.", Status: 422}
	}
	variant, err := model.Query[models.Variant]().WhereEq("business_id", actor.Business.ID).WhereEq("id", registry.VariantID).First(ctx)
	if err != nil {
		return result, auth.DenyAsNotFound()
	}
	product, err := model.Query[models.Product]().WhereEq("business_id", actor.Business.ID).WhereEq("id", variant.ProductID).First(ctx)
	if err != nil {
		return result, err
	}
	if variant.Status != "active" || product.Status != "active" {
		return result, &stock.Error{Code: "INACTIVE_ITEM", Message: "This item is archived. Use its authorized correction or return workflow.", Status: 422}
	}
	var conversion models.UnitConversion
	if registry.Namespace == "barcode" {
		barcode, err := model.Query[models.Barcode]().WhereEq("business_id", actor.Business.ID).WhereEq("id", registry.ReferenceID).First(ctx)
		if err != nil {
			return result, err
		}
		result.BarcodeID = barcode.ID
		conversion, err = model.Find[models.UnitConversion](ctx, barcode.ConversionID)
		if err != nil {
			return result, err
		}
		if conversion.Status != "active" {
			return result, stock.Conflict("PACK_MAPPING_CHANGED", "This barcode uses a superseded pack conversion. Ask catalogue staff to update the mapping.")
		}
	} else {
		conversion, err = model.Query[models.UnitConversion]().WhereEq("business_id", actor.Business.ID).WhereEq("variant_id", variant.ID).WhereEq("factor", 1).WhereEq("status", "active").OrderBy("id").First(ctx)
		if err != nil {
			return result, err
		}
	}
	result.VariantID = variant.ID
	result.Name = product.Name + " · " + variant.Name
	result.SKU = variant.SKU
	result.Tracking = variant.Tracking
	result.ConversionID = conversion.ID
	result.Unit = conversion.Code
	result.Factor = conversion.Factor.String()
	result.MediaURL = ThumbnailURL(ctx, actor.Business.ID, product.ID, variant.ID)
	return result, nil
}

func resolveVariable(ctx context.Context, actor models.WorkspaceAccess, form ScanInput, raw string) (ScanResult, error) {
	result := ScanResult{}
	profiles, err := model.Query[models.BarcodeParser]().WhereEq("business_id", actor.Business.ID).WhereEq("enabled", true).OrderBy("id").Get(ctx)
	if err != nil {
		return result, err
	}
	var matched *models.BarcodeParser
	for i := range profiles {
		if strings.HasPrefix(raw, profiles[i].Prefix) {
			if matched != nil {
				return result, &stock.Error{Code: "AMBIGUOUS_CODE", Message: "More than one parser matches this code.", Status: 422}
			}
			matched = &profiles[i]
		}
	}
	if matched == nil {
		return result, &stock.Error{Code: "UNKNOWN_CODE", Message: "No catalogue mapping exists. Search manually or ask authorized catalogue staff to assign the code.", Status: 422}
	}
	if matched.Mode != "weight" {
		return result, &stock.Error{Code: "UNSUPPORTED_FORMAT", Message: "Use an enabled weight profile or enter the tracking details manually.", Status: 422}
	}
	if matched.VariantStart < 0 || matched.QuantityStart < 0 || matched.VariantLength < 1 || matched.QuantityLength < 1 || matched.VariantStart+matched.VariantLength > len(raw) || matched.QuantityStart+matched.QuantityLength > len(raw) {
		return result, stock.Invalid("The code does not fit the configured parser.")
	}
	code := raw[matched.VariantStart : matched.VariantStart+matched.VariantLength]
	amount := raw[matched.QuantityStart : matched.QuantityStart+matched.QuantityLength]
	whole, err := strconv.ParseInt(amount, 10, 64)
	if err != nil || whole <= 0 || matched.DecimalPlaces < 0 || matched.DecimalPlaces > 6 {
		return result, stock.Invalid("Variable quantity is invalid.")
	}
	copy := form
	copy.RawCode = code
	result, err = resolveExactSKU(ctx, actor, copy)
	if err != nil {
		return result, err
	}
	if len(amount) <= matched.DecimalPlaces {
		amount = strings.Repeat("0", matched.DecimalPlaces-len(amount)+1) + amount
	}
	if matched.DecimalPlaces > 0 {
		at := len(amount) - matched.DecimalPlaces
		amount = amount[:at] + "." + amount[at:]
	}
	quantity, err := stock.Q(amount)
	if err != nil {
		return result, err
	}
	result.Quantity = quantity.String()
	return result, nil
}

func resolveExactSKU(ctx context.Context, actor models.WorkspaceAccess, form ScanInput) (ScanResult, error) {
	// A parser may only select an explicitly registered SKU; nested parser dispatch is prohibited.
	registry, err := model.Query[models.IdentifierRegistry]().WhereEq("business_id", actor.Business.ID).WhereEq("namespace", "sku").WhereEq("lookup_key", strings.ToUpper(form.RawCode)).WhereEq("status", "active").First(ctx)
	if err != nil {
		return ScanResult{}, &stock.Error{Code: "UNKNOWN_CODE", Message: "The parser's product reference has no SKU mapping.", Status: 422}
	}
	variant, err := model.Find[models.Variant](ctx, registry.VariantID)
	if err != nil {
		return ScanResult{}, err
	}
	form.RawCode = variant.SKU
	return Resolve(ctx, actor, form)
}
