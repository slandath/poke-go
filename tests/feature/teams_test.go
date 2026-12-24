package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func pikachuPayload(name string) map[string]any {
	return map[string]any{
		"name": name,
		"types": []map[string]any{
			{"slot": 1, "type": map[string]any{"name": "electric"}},
		},
		"sprites": map[string]any{"front_default": "https://example.com/" + name + ".png"},
	}
}

func electricTypePayload() map[string]any {
	refs := func(names []string) []map[string]any {
		out := make([]map[string]any, 0, len(names))
		for _, name := range names {
			out = append(out, map[string]any{"name": name})
		}
		return out
	}
	return map[string]any{
		"damage_relations": map[string]any{
			"double_damage_from": refs([]string{"ground"}),
			"half_damage_from":   refs([]string{"electric", "flying", "steel"}),
			"no_damage_from":     refs(nil),
		},
	}
}

func fakePikachu(t *testing.T, client *laraveltest.Client, names ...string) {
	t.Helper()
	fake := httpclienttest.New(client).
		Respond("pokeapi.co/api/v2/type/electric", httpclienttest.JSON(electricTypePayload()))
	for _, name := range names {
		fake.Respond("pokeapi.co/api/v2/pokemon/"+name, httpclienttest.JSON(pikachuPayload(name)))
	}
}

func enshrine(t *testing.T, client *laraveltest.Client, teamID int64) {
	t.Helper()
	var team models.Team
	team.ID = teamID
	now := time.Now()
	if err := model.Update(client.Context(), &team, db.Values{
		"status":       models.TeamEnshrined,
		"enshrined_at": now,
	}); err != nil {
		t.Fatalf("enshrining team: %v", err)
	}
}

func seedTeam(t *testing.T, client *laraveltest.Client, user *models.User, version string, names ...string) models.Team {
	t.Helper()
	team := client.Create(factories.Team, func(team *models.Team) {
		team.UserID = user.ID
		team.Version = version
	})
	for _, name := range names {
		member := models.TeamPokemon{TeamID: team.ID, Name: name}
		if err := model.Create(client.Context(), &member); err != nil {
			t.Fatalf("seeding team member: %v", err)
		}
	}
	return team
}

func addForm(version, pokemon string) url.Values {
	return url.Values{
		"version": {version},
		"pokemon": {pokemon},
	}
}

func TestGuestsAreRedirectedToLoginOnTeams(t *testing.T) {
	client := tests.New(t)

	client.Get("/teams").AssertRedirect("/login")
	client.Get("/hall-of-fame").AssertRedirect("/login")
}

func TestEmptyTeamShowsEmptyMessage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/teams?version=scarlet").AssertOK().
		AssertSee("scarlet").
		AssertSee("empty")
}

func TestGameSelectShowsCapitalizedNames(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/teams?version=scarlet").AssertOK().
		AssertSee(`<option value="scarlet" selected>Scarlet</option>`).
		AssertSee(`<option value="firered">FireRed</option>`)

	client.ActingAs(user).Get("/lookup").AssertOK().
		AssertSee(`<option value="red" selected>Red</option>`)

	client.ActingAs(user).Get("/hall-of-fame").AssertOK().
		AssertSee(`<option value="heartgold">HeartGold</option>`)
}

func TestInvalidVersionRedirectsWithMessage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/teams?version=bogus").AssertRedirect("/teams")
}

func TestPeopleCanAddPokemonToTheirTeam(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fakePikachu(t, client, "pikachu")

	signedIn := client.ActingAs(user)
	signedIn.Post("/teams", addForm("scarlet", "pikachu")).AssertRedirect("/teams?version=scarlet")

	signedIn.Get("/teams?version=scarlet").AssertOK().
		AssertSee("Pikachu").
		AssertSee("Electric")
	client.AssertDatabaseHas("team_pokemon", db.Values{"name": "Pikachu"})
}

func TestUnknownPokemonShowsNotFound(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	httpclienttest.New(client).
		Respond("pokeapi.co/api/v2/pokemon/missingno", httpclienttest.Status(404))

	signedIn := client.ActingAs(user)
	signedIn.Post("/teams", addForm("scarlet", "missingno")).AssertRedirect("/teams?version=scarlet").
		AssertSee("Pokemon not found.")
	client.AssertDatabaseMissing("team_pokemon", db.Values{"name": "Missingno"})
}

func TestDuplicatePokemonIsRejected(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	signedIn := client.ActingAs(user)
	signedIn.Post("/teams", addForm("scarlet", "Pikachu")).AssertRedirect("/teams?version=scarlet").
		AssertSee("already on team.")
}

func TestSeventhPokemonIsRejected(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu", "Charmander", "Bulbasaur", "Squirtle", "Mew", "Mewtwo")
	fakePikachu(t, client, "pikachu", "charmander", "bulbasaur", "squirtle", "mew", "mewtwo", "eevee")

	signedIn := client.ActingAs(user)
	signedIn.Post("/teams", addForm("scarlet", "eevee")).AssertRedirect("/teams?version=scarlet").
		AssertSee("team is full.")
}

