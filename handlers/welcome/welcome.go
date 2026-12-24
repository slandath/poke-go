package welcome

import (
	"go.laravel.com/web"
)

// Show sends signed-in users to their teams. The route sits behind the login
// wall, so a signed-out visitor is redirected to /login before reaching it.
func Show(*web.Request) *web.Response {
	return web.Redirect("/teams")
}
