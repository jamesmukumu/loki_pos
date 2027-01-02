package access

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

var paymentMethods = []models.PaymentMethodKind{models.PaymentMethodCash, models.PaymentMethodMPesa, models.PaymentMethodCard, models.PaymentMethodBankTransfer}
var paymentProviders = []models.PaymentProvider{models.PaymentProviderStripe, models.PaymentProviderPayPal, models.PaymentProviderPaystack, models.PaymentProviderPesapal, models.PaymentProviderMPesaDaraja, models.PaymentProviderFlutterwave, models.PaymentProviderInstasend, models.PaymentProviderOther}

type PaymentSettingsInput struct {
	DefaultMethod          models.PaymentMethodKind `json:"default_method"`
	AllowSplitPayments     bool                     `json:"allow_split_payments"`
	RequireManualReference bool                     `json:"require_manual_reference"`
}

func (f *PaymentSettingsInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.DefaultMethod, rule.Required, rule.In(paymentMethods...)))
}

func SavePaymentSettings(ctx context.Context, userID, businessID int64, form PaymentSettingsInput) error {
	if !slices.Contains(paymentMethods, form.DefaultMethod) {
		return Invalid("default_method", "Choose a supported payment method.")
	}
	return Change(ctx, userID, businessID, "payments.settings.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		enabled, err := model.Query[models.PaymentMethod]().WhereEq("business_id", businessID).WhereEq("method", form.DefaultMethod).WhereEq("is_enabled", true).Exists(ctx)
		if err != nil {
			return err
		}
		if !enabled {
			return Invalid("default_method", "Enable this payment method before making it the default.")
		}
		item, err := model.Query[models.PaymentSettings]().WhereEq("business_id", businessID).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		before := item
		item.BusinessID = businessID
		item.DefaultMethod = form.DefaultMethod
		item.AllowSplitPayments = form.AllowSplitPayments
		item.RequireManualReference = form.RequireManualReference
		item.UpdatedBy = actor.Membership.ID
		if item.ID == 0 {
			item.CreatedBy = actor.Membership.ID
			err = model.Create(ctx, &item)
		} else {
			err = model.Save(ctx, &item)
		}
		if err != nil {
			return err
		}
		return audit(ctx, actor, 0, "payment_settings.saved", "payment_settings", item.PaymentSettingsRef, "Business payment settings updated", map[string]any{"before": before, "after": item})
	})
}

type PaymentMethodInput struct {
	Method               models.PaymentMethodKind `json:"method"`
	Label                string                   `json:"label"`
	Mode                 models.PaymentMode       `json:"mode"`
	IsEnabled            bool                     `json:"is_enabled"`
	DisplayOrder         int                      `json:"display_order"`
	PaymentConnectionRef *int64                   `json:"payment_connection_ref,string"`
}

func (f *PaymentMethodInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In(paymentMethods...)),
		rule.Field(&f.Label, rule.Required, rule.Max(80)),
		rule.Field(&f.Mode, rule.Required, rule.In(models.PaymentModeManual, models.PaymentModeIntegrated)),
		rule.Field(&f.DisplayOrder, rule.Min(0)),
		rule.Field(&f.PaymentConnectionRef, rule.Min(1)),
	)
}

func SavePaymentMethod(ctx context.Context, userID, businessID int64, form PaymentMethodInput) error {
	return savePaymentMethod(ctx, userID, businessID, 0, false, form)
}

func CreatePaymentMethod(ctx context.Context, userID, businessID int64, form PaymentMethodInput) error {
	return savePaymentMethod(ctx, userID, businessID, 0, true, form)
}

func UpdatePaymentMethod(ctx context.Context, userID, businessID, ref int64, form PaymentMethodInput) error {
	return savePaymentMethod(ctx, userID, businessID, ref, false, form)
}

