package sessions

import (
	"errors"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type loginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *loginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// Create renders the login page.
func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

// Store authenticates the user and establishes a session.
func Store(r *web.Request) *web.Response {
	var form loginForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	key := "login:" + strings.ToLower(strings.TrimSpace(form.Email)) + "|" + r.IP()
	limit := rate.Per(5, time.Minute)
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Please try again later."))
		}
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)

	return auth.RedirectIntendedRoute("reports.index")
}

// Destroy logs out the current user.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("login")
}
