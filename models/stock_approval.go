package models

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"go.laravel.com/model"
)

func StockApprovalHash(ctx context.Context, doc StockDocument) (string, error) {
	lines, err := model.Query[StockDocumentLine]().WhereEq("business_id", doc.BusinessID).WhereEq("document_id", doc.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return "", err
	}
	type line struct {
		ID, VariantID, SourceLineID, ConversionID, LocationID, DestinationLocationID, LotID, SerialID                                                int64
		Quantity, Accepted, Quarantined, Rejected, UnitCost, LandedCost, TaxRate, Counted, SKU, LotCode, SerialCode, ExpiresOn, Bucket, TargetBucket string
	}
	items := make([]line, 0, len(lines))
	for _, item := range lines {
		items = append(items, line{item.ID, item.VariantID, item.SourceLineID, item.ConversionID, item.LocationID, item.DestinationLocationID, item.LotID, item.SerialID, item.Quantity.String(), item.Accepted.String(), item.Quarantined.String(), item.Rejected.String(), item.UnitCost.String(), item.LandedCost.String(), item.TaxRate.String(), item.CountedQuantity.String(), item.SKU, item.LotCode, item.SerialCode, item.ExpiresOn, item.Bucket, item.TargetBucket})
	}
	data, err := json.Marshal(struct {
		Kind                                                                                   string
		Branch, Destination, Location, DestinationLocation, Supplier, Parent, Revision, Amount int64
		Reason, Date                                                                           string
		Lines                                                                                  []line
	}{doc.Kind, doc.BranchID, doc.DestinationBranchID, doc.LocationID, doc.DestinationLocationID, doc.SupplierID, doc.ParentID, doc.CommercialRevision, doc.AmountMinor, doc.Reason, doc.DocumentDate, items})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
