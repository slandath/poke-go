package pokeapi

import (
	"sort"
	"strings"
)

// Matchup is one side of a type-only battle: its types and its merged
// damage relations.
type Matchup struct {
	Types     []string
	Relations DamageRelations
}

// MemberMatchup is one team member's types plus its merged damage relations.
type MemberMatchup struct {
	Name      string
	Types     []string
	Relations DamageRelations
}

// Recommendation ranks one team member against an opponent, type-only.
//
// Coverage counts the member's own types that deal super-effective damage to
// the opponent (types in the opponent's merged DoubleDamageFrom list).
// Weaknesses, Resistances, and Immunities count the opponent's types that
// respectively deal double, half, or no damage to the member.
// Score is 2*Coverage - 2*Weaknesses + Resistances + Immunities.
type Recommendation struct {
	Name          string
	Weaknesses    int
	Resistances   int
	Immunities    int
	Coverage      int
	Score         int
	WeakTypes     []string
	ResistTypes   []string
	ImmuneTypes   []string
	CoverageTypes []string
	Reason        string
}

// RankDefense orders by fewest weaknesses, then most resistances, then most
// immunities, then name. It does not mutate members.
func RankDefense(opponent Matchup, members []MemberMatchup) []Recommendation {
	return rank(opponent, members, defensiveBetter)
}

// RankOffense orders by most double-damage coverage, breaking ties toward
// defense. It does not mutate members.
func RankOffense(opponent Matchup, members []MemberMatchup) []Recommendation {
	return rank(opponent, members, func(a, b Recommendation) bool {
		if a.Coverage != b.Coverage {
			return a.Coverage > b.Coverage
		}

		return defensiveBetter(a, b)
	})
}

// RankCombined orders by Score (higher first), breaking ties toward defense.
// It does not mutate members.
func RankCombined(opponent Matchup, members []MemberMatchup) []Recommendation {
	return rank(opponent, members, func(a, b Recommendation) bool {
		if a.Score != b.Score {
			return a.Score > b.Score
		}

		return defensiveBetter(a, b)
	})
}

func rank(opponent Matchup, members []MemberMatchup, better func(a, b Recommendation) bool) []Recommendation {
	ranked := scoreAll(opponent, members)
	sort.SliceStable(ranked, func(i, j int) bool {
		return better(ranked[i], ranked[j])
	})

	return ranked
}

func defensiveBetter(a, b Recommendation) bool {
	if a.Weaknesses != b.Weaknesses {
		return a.Weaknesses < b.Weaknesses
	}
	if a.Resistances != b.Resistances {
		return a.Resistances > b.Resistances
	}
	if a.Immunities != b.Immunities {
		return a.Immunities > b.Immunities
	}

	return strings.ToLower(a.Name) < strings.ToLower(b.Name)
}

func scoreAll(opponent Matchup, members []MemberMatchup) []Recommendation {
	opponentTypes := canonicalTypes(opponent.Types)
	ranked := make([]Recommendation, 0, len(members))

	for _, member := range members {
		weak := matchingNames(opponentTypes, member.Relations.DoubleDamageFrom)
		resist := matchingNames(opponentTypes, member.Relations.HalfDamageFrom)
		immune := matchingNames(opponentTypes, member.Relations.NoDamageFrom)
		coverage := matchingNames(canonicalTypes(member.Types), opponent.Relations.DoubleDamageFrom)

		rec := Recommendation{
			Name:          member.Name,
			Weaknesses:    len(weak),
			Resistances:   len(resist),
			Immunities:    len(immune),
			Coverage:      len(coverage),
			WeakTypes:     weak,
			ResistTypes:   resist,
			ImmuneTypes:   immune,
			CoverageTypes: coverage,
		}
		rec.Score = 2*rec.Coverage - 2*rec.Weaknesses + rec.Resistances + rec.Immunities
		rec.Reason = recommendationReason(rec, opponentTypes)
		ranked = append(ranked, rec)
	}

	return ranked
}

func recommendationReason(rec Recommendation, opponentTypes []string) string {
	parts := make([]string, 0, 4)

	if rec.Weaknesses == 0 {
		parts = append(parts, "weak to nothing from "+strings.Join(opponentTypes, "/"))
	} else {
		parts = append(parts, "weak to "+strings.Join(rec.WeakTypes, ", "))
	}
	if len(rec.ResistTypes) > 0 {
		parts = append(parts, "resists "+strings.Join(rec.ResistTypes, ", "))
	}
	if len(rec.ImmuneTypes) > 0 {
		parts = append(parts, "immune to "+strings.Join(rec.ImmuneTypes, ", "))
	}
	if len(rec.CoverageTypes) > 0 {
		parts = append(parts, "hits "+strings.Join(opponentTypes, "/")+" super-effectively with "+strings.Join(rec.CoverageTypes, ", "))
	} else {
		parts = append(parts, "no super-effective coverage")
	}

	return Capitalize(strings.Join(parts, "; ")) + "."
}

// canonicalTypes trims, lowercases for comparison, and removes duplicates
// while keeping the first spelling shown to the user.
func canonicalTypes(types []string) []string {
	out := make([]string, 0, len(types))
	seen := make(map[string]struct{}, len(types))

	for _, raw := range types {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, Capitalize(trimmed))
	}

	return out
}

// matchingNames returns names from display whose lowercase form appears in
// candidates, de-duplicated and in display order.
func matchingNames(display []string, candidates []string) []string {
	wanted := make(map[string]struct{}, len(candidates))
	for _, candidate := range candidates {
		key := strings.ToLower(strings.TrimSpace(candidate))
		if key != "" {
			wanted[key] = struct{}{}
		}
	}

	out := make([]string, 0, len(display))
	seen := make(map[string]struct{}, len(display))
	for _, name := range display {
		key := strings.ToLower(strings.TrimSpace(name))
		if _, ok := wanted[key]; !ok {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}

	return out
}
