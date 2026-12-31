package creditexceptions

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/sales"
	"app/stock"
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
	id := inventoryhttp.ID(r, "sale")
	sale, err := sales.Find(r, actor.Business.ID, id, false)
	if err != nil {
		return inventoryhttp.Reply(nil, err)
	}
	if !actor.Can("credit.issue", sale.BranchID) {
		return web.Abort(403)
	}
	err = access.RequestApproval(r, models.CurrentUser(r).ID, actor.Business.ID, access.ApprovalInput{Operation: "credit.exceptions.approve", BranchID: sale.BranchID, DocumentRef: "sale:" + stock.Ref(id), DocumentRevision: sale.Revision, AmountMinor: sale.CreditMinor, Reason: f.Reason})
	return inventoryhttp.Reply(stock.Result{DocumentID: id, State: "pending_approval"}, err)
}
