package locale

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type updateLocaleForm struct {
	Locale string `json:"locale"`
}

func (f *updateLocaleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Locale, rule.Required, rule.In("en", "de")),
	)
}

// From returns the request's locale, "en" or "de": the one chosen in the
// session, else "de" when one of the user's accounts set German as its setup
// language.
func From(r *web.Request) (string, error) {
	if r.HasSession() {
		if saved, ok := r.Session().Value[string]("locale"); ok && (saved == "en" || saved == "de") {
			return saved, nil
		}
	}
	user := models.CurrentUser(r)
	if user == nil {
		return "en", nil
	}
	german, err := model.Query[models.Account]().WhereEq("user_id", user.ID).WhereEq("setup_language_id", 2).Exists(r)
	if err != nil {
		return "", err
	}
	if german {
		return "de", nil
	}
	return "en", nil
}

// Text picks the German or English text for the request's locale.
func Text(r *web.Request, en, de string) string {
	if l, err := From(r); err == nil && l == "de" {
		return de
	}
	return en
}

func Update(r *web.Request) *web.Response {
	var form updateLocaleForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	r.Session().Put("locale", form.Locale)

	return web.Back()
}
