package pokeapi_test

import (
	"testing"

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
