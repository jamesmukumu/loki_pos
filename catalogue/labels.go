package catalogue

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/ean"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"golang.org/x/image/font/gofont/goregular"

	"app/models"
	"app/stock"
)

type LabelTemplateInput struct {
	Name        string `json:"name"`
	WidthMM     string `json:"width_mm"`
	HeightMM    string `json:"height_mm"`
	MarginMM    string `json:"margin_mm"`
	GapMM       string `json:"gap_mm"`
	Sheet       bool   `json:"sheet"`
	DPI         int    `json:"dpi"`
	Orientation string `json:"orientation"`
}

func SaveLabelTemplate(ctx context.Context, userID, businessID int64, form LabelTemplateInput) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "labels.templates.manage", 0, "labels.template", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		width, err := stock.Q(form.WidthMM)
		if err != nil {
			return stock.Result{}, err
		}
		height, err := stock.Q(form.HeightMM)
		if err != nil {
			return stock.Result{}, err
		}
		margin, err := stock.Q(form.MarginMM)
		if err != nil {
			return stock.Result{}, err
		}
		gap, err := stock.Q(form.GapMM)
		if err != nil {
			return stock.Result{}, err
		}
		if width.Cmp(numeric.FromInt(30)) < 0 || width.Cmp(numeric.FromInt(200)) > 0 || height.Cmp(numeric.FromInt(25)) < 0 || height.Cmp(numeric.FromInt(285)) > 0 || margin.Sign() < 0 || gap.Sign() < 0 || margin.Cmp(numeric.FromInt(20)) > 0 || gap.Cmp(numeric.FromInt(20)) > 0 || width.Sub(margin.Mul(numeric.FromInt(2))).Cmp(numeric.FromInt(25)) < 0 || height.Sub(margin.Mul(numeric.FromInt(2))).Cmp(numeric.FromInt(21)) < 0 {
			return stock.Result{}, stock.Invalid("Template dimensions or margins leave insufficient label space.")
		}
		if form.Name == "" || len(form.Name) > 120 || (form.DPI != 203 && form.DPI != 300 && form.DPI != 600) {
			return stock.Result{}, stock.Invalid("Enter a template name and DPI of 203, 300 or 600.")
		}
		if form.Orientation == "" {
			form.Orientation = "P"
		}
		if form.Orientation != "P" && form.Orientation != "L" {
			return stock.Result{}, stock.Invalid("Orientation must be P or L.")
		}
		old, err := model.Query[models.LabelTemplate]().WhereEq("business_id", businessID).WhereEq("name", form.Name).OrderByDesc("version").Get(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		version := int64(1)
		if len(old) > 0 {
			version = old[0].Version + 1
		}
		item := models.LabelTemplate{BusinessID: businessID, Name: form.Name, Version: version, WidthMM: width, HeightMM: height, MarginMM: margin, GapMM: gap, Sheet: form.Sheet, DPI: form.DPI, Orientation: form.Orientation, Fields: "name,sku,barcode,unit,lot,expiry", Status: "active"}
		if err := model.Create(ctx, &item); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, 0, "labels.template_version_created", "label_template", item.ID, "New immutable label template version", form); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: item.ID, State: "active", Revision: version}, nil
	})
}

type LabelLineInput struct {
	BarcodeID int64 `json:"barcode_id,string"`
	Quantity  int   `json:"quantity"`
	LotID     int64 `json:"lot_id,string"`
}
type LabelJobInput struct {
	BranchID    int64            `json:"branch_id,string"`
	TemplateID  int64            `json:"template_id,string"`
	Lines       []LabelLineInput `json:"lines"`
	ReprintOfID int64            `json:"reprint_of_id,string"`
}
type LabelSnapshotLine struct {
	VariantID                                   int64 `json:"variant_id,string"`
	Name, SKU, Value, Format, Unit, Lot, Expiry string
	Quantity                                    int
}
type LabelSnapshot struct {
	Template                      models.LabelTemplate
	Lines                         []LabelSnapshotLine
	Branch, Currency, GeneratedAt string
}

