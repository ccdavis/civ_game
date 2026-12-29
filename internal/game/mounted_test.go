package game

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMountedRecruitmentCapsUpkeepAndInvariants(t *testing.T) {
	w, err := CreateNewWorld("thalassos", "athenian", 101, 50)
	if err != nil {
		t.Fatal(err)
	}
	th := w.Nations["thalassos"]
	ar := w.Nations["ardasha"]
	or := w.Nations["orestia"]
	kr := w.Nations["kratos"]

	// Verify starting historical mounted wings
	if ar.FastCavalry != 1400 || ar.Chariots != 24 {
		t.Fatalf("ardasha starting mounted mismatch: cav=%d ch=%d", ar.FastCavalry, ar.Chariots)
	}
	if th.FastCavalry != 200 || th.Chariots != 0 {
		t.Fatalf("thalassos starting mounted mismatch: cav=%d ch=%d", th.FastCavalry, th.Chariots)
	}
	if kr.FastCavalry != 150 || kr.Chariots != 0 {
		t.Fatalf("kratos starting mounted mismatch: cav=%d ch=%d", kr.FastCavalry, kr.Chariots)
	}

	// Horse-trade partner bonus (+450 remount cap and island surcharge removed)
	w.TradePacts = nil
	baseCap := MaxFastCavalry(th, w)
	baseCost, _ := QuoteFastCavalryCost(th, w, 1000)
	w.TradePacts = append(w.TradePacts, MakePair("thalassos", "ardasha"))
	if !HasHorseTradePartner(th, w) {
		t.Fatalf("expected HasHorseTradePartner true with ardasha trade pact")
	}
	tradeCap := MaxFastCavalry(th, w)
	tradeCost, _ := QuoteFastCavalryCost(th, w, 1000)
	if tradeCap < baseCap+400 {
		t.Fatalf("expected horse-trade partner to raise MaxFastCavalry (~+450): base=%d trade=%d", baseCap, tradeCap)
	}
	if !(tradeCost < baseCost) {
		t.Fatalf("expected island remount surcharge removed with horse trade: base=%.1f trade=%.1f", baseCost, tradeCost)
	}

	// Mechanics Lv.1 requirement for non-chariot realms (Orestia starts with Mechanics 0)
	or.Treasury = 500
	or.GrainStores = 150
	if MaxChariots(or) != 0 {
		t.Fatalf("expected MaxChariots(orestia) == 0 before Mechanics Lv.1, got %d", MaxChariots(or))
	}
	if ok, msg := BuildChariots(or, w, 5); ok || !strings.Contains(msg, "Mechanics Lv.1") {
		t.Fatalf("expected BuildChariots to fail with Mechanics Lv.1 message, got ok=%v msg=%q", ok, msg)
	}
	or.Tech.Mechanics = 1
	if MaxChariots(or) <= 0 {
		t.Fatalf("expected MaxChariots(orestia) > 0 at Mechanics Lv.1")
	}
	if ok, msg := BuildChariots(or, w, 6); !ok {
		t.Fatalf("expected BuildChariots to succeed at Mechanics Lv.1: %s", msg)
	}
	if or.Chariots != 6 {
		t.Fatalf("expected 6 chariots, got %d", or.Chariots)
	}

	// Recruit & disband fast cavalry while preserving StandingTroops == sum(TroopCohorts)
	cohortsBefore := 0
	for _, tc := range or.TroopCohorts {
		cohortsBefore += tc.Count
	}
	standingBefore := or.StandingTroops
	gbBefore := EstimateGrainBalance(or, w, 1.0, 0.0)
	bdBefore := EstimateGreerBreakdown(or, w, 1.0, 0.0)
	coinBudgetBefore := EstimateArmyCoinBudget(or, w)

	if ok, msg := RecruitFastCavalry(or, w, 400); !ok {
		t.Fatalf("RecruitFastCavalry failed: %s", msg)
	}
	if or.StandingTroops != standingBefore {
		t.Fatalf("RecruitFastCavalry must not change StandingTroops: before=%d after=%d", standingBefore, or.StandingTroops)
	}
	cohortsAfter := 0
	for _, tc := range or.TroopCohorts {
		cohortsAfter += tc.Count
	}
	if cohortsAfter != cohortsBefore || cohortsAfter != or.StandingTroops {
		t.Fatalf("StandingTroops == sum(TroopCohorts) broken: standing=%d sum=%d", or.StandingTroops, cohortsAfter)
	}

	// Verify grain, coin, and Greer upkeep rose after recruiting 400 cavalry
	gbAfter := EstimateGrainBalance(or, w, 1.0, 0.0)
	bdAfter := EstimateGreerBreakdown(or, w, 1.0, 0.0)
	coinBudgetAfter := EstimateArmyCoinBudget(or, w)
	if gbAfter.ArmyNeed <= gbBefore.ArmyNeed+1.0 {
		t.Fatalf("expected mounted grain upkeep to raise ArmyNeed: before=%.2f after=%.2f", gbBefore.ArmyNeed, gbAfter.ArmyNeed)
	}
	if bdAfter.MaintMilitary <= bdBefore.MaintMilitary+0.2 {
		t.Fatalf("expected mounted Greer upkeep to raise MaintMilitary: before=%.2f after=%.2f", bdBefore.MaintMilitary, bdAfter.MaintMilitary)
	}
	if coinBudgetAfter >= coinBudgetBefore-4.0 {
		t.Fatalf("expected mounted coin upkeep to lower ArmyCoinBudget: before=%.2f after=%.2f", coinBudgetBefore, coinBudgetAfter)
	}

	if ok, msg := DisbandFastCavalry(or, w, 200); !ok {
		t.Fatalf("DisbandFastCavalry failed: %s", msg)
	}
	if ok, msg := DisbandChariots(or, w, 3); !ok {
		t.Fatalf("DisbandChariots failed: %s", msg)
	}

	// Verify legacy saves load cleanly without injecting new mounted units
	legacyPath := filepath.Join("..", "..", "saves", "orestia_yr22.json")
	legacyWorld, err := LoadWorld(legacyPath)
	if err != nil {
		t.Fatalf("failed loading legacy save %s: %v", legacyPath, err)
	}
	for nid, n := range legacyWorld.AllNations() {
		if n.FastCavalry != 0 || n.Chariots != 0 {
			t.Fatalf("legacy save %s should not inject mounted units into %s (cav=%d ch=%d)", legacyPath, nid, n.FastCavalry, n.Chariots)
		}
	}
}

