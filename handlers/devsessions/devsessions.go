// Package devsessions signs a developer in by email without a password, so an
// agent or a portal viewer lands on the site logged in. routes.Web registers it
// only in the local environment.
package devsessions

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

// Create finds or creates the user and player account for the email in the
// path, logs them in, and redirects to returnTo when it is a local path.
func Create(r *web.Request) *web.Response {
	email := strings.ToLower(strings.TrimSpace(r.PathValue("email")))
	name, _, ok := strings.Cut(email, "@")
	if !ok || name == "" {
		return web.Abort(http.StatusNotFound)
	}

	password, err := hash.Make(r, str.Random(40))
	if err != nil {
		return web.Fail(err)
	}
	user, _, err := model.FirstOrCreate[models.User](r,
		db.Values{"email": email},
		db.Values{"name": name, "password": password},
	)
	if err != nil {
		return web.Fail(err)
	}
	if _, _, err := model.FirstOrCreate[models.Account](r,
		db.Values{"user_id": user.ID},
		db.Values{"login_name": name, "email": email, "setup_language_id": 1},
	); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(safeReturnTo(r.URL.Query().Get("returnTo")))
}

// safeReturnTo keeps the redirect on this site: protocol-relative ("//host")
// and backslash ("/\host") paths would send the browser elsewhere.
func safeReturnTo(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.HasPrefix(path, "/\\") {
		return "/"
	}
	return path
}
