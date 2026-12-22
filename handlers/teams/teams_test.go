package teams

import "testing"

func TestCanAddPokemon(t *testing.T) {
	full := []string{"A", "B", "C", "D", "E", "F"}

	if err := canAddPokemon(full[:5], "Pikachu"); err != nil {
		t.Errorf("sixth member: %v", err)
	}
	if canAddPokemon(full, "Pikachu") == nil {
		t.Error("seventh member was allowed")
	}
	if canAddPokemon([]string{"Pikachu"}, "pikachu") == nil {
		t.Error("duplicate name was allowed")
	}
}
