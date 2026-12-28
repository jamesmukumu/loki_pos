package models

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"app/services"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type BusinessCode struct {
	model.Model
	ID         int64  `json:"id,string"`
	BusinessID int64  `json:"business_id,string"`
	Code       string `json:"code"`
}

func (record *BusinessCode) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func NewBusinessCode(ctx context.Context, business Business, resource string) (string, error) {
	column := "code"
	switch resource {
	case "branches", "locations", "categories", "brands", "suppliers", "unit_conversions":
	case "variants":
		column = "sku"
	case "barcodes":
		column = "value"
	default:
		return "", fmt.Errorf("unsupported business code resource %q", resource)
	}
	prefix := strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, strings.ToUpper(business.Name))
	prefix = (prefix + "XXX")[:3]

	for range 100 {
		number, err := rand.Int(rand.Reader, big.NewInt(10_000_000))
		if err != nil {
			return "", err
		}
		code := fmt.Sprintf("%s-%07d", prefix, number.Int64())
		exists, err := db.Table(resource).WhereEq("business_id", business.ID).WhereEq(column, code).Exists(ctx)
		if err != nil {
			return "", err
		}
		if exists {
			continue
		}
		if resource == "variants" {
			exists, err = model.Query[IdentifierRegistry]().WhereEq("business_id", business.ID).WhereEq("namespace", "sku").WhereEq("lookup_key", code).Exists(ctx)
			if err != nil {
				return "", err
			}
			if exists {
				continue
			}
		}
		_, created, err := model.FirstOrCreate[BusinessCode](ctx,
			db.Values{"business_id": business.ID, "code": code},
			nil,
		)
		if err != nil {
			return "", err
		}
		if created {
			return code, nil
		}
	}
	return "", fmt.Errorf("could not allocate a unique business code")
}
