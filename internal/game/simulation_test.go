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
	if world.Year != 31 {
		t.Fatalf("expected year 31, got %d", world.Year)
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
