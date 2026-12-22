package teams

import (
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

// canAddPokemon guards the 6-mon cap and duplicate names. Pure for testing.
func canAddPokemon(existing []string, name string) error {
	if len(existing) >= 6 {
		return errors.New("team is full")
	}
	for _, member := range existing {
		if strings.EqualFold(member, name) {
			return errors.New("already on team")
		}
	}

	return nil
}

func pokemonUnavailableMessage(err error) string {
	if errors.Is(err, pokeapi.ErrRateLimited) {
		return "PokeAPI is rate-limiting requests. Please try again later."
	}

	return "Could not load Pokemon data right now. Please try again later."
}

type versionQuery struct {
	Version string `json:"version"`
}

// requestVersion reads the version from the form or query string, redirecting
// with a message when the slug is unknown.
func requestVersion(version string) (string, *web.Response) {
	if normalized := pokeapi.NormalizeVersion(version); normalized != "" {
		return normalized, nil
	}

	return "", web.Redirect("/teams").With("error", "Unknown game version.")
}

// activeTeam returns the user's active roster for a version, creating it.
func activeTeam(r *web.Request, userID int64, version string) (models.Team, *web.Response) {
	team, err := model.Query[models.Team]().
		WhereEq("user_id", userID).
		WhereEq("version", version).
		WhereEq("status", models.TeamActive).
		First(r)
	if err == nil {
		return team, nil
	}
	if !db.IsNotFound(err) {
		return models.Team{}, web.Fail(err)
	}

	team = models.Team{UserID: userID, Version: version, Status: models.TeamActive}
	if err := model.Create(r, &team); err != nil {
		return models.Team{}, web.Fail(err)
	}

	return team, nil
}

// memberNames returns the canonical names on a team.
func memberNames(r *web.Request, teamID int64) ([]string, *web.Response) {
	members, err := model.Query[models.TeamPokemon]().
		WhereEq("team_id", teamID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	existing := make([]string, 0, len(members))
	for _, member := range members {
		existing = append(existing, member.Name)
	}

	return existing, nil
}

type memberView struct {
	Name             string
	Types            []string
	Sprites          string
	DoubleDamageFrom []string
	HalfDamageFrom   []string
	NoDamageFrom     []string
	// Unavailable marks a member whose PokeAPI details could not be loaded.
	Unavailable bool
}

type indexPage struct {
	Version  string
	Versions []string
	Members  []memberView
	Error    string
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	query := versionQuery{Version: pokeapi.DefaultGameVersion}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	version, failure := requestVersion(query.Version)
	if failure != nil {
		return failure
	}

	team, failure := activeTeam(r, user.ID, version)
	if failure != nil {
		return failure
	}

	members, err := model.Query[models.TeamPokemon]().
		WhereEq("team_id", team.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	page := indexPage{Version: version, Versions: pokeapi.GameVersions}
	for _, member := range members {
		pokemon, damage, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), member.Name)
		if err != nil {
			// Keep the member listed so it can still be removed.
			page.Error = pokemonUnavailableMessage(err)
			page.Members = append(page.Members, memberView{Name: member.Name, Unavailable: true})
			continue
		}
		page.Members = append(page.Members, memberView{
			Name:             pokemon.Name,
			Types:            pokemon.Types,
			Sprites:          pokemon.Sprites,
			DoubleDamageFrom: damage.DoubleDamageFrom,
			HalfDamageFrom:   damage.HalfDamageFrom,
			NoDamageFrom:     damage.NoDamageFrom,
		})
	}

	return web.View("teams.index", page)
}

type addForm struct {
	Version string `json:"version"`
	Pokemon string `json:"pokemon"`
}

func (f *addForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
		rule.Field(&f.Pokemon, rule.Required, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[addForm]()
	if err != nil {
		return web.Fail(err)
	}

	version, failure := requestVersion(form.Version)
	if failure != nil {
		return failure
	}

	pokemon, _, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), form.Pokemon)
	if errors.Is(err, pokeapi.ErrNotFound) {
		return web.Redirect("/teams?version="+version).With("error", "Pokemon not found.")
	}
	if err != nil {
		return web.Redirect("/teams?version="+version).With("error", pokemonUnavailableMessage(err))
	}

	user := models.CurrentUser(r)
	team, failure := activeTeam(r, user.ID, version)
	if failure != nil {
		return failure
	}

	existing, failure := memberNames(r, team.ID)
	if failure != nil {
		return failure
	}
	if err := canAddPokemon(existing, pokemon.Name); err != nil {
		return web.Redirect("/teams?version="+version).With("error", err.Error()+".")
	}

	if err := model.Create(r, &models.TeamPokemon{TeamID: team.ID, Name: pokemon.Name}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/teams?version=" + version)
}

func Destroy(r *web.Request) *web.Response {
	query := versionQuery{Version: pokeapi.DefaultGameVersion}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	version, failure := requestVersion(query.Version)
	if failure != nil {
		return failure
	}

	user := models.CurrentUser(r)
	team, err := model.Query[models.Team]().
		WhereEq("user_id", user.ID).
		WhereEq("version", version).
		WhereEq("status", models.TeamActive).
		First(r)
	if db.IsNotFound(err) {
		return web.Redirect("/teams?version=" + version)
	}
	if err != nil {
		return web.Fail(err)
	}

	member, err := model.Query[models.TeamPokemon]().
		WhereEq("team_id", team.ID).
		WhereEq("name", r.PathValue("name")).
		First(r)
	if db.IsNotFound(err) {
		return web.Redirect("/teams?version=" + version)
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &member); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/teams?version=" + version)
}
