package access

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type Activation struct {
	Name       string `json:"name"`
	Currency   string `json:"currency"`
	Timezone   string `json:"timezone"`
	BranchName string `json:"branch_name"`
}

func (f *Activation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Currency, rule.Required, rule.In("KES", "USD", "EUR", "GBP", "UGX", "TZS")), rule.Field(&f.Timezone, rule.Required, rule.Max(80)), rule.Field(&f.BranchName, rule.Required, rule.Max(255)))
}

func Activate(ctx context.Context, userID int64, form Activation) (models.Business, error) {
	var business models.Business
	if err := Validate(ctx, &form); err != nil {
		return business, err
	}
	if _, err := time.LoadLocation(form.Timezone); err != nil {
		return business, Invalid("timezone", "Choose a valid IANA timezone.")
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		application, err := model.Query[models.Application]().WhereEq("users_id", userID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return Invalid("application", "Complete your business application before activation.")
		}
		if err != nil {
			return err
		}
		if !application.IsApplicationComplete {
			return Invalid("application", "Complete your business application before activation.")
		}
		existing, err := model.Query[models.Business]().WhereEq("source_application_id", application.ID).First(ctx)
		if err == nil {
			business = existing
			_, err = models.LoadWorkspaceAccess(ctx, userID, business.ID)
			return err
		}
		if !db.IsNotFound(err) {
			return err
		}
		business = models.Business{ID: newID(ctx), SourceApplicationID: application.ID, Name: form.Name, Currency: form.Currency, Timezone: form.Timezone, Status: "active", EntitlementStatus: "provisional", PlanID: application.PlanID, AuthzRevision: 1}
		if err := model.Create(ctx, &business); err != nil {
			return err
		}
		ownerRole, err := seedRoles(ctx, business.ID)
		if err != nil {
			return err
		}
		initial := models.Branch{ID: newID(ctx), BusinessID: business.ID, Code: "MAIN", Name: form.BranchName, Timezone: form.Timezone, Status: "active"}
		if err := model.Create(ctx, &initial); err != nil {
			return err
		}
		location := models.Location{ID: newID(ctx), BusinessID: business.ID, BranchID: initial.ID, Code: "MAIN", Name: "Main stockroom", Kind: "store", Status: "active"}
		if err := model.Create(ctx, &location); err != nil {
			return err
		}
		member := models.Membership{ID: newID(ctx), BusinessID: business.ID, UserID: userID, Status: "active", AuthzRevision: 1}
		if err := model.Create(ctx, &member); err != nil {
			return err
		}
		assignment := models.RoleAssignment{ID: newID(ctx), BusinessID: business.ID, MembershipID: member.ID, RoleID: ownerRole.ID}
		if err := model.Create(ctx, &assignment); err != nil {
			return err
		}
		for _, operation := range []string{"purchasing.approve", "adjustments.approve", "counts.reconcile", "transfers.resolve_loss", "credit.exceptions.approve", "credit.writeoff.approve"} {
			policy := models.ApprovalPolicy{ID: newID(ctx), BusinessID: business.ID, Operation: operation, ThresholdMinor: 0, Independent: true, Revision: 1}
			if err := model.Create(ctx, &policy); err != nil {
				return err
			}
		}
		if err := models.EnsureInventoryDefaults(ctx, business.ID); err != nil {
			return err
		}
		return audit(ctx, models.WorkspaceAccess{Business: business, Membership: member}, 0, "business.activated", "business", business.ID, "Owner activation", map[string]any{"source_application_id": application.ID})
	})
	return business, err
}

type BranchInput struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	Timezone string `json:"timezone"`
	Status   string `json:"status"`
}

func (f *BranchInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Code, rule.Required, rule.Max(40)), rule.Field(&f.Timezone, rule.Required, rule.Max(80)), rule.Field(&f.Status, rule.Required, rule.In("active", "archived")))
}

