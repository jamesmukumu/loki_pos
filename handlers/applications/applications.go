package applications

import (
	"math"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	workflow "app/applications"
	"app/models"
)

type planOption struct {
	ID                 int64    `json:"id"`
	Name               string   `json:"name"`
	Description        string   `json:"description"`
	Inclusions         []string `json:"inclusions"`
	Exclusions         []string `json:"exclusions"`
	Currency           string   `json:"currency"`
	AnnualListPrice    *int     `json:"annualListPrice"`
	AnnualPayable      *int     `json:"annualPayable"`
	DiscountPercentage float64  `json:"discountPercentage"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	data, err := workflow.Load(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if data.Application != nil && data.Application.IsApplicationComplete {
		return web.RedirectRoute("applications.complete")
	}
	plans := make([]planOption, 0, len(data.Plans))
	for _, plan := range data.Plans {
		option := planOption{ID: plan.ID, Name: plan.Name, Description: plan.Description, Inclusions: plan.Inclusions.V, Exclusions: plan.Exclusions.V, Currency: plan.Currency, AnnualListPrice: plan.PlanFeeAnnually}
		if plan.IsDiscounted && plan.DiscountPercentage != nil {
			option.DiscountPercentage = math.Max(0, math.Min(100, *plan.DiscountPercentage))
		}
		if plan.PlanFeeAnnually != nil {
			payable := int(math.Round(float64(*plan.PlanFeeAnnually) * (1 - option.DiscountPercentage/100)))
			option.AnnualPayable = &payable
		}
		plans = append(plans, option)
	}
	return inertia.Render("Applications/Show", inertia.Props{
		"application": data.Application, "plans": plans,
		"contact": inertia.Props{"email": user.Email, "phone": user.PhoneNumber},
	})
}
