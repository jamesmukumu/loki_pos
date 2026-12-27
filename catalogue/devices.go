package catalogue

import (
	"context"
	"encoding/json"
	"strings"

	"app/models"
	"app/stock"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type ScannerInput struct {
	BranchID        int64    `json:"branch_id,string"`
	Name            string   `json:"name"`
	Mode            string   `json:"mode"`
	Locale          string   `json:"locale"`
	Suffix          string   `json:"suffix"`
	Prefix          string   `json:"prefix"`
	Formats         []string `json:"formats"`
	ParserID        int64    `json:"parser_id,string"`
	LabelTemplateID int64    `json:"label_template_id,string"`
	Revision        int64    `json:"revision"`
	Certification   string   `json:"certification"`
}

func SaveScanner(ctx context.Context, userID, businessID, id int64, form ScannerInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "devices.manage", form.BranchID, "devices.save", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if len(form.Name) == 0 || len(form.Name) > 120 || len(form.Locale) > 32 || len(form.Prefix) > 32 || (form.Suffix != "Enter" && form.Suffix != "Tab") || (form.Mode != "hid" && form.Mode != "camera" && form.Mode != "manual") {
			return stock.Result{}, stock.Invalid("Check device name, input mode, locale and Enter/Tab suffix.")
		}
		if form.BranchID != 0 {
			if _, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", form.BranchID).WhereEq("status", "active").First(ctx); err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
		}
		if form.ParserID != 0 {
			if _, err := model.Query[models.BarcodeParser]().WhereEq("business_id", businessID).WhereEq("id", form.ParserID).WhereEq("enabled", true).First(ctx); err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
		}
		if form.LabelTemplateID != 0 {
			if _, err := model.Query[models.LabelTemplate]().WhereEq("business_id", businessID).WhereEq("id", form.LabelTemplateID).First(ctx); err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
		}
		for _, format := range form.Formats {
			if format != "EAN8" && format != "EAN13" && format != "UPCA" && format != "CODE128" {
				return stock.Result{}, stock.Invalid("Unsupported symbology.")
			}
		}
		item := models.ScannerProfile{BusinessID: businessID, Revision: 1}
		if id != 0 {
			var err error
			item, err = model.Query[models.ScannerProfile]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
			if item.BranchID != form.BranchID {
				return stock.Result{}, stock.Invalid("Device scope cannot be changed.")
			}
			if item.Revision != form.Revision {
				return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Device profile changed.")
			}
			item.Revision++
		}
		item.Name = form.Name
		item.BranchID = form.BranchID
		item.Mode = form.Mode
		item.Locale = form.Locale
		item.Prefix = form.Prefix
		item.Suffix = form.Suffix
		formats, _ := json.Marshal(form.Formats)
		item.Formats = string(formats)
		item.ParserID = form.ParserID
		item.LabelTemplateID = form.LabelTemplateID
		item.Certification = form.Certification
		item.Certified = false
		if form.Certification != "" {
			var proof map[string]string
			if err := json.Unmarshal([]byte(form.Certification), &proof); err != nil {
				return stock.Result{}, stock.Invalid("Certification must be a JSON record of physical test results.")
			}
			for _, key := range []string{"model", "os", "browser", "leading_zeroes", "punctuation", "rapid_scans", "repeated_codes", "reconnect", "printed_scan", "manual_fallback"} {
				if strings.TrimSpace(proof[key]) == "" {
					return stock.Result{}, stock.Invalid("Certification needs model, OS/browser and all physical scan/print test results.")
				}
			}
			item.Certified = true
		}
		var saveErr error
		if item.ID == 0 {
			saveErr = model.Create(ctx, &item)
		} else {
			saveErr = model.Save(ctx, &item)
		}
		if err := saveErr; err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, form.BranchID, "device.profile_saved", "scanner_profile", item.ID, "Scanner input profile updated", map[string]any{"certified": item.Certified, "scope": stock.Ref(item.BranchID)}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: "saved", Revision: item.Revision}, nil
	})
}

type ParserFixture struct {
	Raw      string `json:"raw"`
	SKU      string `json:"sku"`
	Quantity string `json:"quantity"`
}
type ParserInput struct {
	Name           string          `json:"name"`
	Prefix         string          `json:"prefix"`
	VariantStart   int             `json:"variant_start"`
	VariantLength  int             `json:"variant_length"`
	QuantityStart  int             `json:"quantity_start"`
	QuantityLength int             `json:"quantity_length"`
	DecimalPlaces  int             `json:"decimal_places"`
	Enabled        bool            `json:"enabled"`
	Fixtures       []ParserFixture `json:"fixtures"`
	Revision       int64           `json:"revision"`
}

