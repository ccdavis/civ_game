package game

import (
	"encoding/xml"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThirtyYearWorldSimulationRunsCleanly(t *testing.T) {
	world := mustNewWorld(t, "orestia", "roman", 2026, 40)
	totalEvents := 0
	for range 30 {
		if world.GameOver {
			break
		}
		summary := SimulateYear(world, SimulateOptions{})
		totalEvents += len(summary.PlayerNotes) + len(summary.WorldNews) + len(summary.BattleNotes)
		for _, n := range world.AllNations() {
			if math.IsNaN(n.Treasury) || math.IsNaN(n.Greer.Capital) {
				t.Fatalf("NaN detected in %s", n.ID)
			}
			if n.Treasury < 0.0 || n.GrainStores < 0.0 {
				t.Fatalf("negative treasury/grain in %s: %.2f / %.2f", n.ID, n.Treasury, n.GrainStores)
			}
		}
	}
	// A ruler who gives no orders for thirty years may be conquered before they are over.
	conquered := world.GameOver && !world.Nations["orestia"].Alive
	if world.Year != 31 && !conquered {
		t.Fatalf("expected year 31 or a conquered realm, got year %d (game over %v)", world.Year, world.GameOver)
	}
	if totalEvents <= 10 {
		t.Fatalf("expected rich world events (>10), got %d", totalEvents)
	}
}

func TestSaveAndLoadRoundtrip(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "carthaginian", 314, 50)
	SimulateYear(world, SimulateOptions{})
	saveFile := filepath.Join(t.TempDir(), "test_save.json")
	if _, err := SaveWorld(world, saveFile); err != nil {
		t.Fatalf("SaveWorld failed: %v", err)
	}
	loaded, err := LoadWorld(saveFile)
	if err != nil {
		t.Fatalf("LoadWorld failed: %v", err)
	}
	if loaded.Year != world.Year || loaded.PlayerID != "thalassos" {
		t.Fatalf("mismatch after roundtrip: year=%d player=%s", loaded.Year, loaded.PlayerID)
	}
	if loaded.Nations["thalassos"].DoctrineID != "carthaginian" {
		t.Fatalf("doctrine mismatch: %s", loaded.Nations["thalassos"].DoctrineID)
	}
	if loaded.Nations["thalassos"].Greer.Capital != world.Nations["thalassos"].Greer.Capital {
		t.Fatalf("capital mismatch: %.2f vs %.2f", loaded.Nations["thalassos"].Greer.Capital, world.Nations["thalassos"].Greer.Capital)
	}
}

