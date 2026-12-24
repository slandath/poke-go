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
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	// Every page except login, OAuth and /up requires sign-in (spec 04).
	// A new public page is a stop-list change: it needs owner approval.
	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Get("/", welcome.Show)
	signedIn.Get("/lookup", lookup.Index).Name("lookup.index")
	signedIn.Get("/guides", guides.Index).Name("guides.index")
	signedIn.Get("/guides/{guide}", guides.Show).Name("guides.show")
	signedIn.Get("/guides/{guide}/{page...}", guides.ShowPage).Name("guides.page")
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
