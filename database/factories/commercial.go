package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var Customer = factory.New(func(fake *factory.Faker) models.Customer { return models.Customer{} })
var CreditAccount = factory.New(func(fake *factory.Faker) models.CreditAccount { return models.CreditAccount{} })
var CreditHold = factory.New(func(fake *factory.Faker) models.CreditHold { return models.CreditHold{} })
var CustomerInvoice = factory.New(func(fake *factory.Faker) models.CustomerInvoice { return models.CustomerInvoice{} })
var CustomerReceipt = factory.New(func(fake *factory.Faker) models.CustomerReceipt { return models.CustomerReceipt{} })
var ReceiptAllocation = factory.New(func(fake *factory.Faker) models.ReceiptAllocation { return models.ReceiptAllocation{} })
var ReceivableEntry = factory.New(func(fake *factory.Faker) models.ReceivableEntry { return models.ReceivableEntry{} })
var CustomerDepositEntry = factory.New(func(fake *factory.Faker) models.CustomerDepositEntry { return models.CustomerDepositEntry{} })
var CreditAdjustment = factory.New(func(fake *factory.Faker) models.CreditAdjustment { return models.CreditAdjustment{} })
var Sale = factory.New(func(fake *factory.Faker) models.Sale { return models.Sale{} })
var SaleLine = factory.New(func(fake *factory.Faker) models.SaleLine { return models.SaleLine{} })
var SaleFulfillment = factory.New(func(fake *factory.Faker) models.SaleFulfillment { return models.SaleFulfillment{} })
var SaleReturn = factory.New(func(fake *factory.Faker) models.SaleReturn { return models.SaleReturn{} })
var SupplierInvoice = factory.New(func(fake *factory.Faker) models.SupplierInvoice { return models.SupplierInvoice{} })
var SupplierInvoiceLine = factory.New(func(fake *factory.Faker) models.SupplierInvoiceLine { return models.SupplierInvoiceLine{} })
var SupplierPayment = factory.New(func(fake *factory.Faker) models.SupplierPayment { return models.SupplierPayment{} })
var SupplierAllocation = factory.New(func(fake *factory.Faker) models.SupplierAllocation { return models.SupplierAllocation{} })
var PayableEntry = factory.New(func(fake *factory.Faker) models.PayableEntry { return models.PayableEntry{} })
var SupplierCredit = factory.New(func(fake *factory.Faker) models.SupplierCredit { return models.SupplierCredit{} })
var InventoryPeriod = factory.New(func(fake *factory.Faker) models.InventoryPeriod { return models.InventoryPeriod{} })
var PostingBlock = factory.New(func(fake *factory.Faker) models.PostingBlock { return models.PostingBlock{} })
var ReportJob = factory.New(func(fake *factory.Faker) models.ReportJob { return models.ReportJob{} })
var DailyFact = factory.New(func(fake *factory.Faker) models.DailyFact { return models.DailyFact{} })
var ReplenishmentAlert = factory.New(func(fake *factory.Faker) models.ReplenishmentAlert { return models.ReplenishmentAlert{} })
var LandedCostCorrection = factory.New(func(fake *factory.Faker) models.LandedCostCorrection { return models.LandedCostCorrection{} })
var LandedCostAllocation = factory.New(func(fake *factory.Faker) models.LandedCostAllocation { return models.LandedCostAllocation{} })
var SupplierCreditAllocation = factory.New(func(fake *factory.Faker) models.SupplierCreditAllocation { return models.SupplierCreditAllocation{} })
