package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
)

func TestAuthPagesRender(t *testing.T) {
	client := tests.New(t)
	for path, page := range map[string]string{"/login": "Auth/Login", "/register": "Auth/Register", "/forgot-password": "Auth/ForgotPassword"} {
		client.Get(path).AssertOK().AssertInertia(page)
	}
}

func TestRegistrationCreatesAnUnverifiedNonAdminAndLogsIn(t *testing.T) {
	client := tests.New(t)
	form := url.Values{"name": {"New Cashier"}, "email": {"CASHIER@example.com"}, "phone_number": {"+254712345678"}, "password": {"safe-password"}, "password_confirmation": {"safe-password"}, "is_admin": {"true"}, "sex": {"male"}}
	client.Post("/register", form).AssertRedirect("/applications").AssertAuthenticated()
	user, err := model.Query[models.User]().WhereEq("email", "cashier@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.IsAdmin || user.EmailVerifiedAt != nil || user.Sex != "rather not say" {
		t.Fatalf("unexpected registration defaults: admin=%v verified=%v sex=%s", user.IsAdmin, user.EmailVerifiedAt, user.Sex)
	}
	if !hash.Check("safe-password", user.Password) {
		t.Fatal("password was not hashed correctly")
	}
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "phone_number": "+254712345678"})
}

func TestRegistrationIsOpenToAuthenticatedUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).Get("/register").AssertOK()
	client.ActingAs(&user).Post("/register", url.Values{"name": {"Another Cashier"}, "email": {"another@example.com"}, "phone_number": {"+254711111111"}, "password": {"safe-password"}, "password_confirmation": {"safe-password"}}).AssertRedirect("/applications").AssertAuthenticated()
	client.AssertDatabaseHas("users", db.Values{"email": "another@example.com", "is_admin": false})
}

func TestRegistrationValidatesRequiredUniqueAndConfirmedFields(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", url.Values{}).AssertInvalid("name", "email", "phone_number", "password")
	user := client.Create(factories.User)
	client.Post("/register", url.Values{"name": {user.Name}, "email": {user.Email}, "phone_number": {user.PhoneNumber}, "password": {"safe-password"}, "password_confirmation": {"different-password"}}).AssertInvalid("name", "email", "phone_number", "password")
	client.AssertDatabaseCount("users", 1)
}

func TestLoginRememberAndLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).AssertInvalid("email").AssertGuest()
	client.Post("/login", url.Values{"email": {strings.ToUpper(user.Email)}, "password": {"password"}, "remember": {"1"}}).AssertRedirect("/applications").AssertAuthenticatedAs(&user)
	client.Refresh(&user)
	if user.RememberToken == nil || *user.RememberToken == "" {
		t.Fatal("remember token was not stored")
	}
	client.Get("/login").AssertRedirect("/")
	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Post("/logout", nil).AssertRedirect("/login")
}

func TestLoginThrottlesRepeatedFailures(t *testing.T) {
	client := tests.New(t)
	form := url.Values{"email": {"missing@example.com"}, "password": {"wrong-password"}}
	for range 5 {
		client.Post("/login", form).AssertInvalid("email")
	}
	client.Post("/login", form).AssertInvalidMessage("email", "seconds")
}

func TestPasswordResetFlow(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/forgot-password")
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected one reset email, got %d", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword").AssertProp("email", user.Email).AssertProp("token", token)
	form := url.Values{"token": {token}, "email": {user.Email}, "password": {"new-password"}, "password_confirmation": {"mismatch"}}
	client.Post("/reset-password", form).AssertInvalid("password")
	form.Set("password_confirmation", "new-password")
	client.Post("/reset-password", form).AssertRedirect("/login").AssertGuest()
	client.Get(link.RequestURI()).AssertRedirect("/forgot-password")
	client.Post("/reset-password", form).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).AssertRedirect("/applications").AssertAuthenticatedAs(&user)
}

func TestPasswordResetDoesNotExposeUnknownEmailsAndThrottlesResends(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/forgot-password", url.Values{"email": {"not-an-email"}}).AssertInvalid("email")
	client.Post("/forgot-password", url.Values{"email": {"missing@example.com"}}).AssertRedirect("/forgot-password")
	if len(emails.Queued[auth.ResetPasswordEmail]()) != 0 {
		t.Fatal("unknown email received a reset link")
	}
	user := client.Create(factories.User)
	for range 2 {
		client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/forgot-password")
	}
	if len(emails.Queued[auth.ResetPasswordEmail]()) != 1 {
		t.Fatal("repeated reset requests should send only one email")
	}
}

func TestExpiredAndInvalidResetLinks(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	client.Get("/reset-password/invalid?email=" + url.QueryEscape(user.Email)).AssertRedirect("/forgot-password")
	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/forgot-password")
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatal("expected a reset email")
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(61 * time.Minute)
	client.Get(link.RequestURI()).AssertRedirect("/forgot-password")
	client.Post("/reset-password", url.Values{"token": {strings.TrimPrefix(link.Path, "/reset-password/")}, "email": {user.Email}, "password": {"new-password"}, "password_confirmation": {"new-password"}}).AssertInvalid("email")
}