func savePaymentMethod(ctx context.Context, userID, businessID, ref int64, createOnly bool, form PaymentMethodInput) error {
	form.Label = strings.TrimSpace(form.Label)
	if !slices.Contains(paymentMethods, form.Method) {
		return Invalid("method", "Choose a supported payment method.")
	}
	if form.Label == "" || len(form.Label) > 80 {
		return Invalid("label", "Enter a label of up to 80 characters.")
	}
	if form.DisplayOrder < 0 {
		return Invalid("display_order", "Enter a nonnegative display order.")
	}
	if !slices.Contains([]models.PaymentMode{models.PaymentModeManual, models.PaymentModeIntegrated}, form.Mode) || form.Method == models.PaymentMethodCash && form.Mode != models.PaymentModeManual {
		return Invalid("mode", "Choose a supported collection mode; cash must be recorded manually.")
	}
	if form.Mode == models.PaymentModeManual && form.PaymentConnectionRef != nil || form.Mode == models.PaymentModeIntegrated && form.PaymentConnectionRef == nil {
		return Invalid("payment_connection_ref", "Only integrated payment methods require a provider connection.")
	}
	return Change(ctx, userID, businessID, "payments.settings.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		if form.PaymentConnectionRef != nil {
			connection, err := model.Query[models.PaymentConnection]().WhereEq("business_id", businessID).WhereEq("payment_connection_ref", *form.PaymentConnectionRef).First(ctx)
			if db.IsNotFound(err) {
				return auth.DenyAsNotFound()
			}
			if err != nil {
				return err
			}
			if form.IsEnabled && (!connection.IsActive || connection.VerificationStatus != models.PaymentVerified) {
				return Invalid("payment_connection_ref", "Verify and activate the connection before enabling this method.")
			}
		}
		if !form.IsEnabled {
			isDefault, err := model.Query[models.PaymentSettings]().WhereEq("business_id", businessID).WhereEq("default_method", form.Method).Exists(ctx)
			if err != nil {
				return err
			}
			if isDefault {
				return Invalid("is_enabled", "Choose another default payment method before disabling this one.")
			}
		}
		item, err := model.Query[models.PaymentMethod]().WhereEq("business_id", businessID).WhereEq("method", form.Method).WhereEqIf(ref > 0, "payment_method_ref", ref).First(ctx)
		if ref > 0 && db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		}
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if createOnly && err == nil {
			return Invalid("method", "This payment method is already configured. Edit it instead.")
		}
		before := item
		item.BusinessID, item.Method, item.Label = businessID, form.Method, form.Label
		item.Mode, item.IsEnabled, item.DisplayOrder = form.Mode, form.IsEnabled, form.DisplayOrder
		item.PaymentConnectionRef, item.UpdatedBy = form.PaymentConnectionRef, actor.Membership.ID
		if item.ID == 0 {
			item.CreatedBy = actor.Membership.ID
			err = model.Create(ctx, &item)
		} else {
			err = model.Save(ctx, &item)
		}
		if err != nil {
			return err
		}
		return audit(ctx, actor, 0, "payment_method.saved", "payment_method", item.PaymentMethodRef, "Business payment method updated", map[string]any{"before": before, "after": item})
	})
}

type PaymentConnectionInput struct {
	Provider    models.PaymentProvider    `json:"provider"`
	MerchantRef string                    `json:"merchant_ref"`
	Environment models.PaymentEnvironment `json:"environment"`
	Credentials map[string]string         `json:"credentials"`
}

func (f *PaymentConnectionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Provider, rule.Required, rule.In(paymentProviders...)),
		rule.Field(&f.Environment, rule.Required, rule.In(models.PaymentEnvironmentTest, models.PaymentEnvironmentLive)),
		rule.Field(&f.MerchantRef, rule.Max(100)),
		rule.Field(&f.Credentials, rule.Max(20)),
	)
}

func SavePaymentConnection(ctx context.Context, userID, businessID int64, form PaymentConnectionInput) error {
	return savePaymentConnection(ctx, userID, businessID, 0, false, form)
}

func CreatePaymentConnection(ctx context.Context, userID, businessID int64, form PaymentConnectionInput) error {
	return savePaymentConnection(ctx, userID, businessID, 0, true, form)
}

func UpdatePaymentConnection(ctx context.Context, userID, businessID, ref int64, form PaymentConnectionInput) error {
	return savePaymentConnection(ctx, userID, businessID, ref, false, form)
}

