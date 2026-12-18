package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/accounttransactions"
	"app/handlers/bugs"
	"app/handlers/devsessions"
	"app/handlers/gm"
	"app/handlers/gmgames"
	"app/handlers/gmsetupdownloads"
	"app/handlers/gmsimulations"
	"app/handlers/gmtasks"
	"app/handlers/home"
	"app/handlers/locale"
	"app/handlers/moves"
	"app/handlers/news"
	"app/handlers/registrations"
	"app/handlers/reportdeliveries"
	"app/handlers/reports"
	"app/handlers/rss"
	"app/handlers/sessions"
	"app/handlers/setupcharacterchoices"
	"app/handlers/setupcharacters"
	"app/handlers/setupentities"
	"app/handlers/setuppositions"
	"app/handlers/setupsubmissions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Get("/news", news.Index).Name("news.index")
	route.Get("/feed.xml", rss.Index).Name("rss.index")
	route.Redirect("/faq", "/docs/").Name("faq.index")
	route.Put("/locale", locale.Update).Name("locale.update")

	if cfg.App.Env == config.Local {
		route.Get("/__dev/log-me-in/{email}", devsessions.Create).Name("dev.login")
	}

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Name("register.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/account", accounts.Show).Name("account.show")
		route.Patch("/account", accounts.Update).Name("account.update")
		route.Post("/accounts/{account}/transactions", accounttransactions.Store).Name("accounts.transactions.store")
		route.Get("/reports", reports.Index).Name("reports.index")
		route.Get("/games/{game}/positions/{position}/report", reports.Show).Name("reports.show")
		route.Post("/games/{game}/positions/{position}/report/deliveries", reportdeliveries.Store).Name("reports.deliveries.store")
		route.Get("/moves", moves.Index).Name("moves.index")
		route.Get("/games/{game}/positions/{position}/moves", moves.Show).Name("moves.show")
		route.Post("/games/{game}/positions/{position}/moves", moves.Store).Name("moves.store")
		route.Get("/gm", gm.Index).Name("gm.index")
		route.Post("/gm/games", gmgames.Store).Name("gm.games.store")
		route.Post("/gm/tasks", gmtasks.Store).Name("gm.tasks.store")
		route.Patch("/gm/games/{game}/tasks/{task}", gmtasks.Update).Name("gm.tasks.update")
		route.Post("/gm/games/{game}/simulate", gmsimulations.Store).Name("gm.simulations.store")
		route.Post("/gm/setup/{setup}/download", gmsetupdownloads.Store).Name("gm.setup.download")
		route.Get("/setup", setuppositions.Index).Name("setup.index")
		route.Post("/setup", setuppositions.Store).Name("setup.store")
		route.Get("/setup/{setup}", setuppositions.Show).Name("setup.show")
		route.Patch("/setup/{setup}", setuppositions.Update).Name("setup.update")
		route.Delete("/setup/{setup}", setuppositions.Destroy).Name("setup.destroy")
		route.Post("/setup/{setup}/entities", setupentities.Store).Name("setup.entities.store")
		route.Delete("/setup/{setup}/entities/{kind}/{entity}", setupentities.Destroy).Name("setup.entities.destroy")
		route.Patch("/setup/{setup}/characters/{character}", setupcharacters.Update).Name("setup.characters.update")
		route.Post("/setup/{setup}/characters/{character}/choices", setupcharacterchoices.Store).Name("setup.characters.choices.store")
		route.Patch("/setup/{setup}/characters/{character}/choices/{kind}/{choice}", setupcharacterchoices.Update).Name("setup.characters.choices.update")
		route.Delete("/setup/{setup}/characters/{character}/choices/{kind}/{choice}", setupcharacterchoices.Destroy).Name("setup.characters.choices.destroy")
		route.Post("/setup/{setup}/submission", setupsubmissions.Store).Name("setup.submission.store")
		route.Delete("/setup/{setup}/submission", setupsubmissions.Destroy).Name("setup.submission.destroy")
		route.Post("/news", news.Store).Name("news.store")
		route.Get("/bugs", bugs.Index).Name("bugs.index")
		route.Post("/bugs", bugs.Store).Name("bugs.store")
		route.Patch("/bugs/{bug}", bugs.Update).Name("bugs.update")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
