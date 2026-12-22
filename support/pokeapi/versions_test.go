package pokeapi_test

import (
	"testing"
	"unicode"
	"unicode/utf8"

	"app/support/pokeapi"
)

func TestNormalizeVersion(t *testing.T) {
	cases := map[string]string{
		"red":        "red",
		" Red ":      "red",
		"SCARLET":    "scarlet",
		"":           "",
		"   ":        "",
		"not-a-game": "",
	}

	for input, want := range cases {
		if got := pokeapi.NormalizeVersion(input); got != want {
			t.Errorf("NormalizeVersion(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestGameVersionsHaveNoDuplicates(t *testing.T) {
	seen := map[string]bool{}
	for _, version := range pokeapi.GameVersions {
		if seen[version] {
			t.Errorf("duplicate version %q", version)
		}
		seen[version] = true
	}
}

func TestGameVersionLabelsAreCapitalized(t *testing.T) {
	for _, version := range pokeapi.GameVersions {
		label := pokeapi.GameVersionLabel(version)
		if label == version && version != "" {
			t.Errorf("GameVersionLabel(%q) has no label", version)
			continue
		}
		first, _ := utf8.DecodeRuneInString(label)
		if !unicode.IsUpper(first) {
			t.Errorf("GameVersionLabel(%q) = %q, want a leading capital", version, label)
		}
	}
}

func TestGameVersionLabelFallsBackToSlug(t *testing.T) {
	if got := pokeapi.GameVersionLabel("not-a-game"); got != "not-a-game" {
		t.Errorf("GameVersionLabel(%q) = %q, want the slug", "not-a-game", got)
	}
}
