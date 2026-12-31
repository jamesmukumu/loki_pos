package stock

import (
	"context"
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type ValuationKey struct{ BranchID, VariantID int64 }
type Ledger struct {
	Actor    models.WorkspaceAccess
	Document models.StockDocument
	Journal  models.StockJournal
	Values   map[ValuationKey]*models.BranchValuation
	Transit  map[ValuationKey]*totals
}

func Prepare(ctx context.Context, actor models.WorkspaceAccess, doc models.StockDocument, locationIDs []int64, keys []ValuationKey) (*Ledger, error) {
	sort.Slice(locationIDs, func(i, j int) bool { return locationIDs[i] < locationIDs[j] })
	last := int64(0)
	for _, id := range locationIDs {
		if id == 0 || id == last {
			continue
		}
		last = id
		location, err := model.Query[models.Location]().WhereEq("business_id", actor.Business.ID).WhereEq("id", id).WhereEq("status", "active").First(ctx)
		if err != nil {
			return nil, auth.DenyAsNotFound()
		}
		branch, err := model.Query[models.Branch]().WhereEq("business_id", actor.Business.ID).WhereEq("id", location.BranchID).First(ctx)
		if err != nil {
			return nil, err
		}
		if err := CheckPeriod(ctx, actor.Business.ID, location.BranchID, Today(ctx, branch.Timezone)); err != nil {
			return nil, err
		}
		if !actor.Can("business.view", location.BranchID) {
			return nil, auth.Deny("Location is outside your branch scope.")
		}
		control, _, err := model.FirstOrCreate[models.LocationControl](ctx, db.Values{"business_id": actor.Business.ID, "location_id": id}, db.Values{"id": NewID(ctx), "freeze_document_id": 0, "generation": 0})
		if err != nil {
			return nil, err
		}
		control, err = model.Query[models.LocationControl]().WhereEq("id", control.ID).LockForUpdate().First(ctx)
		if err != nil {
			return nil, err
		}
		if control.FreezeDocumentID != 0 && control.FreezeDocumentID != doc.ID {
			return nil, Conflict("LOCATION_FROZEN", "This location is frozen for stocktaking.")
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].BranchID == keys[j].BranchID {
			return keys[i].VariantID < keys[j].VariantID
		}
		return keys[i].BranchID < keys[j].BranchID
	})
	l := &Ledger{Actor: actor, Document: doc, Values: map[ValuationKey]*models.BranchValuation{}, Transit: map[ValuationKey]*totals{}}
	for _, key := range keys {
		branch, err := model.Query[models.Branch]().WhereEq("business_id", actor.Business.ID).WhereEq("id", key.BranchID).First(ctx)
		if err != nil {
			return nil, err
		}
		if err := CheckPeriod(ctx, actor.Business.ID, key.BranchID, Today(ctx, branch.Timezone)); err != nil {
			return nil, err
		}
		if _, ok := l.Values[key]; ok {
			continue
		}
		value, _, err := model.FirstOrCreate[models.BranchValuation](ctx, db.Values{"business_id": actor.Business.ID, "branch_id": key.BranchID, "variant_id": key.VariantID}, db.Values{"id": NewID(ctx), "quantity": numeric.Decimal{}, "value": numeric.Decimal{}, "revision": 1})
		if err != nil {
			return nil, err
		}
		value, err = model.Query[models.BranchValuation]().WhereEq("id", value.ID).LockForUpdate().First(ctx)
		if err != nil {
			return nil, err
		}
		l.Values[key] = &value
		transit, err := model.Query[models.StockBalance]().WhereEq("business_id", actor.Business.ID).WhereEq("branch_id", key.BranchID).WhereEq("variant_id", key.VariantID).WhereEq("bucket", "transit").OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return nil, err
		}
		pool := &totals{}
		for _, balance := range transit {
			pool.Quantity = pool.Quantity.Add(balance.Quantity)
			pool.Value = pool.Value.Add(balance.Value)
		}
		l.Transit[key] = pool
	}
	return l, nil
}

