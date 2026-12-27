package catalogue

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"app/models"
	"app/stock"
)

const MaxMediaBytes = 10 * 1024 * 1024

type MediaInput struct {
	DocumentID int64  `json:"document_id,string"`
	Size       int64  `json:"size"`
	Checksum   string `json:"checksum"`
}

func StartUpload(ctx context.Context, userID, businessID int64, form MediaInput) (stock.Result, error) {
	permission, branch, err := mediaPermission(ctx, businessID, form.DocumentID)
	if err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, permission, branch, "media.start", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !canManageMedia(ctx, actor, form.DocumentID) {
			return stock.Result{}, auth.Deny("Product media permission is required.")
		}
		if form.Size < 1 || form.Size > MaxMediaBytes || len(form.Checksum) != 64 {
			return stock.Result{}, stock.Invalid("Upload must be at most 10 MB and include a SHA-256 checksum.")
		}
		if _, err := hex.DecodeString(form.Checksum); err != nil {
			return stock.Result{}, stock.Invalid("Invalid checksum.")
		}
		asset := models.MediaAsset{ID: stock.NewID(ctx), BusinessID: businessID, UploaderID: actor.Membership.ID, Size: form.Size, Checksum: strings.ToLower(form.Checksum), Status: "initiated", ExpiresAt: date.Now(ctx).Add(24 * time.Hour)}
		asset.DocumentID = form.DocumentID
		asset.StorageKey = "inventory/" + stock.Ref(businessID) + "/media/" + stock.Ref(asset.ID)
		if err := model.Create(ctx, &asset); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: asset.ID, State: asset.Status}, nil
	})
}

func UploadContent(ctx context.Context, actor models.WorkspaceAccess, id int64, reader io.Reader) error {
	asset, err := model.Query[models.MediaAsset]().WhereEq("business_id", actor.Business.ID).WhereEq("id", id).WhereEq("uploader_id", actor.Membership.ID).First(ctx)
	if err != nil {
		return auth.DenyAsNotFound()
	}
	if !canManageMedia(ctx, actor, asset.DocumentID) {
		return auth.Deny("Media permission is required.")
	}
	if asset.Status != "initiated" || !asset.ExpiresAt.After(date.Now(ctx)) {
		return stock.Conflict("MEDIA_REJECTED", "Upload is complete or expired. Start a new upload.")
	}
	data, err := io.ReadAll(io.LimitReader(reader, MaxMediaBytes+1))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if int64(len(data)) != asset.Size || len(data) > MaxMediaBytes || hex.EncodeToString(sum[:]) != asset.Checksum {
		return stock.Invalid("File size or checksum does not match the issued upload.")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png" && format != "webp") || config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 25_000_000 {
		return stock.Invalid("Choose a static JPEG, PNG or WebP image no larger than 25 megapixels.")
	}
	if format == "png" && bytes.Contains(data, []byte("acTL")) || format == "webp" && bytes.Contains(data, []byte("ANIM")) {
		return stock.Invalid("Animated product images are not supported.")
	}
	if err := storage.Put(ctx, asset.StorageKey+"/original", data); err != nil {
		return err
	}
	permission, branch, err := mediaPermission(ctx, actor.Business.ID, asset.DocumentID)
	if err != nil {
		return err
	}
	_, err = stock.Change(ctx, actor.Membership.UserID, actor.Business.ID, permission, branch, "media.uploaded", "", id, func(ctx context.Context, fresh models.WorkspaceAccess) (stock.Result, error) {
		if !canManageMedia(ctx, fresh, asset.DocumentID) {
			return stock.Result{}, auth.Deny("Media permission changed.")
		}
		item, err := model.Query[models.MediaAsset]().WhereEq("business_id", fresh.Business.ID).WhereEq("id", id).WhereEq("uploader_id", fresh.Membership.ID).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if item.Status != "initiated" {
			return stock.Result{}, stock.Conflict("MEDIA_REJECTED", "This upload has already been completed.")
		}
		item.Status = "uploaded"
		item.Width = config.Width
		item.Height = config.Height
		item.MIME = "image/" + format
		if err := model.Save(ctx, &item); err != nil {
			return stock.Result{}, err
		}
		if err := Enqueue(ctx, fresh.Business.ID, id, "media.process"); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: id, State: item.Status}, nil
	})
	return err
}

