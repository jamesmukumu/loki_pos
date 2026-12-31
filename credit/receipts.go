package credit

import (
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/model"
	"strings"
)

type AllocationInput struct {
	InvoiceID   int64 `json:"invoice_id,string"`
	AmountMinor int64 `json:"amount_minor,string"`
}
type ReceiptInput struct {
	CustomerID   int64             `json:"customer_id,string"`
	BranchID     int64             `json:"branch_id,string"`
	AmountMinor  int64             `json:"amount_minor,string"`
	Reference    string            `json:"reference"`
	DocumentDate string            `json:"document_date"`
	Deposit      bool              `json:"deposit"`
	Allocations  []AllocationInput `json:"allocations"`
}

func PostReceipt(ctx context.Context, userID, businessID int64, key string, f ReceiptInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	if err := Date(f.DocumentDate); err != nil {
		return stock.Result{}, err
	}
	if f.AmountMinor <= 0 || len(strings.TrimSpace(f.Reference)) < 2 || len(f.Reference) > 100 || len(f.Allocations) > 100 {
		return stock.Result{}, stock.Invalid("Enter a positive amount, payment reference and at most 100 allocations.")
	}
	return stock.Change(ctx, userID, businessID, "credit.receipts.post", f.BranchID, "customer.receipt", key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := Customer(ctx, actor, f.CustomerID, f.BranchID); err != nil {
			return stock.Result{}, err
		}
		account, err := Account(ctx, businessID, f.CustomerID)
		if err != nil {
			return stock.Result{}, err
		}
		if err := stock.CheckPeriod(ctx, businessID, f.BranchID, f.DocumentDate); err != nil {
			return stock.Result{}, err
		}
		receipt := models.CustomerReceipt{BusinessID: businessID, CustomerID: f.CustomerID, BranchID: f.BranchID, AmountMinor: f.AmountMinor, Reference: f.Reference, Status: "posted", DocumentDate: f.DocumentDate, CreatedBy: actor.Membership.ID}
		if err := model.Create(ctx, &receipt); err != nil {
			return stock.Result{}, err
		}
		seen := map[int64]bool{}
		for _, input := range f.Allocations {
			if input.AmountMinor <= 0 || seen[input.InvoiceID] || input.AmountMinor > f.AmountMinor-receipt.AllocatedMinor {
				return stock.Result{}, stock.Invalid("Allocations exceed the payment or repeat an invoice.")
			}
			seen[input.InvoiceID] = true
			invoice, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", businessID).WhereEq("customer_id", f.CustomerID).WhereEq("branch_id", f.BranchID).WhereEq("id", input.InvoiceID).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			if input.AmountMinor > invoice.BalanceMinor {
				return stock.Result{}, stock.Invalid("Allocation exceeds invoice balance.")
			}
			invoice.BalanceMinor -= input.AmountMinor
			InvoiceStatus(&invoice)
			if err := model.Save(ctx, &invoice); err != nil {
				return stock.Result{}, err
			}
			invoice.DocumentDate = f.DocumentDate
			if err := PostDebt(ctx, actor, &account, &invoice, -input.AmountMinor, "receipt", receipt.ID); err != nil {
				return stock.Result{}, err
			}
			allocation := models.ReceiptAllocation{BusinessID: businessID, ReceiptID: receipt.ID, InvoiceID: invoice.ID, AmountMinor: input.AmountMinor}
			if err := model.Create(ctx, &allocation); err != nil {
				return stock.Result{}, err
			}
			receipt.AllocatedMinor += input.AmountMinor
		}
		remainder := receipt.AmountMinor - receipt.AllocatedMinor
		if remainder > 0 {
			if !f.Deposit {
				return stock.Result{}, stock.Invalid("Explicitly record the excess as a deposit or allocate the whole payment.")
			}
			if err := Deposit(ctx, actor, &account, f.BranchID, remainder, receipt.ID, "receipt", f.DocumentDate); err != nil {
				return stock.Result{}, err
			}
		}
		if err := model.Save(ctx, &receipt); err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, actor, f.BranchID, "customer.receipt_posted", "customer_receipt", receipt.ID, "Customer payment recorded", map[string]string{"amount_minor": stock.Ref(receipt.AmountMinor)})
		if err == nil {
			err = stock.Outbox(ctx, actor, models.StockDocument{ID: receipt.ID, BranchID: receipt.BranchID, Revision: 1}, "credit.receipt_posted", 0)
		}
		return stock.Result{DocumentID: receipt.ID, State: receipt.Status}, err
	})
}
func InvoiceStatus(i *models.CustomerInvoice) {
	i.Status = "partially_settled"
	if i.BalanceMinor == 0 {
		i.Status = "settled"
	} else if i.BalanceMinor == i.TotalMinor {
		i.Status = "posted"
	}
}

