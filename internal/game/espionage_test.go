package game

import (
	"strings"
	"testing"
)

func TestWartimeMakesSabotageHarderAndRiskier(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "", 11, 50)
	peaceOdds := EstimateCovertOdds(world, "thalassos", "qart_melqart", "sabotage_fleet")

	world.Wars = append(world.Wars, MakePair("thalassos", "qart_melqart"))
	warOdds := EstimateCovertOdds(world, "thalassos", "qart_melqart", "sabotage_fleet")

	if !(warOdds.SuccessChance < peaceOdds.SuccessChance-0.10) {
		t.Fatalf("expected wartime success drop: peace=%.2f war=%.2f", peaceOdds.SuccessChance, warOdds.SuccessChance)
	}
	if !(warOdds.DetectOnSuccess > peaceOdds.DetectOnSuccess) {
		t.Fatalf("expected wartime detect increase: peace=%.2f war=%.2f", peaceOdds.DetectOnSuccess, warOdds.DetectOnSuccess)
	}
}

func TestSabotageFortsFleetBarracksInfraAndUnrest(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "", 12, 50)
	p := world.Nations["thalassos"]
	tgt := world.Nations["qart_melqart"]
	p.Treasury = 1000.0

	// 1. Sabotage Fortifications
	fortsBefore := tgt.Fortifications
	ok, msg := RunCovertOperation(world, "qart_melqart", "sabotage_forts", NewFixedRNG(0.01, 0.99), "")
	if !ok || !strings.Contains(strings.ToLower(msg), "undetected") {
		t.Fatalf("expected undetected success, got ok=%v msg=%q", ok, msg)
	}
	if !(tgt.Fortifications < fortsBefore-9.0) {
		t.Fatalf("expected fortifications drop >9: %.1f -> %.1f", fortsBefore, tgt.Fortifications)
	}

	// 1/target/year limit
	okDup, msgDup := RunCovertOperation(world, "qart_melqart", "sabotage_fleet", NewFixedRNG(0.01, 0.99), "")
	if okDup || !strings.Contains(strings.ToLower(msgDup), "already") {
		t.Fatalf("expected duplicate covert op to be blocked, got ok=%v msg=%q", okDup, msgDup)
	}

	// 2. Fleet
	world.TurnActionsUsed = nil
	fleetBefore := tgt.Fleet
	ok, _ = RunCovertOperation(world, "qart_melqart", "sabotage_fleet", NewFixedRNG(0.01, 0.99), "")
	if !ok || !(tgt.Fleet < fleetBefore) {
		t.Fatalf("expected fleet sabotage success: %d -> %d", fleetBefore, tgt.Fleet)
	}

	// 3. Barracks
	world.TurnActionsUsed = nil
	trainBefore, troopsBefore, grainBefore := tgt.ArmyTraining, tgt.StandingTroops, tgt.GrainStores
	ok, _ = RunCovertOperation(world, "qart_melqart", "sabotage_barracks", NewFixedRNG(0.01, 0.99), "")
	if !ok || !(tgt.ArmyTraining < trainBefore) || !(tgt.StandingTroops < troopsBefore) || !(tgt.GrainStores < grainBefore) {
		t.Fatalf("expected barracks sabotage effects")
	}

	// 4. Infrastructure
	world.TurnActionsUsed = nil
	capBefore, wasteBefore := tgt.Greer.Capital, tgt.Greer.Waste
	ok, _ = RunCovertOperation(world, "qart_melqart", "sabotage_infra", NewFixedRNG(0.01, 0.99), "")
	if !ok || !(tgt.Greer.Capital < capBefore) || !(tgt.Greer.Waste > wasteBefore) {
		t.Fatalf("expected infra sabotage to convert capital into waste")
	}

	// 5. Foment Unrest
	world.TurnActionsUsed = nil
	stabBefore, slaveBefore := tgt.Stability, tgt.SlaveUnrest
	ok, _ = RunCovertOperation(world, "qart_melqart", "foment_unrest", NewFixedRNG(0.01, 0.99), "")
	if !ok || !(tgt.Stability < stabBefore) || !(tgt.SlaveUnrest > slaveBefore) {
		t.Fatalf("expected foment_unrest to drop stability and raise slave unrest")
	}
}

func TestDiscoveryAndBlowbackAtPeace(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "", 13, 50)
	p := world.Nations["thalassos"]
	tgt := world.Nations["orestia"]
	p.Treasury = 500.0
	tTreasuryBefore := tgt.Treasury
	pStabBefore := p.Stability
	relBefore := world.Relations["thalassos"]["orestia"]

	ok, msg := RunCovertOperation(world, "orestia", "sabotage_infra", NewFixedRNG(0.99, 0.01), "")
	if ok {
		t.Fatalf("expected failed op, got ok=true msg=%q", msg)
	}
	if !strings.Contains(msg, "EXPOSED!") || !strings.Contains(msg, "BLOW-BACK") {
		t.Fatalf("expected EXPOSED! and BLOW-BACK in %q", msg)
	}
	if world.Relations["thalassos"]["orestia"] > relBefore-30 {
		t.Fatalf("expected sharp relation drop")
	}
	if world.HasTradePact("thalassos", "orestia") {
		t.Fatalf("exposed peacetime sabotage should cancel trade pact")
	}
	if !(tgt.Treasury > tTreasuryBefore) {
		t.Fatalf("target should seize part of bribe coin")
	}
	if !(p.Stability < pStabBefore) {
		t.Fatalf("domestic scandal should lower player stability")
	}
}

func TestUndermineAlliancePreventsAllyFromJoiningDefensiveWar(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "", 14, 50)
	world.Nations["thalassos"].Treasury = 500.0

	world.Alliances = append(world.Alliances, MakePair("orestia", "veldria"))
	world.SetRelation("orestia", "veldria", 45)

	ok, msg := RunCovertOperation(world, "orestia", "undermine_alliance", NewFixedRNG(0.01, 0.99), "veldria")
	if !ok || !strings.Contains(msg, "ALLIANCE") {
		t.Fatalf("expected undermine_alliance success, got ok=%v msg=%q", ok, msg)
	}
	if world.Relations["orestia"]["veldria"] >= 45 {
		t.Fatalf("expected mutual relations drop")
	}
	if world.AllianceStrain("orestia", "veldria") != 3 {
		t.Fatalf("expected alliance strain 3, got %d", world.AllianceStrain("orestia", "veldria"))
	}

	okWar, warMsg := DiplomacyAction(world, "orestia", "declare_war", NewRNG(1))
	if !okWar {
		t.Fatalf("declare_war failed: %s", warMsg)
	}
	if world.AtWar("thalassos", "veldria") {
		t.Fatalf("undermined ally must NOT join defensive war")
	}
	if world.IsAllied("orestia", "veldria") {
		t.Fatalf("undermined alliance should dissolve")
	}
	if strings.Contains(warMsg, "ALLIANCE UNDERMINED") && !strings.Contains(strings.ToLower(warMsg), "refused") {
		t.Fatalf("unexpected warMsg: %s", warMsg)
	}

	world.SetAllianceStrain("qart_melqart", "solyma", 2)
	SimulateYear(world, SimulateOptions{})
	if world.AllianceStrain("qart_melqart", "solyma") != 1 {
		t.Fatalf("expected alliance strain to tick down to 1, got %d", world.AllianceStrain("qart_melqart", "solyma"))
	}
}
