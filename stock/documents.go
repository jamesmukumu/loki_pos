package stock

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var createPermissions = map[string]string{"opening": "inventory.opening.create", "purchase_order": "purchasing.create", "goods_receipt": "receiving.post", "supplier_return": "supplier_returns.create", "transfer": "transfers.request", "transfer_loss": "transfers.dispatch", "adjustment": "adjustments.create", "reclassification": "inventory.quarantine.manage", "count": "counts.create"}
var approvalOperations = map[string]string{"opening": "inventory.opening.approve", "purchase_order": "purchasing.approve", "supplier_return": "supplier_returns.approve", "transfer": "transfers.approve", "transfer_loss": "transfers.resolve_loss", "adjustment": "adjustments.approve", "reclassification": "adjustments.approve", "count": "counts.reconcile"}

type LineInput struct {
	VariantID             int64  `json:"variant_id,string"`
	ConversionID          int64  `json:"conversion_id,string"`
	SourceLineID          int64  `json:"source_line_id,string"`
	LocationID            int64  `json:"location_id,string"`
	DestinationLocationID int64  `json:"destination_location_id,string"`
	LotID                 int64  `json:"lot_id,string"`
	SerialID              int64  `json:"serial_id,string"`
	Quantity              string `json:"quantity"`
	Accepted              string `json:"accepted"`
	Quarantined           string `json:"quarantined"`
	Rejected              string `json:"rejected"`
	UnitCost              string `json:"unit_cost"`
	TaxRate               string `json:"tax_rate"`
	LotCode               string `json:"lot_code"`
	SerialCode            string `json:"serial_code"`
	ExpiresOn             string `json:"expires_on"`
	Bucket                string `json:"bucket"`
	TargetBucket          string `json:"target_bucket"`
}
type DocumentInput struct {
	Kind                  string      `json:"kind"`
	BranchID              int64       `json:"branch_id,string"`
	DestinationBranchID   int64       `json:"destination_branch_id,string"`
	LocationID            int64       `json:"location_id,string"`
	DestinationLocationID int64       `json:"destination_location_id,string"`
	SupplierID            int64       `json:"supplier_id,string"`
	ParentID              int64       `json:"parent_id,string"`
	Revision              int64       `json:"revision"`
	Reason                string      `json:"reason"`
	Notes                 string      `json:"notes"`
	DocumentDate          string      `json:"document_date"`
	ExpectedOn            string      `json:"expected_on"`
	LandedCost            string      `json:"landed_cost"`
	Blind                 bool        `json:"blind"`
	Scope                 string      `json:"scope"`
	Lines                 []LineInput `json:"lines"`
}

func CreationPermission(kind string) string { return createPermissions[kind] }
func ScopeBranch(kind string, branch, destination int64) int64 {
	if kind == "transfer" && destination != 0 {
		return destination
	}
	return branch
}

