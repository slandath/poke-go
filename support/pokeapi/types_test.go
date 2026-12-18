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
