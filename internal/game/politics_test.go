package game

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRewardOfficerAndDismissPopularGeneral(t *testing.T) {
	w := mustNewWorld(t, "orestia", "roman", 42, 50)
	p := w.Nations["orestia"]
	p.Treasury = 200.0
	p.General.Loyalty = 50.0
	p.Deputy.Loyalty = 45.0
	prestigeBefore := p.Prestige

	ok, msg := RewardOfficer(p, w, "general")
	if !ok {
		t.Fatalf("RewardOfficer(general) failed: %s", msg)
	}
	if p.General.Loyalty != 66.0 || p.Treasury != 170.0 || p.Prestige <= prestigeBefore {
		t.Fatalf("unexpected state after general reward: loyalty=%.1f treas=%.1f prestige=%.1f",
			p.General.Loyalty, p.Treasury, p.Prestige)
	}
	// 1/yr limit per role
	if ok2, _ := RewardOfficer(p, w, "general"); ok2 {
		t.Fatalf("expected second general reward in same year to be refused")
	}

	okD, msgD := RewardOfficer(p, w, "deputy")
	if !okD {
		t.Fatalf("RewardOfficer(deputy) failed: %s", msgD)
	}
	if p.Deputy.Loyalty != 61.0 || p.Treasury != 140.0 {
		t.Fatalf("unexpected state after deputy reward: loyalty=%.1f treas=%.1f", p.Deputy.Loyalty, p.Treasury)
	}
	if okD2, _ := RewardOfficer(p, w, "deputy"); okD2 {
		t.Fatalf("expected second deputy reward in same year to be refused")
	}

	// Dismissing a popular low-loyalty general hurts stability
	p.General.BattlesWon = 4
	p.General.Loyalty = 40.0
	stabBefore := p.Stability
	okA, msgA := AppointNewGeneral(p, 0)
	if !okA {
		t.Fatalf("AppointNewGeneral failed: %s", msgA)
	}
	if !(p.Stability < stabBefore-3.0) || !strings.Contains(msgA, "grumbled") {
		t.Fatalf("expected dismissing popular low-loyalty general to hurt stability: %.1f->%.1f msg=%q", stabBefore, p.Stability, msgA)
	}
	if p.General.Loyalty != 75.0 || p.General.YearsInPost != 0 {
		t.Fatalf("expected fresh general loyalty 75 and years 0, got %.1f / %d", p.General.Loyalty, p.General.YearsInPost)
	}
}

