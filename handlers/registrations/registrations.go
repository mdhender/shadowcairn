package registrations

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type registerForm struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	LoginName       string `json:"login_name"`
	Password        string `json:"password"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	SetupLanguageID int64  `json:"setup_language_id"`
}

func (f *registerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.LoginName, rule.Required, rule.Max(64)),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	var form registerForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:     strings.TrimSpace(form.Name),
		Email:    strings.ToLower(strings.TrimSpace(form.Email)),
		Password: hashed,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	langID := form.SetupLanguageID
	if langID != 2 {
		langID = 1
	}
	email := user.Email
	acct := models.Account{
		UserID:          &user.ID,
		LoginName:       strings.TrimSpace(form.LoginName),
		Email:           &email,
		FirstName:       optionalString(form.FirstName),
		LastName:        optionalString(form.LastName),
		SetupLanguageID: langID,
	}
	if err := model.Create(r, &acct); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("account.show")
}

func optionalString(s string) *string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