func ScanMalware(ctx context.Context, data []byte) error {
	address := os.Getenv("INVENTORY_CLAMAV_ADDRESS")
	if address == "" {
		return fmt.Errorf("malware scanning is not configured; product media remains quarantined")
	}
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("malware scanning is unavailable")
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	if _, err := io.WriteString(conn, "zINSTREAM\x00"); err != nil {
		return err
	}
	for len(data) > 0 {
		size := min(len(data), 64*1024)
		var header [4]byte
		binary.BigEndian.PutUint32(header[:], uint32(size))
		if _, err := conn.Write(header[:]); err != nil {
			return err
		}
		if _, err := io.Copy(conn, bytes.NewReader(data[:size])); err != nil {
			return err
		}
		data = data[size:]
	}
	if _, err := conn.Write([]byte{0, 0, 0, 0}); err != nil {
		return err
	}
	reply, err := io.ReadAll(io.LimitReader(conn, 4096))
	if err != nil {
		return err
	}
	if strings.TrimSpace(strings.TrimRight(string(reply), "\x00")) != "stream: OK" {
		return fmt.Errorf("file rejected by malware scanning")
	}
	return nil
}

func ProcessMedia(ctx context.Context, businessID, id int64) error {
	asset, err := model.Query[models.MediaAsset]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if err != nil {
		return err
	}
	if asset.Status == "ready" {
		return nil
	}
	if asset.DeletedAt != nil || !asset.ExpiresAt.After(date.Now(ctx)) {
		return fmt.Errorf("upload expired")
	}
	member, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("id", asset.UploaderID).First(ctx)
	if err != nil {
		return err
	}
	actor, err := models.LoadWorkspaceAccess(ctx, member.UserID, businessID)
	if err != nil || !canManageMedia(ctx, actor, asset.DocumentID) {
		return fmt.Errorf("upload permission revoked")
	}
	data, err := storage.Get(ctx, asset.StorageKey+"/original")
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if len(data) > MaxMediaBytes || int64(len(data)) != asset.Size || hex.EncodeToString(sum[:]) != asset.Checksum {
		return fmt.Errorf("upload content changed")
	}
	if err := ScanMalware(ctx, data); err != nil {
		_, _ = model.Query[models.MediaAsset]().WhereEq("id", id).Update(ctx, db.Values{"status": "rejected", "error": err.Error()})
		return err
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || int64(config.Width)*int64(config.Height) > 25_000_000 {
		return fmt.Errorf("image rejected")
	}
	original, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	for _, edge := range []int{96, 320, 1280} {
		width, height := config.Width, config.Height
		if max(width, height) > edge {
			if width >= height {
				height = max(1, height*edge/width)
				width = edge
			} else {
				width = max(1, width*edge/height)
				height = edge
			}
		}
		output := image.NewNRGBA(image.Rect(0, 0, width, height))
		draw.CatmullRom.Scale(output, output.Bounds(), original, original.Bounds(), draw.Src, nil)
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, output); err != nil {
			return err
		}
		if err := storage.Put(ctx, asset.StorageKey+"/"+strconv.Itoa(edge)+".png", encoded.Bytes()); err != nil {
			return err
		}
	}
	permission, branch, err := mediaPermission(ctx, businessID, asset.DocumentID)
	if err != nil {
		return err
	}
	_, err = stock.Change(ctx, member.UserID, businessID, permission, branch, "media.ready", "", id, func(ctx context.Context, fresh models.WorkspaceAccess) (stock.Result, error) {
		if !canManageMedia(ctx, fresh, asset.DocumentID) {
			return stock.Result{}, auth.Deny("Media permission revoked.")
		}
		item, err := model.Query[models.MediaAsset]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if item.DeletedAt != nil {
			return stock.Result{}, stock.Invalid("Asset was removed.")
		}
		item.Status = "ready"
		item.Error = ""
		item.MIME = "image/png"
		if err := model.Save(ctx, &item); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, fresh, 0, "catalogue.media_processed", "media_asset", id, "Safe image derivatives generated", map[string]int{"width": config.Width, "height": config.Height}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: id, State: "ready"}, nil
	})
	return err
}

type MediaAttachment struct {
	AssetID int64  `json:"asset_id,string"`
	Alt     string `json:"alt"`
}
type GalleryInput struct {
	Images    []MediaAttachment `json:"images"`
	PrimaryID int64             `json:"primary_id,string"`
}

