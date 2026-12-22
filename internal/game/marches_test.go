package game

import (
	"path/filepath"
	"strings"
	"testing"
)

// give hands a province from one realm to another, keeping the realms' province counts true.
func give(t *testing.T, w *WorldState, provinceID, to string) {
	t.Helper()
	w.NormalizeProvinces()
	from := w.ProvinceOwners[provinceID]
	w.ProvinceOwners[provinceID] = to
	w.Nations[from].Provinces--
	w.Nations[to].Provinces++
}

// Only marching overland across a third realm takes a year. Bordering realms and voyages do not.
func TestOnlyOverlandMarchesThroughAnotherRealmTakeAYear(t *testing.T) {
	far := map[NationPair]bool{
		MakePair("veldria", "kratos"): true, MakePair("veldria", "solyma"): true, MakePair("kratos", "ardasha"): true,
	}
	for _, a := range NationOrder {
		for _, b := range NationOrder {
			if a == b {
				continue
			}
			want := 1
			if far[MakePair(a, b)] {
				want = 2
			}
			if got := GetRouteInfo(a, b).Distance; got != want {
				t.Errorf("%s to %s: distance %d, want %d", a, b, got, want)
			}
			for _, r := range FindTransitRoutes(a, b, true) {
				if (r.Distance >= 2) == r.NeedsSea {
					t.Errorf("%s to %s by %v: distance %d, by sea %v", a, b, r.Path, r.Distance, r.NeedsSea)
				}
			}
		}
	}
}

// An army sent by sea fights that year, and is home by the next spring if its campaign ends.
func TestAVoyageIsThereAndBackWithinTheYear(t *testing.T) {
	w := mustNewWorld(t, "thalassos", "", 5, 50)
	w.Nations["thalassos"].StandingTroops = 6000
	w.Nations["thalassos"].Fleet = 40
	if ok, msg := LaunchPlayerCampaign(w, "solyma", "raid", 4000, 40, false, "", false); !ok {
		t.Fatalf("launch: %s", msg)
	} else if strings.Contains(msg, "year's march") {
		t.Fatalf("a voyage should not be called a year's march: %s", msg)
	}
	camp := w.Campaigns[len(w.Campaigns)-1]
	fought := false
	for _, br := range SimulateYear(w, SimulateOptions{}).BattleResults {
		fought = fought || br.AttackerID == "thalassos" && br.DefenderID == "solyma"
	}
	if !fought {
		t.Fatal("the army should fight in the year it sails")
	}
	w.RecallCampaign(camp)
	if got := w.TroopsOnRoadHome("thalassos"); got != 0 {
		t.Fatalf("the army should be home by spring, but %d are still on the way", got)
	}
}

// A province taken by an overseas enemy is still next door: the army walks there the same year,
// needs no ships, and takes back that province and not one across the water.
func TestALostProvinceIsWonBackByLandTheSameYear(t *testing.T) {
	w := mustNewWorld(t, "kratos", "", 5, 50)
	w.Nations["kratos"].StandingTroops = 8000
	if ok, _ := LaunchPlayerCampaign(w, "thalassos", "conquer_border", 5000, 0, false, "", false); ok {
		t.Fatal("before the loss, Thalassos can only be reached by sea")
	}
	give(t, w, "kra_crags", "thalassos")
	if ok, _ := LaunchPlayerCampaign(w, "thalassos", "besiege_capital", 5000, 0, false, "", false); ok {
		t.Fatal("their capital is still across the sea and needs ships")
	}
	ok, msg := LaunchPlayerCampaign(w, "thalassos", "conquer_border", 5000, 0, false, "", false)
	if !ok || !strings.Contains(msg, "West Crags") {
		t.Fatalf("the army should set out by land for the West Crags: %v %s", ok, msg)
	}
	c := w.Campaigns[len(w.Campaigns)-1]
	if c.MarchYearsLeft != 0 || c.IsDistant() || c.Terrain != "pass" {
		t.Fatalf("it should fight this year in the passes: %+v", c)
	}
	if len(BuildBattleEvents(w)) == 0 {
		t.Fatal("there should be a battle this year")
	}
	if got := w.TransferBorderProvince("kratos", "thalassos"); got != "West Crags" {
		t.Fatalf("victory should win back the West Crags, got %q", got)
	}
}

// Land an enemy has taken from someone else counts too when it lies on our border, and is chosen
// ahead of that enemy's own shore.
func TestEnemyLandOnOurBorderIsReachedByLand(t *testing.T) {
	w := mustNewWorld(t, "kratos", "", 5, 50)
	give(t, w, "ore_west", "thalassos")
	if _, name, ok := w.FrontierRoute("kratos", "thalassos"); !ok || name != "Saronian Coast" {
		t.Fatalf("the Saronian Coast borders the West Crags by land: %q %v", name, ok)
	}
	if got := w.TransferBorderProvince("kratos", "thalassos"); got != "Saronian Coast" {
		t.Fatalf("an army on land should take the province it can walk to, got %q", got)
	}
	if _, _, ok := w.FrontierRoute("qart_melqart", "kratos"); ok {
		t.Fatal("an island realm has no land border with the mainland")
	}
}