func SaveDocument(ctx context.Context, userID, businessID, id int64, form DocumentInput) (Result, error) {
	permission, ok := createPermissions[form.Kind]
	if !ok {
		return Result{}, Invalid("Unknown stock document type.")
	}
	return Change(ctx, userID, businessID, permission, ScopeBranch(form.Kind, form.BranchID, form.DestinationBranchID), "document.save", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		if len(strings.TrimSpace(form.Reason)) < 3 || len(form.Reason) > 1000 || len(form.Notes) > 10000 {
			return Result{}, Invalid("Give a reason between 3 and 1,000 characters.")
		}
		if len(form.Lines) > 500 || (form.Kind != "count" && len(form.Lines) == 0) {
			return Result{}, Invalid("Add between 1 and 500 document lines.")
		}
		branch, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", form.BranchID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return Result{}, auth.DenyAsNotFound()
		}
		if form.Kind == "transfer" {
			if form.DestinationBranchID == 0 || form.DestinationLocationID == form.LocationID {
				return Result{}, Invalid("Choose different source and destination locations.")
			}
			if !actor.Can("inventory.view", form.BranchID) && !actor.CanAny("inventory.view_other_branches") {
				return Result{}, auth.Deny("Source branch stock is outside your visibility.")
			}
			if _, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", form.DestinationBranchID).WhereEq("status", "active").First(ctx); err != nil {
				return Result{}, auth.DenyAsNotFound()
			}
		}
		for _, pair := range [][2]int64{{form.LocationID, form.BranchID}, {form.DestinationLocationID, form.DestinationBranchID}} {
			if pair[0] != 0 {
				if _, err := model.Query[models.Location]().WhereEq("business_id", businessID).WhereEq("branch_id", pair[1]).WhereEq("id", pair[0]).WhereEq("status", "active").First(ctx); err != nil {
					return Result{}, auth.DenyAsNotFound()
				}
			}
		}
		if form.Kind != "purchase_order" && form.Kind != "transfer_loss" && form.LocationID == 0 {
			return Result{}, Invalid("Choose a stock location.")
		}
		if form.Kind == "purchase_order" && form.SupplierID == 0 {
			return Result{}, Invalid("Choose a supplier.")
		}
		if form.SupplierID != 0 {
			if _, err := model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", form.SupplierID).WhereEq("status", "active").First(ctx); err != nil {
				return Result{}, auth.DenyAsNotFound()
			}
		}
		for _, value := range []string{form.DocumentDate, form.ExpectedOn} {
			if value != "" {
				if _, err := time.Parse("2006-01-02", value); err != nil {
					return Result{}, Invalid("Dates must use YYYY-MM-DD.")
				}
			}
		}
		doc := models.StockDocument{ID: NewID(ctx), BusinessID: businessID, Kind: form.Kind, Status: "draft", Revision: 1, CommercialRevision: 1, CreatedBy: actor.Membership.ID, Currency: actor.Business.Currency, Generation: 1}
		if id != 0 {
			doc, err = Document(ctx, businessID, id, true)
			if err != nil {
				return Result{}, err
			}
			if doc.Kind != form.Kind || doc.BranchID != form.BranchID || doc.DestinationBranchID != form.DestinationBranchID {
				return Result{}, Invalid("Document kind and branches cannot be changed.")
			}
			if doc.Status != "draft" && doc.Status != "pending_approval" {
				return Result{}, Conflict("INVALID_STATE", "Only drafts and pending documents can be edited.")
			}
			if err := Revision(doc, form.Revision); err != nil {
				return Result{}, err
			}
			doc.Revision++
			doc.CommercialRevision++
			doc.Status = "draft"
			doc.ApprovalID = 0
			doc.ApprovalHash = ""
		}
		if form.Kind == "count" && id != 0 {
			return Result{}, Invalid("Cancel and recreate a count to change its scope.")
		}
		doc.BranchID = form.BranchID
		doc.DestinationBranchID = form.DestinationBranchID
		doc.LocationID = form.LocationID
		doc.DestinationLocationID = form.DestinationLocationID
		doc.SupplierID = form.SupplierID
		doc.ParentID = form.ParentID
		doc.Reason = strings.TrimSpace(form.Reason)
		doc.Notes = form.Notes
		doc.DocumentDate = form.DocumentDate
		doc.ExpectedOn = form.ExpectedOn
		doc.UpdatedBy = actor.Membership.ID
		doc.Blind = form.Blind
		doc.Scope = form.Scope
		if len(form.Scope) > 8000 {
			return Result{}, Invalid("Count scope is too large.")
		}
		if doc.DocumentDate == "" {
			doc.DocumentDate = Today(ctx, branch.Timezone)
		}
		if doc.Reference == "" {
			doc.Reference = strings.ToUpper(strings.ReplaceAll(doc.Kind, "_", "-")) + "-" + Ref(doc.ID)
		}
		var parent models.StockDocument
		if form.Kind == "transfer_loss" {
			parent, err = Document(ctx, businessID, form.ParentID, false)
			if err != nil {
				return Result{}, err
			}
			if parent.Kind != "transfer" || parent.BranchID != form.BranchID {
				return Result{}, Invalid("Choose the source transfer for this transit loss.")
			}
		}
		if form.Kind == "goods_receipt" || form.Kind == "supplier_return" {
			parent, err = Document(ctx, businessID, form.ParentID, false)
			if err != nil {
				return Result{}, err
			}
			expected := "purchase_order"
			if form.Kind == "supplier_return" {
				expected = "goods_receipt"
			}
			if parent.Kind != expected || parent.BranchID != doc.BranchID {
				return Result{}, Invalid("Choose a matching source document in this branch.")
			}
			doc.SupplierID = parent.SupplierID
		}
		if id == 0 {
			err = model.Create(ctx, &doc)
		} else {
			_, err = model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", doc.ID).Delete(ctx)
		}
		if err != nil {
			return Result{}, err
		}
		lines := make([]models.StockDocumentLine, 0, len(form.Lines))
		for _, input := range form.Lines {
			line, err := makeLine(ctx, actor, doc, parent, input)
			if err != nil {
				return Result{}, err
			}
			lines = append(lines, line)
		}
		sort.Slice(lines, func(i, j int) bool { return lines[i].ID < lines[j].ID })
		landed := numeric.Decimal{}
		if form.LandedCost != "" {
			landed, err = Cost(form.LandedCost)
			if err != nil {
				return Result{}, err
			}
			if doc.Kind != "goods_receipt" && !landed.IsZero() {
				return Result{}, Invalid("Landed costs can only be allocated to a goods receipt.")
			}
		}
		basis := numeric.Decimal{}
		for _, line := range lines {
			basis = basis.Add(line.Accepted.Add(line.Quarantined).Mul(line.UnitCost))
		}
		quantityBasis := basis.IsZero()
		if quantityBasis {
			for _, line := range lines {
				basis = basis.Add(line.Accepted.Add(line.Quarantined))
			}
		}
		allocated, total := numeric.Decimal{}, numeric.Decimal{}
		eligible := []int{}
		for i, line := range lines {
			if line.Accepted.Add(line.Quarantined).Sign() > 0 {
				eligible = append(eligible, i)
			}
		}
		if !landed.IsZero() && len(eligible) == 0 {
			return Result{}, Invalid("Landed costs require accepted or quarantined goods.")
		}
		for j, i := range eligible {
			weight := lines[i].Accepted.Add(lines[i].Quarantined)
			if !quantityBasis {
				weight = weight.Mul(lines[i].UnitCost)
			}
			value := landed.Mul(weight).Div(basis, 8)
			if j == len(eligible)-1 {
				value = landed.Sub(allocated)
			}
			lines[i].LandedCost = value
			allocated = allocated.Add(value)
		}
		for i := range lines {
			line := &lines[i]
			amount := line.Quantity.Abs().Mul(line.UnitCost)
			if doc.Kind == "goods_receipt" {
				amount = line.Accepted.Add(line.Quarantined).Mul(line.UnitCost).Add(line.LandedCost)
			}
			amount = amount.Mul(numeric.FromInt(1).Add(line.TaxRate.Div(numeric.FromInt(100), 8)))
			total = total.Add(amount)
			if err := model.Create(ctx, line); err != nil {
				return Result{}, err
			}
		}
		exponent := int64(100)
		if actor.Business.Currency == "UGX" {
			exponent = 1
		}
		minor, err := strconv.ParseInt(total.Mul(numeric.FromInt(exponent)).Round(0).String(), 10, 64)
		if err != nil {
			return Result{}, Invalid("Document amount exceeds the supported range.")
		}
		doc.AmountMinor = minor
		if err := model.Save(ctx, &doc); err != nil {
			return Result{}, err
		}
		if err := Audit(ctx, actor, doc.BranchID, "inventory.document_saved", "stock_document", doc.ID, doc.Reason, map[string]any{"kind": doc.Kind, "revision": doc.Revision}); err != nil {
			return Result{}, err
		}
		return Result{DocumentID: doc.ID, State: doc.Status, Revision: doc.Revision}, nil
	})
}