func savePaymentConnection(ctx context.Context, userID, businessID, ref int64, createOnly bool, form PaymentConnectionInput) error {
	form.MerchantRef = strings.TrimSpace(form.MerchantRef)
	if !slices.Contains(paymentProviders, form.Provider) {
		return Invalid("provider", "Choose a supported provider.")
	}
	if !slices.Contains([]models.PaymentEnvironment{models.PaymentEnvironmentTest, models.PaymentEnvironmentLive}, form.Environment) {
		return Invalid("environment", "Choose test or live mode.")
	}
	if len(form.MerchantRef) > 100 {
		return Invalid("merchant_ref", "Enter a merchant reference of up to 100 characters.")
	}
	return Change(ctx, userID, businessID, "payments.settings.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		item, err := model.Query[models.PaymentConnection]().WhereEq("business_id", businessID).WhereEq("provider", form.Provider).WhereEqIf(ref > 0, "payment_connection_ref", ref).First(ctx)
		if ref > 0 && db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		}
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if createOnly && err == nil {
			return Invalid("provider", "This provider is already configured. Edit it instead.")
		}
		before := item
		changed := item.ID == 0 || item.MerchantRef != form.MerchantRef || item.Environment != form.Environment || form.Credentials != nil
		item.BusinessID, item.Provider = businessID, form.Provider
		item.MerchantRef, item.Environment = form.MerchantRef, form.Environment
		item.UpdatedBy = actor.Membership.ID
		if form.Credentials != nil {
			credentials := crypt.NewEncrypted(form.Credentials)
			item.Credentials = &credentials
		}
		if changed {
			inUse, err := model.Query[models.PaymentMethod]().WhereEq("business_id", businessID).WhereEq("payment_connection_ref", item.PaymentConnectionRef).WhereEq("is_enabled", true).Exists(ctx)
			if err != nil {
				return err
			}
			if inUse {
				return Invalid("provider", "Disable payment methods using this connection before changing it.")
			}
			item.IsActive, item.VerificationStatus, item.LastCheckedAt = false, models.PaymentUnverified, nil
		}
		if item.ID == 0 {
			item.CreatedBy = actor.Membership.ID
			err = model.Create(ctx, &item)
		} else {
			err = model.Save(ctx, &item)
		}
		if err != nil {
			return err
		}
		return audit(ctx, actor, 0, "payment_connection.saved", "payment_connection", item.PaymentConnectionRef, "Business payment connection updated", map[string]any{"before": before, "after": item, "credentials_changed": form.Credentials != nil})
	})
}

func DeletePaymentSettings(ctx context.Context, userID, businessID int64) error {
	return Change(ctx, userID, businessID, "payments.settings.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		item, err := model.Query[models.PaymentSettings]().WhereEq("business_id", businessID).First(ctx)
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, &item); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "payment_settings.deleted", "payment_settings", item.PaymentSettingsRef, "Business payment preferences reset", map[string]any{"before": item})
	})
}

func DeletePaymentMethod(ctx context.Context, userID, businessID, ref int64) error {
	return Change(ctx, userID, businessID, "payments.settings.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		item, err := model.Query[models.PaymentMethod]().WhereEq("business_id", businessID).WhereEq("payment_method_ref", ref).First(ctx)
		if err != nil {
			return err
		}
		isDefault, err := model.Query[models.PaymentSettings]().WhereEq("business_id", businessID).WhereEq("default_method", item.Method).Exists(ctx)
		if err != nil {
			return err
		}
		if isDefault {
			return Invalid("method", "Choose another default payment method before deleting this one.")
		}
		if err := model.Delete(ctx, &item); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "payment_method.deleted", "payment_method", item.PaymentMethodRef, "Business payment method deleted", map[string]any{"before": item})
	})
}

func DeletePaymentConnection(ctx context.Context, userID, businessID, ref int64) error {
	return Change(ctx, userID, businessID, "payments.settings.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		item, err := model.Query[models.PaymentConnection]().WhereEq("business_id", businessID).WhereEq("payment_connection_ref", ref).First(ctx)
		if err != nil {
			return err
		}
		inUse, err := model.Query[models.PaymentMethod]().WhereEq("business_id", businessID).WhereEq("payment_connection_ref", ref).Exists(ctx)
		if err != nil {
			return err
		}
		if inUse {
			return Invalid("provider", "Detach payment methods using this connection before deleting it.")
		}
		if err := model.Delete(ctx, &item); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "payment_connection.deleted", "payment_connection", ref, "Business payment connection deleted", map[string]any{"before": item})
	})
}
