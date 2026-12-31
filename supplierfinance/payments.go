package supplierfinance

import (
	"app/credit"
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/model"
	"strings"
)

type PaymentInput struct {
	SupplierID   int64                    `json:"supplier_id,string"`
	BranchID     int64                    `json:"branch_id,string"`
	Reference    string                   `json:"reference"`
	AmountMinor  int64                    `json:"amount_minor,string"`
	DocumentDate string                   `json:"document_date"`
	Allocations  []credit.AllocationInput `json:"allocations"`
}

func PostPayment(ctx context.Context, userID, businessID int64, key string, f PaymentInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	if err := credit.Date(f.DocumentDate); err != nil {
		return stock.Result{}, err
	}
	if f.AmountMinor <= 0 || len(strings.TrimSpace(f.Reference)) < 2 || len(f.Reference) > 100 || len(f.Allocations) == 0 || len(f.Allocations) > 100 {
		return stock.Result{}, stock.Invalid("Enter a payment reference, amount and invoice allocations.")
	}
	return stock.Change(ctx, userID, businessID, "supplier_finance.post", f.BranchID, "supplier.payment", key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", f.SupplierID).LockForUpdate().First(ctx); err != nil {
			return stock.Result{}, err
		}
		if err := stock.CheckPeriod(ctx, businessID, f.BranchID, f.DocumentDate); err != nil {
			return stock.Result{}, err
		}
		payment := models.SupplierPayment{BusinessID: businessID, SupplierID: f.SupplierID, BranchID: f.BranchID, Reference: f.Reference, AmountMinor: f.AmountMinor, DocumentDate: f.DocumentDate, CreatedBy: actor.Membership.ID}
		if err := model.Create(ctx, &payment); err != nil {
			return stock.Result{}, err
		}
		remaining := f.AmountMinor
		seen := map[int64]bool{}
		for _, input := range f.Allocations {
			if seen[input.InvoiceID] || input.AmountMinor <= 0 || input.AmountMinor > remaining {
				return stock.Result{}, stock.Invalid("Invalid or duplicate payment allocation.")
			}
			seen[input.InvoiceID] = true
			invoice, err := model.Query[models.SupplierInvoice]().WhereEq("business_id", businessID).WhereEq("supplier_id", f.SupplierID).WhereEq("branch_id", f.BranchID).WhereEq("id", input.InvoiceID).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			if invoice.Status == "draft" || input.AmountMinor > invoice.BalanceMinor {
				return stock.Result{}, stock.Invalid("Allocation exceeds the posted payable.")
			}
			invoice.BalanceMinor -= input.AmountMinor
			invoice.Status = "partially_settled"
			if invoice.BalanceMinor == 0 {
				invoice.Status = "settled"
			}
			if err := model.Save(ctx, &invoice); err != nil {
				return stock.Result{}, err
			}
			allocation := models.SupplierAllocation{BusinessID: businessID, PaymentID: payment.ID, InvoiceID: invoice.ID, AmountMinor: input.AmountMinor}
			if err := model.Create(ctx, &allocation); err != nil {
				return stock.Result{}, err
			}
			entry := models.PayableEntry{BusinessID: businessID, SupplierID: f.SupplierID, BranchID: f.BranchID, InvoiceID: invoice.ID, SourceType: "payment", SourceID: payment.ID, AmountMinor: -input.AmountMinor, DocumentDate: f.DocumentDate, CreatedBy: actor.Membership.ID}
			if err := model.Create(ctx, &entry); err != nil {
				return stock.Result{}, err
			}
			remaining -= input.AmountMinor
		}
		if remaining != 0 {
			return stock.Result{}, stock.Invalid("Allocate the complete supplier payment.")
		}
		err := stock.Audit(ctx, actor, f.BranchID, "supplier.payment_posted", "supplier_payment", payment.ID, "Supplier payment recorded", nil)
		if err == nil {
			err = stock.Outbox(ctx, actor, models.StockDocument{ID: payment.ID, BranchID: payment.BranchID, Revision: 1}, "supplier.payment_posted", 0)
		}
		return stock.Result{DocumentID: payment.ID, State: "posted"}, err
	})
}

type CreditInput struct {
	InvoiceID    int64  `json:"invoice_id,string"`
	ReturnID     int64  `json:"return_id,string"`
	AmountMinor  int64  `json:"amount_minor,string"`
	Reason       string `json:"reason"`
	DocumentDate string `json:"document_date"`
}