func makeLine(ctx context.Context, actor models.WorkspaceAccess, doc, parent models.StockDocument, input LineInput) (models.StockDocumentLine, error) {
	line := models.StockDocumentLine{ID: NewID(ctx), BusinessID: actor.Business.ID, DocumentID: doc.ID, VariantID: input.VariantID, ConversionID: input.ConversionID, SourceLineID: input.SourceLineID, LocationID: input.LocationID, DestinationLocationID: input.DestinationLocationID, LotID: input.LotID, SerialID: input.SerialID, LotCode: strings.TrimSpace(input.LotCode), SerialCode: strings.TrimSpace(input.SerialCode), ExpiresOn: input.ExpiresOn, Bucket: input.Bucket, TargetBucket: input.TargetBucket}
	variant, err := model.Query[models.Variant]().WhereEq("business_id", actor.Business.ID).WhereEq("id", input.VariantID).First(ctx)
	if err != nil {
		return line, auth.DenyAsNotFound()
	}
	if variant.Status != "active" && (doc.Kind == "purchase_order" || doc.Kind == "opening" || doc.Kind == "transfer") {
		return line, Conflict("INACTIVE_ITEM", "Archived merchandise cannot be added to new procurement or transfer documents.")
	}
	product, err := model.Query[models.Product]().WhereEq("business_id", actor.Business.ID).WhereEq("id", variant.ProductID).First(ctx)
	if err != nil {
		return line, err
	}
	if product.Status != "active" && (doc.Kind == "purchase_order" || doc.Kind == "opening" || doc.Kind == "transfer") {
		return line, Conflict("INACTIVE_ITEM", "Product is archived.")
	}
	var source models.StockDocumentLine
	if doc.Kind == "transfer_loss" {
		allocation, err := model.Query[models.StockAllocation]().WhereEq("business_id", actor.Business.ID).WhereEq("id", input.SourceLineID).First(ctx)
		if err != nil {
			return line, auth.DenyAsNotFound()
		}
		original, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", actor.Business.ID).WhereEq("id", allocation.SourceLineID).WhereEq("document_id", parent.ID).WhereEq("variant_id", input.VariantID).First(ctx)
		if err != nil {
			return line, auth.DenyAsNotFound()
		}
		line.ConversionID = original.ConversionID
		line.UnitCost = allocation.Value.Div(allocation.Quantity, 8)
		line.LotID = allocation.LotID
		line.SerialID = allocation.SerialID
	}
	if doc.Kind == "goods_receipt" || doc.Kind == "supplier_return" {
		source, err = model.Query[models.StockDocumentLine]().WhereEq("business_id", actor.Business.ID).WhereEq("document_id", parent.ID).WhereEq("id", input.SourceLineID).WhereEq("variant_id", variant.ID).First(ctx)
		if err != nil {
			return line, auth.DenyAsNotFound()
		}
		line.ConversionID = source.ConversionID
		line.UnitCost = source.UnitCost
		line.TaxRate = source.TaxRate
	}
	q := model.Query[models.UnitConversion]().WhereEq("business_id", actor.Business.ID).WhereEq("variant_id", variant.ID)
	if line.ConversionID != 0 {
		q = q.WhereEq("id", line.ConversionID)
	} else {
		q = q.WhereEq("factor", 1).OrderBy("id")
	}
	conversion, err := q.First(ctx)
	if err != nil {
		return line, Invalid("Choose a unit conversion belonging to this variant.")
	}
	if conversion.Status != "active" && parent.ID == 0 {
		return line, Conflict("PACK_MAPPING_CHANGED", "This unit mapping has been superseded. Select the current version.")
	}
	line.ConversionID = conversion.ID
	line.Factor = conversion.Factor
	quantity, err := Q(input.Quantity)
	if err != nil {
		return line, err
	}
	if quantity.IsZero() || quantity.Sign() < 0 && doc.Kind != "adjustment" {
		return line, Invalid("Quantity must be positive; only adjustments accept signed corrections.")
	}
	line.Quantity = quantity.Mul(conversion.Factor).Round(6)
	if err := ValidateQuantity(ctx, variant, line.Quantity); err != nil {
		return line, err
	}
	if input.UnitCost != "" && parent.ID == 0 {
		line.UnitCost, err = Cost(input.UnitCost)
		if err != nil {
			return line, err
		}
		line.UnitCost = line.UnitCost.Div(conversion.Factor, 8)
	}
	if input.TaxRate != "" && parent.ID == 0 {
		line.TaxRate, err = Q(input.TaxRate)
		if err != nil || line.TaxRate.Sign() < 0 || line.TaxRate.Cmp(numeric.FromInt(100)) > 0 {
			return line, Invalid("Tax rate must be between zero and 100.")
		}
	}
	if doc.Kind == "goods_receipt" {
		for field, value := range map[string]string{"accepted": input.Accepted, "quarantined": input.Quarantined, "rejected": input.Rejected} {
			if value == "" {
				value = "0"
			}
			amount, err := Q(value)
			if err != nil || amount.Sign() < 0 {
				return line, Invalid("Receipt quantities must be nonnegative exact decimals.")
			}
			amount = amount.Mul(conversion.Factor).Round(6)
			switch field {
			case "accepted":
				line.Accepted = amount
			case "quarantined":
				line.Quarantined = amount
			case "rejected":
				line.Rejected = amount
			}
		}
		if !line.Accepted.Add(line.Quarantined).Add(line.Rejected).Equal(line.Quantity) {
			return line, Invalid("Accepted, quarantined and rejected quantities must equal the physical delivery.")
		}
	}
	if line.LocationID == 0 {
		line.LocationID = doc.LocationID
	}
	if line.DestinationLocationID == 0 {
		line.DestinationLocationID = doc.DestinationLocationID
	}
	for _, pair := range [][2]int64{{line.LocationID, doc.BranchID}, {line.DestinationLocationID, doc.DestinationBranchID}} {
		if pair[0] != 0 {
			if _, err := model.Query[models.Location]().WhereEq("business_id", actor.Business.ID).WhereEq("branch_id", pair[1]).WhereEq("id", pair[0]).WhereEq("status", "active").First(ctx); err != nil {
				return line, auth.DenyAsNotFound()
			}
		}
	}
	if len(line.LotCode) > 100 || len(line.SerialCode) > 128 {
		return line, Invalid("Lot or serial reference is too long.")
	}
	if line.ExpiresOn != "" {
		if _, err := time.Parse("2006-01-02", line.ExpiresOn); err != nil {
			return line, Invalid("Expiry must be a valid YYYY-MM-DD date.")
		}
	}
	if line.Bucket == "" {
		line.Bucket = "sellable"
	}
	line.SKU = variant.SKU
	line.Name = product.Name + " · " + variant.Name
	if doc.Kind == "purchase_order" {
		mapping, err := model.Query[models.SupplierProduct]().WhereEq("business_id", actor.Business.ID).WhereEq("supplier_id", doc.SupplierID).WhereEq("variant_id", variant.ID).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return line, err
		}
		if err == nil {
			if line.Quantity.Cmp(mapping.MOQ) < 0 {
				return line, Invalid("Quantity is below the supplier's minimum order quantity.")
			}
			if mapping.OrderMultiple.Sign() > 0 {
				multiple := line.Quantity.Div(mapping.OrderMultiple, 6)
				if !multiple.Equal(multiple.Round(0)) {
					return line, Invalid("Quantity must be an exact supplier order multiple.")
				}
			}
		}
	}
	return line, nil
}