func CreateLabelJob(ctx context.Context, userID, businessID int64, key string, form LabelJobInput) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "barcode.print", form.BranchID, "labels.create", key, form, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.CanAny("catalogue.view") {
			return stock.Result{}, auth.Deny("Catalogue visibility is required.")
		}
		template, err := model.Query[models.LabelTemplate]().WhereEq("business_id", businessID).WhereEq("id", form.TemplateID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		snapshot := LabelSnapshot{Template: template, Currency: actor.Business.Currency, GeneratedAt: date.Now(ctx).Format(time.RFC3339)}
		if form.BranchID != 0 {
			branch, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", form.BranchID).WhereEq("status", "active").First(ctx)
			if err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
			snapshot.Branch = branch.Name
		}
		quantity := 0
		if form.ReprintOfID != 0 {
			prior, err := model.Query[models.LabelJob]().WhereEq("business_id", businessID).WhereEq("id", form.ReprintOfID).First(ctx)
			if err != nil {
				return stock.Result{}, auth.DenyAsNotFound()
			}
			if !actor.Can("barcode.print", prior.BranchID) {
				return stock.Result{}, auth.Deny("Reprint branch is outside your scope.")
			}
			if err := json.Unmarshal([]byte(prior.Snapshot), &snapshot); err != nil {
				return stock.Result{}, err
			}
			form.BranchID = prior.BranchID
			form.TemplateID = prior.TemplateID
			quantity = prior.Quantity
		} else {
			if len(form.Lines) == 0 || len(form.Lines) > 500 {
				return stock.Result{}, stock.Invalid("Choose between 1 and 500 barcode rows.")
			}
			for _, input := range form.Lines {
				if input.Quantity < 1 {
					return stock.Result{}, stock.Invalid("Label quantities must be explicit positive integers.")
				}
				quantity += input.Quantity
				if quantity > 5000 {
					return stock.Result{}, stock.Invalid("A label job is limited to 5,000 labels.")
				}
				code, err := model.Query[models.Barcode]().WhereEq("business_id", businessID).WhereEq("id", input.BarcodeID).WhereEq("status", "active").First(ctx)
				if err != nil {
					return stock.Result{}, auth.DenyAsNotFound()
				}
				variant, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", code.VariantID).First(ctx)
				if err != nil {
					return stock.Result{}, err
				}
				product, err := model.Query[models.Product]().WhereEq("business_id", businessID).WhereEq("id", variant.ProductID).First(ctx)
				if err != nil {
					return stock.Result{}, err
				}
				conversion, err := model.Find[models.UnitConversion](ctx, code.ConversionID)
				if err != nil {
					return stock.Result{}, err
				}
				if conversion.Status != "active" {
					return stock.Result{}, stock.Conflict("PACK_MAPPING_CHANGED", "Update the barcode to the current pack mapping before printing new labels.")
				}
				line := LabelSnapshotLine{VariantID: variant.ID, Name: product.Name + " · " + variant.Name, SKU: variant.SKU, Value: code.Value, Format: code.Format, Unit: conversion.Code + " × " + conversion.Factor.String(), Quantity: input.Quantity}
				if input.LotID != 0 {
					lot, err := model.Query[models.InventoryLot]().WhereEq("business_id", businessID).WhereEq("variant_id", variant.ID).WhereEq("id", input.LotID).First(ctx)
					if err != nil {
						return stock.Result{}, auth.DenyAsNotFound()
					}
					line.Lot = lot.Code
					line.Expiry = lot.ExpiresOn
				}
				snapshot.Lines = append(snapshot.Lines, line)
			}
		}
		if _, err := RenderLabels(snapshot, true); err != nil {
			return stock.Result{}, err
		}
		data, err := json.Marshal(snapshot)
		if err != nil {
			return stock.Result{}, err
		}
		job := models.LabelJob{BusinessID: businessID, RequestedBy: actor.Membership.ID, BranchID: form.BranchID, TemplateID: form.TemplateID, Snapshot: string(data), Status: "queued", Quantity: quantity, ReprintOfID: form.ReprintOfID, ExpiresAt: date.Now(ctx).Add(7 * 24 * time.Hour)}
		if err := model.Create(ctx, &job); err != nil {
			return stock.Result{}, err
		}
		if err := Enqueue(ctx, businessID, job.ID, "labels.render"); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, form.BranchID, "labels.queued", "label_job", job.ID, "Explicit label render or reprint request", map[string]any{"quantity": quantity, "reprint_of_id": stock.Ref(form.ReprintOfID)}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: job.ID, State: "queued"}, nil
	})
}

