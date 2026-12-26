package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/jobs"
	"app/models"
)

func tokenDigest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func invitationToken() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return hex.EncodeToString(data), nil
}

type InvitationInput struct {
	Email  string            `json:"email" transform:"lowercase"`
	Grants []AssignmentInput `json:"grants"`
}

func (f *InvitationInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func Invite(ctx context.Context, userID, businessID, id int64, form InvitationInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	if len(form.Grants) == 0 || len(form.Grants) > 50 {
		return Invalid("grants", "Select between 1 and 50 role assignments.")
	}
	token, err := invitationToken()
	if err != nil {
		return err
	}
	var invitation models.Invitation
	err = Change(ctx, userID, businessID, "staff.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		email := strings.ToLower(strings.TrimSpace(form.Email))
		for _, grant := range form.Grants {
			if _, err := eligibleRole(ctx, actor, grant.RoleID, grant.BranchID); err != nil {
				return err
			}
		}
		invitation = models.Invitation{ID: newID(ctx), BusinessID: businessID, Email: email, InvitedBy: actor.Membership.ID}
		if id != 0 {
			var err error
			invitation, err = model.Query[models.Invitation]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
			if db.IsNotFound(err) {
				return auth.DenyAsNotFound()
			}
			if err != nil {
				return err
			}
			if invitation.Status != "pending" {
				return Invalid("invitation", "Only pending invitations can be resent.")
			}
			if email != invitation.Email {
				return Invalid("email", "Resend must keep the invited email address.")
			}
			invitation.InvitedBy = actor.Membership.ID
		}
		existing, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
		if err == nil {
			count, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("user_id", existing.ID).WhereEq("status", "active").Count(ctx)
			if err != nil {
				return err
			}
			if count > 0 {
				return Invalid("email", "This person is already an active member.")
			}
		} else if !db.IsNotFound(err) {
			return err
		}
		if _, err := db.Table("invitations").WhereEq("business_id", businessID).WhereEq("email", email).WhereEq("status", "pending").Where("id", "!=", invitation.ID).Update(ctx, db.Values{"status": "cancelled"}); err != nil {
			return err
		}
		invitation.TokenDigest = tokenDigest(token)
		invitation.ExpiresAt = date.Now(ctx).Add(48 * time.Hour)
		invitation.Status = "pending"
		invitation.DeliveryStatus = "queued"
		if id == 0 {
			if err := model.Create(ctx, &invitation); err != nil {
				return err
			}
		} else {
			if err := model.Save(ctx, &invitation); err != nil {
				return err
			}
			if _, err := model.Query[models.InvitationGrant]().WhereEq("business_id", businessID).WhereEq("invitation_id", id).Delete(ctx); err != nil {
				return err
			}
		}
		seen := map[AssignmentInput]bool{}
		for _, grant := range form.Grants {
			if seen[grant] {
				continue
			}
			seen[grant] = true
			record := models.InvitationGrant{ID: newID(ctx), BusinessID: businessID, InvitationID: invitation.ID, RoleID: grant.RoleID, BranchID: grant.BranchID}
			if err := model.Create(ctx, &record); err != nil {
				return err
			}
		}
		return audit(ctx, actor, 0, "invitation.issued", "invitation", invitation.ID, "Staff invitation issued", map[string]any{"email": email, "grants": form.Grants})
	})
	if err != nil {
		return err
	}
	encrypted, err := crypt.EncryptString(ctx, token)
	if err == nil {
		_, err = queue.Dispatch(ctx, jobs.SendWorkspaceInvitation{InvitationID: invitation.ID, EncryptedToken: encrypted})
	}
	if err != nil {
		_, updateErr := db.Table("invitations").WhereEq("id", invitation.ID).Update(ctx, db.Values{"delivery_status": "failed"})
		if updateErr != nil {
			return updateErr
		}
		return Invalid("delivery", "Invitation saved, but delivery failed. Resend it from Invitations.")
	}
	return nil
}

func CancelInvitation(ctx context.Context, userID, businessID, id int64) error {
	return Change(ctx, userID, businessID, "staff.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		item, err := model.Query[models.Invitation]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
		if db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		}
		if err != nil {
			return err
		}
		if item.Status != "pending" {
			return Invalid("invitation", "Only pending invitations can be cancelled.")
		}
		item.Status = "cancelled"
		if err := model.Save(ctx, &item); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "invitation.cancelled", "invitation", id, "Invitation cancelled", nil)
	})
}

func FindInvitation(ctx context.Context, token string) (models.Invitation, error) {
	if len(token) != 64 {
		return models.Invitation{}, auth.DenyAsNotFound()
	}
	item, err := model.Query[models.Invitation]().WhereEq("token_digest", tokenDigest(token)).WhereEq("status", "pending").First(ctx)
	if db.IsNotFound(err) {
		return item, auth.DenyAsNotFound()
	}
	if err != nil {
		return item, err
	}
	if !item.ExpiresAt.After(date.Now(ctx)) {
		return item, Invalid("invitation", "This invitation expired. Ask an administrator to resend it.")
	}
	return item, nil
}

