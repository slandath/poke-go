package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/guides"
	"app/handlers/halloffame"
	"app/handlers/lookup"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/teamenshrines"
	"app/handlers/teams"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/lookup", lookup.Index).Name("lookup.index")
	route.Get("/guides", guides.Index).Name("guides.index")
	route.Get("/guides/{guide}", guides.Show).Name("guides.show")
	route.Get("/guides/{guide}/{page...}", guides.ShowPage).Name("guides.page")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Post("/logout", sessions.Destroy).Name("logout")
	signedIn.Get("/teams", teams.Index).Name("teams.index")
	signedIn.Post("/teams", teams.Store).Name("teams.store")
	signedIn.Delete("/teams/{name}", teams.Destroy).Name("teams.destroy")
	signedIn.Post("/teams/enshrine", teamenshrines.Store).Name("teams.enshrine")
	signedIn.Get("/hall-of-fame", halloffame.Index).Name("hall-of-fame.index")
	signedIn.Delete("/hall-of-fame/{id}", halloffame.Destroy).Name("hall-of-fame.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