func TestFastCavalryScreeningHarassmentPursuitAndWithdrawal(t *testing.T) {
	// 1. SurpriseAttack scout screen
	w, err := CreateNewWorld("orestia", "roman", 202, 50)
	if err != nil {
		t.Fatal(err)
	}
	evNoScout := BattleEvent{
		AttackerID:       "ardasha",
		DefenderID:       "orestia",
		Terrain:          "plain",
		AttackerTroops:   4000,
		DefenderTroops:   4000,
		DefenderCavalry:  0,
		IsSurpriseAttack: true,
	}
	evWithScout := evNoScout
	evWithScout.DefenderCavalry = 700

	var noScoutMorale, withScoutMorale, noScoutCoh, withScoutCoh float64
	evNoScout.IsPlayerInvolved = true
	evNoScout.PlayerSide = "defender"
	evNoScout.PlayerAlreadyPresent = true
	ResolveBattle(w, evNoScout, NewRNG(55), false, func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		if rnd == 1 {
			noScoutMorale = me.Morale
			noScoutCoh = me.Cohesion
		}
		return "orderly_withdraw"
	}, nil)

	evWithScout.IsPlayerInvolved = true
	evWithScout.PlayerSide = "defender"
	evWithScout.PlayerAlreadyPresent = true
	ResolveBattle(w, evWithScout, NewRNG(55), false, func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		if rnd == 1 {
			withScoutMorale = me.Morale
			withScoutCoh = me.Cohesion
		}
		return "orderly_withdraw"
	}, nil)

	if !(withScoutMorale > noScoutMorale+3.0 && withScoutCoh > noScoutCoh+7.0) {
		t.Fatalf("expected fast cavalry scout screen to blunt surprise shock: morale %.1f vs %.1f, coh %.1f vs %.1f",
			withScoutMorale, noScoutMorale, withScoutCoh, noScoutCoh)
	}

	// 2. Defender fast cavalry harassing enemy foraging supply level
	wSup, _ := CreateNewWorld("orestia", "roman", 203, 50)
	wSup.Wars = append(wSup.Wars, MakePair("orestia", "ardasha"))
	wSup.Nations["ardasha"].FastCavalry = 0
	cNoHarass := &Campaign{
		ID: "C1", AttackerID: "orestia", DefenderID: "ardasha",
		Objective: "conquer_border", TroopsCommitted: 4000, CavalryCommitted: 100,
		Terrain: "plain", SupplyLevel: 100.0, SupplyMode: "forage",
	}
	wSup.Campaigns = []*Campaign{cNoHarass}
	wSup.updateCampaignSupplies(NewRNG(1))
	supNoHarass := cNoHarass.SupplyLevel

	wSup2, _ := CreateNewWorld("orestia", "roman", 203, 50)
	wSup2.Wars = append(wSup2.Wars, MakePair("orestia", "ardasha"))
	wSup2.Nations["ardasha"].FastCavalry = 1400
	cHarass := &Campaign{
		ID: "C1", AttackerID: "orestia", DefenderID: "ardasha",
		Objective: "conquer_border", TroopsCommitted: 4000, CavalryCommitted: 100,
		Terrain: "plain", SupplyLevel: 100.0, SupplyMode: "forage",
	}
	wSup2.Campaigns = []*Campaign{cHarass}
	wSup2.updateCampaignSupplies(NewRNG(1))
	supHarass := cHarass.SupplyLevel

	if !(supHarass < supNoHarass-8.0) {
		t.Fatalf("expected defender fast cavalry to heavily harass foraging supply: noHarass=%.1f harass=%.1f", supNoHarass, supHarass)
	}

	// 3. Fast cavalry protects orderly_withdraw vs unopposed enemy cavalry harrying it
	wWith, _ := CreateNewWorld("orestia", "roman", 204, 50)
	screenedEv := BattleEvent{
		AttackerID: "orestia", DefenderID: "kratos", Terrain: "plain",
		AttackerTroops: 4000, DefenderTroops: 4000,
		AttackerCavalry: 1000, DefenderCavalry: 0,
		IsPlayerInvolved: true, PlayerSide: "attacker", PlayerAlreadyPresent: true,
	}
	harriedEv := screenedEv
	harriedEv.AttackerCavalry = 0
	harriedEv.DefenderCavalry = 1000

	screenedRes := ResolveBattle(wWith, screenedEv, NewRNG(77), false, func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		return "orderly_withdraw"
	}, nil)
	harriedRes := ResolveBattle(wWith, harriedEv, NewRNG(77), false, func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		return "orderly_withdraw"
	}, nil)
	if !(screenedRes.AttackerLosses < harriedRes.AttackerLosses) {
		t.Fatalf("expected cavalry-screened withdrawal to suffer fewer losses than harried withdrawal: screened=%d harried=%d",
			screenedRes.AttackerLosses, harriedRes.AttackerLosses)
	}

	// 4. Fast cavalry increases rout losses and captures
	wRout, _ := CreateNewWorld("ardasha", "persian", 205, 50)
	wRout.Nations["kratos"].StandingTroops = 1500
	wRout.Nations["kratos"].Stability = 30
	evSlowPursuit := BattleEvent{
		AttackerID: "kratos", DefenderID: "veldria", Terrain: "plain",
		AttackerTroops: 7000, DefenderTroops: 1400,
		AttackerCavalry: 0, DefenderCavalry: 0,
	}
	evFastPursuit := evSlowPursuit
	evFastPursuit.AttackerCavalry = 1400

	slowTotalLoss, slowTotalCap := 0, 0
	fastTotalLoss, fastTotalCap := 0, 0
	for s := range int64(12) {
		rSlow := ResolveBattle(wRout, evSlowPursuit, NewRNG(300+s), false, nil, nil)
		rFast := ResolveBattle(wRout, evFastPursuit, NewRNG(300+s), false, nil, nil)
		slowTotalLoss += rSlow.DefenderLosses
		slowTotalCap += rSlow.DefenderCaptured
		fastTotalLoss += rFast.DefenderLosses
		fastTotalCap += rFast.DefenderCaptured
	}
	if !(fastTotalLoss > slowTotalLoss && fastTotalCap > slowTotalCap) {
		t.Fatalf("expected superior fast cavalry to boost rout losses & captures: slow(loss=%d,cap=%d) vs fast(loss=%d,cap=%d)",
			slowTotalLoss, slowTotalCap, fastTotalLoss, fastTotalCap)
	}
}

