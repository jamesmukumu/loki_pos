package access

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

const WelcomeGuide = "workspace-welcome"
const WelcomeGuideVersion = 1
const DashboardGuide = "admin-dashboard"

type GuideInput struct {
	Version int    `json:"version"`
	StepKey string `json:"step_key"`
	Status  string `json:"status"`
}

func (f *GuideInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.In(WelcomeGuideVersion)),
		rule.Field(&f.StepKey, rule.Required, rule.Max(40)),
		rule.Field(&f.Status, rule.In("in_progress", "skipped", "completed")))
}

func GuideProgress(ctx context.Context, actor models.WorkspaceAccess) (models.UserGuideProgress, error) {
	return GuideProgressFor(ctx, actor, WelcomeGuide)
}

func KnownGuide(key string) bool { return key == WelcomeGuide || key == DashboardGuide }

func GuideProgressFor(ctx context.Context, actor models.WorkspaceAccess, key string) (models.UserGuideProgress, error) {
	if !KnownGuide(key) {
		return models.UserGuideProgress{}, auth.DenyAsNotFound()
	}
	progress, err := model.Query[models.UserGuideProgress]().WhereEq("business_id", actor.Business.ID).WhereEq("user_id", actor.Membership.UserID).WhereEq("guide_key", key).WhereEq("version", WelcomeGuideVersion).First(ctx)
	if db.IsNotFound(err) {
		step := "welcome"
		if key == DashboardGuide {
			step = "overview"
		}
		return models.UserGuideProgress{GuideKey: key, Version: WelcomeGuideVersion, StepKey: step, Status: "new"}, nil
	}
	return progress, err
}

func SaveGuide(ctx context.Context, actor models.WorkspaceAccess, form GuideInput) error {
	return SaveGuideFor(ctx, actor, WelcomeGuide, form)
}

func SaveGuideFor(ctx context.Context, actor models.WorkspaceAccess, key string, form GuideInput) error {
	if !KnownGuide(key) {
		return auth.DenyAsNotFound()
	}
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	if !guideStepAllowed(actor, key, form.StepKey) {
		return Invalid("step_key", "This guide step is not available to your role.")
	}
	// Serialize progress writes with membership changes; no permission state is cached.
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Business]().WhereEq("id", actor.Business.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		fresh, err := models.LoadWorkspaceAccess(ctx, actor.Membership.UserID, actor.Business.ID)
		if err != nil {
			return err
		}
		if !guideStepAllowed(fresh, key, form.StepKey) {
			return Invalid("step_key", "This guide step is not available to your role.")
		}
		_, _, err = model.UpdateOrCreate[models.UserGuideProgress](ctx,
			db.Values{"business_id": fresh.Business.ID, "user_id": fresh.Membership.UserID, "guide_key": key, "version": WelcomeGuideVersion},
			db.Values{"step_key": form.StepKey, "status": form.Status})
		return err
	})
}

func guideStepAllowed(actor models.WorkspaceAccess, key, step string) bool {
	if key == WelcomeGuide {
		switch step {
		case "welcome", "context", "inventory", "actions":
			return true
		case "team":
			return actor.Can("staff.manage", 0) || actor.Can("roles.manage", 0)
		default:
			return false
		}
	}
	approvals := false
	for operation := range approvalRequestPermissions {
		approvals = approvals || actor.CanAny(operation)
	}
	switch step {
	case "overview", "business", "inventory", "catalogue", "stock-control", "procurement", "insights", "actions", "attention", "account", "finish":
		return true
	case "branch":
		return len(actor.Visible().Branches) > 0
	case "settings":
		return actor.Can("branches.manage", 0) || actor.CanAny("locations.manage")
	case "business-settings", "branches":
		return actor.Can("branches.manage", 0)
	case "locations":
		return actor.CanAny("locations.manage")
	case "team":
		return actor.Can("staff.manage", 0) || actor.Can("roles.manage", 0) || actor.CanAny("audit.view") || actor.CanAny("approvals.manage") || approvals
	case "staff", "invitations":
		return actor.Can("staff.manage", 0)
	case "invitation-recovery":
		return actor.Can("staff.manage", 0)
	case "ownership":
		return actor.Owner && actor.Can("ownership.transfer", 0)
	case "approval-policies":
		return actor.Can("approvals.manage", 0)
	case "roles":
		return actor.Can("roles.manage", 0)
	case "approvals":
		return actor.CanAny("approvals.manage") || approvals
	case "audit":
		return actor.CanAny("audit.view")
	default:
		return false
	}
}