func Submit(ctx context.Context, userID, businessID, id, revision int64, key string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	permission := createPermissions[initial.Kind]
	if permission == "" {
		return Result{}, Invalid("This document cannot be submitted for approval.")
	}
	return Change(ctx, userID, businessID, permission, ScopeBranch(initial.Kind, initial.BranchID, initial.DestinationBranchID), "document.submit:"+Ref(id), key, struct{ ID, Revision int64 }{id, revision}, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if doc.Status != "draft" && doc.Status != "submitted" {
			return Result{}, Conflict("INVALID_STATE", "Only a draft or submitted count can request approval.")
		}
		if doc.Kind == "count" && doc.Status != "submitted" {
			return Result{}, Conflict("INCOMPLETE_COUNT_COVERAGE", "Complete and submit the count coverage before requesting approval.")
		}
		operation := approvalOperations[doc.Kind]
		if operation == "" {
			return Result{}, Invalid("This document does not use an approval request.")
		}
		policy, _, err := model.FirstOrCreate[models.ApprovalPolicy](ctx, db.Values{"business_id": businessID, "operation": operation}, db.Values{"id": NewID(ctx), "threshold_minor": 0, "independent": true, "revision": 1})
		if err != nil {
			return Result{}, err
		}
		hash, err := models.StockApprovalHash(ctx, doc)
		if err != nil {
			return Result{}, err
		}
		approval := models.Approval{BusinessID: businessID, BranchID: doc.BranchID, Operation: operation, DocumentRef: doc.Reference, DocumentRevision: doc.CommercialRevision, AmountMinor: doc.AmountMinor, PolicyRevision: policy.Revision, RequestedBy: actor.Membership.ID, Status: "pending", Reason: doc.Reason, SourceDocumentID: doc.ID, SourceHash: hash}
		if err := model.Create(ctx, &approval); err != nil {
			if db.IsUniqueViolation(err) {
				err = Conflict("APPROVAL_EXISTS", "This revision already has an approval request. Revise the draft before resubmitting.")
			}
			return Result{}, err
		}
		doc.ApprovalID = approval.ID
		doc.ApprovalHash = hash
		doc.Status = "pending_approval"
		doc.Revision++
		if err := model.Save(ctx, &doc); err != nil {
			return Result{}, err
		}
		if err := Audit(ctx, actor, doc.BranchID, "approval.requested", "stock_document", doc.ID, doc.Reason, map[string]string{"approval_id": Ref(approval.ID)}); err != nil {
			return Result{}, err
		}
		return Result{DocumentID: doc.ID, State: doc.Status, Revision: doc.Revision}, nil
	})
}

