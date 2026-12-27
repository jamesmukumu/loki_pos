package inventoryoperations

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"go.laravel.com/web"
)

type command struct {
	Revision     int64  `json:"revision"`
	Reason       string `json:"reason"`
	AssignmentID int64  `json:"assignment_id,string"`
	DeviceID     int64  `json:"device_id,string"`
	SessionID    int64  `json:"session_id,string"`
}

func Store(r *web.Request) *web.Response {
	user, business, id := models.CurrentUser(r).ID, access.From(r).Business.ID, inventoryhttp.ID(r, "document")
	key := r.Header.Get("Idempotency-Key")
	switch r.PathValue("operation") {
	case "assignments":
		return inventoryhttp.Form[stock.AssignmentInput](r, func(f stock.AssignmentInput) (stock.Result, error) {
			return stock.AssignCount(r, user, business, id, f)
		})
	case "dispatches":
		return inventoryhttp.Form[stock.DispatchInput](r, func(f stock.DispatchInput) (stock.Result, error) {
			return stock.DispatchTransfer(r, user, business, id, key, f)
		})
	case "receipts":
		return inventoryhttp.Form[stock.TransferReceiptInput](r, func(f stock.TransferReceiptInput) (stock.Result, error) {
			return stock.ReceiveTransfer(r, user, business, id, key, f)
		})
	case "reviews":
		return inventoryhttp.Form[stock.CountDecisionInput](r, func(f stock.CountDecisionInput) (stock.Result, error) {
			return stock.DecideCountLine(r, user, business, id, f)
		})
	case "exceptions":
		return inventoryhttp.Form[stock.CountExceptionInput](r, func(f stock.CountExceptionInput) (stock.Result, error) {
			return stock.AddCountException(r, user, business, id, f)
		})
	case "count-submissions":
		return inventoryhttp.Form[stock.CountSubmission](r, func(f stock.CountSubmission) (stock.Result, error) {
			return stock.SubmitCount(r, user, business, id, key, f)
		})
	case "observations":
		f, err := r.Validate[struct {
			stock.ObservationInput
			SessionID int64 `json:"session_id,string"`
		}]()
		if err != nil {
			return web.Fail(err)
		}
		result, err := stock.ObserveCount(r, user, business, id, f.SessionID, f.ObservationInput)
		return inventoryhttp.Reply(result, err)
	}
	return inventoryhttp.Form[command](r, func(f command) (stock.Result, error) {
		switch r.PathValue("operation") {
		case "submissions":
			return stock.Submit(r, user, business, id, f.Revision, key)
		case "postings":
			return stock.PostDocument(r, user, business, id, f.Revision, key)
		case "issues":
			return stock.IssueOrder(r, user, business, id, f.Revision, key)
		case "closeouts":
			return stock.CloseOrder(r, user, business, id, f.Revision, key, f.Reason)
		case "allocations":
			return stock.AllocateTransfer(r, user, business, id, f.Revision, key)
		case "loss-resolutions":
			return stock.ResolveTransferLoss(r, user, business, id, f.Revision, key)
		case "freezes":
			return stock.FreezeCount(r, user, business, id, f.Revision, key)
		case "sessions":
			return stock.StartCountSession(r, user, business, id, f.AssignmentID, f.DeviceID)
		case "coverage":
			return stock.CompleteAssignment(r, user, business, id, f.AssignmentID, f.Revision)
		case "reconciliations":
			return stock.ReconcileCount(r, user, business, id, f.Revision, key)
		case "cancellations":
			doc, err := stock.Document(r, business, id, false)
			if err != nil {
				return stock.Result{}, err
			}
			if doc.Kind == "count" {
				return stock.CancelCount(r, user, business, id, f.Revision, key, f.Reason)
			}
			return stock.CancelDocument(r, user, business, id, f.Revision, key, f.Reason)
		}
		return stock.Result{}, stock.Invalid("Unknown inventory operation.")
	})
}
