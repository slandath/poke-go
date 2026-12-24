package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"

	"app/tests"
)

// Every page except login, OAuth and /up requires sign-in (spec 04). A new
// public page is a stop-list change: it needs owner approval first.
func TestGuestIsRedirectedToLogin(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	for _, path := range []string{
		"/",
		"/lookup",
		"/lookup?name=pikachu",
		"/guides",
		"/guides/firered",
		"/guides/firered/about",
		"/guides/firered/walkthrough/first-badge",
		"/teams",
		"/hall-of-fame",
	} {
		t.Run(path, func(t *testing.T) {
			client.Get(path).AssertRedirect("/login")
		})
	}
}

func TestPublicPathsStayOpenToGuests(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	client.Get("/login").AssertOK().AssertSee("Log in")
	client.Get("/up").AssertOK()
	client.Get("/css/app.css").AssertOK()
	client.Get("/js/main.js").AssertOK()
}

func TestScaffoldAPIRouteIsGone(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	client.Get("/api/version").AssertNotFound()
}

func TestLoginReturnsToIntendedPage(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	client.Get("/guides/firered/about").AssertRedirect("/login")

	client.FakeSocial(social.GitHub, githubProfile()).
		Get("/auth/github/callback").AssertRedirect("/guides/firered/about")
	client.Get("/guides/firered/about").AssertOK()
}
