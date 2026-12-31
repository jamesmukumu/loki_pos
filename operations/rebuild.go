package operations

import (
	"app/credit"
	"app/models"
	"app/reports"
	"app/stock"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

func Rebuild(ctx context.Context, businessID int64) error {
	if err := Block(ctx, businessID, "Projection rebuild in progress"); err != nil {
		return err
	}
	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := model.Query[models.Business]().WhereEq("id", businessID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		type total struct {
			VariantID   int64
			BranchID    int64
			LocationID  int64
			TransitID   int64
			LotID       int64
			SerialID    int64
			TrackingKey string
			Bucket      string
			Quantity    numeric.Decimal
			Value       numeric.Decimal
		}
		balances, err := db.Table("stock_entries").WhereEq("business_id", businessID).GroupBy("variant_id", "branch_id", "location_id", "transit_id", "tracking_key", "bucket", "lot_id", "serial_id").Select("variant_id", "branch_id", "location_id", "transit_id", "tracking_key", "bucket", "lot_id", "serial_id").SelectRaw("SUM(quantity) AS quantity, SUM(value) AS value").Get[total](ctx)
		if err != nil {
			return err
		}
		// Existing rows keep their IDs because reservation lines reference them.
		if _, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).Update(ctx, db.Values{"quantity": numeric.Decimal{}, "value": numeric.Decimal{}, "reserved": numeric.Decimal{}}); err != nil {
			return err
		}
		values := map[stock.ValuationKey]total{}
		for _, sum := range balances {
			if sum.Quantity.Sign() < 0 || sum.Value.Sign() < 0 {
				return stock.Conflict("INVALID_LEDGER", "Ledger contains negative stock or carrying value; preserve evidence and investigate.")
			}
			balance, _, err := model.FirstOrCreate[models.StockBalance](ctx, db.Values{"business_id": businessID, "variant_id": sum.VariantID, "location_id": sum.LocationID, "transit_id": sum.TransitID, "tracking_key": sum.TrackingKey, "bucket": sum.Bucket}, db.Values{"id": stock.NewID(ctx), "branch_id": sum.BranchID, "lot_id": sum.LotID, "serial_id": sum.SerialID})
			if err != nil {
				return err
			}
			type reserved struct{ Quantity numeric.Decimal }
			held, err := db.Table("stock_reservation_lines as l").Join("stock_reservations as r", "r.id", "=", "l.reservation_id").WhereEq("l.business_id", businessID).WhereEq("l.balance_id", balance.ID).WhereEq("r.status", "active").SelectRaw("COALESCE(SUM(l.remaining),0) AS quantity").First[reserved](ctx)
			if err != nil {
				return err
			}
			if sum.Quantity.Cmp(held.Quantity) < 0 {
				return stock.Conflict("INVALID_LEDGER", "Reservations exceed rebuilt stock.")
			}
			balance.Quantity = sum.Quantity
			balance.Value = sum.Value
			balance.Reserved = held.Quantity
			balance.Revision++
			if err := model.Save(ctx, &balance); err != nil {
				return err
			}
			key := stock.ValuationKey{BranchID: sum.BranchID, VariantID: sum.VariantID}
			v := values[key]
			v.Quantity = v.Quantity.Add(sum.Quantity)
			v.Value = v.Value.Add(sum.Value)
			values[key] = v
		}
		if _, err := model.Query[models.BranchValuation]().WhereEq("business_id", businessID).Update(ctx, db.Values{"quantity": numeric.Decimal{}, "value": numeric.Decimal{}}); err != nil {
			return err
		}
		for key, sum := range values {
			v, _, err := model.FirstOrCreate[models.BranchValuation](ctx, db.Values{"business_id": businessID, "branch_id": key.BranchID, "variant_id": key.VariantID}, db.Values{"id": stock.NewID(ctx)})
			if err != nil {
				return err
			}
			v.Quantity = sum.Quantity
			v.Value = sum.Value
			v.Revision++
			if err := model.Save(ctx, &v); err != nil {
				return err
			}
		}
		for accounts, err := range model.Query[models.CreditAccount]().WhereEq("business_id", businessID).OrderBy("id").ChunkByID(ctx, 100) {
			if err != nil {
				return err
			}
			for _, a := range accounts {
				debt, err := db.Table("receivable_entries").WhereEq("business_id", businessID).WhereEq("customer_id", a.CustomerID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
				if err != nil {
					return err
				}
				deposit, err := db.Table("customer_deposit_entries").WhereEq("business_id", businessID).WhereEq("customer_id", a.CustomerID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
				if err != nil {
					return err
				}
				type held struct {
					Amount  int64
					Deposit int64
				}
				holds, err := db.Table("credit_holds").WhereEq("business_id", businessID).WhereEq("customer_id", a.CustomerID).WhereEq("status", "active").SelectRaw("COALESCE(SUM(remaining_minor),0) AS amount,COALESCE(SUM(remaining_deposit_minor),0) AS deposit").First[held](ctx)
				if err != nil {
					return err
				}
				a.BalanceMinor = debt.Amount
				a.DepositMinor = deposit.Amount
				a.HeldMinor = holds.Amount
				a.HeldDepositMinor = holds.Deposit
				if a.BalanceMinor < 0 || a.DepositMinor < 0 {
					return stock.Conflict("INVALID_LEDGER", "Financial ledger has an invalid negative balance.")
				}
				a.Revision++
				if err := model.Save(ctx, &a); err != nil {
					return err
				}
			}
		}
		for invoices, err := range model.Query[models.CustomerInvoice]().WhereEq("business_id", businessID).Where("customer_id", ">", 0).OrderBy("id").ChunkByID(ctx, 100) {
			if err != nil {
				return err
			}
			for _, i := range invoices {
				sum, err := db.Table("receivable_entries").WhereEq("business_id", businessID).WhereEq("invoice_id", i.ID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
				if err != nil {
					return err
				}
				i.BalanceMinor = sum.Amount
				credit.InvoiceStatus(&i)
				if err := model.Save(ctx, &i); err != nil {
					return err
				}
			}
		}
		for invoices, err := range model.Query[models.SupplierInvoice]().WhereEq("business_id", businessID).Where("status", "!=", "draft").OrderBy("id").ChunkByID(ctx, 100) {
			if err != nil {
				return err
			}
			for _, i := range invoices {
				sum, err := db.Table("payable_entries").WhereEq("business_id", businessID).WhereEq("invoice_id", i.ID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
				if err != nil {
					return err
				}
				i.BalanceMinor = sum.Amount
				i.Status = "partially_settled"
				if sum.Amount == 0 {
					i.Status = "settled"
				}
				if sum.Amount == i.AmountMinor {
					i.Status = "posted"
				}
				if err := model.Save(ctx, &i); err != nil {
					return err
				}
			}
		}
		for notes, err := range model.Query[models.SupplierCredit]().WhereEq("business_id", businessID).OrderBy("id").ChunkByID(ctx, 100) {
			if err != nil {
				return err
			}
			for _, note := range notes {
				issued, err := db.Table("payable_entries").WhereEq("business_id", businessID).WhereEq("source_type", "unapplied_return_credit").WhereEq("source_id", note.ID).SelectRaw("COALESCE(-SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
				if err != nil {
					return err
				}
				used, err := db.Table("supplier_credit_allocations").WhereEq("business_id", businessID).WhereEq("credit_id", note.ID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
				if err != nil {
					return err
				}
				note.AvailableMinor = issued.Amount - used.Amount
				if note.AvailableMinor < 0 {
					return stock.Conflict("INVALID_LEDGER", "Supplier credit allocations exceed the original credit.")
				}
				if err := model.Save(ctx, &note); err != nil {
					return err
				}
			}
		}
		for receipts, err := range model.Query[models.CustomerReceipt]().WhereEq("business_id", businessID).OrderBy("id").ChunkByID(ctx, 100) {
			if err != nil {
				return err
			}
			for _, receipt := range receipts {
				id := receipt.ID
				if receipt.ReversalOfID != 0 {
					id = receipt.ReversalOfID
				}
				allocated, err := db.Table("receipt_allocations").WhereEq("business_id", businessID).WhereEq("receipt_id", id).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
				if err != nil {
					return err
				}
				receipt.AllocatedMinor = allocated.Amount
				if receipt.ReversalOfID != 0 {
					receipt.AllocatedMinor = -receipt.AllocatedMinor
				}
				if err := model.Save(ctx, &receipt); err != nil {
					return err
				}
			}
		}
		type day struct {
			BranchID     int64
			BusinessDate string
		}
		days, err := db.Table("stock_journals as j").Join("stock_documents as d", "d.id", "=", "j.document_id").WhereEq("j.business_id", businessID).GroupBy("d.branch_id", "j.business_date").OrderBy("j.business_date").Select("d.branch_id", "j.business_date").Get[day](ctx)
		if err != nil {
			return err
		}
		if _, err := model.Query[models.DailyFact]().WhereEq("business_id", businessID).Delete(ctx); err != nil {
			return err
		}
		for _, day := range days {
			if err := reports.RebuildDay(ctx, businessID, day.BranchID, day.BusinessDate); err != nil {
				return err
			}
		}
		result, err := Reconcile(ctx, businessID)
		if err != nil {
			return err
		}
		if len(result.Mismatches) > 0 {
			return stock.Conflict("REBUILD_INCOMPLETE", "Reconciliation still reports mismatches. Posting remains blocked.")
		}
		_, err = model.Query[models.PostingBlock]().WhereEq("business_id", businessID).Update(ctx, db.Values{"active": false, "reason": "Projection rebuild reconciled"})
		return err
	})
}
