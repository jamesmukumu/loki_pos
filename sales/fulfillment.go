package sales

import (
	"app/credit"
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type Command struct {
	Reason     string `json:"reason"`
	Revision   int64  `json:"revision"`
	ApprovalID int64  `json:"approval_id,string"`
}

func Reserve(ctx context.Context, userID, businessID, id int64, key string, f Command) (stock.Result, error) {
	initial, err := Find(ctx, businessID, id, false)
	if err != nil {
		return stock.Result{}, err
	}
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "sales.fulfill", initial.BranchID, "sale.reserve:"+stock.Ref(id), key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		sale, err := Find(ctx, businessID, id, true)
		if err != nil {
			return stock.Result{}, err
		}
		if sale.Revision != f.Revision {
			return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Reload this sale.")
		}
		if sale.Status != "draft" && sale.Status != "partially_fulfilled" {
			return stock.Result{}, stock.Invalid("Only an outstanding, unreserved sale can be reserved.")
		}
		account := models.CreditAccount{}
		if sale.CustomerID != 0 {
			account, err = credit.Account(ctx, businessID, sale.CustomerID)
			if err != nil {
				return stock.Result{}, err
			}
		}
		if (sale.CreditMinor > 0 || sale.DepositMinor > 0) && !actor.Can("credit.issue", sale.BranchID) {
			return stock.Result{}, auth.Deny("Credit issue permission is required.")
		}
		credited, applied, err := credit.Split(sale.CreditMinor, sale.DepositMinor, sale.FulfilledMinor, sale.TotalMinor)
		if err != nil {
			return stock.Result{}, err
		}
		creditLeft, depositLeft := sale.CreditMinor-credited, sale.DepositMinor-applied
		if sale.CustomerID != 0 {
			if _, err := credit.Customer(ctx, actor, sale.CustomerID, sale.BranchID); err != nil {
				return stock.Result{}, err
			}
			if account.DepositMinor-account.HeldDepositMinor < depositLeft {
				return stock.Result{}, stock.Conflict("INSUFFICIENT_DEPOSIT", "Customer deposit is insufficient.")
			}
			if err := credit.Check(ctx, account, sale.BranchID, creditLeft, stock.Today(ctx, actor.Business.Timezone), f.ApprovalID, sale.ID, sale.Revision); err != nil {
				return stock.Result{}, err
			}
			hold, _, err := model.FirstOrCreate[models.CreditHold](ctx, db.Values{"business_id": businessID, "sale_id": id}, db.Values{"id": stock.NewID(ctx), "customer_id": sale.CustomerID, "status": "released", "expires_at": date.Now(ctx)})
			if err != nil {
				return stock.Result{}, err
			}
			hold.CommercialRevision = sale.Revision
			hold.ApprovalID = 0
			if f.ApprovalID != 0 {
				approval, err := model.Query[models.Approval]().WhereEq("business_id", businessID).WhereEq("id", f.ApprovalID).First(ctx)
				if err != nil {
					return stock.Result{}, err
				}
				if approval.Status == "consumed" {
					hold.ApprovalID = approval.ID
				}
			}
			hold.AmountMinor = creditLeft
			hold.RemainingMinor = creditLeft
			hold.DepositMinor = depositLeft
			hold.RemainingDepositMinor = depositLeft
			hold.Status = "active"
			hold.ExpiresAt = date.Now(ctx).Add(15 * time.Minute)
			if err := model.Save(ctx, &hold); err != nil {
				return stock.Result{}, err
			}
			account.HeldMinor, err = credit.Minor(numeric.FromInt(account.HeldMinor).Add(numeric.FromInt(creditLeft)))
			if err != nil {
				return stock.Result{}, err
			}
			account.HeldDepositMinor += depositLeft
			if err := model.Save(ctx, &account); err != nil {
				return stock.Result{}, err
			}
		}
		doc, err := stock.Document(ctx, businessID, id, true)
		if err != nil {
			return stock.Result{}, err
		}
		lines, err := stock.Lines(ctx, businessID, id)
		if err != nil {
			return stock.Result{}, err
		}
		if err := stock.ReserveSale(ctx, actor, doc, lines); err != nil {
			return stock.Result{}, err
		}
		sale.Status = "reserved"
		sale.Revision++
		if err := model.Save(ctx, &sale); err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, actor, sale.BranchID, "sale.reserved", "sale", sale.ID, "Stock and credit reserved", nil)
		return stock.Result{DocumentID: id, Revision: sale.Revision, State: sale.Status}, err
	})
}

type FulfillLine struct {
	LineID   int64  `json:"line_id,string"`
	Quantity string `json:"quantity"`
}
type FulfillInput struct {
	Revision int64         `json:"revision"`
	Lines    []FulfillLine `json:"lines"`
}