type ReversalInput struct {
	DocumentDate string `json:"document_date"`
	Reason       string `json:"reason"`
}

func ReverseReceipt(ctx context.Context, userID, businessID, id int64, key string, f ReversalInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	if err := Date(f.DocumentDate); err != nil {
		return stock.Result{}, err
	}
	if len(f.Reason) < 3 || len(f.Reason) > 255 {
		return stock.Result{}, stock.Invalid("Give a reversal reason.")
	}
	initial, err := model.Query[models.CustomerReceipt]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "credit.receipts.post", initial.BranchID, "receipt.reverse:"+stock.Ref(id), key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		account, err := Account(ctx, businessID, initial.CustomerID)
		if err != nil {
			return stock.Result{}, err
		}
		receipt, err := model.Query[models.CustomerReceipt]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if receipt.Status != "posted" {
			return stock.Result{}, stock.Invalid("Only an unreversed receipt can be reversed.")
		}
		if err := stock.CheckPeriod(ctx, businessID, receipt.BranchID, f.DocumentDate); err != nil {
			return stock.Result{}, err
		}
		reverse := models.CustomerReceipt{BusinessID: businessID, CustomerID: receipt.CustomerID, BranchID: receipt.BranchID, Reference: "REV-" + stock.Ref(id), Status: "reversal", AmountMinor: -receipt.AmountMinor, AllocatedMinor: -receipt.AllocatedMinor, ReversalOfID: id, DocumentDate: f.DocumentDate, CreatedBy: actor.Membership.ID}
		if err := model.Create(ctx, &reverse); err != nil {
			return stock.Result{}, err
		}
		allocations, err := model.Query[models.ReceiptAllocation]().WhereEq("business_id", businessID).WhereEq("receipt_id", id).OrderBy("invoice_id").Get(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		for _, a := range allocations {
			invoice, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", businessID).WhereEq("id", a.InvoiceID).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			invoice.BalanceMinor += a.AmountMinor
			if invoice.BalanceMinor > invoice.TotalMinor {
				return stock.Result{}, stock.Invalid("Reverse dependent credits before reversing this receipt.")
			}
			InvoiceStatus(&invoice)
			if err := model.Save(ctx, &invoice); err != nil {
				return stock.Result{}, err
			}
			invoice.DocumentDate = f.DocumentDate
			if err := PostDebt(ctx, actor, &account, &invoice, a.AmountMinor, "receipt_reversal", reverse.ID); err != nil {
				return stock.Result{}, err
			}
		}
		remainder := receipt.AmountMinor - receipt.AllocatedMinor
		if remainder > account.DepositMinor-account.HeldDepositMinor {
			return stock.Result{}, stock.Invalid("Release or reverse use of this deposit first.")
		}
		if remainder > 0 {
			if err := Deposit(ctx, actor, &account, receipt.BranchID, -remainder, reverse.ID, "receipt_reversal", f.DocumentDate); err != nil {
				return stock.Result{}, err
			}
		}
		receipt.Status = "reversed"
		if err := model.Save(ctx, &receipt); err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, actor, receipt.BranchID, "customer.receipt_reversed", "customer_receipt", id, f.Reason, nil)
		if err == nil {
			err = stock.Outbox(ctx, actor, models.StockDocument{ID: reverse.ID, BranchID: reverse.BranchID, Revision: 1}, "credit.receipt_reversed", 0)
		}
		return stock.Result{DocumentID: reverse.ID, State: reverse.Status}, err
	})
}

