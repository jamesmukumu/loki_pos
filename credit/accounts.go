package credit

import (
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"net/mail"
	"strconv"
	"strings"
	"time"
)

func Minor(amount numeric.Decimal) (int64, error) {
	n, err := strconv.ParseInt(amount.Round(0).String(), 10, 64)
	if err != nil || n < 0 {
		return 0, stock.Invalid("Amount exceeds the supported monetary range.")
	}
	return n, nil
}
func Portion(amount int64, part, total numeric.Decimal) (int64, error) {
	if total.Sign() <= 0 {
		return 0, stock.Invalid("A positive total quantity is required.")
	}
	return Minor(numeric.FromInt(amount).Mul(part).Div(total, 0))
}
func Date(day string) error {
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return stock.Invalid("Enter a valid date.")
	}
	return nil
}

type CustomerInput struct {
	BranchID   int64  `json:"branch_id,string"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Status     string `json:"status"`
	Revision   int64  `json:"revision"`
	LimitMinor int64  `json:"limit_minor,string"`
	TermsDays  int64  `json:"terms_days"`
}

func SaveCustomer(ctx context.Context, userID, businessID, id int64, f CustomerInput) (stock.Result, error) {
	if len(strings.TrimSpace(f.Name)) < 2 || len(f.Name) > 255 || len(f.Email) > 255 || len(f.Phone) > 100 || f.LimitMinor < 0 || f.TermsDays < 0 || f.TermsDays > 365 {
		return stock.Result{}, stock.Invalid("Enter a name, nonnegative credit limit and terms of up to 365 days.")
	}
	if f.Email != "" {
		address, err := mail.ParseAddress(f.Email)
		if err != nil || address.Address != f.Email {
			return stock.Result{}, stock.Invalid("Enter a valid customer email address.")
		}
	}
	if f.Status == "" {
		f.Status = "active"
	}
	if f.Status != "active" && f.Status != "suspended" {
		return stock.Result{}, stock.Invalid("Invalid customer status.")
	}
	return stock.Change(ctx, userID, businessID, "credit.issue", f.BranchID, "customer.save", "", f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		c := models.Customer{BusinessID: businessID, BranchID: f.BranchID, Revision: 1}
		if id != 0 {
			var err error
			c, err = model.Query[models.Customer]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			if c.BranchID != f.BranchID || c.Revision != f.Revision {
				return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Reload the customer before editing.")
			}
			c.Revision++
		}
		account := models.CreditAccount{BusinessID: businessID, CustomerID: id, Revision: 1, Status: "active"}
		if id != 0 {
			var err error
			account, err = Account(ctx, businessID, id)
			if err != nil {
				return stock.Result{}, err
			}
		}
		if (account.LimitMinor != f.LimitMinor || account.TermsDays != f.TermsDays || account.Status != f.Status) && !actor.Can("credit.limits.manage", 0) {
			return stock.Result{}, auth.Deny("Credit limit management permission is required.")
		}
		c.Name = strings.TrimSpace(f.Name)
		c.Email = f.Email
		c.Phone = f.Phone
		c.Status = f.Status
		if id == 0 {
			if err := model.Create(ctx, &c); err != nil {
				return stock.Result{}, err
			}
		} else if err := model.Save(ctx, &c); err != nil {
			return stock.Result{}, err
		}
		account.CustomerID = c.ID
		account.LimitMinor = f.LimitMinor
		account.TermsDays = f.TermsDays
		account.Status = f.Status
		account.Revision++
		if id == 0 {
			if err := model.Create(ctx, &account); err != nil {
				return stock.Result{}, err
			}
		} else if err := model.Save(ctx, &account); err != nil {
			return stock.Result{}, err
		}
		err := stock.Audit(ctx, actor, c.BranchID, "customer.saved", "customer", c.ID, "Customer details updated", map[string]any{"revision": c.Revision})
		return stock.Result{DocumentID: c.ID, Revision: c.Revision, State: c.Status}, err
	})
}
func Account(ctx context.Context, businessID, customerID int64) (models.CreditAccount, error) {
	return model.Query[models.CreditAccount]().WhereEq("business_id", businessID).WhereEq("customer_id", customerID).LockForUpdate().First(ctx)
}
func Customer(ctx context.Context, actor models.WorkspaceAccess, id, branchID int64) (models.Customer, error) {
	c, err := model.Query[models.Customer]().WhereEq("business_id", actor.Business.ID).WhereEq("id", id).First(ctx)
	if err != nil {
		return c, err
	}
	if c.BranchID != branchID {
		return c, auth.DenyAsNotFound()
	}
	return c, nil
}
func Check(ctx context.Context, account models.CreditAccount, branchID, amount int64, day string, approvalID, saleID, revision int64) error {
	if amount == 0 {
		return nil
	}
	if account.Status != "active" {
		return stock.Conflict("ACCOUNT_SUSPENDED", "This credit account is suspended.")
	}
	overdue, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", account.BusinessID).WhereEq("customer_id", account.CustomerID).Where("balance_minor", ">", 0).Where("due_on", "<", day).Count(ctx)
	if err != nil {
		return err
	}
	if numeric.FromInt(account.BalanceMinor).Add(numeric.FromInt(account.HeldMinor)).Add(numeric.FromInt(amount)).Cmp(numeric.FromInt(account.LimitMinor)) <= 0 && overdue == 0 {
		return nil
	}
	return ConsumeApproval(ctx, account.BusinessID, branchID, approvalID, "credit.exceptions.approve", "sale:"+stock.Ref(saleID), revision, amount)
}
func ConsumeApproval(ctx context.Context, businessID, branchID, id int64, operation, ref string, revision, amount int64) error {
	a, err := model.Query[models.Approval]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return stock.Conflict("APPROVAL_REQUIRED", "Independent approval is required.")
	}
	if err != nil {
		return err
	}
	policy, err := model.Query[models.ApprovalPolicy]().WhereEq("business_id", businessID).WhereEq("operation", operation).First(ctx)
	if err != nil {
		return err
	}
	if a.Status != "approved" || a.Operation != operation || a.DocumentRef != ref || a.DocumentRevision != revision || a.AmountMinor < amount || a.BranchID != branchID || a.PolicyRevision != policy.Revision || a.DecidedBy == nil || *a.DecidedBy == a.RequestedBy {
		return stock.Conflict("APPROVAL_STALE", "Approval does not match this transaction.")
	}
	creator := int64(0)
	if strings.HasPrefix(ref, "sale:") {
		id, _ := strconv.ParseInt(strings.TrimPrefix(ref, "sale:"), 10, 64)
		sale, err := model.Query[models.Sale]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
		if err != nil {
			return err
		}
		creator = sale.CreatedBy
	}
	if strings.HasPrefix(ref, "invoice:") {
		id, _ := strconv.ParseInt(strings.TrimPrefix(ref, "invoice:"), 10, 64)
		invoice, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
		if err != nil {
			return err
		}
		sale, err := model.Query[models.Sale]().WhereEq("business_id", businessID).WhereEq("id", invoice.SaleID).First(ctx)
		if err != nil {
			return err
		}
		creator = sale.CreatedBy
	}
	if creator == *a.DecidedBy {
		return stock.Conflict("INDEPENDENT_APPROVAL_REQUIRED", "The source document creator cannot approve this exception.")
	}
	a.Status = "consumed"
	return model.Save(ctx, &a)
}
func PostDebt(ctx context.Context, actor models.WorkspaceAccess, account *models.CreditAccount, invoice *models.CustomerInvoice, amount int64, source string, sourceID int64) error {
	entry := models.ReceivableEntry{BusinessID: actor.Business.ID, CustomerID: account.CustomerID, BranchID: invoice.BranchID, InvoiceID: invoice.ID, SourceType: source, SourceID: sourceID, AmountMinor: amount, DocumentDate: invoice.DocumentDate, CreatedBy: actor.Membership.ID}
	if err := model.Create(ctx, &entry); err != nil {
		return err
	}
	next, err := strconv.ParseInt(numeric.FromInt(account.BalanceMinor).Add(numeric.FromInt(amount)).String(), 10, 64)
	if err != nil {
		return stock.Invalid("Customer debt exceeds the supported range.")
	}
	account.BalanceMinor = next
	account.Revision++
	if account.BalanceMinor < 0 {
		return stock.Invalid("Receivables cannot become a customer deposit.")
	}
	return model.Save(ctx, account)
}
func Deposit(ctx context.Context, actor models.WorkspaceAccess, account *models.CreditAccount, branchID, amount, sourceID int64, source, day string) error {
	next, err := strconv.ParseInt(numeric.FromInt(account.DepositMinor).Add(numeric.FromInt(amount)).String(), 10, 64)
	if err != nil || next < 0 {
		return stock.Conflict("INSUFFICIENT_DEPOSIT", "Customer deposit is insufficient or exceeds the supported range.")
	}
	entry := models.CustomerDepositEntry{BusinessID: actor.Business.ID, CustomerID: account.CustomerID, BranchID: branchID, SourceType: source, SourceID: sourceID, AmountMinor: amount, DocumentDate: day, CreatedBy: actor.Membership.ID}
	if err := model.Create(ctx, &entry); err != nil {
		return err
	}
	account.DepositMinor = next
	account.Revision++
	return model.Save(ctx, account)
}

func Split(creditMinor, depositMinor, fulfilledMinor, totalMinor int64) (int64, int64, error) {
	denominator := numeric.FromInt(max(int64(1), totalMinor))
	deferred, err := Portion(creditMinor, numeric.FromInt(fulfilledMinor), denominator)
	if err != nil {
		return 0, 0, err
	}
	deposit, err := Portion(depositMinor, numeric.FromInt(fulfilledMinor), denominator)
	if err != nil {
		return 0, 0, err
	}
	deposit = min(deposit, fulfilledMinor-deferred)
	return deferred, deposit, nil
}

func ValidateHold(ctx context.Context, account models.CreditAccount, hold models.CreditHold, branchID int64, day string) error {
	if hold.RemainingMinor == 0 {
		return nil
	}
	overdue, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", account.BusinessID).WhereEq("customer_id", account.CustomerID).Where("balance_minor", ">", 0).Where("due_on", "<", day).Count(ctx)
	if err != nil {
		return err
	}
	if numeric.FromInt(account.BalanceMinor).Add(numeric.FromInt(account.HeldMinor)).Cmp(numeric.FromInt(account.LimitMinor)) <= 0 && overdue == 0 {
		return nil
	}
	approval, err := model.Query[models.Approval]().WhereEq("business_id", account.BusinessID).WhereEq("id", hold.ApprovalID).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return stock.Conflict("CREDIT_CHANGED", "Credit or overdue status changed. Cancel the remaining order and obtain a new exception.")
	}
	if err != nil {
		return err
	}
	policy, err := model.Query[models.ApprovalPolicy]().WhereEq("business_id", account.BusinessID).WhereEq("operation", "credit.exceptions.approve").First(ctx)
	if err != nil {
		return err
	}
	if approval.Status != "consumed" || approval.Operation != "credit.exceptions.approve" || approval.DocumentRef != "sale:"+stock.Ref(hold.SaleID) || approval.DocumentRevision != hold.CommercialRevision || approval.BranchID != branchID || approval.PolicyRevision != policy.Revision || approval.AmountMinor < hold.AmountMinor {
		return stock.Conflict("APPROVAL_STALE", "The reserved credit exception is no longer valid.")
	}
	return nil
}