func TestTeamsAreScopedByVersion(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")

	signedIn := client.ActingAs(user)
	signedIn.Get("/teams?version=red").AssertOK().AssertSee("empty")
	signedIn.Get("/teams?version=scarlet").AssertOK().AssertSee("Pikachu")
}

func TestPeopleCanRemovePokemon(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	signedIn := client.ActingAs(user)
	signedIn.Delete("/teams/Pikachu?version=scarlet").AssertRedirect("/teams?version=scarlet")

	signedIn.Get("/teams?version=scarlet").AssertOK().AssertSee("empty")
	client.AssertDatabaseMissing("team_pokemon", db.Values{"name": "Pikachu"})
}

func TestRemovingUnknownPokemonLeavesTeamIntact(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")
	fakePikachu(t, client, "pikachu")

	signedIn := client.ActingAs(user)
	signedIn.Delete("/teams/Missingno?version=scarlet").AssertRedirect("/teams?version=scarlet")

	signedIn.Get("/teams?version=scarlet").AssertOK().AssertSee("Pikachu")
}

func TestEnshriningAnEmptyTeamFails(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	signedIn := client.ActingAs(user)
	signedIn.Post("/teams/enshrine", url.Values{"version": {"scarlet"}}).
		AssertRedirect("/teams?version=scarlet").
		AssertSee("Team is empty.")
	client.AssertDatabaseMissing("teams", db.Values{"status": models.TeamEnshrined})
}

func TestEnshriningMovesTeamToHallOfFame(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu", "Charmander")

	signedIn := client.ActingAs(user)
	signedIn.Post("/teams/enshrine", url.Values{
		"version": {"scarlet"},
		"title":   {"First win"},
	}).AssertRedirect("/hall-of-fame?version=scarlet")

	signedIn.Get("/teams?version=scarlet").AssertOK().AssertSee("empty")
	signedIn.Get("/hall-of-fame?version=scarlet").AssertOK().
		AssertSee("First win").
		AssertSee("Pikachu").
		AssertSee("Charmander")
	client.AssertDatabaseHas("teams", db.Values{
		"version": "scarlet",
		"status":  models.TeamEnshrined,
		"title":   "First win",
	})
}

func TestHallOfFameScopesByVersion(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Pikachu")

	signedIn := client.ActingAs(user)
	signedIn.Post("/teams/enshrine", url.Values{"version": {"scarlet"}}).
		AssertRedirect("/hall-of-fame?version=scarlet")

	signedIn.Get("/hall-of-fame?version=red").AssertOK().AssertSee("No enshrined teams yet.")
	signedIn.Get("/hall-of-fame").AssertOK().AssertSee("Pikachu")
}

func TestPeopleCanDeleteMemorials(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	team := seedTeam(t, client, user, "scarlet", "Pikachu")
	enshrine(t, client, team.ID)

	signedIn := client.ActingAs(user)
	signedIn.Delete(fmt.Sprintf("/hall-of-fame/%d", team.ID)).AssertRedirect("/hall-of-fame")

	signedIn.Get("/hall-of-fame").AssertOK().AssertSee("No enshrined teams yet.")
	signedIn.Get("/teams?version=scarlet").AssertOK()
}

func TestUsersCannotDeleteEachOthersMemorials(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	other := createUser(t, client, nil)
	team := seedTeam(t, client, other, "scarlet", "Pikachu")
	enshrine(t, client, team.ID)

	signedIn := client.ActingAs(user)
	signedIn.Delete(fmt.Sprintf("/hall-of-fame/%d", team.ID)).AssertStatus(404)
}

func TestPokeAPIOutageKeepsTheTeamUsable(t *testing.T) {
	for status, message := range map[int]string{
		429: "PokeAPI is rate-limiting requests.",
		500: "Could not load Pokemon data right now.",
	} {
		client := tests.New(t)
		user := createUser(t, client, nil)
		seedTeam(t, client, user, "red", "Pikachu")
		httpclienttest.New(client).Respond("pokeapi.co/*", httpclienttest.Status(status))

		client.ActingAs(user).Get("/teams").AssertOK().
			AssertSee(message).
			AssertSee("Details unavailable.").
			AssertSee(`action="/teams/Pikachu?version=red"`)

		client.ActingAs(user).Post("/teams", addForm("red", "eevee")).
			AssertRedirect("/teams?version=red").
			AssertSee(message)
	}
}

func TestInvalidSubmissionsShowAMessage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).WithHeader("Referer", "/teams").Post("/teams", url.Values{"pokemon": {"pikachu"}}).
		AssertSee(`<div class="alert alert-danger" role="alert">`).
		AssertSee("version field is required")
}