func TestBattleGeneralLoyaltyMoralePostBattleShiftAndMortality(t *testing.T) {
	wHigh := mustNewWorld(t, "orestia", "roman", 42, 50)
	wLow := mustNewWorld(t, "orestia", "roman", 42, 50)
	wHigh.Nations["orestia"].General.Loyalty = 90.0
	wLow.Nations["orestia"].General.Loyalty = 25.0

	ev := BattleEvent{
		AttackerID:     "orestia",
		DefenderID:     "veldria",
		Terrain:        "plain",
		AttackerTroops: 3000,
		DefenderTroops: 3000,
		Weather:        "Normal",
	}
	// Check starting morale effect via an immediate round 1 capture in tactic chooser
	var highMorale, lowMorale float64
	ResolveBattle(wHigh, BattleEvent{
		AttackerID: "orestia", DefenderID: "veldria", Terrain: "plain",
		AttackerTroops: 3000, DefenderTroops: 3000, Weather: "Normal",
		IsPlayerInvolved: true, PlayerSide: "attacker", PlayerAlreadyPresent: false,
	}, NewRNG(77), false, nil, nil)
	_ = ev

	// Directly compare battle performance over multiple seeds with primary general commanding (no ruler)
	highWins, lowWins := 0, 0
	for s := int64(1); s <= 40; s++ {
		rH := ResolveBattle(wHigh, ev, NewRNG(s), false, nil, nil)
		rL := ResolveBattle(wLow, ev, NewRNG(s), false, nil, nil)
		if len(rH.RoundReports) > 0 && len(rL.RoundReports) > 0 && s == 1 {
			highMorale = rH.RoundReports[0].AttackerMoraleWas
			lowMorale = rL.RoundReports[0].AttackerMoraleWas
		}
		if rH.WinnerSide == "attacker" {
			highWins++
		}
		if rL.WinnerSide == "attacker" {
			lowWins++
		}
	}
	if !(highMorale >= lowMorale+6.5) {
		t.Fatalf("expected devoted general (>=82) vs disloyal (<38) to shift starting morale by ~7: high=%.1f low=%.1f", highMorale, lowMorale)
	}
	if highWins < lowWins {
		t.Fatalf("expected devoted general to perform at least as well as disloyal general: highWins=%d lowWins=%d", highWins, lowWins)
	}

	// Post-battle loyalty shift: career general with >=2 wins loses loyalty (-2), short-term gains (+1)
	wPost := mustNewWorld(t, "orestia", "roman", 42, 50)
	or := wPost.Nations["orestia"]
	ve := wPost.Nations["veldria"]
	or.ServiceTerm = "career"
	or.General.BattlesWon = 2
	or.General.Loyalty = 70.0
	applyPostBattleGeneralPolitics(or, ve, false, false, or.General.Name, ve.General.Name, false, NewRNG(1))
	if or.General.Loyalty != 68.0 {
		t.Fatalf("expected career victorious general loyalty 70 -> 68, got %.1f", or.General.Loyalty)
	}
	or.ServiceTerm = "short_term"
	applyPostBattleGeneralPolitics(or, ve, false, false, or.General.Name, ve.General.Name, false, NewRNG(1))
	if or.General.Loyalty != 69.0 {
		t.Fatalf("expected short_term victorious general loyalty 68 -> 69, got %.1f", or.General.Loyalty)
	}

	// Overwhelming defeat battlefield mortality replaces fallen general
	fallen := false
	for s := int64(1); s <= 200; s++ {
		origName := ve.General.Name
		notes := applyPostBattleGeneralPolitics(or, ve, false, false, or.General.Name, origName, true, NewRNG(s))
		if len(notes) > 0 && strings.Contains(notes[0], "GENERAL FALLEN") {
			if ve.General.Name == origName || ve.General.Name == "" || ve.General.YearsInPost != 0 {
				t.Fatalf("invalid replacement general after battlefield death: %+v", ve.General)
			}
			fallen = true
			break
		}
	}
	if !fallen {
		t.Fatalf("expected 5%% battlefield mortality to trigger within 200 trials")
	}
}

