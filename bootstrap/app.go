package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/workflows"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Workflows: workflows.All,

		Services: laravel.BuildServices(services.New),
	}
}

type sharedUser struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	IsAdmin bool   `json:"is_admin"`
}

func share(r *web.Request) (inertia.Props, error) {
	var authUser *sharedUser
	defaultLocale := "en"

	if user := models.CurrentUser(r); user != nil {
		accounts, err := model.Query[models.Account]().WhereEq("user_id", user.ID).Get(r)
		if err != nil {
			return nil, err
		}
		isAdmin := false
		for _, acct := range accounts {
			if acct.IsAdmin {
				isAdmin = true
			}
			if acct.SetupLanguageID == 2 {
				defaultLocale = "de"
			}
		}
		authUser = &sharedUser{
			ID:      user.ID,
			Name:    user.Name,
			Email:   user.Email,
			IsAdmin: isAdmin,
		}
	}

	var status any
	locale := defaultLocale
	if r.HasSession() {
		status = r.Session().Get("status")
		if saved, ok := r.Session().Value[string]("locale"); ok && (saved == "en" || saved == "de") {
			locale = saved
		}
	}

	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    status,
		"auth.user": authUser,
		"locale":    locale,
	}, nil
}
