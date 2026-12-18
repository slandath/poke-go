package lookup

import (
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/pokeapi"
)

type recommendationView struct {
	Name   string
	Reason string
}

type rankingView struct {
	Title   string
	Winner  recommendationView
	Entries []recommendationView
}

type pokemonView struct {
	Name        string
	Types       []string
	Sprites     string
	Weaknesses  []string
	Resistances []string
	Immunities  []string
}

type lookupPage struct {
	Version             string
	Versions            []string
	Name                string
	Error               string
	Pokemon             *pokemonView
	OpponentName        string
	OpponentTypes       []string
	RecommendationError string
	NoTeamMessage       string
	Rankings            []rankingView
}

type lookupQuery struct {
	Version string `json:"version"`
	Name    string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	var query lookupQuery
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}

	version := pokeapi.NormalizeVersion(query.Version)
	if version == "" {
		if strings.TrimSpace(query.Version) != "" {
			return web.Redirect("/lookup").With("status", "Unknown game version.")
		}
		version = pokeapi.DefaultGameVersion
	}

	name := strings.TrimSpace(query.Name)
	page := lookupPage{
		Version:  version,
		Versions: pokeapi.GameVersions,
		Name:     name,
	}
	if name == "" {
		return web.View("lookup.index", page)
	}
	if utf8.RuneCountInString(name) > 100 {
		page.Error = "Pokemon not found."
		return web.View("lookup.index", page)
	}

	pokemon, damage, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), name)
	if err != nil {
		page.Error = pokemonErrorMessage(err)
		return web.View("lookup.index", page)
	}

	page.OpponentName = pokemon.Name
	page.OpponentTypes = pokemon.Types
	page.Pokemon = &pokemonView{
		Name:        pokemon.Name,
		Types:       pokemon.Types,
		Sprites:     pokemon.Sprites,
		Weaknesses:  damage.DoubleDamageFrom,
		Resistances: damage.HalfDamageFrom,
		Immunities:  damage.NoDamageFrom,
	}

	loadRecommendations(r, version, pokeapi.Matchup{Types: pokemon.Types, Relations: damage}, &page)

	return web.View("lookup.index", page)
}

// loadRecommendations fills the three rankings from the signed-in user's
// active team for the selected game. Guests and empty teams keep the lookup
// result and see a prompt instead of picks.
func loadRecommendations(r *web.Request, version string, opponent pokeapi.Matchup, page *lookupPage) {
	user := models.CurrentUser(r)
	if user == nil {
		page.NoTeamMessage = "Log in and add to your team to get picks."
		return
	}

	members, err := activeMembers(r, user.ID, version)
	if err != nil {
		page.RecommendationError = "Could not load your team right now. Team recommendations are unavailable. Please try again later."
		return
	}
	if len(members) == 0 {
		page.NoTeamMessage = "Add to your team to get picks."
		return
	}

	matchups := make([]pokeapi.MemberMatchup, 0, len(members))
	for _, member := range members {
		pokemon, damage, err := pokeapi.LookupCached(r, pokeapi.BaseURL(), member.Name)
		if err != nil {
			page.RecommendationError = recommendationsErrorMessage(err)
			return
		}
		matchups = append(matchups, pokeapi.MemberMatchup{
			Name:      pokemon.Name,
			Types:     pokemon.Types,
			Relations: damage,
		})
	}

	page.Rankings = buildRankings(opponent, matchups)
}

func activeMembers(r *web.Request, userID int64, version string) ([]models.TeamPokemon, error) {
	team, err := model.Query[models.Team]().
		WhereEq("user_id", userID).
		WhereEq("version", version).
		WhereEq("status", models.TeamActive).
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return model.Query[models.TeamPokemon]().
		WhereEq("team_id", team.ID).
		OrderBy("id").
		Get(r)
}

func buildRankings(opponent pokeapi.Matchup, members []pokeapi.MemberMatchup) []rankingView {
	return []rankingView{
		newRanking("Defense-first", pokeapi.RankDefense(opponent, members)),
		newRanking("Offense-first", pokeapi.RankOffense(opponent, members)),
		newRanking("Combined", pokeapi.RankCombined(opponent, members)),
	}
}

func newRanking(title string, ranked []pokeapi.Recommendation) rankingView {
	view := rankingView{Title: title}
	for i, rec := range ranked {
		entry := recommendationView{Name: rec.Name, Reason: rec.Reason}
		if i == 0 {
			view.Winner = entry
		}
		view.Entries = append(view.Entries, entry)
	}

	return view
}

func pokemonErrorMessage(err error) string {
	switch {
	case errors.Is(err, pokeapi.ErrNotFound):
		return "Pokemon not found."
	case errors.Is(err, pokeapi.ErrRateLimited):
		return "PokeAPI is rate-limiting requests. Please try again later."
	default:
		return "Could not load Pokemon data right now. Please try again later."
	}
}

func recommendationsErrorMessage(err error) string {
	if errors.Is(err, pokeapi.ErrRateLimited) {
		return "PokeAPI is rate-limiting requests. Team recommendations are unavailable right now. Please try again later."
	}

	return "Could not load Pokemon data for your team right now. Team recommendations are unavailable. Please try again later."
}
