package routes

import (
	"app/access"
	"app/handlers/commercialpages"
	"app/handlers/creditadjustments"
	"app/handlers/creditexceptions"
	"app/handlers/customerreceipts"
	"app/handlers/customers"
	"app/handlers/inventoryperiods"
	"app/handlers/landedcosts"
	"app/handlers/recordedsales"
	"app/handlers/replenishments"
	"app/handlers/reportexports"
	"app/handlers/salecancellations"
	"app/handlers/salefulfillments"
	"app/handlers/salereservations"
	"app/handlers/salereturns"
	"app/handlers/sales"
	"app/handlers/suppliercreditallocations"
	"app/handlers/suppliercredits"
	"app/handlers/supplierinvoicepostings"
	"app/handlers/supplierinvoices"
	"app/handlers/supplierpayments"
	"app/handlers/writeoffrequests"
	"go.laravel.com/auth"
	"go.laravel.com/routing"
)

func commercialRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		for _, screen := range []string{"sales", "customers", "supplier-finance", "replenishment"} {
			route.Get("/admin/inventory/"+screen, commercialpages.Index)
		}
		route.Middleware(access.Workspace{}).Group(func(route *routing.Router) {
			base := "/businesses/{business}"
			route.Post(base+"/customers", customers.Store)
			route.Put(base+"/customers/{customer}", customers.Update)
			route.Post(base+"/sales", sales.Store)
			route.Post(base+"/recorded-sales", recordedsales.Store)
			route.Post(base+"/sales/{sale}/credit-exceptions", creditexceptions.Store)
			route.Post(base+"/customer-invoices/{invoice}/writeoff-requests", writeoffrequests.Store)
			route.Post(base+"/sales/{sale}/reservations", salereservations.Store)
			route.Post(base+"/sales/{sale}/cancellations", salecancellations.Store)
			route.Post(base+"/sales/{sale}/fulfillments", salefulfillments.Store)
			route.Post(base+"/sales/{sale}/returns", salereturns.Store)
			route.Post(base+"/customer-receipts", customerreceipts.Store)
			route.Delete(base+"/customer-receipts/{receipt}", customerreceipts.Destroy)
			route.Post(base+"/credit-adjustments", creditadjustments.Store)
			route.Post(base+"/supplier-invoices", supplierinvoices.Store)
			route.Post(base+"/supplier-invoices/{invoice}/postings", supplierinvoicepostings.Store)
			route.Post(base+"/supplier-payments", supplierpayments.Store)
			route.Post(base+"/supplier-credits", suppliercredits.Store)
			route.Post(base+"/supplier-credit-allocations", suppliercreditallocations.Store)
			route.Post(base+"/report-exports", reportexports.Store)
			route.Get(base+"/report-exports/{export}", reportexports.Show)
			route.Post(base+"/replenishments", replenishments.Store)
			route.Post(base+"/inventory-periods", inventoryperiods.Store)
			route.Post(base+"/landed-costs", landedcosts.Store)
		})
	})
}
