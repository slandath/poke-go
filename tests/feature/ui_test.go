package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	"app/tests"
)

func TestLayoutRendersBootstrapNavbarWithThemeToggle(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/").AssertOK()
	res.AssertSee(`<nav class="navbar bg-body-tertiary" aria-label="Main">`)
	res.AssertSee(`data-bs-toggle="offcanvas"`)
	res.AssertSee(`id="navDrawer"`)
	res.AssertSee(`data-bs-dismiss="offcanvas"`)
	res.AssertSee(`id="bd-theme"`)
	res.AssertSee(`data-bs-theme-value="light"`)
	res.AssertSee(`data-bs-theme-value="dark"`)
	res.AssertSee(`data-bs-theme-value="auto"`)
	res.AssertDontSee("localStorage") // theme logic lives in the built JS, not an inline script
}

func TestGuestDrawerLinks(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/").AssertOK()
	res.AssertSee(`<a class="nav-link" href="/lookup">Lookup</a>`)
	res.AssertSee(`<a class="nav-link" href="/guides">Guides</a>`)
	res.AssertSee(`<a class="nav-link" href="/login">Log in</a>`)
	res.AssertDontSee(`href="/teams"`)
	res.AssertDontSee(`href="/hall-of-fame"`)
	res.AssertDontSee(`Log out`)
}

func TestSignedInDrawerLinksAndActivePage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Get("/teams").AssertOK()
	res.AssertSee(`<a class="nav-link active" href="/teams" aria-current="page">Teams</a>`)
	res.AssertSee(`<a class="nav-link" href="/lookup">Lookup</a>`)
	res.AssertSee(`<a class="nav-link" href="/guides">Guides</a>`)
	res.AssertSee(`<a class="nav-link" href="/hall-of-fame">Hall of Fame</a>`)
	res.AssertSee("Signed in as ")
	res.AssertSee("Log out")
	res.AssertDontSee(`href="/login"`)

	hof := client.ActingAs(user).Get("/hall-of-fame").AssertOK()
	hof.AssertSee(`<a class="nav-link active" href="/hall-of-fame" aria-current="page">Hall of Fame</a>`)
	hof.AssertSee(`<a class="nav-link" href="/teams">Teams</a>`)
}

func TestActiveNavForLookupAndGuides(t *testing.T) {
	client := tests.New(t)

	lookup := client.Get("/lookup").AssertOK()
	lookup.AssertSee(`<a class="nav-link active" href="/lookup" aria-current="page">Lookup</a>`)

	guides := client.Get("/guides").AssertOK()
	guides.AssertSee(`<a class="nav-link active" href="/guides" aria-current="page">Guides</a>`)
}

func TestFlashStatusRendersAsBootstrapAlert(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	res := client.ActingAs(user).Post("/teams", addForm("bogus", "pikachu")).AssertRedirect("/teams")
	res.AssertSee(`class="alert alert-success alert-dismissible fade show" role="status"`)
	res.AssertSee("Unknown game version.")
}

func TestLookupErrorRendersAsAlert(t *testing.T) {
	client := tests.New(t)
	lookupFake(client).Respond("pokeapi.co/api/v2/pokemon/missingno", httpclienttest.Status(404))

	client.Get("/lookup?name=missingno").AssertOK().
		AssertSee(`class="alert alert-danger" role="alert">Pokemon not found.</div>`)
}

func TestRosterRendersCardsWithTypeBadgesAndMatchups(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	res := client.ActingAs(user).Get("/teams?version=scarlet").AssertOK()
	res.AssertSee(`class="badge rounded-pill type-electric">Electric</span>`)
	res.AssertSee("Match-ups")
	res.AssertSee(`<span class="text-body-secondary">Weak:</span>`)
	res.AssertSee(`class="badge rounded-pill type-ground">Ground</span>`)
	res.AssertSee(`action="/teams/Pikachu?version=scarlet"`)
	res.AssertSee("Enshrine this team")
}
