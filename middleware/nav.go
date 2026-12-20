package middleware

import (
	"strings"

	"go.laravel.com/view"
	"go.laravel.com/web"
)

// ShareNav shares which main navigation section the current request belongs to,
// so the layout can mark the active link with aria-current="page".
func ShareNav(r *web.Request, next web.Next) *web.Response {
	nav := ""
	switch {
	case strings.HasPrefix(r.URL.Path, "/teams"):
		nav = "teams"
	case strings.HasPrefix(r.URL.Path, "/hall-of-fame"):
		nav = "hall-of-fame"
	case strings.HasPrefix(r.URL.Path, "/lookup"):
		nav = "lookup"
	case strings.HasPrefix(r.URL.Path, "/guides"):
		nav = "guides"
	case strings.HasPrefix(r.URL.Path, "/login"):
		nav = "login"
	}

	return next(view.Share(r, "nav", nav))
}