// A province held by a realm beyond a third one needs nobody's leave to reach.
func TestNoLeaveIsNeededToReachOurOwnLostLand(t *testing.T) {
	w := mustNewWorld(t, "veldria", "", 5, 50)
	w.Nations["veldria"].StandingTroops = 6000
	w.SetRelation("orestia", "veldria", -50)
	give(t, w, "vel_west", "kratos")
	ok, msg := LaunchPlayerCampaign(w, "kratos", "conquer_border", 4000, 0, false, "", false)
	if !ok || w.Campaigns[0].MarchYearsLeft != 0 || w.Campaigns[0].DefenderID != "kratos" {
		t.Fatalf("the West Timberlands are our own land: %v %s", ok, msg)
	}
}

// Computer realms follow the same rule: Kratos, without a ship, marches on its lost province.
func TestComputerRealmWinsBackItsProvinceByLand(t *testing.T) {
	marched := false
	for seed := int64(1); seed <= 40 && !marched; seed++ {
		w := mustNewWorld(t, "ardasha", "", seed, 50)
		give(t, w, "kra_crags", "thalassos")
		w.Nations["kratos"].Fleet = 0
		w.Nations["kratos"].StandingTroops = 12000
		w.Wars = append(w.Wars, MakePair("kratos", "thalassos"))
		RunAIDiplomacyAndCampaigns(w, NewRNG(seed), nil, nil)
		for _, c := range w.Campaigns {
			if c.AttackerID == "kratos" && c.DefenderID == "thalassos" {
				marched = true
				if c.MarchYearsLeft != 0 || c.Terrain != "pass" || !AimsAtFrontier(c.Objective) {
					t.Fatalf("Kratos should go by land to its lost province: %+v", c)
				}
			}
		}
	}
	if !marched {
		t.Fatal("Kratos never marched")
	}
}