func Fulfill(ctx context.Context, userID, businessID, id int64, key string, f FulfillInput) (stock.Result, error) {
	initial, err := Find(ctx, businessID, id, false)
	if err != nil {
		return stock.Result{}, err
	}
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "sales.fulfill", initial.BranchID, "sale.fulfill:"+stock.Ref(id), key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		sale, err := Find(ctx, businessID, id, true)
		if err != nil {
			return stock.Result{}, err
		}
		if sale.Revision != f.Revision {
			return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Reload this sale.")
		}
		if sale.Status != "reserved" && sale.Status != "partially_reserved" {
			return stock.Result{}, stock.Invalid("Reserve this sale before fulfillment.")
		}
		if (sale.CreditMinor > 0 || sale.DepositMinor > 0) && !actor.Can("credit.issue", sale.BranchID) {
			return stock.Result{}, auth.Deny("Credit issue permission is required.")
		}
		account := models.CreditAccount{}
		hold := models.CreditHold{}
		if sale.CustomerID != 0 {
			account, err = credit.Account(ctx, businessID, sale.CustomerID)
			if err != nil {
				return stock.Result{}, err
			}
			hold, err = remainingHold(ctx, businessID, id)
			if err != nil {
				return stock.Result{}, err
			}
			if hold.Status != "active" || !hold.ExpiresAt.After(date.Now(ctx)) || account.Status != "active" {
				return stock.Result{}, stock.Conflict("RESERVATION_EXPIRED", "The customer hold expired or account was suspended.")
			}
		}
		if sale.CustomerID != 0 {
			zone := actor.Business.Timezone
			for _, b := range actor.Branches {
				if b.ID == sale.BranchID {
					zone = b.Timezone
				}
			}
			if err := credit.ValidateHold(ctx, account, hold, sale.BranchID, stock.Today(ctx, zone)); err != nil {
				return stock.Result{}, err
			}
		}
		order, err := stock.Document(ctx, businessID, id, true)
		if err != nil {
			return stock.Result{}, err
		}
		lines, err := Lines(ctx, businessID, id)
		if err != nil {
			return stock.Result{}, err
		}
		byID := map[int64]*models.SaleLine{}
		for i := range lines {
			byID[lines[i].ID] = &lines[i]
		}
		if len(f.Lines) == 0 {
			for _, line := range lines {
				if q := line.Quantity.Sub(line.Fulfilled); q.Sign() > 0 {
					f.Lines = append(f.Lines, FulfillLine{LineID: line.ID, Quantity: q.String()})
				}
			}
		}
		issues := []stock.SaleIssue{}
		seen := map[int64]bool{}
		for _, input := range f.Lines {
			line := byID[input.LineID]
			q, err := stock.Q(input.Quantity)
			if err != nil || line == nil || seen[input.LineID] || q.Sign() <= 0 || q.Cmp(line.Quantity.Sub(line.Fulfilled)) > 0 {
				return stock.Result{}, stock.Invalid("Choose distinct outstanding lines with valid quantities.")
			}
			variant, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", line.VariantID).First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			if err := stock.ValidateQuantity(ctx, variant, q); err != nil {
				return stock.Result{}, err
			}
			seen[input.LineID] = true
			issues = append(issues, stock.SaleIssue{LineID: line.ID, Quantity: q})
		}
		doc := models.StockDocument{BusinessID: businessID, Kind: "sale_fulfillment", Reference: "FUL-" + stock.Ref(stock.NewID(ctx)), Status: "draft", BranchID: sale.BranchID, LocationID: sale.LocationID, ParentID: id, Revision: 1, CreatedBy: actor.Membership.ID, UpdatedBy: actor.Membership.ID, Reason: "Sale fulfillment", Currency: sale.Currency}
		if err := model.Create(ctx, &doc); err != nil {
			return stock.Result{}, err
		}
		posted, result, err := stock.IssueSale(ctx, actor, order, doc, issues)
		if err != nil {
			return stock.Result{}, err
		}
		var total int64
		for _, item := range posted {
			line := byID[item.SourceLineID]
			beforeTotal, _ := credit.Portion(line.TotalMinor, line.Fulfilled, line.Quantity)
			beforeNet, _ := credit.Portion(line.NetMinor, line.Fulfilled, line.Quantity)
			line.Fulfilled = line.Fulfilled.Add(item.Quantity)
			afterTotal, err := credit.Portion(line.TotalMinor, line.Fulfilled, line.Quantity)
			if err != nil {
				return stock.Result{}, err
			}
			afterNet, err := credit.Portion(line.NetMinor, line.Fulfilled, line.Quantity)
			if err != nil {
				return stock.Result{}, err
			}
			row := models.SaleFulfillment{BusinessID: businessID, SaleID: id, SaleLineID: line.ID, StockLineID: item.ID, Quantity: item.Quantity, Value: item.LandedCost, NetMinor: afterNet - beforeNet, TaxMinor: afterTotal - beforeTotal - afterNet + beforeNet, TotalMinor: afterTotal - beforeTotal}
			total += row.TotalMinor
			if err := model.Create(ctx, &row); err != nil {
				return stock.Result{}, err
			}
			if err := model.Save(ctx, line); err != nil {
				return stock.Result{}, err
			}
		}
		beforeCredit, beforeDeposit, err := credit.Split(sale.CreditMinor, sale.DepositMinor, sale.FulfilledMinor, sale.TotalMinor)
		if err != nil {
			return stock.Result{}, err
		}
		sale.FulfilledMinor += total
		afterCredit, afterDeposit, err := credit.Split(sale.CreditMinor, sale.DepositMinor, sale.FulfilledMinor, sale.TotalMinor)
		if err != nil {
			return stock.Result{}, err
		}
		deferred, deposit := afterCredit-beforeCredit, afterDeposit-beforeDeposit
		zone := actor.Business.Timezone
		for _, branch := range actor.Branches {
			if branch.ID == sale.BranchID {
				zone = branch.Timezone
			}
		}
		today := stock.Today(ctx, zone)
		due, _ := time.Parse("2006-01-02", today)
		invoice := models.CustomerInvoice{BusinessID: businessID, CustomerID: sale.CustomerID, SaleID: id, DocumentID: doc.ID, BranchID: sale.BranchID, Status: "settled", TotalMinor: total, BalanceMinor: deferred, DueOn: due.AddDate(0, 0, int(account.TermsDays)).Format("2006-01-02"), DocumentDate: today, Currency: sale.Currency}
		if deferred > 0 {
			invoice.Status = "posted"
		}
		if err := model.Create(ctx, &invoice); err != nil {
			return stock.Result{}, err
		}
		if sale.CustomerID != 0 {
			if hold.RemainingMinor < deferred || hold.RemainingDepositMinor < deposit {
				return stock.Result{}, stock.Conflict("HOLD_CONFLICT", "Reserved settlement is insufficient.")
			}
			hold.RemainingMinor -= deferred
			hold.RemainingDepositMinor -= deposit
			account.HeldMinor -= deferred
			account.HeldDepositMinor -= deposit
			if err := credit.PostDebt(ctx, actor, &account, &invoice, deferred, "sale", doc.ID); err != nil {
				return stock.Result{}, err
			}
			if deposit > 0 {
				if err := credit.Deposit(ctx, actor, &account, sale.BranchID, -deposit, doc.ID, "sale", today); err != nil {
					return stock.Result{}, err
				}
			}
			if err := model.Save(ctx, &hold); err != nil {
				return stock.Result{}, err
			}
		}
		complete := true
		for _, line := range lines {
			complete = complete && line.Quantity.Equal(line.Fulfilled)
		}
		sale.Status = "partially_reserved"
		if complete {
			sale.Status = "fulfilled"
			if sale.CustomerID != 0 {
				hold.Status = "consumed"
				if err := model.Save(ctx, &hold); err != nil {
					return stock.Result{}, err
				}
			}
		}
		sale.Revision++
		if err := model.Save(ctx, &sale); err != nil {
			return stock.Result{}, err
		}
		result.DocumentID = id
		result.Revision = sale.Revision
		result.State = sale.Status
		return result, nil
	})
}
func Cancel(ctx context.Context, userID, businessID, id int64, key string, f Command) (stock.Result, error) {
	if len(f.Reason) < 3 || len(f.Reason) > 255 {
		return stock.Result{}, stock.Invalid("Give an order cancellation reason.")
	}
	initial, err := Find(ctx, businessID, id, false)
	if err != nil {
		return stock.Result{}, err
	}
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "sales.fulfill", initial.BranchID, "sale.cancel:"+stock.Ref(id), key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		sale, err := Find(ctx, businessID, id, true)
		if err != nil {
			return stock.Result{}, err
		}
		if sale.Revision != f.Revision || sale.Status == "cancelled" || sale.Status == "fulfilled" {
			return stock.Result{}, stock.Conflict("INVALID_STATE", "Reload this outstanding sale.")
		}
		if sale.CustomerID != 0 {
			account, err := credit.Account(ctx, businessID, sale.CustomerID)
			if err != nil {
				return stock.Result{}, err
			}
			hold, err := remainingHold(ctx, businessID, id)
			if err != nil && !db.IsNotFound(err) {
				return stock.Result{}, err
			}
			if err == nil {
				if err := clearHold(ctx, &account, &hold); err != nil {
					return stock.Result{}, err
				}
			}
		}
		if err := stock.ReleaseSale(ctx, businessID, id); err != nil {
			return stock.Result{}, err
		}
		sale.Status = "cancelled"
		sale.Revision++
		if err := model.Save(ctx, &sale); err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, actor, sale.BranchID, "sale.cancelled", "sale", id, f.Reason, nil)
		return stock.Result{DocumentID: id, Revision: sale.Revision, State: sale.Status}, err
	})
}