func PostCredit(ctx context.Context, userID, businessID int64, key string, f CreditInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	if err := credit.Date(f.DocumentDate); err != nil {
		return stock.Result{}, err
	}
	if f.AmountMinor <= 0 || len(f.Reason) < 3 || len(f.Reason) > 255 {
		return stock.Result{}, stock.Invalid("Enter supplier credit amount and reason.")
	}
	initial, err := model.Query[models.SupplierInvoice]().WhereEq("business_id", businessID).WhereEq("id", f.InvoiceID).First(ctx)
	if err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "supplier_finance.post", initial.BranchID, "supplier.credit", key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", initial.SupplierID).LockForUpdate().First(ctx); err != nil {
			return stock.Result{}, err
		}
		invoice, err := model.Query[models.SupplierInvoice]().WhereEq("business_id", businessID).WhereEq("id", f.InvoiceID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if invoice.Status == "draft" {
			return stock.Result{}, stock.Invalid("Credit exceeds the posted payable balance.")
		}
		returned, err := stock.Document(ctx, businessID, f.ReturnID, true)
		if err != nil {
			return stock.Result{}, err
		}
		if returned.Kind != "supplier_return" || returned.Status != "posted" || returned.BranchID != invoice.BranchID {
			return stock.Result{}, stock.Invalid("Credit requires a dispatched supplier return at this branch.")
		}
		receipt, err := stock.Document(ctx, businessID, returned.ParentID, false)
		if err != nil {
			return stock.Result{}, err
		}
		order, err := stock.Document(ctx, businessID, receipt.ParentID, false)
		if err != nil {
			return stock.Result{}, err
		}
		if order.SupplierID != invoice.SupplierID {
			return stock.Result{}, stock.Invalid("Return belongs to another supplier.")
		}
		returnLines, err := stock.Lines(ctx, businessID, returned.ID)
		if err != nil {
			return stock.Result{}, err
		}
		var maximum int64
		for _, line := range returnLines {
			matches, err := model.Query[models.SupplierInvoiceLine]().WhereEq("business_id", businessID).WhereEq("invoice_id", invoice.ID).WhereEq("receipt_line_id", line.SourceLineID).Get(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			for _, match := range matches {
				quantity := line.Quantity.Abs()
				if quantity.Cmp(match.Quantity) > 0 {
					quantity = match.Quantity
				}
				amount, err := credit.Portion(match.AmountMinor, quantity, match.Quantity)
				if err != nil {
					return stock.Result{}, err
				}
				maximum += amount
			}
		}
		if f.AmountMinor > maximum {
			return stock.Result{}, stock.Invalid("Credit exceeds the invoiced value of these returned goods.")
		}
		if err := stock.CheckPeriod(ctx, businessID, invoice.BranchID, f.DocumentDate); err != nil {
			return stock.Result{}, err
		}
		note := models.SupplierCredit{BusinessID: businessID, SupplierID: invoice.SupplierID, BranchID: invoice.BranchID, InvoiceID: invoice.ID, ReturnID: returned.ID, AmountMinor: f.AmountMinor, Reason: f.Reason, DocumentDate: f.DocumentDate, CreatedBy: actor.Membership.ID}
		if err := model.Create(ctx, &note); err != nil {
			return stock.Result{}, err
		}
		reduction := min(invoice.BalanceMinor, f.AmountMinor)
		note.AvailableMinor = f.AmountMinor - reduction
		if err := model.Save(ctx, &note); err != nil {
			return stock.Result{}, err
		}
		invoice.BalanceMinor -= reduction
		if invoice.BalanceMinor == 0 {
			invoice.Status = "settled"
		}
		if err := model.Save(ctx, &invoice); err != nil {
			return stock.Result{}, err
		}
		entry := models.PayableEntry{BusinessID: businessID, SupplierID: invoice.SupplierID, BranchID: invoice.BranchID, InvoiceID: invoice.ID, SourceType: "return_credit", SourceID: note.ID, AmountMinor: -reduction, DocumentDate: f.DocumentDate, CreatedBy: actor.Membership.ID}
		if err := model.Create(ctx, &entry); err != nil {
			return stock.Result{}, err
		}
		if note.AvailableMinor > 0 {
			entry.ID = 0
			entry.InvoiceID = 0
			entry.SourceType = "unapplied_return_credit"
			entry.AmountMinor = -note.AvailableMinor
			if err := model.Create(ctx, &entry); err != nil {
				return stock.Result{}, err
			}
		}
		err = stock.Audit(ctx, actor, invoice.BranchID, "supplier.return_credit_posted", "supplier_credit", note.ID, f.Reason, nil)
		if err == nil {
			err = stock.Outbox(ctx, actor, models.StockDocument{ID: note.ID, BranchID: note.BranchID, Revision: 1}, "supplier.credit_posted", 0)
		}
		return stock.Result{DocumentID: note.ID, State: "posted"}, err
	})
}