func SaveGallery(ctx context.Context, userID, businessID, ownerID int64, variant bool, form GalleryInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "catalogue.manage", 0, "media.gallery", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.media.manage", 0) {
			return stock.Result{}, auth.Deny("Media permission is required.")
		}
		limit := 10
		if variant {
			limit = 5
		}
		if len(form.Images) > limit {
			return stock.Result{}, stock.Invalid("Too many images for this gallery.")
		}
		table, ownerColumn := "product_media", "product_id"
		if variant {
			table = "variant_media"
			ownerColumn = "variant_id"
			if _, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", ownerID).LockForUpdate().First(ctx); err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
		} else {
			if _, err := model.Query[models.Product]().WhereEq("business_id", businessID).WhereEq("id", ownerID).LockForUpdate().First(ctx); err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
		}
		seen := map[int64]bool{}
		for _, image := range form.Images {
			if seen[image.AssetID] || len(image.Alt) > 255 {
				return stock.Result{}, stock.Invalid("Duplicate image or alt text exceeding 255 characters.")
			}
			seen[image.AssetID] = true
			if _, err := model.Query[models.MediaAsset]().WhereEq("business_id", businessID).WhereEq("document_id", 0).WhereEq("id", image.AssetID).WhereEq("status", "ready").WhereNull("deleted_at").First(ctx); err != nil {
				return stock.Result{}, stock.Conflict("MEDIA_PROCESSING", "Only ready images from this business can be attached.")
			}
		}
		if form.PrimaryID != 0 && !seen[form.PrimaryID] {
			return stock.Result{}, stock.Invalid("Primary image must be in the gallery.")
		}
		if form.PrimaryID == 0 && len(form.Images) > 0 {
			form.PrimaryID = form.Images[0].AssetID
		}
		previous, err := db.Table(table).WhereEq("business_id", businessID).WhereEq(ownerColumn, ownerID).Select("asset_id").Get[struct{ AssetID int64 }](ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if _, err := db.Table(table).WhereEq("business_id", businessID).WhereEq(ownerColumn, ownerID).Delete(ctx); err != nil {
			return stock.Result{}, err
		}
		for position, image := range form.Images {
			if variant {
				item := models.VariantMedia{BusinessID: businessID, VariantID: ownerID, AssetID: image.AssetID, Position: position, Primary: image.AssetID == form.PrimaryID, Alt: image.Alt}
				if err := model.Create(ctx, &item); err != nil {
					return stock.Result{}, err
				}
			} else {
				item := models.ProductMedia{BusinessID: businessID, ProductID: ownerID, AssetID: image.AssetID, Position: position, Primary: image.AssetID == form.PrimaryID, Alt: image.Alt}
				if err := model.Create(ctx, &item); err != nil {
					return stock.Result{}, err
				}
			}
		}
		for _, old := range previous {
			if seen[old.AssetID] {
				continue
			}
			refs := 0
			for _, t := range []string{"product_media", "variant_media", "stock_evidences"} {
				count, err := db.Table(t).WhereEq("business_id", businessID).WhereEq("asset_id", old.AssetID).Count(ctx)
				if err != nil {
					return stock.Result{}, err
				}
				refs += count
			}
			if refs == 0 {
				now := date.Now(ctx)
				if _, err := model.Query[models.MediaAsset]().WhereEq("business_id", businessID).WhereEq("id", old.AssetID).Update(ctx, db.Values{"deleted_at": now, "expires_at": now.AddDate(0, 0, 30), "status": "deleted"}); err != nil {
					return stock.Result{}, err
				}
			}
		}
		if err := stock.Audit(ctx, actor, 0, "catalogue.gallery_updated", ownerColumn, ownerID, "Image attachments, order and primary updated", form); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: ownerID, State: "saved"}, nil
	})
}

func ThumbnailURL(ctx context.Context, businessID, productID, variantID int64) string {
	for _, query := range []struct {
		table, column string
		id            int64
	}{{"variant_media", "variant_id", variantID}, {"product_media", "product_id", productID}} {
		item, err := db.Table(query.table+" as m").Join("media_assets as a", "a.id", "=", "m.asset_id").WhereEq("m.business_id", businessID).WhereEq("a.business_id", businessID).WhereEq("m."+query.column, query.id).WhereEq("a.status", "ready").WhereNull("a.deleted_at").OrderByDesc("m.primary").OrderBy("m.position").OrderBy("m.id").Select("m.asset_id").First[struct{ AssetID int64 }](ctx)
		if err == nil {
			return "/businesses/" + stock.Ref(businessID) + "/inventory/assets/media/" + stock.Ref(item.AssetID) + "?size=96"
		}
	}
	return ""
}
