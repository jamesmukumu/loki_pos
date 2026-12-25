package welcome

import (
	"math"
	"sort"

	"app/models"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type pricingPlan struct {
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
	plans, err := model.Query[models.Plan]().Where("is_published", "=", true).WhereNull("deleted_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	sort.Slice(plans, func(i, j int) bool {
		fee := func(p models.Plan) int {
			if p.PlanFeeAnnually == nil {
				return 0
			}
			return *p.PlanFeeAnnually
		}
		if fee(plans[i]) == fee(plans[j]) {
			return plans[i].Name < plans[j].Name
		}
		return fee(plans[i]) < fee(plans[j])
	})
	prices := make([]pricingPlan, 0, len(plans))
	for _, plan := range plans {
		price := pricingPlan{
			ID: plan.ID, Name: plan.Name, Description: plan.Description,
			Inclusions: append([]string{}, plan.Inclusions.V...), Exclusions: append([]string{}, plan.Exclusions.V...),
			Currency: plan.Currency, AnnualListPrice: plan.PlanFeeAnnually,
		}
		if plan.IsDiscounted && plan.DiscountPercentage != nil {
			price.DiscountPercentage = math.Max(0, math.Min(100, *plan.DiscountPercentage))
		}
		if plan.PlanFeeAnnually != nil {
			payable := int(math.Round(float64(*plan.PlanFeeAnnually) * (1 - price.DiscountPercentage/100)))
			price.AnnualPayable = &payable
		}
		prices = append(prices, price)
	}
	return inertia.Render("Welcome", inertia.Props{"plans": prices})
}