func Approved(ctx context.Context, doc models.StockDocument, operation string) error {
	approval, err := model.Query[models.Approval]().WhereEq("business_id", doc.BusinessID).WhereEq("id", doc.ApprovalID).WhereEq("source_document_id", doc.ID).WhereEq("operation", operation).LockForUpdate().First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return Conflict("APPROVAL_REQUIRED", "This operation requires an independent approval of the current document.")
		}
		return err
	}
	hash, err := models.StockApprovalHash(ctx, doc)
	if err != nil {
		return err
	}
	if approval.Status != "approved" || approval.SourceHash != hash || doc.ApprovalHash != hash || approval.DocumentRevision != doc.CommercialRevision {
		return Conflict("APPROVAL_STALE", "Approval is missing, rejected or no longer matches this document.")
	}
	policy, err := model.Query[models.ApprovalPolicy]().WhereEq("business_id", doc.BusinessID).WhereEq("operation", operation).First(ctx)
	if err != nil {
		return err
	}
	if policy.Revision != approval.PolicyRevision {
		return Conflict("APPROVAL_STALE", "The approval policy changed. Create a new commercial revision.")
	}
	return nil
}

func UpdateState(ctx context.Context, actor models.WorkspaceAccess, doc *models.StockDocument, state, event string) (Result, error) {
	doc.Status = state
	doc.Revision++
	doc.UpdatedBy = actor.Membership.ID
	if err := model.Save(ctx, doc); err != nil {
		return Result{}, err
	}
	if err := Audit(ctx, actor, doc.BranchID, event, "stock_document", doc.ID, doc.Reason, map[string]any{"state": state, "revision": doc.Revision}); err != nil {
		return Result{}, err
	}
	if err := Outbox(ctx, actor, *doc, event, 0); err != nil {
		return Result{}, err
	}
	return Result{DocumentID: doc.ID, State: state, Revision: doc.Revision}, nil
}

func IssueOrder(ctx context.Context, userID, businessID, id, revision int64, key string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "purchasing.issue", initial.BranchID, "purchase_order.issue:"+Ref(id), key, revision, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if doc.Kind != "purchase_order" || doc.Status != "pending_approval" {
			return Result{}, Conflict("INVALID_STATE", "Only an approved purchase order can be issued.")
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if err := Approved(ctx, doc, "purchasing.approve"); err != nil {
			return Result{}, err
		}
		return UpdateState(ctx, actor, &doc, "issued", "purchasing.issued")
	})
}

func documentResult(doc models.StockDocument) string {
	return fmt.Sprintf("%s %s", doc.Kind, doc.Reference)
}