type AdjustmentInput struct {
	CustomerID   int64  `json:"customer_id,string"`
	BranchID     int64  `json:"branch_id,string"`
	InvoiceID    int64  `json:"invoice_id,string"`
	Kind         string `json:"kind"`
	AmountMinor  int64  `json:"amount_minor,string"`
	Reason       string `json:"reason"`
	DocumentDate string `json:"document_date"`
	ApprovalID   int64  `json:"approval_id,string"`
}

func Adjust(ctx context.Context, userID, businessID int64, key string, f AdjustmentInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	if err := Date(f.DocumentDate); err != nil {
		return stock.Result{}, err
	}
	if f.AmountMinor <= 0 || len(f.Reason) < 3 || len(f.Reason) > 255 {
		return stock.Result{}, stock.Invalid("Enter an amount and reason.")
	}
	if f.Kind != "writeoff" && f.Kind != "deposit_application" && f.Kind != "deposit_refund" {
		return stock.Result{}, stock.Invalid("Use a linked sale return for merchandise credit notes.")
	}
	return stock.Change(ctx, userID, businessID, "credit.receipts.post", f.BranchID, "credit.adjust", key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := Customer(ctx, actor, f.CustomerID, f.BranchID); err != nil {
			return stock.Result{}, err
		}
		account, err := Account(ctx, businessID, f.CustomerID)
		if err != nil {
			return stock.Result{}, err
		}
		if err := stock.CheckPeriod(ctx, businessID, f.BranchID, f.DocumentDate); err != nil {
			return stock.Result{}, err
		}
		adjustment := models.CreditAdjustment{BusinessID: businessID, CustomerID: f.CustomerID, BranchID: f.BranchID, InvoiceID: f.InvoiceID, Kind: f.Kind, AmountMinor: f.AmountMinor, Reason: f.Reason, Status: "posted", ApprovalID: f.ApprovalID, Revision: 1, CreatedBy: actor.Membership.ID, DocumentDate: f.DocumentDate}
		if f.Kind == "writeoff" {
			if err := ConsumeApproval(ctx, businessID, f.BranchID, f.ApprovalID, "credit.writeoff.approve", "invoice:"+stock.Ref(f.InvoiceID), account.Revision, f.AmountMinor); err != nil {
				return stock.Result{}, err
			}
		}
		if err := model.Create(ctx, &adjustment); err != nil {
			return stock.Result{}, err
		}
		if f.Kind != "writeoff" {
			if f.AmountMinor > account.DepositMinor-account.HeldDepositMinor {
				return stock.Result{}, stock.Invalid("Deposit is reserved or insufficient.")
			}
			if err := Deposit(ctx, actor, &account, f.BranchID, -f.AmountMinor, adjustment.ID, f.Kind, f.DocumentDate); err != nil {
				return stock.Result{}, err
			}
		}
		if f.Kind != "deposit_refund" {
			invoice, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", businessID).WhereEq("customer_id", f.CustomerID).WhereEq("branch_id", f.BranchID).WhereEq("id", f.InvoiceID).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			if f.AmountMinor > invoice.BalanceMinor {
				return stock.Result{}, stock.Invalid("Amount exceeds the invoice balance.")
			}
			invoice.BalanceMinor -= f.AmountMinor
			InvoiceStatus(&invoice)
			if err := model.Save(ctx, &invoice); err != nil {
				return stock.Result{}, err
			}
			invoice.DocumentDate = f.DocumentDate
			if err := PostDebt(ctx, actor, &account, &invoice, -f.AmountMinor, f.Kind, adjustment.ID); err != nil {
				return stock.Result{}, err
			}
		}
		err = stock.Audit(ctx, actor, f.BranchID, "credit."+f.Kind, "credit_adjustment", adjustment.ID, f.Reason, nil)
		if err == nil {
			err = stock.Outbox(ctx, actor, models.StockDocument{ID: adjustment.ID, BranchID: adjustment.BranchID, Revision: 1}, "credit.adjustment_posted", 0)
		}
		return stock.Result{DocumentID: adjustment.ID, State: "posted"}, err
	})
}
