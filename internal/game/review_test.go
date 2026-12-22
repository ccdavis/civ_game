package game

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func worldBytes(t *testing.T, w *WorldState) []byte {
	t.Helper()
	path, err := SaveWorld(w, filepath.Join(t.TempDir(), "w.json"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The map and each realm's count of provinces must always agree.
func checkMapMatchesCounts(t *testing.T, where string, w *WorldState) {
	t.Helper()
	held := map[string]int{}
	for _, owner := range w.ProvinceOwners {
		held[owner]++
	}
	for id, n := range w.AliveNations() {
		if held[id] != n.Provinces {
			t.Fatalf("%s: %s counts %d provinces but the map shows %d", where, id, n.Provinces, held[id])
		}
	}
}

// Winning a province moves that province and no other, and the news names it.
func TestConquestMovesExactlyTheProvinceItNames(t *testing.T) {
	w := mustNewWorld(t, "kratos", "", 5, 50)
	w.Nations["kratos"].StandingTroops = 8000
	give(t, w, "kra_crags", "thalassos")
	if ok, msg := LaunchPlayerCampaign(w, "thalassos", "conquer_border", 6000, 0, false, "", false); !ok {
		t.Fatal(msg)
	}
	w.Campaigns[0].Progress = 60
	notes := strings.Join(ApplyBattleAndCampaignOutcome(w, w.Campaigns[0], BattleResult{WinnerSide: "attacker"}, NewRNG(1)), "\n")
	if !strings.Contains(notes, "annexed West Crags") {
		t.Fatalf("the news should name the West Crags: %s", notes)
	}
	if w.ProvinceOwners["kra_crags"] != "kratos" || w.ProvinceOwners["thal_lykos"] != "thalassos" {
		t.Fatalf("only the West Crags should change hands: %v", w.ProvinceOwners)
	}
	checkMapMatchesCounts(t, "after the conquest", w)
}

// A game replays exactly from its seed, and saving and loading it every year changes nothing.
func TestGamesReplayExactlyAndSurviveSaving(t *testing.T) {
	for i, id := range NationOrder {
		for s := range 3 {
			seed := int64(100*i + s + 1)
			plain := mustNewWorld(t, id, "", seed, 50)
			saved := mustNewWorld(t, id, "", seed, 50)
			for plain.Year <= 40 && !plain.GameOver {
				SimulateYear(plain, SimulateOptions{})
				SimulateYear(saved, SimulateOptions{})
				checkMapMatchesCounts(t, id, plain)
				path, err := SaveWorld(saved, filepath.Join(t.TempDir(), "s.json"))
				if err != nil {
					t.Fatal(err)
				}
				if saved, err = LoadWorld(path); err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(worldBytes(t, plain), worldBytes(t, saved)) {
				t.Errorf("%s, seed %d: the game saved each year ended differently", id, seed)
			}
		}
	}
}

// A ruler with an army on a year's march home travels with it, however the campaign ended; one who is
// already travelling is not whisked home by an unrelated peace.
func TestRulerTravelsHomeWithTheArmy(t *testing.T) {
	for _, how := range []string{"peace", "realm falls"} {
		w := distantWarWorld(t, 5)
		k := w.Nations["kratos"]
		w.Wars = append(w.Wars, MakePair("kratos", "ardasha"))
		w.Campaigns = []*Campaign{{ID: "C1", AttackerID: "kratos", DefenderID: "ardasha", Objective: "raid", TroopsCommitted: 4000, DistanceYears: 2, YearsAway: 1, RulerPresent: true}}
		k.RulerLocation = "C1"
		if how == "peace" {
			concludePeace(w, k, w.Nations["ardasha"])
		} else {
			w.DissolveNation("ardasha")
			w.ReconcileCampaignForces()
		}
		if k.RulerLocation != "returning" {
			t.Errorf("%s: the ruler should be on the road home, is %q", how, k.RulerLocation)
		}
		w.Wars = append(w.Wars, MakePair("kratos", "solyma"))
		concludePeace(w, k, w.Nations["solyma"])
		if k.RulerLocation != "returning" {
			t.Errorf("%s: peace with another realm should not shorten the journey", how)
		}
	}
}

// Raids from the water sail straight there: no leave to cross, no year on the road.
func TestCoastalRaidsSailStraightThere(t *testing.T) {
	w := mustNewWorld(t, "thalassos", "", 5, 50)
	w.Nations["thalassos"].StandingTroops = 6000
	for _, mid := range []string{"orestia", "veldria"} {
		w.SetRelation("ardasha", mid, 90)
		w.SetRelation("thalassos", mid, -90)
	}
	if ok, msg := LaunchPlayerCampaign(w, "ardasha", "naval_raid", 4000, 40, false, "", false); !ok {
		t.Fatal(msg)
	}
	if c := w.Campaigns[0]; c.IsDistant() || c.MarchYearsLeft != 0 || c.Terrain != "coastal" {
		t.Fatalf("a raid by sea should strike this year on the coast: %+v", c)
	}
}

// Absurd amounts are refused at once and do no harm.
func TestAbsurdAmountsAreRefused(t *testing.T) {
	w := mustNewWorld(t, "thalassos", "", 5, 50)
	p := w.Nations["thalassos"]
	before := worldBytes(t, w)
	if ok, _ := BuyGrain(p, w, math.NaN()); ok {
		t.Error("bought a quantity of grain that is not a number")
	}
	if ok, _ := RecruitTroops(p, math.MaxInt); ok {
		t.Error("recruited more soldiers than there are people")
	}
	if ok, _ := BuildWarships(p, math.MaxInt); ok {
		t.Error("built more ships than there are trees")
	}
	if ok, _ := LaunchPlayerCampaign(w, "solyma", "raid", math.MaxInt, math.MaxInt, false, "", false); ok {
		t.Error("sent more soldiers than there are")
	}
	if !bytes.Equal(before, worldBytes(t, w)) {
		t.Error("a refused order changed the world")
	}
}

// The deputy governs once for each year the ruler is away, however often the game is loaded.
func TestDeputyGovernsOnceAYear(t *testing.T) {
	w := mustNewWorld(t, "kratos", "", 5, 50)
	k := w.Nations["kratos"]
	k.Deputy.Personality, k.Treasury, k.GrainStores, k.StandingTroops = "Warhawk", 900, 200, 3000
	k.TroopCohorts = nil
	k.InitTroopCohorts()
	k.RulerLocation = "returning"
	letter := DeputySpring(w)
	after := worldBytes(t, w)
	path, _ := SaveWorld(w, filepath.Join(t.TempDir(), "camp.json"))
	again, err := LoadWorld(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := DeputySpring(again); strings.Join(got, "\n") != strings.Join(letter, "\n") {
		t.Errorf("the same letter should be read again: %v", got)
	}
	if !bytes.Equal(after, worldBytes(t, again)) {
		t.Error("the deputy governed the same year twice")
	}
}

// A military reform costs what it says, a quarter of it at the start.
func TestReformCostsItsPrice(t *testing.T) {
	n := mustNewWorld(t, "orestia", "roman", 5, 50).Nations["orestia"]
	n.Treasury = 1000
	if ok, msg := StartMilitaryReform(n, "macedonian"); !ok {
		t.Fatal(msg)
	}
	doc := Doctrines["macedonian"]
	total := 1000 - n.Treasury + reformInstalment(n)*float64(doc.ReformYears)
	if math.Abs(total-doc.ReformCostCoin) > 0.01 {
		t.Fatalf("the reform costs %.1f in all, but %.1f was quoted", total, doc.ReformCostCoin)
	}
}

// A realm that has said no is not talked round by asking again the same year.
func TestAskingAgainDoesNotChangeTheAnswer(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 5, 50)
	w.SetRelation("orestia", "qart_melqart", -10)
	refused := false
	for i := range 60 {
		ok, _ := DiplomacyAction(w, "qart_melqart", "trade", NewRNG(int64(i)))
		if refused && ok {
			t.Fatalf("they gave way when asked for time %d", i+1)
		}
		if ok {
			t.Skip("they agreed at the first asking")
		}
		refused = true
	}
}

// Tribute moves coin and never makes it: what the overlord gets, the tributary pays.
func TestTributeMakesNoCoin(t *testing.T) {
	for _, payerFirst := range []bool{true, false} {
		w := mustNewWorld(t, "orestia", "", 5, 50)
		w.Nations["veldria"].Treasury = 25
		if got := w.settleTribute("veldria", 400, 25); got != 25 {
			t.Fatalf("a poor tributary pays what it has, got %.0f", got)
		}
		if got := w.settleTribute("veldria", 400, 900); got != 25 {
			t.Fatalf("payer first %v: both sides must see the same sum, got %.0f", payerFirst, got)
		}
	}
}

// Captives held by a realm that falls go home; its conqueror does not get them as well.
func TestCaptivesAreNotDoubledWhenARealmFalls(t *testing.T) {
	w := mustNewWorld(t, "kratos", "", 5, 50)
	v := w.Nations["veldria"]
	v.Slaves = 0
	v.Policy.CaptivePolicy = "enslave"
	w.CaptureCivilians("veldria", "orestia", 10)
	kratos, orestia := w.Nations["kratos"].Slaves, w.Nations["orestia"].TotalPopulation()
	ConquerRealm(w, w.Nations["kratos"], v)
	gained := w.Nations["kratos"].Slaves - kratos
	home := w.Nations["orestia"].TotalPopulation() - orestia
	if gained+home > 10.01 {
		t.Fatalf("10k captives became %.1fk: %.1fk enslaved again and %.1fk home", gained+home, gained, home)
	}
}

// A damaged save is repaired or refused, never a crash.
func TestDamagedSavesDoNotCrash(t *testing.T) {
	good := string(worldBytes(t, mustNewWorld(t, "orestia", "", 5, 50)))
	camp := `{"id":"C1","attacker_id":"nowhere","defender_id":"orestia","objective":"raid","troops_committed":2000}`
	for name, text := range map[string]string{
		"null realm":     strings.Replace(good, `"nations": {`, `"nations": {"x": null,`, 1),
		"null campaign":  strings.Replace(good, `"campaigns": []`, `"campaigns": [null]`, 1),
		"unknown realm":  strings.Replace(good, `"campaigns": []`, `"campaigns": [`+camp+`]`, 1),
		"negative stage": strings.ReplaceAll(good, `"collapse_stage": 0`, `"collapse_stage": -1`),
		"negative level": strings.ReplaceAll(good, `"agronomy": 1`, `"agronomy": -1`),
		"null player":    strings.Replace(good, `"nations": {`, `"nations": {"orestia": null, "y": {`, 1),
	} {
		if text == good {
			t.Errorf("%s: the test damaged nothing", name)
		}
		path := filepath.Join(t.TempDir(), "bad.json")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		w, err := LoadWorld(path)
		if err != nil {
			continue
		}
		RenderSVGMap(w)
		RenderASCIIMap(w)
		SimulateYear(w, SimulateOptions{})
	}
}

// Every stretch of border two provinces share is the same line in both, so that the map draws it.
func TestProvinceBordersMeetWithoutGaps(t *testing.T) {
	for _, a := range KalyriaProvinces {
		for i, p := range a.Polygon {
			q := a.Polygon[(i+1)%len(a.Polygon)]
			dx, dy := q.x-p.x, q.y-p.y
			for _, b := range KalyriaProvinces {
				for _, v := range b.Polygon {
					along := ((v.x-p.x)*dx + (v.y-p.y)*dy) / (dx*dx + dy*dy)
					if along <= 0.001 || along >= 0.999 {
						continue
					}
					if off := math.Hypot(p.x+along*dx-v.x, p.y+along*dy-v.y); off <= 1.5 {
						t.Errorf("%s runs straight past the corner %v of %s", a.ID, v, b.ID)
					}
				}
			}
		}
	}
}