// Loading a save from before these rules brings armies that no longer have far to go to their
// destinations, and leaves real overland marches on the road.
func TestOldSavesAreFreedFromLongVoyages(t *testing.T) {
	w := mustNewWorld(t, "kratos", "", 5, 50)
	k := w.Nations["kratos"]
	k.StandingTroops, k.Fleet = 20000, 40
	old := func(id, target string, path ...string) *Campaign {
		return &Campaign{ID: id, AttackerID: "kratos", DefenderID: target, Objective: "conquer_border", TroopsCommitted: 3000, FleetCommitted: 8, DistanceYears: 2, MarchYearsLeft: 1, TransitPath: path}
	}
	w.Campaigns = []*Campaign{old("C1", "thalassos", "kratos", "thalassos"), old("C2", "ardasha", "kratos", "orestia", "ardasha")}
	w.ReturningArmies = []ReturningArmy{
		{NationID: "kratos", From: "thalassos", Troops: 2000, Fleet: 8, YearsLeft: 1},
		{NationID: "kratos", From: "ardasha", Troops: 1500, YearsLeft: 1},
	}
	w.RulesVersion = 0 // a save from before the rules were numbered
	path, err := SaveWorld(w, filepath.Join(t.TempDir(), "old.json"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := LoadWorld(path)
	if err != nil {
		t.Fatal(err)
	}
	if c := got.Campaigns[0]; c.MarchYearsLeft != 0 || c.IsDistant() {
		t.Fatalf("the army bound for Thalassos should have arrived: %+v", c)
	}
	if c := got.Campaigns[1]; c.MarchYearsLeft != 1 || !c.IsDistant() {
		t.Fatalf("the army crossing Orestia is still on the road: %+v", c)
	}
	if len(got.ReturningArmies) != 1 || got.ReturningArmies[0].From != "ardasha" {
		t.Fatalf("only the army from Ardasha should still be marching home: %+v", got.ReturningArmies)
	}
}

// Ships limit how many soldiers can cross the sea, for landings and for raids from the water.
func TestShipsLimitHowManySoldiersCanCross(t *testing.T) {
	w := mustNewWorld(t, "thalassos", "", 5, 50)
	th := w.Nations["thalassos"]
	th.StandingTroops, th.Fleet = 9000, 60
	for _, objective := range []string{"raid", "conquer_border", "besiege_capital", "naval_raid"} {
		ok, msg := LaunchPlayerCampaign(w, "solyma", objective, 4001, 40, false, "", false)
		if ok || !strings.Contains(msg, "takes 41 ships") {
			t.Fatalf("%s: 40 ships cannot carry 4,001 soldiers: %v %s", objective, ok, msg)
		}
	}
	if w.AtWar("thalassos", "solyma") {
		t.Fatal("a refused campaign must not start a war")
	}
	if ok, msg := LaunchPlayerCampaign(w, "solyma", "conquer_border", 4000, 40, false, "", false); !ok {
		t.Fatalf("40 ships carry 4,000 soldiers: %s", msg)
	}
	// A raid from the water needs its ships even against a realm we share a border with.
	o := mustNewWorld(t, "orestia", "", 5, 50)
	if ok, _ := LaunchPlayerCampaign(o, "kratos", "naval_raid", 3000, 22, false, "", false); ok {
		t.Fatal("22 ships cannot carry a raid of 3,000")
	}
}

// Computer realms never send more soldiers over the sea than their ships can carry.
func TestComputerRealmsLoadNoMoreThanTheirShipsCarry(t *testing.T) {
	crossings := 0
	for seed := int64(1); seed <= 60; seed++ {
		w := mustNewWorld(t, "veldria", "", seed, 50)
		seen := map[*Campaign]bool{}
		for range 12 {
			w.Year++
			RunAIDiplomacyAndCampaigns(w, NewRNG(seed*100+int64(w.Year)), nil, nil)
			for _, c := range w.Campaigns {
				if seen[c] {
					continue
				}
				seen[c] = true
				transitID := ""
				if len(c.TransitPath) > 2 {
					transitID = c.TransitPath[1]
				}
				if !GoesBySea(w.CampaignRoute(c.AttackerID, c.DefenderID, c.Objective, transitID), c.Objective) {
					continue
				}
				crossings++
				if c.FleetCommitted < ShipsNeeded(c.TroopsCommitted) {
					t.Fatalf("seed %d: %s sent %d soldiers to %s in %d ships", seed, c.AttackerID, c.TroopsCommitted, c.DefenderID, c.FleetCommitted)
				}
			}
			w.Campaigns = nil
		}
	}
	if crossings == 0 {
		t.Fatal("no computer realm ever crossed the sea")
	}
	t.Logf("%d sea crossings", crossings)
}

// A conquest or a siege takes as many years of fighting over the sea as it does by land, and the
// ships then bring the army home by the next spring. A raid by sea is over within the year.
func TestSeaInvasionsTakeAsLongAsLandOnesAndComeStraightHome(t *testing.T) {
	for objective, years := range map[string]int{"raid": 1, "naval_raid": 1, "conquer_border": 2, "besiege_capital": 2} {
		for _, target := range []string{"kratos", "qart_melqart"} { // by land, by sea
			w := mustNewWorld(t, "orestia", "", 5, 50)
			w.Nations["orestia"].StandingTroops, w.Nations["orestia"].Fleet = 9000, 80
			w.Nations[target].StandingTroops = 5000
			transit := ""
			if target == "qart_melqart" {
				transit = "kratos"
				w.Alliances = append(w.Alliances, MakePair("orestia", "kratos"))
			}
			if ok, msg := LaunchPlayerCampaign(w, target, objective, 8000, 80, false, transit, false); !ok {
				t.Fatalf("%s against %s: %s", objective, target, msg)
			}
			c := w.Campaigns[0]
			took := 0
			for ; len(w.Campaigns) > 0 && took < 5; took++ {
				if c.MarchYearsLeft != 0 {
					t.Fatalf("%s against %s: the army should fight every year", objective, target)
				}
				ApplyBattleAndCampaignOutcome(w, c, BattleResult{WinnerSide: "attacker"}, NewRNG(1))
				w.advanceMarches([]*Campaign{c})
			}
			if took != years {
				t.Errorf("%s against %s took %d years, want %d", objective, target, took, years)
			}
			if got := w.TroopsOnRoadHome("orestia"); got != 0 {
				t.Errorf("%s against %s: %d soldiers still on the way home", objective, target, got)
			}
		}
	}
}

// Thalassos is an island: no one walks there, and it walks nowhere. Land it has taken on the
// mainland is another matter.
func TestThalassosIsReachedOnlyByShip(t *testing.T) {
	for _, id := range NationOrder {
		if id == "thalassos" {
			continue
		}
		for _, way := range [][2]string{{id, "thalassos"}, {"thalassos", id}} {
			if r := GetRouteInfo(way[0], way[1]); !GoesBySea(r, "conquer_border") || r.Distance != 1 {
				t.Errorf("%s to %s should be a voyage within the year: %+v", way[0], way[1], r)
			}
		}
	}
	w := mustNewWorld(t, "orestia", "", 5, 50)
	w.Nations["orestia"].Fleet = 30
	if ok, msg := LaunchPlayerCampaign(w, "thalassos", "conquer_border", 3000, 29, false, "", false); ok || !strings.Contains(msg, "takes 30 ships") {
		t.Fatalf("3,000 soldiers need 30 ships to cross the sound: %v %s", ok, msg)
	}
	if ok, msg := LaunchPlayerCampaign(w, "thalassos", "conquer_border", 3000, 30, false, "", false); !ok {
		t.Fatal(msg)
	}
	w = mustNewWorld(t, "orestia", "", 5, 50)
	give(t, w, "ore_west", "thalassos")
	if ok, msg := LaunchPlayerCampaign(w, "thalassos", "conquer_border", 3000, 0, false, "", false); !ok || !strings.Contains(msg, "Saronian Coast") {
		t.Fatalf("our own lost coast needs no ships: %v %s", ok, msg)
	}
}
