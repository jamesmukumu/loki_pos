package models

import (
	"context"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/model"

	"app/services"
)

type PaymentMethodKind string

const (
	PaymentMethodCash         PaymentMethodKind = "cash"
	PaymentMethodMPesa        PaymentMethodKind = "mpesa"
	PaymentMethodCard         PaymentMethodKind = "card"
	PaymentMethodBankTransfer PaymentMethodKind = "bank_transfer"
)

type PaymentProvider string

const (
	PaymentProviderStripe      PaymentProvider = "stripe"
	PaymentProviderPayPal      PaymentProvider = "paypal"
	PaymentProviderPaystack    PaymentProvider = "paystack"
	PaymentProviderPesapal     PaymentProvider = "pesapal"
	PaymentProviderMPesaDaraja PaymentProvider = "mpesa-daraja"
	PaymentProviderFlutterwave PaymentProvider = "flutterwave"
	PaymentProviderInstasend   PaymentProvider = "instasend"
	PaymentProviderOther       PaymentProvider = "other"
)

type PaymentMode string

const (
	PaymentModeManual     PaymentMode = "manual"
	PaymentModeIntegrated PaymentMode = "integrated"
)

type PaymentEnvironment string

const (
	PaymentEnvironmentTest PaymentEnvironment = "test"
	PaymentEnvironmentLive PaymentEnvironment = "live"
)

type PaymentVerificationStatus string

const (
	PaymentUnverified         PaymentVerificationStatus = "unverified"
	PaymentVerified           PaymentVerificationStatus = "verified"
	PaymentVerificationFailed PaymentVerificationStatus = "failed"
)

type PaymentSettings struct {
	model.Model
	ID                     int64             `json:"id,string"`
	PaymentSettingsRef     int64             `json:"payment_settings_ref,string"`
	BusinessID             int64             `json:"business_id,string"`
	DefaultMethod          PaymentMethodKind `json:"default_method"`
	AllowSplitPayments     bool              `json:"allow_split_payments"`
	RequireManualReference bool              `json:"require_manual_reference"`
	CreatedBy              int64             `json:"created_by,string"`
	UpdatedBy              int64             `json:"updated_by,string"`
	CreatedAt              time.Time         `json:"created_at"`
	UpdatedAt              time.Time         `json:"updated_at"`
}

func (*PaymentSettings) TableName() string { return "payment_settings" }

func (record *PaymentSettings) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	if record.PaymentSettingsRef == 0 {
		record.PaymentSettingsRef = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type PaymentMethod struct {
	model.Model
	ID                   int64             `json:"id,string"`
	PaymentMethodRef     int64             `json:"payment_method_ref,string"`
	BusinessID           int64             `json:"business_id,string"`
	Method               PaymentMethodKind `json:"method"`
	Label                string            `json:"label"`
	Mode                 PaymentMode       `json:"mode"`
	IsEnabled            bool              `json:"is_enabled"`
	DisplayOrder         int               `json:"display_order"`
	PaymentConnectionRef *int64            `json:"payment_connection_ref,string"`
	CreatedBy            int64             `json:"created_by,string"`
	UpdatedBy            int64             `json:"updated_by,string"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
}

func (record *PaymentMethod) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	if record.PaymentMethodRef == 0 {
		record.PaymentMethodRef = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type PaymentConnection struct {
	model.Model
	ID                   int64                               `json:"id,string"`
	PaymentConnectionRef int64                               `json:"payment_connection_ref,string"`
	BusinessID           int64                               `json:"business_id,string"`
	Provider             PaymentProvider                     `json:"provider"`
	MerchantRef          string                              `json:"merchant_ref"`
	Environment          PaymentEnvironment                  `json:"environment"`
	Credentials          *crypt.Encrypted[map[string]string] `json:"-"`
	IsActive             bool                                `json:"is_active"`
	VerificationStatus   PaymentVerificationStatus           `json:"verification_status"`
	LastCheckedAt        *time.Time                          `json:"last_checked_at"`
	CreatedBy            int64                               `json:"created_by,string"`
	UpdatedBy            int64                               `json:"updated_by,string"`
	CreatedAt            time.Time                           `json:"created_at"`
	UpdatedAt            time.Time                           `json:"updated_at"`
}

func (record *PaymentConnection) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	if record.PaymentConnectionRef == 0 {
		record.PaymentConnectionRef = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