func SaveParser(ctx context.Context, userID, businessID, id int64, form ParserInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "devices.manage", 0, "barcode.parser", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.identifiers.manage", 0) {
			return stock.Result{}, auth.Deny("Business identifier permission is required to edit parser mappings.")
		}
		if len(form.Name) == 0 || len(form.Name) > 120 || len(form.Prefix) < 1 || len(form.Prefix) > 16 || form.VariantStart < len(form.Prefix) || form.VariantLength < 1 || form.VariantLength > 64 || form.QuantityStart < 0 || form.QuantityLength < 1 || form.QuantityLength > 12 || form.DecimalPlaces < 0 || form.DecimalPlaces > 6 || form.VariantStart+form.VariantLength > 128 || form.QuantityStart+form.QuantityLength > 128 {
			return stock.Result{}, stock.Invalid("Parser ranges or precision are invalid.")
		}
		if form.VariantStart < form.QuantityStart+form.QuantityLength && form.QuantityStart < form.VariantStart+form.VariantLength {
			return stock.Result{}, stock.Invalid("SKU and quantity fields must not overlap.")
		}
		other, err := model.Query[models.BarcodeParser]().WhereEq("business_id", businessID).Where("id", "!=", id).Get(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		for _, profile := range other {
			if strings.HasPrefix(profile.Prefix, form.Prefix) || strings.HasPrefix(form.Prefix, profile.Prefix) {
				return stock.Result{}, stock.Conflict("AMBIGUOUS_CODE", "Parser prefix overlaps another profile.")
			}
		}
		codes, err := model.Query[models.Barcode]().WhereEq("business_id", businessID).WhereEq("status", "active").WhereLike("value", form.Prefix+"%", false).Count(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if codes > 0 {
			return stock.Result{}, stock.Conflict("AMBIGUOUS_CODE", "Prefix overlaps existing exact barcode assignments.")
		}
		item := models.BarcodeParser{BusinessID: businessID, Revision: 1, Mode: "weight"}
		if id != 0 {
			item, err = model.Query[models.BarcodeParser]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
			if err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
			if item.Revision != form.Revision {
				return stock.Result{}, stock.Conflict("REVISION_CONFLICT", "Parser changed.")
			}
			item.Revision++
		}
		item.Name = form.Name
		item.Prefix = form.Prefix
		item.VariantStart = form.VariantStart
		item.VariantLength = form.VariantLength
		item.QuantityStart = form.QuantityStart
		item.QuantityLength = form.QuantityLength
		item.DecimalPlaces = form.DecimalPlaces
		fixtures, _ := json.Marshal(form.Fixtures)
		item.Fixtures = string(fixtures)
		item.Enabled = false
		var saveErr error
		if item.ID == 0 {
			saveErr = model.Create(ctx, &item)
		} else {
			saveErr = model.Save(ctx, &item)
		}
		if err := saveErr; err != nil {
			return stock.Result{}, err
		}
		if form.Enabled {
			if len(form.Fixtures) < 2 || len(form.Fixtures) > 30 {
				return stock.Result{}, stock.Invalid("At least two expected-output fixtures are required to enable a weight parser.")
			}
			item.Enabled = true
			var saveErr error
			if item.ID == 0 {
				saveErr = model.Create(ctx, &item)
			} else {
				saveErr = model.Save(ctx, &item)
			}
			if err := saveErr; err != nil {
				return stock.Result{}, err
			}
			for _, fixture := range form.Fixtures {
				if !strings.HasPrefix(fixture.Raw, item.Prefix) {
					return stock.Result{}, stock.Invalid("Fixture does not match the parser prefix.")
				}
				result, err := resolveVariable(ctx, actor, ScanInput{Context: "lookup"}, fixture.Raw)
				if err != nil {
					return stock.Result{}, err
				}
				expected, err := stock.Q(fixture.Quantity)
				if err != nil {
					return stock.Result{}, err
				}
				actual, err := stock.Q(result.Quantity)
				if err != nil || result.SKU != fixture.SKU || !actual.Equal(expected) {
					return stock.Result{}, stock.Invalid("A parser fixture does not produce its declared SKU and quantity.")
				}
			}
		}
		if err := stock.Audit(ctx, actor, 0, "barcode.parser_saved", "barcode_parser", item.ID, "Explicit parser profile and fixtures updated", map[string]any{"enabled": item.Enabled, "revision": item.Revision}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: "saved", Revision: item.Revision}, nil
	})
}

type AssortmentInput struct {
	BranchID     int64  `json:"branch_id,string"`
	VariantID    int64  `json:"variant_id,string"`
	Enabled      bool   `json:"enabled"`
	Minimum      string `json:"minimum"`
	Maximum      string `json:"maximum"`
	SafetyStock  string `json:"safety_stock"`
	SupplierID   int64  `json:"supplier_id,string"`
	LeadTimeDays int    `json:"lead_time_days"`
}

func SaveAssortment(ctx context.Context, userID, businessID int64, form AssortmentInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "catalogue.manage", 0, "catalogue.assortment", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if _, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", form.BranchID).First(ctx); err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		if _, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", form.VariantID).LockForUpdate().First(ctx); err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		if form.SupplierID != 0 {
			if _, err := model.Query[models.Supplier]().WhereEq("business_id", businessID).WhereEq("id", form.SupplierID).First(ctx); err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
		}
		minimum, err := stock.Q(form.Minimum)
		if err != nil || minimum.Sign() < 0 {
			return stock.Result{}, stock.Invalid("Minimum must be nonnegative.")
		}
		maximum, err := stock.Q(form.Maximum)
		if err != nil || maximum.Cmp(minimum) < 0 {
			return stock.Result{}, stock.Invalid("Maximum must be at least minimum.")
		}
		safety, err := stock.Q(form.SafetyStock)
		if err != nil || safety.Sign() < 0 || form.LeadTimeDays < 0 || form.LeadTimeDays > 3650 {
			return stock.Result{}, stock.Invalid("Safety stock or lead time is invalid.")
		}
		item, _, err := model.UpdateOrCreate[models.BranchAssortment](ctx, db.Values{"business_id": businessID, "branch_id": form.BranchID, "variant_id": form.VariantID}, db.Values{"enabled": form.Enabled, "minimum": minimum, "maximum": maximum, "safety_stock": safety, "supplier_id": form.SupplierID, "lead_time_days": form.LeadTimeDays})
		if err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, form.BranchID, "catalogue.assortment_saved", "branch_assortment", item.ID, "Branch assortment updated", form); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: "saved"}, nil
	})
}