func TestASCIIAndSVGMaps(t *testing.T) {
	world := mustNewWorld(t, "veldria", "", 7, 50)
	world.ClimatePhase = "Cool & Stormy"
	world.Wars = append(world.Wars, MakePair("orestia", "kratos"))
	world.Alliances = append(world.Alliances, MakePair("veldria", "orestia"))
	world.Campaigns = append(world.Campaigns, &Campaign{
		ID:              "C1",
		AttackerID:      "orestia",
		DefenderID:      "kratos",
		Objective:       "conquer_border",
		TroopsCommitted: 4000,
		DistanceYears:   1,
		Terrain:         "pass",
		GeneralName:     "Marcus Valerios",
	})

	asciiOut := RenderASCIIMap(world)
	for _, want := range []string{"KALYRIA", "[YOU] Veldria", "Iron Pass", "Halyx"} {
		if !strings.Contains(asciiOut, want) {
			t.Fatalf("ASCII map missing %q", want)
		}
	}

	svgPath := filepath.Join(t.TempDir(), "map.svg")
	if _, err := GenerateSVGMap(svgPath, world); err != nil {
		t.Fatalf("GenerateSVGMap failed: %v", err)
	}
	raw, err := os.ReadFile(svgPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	svgText := string(raw)

	var root struct {
		XMLName xml.Name
	}
	if err := xml.Unmarshal(raw, &root); err != nil {
		t.Fatalf("SVG is not valid XML: %v", err)
	}
	if root.XMLName.Local != "svg" {
		t.Fatalf("expected <svg> root, got <%s>", root.XMLName.Local)
	}
	for _, expected := range []string{
		"League of Thalassos",
		"Suffetate of Qart-Melqart",
		"Realm Border",
		"Iron Pass",
		"Halyx Delta",
		"Cool &amp; Stormy",
	} {
		if !strings.Contains(svgText, expected) {
			t.Fatalf("SVG missing %q", expected)
		}
	}
}

func TestWartimeDiplomacyRelationsGiftsPeaceFactorsAndIndemnity(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "", 61, 50)
	p := world.Nations["thalassos"]
	v := world.Nations["veldria"]
	if world.Relations["thalassos"]["veldria"] != 28 {
		t.Fatalf("expected initial relation 28, got %d", world.Relations["thalassos"]["veldria"])
	}

	ok, _ := DiplomacyAction(world, "veldria", "declare_war", NewRNG(1))
	if !ok {
		t.Fatalf("declare_war failed")
	}
	warRel := world.Relations["thalassos"]["veldria"]
	if warRel > -40 {
		t.Fatalf("war declaration must plunge relations to <= -40, got %d", warRel)
	}

	p.Treasury = 500.0
	okG, msgG := DiplomacyAction(world, "veldria", "gift", NewRNG(1))
	if !okG {
		t.Fatalf("wartime gift failed: %s", msgG)
	}
	gain := world.Relations["thalassos"]["veldria"] - warRel
	if gain <= 0 || gain > 8 {
		t.Fatalf("wartime gifts should yield small gains (1..8), got +%d", gain)
	}
	if !strings.Contains(msgG, "Wartime appeasement") {
		t.Fatalf("expected wartime appeasement wording, got %q", msgG)
	}

	p.StandingTroops = 500
	v.StandingTroops = 8000
	infoBad := EvaluatePeaceWillingness(world, "thalassos", "veldria", 0.0)
	if infoBad.Score >= 0 || infoBad.RequiredIndemnity < 60.0 {
		t.Fatalf("unexpected peace eval: %+v", infoBad)
	}
	okP, msgP := DiplomacyAction(world, "veldria", "peace", NewRNG(1))
	if okP || !strings.Contains(msgP, "stronger enemy army") || !strings.Contains(msgP, "War Indemnity") {
		t.Fatalf("unexpected white peace response: ok=%v msg=%q", okP, msgP)
	}

	world.SetRelation("thalassos", "veldria", 20)
	infoBetter := EvaluatePeaceWillingness(world, "thalassos", "veldria", 0.0)
	if !(infoBetter.Score > infoBad.Score) {
		t.Fatalf("relations should improve peace score: %.1f vs %.1f", infoBetter.Score, infoBad.Score)
	}

	p.Treasury = 450.0
	okInd, msgInd := DiplomacyAction(world, "veldria", "peace_indemnity", NewRNG(1))
	if !okInd || world.AtWar("thalassos", "veldria") || !strings.Contains(msgInd, "PEACE BOUGHT WITH INDEMNITY") {
		t.Fatalf("peace_indemnity failed: ok=%v msg=%q", okInd, msgInd)
	}
}

func TestLegacySavesLoadAndSimulateCleanly(t *testing.T) {
	for _, tc := range []struct {
		relPath  string
		playerID string
		year     int
	}{
		{filepath.Join("..", "..", "saves", "thalassos_yr12.json"), "thalassos", 12},
		{filepath.Join("..", "..", "saves", "orestia_yr22.json"), "orestia", 22},
		{filepath.Join("..", "..", "saves", "veldria_yr28.json"), "veldria", 28},
	} {
		if _, err := os.Stat(tc.relPath); err != nil {
			continue
		}
		world, err := LoadWorld(tc.relPath)
		if err != nil {
			t.Fatalf("LoadWorld(%s) failed: %v", tc.relPath, err)
		}
		if world.PlayerID != tc.playerID || world.Year != tc.year {
			t.Fatalf("unexpected metadata for %s: player=%s year=%d", tc.relPath, world.PlayerID, world.Year)
		}
		summary := SimulateYear(world, SimulateOptions{})
		if summary.Year != tc.year || world.Year != tc.year+1 {
			t.Fatalf("simulation failed on legacy save %s", tc.relPath)
		}
	}
}

