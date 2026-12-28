package feature_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"app/catalogue"
	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func readyMedia(t *testing.T, ctx context.Context, businessID, userID int64) models.MediaAsset {
	t.Helper()
	member, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("user_id", userID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	asset := models.MediaAsset{BusinessID: businessID, UploaderID: member.ID, Status: "ready", ExpiresAt: date.Now(ctx).Add(time.Hour)}
	if err := model.Create(ctx, &asset); err != nil {
		t.Fatal(err)
	}
	return asset
}

func TestInventoryMediaGalleryLimits(t *testing.T) {
	for _, variantGallery := range []bool{false, true} {
		t.Run(fmt.Sprintf("variant=%t", variantGallery), func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			owner := client.Create(factories.User)
			business := activateBusiness(t, ctx, owner)
			variant, _ := stockProduct(t, ctx, owner, business, "GALLERY", "none")
			resource, table, ownerID := "product-gallery", "product_media", variant.ProductID
			if variantGallery {
				resource, table, ownerID = "variant-gallery", "variant_media", variant.ID
			}
			images := make([]catalogue.MediaAttachment, 21)
			for index := range images {
				asset := readyMedia(t, ctx, business.ID, owner.ID)
				images[index] = catalogue.MediaAttachment{AssetID: asset.ID, Alt: fmt.Sprintf("Image %d", index)}
			}
			path := fmt.Sprintf("/businesses/%d/inventory/assets/%s/%d", business.ID, resource, ownerID)
			form := catalogue.GalleryInput{Images: images[:20], PrimaryID: images[19].AssetID}
			client.ActingAs(&owner).PostJSON(path, form).AssertOK()
			client.AssertDatabaseCount(table, 20)
			client.AssertDatabaseHas(table, db.Values{"asset_id": images[0].AssetID, "position": 0, "alt": "Image 0", "primary": false})
			client.AssertDatabaseHas(table, db.Values{"asset_id": images[19].AssetID, "position": 19, "primary": true})
			form.Images = images
			client.ActingAs(&owner).PostJSON(path, form).AssertStatus(422)
			client.AssertDatabaseCount(table, 20)
		})
	}
}

func TestInventoryMediaThumbnailUsesGalleryOrderAndProductFallback(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	variant, _ := stockProduct(t, ctx, owner, business, "THUMBNAIL", "none")
	assertThumbnail := func(assetID int64) {
		t.Helper()
		want := ""
		if assetID != 0 {
			want = fmt.Sprintf("/businesses/%d/inventory/assets/media/%d?size=96", business.ID, assetID)
		}
		if got := catalogue.ThumbnailURL(ctx, business.ID, variant.ProductID, variant.ID); got != want {
			t.Fatalf("thumbnail = %q, want %q", got, want)
		}
	}
	assertThumbnail(0)
	productImage := readyMedia(t, ctx, business.ID, owner.ID)
	productPrimary := readyMedia(t, ctx, business.ID, owner.ID)
	if _, err := catalogue.SaveGallery(ctx, owner.ID, business.ID, variant.ProductID, false, catalogue.GalleryInput{Images: []catalogue.MediaAttachment{{AssetID: productImage.ID}, {AssetID: productPrimary.ID}}, PrimaryID: productPrimary.ID}); err != nil {
		t.Fatal(err)
	}
	assertThumbnail(productImage.ID)
	first := readyMedia(t, ctx, business.ID, owner.ID)
	primary := readyMedia(t, ctx, business.ID, owner.ID)
	form := catalogue.GalleryInput{Images: []catalogue.MediaAttachment{{AssetID: first.ID}, {AssetID: primary.ID}}, PrimaryID: primary.ID}
	if _, err := catalogue.SaveGallery(ctx, owner.ID, business.ID, variant.ID, true, form); err != nil {
		t.Fatal(err)
	}
	assertThumbnail(first.ID)
	if _, err := model.Query[models.MediaAsset]().WhereEq("id", first.ID).Update(ctx, db.Values{"status": "processing"}); err != nil {
		t.Fatal(err)
	}
	assertThumbnail(primary.ID)
	now := date.Now(ctx)
	if _, err := model.Query[models.MediaAsset]().WhereEq("id", primary.ID).Update(ctx, db.Values{"deleted_at": now}); err != nil {
		t.Fatal(err)
	}
	assertThumbnail(productImage.ID)
	if got := catalogue.ThumbnailURL(ctx, business.ID+1, variant.ProductID, variant.ID); got != "" {
		t.Fatalf("cross-business thumbnail = %q", got)
	}
}

func TestInventoryMediaGalleryRejectsOtherBusinessAssets(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	variant, _ := stockProduct(t, ctx, owner, business, "PRIVATE-IMAGE", "none")
	otherOwner := client.Create(factories.User)
	otherBusiness := activateBusiness(t, ctx, otherOwner)
	asset := readyMedia(t, ctx, otherBusiness.ID, otherOwner.ID)
	path := fmt.Sprintf("/businesses/%d/inventory/assets/variant-gallery/%d", business.ID, variant.ID)
	client.ActingAs(&owner).PostJSON(path, catalogue.GalleryInput{Images: []catalogue.MediaAttachment{{AssetID: asset.ID}}}).AssertStatus(409)
	client.AssertDatabaseCount("variant_media", 0)
}