type AcceptanceInput struct {
	Name                 string `json:"name"`
	Phone                string `json:"phone"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *AcceptanceInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Phone, rule.Required, rule.Max(255)), rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed))
}

func AcceptInvitation(ctx context.Context, userID int64, token string, form AcceptanceInput) (models.User, models.Membership, error) {
	var user models.User
	var member models.Membership
	item, err := FindInvitation(ctx, token)
	if err != nil {
		return user, member, err
	}
	var password string
	if userID == 0 {
		if err := Validate(ctx, &form); err != nil {
			return user, member, err
		}
		password, err = hash.Make(ctx, form.Password)
		if err != nil {
			return user, member, err
		}
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Business]().WhereEq("id", item.BusinessID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		fresh, err := FindInvitation(ctx, token)
		if err != nil {
			return err
		}
		item = fresh
		inviter, err := model.Query[models.Membership]().WhereEq("business_id", item.BusinessID).WhereEq("id", item.InvitedBy).WhereEq("status", "active").First(ctx)
		if err != nil {
			return auth.Deny("The inviter no longer has authority. Request a new invitation.")
		}
		authority, err := models.LoadWorkspaceAccess(ctx, inviter.UserID, item.BusinessID)
		if err != nil {
			return err
		}
		if !authority.Can("staff.manage", 0) {
			return auth.Deny("The inviter no longer has permission to add staff.")
		}
		grants, err := model.Query[models.InvitationGrant]().WhereEq("business_id", item.BusinessID).WhereEq("invitation_id", item.ID).Get(ctx)
		if err != nil {
			return err
		}
		if len(grants) == 0 {
			return Invalid("invitation", "This invitation has no role assignments.")
		}
		for _, grant := range grants {
			if _, err := eligibleRole(ctx, authority, grant.RoleID, grant.BranchID); err != nil {
				return err
			}
		}
		if userID != 0 {
			user, err = model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
			if !strings.EqualFold(user.Email, item.Email) {
				return auth.Deny("Sign in with the email address this invitation was sent to.")
			}
		} else {
			exists, err := model.Query[models.User]().WhereEq("email", item.Email).Count(ctx)
			if err != nil {
				return err
			}
			if exists > 0 {
				return Invalid("invitation", "An account already exists for this email. Sign in before accepting.")
			}
			duplicate, err := model.Query[models.User]().WhereEq("name", form.Name).Count(ctx)
			if err != nil {
				return err
			}
			if duplicate > 0 {
				return Invalid("name", "This account name is already in use.")
			}
			duplicate, err = model.Query[models.User]().WhereEq("phone_number", form.Phone).Count(ctx)
			if err != nil {
				return err
			}
			if duplicate > 0 {
				return Invalid("phone", "This phone number is already in use.")
			}
			now := date.Now(ctx)
			user = models.User{Name: form.Name, Email: item.Email, PhoneNumber: form.Phone, Password: password, Sex: "rather not say", EmailVerifiedAt: &now}
			if err := model.Create(ctx, &user); err != nil {
				return err
			}
		}
		existing, err := model.Query[models.Membership]().WhereEq("business_id", item.BusinessID).WhereEq("user_id", user.ID).First(ctx)
		if err == nil {
			if existing.Status != "removed" {
				return Invalid("invitation", "This membership already exists. Ask an administrator to reactivate it.")
			}
			member = existing
			member.Status = "active"
			member.AuthzRevision++
			if err := model.Save(ctx, &member); err != nil {
				return err
			}
			if _, err := model.Query[models.RoleAssignment]().WhereEq("business_id", item.BusinessID).WhereEq("membership_id", member.ID).Delete(ctx); err != nil {
				return err
			}
		} else if db.IsNotFound(err) {
			member = models.Membership{ID: newID(ctx), BusinessID: item.BusinessID, UserID: user.ID, Status: "active", AuthzRevision: 1}
			if err := model.Create(ctx, &member); err != nil {
				return err
			}
		} else {
			return err
		}
		for _, grant := range grants {
			assignment := models.RoleAssignment{ID: newID(ctx), BusinessID: item.BusinessID, MembershipID: member.ID, RoleID: grant.RoleID, BranchID: grant.BranchID}
			if err := model.Create(ctx, &assignment); err != nil {
				return err
			}
		}
		now := date.Now(ctx)
		item.Status = "accepted"
		item.AcceptedAt = &now
		if err := model.Save(ctx, &item); err != nil {
			return err
		}
		if err := revise(ctx, item.BusinessID); err != nil {
			return err
		}
		return audit(ctx, models.WorkspaceAccess{Business: authority.Business, Membership: member}, 0, "invitation.accepted", "invitation", item.ID, "Invitation accepted", map[string]any{"inviter": inviter.ID})
	})
	return user, member, err
}