func TestDefensiveAlliancesAndPeaceTruces(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "", 73, 50)
	world.Alliances = append(world.Alliances, MakePair("orestia", "kratos"))
	world.SetRelation("orestia", "kratos", 40)

	ok, msg := DiplomacyAction(world, "kratos", "declare_war", NewRNG(1))
	if !ok {
		t.Fatalf("declare_war failed: %s", msg)
	}
	if !world.AtWar("thalassos", "orestia") {
		t.Fatalf("defensive ally Orestia must join the war")
	}
	if !strings.Contains(msg, "ALLIANCE HONORED") {
		t.Fatalf("expected ALLIANCE HONORED in %q", msg)
	}

	world.Nations["thalassos"].Treasury = 500.0
	okP, msgP := DiplomacyAction(world, "kratos", "peace_indemnity", NewRNG(1))
	if !okP {
		t.Fatalf("peace_indemnity failed: %s", msgP)
	}
	if world.TruceYears("thalassos", "kratos") != 4 {
		t.Fatalf("expected 4-year truce, got %d", world.TruceYears("thalassos", "kratos"))
	}
	okW, msgW := DiplomacyAction(world, "kratos", "declare_war", NewRNG(1))
	if okW || !strings.Contains(msgW, "Truce") {
		t.Fatalf("expected truce block, got ok=%v msg=%q", okW, msgW)
	}

	world.TurnActionsUsed = append(world.TurnActionsUsed, "drill")
	SimulateYear(world, SimulateOptions{})
	if world.TruceYears("thalassos", "kratos") != 3 {
		t.Fatalf("expected truce to tick down to 3, got %d", world.TruceYears("thalassos", "kratos"))
	}
	if len(world.TurnActionsUsed) != 0 {
		t.Fatalf("expected TurnActionsUsed to reset, got %v", world.TurnActionsUsed)
	}
}

func TestVictorsPeaceDemandIndemnityAndTribute(t *testing.T) {
	// 1. Rejects when WhiteScore < 12
	wLow := mustNewWorld(t, "orestia", "macedonian", 11, 50)
	wLow.Wars = append(wLow.Wars, MakePair("orestia", "ardasha"))
	wLow.Nations["orestia"].StandingTroops = 4000
	wLow.Nations["ardasha"].StandingTroops = 6000
	okLow, msgLow := DiplomacyAction(wLow, "ardasha", "peace_demand", NewRNG(1))
	if okLow || !strings.Contains(msgLow, "not beaten enough") {
		t.Fatalf("expected peace_demand rejection when not dominating, got ok=%v msg=%q", okLow, msgLow)
	}

	// 2. Overwhelming victory (WhiteScore >= 30) extracts indemnity AND annual tribute
	wWin := mustNewWorld(t, "orestia", "macedonian", 12, 50)
	wWin.Wars = append(wWin.Wars, MakePair("orestia", "ardasha"))
	wWin.Nations["orestia"].StandingTroops = 9500
	wWin.Nations["orestia"].Treasury = 100.0
	wWin.Nations["ardasha"].StandingTroops = 800
	wWin.Nations["ardasha"].Treasury = 200.0
	wWin.Nations["ardasha"].Stability = 35.0
	wWin.AddMilitaryPrisoners("orestia", "ardasha", 1200)

	pinfo := EvaluatePeaceWillingness(wWin, "orestia", "ardasha", 0.0)
	if pinfo.WhiteScore < 30.0 || pinfo.DemandIndemnity <= 0.0 || pinfo.DemandTribute <= 0.0 {
		t.Fatalf("expected dominating peace eval with indemnity & tribute, got %+v", pinfo)
	}

	okWin, msgWin := DiplomacyAction(wWin, "ardasha", "peace_demand", NewRNG(2))
	if !okWin {
		t.Fatalf("peace_demand failed: %s", msgWin)
	}
	if wWin.AtWar("orestia", "ardasha") {
		t.Fatalf("war should be ended after victor's peace")
	}
	if wWin.TruceYears("orestia", "ardasha") != 4 {
		t.Fatalf("expected 4-year truce, got %d", wWin.TruceYears("orestia", "ardasha"))
	}
	if !(wWin.Nations["orestia"].Treasury > 100.0) {
		t.Fatalf("expected player treasury to increase from indemnity, got %.1f", wWin.Nations["orestia"].Treasury)
	}
	trib, hasTrib := wWin.Tributes["ardasha"]
	if !hasTrib || trib.Overlord != "orestia" || trib.Amount <= 0.0 {
		t.Fatalf("expected annual tribute from Ardasha to Orestia, got %+v (exists=%v)", trib, hasTrib)
	}
	if wWin.GetMilitaryPrisoners("orestia", "ardasha") != 0 {
		t.Fatalf("prisoners should be returned on victor's peace")
	}
	if !strings.Contains(msgWin, "VICTOR'S PEACE IMPOSED!") {
		t.Fatalf("expected VICTOR'S PEACE IMPOSED! in message, got %q", msgWin)
	}
}

