// Package pokeapi fetches Pokemon data from PokeAPI and computes
// type match-ups with the same multiplicative rules as the old app.
package pokeapi

import (
	"slices"
	"strings"
)

// DefaultBaseURL is the PokeAPI root used when POKE_API_BASE_URL is unset.
const DefaultBaseURL = "https://pokeapi.co/api/v2"

// Game versions: static snapshot of PokeAPI version slugs.
// Static validation avoids a server-side PokeAPI dependency on every write.
var GameVersions = []string{
	"red",
	"blue",
	"yellow",
	"gold",
	"silver",
	"crystal",
	"ruby",
	"sapphire",
	"emerald",
	"firered",
	"leafgreen",
	"diamond",
	"pearl",
	"platinum",
	"heartgold",
	"soulsilver",
	"black",
	"white",
	"colosseum",
	"xd",
	"black-2",
	"white-2",
	"x",
	"y",
	"omega-ruby",
	"alpha-sapphire",
	"sun",
	"moon",
	"ultra-sun",
	"ultra-moon",
	"lets-go-pikachu",
	"lets-go-eevee",
	"sword",
	"shield",
	"the-isle-of-armor-sword",
	"the-crown-tundra-sword",
	"brilliant-diamond",
	"shining-pearl",
	"legends-arceus",
	"scarlet",
	"violet",
	"the-teal-mask-scarlet",
	"the-indigo-disk-scarlet",
	"red-japan",
	"green-japan",
	"blue-japan",
	"legends-za",
	"mega-dimension",
	"champions",
	"the-isle-of-armor-shield",
	"the-crown-tundra-shield",
	"the-teal-mask-violet",
	"the-indigo-disk-violet",
}

// DefaultGameVersion is the version pre-existing teams were backfilled to.
const DefaultGameVersion = "red"

// NormalizeVersion lowercases and trims a version slug, returning "" when
// the slug is not in the allowlist.
func NormalizeVersion(input string) string {
	slug := strings.ToLower(strings.TrimSpace(input))
	if slug == "" || !slices.Contains(GameVersions, slug) {
		return ""
	}

	return slug
}