func SaveBranch(ctx context.Context, userID, businessID, id int64, form BranchInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	if _, err := time.LoadLocation(form.Timezone); err != nil {
		return Invalid("timezone", "Choose a valid IANA timezone.")
	}
	return Change(ctx, userID, businessID, "branches.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		item := models.Branch{ID: newID(ctx), BusinessID: businessID}
		if id != 0 {
			var err error
			item, err = model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
			if db.IsNotFound(err) {
				return auth.DenyAsNotFound()
			}
			if err != nil {
				return err
			}
		}
		duplicate, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("code", strings.ToUpper(form.Code)).Where("id", "!=", item.ID).Count(ctx)
		if err != nil {
			return err
		}
		if duplicate > 0 {
			return Invalid("code", "This branch code is already in use.")
		}
		if id != 0 && form.Status == "archived" {
			count, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("status", "active").Count(ctx)
			if err != nil {
				return err
			}
			if count <= 1 && item.Status == "active" {
				return Invalid("status", "Keep at least one active branch.")
			}
		}
		before := item
		item.Name = form.Name
		item.Code = strings.ToUpper(form.Code)
		item.Timezone = form.Timezone
		item.Status = form.Status
		if id == 0 {
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
		} else if err := model.Save(ctx, &item); err != nil {
			return err
		}
		if err := revise(ctx, businessID); err != nil {
			return err
		}
		return audit(ctx, actor, item.ID, "branch.saved", "branch", item.ID, "Branch settings updated", map[string]any{"before": before, "after": item})
	})
}

type LocationInput struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	BranchID int64  `json:"branch_id,string"`
	Kind     string `json:"kind"`
	Status   string `json:"status"`
}

func (f *LocationInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Code, rule.Required, rule.Max(40)), rule.Field(&f.BranchID, rule.Min(1)), rule.Field(&f.Kind, rule.Required, rule.In("store", "warehouse", "bin")), rule.Field(&f.Status, rule.Required, rule.In("active", "archived")))
}
func SaveLocation(ctx context.Context, userID, businessID, id int64, form LocationInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	return Change(ctx, userID, businessID, "locations.manage", form.BranchID, func(ctx context.Context, actor models.WorkspaceAccess) error {
		if err := branch(ctx, businessID, form.BranchID); err != nil {
			return err
		}
		item := models.Location{ID: newID(ctx), BusinessID: businessID, BranchID: form.BranchID}
		if id != 0 {
			var err error
			item, err = model.Query[models.Location]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
			if db.IsNotFound(err) {
				return auth.DenyAsNotFound()
			}
			if err != nil {
				return err
			}
			if item.BranchID != form.BranchID {
				return Invalid("branch_id", "A location cannot be moved to another branch.")
			}
		}
		duplicate, err := model.Query[models.Location]().WhereEq("business_id", businessID).WhereEq("branch_id", form.BranchID).WhereEq("code", strings.ToUpper(form.Code)).Where("id", "!=", item.ID).Count(ctx)
		if err != nil {
			return err
		}
		if duplicate > 0 {
			return Invalid("code", "This location code is already in use.")
		}
		before := item
		item.Name = form.Name
		item.Code = strings.ToUpper(form.Code)
		item.Kind = form.Kind
		item.Status = form.Status
		if id == 0 {
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
		} else if err := model.Save(ctx, &item); err != nil {
			return err
		}
		return audit(ctx, actor, item.BranchID, "location.saved", "location", item.ID, "Location settings updated", map[string]any{"before": before, "after": item})
	})
}

type BusinessInput struct {
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
}

func (f *BusinessInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Timezone, rule.Required, rule.Max(80)))
}
func SaveBusiness(ctx context.Context, userID, businessID int64, form BusinessInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	if _, err := time.LoadLocation(form.Timezone); err != nil {
		return Invalid("timezone", "Choose a valid IANA timezone.")
	}
	return Change(ctx, userID, businessID, "branches.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		item := actor.Business
		item.Name = form.Name
		item.Timezone = form.Timezone
		if err := model.Save(ctx, &item); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "business.updated", "business", item.ID, "Business settings updated", map[string]any{"before": actor.Business, "after": item})
	})
}