func TestRansomCaptivesForCoinFullAndPartial(t *testing.T) {
	// 1. Full ransom when target can afford it
	w := mustNewWorld(t, "orestia", "macedonian", 42, 50)
	w.AddMilitaryPrisoners("orestia", "ardasha", 1000)
	w.AddCivilianCaptives("orestia", "ardasha", 2.0)
	w.Nations["orestia"].Treasury = 100.0
	w.Nations["ardasha"].Treasury = 300.0
	ardTroopsBefore := w.Nations["ardasha"].StandingTroops

	ev := EvaluatePrisonerExchange(w, "orestia", "ardasha", "ransom_to_them")
	if !ev.Possible || !ev.Accepted || ev.RansomCoin <= 0.0 {
		t.Fatalf("expected valid full ransom eval, got %+v", ev)
	}
	ok, msg := PrisonerExchangeAction(w, "ardasha", "ransom_to_them", NewRNG(1))
	if !ok {
		t.Fatalf("ransom_to_them failed: %s", msg)
	}
	if w.GetMilitaryPrisoners("orestia", "ardasha") != 0 || w.GetCivilianCaptives("orestia", "ardasha") != 0.0 {
		t.Fatalf("expected all captives released on full ransom")
	}
	if w.Nations["ardasha"].StandingTroops != ardTroopsBefore+1000 {
		t.Fatalf("expected 1000 soldiers returned to Ardasha, got %d -> %d", ardTroopsBefore, w.Nations["ardasha"].StandingTroops)
	}
	if RoundTo(w.Nations["orestia"].Treasury-100.0, 1) != ev.RansomCoin {
		t.Fatalf("expected player to receive %.1f coin, got %.1f", ev.RansomCoin, w.Nations["orestia"].Treasury-100.0)
	}
	if !strings.Contains(msg, "CAPTIVES RANSOMED!") {
		t.Fatalf("expected CAPTIVES RANSOMED! in message, got %q", msg)
	}

	// 2. Partial proportional ransom when target treasury is smaller than full value (80 coin)
	w2 := mustNewWorld(t, "orestia", "macedonian", 43, 50)
	w2.AddMilitaryPrisoners("orestia", "ardasha", 1000)
	w2.Nations["orestia"].Treasury = 50.0
	w2.Nations["ardasha"].Treasury = 30.0 // affordable = 21 coin < 80 full value

	ev2 := EvaluatePrisonerExchange(w2, "orestia", "ardasha", "ransom_to_them")
	if !ev2.Possible || !ev2.Accepted || ev2.RansomCoin > 30.0 || ev2.MilToTarget >= 1000 || ev2.MilToTarget <= 0 {
		t.Fatalf("expected partial proportional ransom, got %+v", ev2)
	}
	ok2, msg2 := PrisonerExchangeAction(w2, "ardasha", "ransom_to_them", NewRNG(2))
	if !ok2 {
		t.Fatalf("partial ransom failed: %s", msg2)
	}
	if w2.Nations["ardasha"].Treasury < 0.0 {
		t.Fatalf("target treasury went negative: %.2f", w2.Nations["ardasha"].Treasury)
	}
	if w2.GetMilitaryPrisoners("orestia", "ardasha") <= 0 {
		t.Fatalf("partial ransom should leave remaining captives held")
	}
}

func TestCleanRulerName(t *testing.T) {
	for in, want := range map[string]string{
		"Emperor Alex":             "Emperor Alex",
		"  Queen \t of\nCats ":     "Queen of Cats",
		"Zoë Ὀδυσσεύς 王":           "Zoë Ὀδυσσεύς 王",
		"a\x00b\u202Ec\xff":        "abc",
		"":                         "",
		strings.Repeat("é", 60):    strings.Repeat("é", 40),
		strings.Repeat("abc ", 20): strings.TrimSpace(strings.Repeat("abc ", 10)),
	} {
		if got := CleanRulerName(in); got != want {
			t.Errorf("%q became %q, want %q", in, got, want)
		}
	}
}
