package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func lookupFake(client *laraveltest.Client) *httpclienttest.Fake {
	return httpclienttest.New(client).PreventStrayRequests()
}

func typeRefs(names []string) []map[string]any {
	out := make([]map[string]any, 0, len(names))
	for _, name := range names {
		out = append(out, map[string]any{"name": name})
	}

	return out
}

func stubType(fake *httpclienttest.Fake, name string, double, half, none []string) {
	fake.Respond("pokeapi.co/api/v2/type/"+name, httpclienttest.JSON(map[string]any{
		"damage_relations": map[string]any{
			"double_damage_from": typeRefs(double),
			"half_damage_from":   typeRefs(half),
			"no_damage_from":     typeRefs(none),
		},
	}))
}

func stubPokemon(fake *httpclienttest.Fake, name string, types ...string) {
	slots := make([]map[string]any, 0, len(types))
	for i, typeName := range types {
		slots = append(slots, map[string]any{
			"slot": i + 1,
			"type": map[string]any{"name": typeName},
		})
	}
	fake.Respond("pokeapi.co/api/v2/pokemon/"+name, httpclienttest.JSON(map[string]any{
		"name":    name,
		"types":   slots,
		"sprites": map[string]any{"front_default": "https://example.com/" + name + ".png"},
	}))
}

func stubElectricChart(fake *httpclienttest.Fake) {
	stubType(fake, "electric", []string{"ground"}, []string{"electric", "flying", "steel"}, nil)
}

// stubScarletTeam registers Pikachu plus a three-mon Electric-opponent fixture:
// Graveler (Rock/Ground), Venusaur (Grass/Poison), and Blastoise (Water).
func stubScarletTeam(fake *httpclienttest.Fake) {
	stubElectricChart(fake)
	stubPokemon(fake, "pikachu", "electric")

	stubType(fake, "ground", []string{"water", "grass", "ice"}, []string{"poison", "rock"}, []string{"electric"})
	stubType(fake, "rock", []string{"water", "grass", "fighting", "ground", "steel"}, []string{"normal", "fire", "poison", "flying"}, nil)
	stubType(fake, "grass", []string{"fire", "ice", "poison", "flying", "bug"}, []string{"water", "electric", "grass", "ground"}, nil)
	stubType(fake, "poison", []string{"ground", "psychic"}, []string{"grass", "fighting", "poison", "bug", "fairy"}, nil)
	stubType(fake, "water", []string{"electric", "grass"}, []string{"steel", "fire", "water", "ice"}, nil)

	stubPokemon(fake, "graveler", "rock", "ground")
	stubPokemon(fake, "venusaur", "grass", "poison")
	stubPokemon(fake, "blastoise", "water")
}

func TestLookupShowsPikachuMatchups(t *testing.T) {
	client := signedInClient(t)
	fake := lookupFake(client)
	stubElectricChart(fake)
	stubPokemon(fake, "pikachu", "electric")

	res := client.Get("/lookup?name=" + url.QueryEscape("  PiKaChu  ") + "&version=red").AssertOK()
	res.AssertSee("Pikachu")
	res.AssertSee("https://example.com/pikachu.png")
	res.AssertSee("Types:")
	res.AssertSee(`class="badge rounded-pill type-electric">Electric</span>`)
	res.AssertSeeInOrder(
		`<h3 class="h6 text-uppercase text-body-secondary mb-2">Weak</h3>`,
		`class="badge rounded-pill type-ground">Ground</span>`,
		`<h3 class="h6 text-uppercase text-body-secondary mb-2">Resistant</h3>`,
		`class="badge rounded-pill type-electric">Electric</span>`,
		`class="badge rounded-pill type-flying">Flying</span>`,
		`class="badge rounded-pill type-steel">Steel</span>`,
		`<h3 class="h6 text-uppercase text-body-secondary mb-2">Immune</h3>`,
		`<p class="text-body-secondary mb-0">None</p>`,
	)
	res.AssertSee("Add to your team to get picks.")
}

func TestLookupUnknownPokemonShowsNotFound(t *testing.T) {
	client := signedInClient(t)
	fake := lookupFake(client)
	fake.Respond("pokeapi.co/api/v2/pokemon/missingno", httpclienttest.Status(404))

	res := client.Get("/lookup?name=missingno").AssertOK()
	res.AssertSee("Pokemon not found.")
	res.AssertDontSee("Team recommendations")
}

func TestLookupUpstreamFailuresShowUserMessage(t *testing.T) {
	cases := []struct {
		name string
		stub func(fake *httpclienttest.Fake)
		want string
	}{
		{
			name: "pokemon server error",
			stub: func(fake *httpclienttest.Fake) {
				fake.Respond("pokeapi.co/api/v2/pokemon/pikachu", httpclienttest.Status(500))
			},
			want: "Could not load Pokemon data right now. Please try again later.",
		},
		{
			name: "pokemon rate limited",
			stub: func(fake *httpclienttest.Fake) {
				fake.Respond("pokeapi.co/api/v2/pokemon/pikachu", httpclienttest.Status(429))
			},
			want: "PokeAPI is rate-limiting requests. Please try again later.",
		},
		{
			name: "type server error",
			stub: func(fake *httpclienttest.Fake) {
				stubPokemon(fake, "pikachu", "electric")
				fake.Respond("pokeapi.co/api/v2/type/electric", httpclienttest.Status(503))
			},
			want: "Could not load Pokemon data right now. Please try again later.",
		},
		{
			name: "type rate limited",
			stub: func(fake *httpclienttest.Fake) {
				stubPokemon(fake, "pikachu", "electric")
				fake.Respond("pokeapi.co/api/v2/type/electric", httpclienttest.Status(429))
			},
			want: "PokeAPI is rate-limiting requests. Please try again later.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := signedInClient(t)
			fake := lookupFake(client)
			tc.stub(fake)

			res := client.Get("/lookup?name=pikachu").AssertOK()
			res.AssertSee(tc.want)
			res.AssertDontSee("Team recommendations")
		})
	}
}

