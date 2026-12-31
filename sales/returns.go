package sales

import (
	"app/credit"
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type ReturnInput struct {
	Revision      int64  `json:"revision"`
	BranchID      int64  `json:"branch_id,string"`
	LocationID    int64  `json:"location_id,string"`
	FulfillmentID int64  `json:"fulfillment_id,string"`
	Quantity      string `json:"quantity"`
	Bucket        string `json:"bucket"`
	Settlement    string `json:"settlement"`
	Reason        string `json:"reason"`
}

func Return(ctx context.Context, userID, businessID, id int64, key string, f ReturnInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	q, err := stock.Q(f.Quantity)
	if err != nil || q.Sign() <= 0 || len(f.Reason) < 3 || len(f.Reason) > 255 {
		return stock.Result{}, stock.Invalid("Enter a return quantity and reason.")
	}
	if f.Bucket == "" {
		f.Bucket = "quarantine"
	}
	if f.Bucket != "sellable" && f.Bucket != "quarantine" {
		return stock.Result{}, stock.Invalid("Return to quarantine or inspected sellable stock.")
	}
	if f.Settlement != "deposit" && f.Settlement != "refund" {
		return stock.Result{}, stock.Invalid("Choose a deposit or recorded refund for the settled portion.")
	}
	return stock.Change(ctx, userID, businessID, "sales.return", f.BranchID, "sale.return:"+stock.Ref(id), key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		sale, err := Find(ctx, businessID, id, true)
		if err != nil {
			return stock.Result{}, err
		}
		if !actor.Can("sales.return", sale.BranchID) {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		if sale.Revision != f.Revision {
			return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Reload the sale before returning goods.")
		}
		account := models.CreditAccount{}
		if sale.CustomerID != 0 {
			account, err = credit.Account(ctx, businessID, sale.CustomerID)
			if err != nil {
				return stock.Result{}, err
			}
		}
		location, err := model.Query[models.Location]().WhereEq("business_id", businessID).WhereEq("branch_id", f.BranchID).WhereEq("id", f.LocationID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		fulfilled, err := model.Query[models.SaleFulfillment]().WhereEq("business_id", businessID).WhereEq("sale_id", id).WhereEq("id", f.FulfillmentID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if q.Cmp(fulfilled.Quantity.Sub(fulfilled.Returned)) > 0 {
			return stock.Result{}, stock.Invalid("Return exceeds the original unreturned quantity.")
		}
		source, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("id", fulfilled.StockLineID).First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		variant, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", source.VariantID).First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if err := stock.ValidateQuantity(ctx, variant, q); err != nil {
			return stock.Result{}, err
		}
		if variant.Tracking == "serial" && !q.Equal(numeric.FromInt(1)) {
			return stock.Result{}, stock.Invalid("A serial return must contain one unit.")
		}
		doc := models.StockDocument{BusinessID: businessID, Kind: "sale_return", Reference: "RET-" + stock.Ref(stock.NewID(ctx)), Status: "draft", Revision: 1, BranchID: f.BranchID, LocationID: location.ID, ParentID: source.DocumentID, Reason: f.Reason, CreatedBy: actor.Membership.ID, UpdatedBy: actor.Membership.ID, Currency: sale.Currency}
		if err := model.Create(ctx, &doc); err != nil {
			return stock.Result{}, err
		}
		ledger, err := stock.Prepare(ctx, actor, doc, []int64{location.ID}, []stock.ValuationKey{{BranchID: f.BranchID, VariantID: source.VariantID}})
		if err != nil {
			return stock.Result{}, err
		}
		if _, err := ledger.Start(ctx, "return"); err != nil {
			return stock.Result{}, err
		}
		if f.Bucket == "sellable" && source.LotID != 0 {
			lot, err := model.Query[models.InventoryLot]().WhereEq("business_id", businessID).WhereEq("id", source.LotID).First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			if lot.Status != "active" || lot.ExpiresOn != "" && lot.ExpiresOn <= ledger.Journal.BusinessDate {
				return stock.Result{}, stock.Invalid("Expired or recalled returns must enter quarantine.")
			}
		}
		if _, _, err := ledger.Tracking(ctx, variant, source, true); err != nil {
			return stock.Result{}, err
		}
		after := fulfilled.Returned.Add(q)
		value := fulfilled.Value.Mul(after).Div(fulfilled.Quantity, 8).Sub(fulfilled.ReturnedValue)
		baseValue := value
		extra, err := stock.ReturnCostCorrections(ctx, businessID, fulfilled.ID, q)
		if err != nil {
			return stock.Result{}, err
		}
		value = value.Add(extra)
		amount, err := credit.Portion(fulfilled.TotalMinor, after, fulfilled.Quantity)
		if err != nil {
			return stock.Result{}, err
		}
		amount -= fulfilled.ReturnedMinor
		line := models.StockDocumentLine{BusinessID: businessID, DocumentID: doc.ID, VariantID: source.VariantID, ConversionID: source.ConversionID, Factor: source.Factor, SourceLineID: source.ID, LocationID: location.ID, LotID: source.LotID, SerialID: source.SerialID, Bucket: f.Bucket, Quantity: q, UnitCost: value.Div(q, 8), SKU: source.SKU, Name: source.Name, Reason: f.Reason}
		if err := model.Create(ctx, &line); err != nil {
			return stock.Result{}, err
		}
		balance, err := ledger.Balance(ctx, source.VariantID, f.BranchID, location.ID, 0, source.LotID, source.SerialID, f.Bucket)
		if err != nil {
			return stock.Result{}, err
		}
		if err := ledger.Move(ctx, &balance, q, value, line.ID); err != nil {
			return stock.Result{}, err
		}
		if err := stock.SetCustody(ctx, businessID, source.SerialID, location.ID, 0, f.Bucket, "owned"); err != nil {
			return stock.Result{}, err
		}
		invoice, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", businessID).WhereEq("document_id", source.DocumentID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		reduction := min(amount, invoice.BalanceMinor)
		invoice.BalanceMinor -= reduction
		credit.InvoiceStatus(&invoice)
		if err := model.Save(ctx, &invoice); err != nil {
			return stock.Result{}, err
		}
		note := models.CreditAdjustment{BusinessID: businessID, CustomerID: sale.CustomerID, BranchID: f.BranchID, InvoiceID: invoice.ID, SaleID: id, Kind: "return_" + f.Settlement, AmountMinor: amount, Reason: f.Reason, Status: "posted", Revision: 1, CreatedBy: actor.Membership.ID, DocumentDate: ledger.Journal.BusinessDate}
		if err := model.Create(ctx, &note); err != nil {
			return stock.Result{}, err
		}
		if sale.CustomerID != 0 {
			invoice.DocumentDate = ledger.Journal.BusinessDate
			if err := credit.PostDebt(ctx, actor, &account, &invoice, -reduction, "return", note.ID); err != nil {
				return stock.Result{}, err
			}
			if f.Settlement == "deposit" && amount > reduction {
				if err := credit.Deposit(ctx, actor, &account, f.BranchID, amount-reduction, note.ID, "return", ledger.Journal.BusinessDate); err != nil {
					return stock.Result{}, err
				}
			}
		} else if f.Settlement == "deposit" {
			return stock.Result{}, stock.Invalid("An anonymous sale requires a recorded refund.")
		}
		beforeNet, _ := credit.Portion(fulfilled.NetMinor, fulfilled.Returned, fulfilled.Quantity)
		afterNet, err := credit.Portion(fulfilled.NetMinor, after, fulfilled.Quantity)
		if err != nil {
			return stock.Result{}, err
		}
		returned := models.SaleReturn{BusinessID: businessID, FulfillmentID: fulfilled.ID, StockLineID: line.ID, Quantity: q, Value: value, NetMinor: afterNet - beforeNet, TotalMinor: amount}
		if err := model.Create(ctx, &returned); err != nil {
			return stock.Result{}, err
		}
		fulfilled.Returned = after
		fulfilled.ReturnedValue = fulfilled.ReturnedValue.Add(baseValue)
		fulfilled.ReturnedMinor += amount
		if err := model.Save(ctx, &fulfilled); err != nil {
			return stock.Result{}, err
		}
		saleLine, err := model.Query[models.SaleLine]().WhereEq("business_id", businessID).WhereEq("id", fulfilled.SaleLineID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		saleLine.Returned = saleLine.Returned.Add(q)
		if err := model.Save(ctx, &saleLine); err != nil {
			return stock.Result{}, err
		}
		sale.Revision++
		if err := model.Save(ctx, &sale); err != nil {
			return stock.Result{}, err
		}
		result, err := ledger.Finish(ctx, "sale.returned")
		result.DocumentID = id
		result.Revision = sale.Revision
		result.State = sale.Status
		return result, err
	})
}