func encodeLabel(line LabelSnapshotLine) (barcode.Barcode, error) {
	if line.Format == "CODE128" {
		return code128.Encode(line.Value)
	}
	value := line.Value
	if line.Format == "UPCA" {
		value = "0" + value
	}
	return ean.Encode(value)
}

func RenderLabels(snapshot LabelSnapshot, preview bool) ([]byte, error) {
	t := snapshot.Template
	width, height, margin, gap := t.WidthMM.Float64(), t.HeightMM.Float64(), t.MarginMM.Float64(), t.GapMM.Float64()
	pageW, pageH := width, height
	if t.Sheet {
		pageW, pageH = 210, 297
	}
	if t.Orientation == "L" {
		pageW, pageH = pageH, pageW
	}
	if width <= 0 || height <= 0 || t.DPI <= 0 {
		return nil, stock.Invalid("Invalid label template dimensions.")
	}
	columns, rows := 1, 1
	if t.Sheet {
		columns = int(math.Floor((pageW - 2*margin + gap) / (width + gap)))
		rows = int(math.Floor((pageH - 2*margin + gap) / (height + gap)))
	}
	if columns < 1 || rows < 1 {
		return nil, &stock.Error{Code: "LABEL_LAYOUT_INVALID", Message: "Labels do not fit the selected sheet.", Status: 422}
	}
	pdf := fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: pageW, Ht: pageH}})
	pdf.SetMargins(0, 0, 0)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddUTF8FontFromBytes("Go", "", goregular.TTF)
	pdf.SetFont("Go", "", 6.5)
	index := 0
	for _, line := range snapshot.Lines {
		code, err := encodeLabel(line)
		if err != nil {
			return nil, stock.Invalid("A barcode cannot be encoded for printing.")
		}
		usable := width - 2*margin
		module := usable / float64(code.Bounds().Dx()+22)
		if module < 2*25.4/float64(t.DPI) {
			return nil, &stock.Error{Code: "LABEL_LAYOUT_INVALID", Message: "Barcode is too dense for this label width and printer DPI. Choose a wider label or higher validated DPI.", Status: 422}
		}
		nameLines := pdf.SplitText(line.Name, usable)
		if len(nameLines) > 2 || pdf.GetStringWidth(line.SKU) > usable || pdf.GetStringWidth(line.Value) > usable {
			return nil, &stock.Error{Code: "LABEL_LAYOUT_INVALID", Message: "Label text is too long for the template. Use a larger label.", Status: 422}
		}
		n := line.Quantity
		if preview {
			n = 1
		}
		for copy := 0; copy < n; copy++ {
			slot := index % (columns * rows)
			if slot == 0 {
				pdf.AddPage()
			}
			x, y := 0.0, 0.0
			if t.Sheet {
				x = margin + float64(slot%columns)*(width+gap)
				y = margin + float64(slot/columns)*(height+gap)
			}
			x += margin
			y += margin
			pdf.SetXY(x, y)
			for _, text := range nameLines {
				pdf.CellFormat(usable, 2.5, text, "", 1, "L", false, 0, "")
				pdf.SetX(x)
			}
			y += float64(len(nameLines)) * 2.5
			pdf.SetXY(x, y)
			pdf.CellFormat(usable, 2.5, line.SKU, "", 0, "L", false, 0, "")
			y += 2.5
			pdf.SetFillColor(0, 0, 0)
			for bar := 0; bar < code.Bounds().Dx(); bar++ {
				r, _, _, _ := code.At(bar, 0).RGBA()
				if r < 32768 {
					pdf.Rect(x+float64(bar+11)*module, y, module+.001, 7, "F")
				}
			}
			y += 8
			pdf.SetXY(x, y)
			pdf.CellFormat(usable, 2.5, line.Value, "", 0, "C", false, 0, "")
			y += 2.5
			pdf.SetXY(x, y)
			pdf.CellFormat(usable, 2.5, line.Unit, "", 0, "L", false, 0, "")
			y += 2.5
			if line.Lot != "" {
				pdf.SetXY(x, y)
				pdf.CellFormat(usable, 2.5, "Lot "+line.Lot+" "+line.Expiry, "", 0, "L", false, 0, "")
				y += 2.5
			}
			if y > float64(slot/columns)*(height+gap)+height-margin && (!t.Sheet || y > margin+float64(slot/columns)*(height+gap)+height-margin) {
				return nil, &stock.Error{Code: "LABEL_LAYOUT_INVALID", Message: "Label fields exceed its physical height.", Status: 422}
			}
			index++
		}
	}
	var data bytes.Buffer
	if err := pdf.Output(&data); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