type CreditAllocationInput struct {
	CreditID     int64  `json:"credit_id,string"`
	InvoiceID    int64  `json:"invoice_id,string"`
	AmountMinor  int64  `json:"amount_minor,string"`
	DocumentDate string `json:"document_date"`
}

func AllocateCredit(ctx context.Context, userID, businessID int64, key string, f CreditAllocationInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	if err := credit.Date(f.DocumentDate); err != nil {
		return stock.Result{}, err
	}
	if f.AmountMinor <= 0 {
		return stock.Result{}, stock.Invalid("Enter a positive credit allocation.")
	}
	initial, err := model.Query[models.SupplierCredit]().WhereEq("business_id", businessID).WhereEq("id", f.CreditID).First(ctx)
	if err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "supplier_finance.post", initial.BranchID, "supplier.credit.allocate", key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", initial.SupplierID).LockForUpdate().First(ctx); err != nil {
			return stock.Result{}, err
		}
		note, err := model.Query[models.SupplierCredit]().WhereEq("business_id", businessID).WhereEq("id", f.CreditID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if f.AmountMinor > note.AvailableMinor {
			return stock.Result{}, stock.Invalid("Credit allocation exceeds the unapplied supplier credit.")
		}
		invoice, err := model.Query[models.SupplierInvoice]().WhereEq("business_id", businessID).WhereEq("branch_id", note.BranchID).WhereEq("supplier_id", note.SupplierID).WhereEq("id", f.InvoiceID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if invoice.Status == "draft" || f.AmountMinor > invoice.BalanceMinor {
			return stock.Result{}, stock.Invalid("Credit exceeds the posted supplier invoice balance.")
		}
		if err := stock.CheckPeriod(ctx, businessID, note.BranchID, f.DocumentDate); err != nil {
			return stock.Result{}, err
		}
		allocation := models.SupplierCreditAllocation{BusinessID: businessID, CreditID: note.ID, InvoiceID: invoice.ID, AmountMinor: f.AmountMinor}
		if err := model.Create(ctx, &allocation); err != nil {
			return stock.Result{}, err
		}
		invoice.BalanceMinor -= f.AmountMinor
		invoice.Status = "partially_settled"
		if invoice.BalanceMinor == 0 {
			invoice.Status = "settled"
		}
		if err := model.Save(ctx, &invoice); err != nil {
			return stock.Result{}, err
		}
		note.AvailableMinor -= f.AmountMinor
		if err := model.Save(ctx, &note); err != nil {
			return stock.Result{}, err
		}
		entry := models.PayableEntry{BusinessID: businessID, SupplierID: note.SupplierID, BranchID: note.BranchID, InvoiceID: invoice.ID, SourceType: "credit_allocation", SourceID: allocation.ID, AmountMinor: -f.AmountMinor, DocumentDate: f.DocumentDate, CreatedBy: actor.Membership.ID}
		if err := model.Create(ctx, &entry); err != nil {
			return stock.Result{}, err
		}
		entry.ID = 0
		entry.InvoiceID = 0
		entry.SourceType = "credit_usage"
		entry.AmountMinor = f.AmountMinor
		if err := model.Create(ctx, &entry); err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, actor, note.BranchID, "supplier.credit_allocated", "supplier_credit", note.ID, "Supplier credit allocated", f)
		if err == nil {
			err = stock.Outbox(ctx, actor, models.StockDocument{ID: allocation.ID, BranchID: note.BranchID, Revision: 1}, "supplier.credit_allocated", 0)
		}
		return stock.Result{DocumentID: allocation.ID, State: "posted"}, err
	})
}
