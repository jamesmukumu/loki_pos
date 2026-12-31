package stock

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
	"app/services"
)

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e *Error) Error() string            { return e.Message }
func (e *Error) StatusCode() int          { return e.Status }
func Conflict(code, message string) error { return &Error{code, message, 409} }
func Invalid(message string) error        { return &Error{"VALIDATION_FAILED", message, 422} }
func NewID(ctx context.Context) int64     { return services.From(ctx).Snowflake.Generate().Int64() }
func Ref(id int64) string                 { return strconv.FormatInt(id, 10) }
func Hash(value any) string {
	data, _ := json.Marshal(value)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}
func Q(value string) (numeric.Decimal, error) {
	d, err := numeric.Parse(value)
	if err != nil || d.Scale() > 6 || d.Abs().Cmp(numeric.MustParse("99999999999999.999999")) > 0 {
		return numeric.Decimal{}, Invalid("Enter an exact quantity with at most six decimal places.")
	}
	return d.Round(6), nil
}
func Cost(value string) (numeric.Decimal, error) {
	d, err := numeric.Parse(value)
	if err != nil || d.Scale() > 8 || d.Sign() < 0 || d.Cmp(numeric.MustParse("9999999999999999.99999999")) > 0 {
		return numeric.Decimal{}, Invalid("Enter a nonnegative cost with at most eight decimal places.")
	}
	return d.Round(8), nil
}

type Result struct {
	DocumentID    int64  `json:"document_id,string"`
	State         string `json:"state"`
	Revision      int64  `json:"revision"`
	JournalID     int64  `json:"journal_id,string"`
	CorrelationID string `json:"correlation_id"`
}

func RequireKey(key string) error {
	if len(strings.TrimSpace(key)) < 8 || len(key) > 100 {
		return Invalid("An Idempotency-Key between 8 and 100 characters is required.")
	}
	return nil
}

// Change owns the outer transaction. Inner actions receive its context and never publish external effects.
func Change(ctx context.Context, userID, businessID int64, permission string, branchID int64, operation, key string, command any, action func(context.Context, models.WorkspaceAccess) (Result, error)) (Result, error) {
	started := time.Now()
	rootCommand := !db.InTransaction(ctx)
	var result Result
	err := db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		if _, err := model.Query[models.Business]().WhereEq("id", businessID).WhereEq("status", "active").SharedLock().First(ctx); db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		} else if err != nil {
			return err
		}
		if _, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("user_id", userID).WhereEq("status", "active").SharedLock().First(ctx); db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		} else if err != nil {
			return err
		}
		actor, err := models.LoadWorkspaceAccess(ctx, userID, businessID)
		if err != nil {
			return err
		}
		if !actor.Can(permission, branchID) {
			return auth.Deny("You do not have permission for this operation or branch.")
		}
		var record models.IdempotencyRecord
		if key != "" {
			if err := RequireKey(key); err != nil {
				return err
			}
			record, _, err = model.FirstOrCreate[models.IdempotencyRecord](ctx, db.Values{"business_id": businessID, "operation": operation, "request_key": key}, db.Values{"id": NewID(ctx), "payload_hash": Hash(command), "result": "", "actor_id": actor.Membership.ID})
			if err != nil {
				return err
			}
			record, err = model.Query[models.IdempotencyRecord]().WhereEq("id", record.ID).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
			if record.PayloadHash != Hash(command) {
				return Conflict("IDEMPOTENCY_CONFLICT", "This key was used for a different request.")
			}
			if record.Result != "" {
				return json.Unmarshal([]byte(record.Result), &result)
			}
		}
		if branchID != 0 {
			block, err := model.Query[models.PostingBlock]().WhereEq("business_id", businessID).WhereEq("branch_id", branchID).WhereEq("active", true).Count(ctx)
			if err != nil {
				return err
			}
			if block > 0 {
				return Conflict("POSTING_BLOCKED", "Posting is blocked pending reconciliation.")
			}
		}
		result, err = action(ctx, actor)
		if err != nil {
			return err
		}
		if result.CorrelationID == "" {
			result.CorrelationID = Ref(NewID(ctx))
		}
		if key != "" {
			data, err := json.Marshal(result)
			if err != nil {
				return err
			}
			record.Result = string(data)
			return model.Save(ctx, &record)
		}
		return nil
	})
	if db.IsUniqueViolation(err) {
		err = Conflict("DUPLICATE_SOURCE", "This reference or source operation has already been recorded.")
	}
	if db.FailureOf(err) == db.Deadlock || db.FailureOf(err) == db.LockTimeout {
		err = &Error{"POSTING_BUSY", "Stock is busy. Retry with the same idempotency key.", 503}
	}
	if rootCommand {
		slog.InfoContext(ctx, "Stock command completed", "business_id", businessID, "branch_id", branchID, "operation", operation, "duration_ms", time.Since(started).Milliseconds(), "succeeded", err == nil)
	}
	return result, err
}

func Audit(ctx context.Context, actor models.WorkspaceAccess, branchID int64, operation, resource string, id int64, reason string, changes any) error {
	return access.RecordAudit(ctx, actor, branchID, operation, resource, id, reason, changes)
}

func Outbox(ctx context.Context, actor models.WorkspaceAccess, doc models.StockDocument, event string, journalID int64) error {
	payload, err := json.Marshal(map[string]any{"business_id": Ref(actor.Business.ID), "branch_id": Ref(doc.BranchID), "document_id": Ref(doc.ID), "revision": doc.Revision, "journal_id": Ref(journalID)})
	if err != nil {
		return err
	}
	item := models.InventoryOutbox{BusinessID: actor.Business.ID, AggregateID: doc.ID, AggregateRevision: doc.Revision, EventType: event, Version: 1, Payload: string(payload), Status: "pending", NextAttemptAt: date.Now(ctx)}
	return model.Create(ctx, &item)
}

func Document(ctx context.Context, businessID, id int64, lock bool) (models.StockDocument, error) {
	q := model.Query[models.StockDocument]().WhereEq("business_id", businessID).WhereEq("id", id)
	if lock {
		q = q.LockForUpdate()
	}
	doc, err := q.First(ctx)
	if db.IsNotFound(err) {
		err = auth.DenyAsNotFound()
	}
	return doc, err
}
func Lines(ctx context.Context, businessID, documentID int64) ([]models.StockDocumentLine, error) {
	return model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", documentID).OrderBy("variant_id").OrderBy("id").Get(ctx)
}
func Revision(doc models.StockDocument, revision int64) error {
	if doc.Revision != revision {
		return Conflict("REVISION_CONFLICT", "This document changed. Reload it before continuing.")
	}
	return nil
}
func Today(ctx context.Context, timezone string) string {
	zone, err := time.LoadLocation(timezone)
	if err != nil {
		zone = time.UTC
	}
	return date.Now(ctx).In(zone).Format("2006-01-02")
}