func ProcessLabelJob(ctx context.Context, businessID, id int64) error {
	job, err := model.Query[models.LabelJob]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if err != nil {
		return err
	}
	if job.Status == "ready" || job.Status == "cancelled" {
		return nil
	}
	member, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("id", job.RequestedBy).First(ctx)
	if err != nil {
		return err
	}
	actor, err := models.LoadWorkspaceAccess(ctx, member.UserID, businessID)
	if err != nil || !actor.Can("barcode.print", job.BranchID) || !actor.CanAny("catalogue.view") {
		return fmt.Errorf("label permission revoked")
	}
	changed, err := model.Query[models.LabelJob]().WhereEq("id", id).WhereIn("status", []string{"queued", "rendering", "failed"}).Update(ctx, db.Values{"status": "rendering"})
	if err != nil {
		return err
	}
	if changed == 0 {
		return nil
	}
	var snapshot LabelSnapshot
	if err := json.Unmarshal([]byte(job.Snapshot), &snapshot); err != nil {
		return err
	}
	data, err := RenderLabels(snapshot, false)
	if err != nil {
		_, _ = model.Query[models.LabelJob]().WhereEq("id", id).Update(ctx, db.Values{"status": "failed", "error": err.Error()})
		return err
	}
	key := "inventory/" + stock.Ref(businessID) + "/labels/" + stock.Ref(id) + ".pdf"
	if err := storage.Put(ctx, key, data); err != nil {
		return err
	}
	_, err = model.Query[models.LabelJob]().WhereEq("id", id).Update(ctx, db.Values{"status": "ready", "storage_key": key, "error": ""})
	return err
}

func Enqueue(ctx context.Context, businessID, aggregateID int64, event string) error {
	item := models.InventoryOutbox{BusinessID: businessID, AggregateID: aggregateID, AggregateRevision: 1, EventType: event, Version: 1, Payload: "{}", Status: "pending", NextAttemptAt: date.Now(ctx)}
	return model.Create(ctx, &item)
}

func LabelMarker(ctx context.Context, userID, businessID, id int64, cancel bool) (stock.Result, error) {
	job, err := model.Query[models.LabelJob]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if err != nil {
		return stock.Result{}, auth.DenyAsNotFound()
	}
	return stock.Change(ctx, userID, businessID, "barcode.print", job.BranchID, "labels.marker", "", id, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		item, err := model.Query[models.LabelJob]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if cancel {
			if item.Status != "queued" {
				return stock.Result{}, stock.Conflict("INVALID_STATE", "Only queued label jobs can be cancelled.")
			}
			item.Status = "cancelled"
		} else {
			if item.Status != "ready" {
				return stock.Result{}, stock.Conflict("INVALID_STATE", "Only ready labels can be marked printed.")
			}
			item.Printed = true
		}
		if err := model.Save(ctx, &item); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Audit(ctx, actor, item.BranchID, "labels.marker_updated", "label_job", id, "User reported printed or requested cancellation", map[string]any{"printed": item.Printed, "status": item.Status}); err != nil {
			return stock.Result{}, err
		}
		return stock.Result{DocumentID: id, State: item.Status}, nil
	})
}

func stringsFields(value string) []string { return strings.Split(value, ",") }