func (l *Ledger) Start(ctx context.Context, action string) (int64, error) {
	branch, err := model.Query[models.Branch]().WhereEq("business_id", l.Actor.Business.ID).WhereEq("id", l.Document.BranchID).First(ctx)
	if err != nil {
		return 0, err
	}
	if err := CheckPeriod(ctx, l.Actor.Business.ID, l.Document.BranchID, Today(ctx, branch.Timezone)); err != nil {
		return 0, err
	}
	l.Journal = models.StockJournal{ID: NewID(ctx), BusinessID: l.Actor.Business.ID, DocumentID: l.Document.ID, Action: action, Sequence: 1, PostedBy: l.Actor.Membership.ID, CorrelationID: Ref(NewID(ctx)), Reason: l.Document.Reason, BusinessDate: Today(ctx, branch.Timezone), Timezone: branch.Timezone}
	if err := model.Create(ctx, &l.Journal); err != nil {
		if db.IsUniqueViolation(err) {
			err = Conflict("ALREADY_POSTED", "This source operation has already been posted.")
		}
		return 0, err
	}
	return l.Journal.ID, nil
}

func (l *Ledger) Average(branchID, variantID int64) numeric.Decimal {
	quantity, value := l.physicalPool(ValuationKey{branchID, variantID})
	if quantity.Sign() <= 0 {
		return numeric.Decimal{}
	}
	return value.Div(quantity, 8)
}

// Transit keeps its dispatch carrying value until receipt; it cannot dilute the current physical issue pool.
func (l *Ledger) physicalPool(key ValuationKey) (numeric.Decimal, numeric.Decimal) {
	value := l.Values[key]
	if value == nil {
		return numeric.Decimal{}, numeric.Decimal{}
	}
	quantity, amount := value.Quantity, value.Value
	if transit := l.Transit[key]; transit != nil {
		quantity = quantity.Sub(transit.Quantity)
		amount = amount.Sub(transit.Value)
	}
	return quantity, amount
}
func (l *Ledger) IssueValue(branchID, variantID int64, quantity numeric.Decimal) numeric.Decimal {
	available, value := l.physicalPool(ValuationKey{branchID, variantID})
	if quantity.Equal(available) {
		return value
	}
	return quantity.Mul(l.Average(branchID, variantID)).Round(8)
}

func TrackingKey(lotID, serialID int64) string {
	if serialID != 0 {
		return "serial:" + Ref(serialID)
	}
	if lotID != 0 {
		return "lot:" + Ref(lotID)
	}
	return "none"
}

func (l *Ledger) Balance(ctx context.Context, variantID, branchID, locationID, transitID, lotID, serialID int64, bucket string) (models.StockBalance, error) {
	if (transitID != 0) != (bucket == "transit") || transitID != 0 && locationID != 0 || transitID == 0 && locationID == 0 {
		return models.StockBalance{}, Invalid("Transit stock must use the transfer workflow and a physical balance must have a location.")
	}
	if bucket != "sellable" && bucket != "quarantine" && bucket != "damaged" && bucket != "expired" && bucket != "recalled" && bucket != "transit" {
		return models.StockBalance{}, Invalid("Invalid stock bucket.")
	}
	key := TrackingKey(lotID, serialID)
	item, _, err := model.FirstOrCreate[models.StockBalance](ctx, db.Values{"business_id": l.Actor.Business.ID, "variant_id": variantID, "location_id": locationID, "transit_id": transitID, "tracking_key": key, "bucket": bucket}, db.Values{"id": NewID(ctx), "branch_id": branchID, "lot_id": lotID, "serial_id": serialID, "quantity": numeric.Decimal{}, "reserved": numeric.Decimal{}, "value": numeric.Decimal{}, "revision": 1})
	if err != nil {
		return item, err
	}
	return model.Query[models.StockBalance]().WhereEq("id", item.ID).LockForUpdate().First(ctx)
}

