package pokeapi_test

import (
	"reflect"
	"testing"

	"app/support/pokeapi"
)

func TestResolveTypeOverlapsDoubleHalfIsNeutral(t *testing.T) {
	got := pokeapi.ResolveTypeOverlaps(pokeapi.DamageRelations{
		DoubleDamageFrom: []string{"Fire"},
		HalfDamageFrom:   []string{"Fire"},
	})

	if len(got.DoubleDamageFrom) != 0 || len(got.HalfDamageFrom) != 0 {
		t.Errorf("double+half should cancel, got %+v", got)
	}
}

func TestResolveTypeOverlapsImmunityWins(t *testing.T) {
	got := pokeapi.ResolveTypeOverlaps(pokeapi.DamageRelations{
		DoubleDamageFrom: []string{"Fighting"},
		HalfDamageFrom:   []string{"Ghost"},
		NoDamageFrom:     []string{"Fighting", "Ghost"},
	})

	if len(got.DoubleDamageFrom) != 0 {
		t.Errorf("immunity should beat double, got %+v", got.DoubleDamageFrom)
	}
	if len(got.HalfDamageFrom) != 0 {
		t.Errorf("immunity should beat half, got %+v", got.HalfDamageFrom)
	}
	if !reflect.DeepEqual(got.NoDamageFrom, []string{"Fighting", "Ghost"}) {
		t.Errorf("immunity kept, got %+v", got.NoDamageFrom)
	}
}

func TestMergeDamageRelationsMergesAndDedupes(t *testing.T) {
	got := pokeapi.MergeDamageRelations([]pokeapi.DamageRelations{
		{DoubleDamageFrom: []string{"fire"}, HalfDamageFrom: []string{"grass"}},
		{DoubleDamageFrom: []string{"fire"}, NoDamageFrom: []string{"ground"}},
	})

	if !reflect.DeepEqual(got.DoubleDamageFrom, []string{"Fire"}) {
		t.Errorf("double = %+v", got.DoubleDamageFrom)
	}
	if !reflect.DeepEqual(got.HalfDamageFrom, []string{"Grass"}) {
		t.Errorf("half = %+v", got.HalfDamageFrom)
	}
	if !reflect.DeepEqual(got.NoDamageFrom, []string{"Ground"}) {
		t.Errorf("none = %+v", got.NoDamageFrom)
	}
}

func TestMergeDamageRelationsCrossTypeConflictIsNeutral(t *testing.T) {
	got := pokeapi.MergeDamageRelations([]pokeapi.DamageRelations{
		{DoubleDamageFrom: []string{"fire"}},
		{HalfDamageFrom: []string{"fire"}},
	})

	if len(got.DoubleDamageFrom) != 0 || len(got.HalfDamageFrom) != 0 {
		t.Errorf("cross-type conflict should cancel, got %+v", got)
	}
}

func TestMergeDamageRelationsEmpty(t *testing.T) {
	got := pokeapi.MergeDamageRelations(nil)

	if len(got.DoubleDamageFrom) != 0 || len(got.HalfDamageFrom) != 0 || len(got.NoDamageFrom) != 0 {
		t.Errorf("empty merge should be empty, got %+v", got)
	}
}

func TestResolveTypeOverlapsIdentityKeepsRelations(t *testing.T) {
	input := pokeapi.DamageRelations{
		DoubleDamageFrom: []string{"Fire", "Flying"},
		HalfDamageFrom:   []string{"Grass", "Water"},
		NoDamageFrom:     []string{"Ground"},
	}

	got := pokeapi.ResolveTypeOverlaps(input)
	if !reflect.DeepEqual(got, input) {
		t.Errorf("identity overlap resolution = %+v, want %+v", got, input)
	}
}

func TestResolveTypeOverlapsHalfAndImmunityIsImmune(t *testing.T) {
	got := pokeapi.ResolveTypeOverlaps(pokeapi.DamageRelations{
		HalfDamageFrom: []string{"Fighting", "Fire"},
		NoDamageFrom:   []string{"Fighting"},
	})

	if !reflect.DeepEqual(got.HalfDamageFrom, []string{"Fire"}) {
		t.Errorf("half = %v, want [Fire]", got.HalfDamageFrom)
	}
	if !reflect.DeepEqual(got.NoDamageFrom, []string{"Fighting"}) {
		t.Errorf("none = %v, want [Fighting]", got.NoDamageFrom)
	}
}

func TestResolveTypeOverlapsDoesNotMutateInput(t *testing.T) {
	input := pokeapi.DamageRelations{
		DoubleDamageFrom: []string{"Fire", "Ice"},
		HalfDamageFrom:   []string{"Fire", "Grass"},
		NoDamageFrom:     []string{"Grass", "Ground"},
	}
	before := pokeapi.DamageRelations{
		DoubleDamageFrom: append([]string(nil), input.DoubleDamageFrom...),
		HalfDamageFrom:   append([]string(nil), input.HalfDamageFrom...),
		NoDamageFrom:     append([]string(nil), input.NoDamageFrom...),
	}

	_ = pokeapi.ResolveTypeOverlaps(input)

	if !reflect.DeepEqual(input, before) {
		t.Errorf("ResolveTypeOverlaps mutated input: got %+v, want %+v", input, before)
	}
}

func TestMergeDamageRelationsDoesNotMutateInput(t *testing.T) {
	input := []pokeapi.DamageRelations{
		{
			DoubleDamageFrom: []string{"fire", "ground"},
			HalfDamageFrom:   []string{"water"},
			NoDamageFrom:     []string{"electric"},
		},
		{
			DoubleDamageFrom: []string{"ground", "grass"},
			HalfDamageFrom:   []string{"fire"},
			NoDamageFrom:     []string{"ground"},
		},
	}
	before := make([]pokeapi.DamageRelations, len(input))
	for i, relations := range input {
		before[i] = pokeapi.DamageRelations{
			DoubleDamageFrom: append([]string(nil), relations.DoubleDamageFrom...),
			HalfDamageFrom:   append([]string(nil), relations.HalfDamageFrom...),
			NoDamageFrom:     append([]string(nil), relations.NoDamageFrom...),
		}
	}

	_ = pokeapi.MergeDamageRelations(input)

	if !reflect.DeepEqual(input, before) {
		t.Errorf("MergeDamageRelations mutated input: got %+v, want %+v", input, before)
	}
}
