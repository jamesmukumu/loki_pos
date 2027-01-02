package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var PaymentSettings = factory.New(func(fake *factory.Faker) models.PaymentSettings {
	return models.PaymentSettings{DefaultMethod: models.PaymentMethodCash, RequireManualReference: true}
})

var PaymentMethod = factory.New(func(fake *factory.Faker) models.PaymentMethod {
	return models.PaymentMethod{Method: models.PaymentMethodCash, Label: "Cash", Mode: models.PaymentModeManual, IsEnabled: true}
})

var PaymentConnection = factory.New(func(fake *factory.Faker) models.PaymentConnection {
	return models.PaymentConnection{Provider: models.PaymentProviderMPesaDaraja, Environment: models.PaymentEnvironmentTest, VerificationStatus: models.PaymentUnverified}
})