func TestChariotShockMatchupsWeatherAndRomanLanes(t *testing.T) {
	w, err := CreateNewWorld("ardasha", "persian", 301, 50)
	if err != nil {
		t.Fatal(err)
	}

	// AllowedTacticsForSide gates chariot_shock strictly on chariots >= 5 and open ground
	noChSide := BattleSideState{Troops: 4000, RegularTroops: 4000, Chariots: 0, Terrain: "plain"}
	if len(AllowedTacticsForSide(noChSide)) != len(TacticOrder) {
		t.Fatalf("side with 0 chariots should only see standard TacticOrder")
	}
	passChSide := BattleSideState{Troops: 4000, RegularTroops: 4000, Chariots: 20, Terrain: "pass"}
	if len(AllowedTacticsForSide(passChSide)) != len(TacticOrder) {
		t.Fatalf("chariots in a mountain pass must not unlock chariot_shock")
	}
	plainChSide := BattleSideState{Troops: 4000, RegularTroops: 4000, Chariots: 20, Terrain: "plain"}
	if len(AllowedTacticsForSide(plainChSide)) != len(TacticOrder)+1 {
		t.Fatalf("chariots on open plain should unlock chariot_shock")
	}

	w.Nations["ardasha"].ArmyTraining = 85
	w.Nations["ardasha"].Stability = 90
	w.Nations["kratos"].General.Trait = "Aggressive"

	// Dry plains chariot_shock vs Spartan line shatters defender cohesion & wins cleanly
	// vs Heavy Floods mud (crippled) & hills (crippled)
	runRound1 := func(defenderID, terrain, weather string) (defLoss int, defCohAfter float64, chLosses int, narrative string) {
		ev := BattleEvent{
			AttackerID: "ardasha", DefenderID: defenderID,
			Terrain: terrain, Weather: weather,
			AttackerTroops: 5500, DefenderTroops: 4500,
			AttackerChariots: 30,
			IsPlayerInvolved: true, PlayerSide: "attacker", PlayerAlreadyPresent: true,
		}
		defCohAfter = 100.0
		res := ResolveBattle(w, ev, NewRNG(404), false, func(me, enemy BattleSideState, ter string, rnd int, prev []BattleRoundReport) string {
			if rnd == 1 {
				return "chariot_shock"
			}
			defCohAfter = enemy.Cohesion
			return "orderly_withdraw"
		}, nil)
		if len(res.RoundReports) > 0 {
			defLoss = res.RoundReports[0].DefenderCasualties
			narrative = res.RoundReports[0].Narrative
		}
		chLosses = res.AttackerChariotLosses
		return defLoss, defCohAfter, chLosses, narrative
	}

	dryPlainLoss, dryPlainCoh, dryChLost, _ := runRound1("kratos", "plain", "Normal")
	mudLoss, mudCoh, _, mudNarr := runRound1("kratos", "plain", "Heavy Floods")
	hillsLoss, hillsCoh, _, _ := runRound1("kratos", "hills", "Normal")
	romanLoss, romanCoh, _, romanNarr := runRound1("orestia", "plain", "Normal")

	if dryChLost <= 0 {
		t.Fatalf("expected chariot_shock charge to spend/wreck some chariots, got 0")
	}
	if !(dryPlainCoh < 82.0) {
		t.Fatalf("expected dry plains chariot_shock to heavily dent defender cohesion (<82), got %.1f", dryPlainCoh)
	}
	if !(dryPlainLoss > mudLoss && dryPlainCoh < mudCoh && strings.Contains(mudNarr, "mired in the mud")) {
		t.Fatalf("expected mud to cripple chariot_shock: dry(loss=%d,coh=%.1f) vs mud(loss=%d,coh=%.1f,narr=%q)",
			dryPlainLoss, dryPlainCoh, mudLoss, mudCoh, mudNarr)
	}
	if !(dryPlainLoss > hillsLoss && dryPlainCoh < hillsCoh) {
		t.Fatalf("expected hills to counter chariot_shock: dry(loss=%d,coh=%.1f) vs hills(loss=%d,coh=%.1f)",
			dryPlainLoss, dryPlainCoh, hillsLoss, hillsCoh)
	}
	if !(romanCoh > dryPlainCoh+8.0 && strings.Contains(romanNarr, "opened lanes")) {
		t.Fatalf("expected veteran Roman open lanes to resist chariot_shock better than Kratos: roman(loss=%d,coh=%.1f,narr=%q) vs kratos(loss=%d,coh=%.1f)",
			romanLoss, romanCoh, romanNarr, dryPlainLoss, dryPlainCoh)
	}

	// Verify skirmish_harass counters chariot_shock directly in TacticMatchups
	if TacticMatchups[tacticPair{"chariot_shock", "skirmish_harass"}] >= 0 || TacticMatchups[tacticPair{"skirmish_harass", "chariot_shock"}] <= 0 {
		t.Fatalf("expected skirmish_harass to counter chariot_shock in TacticMatchups")
	}
}

