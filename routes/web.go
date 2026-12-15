package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/reportdeliveries"
	"app/handlers/reports"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/reports", reports.Index).Name("reports.index")
		route.Get("/games/{game}/positions/{position}/report", reports.Show).Name("reports.show")
		route.Post("/games/{game}/positions/{position}/report/deliveries", reportdeliveries.Store).Name("reports.deliveries.store")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
