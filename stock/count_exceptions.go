package stock

import (
	"app/models"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type CountExceptionInput struct {
	VariantID int64  `json:"variant_id,string"`
	LotID     int64  `json:"lot_id,string"`
	SerialID  int64  `json:"serial_id,string"`
	Bucket    string `json:"bucket"`
	UnitCost  string `json:"unit_cost"`
	Reason    string `json:"reason"`
}

func AddCountException(ctx context.Context, userID, businessID, countID int64, form CountExceptionInput) (Result, error) {
	initial, err := Document(ctx, businessID, countID, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.review", initial.BranchID, "count.exception", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, countID, true)
		if err != nil {
			return Result{}, err
		}
		if doc.Kind != "count" || (doc.Status != "counting" && doc.Status != "recount_required") {
			return Result{}, Conflict("INVALID_STATE", "Exceptions can only be added to an active count.")
		}
		if len(form.Reason) < 3 || len(form.Reason) > 1000 {
			return Result{}, Invalid("Record the ownership investigation and exception reason.")
		}
		variant, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", form.VariantID).First(ctx)
		if err != nil {
			return Result{}, auth.DenyAsNotFound()
		}
		scope, err := countScope(doc)
		if err != nil {
			return Result{}, err
		}
		if scope.Mode == "category" {
			product, err := model.Find[models.Product](ctx, variant.ProductID)
			if err != nil {
				return Result{}, err
			}
			if product.CategoryID != scope.CategoryID {
				return Result{}, Invalid("Item is outside this category count.")
			}
		}
		if scope.Mode == "variants" {
			found := false
			for _, id := range scope.VariantIDs {
				found = found || id == Ref(variant.ID)
			}
			if !found {
				return Result{}, Invalid("Item is outside this count's selected scope.")
			}
		}
		if scope.Mode == "abc" && variant.ABCGrade != scope.ABC {
			return Result{}, Invalid("Item is outside this ABC count.")
		}
		if variant.Tracking == "lot" {
			if _, err := model.Query[models.InventoryLot]().WhereEq("business_id", businessID).WhereEq("variant_id", variant.ID).WhereEq("id", form.LotID).First(ctx); err != nil {
				return Result{}, Invalid("Identify the existing owned lot before adding an exception.")
			}
		}
		if variant.Tracking == "serial" {
			serial, err := model.Query[models.InventorySerial]().WhereEq("business_id", businessID).WhereEq("variant_id", variant.ID).WhereEq("id", form.SerialID).First(ctx)
			if err != nil || serial.LocationID != doc.LocationID || serial.TransitID != 0 {
				return Result{}, Conflict("OWNERSHIP_UNRESOLVED", "The serial's ownership and location must be resolved before counting it.")
			}
		}
		if variant.Tracking == "none" && (form.SerialID != 0 || form.LotID != 0) {
			return Result{}, Invalid("This variant is not tracked.")
		}
		if form.Bucket == "" {
			form.Bucket = "sellable"
		}
		if form.Bucket == "transit" {
			return Result{}, Invalid("Transit cannot be added to a physical location count.")
		}
		conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", variant.ID).WhereEq("factor", 1).OrderBy("id").First(ctx)
		if err != nil {
			return Result{}, err
		}
		cost, err := Cost(form.UnitCost)
		if err != nil {
			return Result{}, err
		}
		balance, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).WhereEq("location_id", doc.LocationID).WhereEq("variant_id", variant.ID).WhereEq("tracking_key", TrackingKey(form.LotID, form.SerialID)).WhereEq("bucket", form.Bucket).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return Result{}, err
		}
		if err == nil && !balance.Quantity.IsZero() {
			return Result{}, Invalid("Existing stock should already be in the frozen snapshot.")
		}
		count, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", countID).WhereEq("variant_id", variant.ID).WhereEq("lot_id", form.LotID).WhereEq("serial_id", form.SerialID).WhereEq("bucket", form.Bucket).Count(ctx)
		if err != nil {
			return Result{}, err
		}
		if count > 0 {
			return Result{}, Conflict("EXCEPTION_EXISTS", "This item already has a snapshot line.")
		}
		line := models.StockDocumentLine{BusinessID: businessID, DocumentID: countID, VariantID: variant.ID, ConversionID: conversion.ID, Factor: numeric.FromInt(1), LocationID: doc.LocationID, LotID: form.LotID, SerialID: form.SerialID, Bucket: form.Bucket, UnitCost: cost, Reason: form.Reason, SKU: variant.SKU, Name: variant.Name}
		line.CostReviewed = true
		if err := model.Create(ctx, &line); err != nil {
			return Result{}, err
		}
		if err := Audit(ctx, actor, doc.BranchID, "count.exception_added", "stock_document_line", line.ID, form.Reason, map[string]string{"variant_id": Ref(variant.ID)}); err != nil {
			return Result{}, err
		}
		return Result{DocumentID: line.ID, State: "expected_zero"}, nil
	})
}
