package pokeapi_test

import (
	"reflect"
	"strings"
	"testing"

	"app/support/pokeapi"
)

func rel(double, half, none []string) pokeapi.DamageRelations {
	return pokeapi.DamageRelations{
		DoubleDamageFrom: double,
		HalfDamageFrom:   half,
		NoDamageFrom:     none,
	}
}

func names(recs []pokeapi.Recommendation) []string {
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		out = append(out, rec.Name)
	}

	return out
}

func TestRankDefenseOrdersByWeaknessesResistancesImmunities(t *testing.T) {
	opponent := pokeapi.Matchup{Types: []string{"Electric", "Normal"}}
	members := []pokeapi.MemberMatchup{
		{Name: "WeakButStacked", Types: []string{"Water"}, Relations: rel([]string{"Electric"}, []string{"Normal"}, nil)},
		{Name: "ImmuneOnly", Types: []string{"Ground"}, Relations: rel(nil, nil, []string{"Electric", "Normal"})},
		{Name: "ResistOne", Types: []string{"Grass"}, Relations: rel(nil, []string{"Electric"}, nil)},
		{Name: "ResistTwo", Types: []string{"Steel"}, Relations: rel(nil, []string{"Electric", "Normal"}, nil)},
		{Name: "ResistImmune", Types: []string{"Ghost"}, Relations: rel(nil, []string{"Electric"}, []string{"Normal"})},
	}

	got := names(pokeapi.RankDefense(opponent, members))
	want := []string{"ResistTwo", "ResistImmune", "ResistOne", "ImmuneOnly", "WeakButStacked"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("defense order = %v, want %v", got, want)
	}
}

func TestRankOffensePrioritizesCoverageThenDefense(t *testing.T) {
	opponent := pokeapi.Matchup{
		Types:     []string{"Electric", "Normal"},
		Relations: rel([]string{"ground", "fighting"}, nil, nil),
	}
	members := []pokeapi.MemberMatchup{
		{Name: "OneCoverageWeak", Types: []string{"ground"}, Relations: rel([]string{"Electric"}, nil, nil)},
		{Name: "TwoCoverage", Types: []string{"ground", "fighting"}, Relations: rel([]string{"Electric"}, nil, nil)},
		{Name: "OneCoverageSafe", Types: []string{"Fighting"}, Relations: rel(nil, []string{"Electric", "Normal"}, nil)},
	}

	ranked := pokeapi.RankOffense(opponent, members)
	got := names(ranked)
	want := []string{"TwoCoverage", "OneCoverageSafe", "OneCoverageWeak"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("offense order = %v, want %v", got, want)
	}
	if ranked[0].Coverage != 2 {
		t.Errorf("TwoCoverage coverage = %d, want 2", ranked[0].Coverage)
	}
	if !reflect.DeepEqual(ranked[0].CoverageTypes, []string{"Ground", "Fighting"}) {
		t.Errorf("coverage types = %v, want [Ground Fighting]", ranked[0].CoverageTypes)
	}
}

func TestRankCombinedBreaksScoreTiesTowardDefense(t *testing.T) {
	opponent := pokeapi.Matchup{
		Types:     []string{"Electric", "Normal"},
		Relations: rel([]string{"Ground"}, nil, nil),
	}
	members := []pokeapi.MemberMatchup{
		{Name: "Liability", Types: []string{"Water"}, Relations: rel([]string{"Electric"}, nil, nil)},
		{Name: "Attacker", Types: []string{"Ground"}},
		{Name: "Wall", Types: []string{"Rock"}, Relations: rel(nil, []string{"Electric", "Normal"}, nil)},
	}

	ranked := pokeapi.RankCombined(opponent, members)
	got := names(ranked)
	want := []string{"Wall", "Attacker", "Liability"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("combined order = %v, want %v", got, want)
	}
	if ranked[0].Score != 2 || ranked[1].Score != 2 || ranked[2].Score != -2 {
		t.Errorf("scores = [%d %d %d], want [2 2 -2]", ranked[0].Score, ranked[1].Score, ranked[2].Score)
	}
}