func TestLookupCachesPokemonAndAvoidsSecondFetch(t *testing.T) {
	client := signedInClient(t)
	fake := lookupFake(client)
	stubElectricChart(fake)
	stubPokemon(fake, "pikachu", "electric")

	client.Get("/lookup?name=pikachu").AssertOK().AssertSee("Pikachu")
	fake.AssertSentCount(2) // pokemon + type

	client.Get("/lookup?name=PIKACHU").AssertOK().AssertSee("Pikachu")
	fake.AssertSentCount(2)
}

func TestLookupSharesTypeCacheAcrossPokemon(t *testing.T) {
	client := signedInClient(t)
	fake := lookupFake(client)
	stubElectricChart(fake)
	stubPokemon(fake, "pikachu", "electric")
	stubPokemon(fake, "pichu", "electric")

	client.Get("/lookup?name=pikachu").AssertOK().AssertSee("Pikachu")
	fake.AssertSentCount(2) // pokemon/pikachu + type/electric

	client.Get("/lookup?name=pichu").AssertOK().AssertSee("Pichu")
	fake.AssertSentCount(3) // only pokemon/pichu; type/electric came from cache
}

func TestLookupShowsThreeRecommendationViewsForTeam(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Graveler", "Venusaur", "Blastoise")
	fake := lookupFake(client)
	stubScarletTeam(fake)

	res := client.ActingAs(user).Get("/lookup?name=pikachu&version=scarlet").AssertOK()
	res.AssertSee("Team recommendations")
	res.AssertSee("Using your Scarlet team against Pikachu")
	res.AssertSee(`class="badge rounded-pill type-electric">Electric</span>`)
	res.AssertSeeInOrder(
		`<h3 class="h5 card-title">Defense-first</h3>`,
		"Winner: <strong>Venusaur</strong>",
		"Weak to nothing from Electric; resists Electric; no super-effective coverage.",
		"<li><strong>Venusaur</strong>",
		"<li><strong>Graveler</strong>",
		"<li><strong>Blastoise</strong>",
		`<h3 class="h5 card-title">Offense-first</h3>`,
		"Winner: <strong>Graveler</strong>",
		"<li><strong>Graveler</strong>",
		"<li><strong>Venusaur</strong>",
		"<li><strong>Blastoise</strong>",
		`<h3 class="h5 card-title">Combined</h3>`,
		"Winner: <strong>Graveler</strong>",
		"<li><strong>Graveler</strong>",
		"<li><strong>Venusaur</strong>",
		"<li><strong>Blastoise</strong>",
	)
	res.AssertSee("Weak to nothing from Electric; immune to Electric; hits Electric super-effectively with Ground.")
	res.AssertSee("Weak to Electric; no super-effective coverage.")
}

func TestRecommendationsUseCurrentGameTeamOnly(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Graveler", "Venusaur", "Blastoise")
	seedTeam(t, client, user, "red", "Charmander", "Squirtle", "Bulbasaur")
	fake := lookupFake(client)
	stubScarletTeam(fake)

	res := client.ActingAs(user).Get("/lookup?name=pikachu&version=scarlet").AssertOK()
	res.AssertSee("Using your Scarlet team against Pikachu")
	res.AssertSee("<strong>Graveler</strong>")
	res.AssertDontSee("Charmander")
	res.AssertDontSee("Squirtle")
	res.AssertDontSee("Bulbasaur")

	fake.AssertNotSent(func(req *httpclienttest.Request) bool {
		for _, name := range []string{"charmander", "squirtle", "bulbasaur"} {
			if strings.Contains(req.URL, "/pokemon/"+name) {
				return true
			}
		}
		return false
	})
}

func TestLookupWithEmptyCurrentGameTeamShowsPrompt(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	// A team exists for another game, and an empty active team exists here.
	seedTeam(t, client, user, "red", "Charmander", "Squirtle", "Bulbasaur")
	client.Create(factories.Team, func(team *models.Team) {
		team.UserID = user.ID
		team.Version = "scarlet"
		team.Status = models.TeamActive
	})
	fake := lookupFake(client)
	stubElectricChart(fake)
	stubPokemon(fake, "pikachu", "electric")

	res := client.ActingAs(user).Get("/lookup?name=pikachu&version=scarlet").AssertOK()
	res.AssertSee("Pikachu")
	res.AssertSee("Team recommendations")
	res.AssertSee("Add to your team to get picks.")
	res.AssertDontSee("Winner:")
	res.AssertDontSee("Charmander")

	fake.AssertNotSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/pokemon/charmander")
	})
}

func TestLookupHandlesUnknownVersion(t *testing.T) {
	client := signedInClient(t)

	client.Get("/lookup?version=bogus").AssertRedirect("/lookup").AssertSee("Unknown game version.")
}

func TestLookupShowsTeamUnavailableWhenMemberFetchFails(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	seedTeam(t, client, user, "scarlet", "Graveler", "Venusaur", "Blastoise")
	fake := lookupFake(client)
	stubElectricChart(fake)
	stubPokemon(fake, "pikachu", "electric")
	// Team member requests are left unstubbed: PreventStrayRequests turns the
	// first one into an upstream failure.
	client.ActingAs(user).Get("/lookup?name=pikachu&version=scarlet").AssertOK().
		AssertSee("Pikachu").
		AssertSee("Team recommendations are unavailable").
		AssertSee("Please try again later.")
}
