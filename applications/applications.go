package applications

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Business struct {
	Revision                  int     `json:"revision"`
	InstitutionName           string  `json:"institution_name"`
	InstitutionEmail          string  `json:"institution_email" transform:"lowercase"`
	InstitutionPrimaryPhone   string  `json:"institution_primary_phone"`
	InstitutionSecondaryPhone *string `json:"institution_secondary_phone"`
}

func (f *Business) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Revision, rule.Min(0)),
		rule.Field(&f.InstitutionName, rule.Required, rule.Max(255)),
		rule.Field(&f.InstitutionEmail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.InstitutionPrimaryPhone, rule.Required, rule.Max(255)),
		rule.Field(&f.InstitutionSecondaryPhone, rule.Max(255)),
	)
}

type Operations struct {
	Revision     int    `json:"revision"`
	BusinessType string `json:"business_type"`
	Employees    int    `json:"institution_number_of_employees"`
	Payment      string `json:"common_payment_option_used"`
	Demo         bool   `json:"has_requested_demo"`
}

func (f *Operations) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Revision, rule.Min(0)),
		rule.Field(&f.BusinessType, rule.Required, rule.In("Hotel Industry", "Wines and Spirits", "Carwash", "Other")),
		rule.Field(&f.Employees, rule.Min(0), rule.Max(32767)),
		rule.Field(&f.Payment, rule.Required, rule.In("Mpesa", "Cash", "Card", "Bank Transfer")),
	)
}

type Submission struct {
	Revision int   `json:"revision"`
	PlanID   int64 `json:"plans_id"`
}

func (f *Submission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Revision, rule.Min(0)),
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
	)
}

func Find(ctx context.Context, userID int64) (*models.Application, error) {
	application, err := model.Query[models.Application]().WhereEq("users_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &application, nil
}

type PageData struct {
	Application *models.Application
	Plans       []models.Plan
}

func Load(ctx context.Context, userID int64) (PageData, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		application *models.Application
		plans       []models.Plan
		err         error
	}
	results := make(chan result, 2)
	go func() {
		application, err := Find(ctx, userID)
		results <- result{application: application, err: err}
	}()
	go func() {
		plans, err := model.Query[models.Plan]().WhereEq("is_published", true).WhereNull("deleted_at").OrderBy("plan_fee_annually").OrderBy("id").Get(ctx)
		results <- result{plans: plans, err: err}
	}()
	var data PageData
	var firstErr error
	for range 2 {
		r := <-results
		if r.err != nil && firstErr == nil {
			firstErr = r.err
			cancel()
		}
		if r.application != nil {
			data.Application = r.application
		}
		if r.plans != nil {
			data.Plans = r.plans
		}
	}
	return data, firstErr
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

func validate[T any](ctx context.Context, form *T) error {
	fields, err := validation.Validate(ctx, form)
	if err != nil {
		return err
	}
	if len(fields) > 0 {
		return &web.InputError{Fields: fields}
	}
	return nil
}

func saveStep(ctx context.Context, userID int64, revision, step int, update func(context.Context, *models.Application) error) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Lock the owner as well, so competing first saves cannot create two drafts.
		if _, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		existing, err := model.Query[models.Application]().WhereEq("users_id", userID).LockForUpdate().First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		application := &existing
		if db.IsNotFound(err) {
			application = &models.Application{UserID: userID}
		}
		if application.IsApplicationComplete {
			if step == 3 {
				return nil
			}
			return invalid("application", "This application has already been submitted.")
		}
		if application.Revision != revision {
			return invalid("revision", "Your application changed in another tab. Reload the latest saved version before continuing.")
		}
		if application.CompletedStep < step-1 {
			return invalid("step", "Complete and save the previous step first.")
		}
		if err := update(ctx, application); err != nil {
			return err
		}
		application.Revision++
		if application.ID == 0 {
			application.ApplicationRef = services.From(ctx).Snowflake.Generate().Int64()
			return model.Create(ctx, application)
		}
		return model.Save(ctx, application)
	})
	if db.IsUniqueViolation(err) {
		return invalid("application", "These business details were just used by another application. Review the business name, email and phone, then try again.")
	}
	return err
}

func uniqueBusiness(ctx context.Context, application *models.Application) error {
	for _, field := range []struct{ name, value string }{
		{"institution_name", application.InstitutionName},
		{"institution_email", application.InstitutionEmail},
		{"institution_primary_phone", application.InstitutionPrimaryPhone},
	} {
		exists, err := model.Query[models.Application]().WhereEq(field.name, field.value).WhereNe("id", application.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			return invalid(field.name, "These business details are already used by another application.")
		}
	}
	return nil
}

func SaveBusiness(ctx context.Context, userID int64, form Business) error {
	return saveStep(ctx, userID, form.Revision, 1, func(ctx context.Context, application *models.Application) error {
		if err := validate(ctx, &form); err != nil {
			return err
		}
		application.InstitutionName = form.InstitutionName
		application.InstitutionEmail = form.InstitutionEmail
		application.InstitutionPrimaryPhone = form.InstitutionPrimaryPhone
		application.InstitutionSecondaryPhone = form.InstitutionSecondaryPhone
		if err := uniqueBusiness(ctx, application); err != nil {
			return err
		}
		application.CompletedStep = max(1, application.CompletedStep)
		return nil
	})
}

func SaveOperations(ctx context.Context, userID int64, form Operations) error {
	return saveStep(ctx, userID, form.Revision, 2, func(ctx context.Context, application *models.Application) error {
		if err := validate(ctx, &form); err != nil {
			return err
		}
		application.BusinessType = form.BusinessType
		application.InstitutionNumberOfEmployees = int16(form.Employees)
		application.CommonPaymentOptionUsed = form.Payment
		application.HasRequestedDemo = form.Demo
		application.CompletedStep = 2
		return nil
	})
}

func Submit(ctx context.Context, userID int64, form Submission) error {
	return saveStep(ctx, userID, form.Revision, 3, func(ctx context.Context, application *models.Application) error {
		business := Business{InstitutionName: application.InstitutionName, InstitutionEmail: application.InstitutionEmail, InstitutionPrimaryPhone: application.InstitutionPrimaryPhone, InstitutionSecondaryPhone: application.InstitutionSecondaryPhone}
		operations := Operations{BusinessType: application.BusinessType, Employees: int(application.InstitutionNumberOfEmployees), Payment: application.CommonPaymentOptionUsed, Demo: application.HasRequestedDemo}
		if err := validate(ctx, &business); err != nil {
			return err
		}
		if err := validate(ctx, &operations); err != nil {
			return err
		}
		if err := validate(ctx, &form); err != nil {
			return err
		}
		if err := uniqueBusiness(ctx, application); err != nil {
			return err
		}
		plan, err := model.Query[models.Plan]().WhereEq("id", form.PlanID).WhereEq("is_published", true).WhereNull("deleted_at").LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return invalid("plans_id", "This plan is no longer available. Please choose another plan.")
		}
		if err != nil {
			return fmt.Errorf("load selected plan: %w", err)
		}
		application.PlanID = &plan.ID
		application.IsApplicationComplete = true
		application.CompletedStep = 3
		return nil
	})
}
