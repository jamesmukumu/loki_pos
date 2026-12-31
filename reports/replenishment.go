package reports

import (
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type Suggestion struct {
	VariantID         int64           `json:"variant_id,string"`
	SKU               string          `json:"sku"`
	SupplierID        int64           `json:"supplier_id,string"`
	Available         numeric.Decimal `json:"available"`
	OnOrder           numeric.Decimal `json:"on_order"`
	Inbound           numeric.Decimal `json:"inbound"`
	Unallocated       numeric.Decimal `json:"unallocated"`
	Position          numeric.Decimal `json:"position"`
	Minimum           numeric.Decimal `json:"minimum"`
	Maximum           numeric.Decimal `json:"maximum"`
	SafetyStock       numeric.Decimal `json:"safety_stock"`
	LeadTimeDays      int64           `json:"lead_time_days"`
	Suggested         numeric.Decimal `json:"suggested"`
	WarehouseBranchID int64           `json:"warehouse_branch_id,string"`
	WarehouseSurplus  numeric.Decimal `json:"warehouse_surplus"`
}

func Replenishment(ctx context.Context, a models.WorkspaceAccess, branchID int64) ([]Suggestion, error) {
	if !a.Can("purchasing.view", branchID) {
		return nil, auth.Deny("Purchasing view permission is required.")
	}
	policies, err := model.Query[models.BranchAssortment]().WhereEq("business_id", a.Business.ID).WhereEq("branch_id", branchID).WhereEq("enabled", true).OrderBy("variant_id").Get(ctx)
	if err != nil {
		return nil, err
	}
	rows := []Suggestion{}
	for _, p := range policies {
		v, err := model.Query[models.Variant]().WhereEq("business_id", a.Business.ID).WhereEq("id", p.VariantID).WhereEq("status", "active").First(ctx)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		row := Suggestion{VariantID: v.ID, SKU: v.SKU, SupplierID: p.SupplierID, Minimum: p.Minimum, Maximum: p.Maximum, SafetyStock: p.SafetyStock, LeadTimeDays: int64(p.LeadTimeDays)}
		items, err := position(ctx, a, Filters{Kind: "stock", BranchID: branchID, VariantID: v.ID})
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			row.Available = row.Available.Add(numeric.MustParse(item["available"]))
		}
		type amount struct{ Quantity numeric.Decimal }
		onorder, err := db.Table("stock_document_lines as l").Join("stock_documents as d", "d.id", "=", "l.document_id").WhereEq("l.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("d.branch_id", branchID).WhereEq("l.variant_id", v.ID).WhereEq("d.kind", "purchase_order").WhereIn("d.status", []string{"issued", "partially_received"}).SelectRaw("COALESCE(SUM(l.quantity-l.completed-l.cancelled),0) AS quantity").First[amount](ctx)
		if err != nil {
			return nil, err
		}
		row.OnOrder = onorder.Quantity
		inbound, err := db.Table("stock_balances as b").Join("stock_documents as d", "d.id", "=", "b.transit_id").WhereEq("b.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("d.destination_branch_id", branchID).WhereEq("b.variant_id", v.ID).WhereEq("b.bucket", "transit").SelectRaw("COALESCE(SUM(b.quantity),0) AS quantity").First[amount](ctx)
		if err != nil {
			return nil, err
		}
		row.Inbound = inbound.Quantity
		demand, err := db.Table("sale_lines as l").Join("sales as s", "s.id", "=", "l.sale_id").WhereEq("l.business_id", a.Business.ID).WhereEq("s.business_id", a.Business.ID).WhereEq("s.branch_id", branchID).WhereEq("l.variant_id", v.ID).WhereIn("s.status", []string{"draft", "partially_fulfilled"}).SelectRaw("COALESCE(SUM(l.quantity-l.fulfilled),0) AS quantity").First[amount](ctx)
		if err != nil {
			return nil, err
		}
		row.Unallocated = demand.Quantity
		row.Position = row.Available.Add(row.OnOrder).Add(row.Inbound).Sub(row.Unallocated)
		if row.Position.Cmp(p.Minimum) > 0 {
			continue
		}
		row.Suggested = p.Maximum.Sub(row.Position)
		if row.Suggested.Sign() <= 0 {
			continue
		}
		mapping, err := model.Query[models.SupplierProduct]().WhereEq("business_id", a.Business.ID).WhereEq("supplier_id", p.SupplierID).WhereEq("variant_id", v.ID).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		if err == nil {
			conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", a.Business.ID).WhereEq("variant_id", v.ID).WhereEq("id", mapping.ConversionID).First(ctx)
			if err != nil {
				return nil, err
			}
			moq := mapping.MOQ.Mul(conversion.Factor)
			multiple := mapping.OrderMultiple.Mul(conversion.Factor)
			if row.Suggested.Cmp(moq) < 0 {
				row.Suggested = moq
			}
			if multiple.Sign() > 0 {
				quotient := row.Suggested.Div(multiple, 0)
				if quotient.Mul(multiple).Cmp(row.Suggested) < 0 {
					quotient = quotient.Add(numeric.FromInt(1))
				}
				row.Suggested = quotient.Mul(multiple)
			}
		}
		for _, branch := range a.Branches {
			if branch.ID == branchID || !a.Can("inventory.view", branch.ID) {
				continue
			}
			other, err := model.Query[models.BranchAssortment]().WhereEq("business_id", a.Business.ID).WhereEq("branch_id", branch.ID).WhereEq("variant_id", v.ID).First(ctx)
			if db.IsNotFound(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			positions, err := position(ctx, a, Filters{Kind: "stock", BranchID: branch.ID, VariantID: v.ID})
			if err != nil {
				return nil, err
			}
			available := numeric.Decimal{}
			for _, item := range positions {
				available = available.Add(numeric.MustParse(item["available"]))
			}
			surplus := available.Sub(other.Maximum)
			if surplus.Cmp(row.WarehouseSurplus) > 0 {
				row.WarehouseBranchID = branch.ID
				row.WarehouseSurplus = surplus
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

type ReplenishInput struct {
	BranchID         int64  `json:"branch_id,string"`
	VariantID        int64  `json:"variant_id,string"`
	SourceBranchID   int64  `json:"source_branch_id,string"`
	LocationID       int64  `json:"location_id,string"`
	SourceLocationID int64  `json:"source_location_id,string"`
	Quantity         string `json:"quantity"`
	Kind             string `json:"kind"`
}

func Propose(ctx context.Context, userID, businessID int64, key string, f ReplenishInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	q, err := stock.Q(f.Quantity)
	if err != nil || q.Sign() <= 0 {
		return stock.Result{}, stock.Invalid("Enter a positive replenishment quantity.")
	}
	permission := "purchasing.create"
	if f.Kind == "transfer" {
		permission = "transfers.request"
	} else if f.Kind != "purchase_order" {
		return stock.Result{}, stock.Invalid("Choose a purchase order or transfer draft.")
	}
	return stock.Change(ctx, userID, businessID, permission, f.BranchID, "replenishment.propose", key, f, func(ctx context.Context, a models.WorkspaceAccess) (stock.Result, error) {
		rows, err := Replenishment(ctx, a, f.BranchID)
		if err != nil {
			return stock.Result{}, err
		}
		var suggestion *Suggestion
		for i := range rows {
			if rows[i].VariantID == f.VariantID {
				suggestion = &rows[i]
				break
			}
		}
		if suggestion == nil || q.Cmp(suggestion.Suggested) > 0 {
			return stock.Result{}, stock.Conflict("SUGGESTION_CHANGED", "Recalculate replenishment before creating this draft.")
		}
		conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", f.VariantID).WhereEq("factor", 1).First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		input := stock.DocumentInput{Kind: f.Kind, BranchID: f.BranchID, LocationID: f.LocationID, SupplierID: suggestion.SupplierID, Reason: "Selected min/max replenishment", Lines: []stock.LineInput{{VariantID: f.VariantID, ConversionID: conversion.ID, Quantity: q.String()}}}
		if f.Kind == "transfer" {
			if suggestion.WarehouseBranchID != f.SourceBranchID || q.Cmp(suggestion.WarehouseSurplus) > 0 {
				return stock.Result{}, stock.Invalid("Transfer exceeds authorized warehouse surplus.")
			}
			input.BranchID = f.SourceBranchID
			input.LocationID = f.SourceLocationID
			input.DestinationBranchID = f.BranchID
			input.DestinationLocationID = f.LocationID
			input.Lines[0].LocationID = f.SourceLocationID
			input.Lines[0].DestinationLocationID = f.LocationID
		} else {
			mapping, err := model.Query[models.SupplierProduct]().WhereEq("business_id", businessID).WhereEq("variant_id", f.VariantID).WhereEq("supplier_id", suggestion.SupplierID).First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			buy, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("id", mapping.ConversionID).First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			input.Lines[0].ConversionID = buy.ID
			input.Lines[0].Quantity = q.Div(buy.Factor, 6).String()
			input.Lines[0].UnitCost = mapping.UnitCost.String()
		}
		return stock.SaveDocument(ctx, userID, businessID, 0, input)
	})
}