func (l *Ledger) Move(ctx context.Context, balance *models.StockBalance, quantity, value numeric.Decimal, receiptLineID int64) error {
	next := balance.Quantity.Add(quantity).Round(6)
	if next.Sign() < 0 || next.Sub(balance.Reserved).Sign() < 0 {
		return Conflict("INSUFFICIENT_STOCK", "There is not enough unreserved stock in the selected location and tracking bucket.")
	}
	if balance.SerialID != 0 && (!next.IsZero() && !next.Equal(numeric.FromInt(1))) {
		return Conflict("DUPLICATE_SERIAL", "A serial must have exactly one custody and a quantity of zero or one.")
	}
	if _, ok := l.Values[ValuationKey{balance.BranchID, balance.VariantID}]; !ok {
		return Invalid("Stock authority was not locked before posting.")
	}
	entry := models.StockEntry{BusinessID: l.Actor.Business.ID, JournalID: l.Journal.ID, VariantID: balance.VariantID, BranchID: balance.BranchID, LocationID: balance.LocationID, TransitID: balance.TransitID, TrackingKey: balance.TrackingKey, LotID: balance.LotID, SerialID: balance.SerialID, Bucket: balance.Bucket, Quantity: quantity.Round(6), Value: value.Round(8), ReceiptLineID: receiptLineID}
	if !quantity.IsZero() {
		entry.UnitCost = value.Div(quantity, 8)
	}
	if err := model.Create(ctx, &entry); err != nil {
		return err
	}
	balance.Quantity = next
	balance.Value = balance.Value.Add(value).Round(8)
	balance.Revision++
	if err := model.Save(ctx, balance); err != nil {
		return err
	}
	valuation := l.Values[ValuationKey{balance.BranchID, balance.VariantID}]
	valuation.Quantity = valuation.Quantity.Add(quantity).Round(6)
	valuation.Value = valuation.Value.Add(value).Round(8)
	if balance.TransitID != 0 {
		key := ValuationKey{balance.BranchID, balance.VariantID}
		if l.Transit[key] == nil {
			l.Transit[key] = &totals{}
		}
		l.Transit[key].Quantity = l.Transit[key].Quantity.Add(quantity)
		l.Transit[key].Value = l.Transit[key].Value.Add(value)
	}
	return nil
}

func (l *Ledger) Finish(ctx context.Context, event string) (Result, error) {
	keys := make([]ValuationKey, 0, len(l.Values))
	for key := range l.Values {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].BranchID == keys[j].BranchID {
			return keys[i].VariantID < keys[j].VariantID
		}
		return keys[i].BranchID < keys[j].BranchID
	})
	for _, key := range keys {
		value := l.Values[key]
		if value.Quantity.Sign() < 0 {
			return Result{}, Conflict("INSUFFICIENT_STOCK", "Branch ownership cannot be negative.")
		}
		if value.Quantity.IsZero() && !value.Value.IsZero() {
			if value.Value.Abs().Cmp(numeric.MustParse("0.000001")) > 0 {
				return Result{}, Conflict("VALUATION_CONFLICT", "A material carrying value remains after the last stock issue. Posting was rolled back.")
			}
			balance, err := model.Query[models.StockBalance]().WhereEq("business_id", l.Actor.Business.ID).WhereEq("branch_id", key.BranchID).WhereEq("variant_id", key.VariantID).OrderBy("id").LockForUpdate().First(ctx)
			if err != nil {
				return Result{}, err
			}
			residual := value.Value.Neg()
			if err := l.Move(ctx, &balance, numeric.Decimal{}, residual, 0); err != nil {
				return Result{}, err
			}
		}
		if value.Value.Sign() < 0 {
			return Result{}, Conflict("VALUATION_CONFLICT", "This movement would leave a negative branch carrying value. Review the source valuation before retrying.")
		}
		value.Revision++
		if err := model.Save(ctx, value); err != nil {
			return Result{}, err
		}
	}
	doc := l.Document
	doc.Status = "posted"
	doc.Revision++
	doc.PostedBy = l.Actor.Membership.ID
	doc.PostedAt = &l.Journal.CreatedAt
	doc.Timezone = l.Journal.Timezone
	doc.BusinessDate = l.Journal.BusinessDate
	if err := model.Save(ctx, &doc); err != nil {
		return Result{}, err
	}
	if err := Audit(ctx, l.Actor, doc.BranchID, event, "stock_document", doc.ID, doc.Reason, map[string]any{"journal_id": Ref(l.Journal.ID), "revision": doc.Revision}); err != nil {
		return Result{}, err
	}
	if err := Outbox(ctx, l.Actor, doc, event, l.Journal.ID); err != nil {
		return Result{}, err
	}
	return Result{DocumentID: doc.ID, State: doc.Status, Revision: doc.Revision, JournalID: l.Journal.ID, CorrelationID: l.Journal.CorrelationID}, nil
}

