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

// gameVersionLabels holds the display name for every slug in GameVersions.
// Slugs stay lowercase for PokeAPI requests; labels are the proper nouns
// shown in the UI.
var gameVersionLabels = map[string]string{
	"red":                      "Red",
	"blue":                     "Blue",
	"yellow":                   "Yellow",
	"gold":                     "Gold",
	"silver":                   "Silver",
	"crystal":                  "Crystal",
	"ruby":                     "Ruby",
	"sapphire":                 "Sapphire",
	"emerald":                  "Emerald",
	"firered":                  "FireRed",
	"leafgreen":                "LeafGreen",
	"diamond":                  "Diamond",
	"pearl":                    "Pearl",
	"platinum":                 "Platinum",
	"heartgold":                "HeartGold",
	"soulsilver":               "SoulSilver",
	"black":                    "Black",
	"white":                    "White",
	"colosseum":                "Colosseum",
	"xd":                       "XD",
	"black-2":                  "Black 2",
	"white-2":                  "White 2",
	"x":                        "X",
	"y":                        "Y",
	"omega-ruby":               "Omega Ruby",
	"alpha-sapphire":           "Alpha Sapphire",
	"sun":                      "Sun",
	"moon":                     "Moon",
	"ultra-sun":                "Ultra Sun",
	"ultra-moon":               "Ultra Moon",
	"lets-go-pikachu":          "Let's Go, Pikachu!",
	"lets-go-eevee":            "Let's Go, Eevee!",
	"sword":                    "Sword",
	"shield":                   "Shield",
	"the-isle-of-armor-sword":  "The Isle of Armor (Sword)",
	"the-crown-tundra-sword":   "The Crown Tundra (Sword)",
	"brilliant-diamond":        "Brilliant Diamond",
	"shining-pearl":            "Shining Pearl",
	"legends-arceus":           "Legends: Arceus",
	"scarlet":                  "Scarlet",
	"violet":                   "Violet",
	"the-teal-mask-scarlet":    "The Teal Mask (Scarlet)",
	"the-indigo-disk-scarlet":  "The Indigo Disk (Scarlet)",
	"red-japan":                "Red (Japan)",
	"green-japan":              "Green (Japan)",
	"blue-japan":               "Blue (Japan)",
	"legends-za":               "Legends: Z-A",
	"mega-dimension":           "Mega Dimension",
	"champions":                "Champions",
	"the-isle-of-armor-shield": "The Isle of Armor (Shield)",
	"the-crown-tundra-shield":  "The Crown Tundra (Shield)",
	"the-teal-mask-violet":     "The Teal Mask (Violet)",
	"the-indigo-disk-violet":   "The Indigo Disk (Violet)",
}

// DefaultGameVersion is the version pre-existing teams were backfilled to.
const DefaultGameVersion = "red"

// GameVersionLabel returns the display name for a version slug. Unknown slugs
// are returned unchanged so a missing label never hides a value.
func GameVersionLabel(slug string) string {
	if label, ok := gameVersionLabels[slug]; ok {
		return label
	}

	return slug
}

// NormalizeVersion lowercases and trims a version slug, returning "" when
// the slug is not in the allowlist.
func NormalizeVersion(input string) string {
	slug := strings.ToLower(strings.TrimSpace(input))
	if slug == "" || !slices.Contains(GameVersions, slug) {
		return ""
	}

	return slug
}
