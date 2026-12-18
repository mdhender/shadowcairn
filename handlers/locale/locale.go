package locale

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type updateLocaleForm struct {
	Locale string `json:"locale"`
}

func (f *updateLocaleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Locale, rule.Required, rule.In("en", "de")),
	)
}

func Update(r *web.Request) *web.Response {
	var form updateLocaleForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	r.Session().Put("locale", form.Locale)

	return web.Back()
}