func TestCohesionFatigueAndMissileDepletionArc(t *testing.T) {
	w, err := CreateNewWorld("kratos", "spartan", 401, 50)
	if err != nil {
		t.Fatal(err)
	}
	w.Nations["kratos"].ArmyTraining = 85
	w.Nations["orestia"].ArmyTraining = 85

	// 1. Drought heat increases phalanx_push fatigue by +35%
	evNormal := BattleEvent{
		AttackerID: "kratos", DefenderID: "orestia", Terrain: "plain", Weather: "Normal",
		AttackerTroops: 5000, DefenderTroops: 5000,
		IsPlayerInvolved: true, PlayerSide: "attacker", PlayerAlreadyPresent: true,
	}
	evDrought := evNormal
	evDrought.Weather = "Severe Drought"

	var fatNormal, fatDrought float64
	ResolveBattle(w, evNormal, NewRNG(90), false, func(me, enemy BattleSideState, ter string, rnd int, prev []BattleRoundReport) string {
		if rnd == 2 {
			fatNormal = me.Fatigue
			return "orderly_withdraw"
		}
		return "phalanx_push"
	}, nil)
	ResolveBattle(w, evDrought, NewRNG(90), false, func(me, enemy BattleSideState, ter string, rnd int, prev []BattleRoundReport) string {
		if rnd == 2 {
			fatDrought = me.Fatigue
			return "orderly_withdraw"
		}
		return "phalanx_push"
	}, nil)
	if !(fatDrought > fatNormal+3.5) {
		t.Fatalf("expected Severe Drought heat to increase phalanx_push fatigue: normal=%.1f drought=%.1f", fatNormal, fatDrought)
	}

	// 2. Shield wall restores Cohesion and keeps Fatigue low vs skirmish/phalanx
	var cohAfterShield, fatAfterShield float64
	evShaken := evNormal
	evShaken.IsSurpriseAttack = true
	evShaken.PlayerSide = "defender"
	ResolveBattle(w, evShaken, NewRNG(91), false, func(me, enemy BattleSideState, ter string, rnd int, prev []BattleRoundReport) string {
		if rnd == 2 {
			cohAfterShield = me.Cohesion
			fatAfterShield = me.Fatigue
			return "orderly_withdraw"
		}
		return "shield_wall"
	}, nil)
	if !(cohAfterShield > 82.0 && fatAfterShield <= 5.0) {
		t.Fatalf("expected shield_wall to restore cohesion and keep fatigue low: coh=%.1f fat=%.1f", cohAfterShield, fatAfterShield)
	}

	// 3. Repeated skirmish_harass depletes missiles by Round 3+ and dents enemy cohesion
	var enemyCohR3 float64
	var sawAmmoNote bool
	resSkirm := ResolveBattle(w, evNormal, NewRNG(92), false, func(me, enemy BattleSideState, ter string, rnd int, prev []BattleRoundReport) string {
		if rnd == 3 {
			enemyCohR3 = enemy.Cohesion
		}
		return "skirmish_harass"
	}, nil)
	for _, r := range resSkirm.RoundReports {
		if strings.Contains(r.Narrative, "ran low on arrows and javelins") {
			sawAmmoNote = true
		}
	}
	if !(enemyCohR3 < 85.0) {
		t.Fatalf("expected skirmish_harass volleys to wear down enemy cohesion by Round 3, got %.1f", enemyCohR3)
	}
	if len(resSkirm.RoundReports) >= 3 && !sawAmmoNote {
		t.Fatalf("expected missile depletion narrative on Round 3+ of skirmish_harass")
	}

	// 4. Low enemy cohesion (<65) boosts flank_cavalry shock and makes general advise flank_cavalry
	meSide := BattleSideState{
		NationID: "ardasha", Name: "Ardasha", DoctrineID: "persian",
		Troops: 4000, InitialTroops: 4000, RegularTroops: 4000, FastCavalry: 1200,
		Morale: 75, Cohesion: 95, Training: 72, CommanderSkill: 8, CommanderTrait: "Tactician", CommanderName: "Artaphernes",
		Terrain: "plain", Weather: "Normal",
	}
	disorderedEnemy := BattleSideState{
		NationID: "kratos", Name: "Kratos", DoctrineID: "spartan",
		Troops: 4000, InitialTroops: 4000, RegularTroops: 4000,
		Morale: 70, Cohesion: 48, Training: 85, CommanderSkill: 8, CommanderTrait: "Inspirational", CommanderName: "Leonydas",
		Terrain: "plain", Weather: "Normal",
	}
	recTac, advice := AdviseBattleTactic(meSide, disorderedEnemy, "plain", 2, nil)
	if recTac != "flank_cavalry" || !strings.Contains(advice, "disordered") {
		t.Fatalf("expected general to advise flank_cavalry against disordered enemy (coh 48): got %q (%q)", recTac, advice)
	}
}