func ValidateQuantity(ctx context.Context, variant models.Variant, quantity numeric.Decimal) error {
	u, err := model.Find[models.InventoryUnit](ctx, variant.BaseUnitID)
	if err != nil {
		return err
	}
	if !quantity.Equal(quantity.Round(u.Precision)) {
		return Invalid("Quantity precision is not valid for this product's base unit.")
	}
	return nil
}

func (l *Ledger) Tracking(ctx context.Context, variant models.Variant, line models.StockDocumentLine, receiving bool) (int64, int64, error) {
	if variant.Tracking == "lot" {
		if line.LotCode == "" && line.LotID == 0 {
			return 0, 0, Conflict("TRACKING_REQUIRED", "Select or enter the lot and expiry date.")
		}
		if line.LotID != 0 {
			lot, err := model.Query[models.InventoryLot]().WhereEq("business_id", l.Actor.Business.ID).WhereEq("variant_id", variant.ID).WhereEq("id", line.LotID).First(ctx)
			if err != nil {
				return 0, 0, auth.DenyAsNotFound()
			}
			return lot.ID, 0, nil
		}
		if !receiving {
			return 0, 0, Invalid("Choose an existing lot for outbound movements.")
		}
		lot, _, err := model.FirstOrCreate[models.InventoryLot](ctx, db.Values{"business_id": l.Actor.Business.ID, "variant_id": variant.ID, "code": line.LotCode}, db.Values{"id": NewID(ctx), "expires_on": line.ExpiresOn, "supplier_id": l.Document.SupplierID, "receipt_line_id": line.ID, "status": "active"})
		if err != nil {
			return 0, 0, err
		}
		if lot.ExpiresOn != line.ExpiresOn && line.ExpiresOn != "" {
			return 0, 0, Invalid("Existing lot has a different expiry date.")
		}
		return lot.ID, 0, nil
	}
	if variant.Tracking == "serial" {
		if line.SerialID != 0 {
			serial, err := model.Query[models.InventorySerial]().WhereEq("business_id", l.Actor.Business.ID).WhereEq("variant_id", variant.ID).WhereEq("id", line.SerialID).LockForUpdate().First(ctx)
			if err != nil {
				return 0, 0, auth.DenyAsNotFound()
			}
			if receiving {
				owned, err := model.Query[models.StockBalance]().WhereEq("business_id", l.Actor.Business.ID).WhereEq("serial_id", serial.ID).Where("quantity", ">", 0).Count(ctx)
				if err != nil {
					return 0, 0, err
				}
				if owned > 0 {
					return 0, 0, Conflict("DUPLICATE_SERIAL", "This serial already has stock custody.")
				}
			}
			return 0, serial.ID, nil
		}
		if !receiving || line.SerialCode == "" {
			return 0, 0, Conflict("TRACKING_REQUIRED", "Enter a unique serial number for each unit.")
		}
		serial, created, err := model.FirstOrCreate[models.InventorySerial](ctx, db.Values{"business_id": l.Actor.Business.ID, "variant_id": variant.ID, "code": line.SerialCode}, db.Values{"id": NewID(ctx), "location_id": 0, "transit_id": 0, "bucket": "", "status": "new", "receipt_line_id": line.ID})
		if err != nil {
			return 0, 0, err
		}
		if !created {
			return 0, 0, Conflict("DUPLICATE_SERIAL", "This serial already exists. Use a linked return or correction workflow.")
		}
		return 0, serial.ID, nil
	}
	if line.LotID != 0 || line.SerialID != 0 || line.LotCode != "" || line.SerialCode != "" {
		return 0, 0, Invalid("This variant does not use lot or serial tracking.")
	}
	return 0, 0, nil
}

func SetCustody(ctx context.Context, businessID, serialID, locationID, transitID int64, bucket, status string) error {
	if serialID == 0 {
		return nil
	}
	_, err := model.Query[models.InventorySerial]().WhereEq("business_id", businessID).WhereEq("id", serialID).Update(ctx, db.Values{"location_id": locationID, "transit_id": transitID, "bucket": bucket, "status": status})
	return err
}
