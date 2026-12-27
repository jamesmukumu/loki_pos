package access

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type ProfileInput struct {
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
	userID      int64
}

func (f *ProfileInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), model.Unique[models.User]().Ignore(f.userID)),
		rule.Field(&f.PhoneNumber, rule.Required, rule.Max(255), model.Unique[models.User]().Ignore(f.userID)))
}

func CanEditProfile(actor models.WorkspaceAccess) bool {
	return actor.Owner && actor.Can("profile.update", 0)
}

func SaveProfile(ctx context.Context, userID, businessID int64, form ProfileInput) error {
	return Change(ctx, userID, businessID, "profile.update", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		if !CanEditProfile(actor) {
			return auth.Deny("Only the business owner with profile edit permission can update their own profile.")
		}
		user, err := model.Query[models.User]().WhereEq("id", userID).WhereNull("deleted_at").LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		form.userID = user.ID
		form.Name = strings.TrimSpace(form.Name)
		form.PhoneNumber = strings.TrimSpace(form.PhoneNumber)
		if err := Validate(ctx, &form); err != nil {
			return err
		}
		before := map[string]string{"name": user.Name, "phone_number": user.PhoneNumber}
		if user.Name == form.Name && user.PhoneNumber == form.PhoneNumber {
			return nil
		}
		if err := model.Update(ctx, &user, db.Values{"name": form.Name, "phone_number": form.PhoneNumber}); err != nil {
			if db.IsUniqueViolation(err) {
				return Invalid("profile", "That name or phone number is already in use. Please choose another.")
			}
			return err
		}
		return audit(ctx, actor, 0, "profile.updated", "user", user.ID, "Owner updated their own profile", map[string]any{"before": before, "after": map[string]string{"name": user.Name, "phone_number": user.PhoneNumber}})
	})
}
