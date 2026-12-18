package welcome

import (
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.Redirect("/teams")
	}

	return web.View("welcome", nil)
}
