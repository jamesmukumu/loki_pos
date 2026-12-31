package sales

import (
	"app/credit"
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"strings"
)

type LineInput struct {
	VariantID      int64  `json:"variant_id,string"`
	ConversionID   int64  `json:"conversion_id,string"`
	LotID          int64  `json:"lot_id,string"`
	SerialID       int64  `json:"serial_id,string"`
	Quantity       string `json:"quantity"`
	UnitPriceMinor int64  `json:"unit_price_minor,string"`
	DiscountMinor  int64  `json:"discount_minor,string"`
	TaxRate        string `json:"tax_rate"`
}
type Input struct {
	OrderDiscountMinor int64       `json:"order_discount_minor,string"`
	BranchID           int64       `json:"branch_id,string"`
	LocationID         int64       `json:"location_id,string"`
	CustomerID         int64       `json:"customer_id,string"`
	CreditMinor        int64       `json:"credit_minor,string"`
	DepositMinor       int64       `json:"deposit_minor,string"`
	Lines              []LineInput `json:"lines"`
}

func Create(ctx context.Context, userID, businessID int64, key string, f Input) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	if len(f.Lines) == 0 || len(f.Lines) > 100 || f.CreditMinor < 0 || f.DepositMinor < 0 || f.OrderDiscountMinor < 0 {
		return stock.Result{}, stock.Invalid("Enter 1–100 sale lines and nonnegative settlement amounts.")
	}
	return stock.Change(ctx, userID, businessID, "sales.fulfill", f.BranchID, "sale.create", key, f, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		location, err := model.Query[models.Location]().WhereEq("business_id", businessID).WhereEq("branch_id", f.BranchID).WhereEq("id", f.LocationID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		branch, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", location.BranchID).First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if f.CustomerID != 0 {
			c, err := credit.Customer(ctx, actor, f.CustomerID, f.BranchID)
			if err != nil {
				return stock.Result{}, err
			}
			if c.Status != "active" {
				return stock.Result{}, stock.Invalid("Customer is suspended.")
			}
		}
		if (f.CreditMinor > 0 || f.DepositMinor > 0) && (f.CustomerID == 0 || !actor.Can("credit.issue", f.BranchID)) {
			return stock.Result{}, auth.Deny("A named customer and credit permission are required.")
		}
		sale := models.Sale{ID: stock.NewID(ctx), BusinessID: businessID, BranchID: f.BranchID, LocationID: f.LocationID, CustomerID: f.CustomerID, Status: "draft", Revision: 1, CreatedBy: actor.Membership.ID, CreditMinor: f.CreditMinor, DepositMinor: f.DepositMinor, Currency: actor.Business.Currency, DocumentDate: stock.Today(ctx, branch.Timezone)}
		sale.Reference = "SALE-" + stock.Ref(sale.ID)
		lines := []models.SaleLine{}
		mirrors := []models.StockDocumentLine{}
		for _, input := range f.Lines {
			variant, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", input.VariantID).WhereEq("status", "active").First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			product, err := model.Query[models.Product]().WhereEq("business_id", businessID).WhereEq("id", variant.ProductID).WhereEq("status", "active").First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", variant.ID).WhereEq("id", input.ConversionID).First(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			disabled, err := model.Query[models.BranchAssortment]().WhereEq("business_id", businessID).WhereEq("branch_id", f.BranchID).WhereEq("variant_id", variant.ID).WhereEq("enabled", false).Count(ctx)
			if err != nil {
				return stock.Result{}, err
			}
			if disabled > 0 || conversion.Status != "active" {
				return stock.Result{}, stock.Invalid("This product or pack is unavailable at the selected branch.")
			}
			quantity, err := stock.Q(input.Quantity)
			if err != nil || quantity.Sign() <= 0 || input.UnitPriceMinor < 0 || input.DiscountMinor < 0 {
				return stock.Result{}, stock.Invalid("Enter a positive quantity and nonnegative price/discount.")
			}
			base := quantity.Mul(conversion.Factor)
			if err := stock.ValidateQuantity(ctx, variant, base); err != nil {
				return stock.Result{}, err
			}
			if variant.Tracking == "serial" && (!base.Equal(numeric.FromInt(1)) || input.SerialID == 0) {
				return stock.Result{}, stock.Invalid("Select each serial on its own sale line.")
			}
			if variant.Tracking == "none" && (input.SerialID != 0 || input.LotID != 0) || variant.Tracking == "lot" && input.SerialID != 0 {
				return stock.Result{}, stock.Invalid("Tracking does not match this variant.")
			}
			tax := numeric.Decimal{}
			if strings.TrimSpace(input.TaxRate) != "" {
				tax, err = stock.Q(input.TaxRate)
				if err != nil || tax.Sign() < 0 || tax.Cmp(numeric.FromInt(100)) > 0 {
					return stock.Result{}, stock.Invalid("Tax rate must be between zero and 100.")
				}
			}
			gross := quantity.Mul(numeric.FromInt(input.UnitPriceMinor)).Round(0)
			net := gross.Sub(numeric.FromInt(input.DiscountMinor))
			if net.Sign() < 0 {
				return stock.Result{}, stock.Invalid("Discount exceeds line value.")
			}
			netMinor, err := credit.Minor(net)
			if err != nil {
				return stock.Result{}, err
			}
			taxMinor, err := credit.Minor(net.Mul(tax).Div(numeric.FromInt(100), 0))
			if err != nil {
				return stock.Result{}, err
			}
			total, err := credit.Minor(net.Add(numeric.FromInt(taxMinor)))
			if err != nil {
				return stock.Result{}, err
			}
			sale.TotalMinor, err = credit.Minor(numeric.FromInt(sale.TotalMinor).Add(numeric.FromInt(total)))
			if err != nil {
				return stock.Result{}, err
			}
			line := models.SaleLine{ID: stock.NewID(ctx), BusinessID: businessID, SaleID: sale.ID, VariantID: variant.ID, ConversionID: conversion.ID, LotID: input.LotID, SerialID: input.SerialID, SKU: variant.SKU, Name: product.Name + " / " + variant.Name, CategoryID: product.CategoryID, Quantity: base, UnitPriceMinor: input.UnitPriceMinor, DiscountMinor: input.DiscountMinor, TaxRate: tax, NetMinor: netMinor, TaxMinor: taxMinor, TotalMinor: total}
			lines = append(lines, line)
			mirrors = append(mirrors, models.StockDocumentLine{ID: line.ID, BusinessID: businessID, DocumentID: sale.ID, VariantID: variant.ID, ConversionID: conversion.ID, Factor: conversion.Factor, LocationID: f.LocationID, LotID: line.LotID, SerialID: line.SerialID, Quantity: base, SKU: line.SKU, Name: line.Name, Bucket: "sellable"})
		}
		if f.OrderDiscountMinor > 0 {
			weights := numeric.Decimal{}
			for _, line := range lines {
				weights = weights.Add(numeric.FromInt(line.NetMinor).Add(numeric.FromInt(line.DiscountMinor)))
			}
			if weights.Sign() <= 0 {
				return stock.Result{}, stock.Invalid("An order discount requires a positive merchandise value.")
			}
			var allocated int64
			sale.TotalMinor = 0
			for i := range lines {
				line := &lines[i]
				part, err := credit.Minor(numeric.FromInt(f.OrderDiscountMinor).Mul(numeric.FromInt(line.NetMinor).Add(numeric.FromInt(line.DiscountMinor))).Div(weights, 0))
				if err != nil {
					return stock.Result{}, err
				}
				if i == len(lines)-1 {
					part = f.OrderDiscountMinor - allocated
				}
				if part < 0 || part > line.NetMinor {
					return stock.Result{}, stock.Invalid("Order discount exceeds a line's remaining merchandise value.")
				}
				allocated += part
				line.DiscountMinor += part
				line.NetMinor -= part
				line.TaxMinor, err = credit.Minor(numeric.FromInt(line.NetMinor).Mul(line.TaxRate).Div(numeric.FromInt(100), 0))
				if err != nil {
					return stock.Result{}, err
				}
				line.TotalMinor, err = credit.Minor(numeric.FromInt(line.NetMinor).Add(numeric.FromInt(line.TaxMinor)))
				if err != nil {
					return stock.Result{}, err
				}
				sale.TotalMinor, err = credit.Minor(numeric.FromInt(sale.TotalMinor).Add(numeric.FromInt(line.TotalMinor)))
				if err != nil {
					return stock.Result{}, err
				}
			}
		}
		cash := numeric.FromInt(sale.TotalMinor).Sub(numeric.FromInt(f.CreditMinor)).Sub(numeric.FromInt(f.DepositMinor))
		if cash.Sign() < 0 {
			return stock.Result{}, stock.Invalid("Credit and deposit exceed the sale total.")
		}
		sale.PaidMinor, err = credit.Minor(cash)
		if err != nil {
			return stock.Result{}, err
		}
		doc := models.StockDocument{ID: sale.ID, BusinessID: businessID, Kind: "sale_order", Reference: sale.Reference, Status: "draft", Revision: 1, BranchID: f.BranchID, LocationID: f.LocationID, CreatedBy: actor.Membership.ID, UpdatedBy: actor.Membership.ID, Reason: "Recorded sale", Currency: sale.Currency}
		if err := model.Create(ctx, &doc); err != nil {
			return stock.Result{}, err
		}
		if err := model.Create(ctx, &sale); err != nil {
			return stock.Result{}, err
		}
		for i := range lines {
			if err := model.Create(ctx, &lines[i]); err != nil {
				return stock.Result{}, err
			}
			if err := model.Create(ctx, &mirrors[i]); err != nil {
				return stock.Result{}, err
			}
		}
		err = stock.Audit(ctx, actor, f.BranchID, "sale.created", "sale", sale.ID, "Recorded sale", map[string]any{"total_minor": stock.Ref(sale.TotalMinor)})
		return stock.Result{DocumentID: sale.ID, Revision: sale.Revision, State: sale.Status}, err
	})
}
func Find(ctx context.Context, businessID, id int64, lock bool) (models.Sale, error) {
	q := model.Query[models.Sale]().WhereEq("business_id", businessID).WhereEq("id", id)
	if lock {
		q = q.LockForUpdate()
	}
	return q.First(ctx)
}
func Lines(ctx context.Context, businessID, id int64) ([]models.SaleLine, error) {
	return model.Query[models.SaleLine]().WhereEq("business_id", businessID).WhereEq("sale_id", id).OrderBy("id").Get(ctx)
}
func remainingHold(ctx context.Context, businessID, id int64) (models.CreditHold, error) {
	return model.Query[models.CreditHold]().WhereEq("business_id", businessID).WhereEq("sale_id", id).LockForUpdate().First(ctx)
}
func clearHold(ctx context.Context, account *models.CreditAccount, hold *models.CreditHold) error {
	if hold.Status != "active" {
		return nil
	}
	account.HeldMinor -= hold.RemainingMinor
	account.HeldDepositMinor -= hold.RemainingDepositMinor
	if account.HeldMinor < 0 || account.HeldDepositMinor < 0 {
		return stock.Conflict("HOLD_CONFLICT", "Customer holds do not reconcile.")
	}
	hold.RemainingMinor = 0
	hold.RemainingDepositMinor = 0
	hold.Status = "released"
	if err := model.Save(ctx, hold); err != nil {
		return err
	}
	return model.Save(ctx, account)
}