func TestCareerVeteranRetirementAndOfficerPolitics(t *testing.T) {
	// 1. Career veteran retirement priorities: silver -> virgin land -> crisis
	w := mustNewWorld(t, "kratos", "spartan", 42, 50)
	kr := w.Nations["kratos"]

	// Priority 1: silver donative
	kr.Treasury = 200.0
	kr.General.Loyalty = 70.0
	notes1 := handleCareerVeteranRetirement(kr, 500)
	if len(notes1) == 0 || !strings.Contains(notes1[0], "Veteran discharge bonus") || !(kr.Treasury < 200.0) || kr.General.Loyalty != 71.5 {
		t.Fatalf("expected silver veteran bonus, got notes=%v treas=%.1f loyalty=%.1f", notes1, kr.Treasury, kr.General.Loyalty)
	}

	// Priority 2: frontier land allotments
	kr.Treasury = 10.0
	kr.Greer.VirginLand = 30.0
	kr.EstateShare = 0.40
	notes2 := handleCareerVeteranRetirement(kr, 500)
	if len(notes2) == 0 || !strings.Contains(notes2[0], "Veteran land allotments") || !(kr.Greer.VirginLand < 30.0) {
		t.Fatalf("expected veteran land allotments, got notes=%v virgin=%.1f", notes2, kr.Greer.VirginLand)
	}

	// Priority 3: Gracchi-style crisis when silver is thin and estates hoard the land
	kr.Treasury = 10.0
	kr.Greer.VirginLand = 30.0
	kr.EstateShare = 0.65
	stabBefore := kr.Stability
	loyBefore := kr.General.Loyalty
	notes3 := handleCareerVeteranRetirement(kr, 500)
	if len(notes3) == 0 || !strings.Contains(notes3[0], "VETERAN LAND CRISIS") || kr.Stability != stabBefore-3.5 || kr.General.Loyalty != loyBefore-5.0 {
		t.Fatalf("expected veteran land crisis, got notes=%v stab=%.1f->%.1f loy=%.1f->%.1f",
			notes3, stabBefore, kr.Stability, loyBefore, kr.General.Loyalty)
	}

	// 2. General mutiny under RunAnnualPolitics
	mutinied := false
	for s := int64(1); s <= 40; s++ {
		wm := mustNewWorld(t, "orestia", "roman", 42, 50)
		n := wm.Nations["orestia"]
		n.Treasury = 150.0
		n.StandingTroops = 5000
		n.ReconcileTroopCohorts()
		n.General.Loyalty = 15.0
		oldGen := n.General.Name
		pNotes := RunAnnualPolitics(n, wm, NewRNG(s))
		if strings.Contains(strings.Join(pNotes, "\n"), "MILITARY MUTINY") {
			mutinied = true
			if n.General.Name == oldGen || n.General.Loyalty < 65.0 || n.StandingTroops >= 5000 {
				t.Fatalf("unexpected post-mutiny state: gen=%+v troops=%d", n.General, n.StandingTroops)
			}
			// Verify cohorts remain synced with StandingTroops
			sum := 0
			for _, tc := range n.TroopCohorts {
				sum += tc.Count
			}
			if sum != n.StandingTroops {
				t.Fatalf("mutiny broke cohort sum: sum=%d standing=%d", sum, n.StandingTroops)
			}
			break
		}
	}
	if !mutinied {
		t.Fatalf("expected general mutiny to trigger within 40 seeds when loyalty < 24")
	}

	// 3. Absent ruler deputy skimming & palace coup attempt
	couped := false
	skimmed := false
	for s := int64(1); s <= 60; s++ {
		wd := mustNewWorld(t, "ardasha", "persian", 42, 50)
		n := wd.Nations["ardasha"]
		n.RulerLocation = "C99"
		n.Treasury = 200.0
		n.Stability = 40.0
		n.Deputy.Personality = "Ambitious Oligarch"
		n.Deputy.Loyalty = 18.0
		oldDep := n.Deputy.Name
		pNotes := RunAnnualPolitics(n, wd, NewRNG(s))
		joined := strings.Join(pNotes, "\n")
		if strings.Contains(joined, "PALACE COUP ATTEMPT") {
			couped = true
			if n.Deputy.Name == oldDep || n.Deputy.Loyalty < 60.0 {
				t.Fatalf("expected new deputy after coup, got %+v", n.Deputy)
			}
		} else if strings.Contains(joined, "CAPITAL INTRIGUE") {
			skimmed = true
		}
	}
	if !couped || !skimmed {
		t.Fatalf("expected both skimming (%v) and palace coup (%v) for disloyal deputy in ruler absence", skimmed, couped)
	}

	// 4. Natural officer aging & succession
	genRetired, depRetired := false, false
	for s := int64(1); s <= 120; s++ {
		wa := mustNewWorld(t, "orestia", "roman", 42, 50)
		n := wa.Nations["orestia"]
		n.General.YearsInPost = 26
		n.Deputy.YearsInPost = 28
		oldGen, oldDep := n.General.Name, n.Deputy.Name
		notesA := RunAnnualPolitics(n, wa, NewRNG(s))
		if n.General.Name != oldGen {
			genRetired = true
			if n.General.YearsInPost != 0 || n.General.Loyalty != 75.0 {
				t.Fatalf("aged general succession left bad officer: %+v", n.General)
			}
			if !strings.Contains(strings.Join(notesA, "\n"), "OFFICER SUCCESSION") {
				t.Fatalf("expected player aging succession note, got %v", notesA)
			}
		}
		if n.Deputy.Name != oldDep {
			depRetired = true
			if n.Deputy.YearsInPost != 0 || n.Deputy.Loyalty != 75.0 {
				t.Fatalf("aged deputy succession left bad officer: %+v", n.Deputy)
			}
		}
		if genRetired && depRetired {
			break
		}
	}
	if !genRetired || !depRetired {
		t.Fatalf("expected both general (%v) and deputy (%v) aging succession to occur", genRetired, depRetired)
	}
}

