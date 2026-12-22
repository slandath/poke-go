package bootstrap

import (
	"context"
	"text/template"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/handlers/sociallogin"
	"app/jobs"
	"app/listeners"
	"app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/pokeapi"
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
			m.Web.Append(web.MiddlewareFunc(middleware.ShareNav))
		},
		Views: resources.Views,
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{"gameVersion": pokeapi.GameVersionLabel}
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Features:  features.All,

		Services: laravel.BuildServices(services.New),

		Register: func(app *laravel.Registrar) error {
			app.SocialProvider("discord", social.OAuth2{
				AuthorizeURL: "https://discord.com/oauth2/authorize",
				TokenURL:     "https://discord.com/api/oauth2/token",
				Scopes:       []string{"identify", "email"},
				ClientID:     app.Env().String("DISCORD_CLIENT_ID", ""),
				ClientSecret: app.Env().String("DISCORD_CLIENT_SECRET", ""),
				User:         sociallogin.DiscordUser,
			})

			return nil
		},
	}
}
