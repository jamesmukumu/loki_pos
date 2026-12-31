package writeoffrequests

import (
	"app/access"
	"app/credit"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type input struct {
	Reason      string `json:"reason"`
	AmountMinor int64  `json:"amount_minor,string"`
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[input]()
	if err != nil {
		return web.Fail(err)
	}
	actor := access.From(r)
	invoice, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", actor.Business.ID).WhereEq("id", inventoryhttp.ID(r, "invoice")).First(r)
	if err != nil {
		return inventoryhttp.Reply(nil, err)
	}
	if !actor.Can("credit.view", invoice.BranchID) {
		return web.Abort(403)
	}
	if f.AmountMinor <= 0 || f.AmountMinor > invoice.BalanceMinor {
		return inventoryhttp.Reply(nil, stock.Invalid("Write-off exceeds invoice balance."))
	}
	account, err := credit.Account(r, actor.Business.ID, invoice.CustomerID)
	if err != nil {
		return inventoryhttp.Reply(nil, err)
	}
	err = access.RequestApproval(r, models.CurrentUser(r).ID, actor.Business.ID, access.ApprovalInput{Operation: "credit.writeoff.approve", BranchID: invoice.BranchID, DocumentRef: "invoice:" + stock.Ref(invoice.ID), DocumentRevision: account.Revision, AmountMinor: f.AmountMinor, Reason: f.Reason})
	return inventoryhttp.Reply(stock.Result{DocumentID: invoice.ID, State: "pending_approval"}, err)
}
