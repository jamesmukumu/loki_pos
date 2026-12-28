package feature_test

import (
	"fmt"
	"regexp"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
)

func TestInternalCodesAreGeneratedAndPreservedByForms(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	business.Name = " 123 Acme Stores"
	if err := model.Save(ctx, &business); err != nil {
		t.Fatal(err)
	}
	queuetest.New(client)
	client = client.ActingAs(&owner).WithoutRedirects()
	base := fmt.Sprintf("/businesses/%d", business.ID)
	branch, err := model.Query[models.Branch]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	pattern := regexp.MustCompile(`^ACM-[0-9]{7}$`)
	for _, test := range []struct {
		resource string
		path     string
		status   int
		input    map[string]string
	}{
		{"branches", base + "/branches", 302, map[string]string{"name": "New branch", "timezone": "Africa/Nairobi", "status": "active"}},
		{"locations", base + "/locations", 302, map[string]string{"name": "New location", "branch_id": fmt.Sprint(branch.ID), "kind": "store", "status": "active"}},
		{"categories", base + "/inventory/catalogue/categories", 200, map[string]string{"name": "New category", "status": "active"}},
		{"brands", base + "/inventory/catalogue/brands", 200, map[string]string{"name": "New brand", "status": "active"}},
		{"suppliers", base + "/inventory/catalogue/suppliers", 200, map[string]string{"name": "New supplier", "status": "active"}},
	} {
		t.Run(test.resource, func(t *testing.T) {
			client.PostJSON(test.path, test.input).AssertStatus(test.status)
			item, err := db.Table(test.resource).WhereEq("business_id", business.ID).WhereEq("name", test.input["name"]).First[struct {
				ID   int64
				Code string
			}](ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !pattern.MatchString(item.Code) || seen[item.Code] {
				t.Fatalf("invalid or duplicate code %q", item.Code)
			}
			seen[item.Code] = true
			test.input["code"] = "MANUAL-CODE"
			test.input["name"] += " edited"
			update := map[string]any{}
			for key, value := range test.input {
				update[key] = value
			}
			update["revision"] = 1
			client.PutJSON(fmt.Sprintf("%s/%d", test.path, item.ID), update).AssertStatus(test.status)
			client.AssertDatabaseHas(test.resource, db.Values{"id": item.ID, "name": test.input["name"], "code": item.Code})
			client.PostJSON(test.path, test.input).AssertStatus(test.status)
			client.AssertDatabaseMissing(test.resource, db.Values{"business_id": business.ID, "code": "MANUAL-CODE"})
		})
	}
}

func TestProductAndPackFormsGenerateInternalIdentifiers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	business.Name = "Acme"
	if err := model.Save(ctx, &business); err != nil {
		t.Fatal(err)
	}
	queuetest.New(client)
	client = client.ActingAs(&owner).WithoutRedirects()
	base := fmt.Sprintf("/businesses/%d/inventory", business.ID)
	client.PostJSON(base+"/catalogue/products", map[string]any{
		"name":     "Automatic product",
		"variants": []map[string]string{{"name": "Default", "sku": "MANUAL-SKU", "base_unit": "each", "tracking": "none"}},
	}).AssertOK()
	variant, err := model.Query[models.Variant]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pattern := regexp.MustCompile(`^ACM-[0-9]{7}$`)
	if !pattern.MatchString(variant.SKU) {
		t.Fatalf("SKU=%q", variant.SKU)
	}
	client.PutJSON(fmt.Sprintf("%s/catalogue/variants/%d", base, variant.ID), map[string]any{
		"product_id": fmt.Sprint(variant.ProductID), "revision": variant.Revision,
		"name": "Updated variant", "sku": "CHANGED-SKU", "status": "active",
	}).AssertOK()
	client.AssertDatabaseHas("variants", db.Values{"id": variant.ID, "sku": variant.SKU, "name": "Updated variant"})
	client.PostJSON(base+"/catalogue/variants", map[string]any{
		"product_id": fmt.Sprint(variant.ProductID), "name": "Second variant", "sku": "MANUAL-SKU", "base_unit": "each",
	}).AssertOK()
	client.AssertDatabaseMissing("variants", db.Values{"business_id": business.ID, "sku": "MANUAL-SKU"})
	client.PostJSON(fmt.Sprintf("%s/assets/conversions/%d", base, variant.ID), map[string]string{"code": "MANUAL-PACK", "factor": "12"}).AssertOK()
	pack, err := model.Query[models.UnitConversion]().WhereEq("business_id", business.ID).WhereEq("factor", 12).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !pattern.MatchString(pack.Code) || pack.Code == variant.SKU {
		t.Fatalf("pack code=%q", pack.Code)
	}
	client.PostJSON(fmt.Sprintf("%s/assets/conversions/%d", base, variant.ID), map[string]string{"conversion_id": fmt.Sprint(pack.ID), "code": "CHANGED-PACK", "factor": "24"}).AssertOK()
	client.AssertDatabaseHas("unit_conversions", db.Values{"variant_id": variant.ID, "code": pack.Code, "version": 2, "factor": 24, "status": "active"})
	client.AssertDatabaseHas("unit_conversions", db.Values{"id": pack.ID, "code": pack.Code, "status": "superseded"})
	barcode, err := model.Query[models.Barcode]().WhereEq("variant_id", variant.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !pattern.MatchString(barcode.Value) || barcode.Value == variant.SKU || barcode.Value == pack.Code {
		t.Fatalf("barcode=%q", barcode.Value)
	}
}

func TestShortBusinessNamesProduceThreeLetterCodePrefixes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	for _, test := range []struct{ name, prefix string }{{"a & b", "ABX"}, {"123", "XXX"}} {
		business.Name = test.name
		if err := model.Save(ctx, &business); err != nil {
			t.Fatal(err)
		}
		client.ActingAs(&owner).WithoutRedirects().PostJSON(fmt.Sprintf("/businesses/%d/branches", business.ID), map[string]string{"name": test.name, "timezone": "UTC", "status": "active"}).AssertStatus(302)
		code, err := db.Table("branches").WhereEq("business_id", business.ID).WhereEq("name", test.name).Value[string](ctx, "code")
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile("^" + test.prefix + `-[0-9]{7}$`).MatchString(code) {
			t.Fatalf("name=%q code=%q", test.name, code)
		}
	}
}