func TestPrestigeDiplomaticBiteAndTributaryDefiance(t *testing.T) {
	// 1. Prestige centered at 60.0 in DiplomacyAction (alliance & trade) and EvaluateTransitPermission
	wBase := mustNewWorld(t, "orestia", "roman", 42, 50)
	wBase.Nations["orestia"].Prestige = 60.0
	wBase.SetRelation("orestia", "veldria", 34)
	if ok, _ := DiplomacyAction(wBase, "veldria", "alliance", NewRNG(1)); ok {
		t.Fatalf("at Prestige 60, rel 34 should not reach alliance threshold 35")
	}
	wBase.SetRelation("orestia", "veldria", 35)
	if ok, msg := DiplomacyAction(wBase, "veldria", "alliance", NewRNG(1)); !ok {
		t.Fatalf("at Prestige 60, rel 35 should succeed for alliance: %s", msg)
	}

	// High prestige (85 -> +4 shift) lowers alliance threshold to 31
	wHigh := mustNewWorld(t, "orestia", "roman", 42, 50)
	wHigh.Nations["orestia"].Prestige = 85.0
	wHigh.SetRelation("orestia", "veldria", 31)
	if ok, msg := DiplomacyAction(wHigh, "veldria", "alliance", NewRNG(1)); !ok {
		t.Fatalf("expected Prestige 85 to allow alliance at rel 31: %s", msg)
	}

	// Low prestige (25 -> -6 shift) blocks alliance at rel 38
	wLow := mustNewWorld(t, "orestia", "roman", 42, 50)
	wLow.Nations["orestia"].Prestige = 25.0
	wLow.SetRelation("orestia", "veldria", 38)
	if ok, _ := DiplomacyAction(wLow, "veldria", "alliance", NewRNG(1)); ok {
		t.Fatalf("expected Prestige 25 to block alliance at rel 38")
	}

	// EvaluateTransitPermission shifts with attacker Prestige
	wTrHi := mustNewWorld(t, "orestia", "roman", 42, 50)
	wTrLo := mustNewWorld(t, "orestia", "roman", 42, 50)
	wTrHi.SetRelation("veldria", "orestia", 10)
	wTrHi.SetRelation("veldria", "ardasha", 6)
	wTrLo.SetRelation("veldria", "orestia", 10)
	wTrLo.SetRelation("veldria", "ardasha", 6)
	wTrHi.Nations["orestia"].Prestige = 90.0
	wTrLo.Nations["orestia"].Prestige = 15.0
	okHi, _ := EvaluateTransitPermission(wTrHi, "orestia", "ardasha", "veldria")
	okLo, _ := EvaluateTransitPermission(wTrLo, "orestia", "ardasha", "veldria")
	if !okHi || okLo {
		t.Fatalf("expected Prestige to sway transit permission: high=%v low=%v", okHi, okLo)
	}

	// 2. Tributary defiance against weakened player overlord -> EnvoyProposal (accept vs refuse)
	acceptedDefiance := false
	refusedDefiance := false
	for s := int64(1); s <= 40 && (!acceptedDefiance || !refusedDefiance); s++ {
		wA := mustNewWorld(t, "orestia", "roman", 42, 50)
		wA.Nations["orestia"].Greer.CollapseStage = 3
		wA.Nations["orestia"].Prestige = 35.0
		wA.Tributes["kratos"] = Tribute{Overlord: "orestia", Amount: 35.0}
		gotPrompt := false
		prestigeBefore := wA.Nations["orestia"].Prestige
		RunAIDiplomacyAndCampaigns(wA, NewRNG(s), nil, func(pr EnvoyProposal) bool {
			if pr.Kind == "tribute" && pr.FromID == "kratos" {
				gotPrompt = true
				return true // let tribute lapse
			}
			return true
		})
		if gotPrompt {
			acceptedDefiance = true
			if _, still := wA.Tributes["kratos"]; still {
				t.Fatalf("expected tribute to be deleted after defiance")
			}
			if wA.AtWar("orestia", "kratos") {
				t.Fatalf("letting tribute lapse should not start war")
			}
			if !(wA.Nations["orestia"].Prestige < prestigeBefore-5.0) {
				t.Fatalf("letting tribute lapse should cost -6 Prestige: %.1f->%.1f", prestigeBefore, wA.Nations["orestia"].Prestige)
			}
		}

		wR := mustNewWorld(t, "orestia", "roman", 42, 50)
		wR.Nations["orestia"].Greer.CollapseStage = 3
		wR.Nations["orestia"].Prestige = 35.0
		wR.Tributes["kratos"] = Tribute{Overlord: "orestia", Amount: 35.0}
		gotPromptR := false
		RunAIDiplomacyAndCampaigns(wR, NewRNG(s), nil, func(pr EnvoyProposal) bool {
			if pr.Kind == "tribute" && pr.FromID == "kratos" {
				gotPromptR = true
				return false // enforce tribute by war
			}
			return true
		})
		if gotPromptR {
			refusedDefiance = true
			if _, still := wR.Tributes["kratos"]; still {
				t.Fatalf("expected tribute to be deleted when enforcing by war")
			}
			if !wR.AtWar("orestia", "kratos") {
				t.Fatalf("refusing tributary defiance should spark immediate war")
			}
		}
	}
	if !acceptedDefiance || !refusedDefiance {
		t.Fatalf("expected tributary defiance envoy prompt for weakened player overlord: accept=%v refuse=%v",
			acceptedDefiance, refusedDefiance)
	}

	// 3. Tributary defiance against weakened AI overlord
	aiDefied := false
	for s := int64(1); s <= 40; s++ {
		wAI := mustNewWorld(t, "orestia", "roman", 42, 50)
		wAI.Nations["solyma"].Greer.CollapseStage = 3
		wAI.Nations["solyma"].Prestige = 30.0
		wAI.Tributes["kratos"] = Tribute{Overlord: "solyma", Amount: 30.0}
		notes := RunAIDiplomacyAndCampaigns(wAI, NewRNG(s), nil, nil)
		if _, still := wAI.Tributes["kratos"]; !still {
			joined := strings.Join(notes, "\n")
			if strings.Contains(joined, "TRIBUTARY DEFIANCE") || strings.Contains(joined, "withheld tribute") {
				aiDefied = true
				break
			}
		}
	}
	if !aiDefied {
		t.Fatalf("expected AI tributary to defy weakened AI overlord within 40 seeds")
	}

	// 4. Legacy save normalization preserves valid officer loyalty & non-negative tenure
	legacyPath := filepath.Join("..", "..", "saves", "orestia_yr22.json")
	lw, err := LoadWorld(legacyPath)
	if err != nil {
		t.Fatalf("failed loading legacy save %s: %v", legacyPath, err)
	}
	for nid, n := range lw.AllNations() {
		if n.General.Loyalty < 5.0 || n.General.Loyalty > 100.0 || n.General.YearsInPost < 0 {
			t.Fatalf("legacy save %s bad general officer: %+v", nid, n.General)
		}
		if n.Deputy.Loyalty < 5.0 || n.Deputy.Loyalty > 100.0 || n.Deputy.YearsInPost < 0 {
			t.Fatalf("legacy save %s bad deputy officer: %+v", nid, n.Deputy)
		}
	}
}
