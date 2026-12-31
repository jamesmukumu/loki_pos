package operations

import (
	"app/models"
	"app/stock"
	"context"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type Reconciliation struct {
	BusinessID int64    `json:"business_id,string"`
	Mismatches []string `json:"mismatches"`
}
type moneyTotal struct{ Amount int64 }

func Reconcile(ctx context.Context, businessID int64) (Reconciliation, error) {
	result := Reconciliation{BusinessID: businessID, Mismatches: []string{}}
	inventory, err := stock.Reconcile(ctx, businessID)
	if err != nil {
		return result, err
	}
	result.Mismatches = append(result.Mismatches, inventory.Mismatches...)
	add := func(kind string, id int64) {
		if len(result.Mismatches) < 100 {
			result.Mismatches = append(result.Mismatches, kind+":"+stock.Ref(id))
		}
	}
	for accounts, err := range model.Query[models.CreditAccount]().WhereEq("business_id", businessID).OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return result, err
		}
		for _, a := range accounts {
			debt, err := db.Table("receivable_entries").WhereEq("business_id", businessID).WhereEq("customer_id", a.CustomerID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
			if err != nil {
				return result, err
			}
			deposits, err := db.Table("customer_deposit_entries").WhereEq("business_id", businessID).WhereEq("customer_id", a.CustomerID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
			if err != nil {
				return result, err
			}
			type holds struct {
				Credit  int64
				Deposit int64
			}
			held, err := db.Table("credit_holds").WhereEq("business_id", businessID).WhereEq("customer_id", a.CustomerID).WhereEq("status", "active").SelectRaw("COALESCE(SUM(remaining_minor),0) AS credit, COALESCE(SUM(remaining_deposit_minor),0) AS deposit").First[holds](ctx)
			if err != nil {
				return result, err
			}
			if debt.Amount != a.BalanceMinor || deposits.Amount != a.DepositMinor || held.Credit != a.HeldMinor || held.Deposit != a.HeldDepositMinor {
				add("customer_account", a.ID)
			}
		}
	}
	for invoices, err := range model.Query[models.CustomerInvoice]().WhereEq("business_id", businessID).Where("customer_id", ">", 0).OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return result, err
		}
		for _, i := range invoices {
			sum, err := db.Table("receivable_entries").WhereEq("business_id", businessID).WhereEq("invoice_id", i.ID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
			if err != nil {
				return result, err
			}
			if sum.Amount != i.BalanceMinor {
				add("customer_invoice", i.ID)
			}
		}
	}
	for invoices, err := range model.Query[models.SupplierInvoice]().WhereEq("business_id", businessID).Where("status", "!=", "draft").OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return result, err
		}
		for _, i := range invoices {
			sum, err := db.Table("payable_entries").WhereEq("business_id", businessID).WhereEq("invoice_id", i.ID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
			if err != nil {
				return result, err
			}
			if sum.Amount != i.BalanceMinor {
				add("supplier_invoice", i.ID)
			}
		}
	}
	for notes, err := range model.Query[models.SupplierCredit]().WhereEq("business_id", businessID).OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return result, err
		}
		for _, note := range notes {
			credit, err := db.Table("payable_entries").WhereEq("business_id", businessID).WhereEq("source_type", "unapplied_return_credit").WhereEq("source_id", note.ID).SelectRaw("COALESCE(-SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
			if err != nil {
				return result, err
			}
			used, err := db.Table("supplier_credit_allocations").WhereEq("business_id", businessID).WhereEq("credit_id", note.ID).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
			if err != nil {
				return result, err
			}
			if note.AvailableMinor != credit.Amount-used.Amount {
				add("supplier_credit", note.ID)
			}
		}
	}
	for receipts, err := range model.Query[models.CustomerReceipt]().WhereEq("business_id", businessID).OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return result, err
		}
		for _, receipt := range receipts {
			id := receipt.ID
			if receipt.ReversalOfID != 0 {
				id = receipt.ReversalOfID
			}
			allocated, err := db.Table("receipt_allocations").WhereEq("business_id", businessID).WhereEq("receipt_id", id).SelectRaw("COALESCE(SUM(amount_minor),0) AS amount").First[moneyTotal](ctx)
			if err != nil {
				return result, err
			}
			expected := allocated.Amount
			if receipt.ReversalOfID != 0 {
				expected = -expected
			}
			if expected != receipt.AllocatedMinor {
				add("receipt_allocation", receipt.ID)
			}
		}
	}
	type balanceTotal struct {
		ID       int64
		Reserved numeric.Decimal
		Expected numeric.Decimal
	}
	balances, err := db.Table("stock_balances as b").WhereEq("b.business_id", businessID).Select("b.id", "b.reserved").SelectRaw("COALESCE((SELECT SUM(l.remaining) FROM stock_reservation_lines l JOIN stock_reservations r ON r.id=l.reservation_id WHERE l.business_id=b.business_id AND l.balance_id=b.id AND r.status='active'),0) AS expected").Get[balanceTotal](ctx)
	if err != nil {
		return result, err
	}
	for _, b := range balances {
		if !b.Reserved.Equal(b.Expected) {
			add("reservation", b.ID)
		}
	}
	missing, err := db.Table("stock_entries as e").WhereEq("e.business_id", businessID).WhereRaw("NOT EXISTS (SELECT b.id FROM stock_balances b WHERE b.business_id=e.business_id AND b.variant_id=e.variant_id AND b.branch_id=e.branch_id AND b.location_id=e.location_id AND b.transit_id=e.transit_id AND b.tracking_key=e.tracking_key AND b.bucket=e.bucket)").Count(ctx)
	if err != nil {
		return result, err
	}
	if missing > 0 {
		result.Mismatches = append(result.Mismatches, fmt.Sprintf("missing_balances:%d", missing))
	}
	missing, err = db.Table("stock_entries as e").WhereEq("e.business_id", businessID).WhereRaw("NOT EXISTS (SELECT v.id FROM branch_valuations v WHERE v.business_id=e.business_id AND v.branch_id=e.branch_id AND v.variant_id=e.variant_id)").Count(ctx)
	if err != nil {
		return result, err
	}
	if missing > 0 {
		result.Mismatches = append(result.Mismatches, fmt.Sprintf("missing_valuations:%d", missing))
	}
	return result, nil
}
func Block(ctx context.Context, businessID int64, reason string) error {
	branches, err := model.Query[models.Branch]().WhereEq("business_id", businessID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, b := range branches {
		block, _, err := model.FirstOrCreate[models.PostingBlock](ctx, db.Values{"business_id": businessID, "branch_id": b.ID}, db.Values{"id": stock.NewID(ctx)})
		if err != nil {
			return err
		}
		block.Active = true
		block.Reason = reason
		if err := model.Save(ctx, &block); err != nil {
			return err
		}
	}
	return nil
}
