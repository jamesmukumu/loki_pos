package supplierfinance

import (
	"app/credit"
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"strings"
)

type LineInput struct {
	ReceiptLineID int64  `json:"receipt_line_id,string"`
	Quantity      string `json:"quantity"`
	AmountMinor   int64  `json:"amount_minor,string"`
}
type InvoiceInput struct {
	SupplierID   int64       `json:"supplier_id,string"`
	BranchID     int64       `json:"branch_id,string"`
	Reference    string      `json:"reference"`
	DueOn        string      `json:"due_on"`
	DocumentDate string      `json:"document_date"`
	Reason       string      `json:"reason"`
	Lines        []LineInput `json:"lines"`
}

func CreateInvoice(ctx context.Context, userID, businessID int64, key string, f InvoiceInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	if err := credit.Date(f.DocumentDate); err != nil {
		return stock.Result{}, err
	}
	if err := credit.Date(f.DueOn); err != nil {
		return stock.Result{}, err
	}
	if len(strings.TrimSpace(f.Reference)) < 2 || len(f.Reference) > 100 || len(f.Reason) > 255 || len(f.Lines) == 0 || len(f.Lines) > 100 || f.DueOn < f.DocumentDate {
		return stock.Result{}, stock.Invalid("Enter an invoice reference, valid due date and 1–100 receipt lines.")
	}
	return stock.Change(ctx, userID, businessID, "supplier_finance.post", f.BranchID, "supplier.invoice", key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", f.SupplierID).First(ctx); err != nil {
			return stock.Result{}, err
		}
		invoice := models.SupplierInvoice{BusinessID: businessID, SupplierID: f.SupplierID, BranchID: f.BranchID, Reference: f.Reference, Status: "draft", Revision: 1, DueOn: f.DueOn, DocumentDate: f.DocumentDate, Currency: actor.Business.Currency, Reason: f.Reason, CreatedBy: actor.Membership.ID}
		if err := model.Create(ctx, &invoice); err != nil {
			return stock.Result{}, err
		}
		seen := map[int64]bool{}
		for _, input := range f.Lines {
			q, err := stock.Q(input.Quantity)
			if err != nil || q.Sign() <= 0 || input.AmountMinor < 0 || seen[input.ReceiptLineID] {
				return stock.Result{}, stock.Invalid("Use distinct receipt lines, positive quantities and nonnegative amounts.")
			}
			seen[input.ReceiptLineID] = true
			source, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("id", input.ReceiptLineID).First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			receipt, err := stock.Document(ctx, businessID, source.DocumentID, false)
			if err != nil {
				return stock.Result{}, err
			}
			if receipt.Kind != "goods_receipt" || receipt.Status != "posted" || receipt.BranchID != f.BranchID {
				return stock.Result{}, stock.Invalid("Invoice lines must match posted receipts at this branch.")
			}
			order, err := stock.Document(ctx, businessID, receipt.ParentID, false)
			if err != nil {
				return stock.Result{}, err
			}
			if order.SupplierID != f.SupplierID {
				return stock.Result{}, stock.Invalid("The receipt belongs to another supplier.")
			}
			line := models.SupplierInvoiceLine{BusinessID: businessID, InvoiceID: invoice.ID, ReceiptLineID: source.ID, Quantity: q, AmountMinor: input.AmountMinor}
			if err := model.Create(ctx, &line); err != nil {
				return stock.Result{}, err
			}
			invoice.AmountMinor, err = credit.Minor(numeric.FromInt(invoice.AmountMinor).Add(numeric.FromInt(input.AmountMinor)))
			if err != nil {
				return stock.Result{}, err
			}
		}
		if err := model.Save(ctx, &invoice); err != nil {
			return stock.Result{}, err
		}
		err := stock.Audit(ctx, actor, f.BranchID, "supplier.invoice_created", "supplier_invoice", invoice.ID, f.Reason, nil)
		return stock.Result{DocumentID: invoice.ID, Revision: invoice.Revision, State: invoice.Status}, err
	})
}

type PostingInput struct {
	Revision int64  `json:"revision"`
	Reason   string `json:"reason"`
}

func PostInvoice(ctx context.Context, userID, businessID, id int64, key string, f PostingInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	initial, err := model.Query[models.SupplierInvoice]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "supplier_finance.post", initial.BranchID, "supplier.invoice.post:"+stock.Ref(id), key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", initial.SupplierID).LockForUpdate().First(ctx); err != nil {
			return stock.Result{}, err
		}
		invoice, err := model.Query[models.SupplierInvoice]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if invoice.Status != "draft" || invoice.Revision != f.Revision {
			return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Reload this draft supplier invoice.")
		}
		if err := stock.CheckPeriod(ctx, businessID, invoice.BranchID, invoice.DocumentDate); err != nil {
			return stock.Result{}, err
		}
		lines, err := model.Query[models.SupplierInvoiceLine]().WhereEq("business_id", businessID).WhereEq("invoice_id", id).OrderBy("receipt_line_id").Get(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		for _, line := range lines {
			source, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("id", line.ReceiptLineID).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			used, err := model.Query[models.SupplierInvoiceLine]().WhereEq("business_id", businessID).WhereEq("receipt_line_id", source.ID).WhereRaw("EXISTS (SELECT id FROM supplier_invoices i WHERE i.id=supplier_invoice_lines.invoice_id AND i.business_id=? AND i.status <> 'draft')", businessID).Get(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			quantity := line.Quantity
			for _, old := range used {
				quantity = quantity.Add(old.Quantity)
			}
			if quantity.Cmp(source.Accepted.Add(source.Quarantined)) > 0 {
				return stock.Result{}, stock.Invalid("Invoiced quantity exceeds accepted and quarantined receipt quantities.")
			}
			factor := int64(100)
			if invoice.Currency == "UGX" {
				factor = 1
			}
			expected, err := credit.Minor(line.Quantity.Mul(source.UnitCost).Mul(numeric.FromInt(1).Add(source.TaxRate.Div(numeric.FromInt(100), 8))).Mul(numeric.FromInt(factor)))
			if err != nil {
				return stock.Result{}, err
			}
			if expected != line.AmountMinor && len(strings.TrimSpace(f.Reason)) < 3 {
				return stock.Result{}, stock.Conflict("MATCH_DISCREPANCY", "Record the reason resolving the invoice/receipt price discrepancy.")
			}
		}
		invoice.Status = "posted"
		invoice.BalanceMinor = invoice.AmountMinor
		invoice.Revision++
		invoice.Reason = f.Reason
		if err := model.Save(ctx, &invoice); err != nil {
			return stock.Result{}, err
		}
		entry := models.PayableEntry{BusinessID: businessID, SupplierID: invoice.SupplierID, BranchID: invoice.BranchID, InvoiceID: id, SourceType: "invoice", SourceID: id, AmountMinor: invoice.AmountMinor, DocumentDate: invoice.DocumentDate, CreatedBy: actor.Membership.ID}
		if err := model.Create(ctx, &entry); err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, actor, invoice.BranchID, "supplier.invoice_posted", "supplier_invoice", id, f.Reason, nil)
		if err == nil {
			err = stock.Outbox(ctx, actor, models.StockDocument{ID: id, BranchID: invoice.BranchID, Revision: invoice.Revision}, "supplier.invoice_posted", 0)
		}
		return stock.Result{DocumentID: id, Revision: invoice.Revision, State: invoice.Status}, err
	})
}
