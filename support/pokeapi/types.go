package pokeapi

import (
	"slices"
	"strings"
	"unicode"
)

// DamageRelations holds the merged type match-ups for a Pokemon:
// types that deal double, half, or no damage to it.
type DamageRelations struct {
	DoubleDamageFrom []string
	HalfDamageFrom   []string
	NoDamageFrom     []string
}

// Capitalize uppercases the first letter, matching the old app's display.
func Capitalize(word string) string {
	if word == "" {
		return word
	}

	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])

	return string(runes)
}

// ResolveTypeOverlaps collapses the multiplicative type chart for a
// multi-type Pokemon: double+half is neutral (removed from both), and
// immunity wins over double and half. Returns a new value.
func ResolveTypeOverlaps(relations DamageRelations) DamageRelations {
	doubleHalf := intersect(relations.DoubleDamageFrom, relations.HalfDamageFrom)
	halfNone := intersect(relations.HalfDamageFrom, relations.NoDamageFrom)

	return DamageRelations{
		DoubleDamageFrom: subtract(subtract(relations.DoubleDamageFrom, doubleHalf), relations.NoDamageFrom),
		HalfDamageFrom:   subtract(subtract(relations.HalfDamageFrom, doubleHalf), halfNone),
		NoDamageFrom:     slices.Clone(relations.NoDamageFrom),
	}
}

// MergeDamageRelations merges per-type damage relations into one result,
// de-duplicating repeated matchup names before resolving overlaps.
func MergeDamageRelations(all []DamageRelations) DamageRelations {
	merged := DamageRelations{}

	for _, relations := range all {
		for _, name := range relations.DoubleDamageFrom {
			name = Capitalize(name)
			if !slices.Contains(merged.DoubleDamageFrom, name) {
				merged.DoubleDamageFrom = append(merged.DoubleDamageFrom, name)
			}
		}
		for _, name := range relations.HalfDamageFrom {
			name = Capitalize(name)
			if !slices.Contains(merged.HalfDamageFrom, name) {
				merged.HalfDamageFrom = append(merged.HalfDamageFrom, name)
			}
		}
		for _, name := range relations.NoDamageFrom {
			name = Capitalize(name)
			if !slices.Contains(merged.NoDamageFrom, name) {
				merged.NoDamageFrom = append(merged.NoDamageFrom, name)
			}
		}
	}

	return ResolveTypeOverlaps(merged)
}

// TypeNames trims and lowercases raw PokeAPI type names for requests.
func TypeNames(names []string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		if trimmed := strings.ToLower(strings.TrimSpace(name)); trimmed != "" {
			out = append(out, trimmed)
		}
	}

	return out
}

func intersect(a, b []string) []string {
	var out []string
	for _, name := range a {
		if slices.Contains(b, name) {
			out = append(out, name)
		}
	}

	return out
}

func subtract(a, remove []string) []string {
	var out []string
	for _, name := range a {
		if !slices.Contains(remove, name) {
			out = append(out, name)
		}
	}

	return out
}