func TestRanksDualTypeOpponentFromMergedRelations(t *testing.T) {
	// Charizard: Water/Electric/Rock hit Fire/Flying super-effectively, while
	// Ground is neutral overall (2x Fire, 0x Flying) so immunity wins.
	opponent := pokeapi.Matchup{
		Types: []string{"Fire", "Flying"},
		Relations: rel(
			[]string{"Water", "Electric", "Rock"},
			[]string{"Fire", "Fighting", "Bug", "Steel", "Grass"},
			[]string{"Ground"},
		),
	}
	members := []pokeapi.MemberMatchup{
		{
			Name:      "Golem",
			Types:     []string{"Rock", "Ground"},
			Relations: rel(nil, []string{"Fire", "Flying"}, nil),
		},
		{
			Name:      "Blastoise",
			Types:     []string{"Water"},
			Relations: rel(nil, []string{"Fire"}, nil),
		},
		{
			Name:      "Sandslash",
			Types:     []string{"Ground"},
			Relations: rel(nil, nil, nil),
		},
	}

	defense := pokeapi.RankDefense(opponent, members)
	if got, want := names(defense), []string{"Golem", "Blastoise", "Sandslash"}; !reflect.DeepEqual(got, want) {
		t.Errorf("defense order = %v, want %v", got, want)
	}
	if defense[0].Weaknesses != 0 || defense[0].Resistances != 2 || defense[0].Coverage != 1 {
		t.Errorf("Golem counts = %+v", defense[0])
	}
	if !strings.Contains(defense[0].Reason, "Weak to nothing from Fire/Flying") {
		t.Errorf("Golem reason = %q", defense[0].Reason)
	}
	if !strings.Contains(defense[0].Reason, "hits Fire/Flying super-effectively with Rock") {
		t.Errorf("Golem reason = %q", defense[0].Reason)
	}

	offense := pokeapi.RankOffense(opponent, members)
	if got, want := names(offense), []string{"Golem", "Blastoise", "Sandslash"}; !reflect.DeepEqual(got, want) {
		t.Errorf("offense order = %v, want %v", got, want)
	}
	if offense[2].Coverage != 0 {
		t.Errorf("Sandslash coverage = %d, want 0 because Ground is neutral into Fire/Flying", offense[2].Coverage)
	}

	combined := pokeapi.RankCombined(opponent, members)
	if got, want := names(combined), []string{"Golem", "Blastoise", "Sandslash"}; !reflect.DeepEqual(got, want) {
		t.Errorf("combined order = %v, want %v", got, want)
	}
	if combined[0].Score != 4 || combined[1].Score != 3 || combined[2].Score != 0 {
		t.Errorf("combined scores = [%d %d %d], want [4 3 0]", combined[0].Score, combined[1].Score, combined[2].Score)
	}
}

func TestGroundMemberIsImmuneAndCoversElectric(t *testing.T) {
	ground := pokeapi.MemberMatchup{
		Name:  "Graveler",
		Types: []string{"Ground"},
		Relations: pokeapi.MergeDamageRelations([]pokeapi.DamageRelations{
			rel([]string{"Water", "Grass", "Ice"}, []string{"Poison", "Rock"}, []string{"Electric"}),
		}),
	}
	opponent := pokeapi.Matchup{
		Types:     []string{"Electric"},
		Relations: rel([]string{"ground"}, []string{"electric", "flying", "steel"}, nil),
	}

	ranked := pokeapi.RankDefense(opponent, []pokeapi.MemberMatchup{ground})
	if len(ranked) != 1 {
		t.Fatalf("got %d recommendations, want 1", len(ranked))
	}
	rec := ranked[0]
	if rec.Weaknesses != 0 || rec.Resistances != 0 || rec.Immunities != 1 || rec.Coverage != 1 || rec.Score != 3 {
		t.Errorf("counts = %+v", rec)
	}
	wantReason := "Weak to nothing from Electric; immune to Electric; hits Electric super-effectively with Ground."
	if rec.Reason != wantReason {
		t.Errorf("reason = %q, want %q", rec.Reason, wantReason)
	}
}

func TestRankingDoesNotMutateMembers(t *testing.T) {
	opponent := pokeapi.Matchup{
		Types:     []string{"Electric"},
		Relations: rel([]string{"Ground"}, []string{"Electric", "Flying", "Steel"}, nil),
	}
	members := []pokeapi.MemberMatchup{
		{Name: "Zap", Types: []string{"Electric"}, Relations: rel([]string{"Ground"}, []string{"Electric", "Flying", "Steel"}, nil)},
		{Name: "Tank", Types: []string{"Ground"}, Relations: rel(nil, nil, []string{"Electric"})},
		{Name: "Leaf", Types: []string{"Grass"}, Relations: rel(nil, []string{"Electric", "Grass"}, nil)},
	}
	before := make([]pokeapi.MemberMatchup, len(members))
	copy(before, members)
	beforeTypes := make([][]string, len(members))
	for i, member := range members {
		beforeTypes[i] = append([]string(nil), member.Types...)
	}

	pokeapi.RankDefense(opponent, members)
	pokeapi.RankOffense(opponent, members)
	pokeapi.RankCombined(opponent, members)

	if !reflect.DeepEqual(members, before) {
		t.Fatalf("members mutated: got %+v, want %+v", members, before)
	}
	for i := range members {
		if !reflect.DeepEqual(members[i].Types, beforeTypes[i]) {
			t.Errorf("member %d types mutated: got %v, want %v", i, members[i].Types, beforeTypes[i])
		}
	}
}
