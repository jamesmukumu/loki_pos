package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func seedPlans(ctx context.Context) error {
	for _, plan := range planCatalogue() {
		_, _, err := model.UpdateOrCreate[models.Plan](ctx, db.Values{"name": plan.Name}, db.Values{
			"description":         plan.Description,
			"inclusions":          plan.Inclusions,
			"exclusions":          plan.Exclusions,
			"is_published":        plan.IsPublished,
			"payment_plan":        plan.PaymentPlan,
			"plan_fee_annually":   plan.PlanFeeAnnually,
			"is_discounted":       plan.IsDiscounted,
			"discount_percentage": plan.DiscountPercentage,
			"currency":            plan.Currency,
		})
		if err != nil {
			return fmt.Errorf("seed plan %q: %w", plan.Name, err)
		}
	}
	return nil
}

func planCatalogue() []models.Plan {
	bronzeFee, goldFee := 25000, 50000
	bronzeDiscount, goldDiscount := 8.0, 10.0

	return []models.Plan{
		{
			Name:        "Free Plan",
			Description: "Try the essentials for two months at no subscription cost. Designed for one small shop getting started with digital sales. Upgrade after the trial to keep growing.",
			Inclusions: db.NewJSON([]string{
				"Two months of free usage; no subscription payment required",
				"One small shop with one operator",
				"Basic checkout and cash sales recording",
				"Product catalogue and simple inventory tracking",
				"Manual M-Pesa payment recording",
				"Basic customer records and daily sales summaries",
				"Suitable for small shops, kiosks, and dukas",
				"An active internet connection is required",
			}),
			Exclusions: db.NewJSON([]string{
				"Access limited to two months; upgrade required to continue",
				"No automated M-Pesa STK Push or payment reconciliation",
				"No card, PayPal, or Bitcoin payment integrations",
				"No AI insights, forecasting, or reorder suggestions",
				"No custom domain or branded business portal",
				"No multiple shops, inter-branch stock transfers, or consolidated reports",
				"No priority customer care or advanced analytics",
			}),
			IsPublished: true,
			PaymentPlan: "free",
			Currency:    "KES",
		},
		{
			Name:        "Bronze",
			Description: "Turn your shop into a smarter business. Bring payments, stock, customers, and AI-assisted insights together with a domain that makes your brand stand out. KES 25,000 annual list price; pay KES 23,000 upfront annually and save 8%. Other billing options: KES 2,500 monthly, KES 7,200 quarterly, or KES 14,000 semi-annually. Payment-provider fees and hardware are separate.",
			Inclusions: db.NewJSON([]string{
				"All core Free Plan features with an active paid subscription",
				"M-Pesa STK Push and Till/Paybill payment reconciliation",
				"Card payment support through a connected merchant provider",
				"Product, inventory, supplier, and customer management",
				"Low-stock alerts and stock adjustments",
				"Customer purchase history and simple loyalty tracking",
				"Connect your own custom business domain",
				"AI-assisted sales summaries and product-performance insights",
				"Sales, profit, inventory, and cashier reports",
				"Customer care through WhatsApp and email",
				"One shop with multiple cashier users",
				"Printable and downloadable receipts",
				"Integration with compatible receipt printers and barcode scanners",
				"Suitable for supermarkets, minimarts, car washes, wines and spirits shops, boutiques, and general retail stores",
				"An active internet connection is required",
				"Daily backups and standard software updates",
				"Annual offer: KES 23,000 upfront instead of KES 25,000",
			}),
			Exclusions: db.NewJSON([]string{
				"No multi-shop consolidation or inter-branch stock transfers",
				"No advanced AI forecasting or anomaly detection",
				"No dedicated account manager or enterprise API access",
				"Bespoke integrations and on-site support are not included",
				"Hardware, domain registration, and payment-provider fees are separate",
			}),
			IsPublished:        true,
			PaymentPlan:        "annually",
			PlanFeeAnnually:    &bronzeFee,
			IsDiscounted:       true,
			DiscountPercentage: &bronzeDiscount,
			Currency:           "KES",
		},
		{
			Name:        "Gold",
			Description: "Your entire retail operation, connected. Grow across shops with one headquarters view, smarter stock decisions, advanced AI insights, and priority support. KES 50,000 annual list price; pay KES 45,000 upfront annually and save 10%. Other billing options: KES 5,500 monthly, KES 15,750 quarterly, or KES 30,000 semi-annually. Payment-provider fees and hardware are separate.",
			Inclusions: db.NewJSON([]string{
				"Everything in Bronze, plus tools for a growing retail network",
				"Manage multiple shops and branches under one account",
				"Centralized headquarters dashboard with branch performance comparisons",
				"Inter-branch stock transfers and consolidated inventory visibility",
				"Consolidated multi-branch sales and profit reporting",
				"Expanded capacity for products, customers, and cashier users",
				"Advanced AI forecasting, reorder suggestions, and sales anomaly alerts",
				"Custom owner, manager, supervisor, and cashier permissions",
				"Priority M-Pesa, card, and payment reconciliation assistance",
				"Custom domain connection and branded receipts",
				"Priority WhatsApp, email, and phone support",
				"Assisted onboarding, product imports, and staff training",
				"Integration with compatible receipt printers and barcode scanners across branches",
				"Suitable for supermarket chains, multi-location car washes, wines and spirits outlets, boutiques, and growing retail businesses",
				"An active internet connection is required at every location",
				"API and webhook access for supported accounting and e-commerce integrations",
				"Audit logs and advanced operational reports",
				"Annual offer: KES 45,000 upfront instead of KES 50,000",
			}),
			Exclusions:         db.NewJSON([]string{}),
			IsPublished:        true,
			PaymentPlan:        "annually",
			PlanFeeAnnually:    &goldFee,
			IsDiscounted:       true,
			DiscountPercentage: &goldDiscount,
			Currency:           "KES",
		},
	}
}
