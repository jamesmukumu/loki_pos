package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

// Override business and parent references when creating related inventory records.
var Category = factory.New(func(fake *factory.Faker) models.Category { return models.Category{} })

var Brand = factory.New(func(fake *factory.Faker) models.Brand { return models.Brand{} })

var InventoryUnit = factory.New(func(fake *factory.Faker) models.InventoryUnit { return models.InventoryUnit{} })

var Product = factory.New(func(fake *factory.Faker) models.Product { return models.Product{} })

var Variant = factory.New(func(fake *factory.Faker) models.Variant { return models.Variant{} })

var UnitConversion = factory.New(func(fake *factory.Faker) models.UnitConversion { return models.UnitConversion{} })

var IdentifierRegistry = factory.New(func(fake *factory.Faker) models.IdentifierRegistry { return models.IdentifierRegistry{} })

var Barcode = factory.New(func(fake *factory.Faker) models.Barcode { return models.Barcode{} })

var BranchAssortment = factory.New(func(fake *factory.Faker) models.BranchAssortment { return models.BranchAssortment{} })

var Supplier = factory.New(func(fake *factory.Faker) models.Supplier { return models.Supplier{} })

var SupplierProduct = factory.New(func(fake *factory.Faker) models.SupplierProduct { return models.SupplierProduct{} })

var MediaAsset = factory.New(func(fake *factory.Faker) models.MediaAsset { return models.MediaAsset{} })

var ProductMedia = factory.New(func(fake *factory.Faker) models.ProductMedia { return models.ProductMedia{} })

var VariantMedia = factory.New(func(fake *factory.Faker) models.VariantMedia { return models.VariantMedia{} })

var CatalogueImport = factory.New(func(fake *factory.Faker) models.CatalogueImport { return models.CatalogueImport{} })

var CatalogueImportRow = factory.New(func(fake *factory.Faker) models.CatalogueImportRow { return models.CatalogueImportRow{} })

var ScannerProfile = factory.New(func(fake *factory.Faker) models.ScannerProfile { return models.ScannerProfile{} })

var BarcodeParser = factory.New(func(fake *factory.Faker) models.BarcodeParser { return models.BarcodeParser{} })

var LabelTemplate = factory.New(func(fake *factory.Faker) models.LabelTemplate { return models.LabelTemplate{} })

var LabelJob = factory.New(func(fake *factory.Faker) models.LabelJob { return models.LabelJob{} })

var StockDocument = factory.New(func(fake *factory.Faker) models.StockDocument { return models.StockDocument{} })

var StockDocumentLine = factory.New(func(fake *factory.Faker) models.StockDocumentLine { return models.StockDocumentLine{} })

var LocationControl = factory.New(func(fake *factory.Faker) models.LocationControl { return models.LocationControl{} })

var StockJournal = factory.New(func(fake *factory.Faker) models.StockJournal { return models.StockJournal{} })

var StockEntry = factory.New(func(fake *factory.Faker) models.StockEntry { return models.StockEntry{} })

var StockBalance = factory.New(func(fake *factory.Faker) models.StockBalance { return models.StockBalance{} })

var BranchValuation = factory.New(func(fake *factory.Faker) models.BranchValuation { return models.BranchValuation{} })

var InventoryLot = factory.New(func(fake *factory.Faker) models.InventoryLot { return models.InventoryLot{} })

var InventorySerial = factory.New(func(fake *factory.Faker) models.InventorySerial { return models.InventorySerial{} })

var StockReservation = factory.New(func(fake *factory.Faker) models.StockReservation { return models.StockReservation{} })

var StockReservationLine = factory.New(func(fake *factory.Faker) models.StockReservationLine { return models.StockReservationLine{} })

var StockAllocation = factory.New(func(fake *factory.Faker) models.StockAllocation { return models.StockAllocation{} })

var CountAssignment = factory.New(func(fake *factory.Faker) models.CountAssignment { return models.CountAssignment{} })

var CountSession = factory.New(func(fake *factory.Faker) models.CountSession { return models.CountSession{} })

var CountObservation = factory.New(func(fake *factory.Faker) models.CountObservation { return models.CountObservation{} })

var CountDecision = factory.New(func(fake *factory.Faker) models.CountDecision { return models.CountDecision{} })

var IdempotencyRecord = factory.New(func(fake *factory.Faker) models.IdempotencyRecord { return models.IdempotencyRecord{} })

var InventoryOutbox = factory.New(func(fake *factory.Faker) models.InventoryOutbox { return models.InventoryOutbox{} })

var ConsumedEvent = factory.New(func(fake *factory.Faker) models.ConsumedEvent { return models.ConsumedEvent{} })

var StockEvidence = factory.New(func(fake *factory.Faker) models.StockEvidence { return models.StockEvidence{} })
