package game

import (
	"strings"
	"testing"
)

func mustNewWorld(t *testing.T, playerID, doctrineID string, seed int64, maxYears int) *WorldState {
	t.Helper()
	w, err := CreateNewWorld(playerID, doctrineID, seed, maxYears)
	if err != nil {
		t.Fatalf("CreateNewWorld(%q, %q) failed: %v", playerID, doctrineID, err)
	}
	return w
}

func TestGreerMaintenanceAndDepletionCatabolicCollapse(t *testing.T) {
	world := mustNewWorld(t, "ardasha", "", 101, 50)
	n := world.Nations["ardasha"]
	n.Greer.Capital = 125.0
	n.Greer.SoilFertility = 38.0
	n.Greer.Forests = 35.0
	n.Greer.MineReserves = 25.0
	n.Policy.CapitalStance = "expand"

	rng := NewRNG(101)
	startCap := n.Greer.Capital
	var allNotes []string
	for range 4 {
		allNotes = append(allNotes, RunAnnualEconomy(n, world, rng, 0.95, "Normal")...)
	}

	if !(n.Greer.Capital < startCap) {
		t.Fatalf("overextended depleted empire should shed capital into waste: got %.2f >= %.2f", n.Greer.Capital, startCap)
	}
	if !(n.Greer.Waste > 0.0) {
		t.Fatalf("decayed capital should be recorded as Greer waste, got %.2f", n.Greer.Waste)
	}
	if n.Greer.CollapseStage < 3 {
		t.Fatalf("expected catabolic descent stage >= 3, got %d", n.Greer.CollapseStage)
	}
	foundSevere := false
	for _, note := range allNotes {
		if strings.Contains(note, "SEVERE DECLINE") {
			foundSevere = true
			break
		}
	}
	if !foundSevere {
		t.Fatalf("expected SEVERE DECLINE note, got %v", allNotes)
	}
}

func TestVoluntaryRetrenchmentLowersMaintenance(t *testing.T) {
	world := mustNewWorld(t, "solyma", "", 77, 50)
	n := world.Nations["solyma"]
	_, maintBefore := CalculateProductionAndMaintenance(n, world, 1.0, 0.0)
	n.Policy.CapitalStance = "retrench"
	n.Policy.LandPolicy = "fallow_restoration"
	soilBefore := n.Greer.SoilFertility

	rng := NewRNG(77)
	for range 3 {
		RunAnnualEconomy(n, world, rng, 1.05, "Normal")
	}

	_, maintAfter := CalculateProductionAndMaintenance(n, world, 1.0, 0.0)
	if !(maintAfter < maintBefore) {
		t.Fatalf("voluntary retrenchment should reduce maintenance: %.2f -> %.2f", maintBefore, maintAfter)
	}
	if !(n.Greer.SoilFertility > soilBefore) {
		t.Fatalf("fallow restoration should rebuild soil fertility: %.2f -> %.2f", soilBefore, n.Greer.SoilFertility)
	}
}

func TestSlaveEconomyDragsDownTechnologySpeed(t *testing.T) {
	wFree := mustNewWorld(t, "veldria", "", 55, 50)
	wSlave := mustNewWorld(t, "kratos", "", 55, 50)

	nFree := wFree.Nations["veldria"]
	nSlave := wSlave.Nations["kratos"]

	for _, n := range []*Nation{nFree, nSlave} {
		n.UrbanFree = 300.0
		n.Tech.Philosophy = 0
		n.Tech.Focus = "mechanics"
		n.Policy.TechPatronage = "generous"
	}

	nFree.Smallholders = 800.0
	nFree.Slaves = 50.0
	nSlave.Smallholders = 250.0
	nSlave.Slaves = 600.0

	RunAnnualEconomy(nFree, wFree, NewRNG(10), 1.0, "Normal")
	RunAnnualEconomy(nSlave, wSlave, NewRNG(10), 1.0, "Normal")

	if !(nFree.Tech.MechanicsProgress > nSlave.Tech.MechanicsProgress*1.25) {
		t.Fatalf("expected free society tech progress (%.2f) > 1.25x slave society (%.2f)",
			nFree.Tech.MechanicsProgress, nSlave.Tech.MechanicsProgress)
	}
}

func TestCoinDebasementRaisesCashButLowersPurity(t *testing.T) {
	world := mustNewWorld(t, "qart_melqart", "", 12, 50)
	n := world.Nations["qart_melqart"]
	purityBefore := n.CoinPurity
	n.Policy.CoinPolicy = "heavy_debase"
	notes := RunAnnualEconomy(n, world, NewRNG(12), 1.0, "Normal")

	if !(n.CoinPurity < purityBefore) {
		t.Fatalf("expected purity drop: %.2f -> %.2f", purityBefore, n.CoinPurity)
	}
	found := false
	for _, line := range notes {
		if strings.Contains(strings.ToLower(line), "debasement") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected debasement note, got %v", notes)
	}
}

func TestTributeDoesNotCauseNegativeDebasementAndClearsOnWarOrDeath(t *testing.T) {
	world := mustNewWorld(t, "kratos", "", 33, 50)
	n := world.Nations["kratos"]
	world.Tributes["kratos"] = Tribute{Overlord: "ardasha", Amount: 500.0}
	n.Policy.CoinPolicy = "mild_debase"
	notes := RunAnnualEconomy(n, world, NewRNG(33), 1.0, "Normal")

	var debaseNote string
	for _, line := range notes {
		if strings.Contains(strings.ToLower(line), "debasement") {
			debaseNote = line
			break
		}
	}
	if debaseNote == "" {
		t.Fatalf("expected debasement note")
	}
	parts := strings.Split(debaseNote, "raised ")
	if len(parts) < 2 || strings.HasPrefix(strings.Fields(parts[1])[0], "-") {
		t.Fatalf("tribute caused negative debasement in note: %s", debaseNote)
	}

	world.Nations["ardasha"].Alive = false
	RunAnnualEconomy(n, world, NewRNG(34), 1.0, "Normal")
	if _, ok := world.Tributes["kratos"]; ok {
		t.Fatalf("tribute should clear when overlord dies")
	}
}

func TestInitialGreerMetricsMatchLiveFormula(t *testing.T) {
	world := mustNewWorld(t, "solyma", "", 9, 50)
	for _, n := range world.AllNations() {
		prod, maint := CalculateProductionAndMaintenance(n, world, 1.0, 0.0)
		if n.Greer.LastProduction != prod {
			t.Fatalf("%s last_production %.2f != %.2f", n.ID, n.Greer.LastProduction, prod)
		}
		if n.Greer.LastMaintenance != maint {
			t.Fatalf("%s last_maintenance %.2f != %.2f", n.ID, n.Greer.LastMaintenance, maint)
		}
		if n.Greer.LastSurplus != RoundTo(prod-maint, 2) {
			t.Fatalf("%s last_surplus %.2f != %.2f", n.ID, n.Greer.LastSurplus, RoundTo(prod-maint, 2))
		}
	}
}

func TestGrainBreakdownBuyGrainAndAgriculturalInvestment(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "", 21, 50)
	p := world.Nations["thalassos"]
	p.GrainStores = 40.0
	p.Treasury = 200.0
	gbBefore := EstimateGrainBalance(p, world, 1.0, -1.0)
	if gbBefore.Harvest <= 0 || gbBefore.TradeInflow <= 0 {
		t.Fatalf("expected positive harvest and trade inflow, got %+v", gbBefore)
	}

	ok, msg := BuyGrain(p, world, 30.0)
	if !ok {
		t.Fatalf("BuyGrain failed: %s", msg)
	}
	if p.GrainStores != 70.0 {
		t.Fatalf("expected 70.0 grain stores, got %.2f", p.GrainStores)
	}
	if !(p.Treasury < 200.0) {
		t.Fatalf("expected treasury decrease, got %.2f", p.Treasury)
	}

	soilBefore := p.Greer.SoilFertility
	farmersBefore := p.Smallholders
	ok2, msg2 := InvestInAgriculture(p, nil)
	if !ok2 {
		t.Fatalf("InvestInAgriculture failed: %s", msg2)
	}
	if !(p.Greer.SoilFertility > soilBefore) {
		t.Fatalf("expected soil fertility increase")
	}
	if !(p.Smallholders > farmersBefore) {
		t.Fatalf("urban-heavy Thalassos should resettle urban families onto farms")
	}
	gbAfter := EstimateGrainBalance(p, world, 1.0, -1.0)
	if !(gbAfter.Harvest > gbBefore.Harvest) {
		t.Fatalf("expected harvest to increase: %.1f -> %.1f", gbBefore.Harvest, gbAfter.Harvest)
	}
}

func TestEmergencyGrainImportUsesCurrentYearTaxIncome(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "", 22, 50)
	// With one trade pact unable to cover the full drought shortfall, emergency merchant imports cover the rest from tax income
	world.TradePacts = []NationPair{MakePair("thalassos", "orestia")}
	p := world.Nations["thalassos"]
	p.GrainStores = 2.0
	p.Treasury = 5.0
	p.Smallholders = 220.0
	p.UrbanFree = 800.0
	p.Slaves = 150.0
	p.StandingTroops = 500
	notes := RunAnnualEconomy(p, world, NewRNG(22), 0.80, "Normal")

	imported, famine := false, false
	for _, line := range notes {
		if strings.Contains(line, "Merchants imported") {
			imported = true
		}
		if strings.Contains(line, "FAMINE!") {
			famine = true
		}
	}
	if !imported {
		t.Fatalf("should use this year's taxes to import emergency grain, notes=%v", notes)
	}
	if famine {
		t.Fatalf("solvent coastal nation should not starve when earning tax surplus, notes=%v", notes)
	}
}

func TestGreerBreakdownCivicFestivalAndPlagueCooldown(t *testing.T) {
	world := mustNewWorld(t, "ardasha", "", 44, 50)
	p := world.Nations["ardasha"]
	bd := EstimateGreerBreakdown(p, world, 1.0, -1.0)
	if bd.Production <= 0 || bd.Maintenance <= 0 || bd.MaintComplexity <= 0 {
		t.Fatalf("unexpected Ardasha Greer breakdown: %+v", bd)
	}

	p.Stability = 30.0
	ok, msg := HoldCivicFestival(p, world)
	if !ok {
		t.Fatalf("HoldCivicFestival failed: %s", msg)
	}
	if p.Stability != 38.0 {
		t.Fatalf("expected stability 38.0, got %.1f", p.Stability)
	}
	ok2, msg2 := HoldCivicFestival(p, world)
	if ok2 || !strings.Contains(strings.ToLower(msg2), "already") {
		t.Fatalf("second festival same year must be blocked, got ok=%v msg=%q", ok2, msg2)
	}

	for s := range 50 {
		p.PlagueCooldown = 3
		notes := RollRandomEvents(p, world, NewRNG(int64(s)))
		for _, line := range notes {
			if strings.Contains(line, "PLAGUE") {
				t.Fatalf("post-plague cooldown should prevent plague, got: %s", line)
			}
		}
	}
}

func TestForeignPronounsClimateContinuationPluralizeAndGranaryClamp(t *testing.T) {
	// 1. Foreign SEVERE DECLINE and MILITARY REFORM COMPLETE use nation's ShortName, not "your"/"Your"
	world := mustNewWorld(t, "orestia", "", 101, 50)
	ai := world.Nations["ardasha"]
	ai.Greer.Capital = 125.0
	ai.Greer.SoilFertility = 38.0
	ai.Greer.Forests = 35.0
	ai.Greer.MineReserves = 25.0
	ai.Policy.CapitalStance = "expand"
	targetDoc := "roman"
	ai.ReformTargetID = &targetDoc
	ai.ReformYearsLeft = 1

	rng := NewRNG(101)
	var aiNotes []string
	for range 4 {
		aiNotes = append(aiNotes, RunAnnualEconomy(ai, world, rng, 0.95, "Normal")...)
	}
	joinedAI := strings.Join(aiNotes, "\n")
	if !strings.Contains(joinedAI, "Ardasha's infrastructure") {
		t.Fatalf("expected foreign SEVERE DECLINE to name Ardasha's infrastructure, got:\n%s", joinedAI)
	}
	if strings.Contains(joinedAI, "your infrastructure") {
		t.Fatalf("foreign SEVERE DECLINE must not say 'your infrastructure':\n%s", joinedAI)
	}
	if !strings.Contains(joinedAI, "Ardasha's forces") {
		t.Fatalf("expected foreign MILITARY REFORM COMPLETE to name Ardasha's forces, got:\n%s", joinedAI)
	}
	if strings.Contains(joinedAI, "Your forces") {
		t.Fatalf("foreign MILITARY REFORM COMPLETE must not say 'Your forces':\n%s", joinedAI)
	}

	// Player still gets "Your forces"
	player := world.Nations["orestia"]
	pDoc := "macedonian"
	player.ReformTargetID = &pDoc
	player.ReformYearsLeft = 1
	pNotes := RunAnnualEconomy(player, world, NewRNG(7), 1.0, "Normal")
	if !strings.Contains(strings.Join(pNotes, "\n"), "Your forces") {
		t.Fatalf("player reform completion should say 'Your forces', got: %v", pNotes)
	}

	// 2. Climate continuation blurb when rolling the same phase vs new phase
	sawContinuation := false
	sawTransition := false
	for seed := int64(1); seed < 200 && (!sawContinuation || !sawTransition); seed++ {
		w := mustNewWorld(t, "orestia", "", seed, 50)
		w.ClimatePhase = "Arid Drift"
		w.ClimateYearsLeft = 1
		msg := AdvanceClimate(w, NewRNG(seed))
		if w.ClimatePhase == "Arid Drift" {
			if strings.Contains(msg, "settles over Kalyria!") {
				t.Fatalf("same climate phase should not re-announce 'settles over Kalyria!': %q", msg)
			}
			if strings.Contains(msg, "shows no sign of breaking") {
				sawContinuation = true
			}
		} else if msg != "" {
			sawTransition = true
		}
	}
	if !sawContinuation || !sawTransition {
		t.Fatalf("expected both climate continuation (%v) and transition (%v)", sawContinuation, sawTransition)
	}

	// 3. Singular/plural grammar helper & weather check
	if got := Pluralize(1, "ship", "ships"); got != "ship" {
		t.Fatalf("Pluralize(1) = %q, want ship", got)
	}
	if got := Pluralize(2, "ship", "ships"); got != "ships" {
		t.Fatalf("Pluralize(2) = %q, want ships", got)
	}

	// 4. Earthquake granary clamping: if an earthquake reduces GranaryCapacity below GrainStores, clamp it
	clampedSeen := false
	for seed := int64(1); seed < 500 && !clampedSeen; seed++ {
		w := mustNewWorld(t, "orestia", "", seed, 50)
		n := w.Nations["orestia"]
		n.GrainStores = n.GranaryCapacity()
		notes := RollRandomEvents(n, w, NewRNG(seed))
		for _, line := range notes {
			if strings.Contains(line, "EARTHQUAKE") {
				if n.GrainStores > n.GranaryCapacity()+0.001 {
					t.Fatalf("earthquake left GrainStores (%.1f) above GranaryCapacity (%.1f)", n.GrainStores, n.GranaryCapacity())
				}
				clampedSeen = true
				break
			}
		}
	}
	if !clampedSeen {
		t.Fatalf("did not trigger an earthquake in 500 seeds to verify granary clamping")
	}
}

// BenchmarkSimulate30Years uses Go's modern b.Loop() benchmark loop.
func BenchmarkSimulate30Years(b *testing.B) {
	for b.Loop() {
		w, err := CreateNewWorld("orestia", "roman", 2026, 40)
		if err != nil {
			b.Fatal(err)
		}
		for range 30 {
			if w.GameOver {
				break
			}
			SimulateYear(w, SimulateOptions{})
		}
	}
}

func TestCaptivesEnslaveVsPrisonerUpkeepForeignRestivenessAndManumissionDelay(t *testing.T) {
	// 1. Hold as prisoners -> pays upkeep, does not add to Slaves, cannot free until 2 years held
	w := mustNewWorld(t, "veldria", "", 42, 50)
	v := w.Nations["veldria"]
	v.Policy.CaptivePolicy = "hold_prisoners"
	slavesBefore := v.Slaves

	enslaved := w.CaptureMilitary("veldria", "orestia", 4000)
	if enslaved {
		t.Fatalf("expected hold_prisoners not to enslave")
	}
	if v.Slaves != slavesBefore {
		t.Fatalf("held prisoners must not increase Slaves: %.2f -> %.2f", slavesBefore, v.Slaves)
	}
	pCoin, pGrain := v.PrisonerUpkeep()
	if pCoin <= 0 || pGrain <= 0 {
		t.Fatalf("expected positive prisoner upkeep, got coin=%.2f grain=%.2f", pCoin, pGrain)
	}
	gb := EstimateGrainBalance(v, w, 1.0, 0.0)
	if gb.PrisonerNeed != RoundTo(pGrain, 1) {
		t.Fatalf("expected GrainBalance.PrisonerNeed=%.1f, got %.1f", pGrain, gb.PrisonerNeed)
	}

	// Cannot free prisoners immediately (0 years held)
	if ok, msg := FreeEligiblePrisonersAction(w, "veldria"); ok || !strings.Contains(msg, "cannot be immediately") {
		t.Fatalf("must block immediate prisoner conversion to citizens, got ok=%v msg=%q", ok, msg)
	}
	// Advance 1 year -> still only 1 year held, still blocked
	RunAnnualEconomy(v, w, NewRNG(1), 1.0, "Normal")
	if ok, _ := FreeEligiblePrisonersAction(w, "veldria"); ok {
		t.Fatalf("must block prisoner conversion after only 1 year")
	}
	// Advance 2nd year -> now 2 years held, freeing succeeds with stability drop & exact pop math
	RunAnnualEconomy(v, w, NewRNG(2), 1.0, "Normal")
	freeBefore := v.FreePopulation()
	stabBefore := v.Stability
	okFree, msgFree := FreeEligiblePrisonersAction(w, "veldria")
	if !okFree {
		t.Fatalf("expected prisoner release after 2 years to succeed, got: %s", msgFree)
	}
	if RoundTo(v.FreePopulation()-freeBefore, 2) != 4.0 {
		t.Fatalf("expected +4.0k free civilians from 4,000 freed prisoners, got +%.2fk", v.FreePopulation()-freeBefore)
	}
	if !(v.Stability < stabBefore) || v.AssimilationUnrest <= 0 {
		t.Fatalf("freeing captives must introduce civilian unhappiness: stab %.1f->%.1f assim=%.1f", stabBefore, v.Stability, v.AssimilationUnrest)
	}

	// 2. Enslaving captives -> swells Slaves, ends upkeep, sparks foreign restiveness, requires 3 years before manumission
	w2 := mustNewWorld(t, "veldria", "", 42, 50)
	v2 := w2.Nations["veldria"]
	v2.Policy.CaptivePolicy = "enslave"
	v2.Policy.SlaveryPolicy = "restrict_manumit"
	slaves2Before := v2.Slaves
	unrest2Before := v2.SlaveUnrest

	if !w2.CaptureMilitary("veldria", "orestia", 6000) {
		t.Fatalf("expected enslave policy to enslave captured soldiers")
	}
	if RoundTo(v2.Slaves-slaves2Before, 2) != 6.0 {
		t.Fatalf("expected +6.0k slaves from 6,000 captured soldiers, got %.2f -> %.2f", slaves2Before, v2.Slaves)
	}
	if !(v2.SlaveUnrest > unrest2Before) {
		t.Fatalf("enslaving foreign soldiers should spike slave unrest: %.1f -> %.1f", unrest2Before, v2.SlaveUnrest)
	}
	if c, g := v2.PrisonerUpkeep(); c != 0 || g != 0 {
		t.Fatalf("enslaved captives should not incur prisoner camp upkeep: %.2f/%.2f", c, g)
	}
	// Cannot manumit foreign slaves at 0, 1, or 2 years
	if ok, _ := ManumitForeignSlavesAction(w2, "veldria"); ok {
		t.Fatalf("must not manumit foreign slaves immediately")
	}
	RunAnnualEconomy(v2, w2, NewRNG(11), 1.0, "Normal") // yr 1
	RunAnnualEconomy(v2, w2, NewRNG(12), 1.0, "Normal") // yr 2
	if ok, _ := ManumitForeignSlavesAction(w2, "veldria"); ok {
		t.Fatalf("must not manumit foreign slaves after only 2 years")
	}
	// After year 3, foreign slaves become eligible (either auto-manumitted partially or via action)
	notes3 := RunAnnualEconomy(v2, w2, NewRNG(13), 1.0, "Normal") // ages to 3 at end of yr 3
	_ = notes3
	slavesPreMan := v2.Slaves
	freePreMan := v2.FreePopulation()
	stabPreMan := v2.Stability
	okMan, msgMan := ManumitForeignSlavesAction(w2, "veldria")
	if !okMan {
		t.Fatalf("expected manumission after 3 years to succeed, got: %s", msgMan)
	}
	freedDelta := slavesPreMan - v2.Slaves
	if RoundTo(v2.FreePopulation()-freePreMan, 2) != RoundTo(freedDelta, 2) || freedDelta <= 0 {
		t.Fatalf("manumission pop math mismatch: slaves -%.2fk vs free +%.2fk", freedDelta, v2.FreePopulation()-freePreMan)
	}
	if !(v2.Stability < stabPreMan) {
		t.Fatalf("manumitting foreign slaves should cause initial civilian unhappiness")
	}
}

func TestForeignSlaveRestivenessStaysNonZeroUnderRestrictManumit(t *testing.T) {
	w := mustNewWorld(t, "solyma", "", 91, 50)
	s := w.Nations["solyma"]
	s.Policy.SlaveryPolicy = "restrict_manumit"
	s.Policy.CaptivePolicy = "enslave"
	s.SlaveUnrest = 0.0

	if !w.CaptureMilitary("solyma", "ardasha", 3500) {
		t.Fatalf("expected enslave policy to enslave captured soldiers")
	}
	if !(s.SlaveUnrest >= 3.0) {
		t.Fatalf("enslaving 3,500 war captives in a rescaled realm should noticeably raise SlaveUnrest, got %.2f", s.SlaveUnrest)
	}
	notes := RunAnnualEconomy(s, w, NewRNG(91), 1.0, "Normal")
	if !(s.SlaveUnrest >= 2.0) {
		t.Fatalf("restive foreign war captives should keep SlaveUnrest above 0 under restrict_manumit, got %.2f", s.SlaveUnrest)
	}
	for _, note := range notes {
		if strings.Contains(note, "Foreign slave restiveness") && strings.Contains(note, "now 0/100") {
			t.Fatalf("foreign slave restiveness note must never report 0/100: %q", note)
		}
	}
}

func TestDemographicsBirthsDeathsRecruitmentFromCiviliansAndServiceMustering(t *testing.T) {
	w := mustNewWorld(t, "veldria", "frontier", 55, 50)
	v := w.Nations["veldria"]
	v.Treasury = 600.0
	v.GrainStores = 200.0

	// 1. Short-term recruitment starts cheaper than career and escalates as you ask for more
	stCost1, _ := v.QuoteRecruitCost(1000, "short_term")
	carCost1, _ := v.QuoteRecruitCost(1000, "career")
	if !(stCost1 < carCost1) {
		t.Fatalf("initial short-term troops (%.1f) must be cheaper than career troops (%.1f)", stCost1, carCost1)
	}

	freeBefore := v.FreePopulation()
	troopsBefore := v.StandingTroops
	ok1, msg1 := RecruitTroops(v, 1000)
	if !ok1 {
		t.Fatalf("first RecruitTroops failed: %s", msg1)
	}
	if RoundTo(freeBefore-v.FreePopulation(), 3) != 1.0 {
		t.Fatalf("recruiting 1,000 troops must deduct 1.0k civilians, got -%.3fk", freeBefore-v.FreePopulation())
	}
	if v.StandingTroops != troopsBefore+1000 {
		t.Fatalf("expected StandingTroops %d, got %d", troopsBefore+1000, v.StandingTroops)
	}

	// Second short-term recruitment in same year costs MORE than first
	stCost2, _ := v.QuoteRecruitCost(1000, "short_term")
	if !(stCost2 > stCost1*1.15) {
		t.Fatalf("short-term recruitment price must escalate as more are requested: %.1f -> %.1f", stCost1, stCost2)
	}

	// 2. Disbanding troops returns exact headcount back to civilians
	freeBeforeDisband := v.FreePopulation()
	okD, msgD := DisbandTroops(v, w, 1000)
	if !okD {
		t.Fatalf("DisbandTroops failed: %s", msgD)
	}
	if RoundTo(v.FreePopulation()-freeBeforeDisband, 3) != 1.0 {
		t.Fatalf("disbanding 1,000 troops must return 1.0k civilians, got +%.3fk", v.FreePopulation()-freeBeforeDisband)
	}

	// 3. End-of-year births, deaths, short-term mustering out (4yr), and career retirement (25yr)
	v.TroopCohorts = []TroopCohort{
		{Count: 1000, Term: "short_term", YearsServed: 3},
		{Count: 500, Term: "career", YearsServed: 24},
		{Count: 2000, Term: "career", YearsServed: 10},
	}
	v.StandingTroops = 3500
	notes := RunAnnualEconomy(v, w, NewRNG(77), 1.0, "Normal")
	if v.LastBirthsK <= 0 || v.LastDeathsK <= 0 {
		t.Fatalf("expected positive births and deaths, got births=%.2f deaths=%.2f", v.LastBirthsK, v.LastDeathsK)
	}
	if v.LastShortTermMustered <= 0 || v.LastCareerRetired <= 0 {
		t.Fatalf("expected both short-term mustering (%d) and career retirement (%d)", v.LastShortTermMustered, v.LastCareerRetired)
	}
	joined := strings.Join(notes, "\n")
	if !strings.Contains(joined, "short-term soldiers") || !strings.Contains(joined, "career veterans") {
		t.Fatalf("expected end-of-year mustering report for both short-term and career, got:\n%s", joined)
	}
}

func TestRoadsCanalsHarborsAndGranarySpoilage(t *testing.T) {
	// 1. Roads boost rural/mine coin, monetization, overland trade, and interception chance
	wLowRd := mustNewWorld(t, "orestia", "", 61, 50)
	wHighRd := mustNewWorld(t, "orestia", "", 61, 50)
	wLowRd.TradePacts = []NationPair{MakePair("orestia", "veldria")}
	wHighRd.TradePacts = []NationPair{MakePair("orestia", "veldria")}
	nLow, nHigh := wLowRd.Nations["orestia"], wHighRd.Nations["orestia"]
	nLow.Greer.Roads, nLow.Greer.Canals = 4.0, 26.0
	nHigh.Greer.Roads, nHigh.Greer.Canals = 26.0, 4.0 // same Capital, Aqueducts, Harbors
	nLow.Greer.Capital = 12 + nLow.Greer.Roads + nLow.Greer.Canals + nLow.Greer.Aqueducts + nLow.Greer.Harbors
	nHigh.Greer.Capital = 12 + nHigh.Greer.Roads + nHigh.Greer.Canals + nHigh.Greer.Aqueducts + nHigh.Greer.Harbors

	if !(EstimateArmyCoinBudget(nHigh, wHighRd) > EstimateArmyCoinBudget(nLow, wLowRd)) {
		t.Fatalf("paved roads should increase coin budget: high=%.2f vs low=%.2f",
			EstimateArmyCoinBudget(nHigh, wHighRd), EstimateArmyCoinBudget(nLow, wLowRd))
	}
	// When Orestia has low granaries and needs overland grain from surplus Veldria, paved roads carry more grain
	nLowDef, nHighDef := *nLow, *nHigh
	nLowDef.Smallholders, nHighDef.Smallholders = 250.0, 250.0
	nLowDef.GrainStores, nHighDef.GrainStores = 25.0, 25.0
	wLowRd.Nations["orestia"] = &nLowDef
	wHighRd.Nations["orestia"] = &nHighDef
	gbLowRd := EstimateGrainBalance(&nLowDef, wLowRd, 1.0, 0.0)
	gbHighRd := EstimateGrainBalance(&nHighDef, wHighRd, 1.0, 0.0)
	wLowRd.Nations["orestia"] = nLow
	wHighRd.Nations["orestia"] = nHigh
	if !(gbHighRd.TradePactsGrain > gbLowRd.TradePactsGrain) {
		t.Fatalf("paved roads should increase overland trade grain: high=%.2f vs low=%.2f",
			gbHighRd.TradePactsGrain, gbLowRd.TradePactsGrain)
	}
	RunAnnualEconomy(nLow, wLowRd, NewRNG(61), 1.0, "Normal")
	RunAnnualEconomy(nHigh, wHighRd, NewRNG(61), 1.0, "Normal")
	if !(nHigh.Monetization > nLow.Monetization) {
		t.Fatalf("paved roads should pull monetization higher: high=%.4f vs low=%.4f", nHigh.Monetization, nLow.Monetization)
	}

	// Roads interception bonus on plain
	wLowRd.Wars = append(wLowRd.Wars, MakePair("orestia", "ardasha"))
	wHighRd.Wars = append(wHighRd.Wars, MakePair("orestia", "ardasha"))
	wLowRd.Nations["ardasha"].Greer.Roads = 5.0
	wHighRd.Nations["ardasha"].Greer.Roads = 5.0
	c1 := &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "ardasha", Objective: "raid", Terrain: "plain"}
	c2 := &Campaign{ID: "C2", AttackerID: "ardasha", DefenderID: "orestia", Objective: "raid", Terrain: "plain"}
	chLow, _ := CampaignInterceptionChance(wLowRd, c1, c2)
	chHigh, _ := CampaignInterceptionChance(wHighRd, c1, c2)
	if !(chHigh > chLow) {
		t.Fatalf("well-paved roads should improve overland interception chance: %.3f vs %.3f", chHigh, chLow)
	}

	// 2. Canals boost grain harvest, cushion drought, and blunt Great Flood damage
	wNoCan := mustNewWorld(t, "orestia", "", 62, 50)
	wHiCan := mustNewWorld(t, "orestia", "", 62, 50)
	cLow, cHi := wNoCan.Nations["orestia"], wHiCan.Nations["orestia"]
	cLow.Greer.Canals, cLow.Greer.Roads = 2.0, 22.0
	cHi.Greer.Canals, cHi.Greer.Roads = 22.0, 2.0
	cLow.Greer.Capital = 12 + cLow.Greer.Roads + cLow.Greer.Canals + cLow.Greer.Aqueducts + cLow.Greer.Harbors
	cHi.Greer.Capital = 12 + cHi.Greer.Roads + cHi.Greer.Canals + cHi.Greer.Aqueducts + cHi.Greer.Harbors

	gbDroughtLow := EstimateGrainBalance(cLow, wNoCan, 0.68, 0.0)
	gbDroughtHi := EstimateGrainBalance(cHi, wHiCan, 0.68, 0.0)
	if !(gbDroughtHi.Harvest > gbDroughtLow.Harvest*1.25) {
		t.Fatalf("canals should strongly boost & cushion drought harvest: high=%.1f vs low=%.1f",
			gbDroughtHi.Harvest, gbDroughtLow.Harvest)
	}
	bdDroughtLow := EstimateGreerBreakdown(cLow, wNoCan, 0.68, 0.0)
	bdDroughtHi := EstimateGreerBreakdown(cHi, wHiCan, 0.68, 0.0)
	if !(bdDroughtHi.OutAgrarian > bdDroughtLow.OutAgrarian) {
		t.Fatalf("canals should cushion agrarian Greer output in drought: %.1f vs %.1f",
			bdDroughtHi.OutAgrarian, bdDroughtLow.OutAgrarian)
	}

	// Great Flood protection when Canals >= 14
	testedFlood := false
	for seed := int64(1); seed <= 600 && !testedFlood; seed++ {
		wf1 := mustNewWorld(t, "orestia", "", seed, 50)
		wf2 := mustNewWorld(t, "orestia", "", seed, 50)
		n1, n2 := wf1.Nations["orestia"], wf2.Nations["orestia"]
		n1.PlagueCooldown, n2.PlagueCooldown = 3, 3
		n1.GrainStores, n2.GrainStores = 100.0, 100.0
		n1.Greer.Canals = 6.0
		n2.Greer.Canals = 18.0
		n1.Greer.Capital = 12 + n1.Greer.Roads + n1.Greer.Canals + n1.Greer.Aqueducts + n1.Greer.Harbors
		n2.Greer.Capital = 12 + n2.Greer.Roads + n2.Greer.Canals + n2.Greer.Aqueducts + n2.Greer.Harbors
		notes1 := RollRandomEvents(n1, wf1, NewRNG(seed))
		notes2 := RollRandomEvents(n2, wf2, NewRNG(seed))
		if strings.Contains(strings.Join(notes1, "\n"), "GREAT FLOOD") {
			if !(n2.GrainStores > n1.GrainStores+10.0) {
				t.Fatalf("flood-dikes should spare stored grain in GREAT FLOOD: dikes=%.1f vs unprotected=%.1f", n2.GrainStores, n1.GrainStores)
			}
			if !strings.Contains(strings.Join(notes2, "\n"), "flood-dikes") {
				t.Fatalf("expected flood-dikes note when Canals>=14, got: %v", notes2)
			}
			testedFlood = true
		}
	}
	if !testedFlood {
		t.Fatalf("did not encounter GREAT FLOOD in 600 seeds")
	}

	// 3. Harbors expand granary capacity, lower GrainPrice, and cut overflow spoilage
	wLoH := mustNewWorld(t, "orestia", "", 63, 50)
	wHiH := mustNewWorld(t, "orestia", "", 63, 50)
	wLoH.TradePacts = nil
	wHiH.TradePacts = nil
	hLo, hHi := wLoH.Nations["orestia"], wHiH.Nations["orestia"]
	hLo.Greer.Harbors, hLo.Greer.Roads = 2.0, 22.0
	hHi.Greer.Harbors, hHi.Greer.Roads = 22.0, 2.0
	hLo.Greer.Capital = 12 + hLo.Greer.Roads + hLo.Greer.Canals + hLo.Greer.Aqueducts + hLo.Greer.Harbors
	hHi.Greer.Capital = 12 + hHi.Greer.Roads + hHi.Greer.Canals + hHi.Greer.Aqueducts + hHi.Greer.Harbors

	if !(hHi.GranaryCapacity() > hLo.GranaryCapacity()+80.0) {
		t.Fatalf("harbors should strongly expand GranaryCapacity: high=%.1f vs low=%.1f",
			hHi.GranaryCapacity(), hLo.GranaryCapacity())
	}
	if !(GrainPrice(hHi, wHiH) < GrainPrice(hLo, wLoH)) {
		t.Fatalf("harbors should lower GrainPrice: high=%.3f vs low=%.3f", GrainPrice(hHi, wHiH), GrainPrice(hLo, wLoH))
	}

	// Granary overflow spoilage without trade partners or harbors
	wSpoil := mustNewWorld(t, "kratos", "", 64, 50)
	wSpoil.TradePacts = nil
	k := wSpoil.Nations["kratos"]
	k.Greer.Harbors = 2.0
	k.Greer.Capital = 12 + k.Greer.Roads + k.Greer.Canals + k.Greer.Aqueducts + k.Greer.Harbors
	k.GrainStores = k.GranaryCapacity() + 80.0
	treasBefore := k.Treasury
	notesSpoil := RunAnnualEconomy(k, wSpoil, NewRNG(64), 1.0, "Normal")
	if !strings.Contains(strings.Join(notesSpoil, "\n"), "spoiled") {
		t.Fatalf("expected granary overflow spoilage warning for isolated realm, got: %v", notesSpoil)
	}
	// Compare cash earned with a realm that has 2 trade partners & strong harbors on identical overflow
	wExp := mustNewWorld(t, "kratos", "", 64, 50)
	wExp.TradePacts = []NationPair{MakePair("kratos", "orestia"), MakePair("kratos", "solyma")}
	kExp := wExp.Nations["kratos"]
	kExp.Greer.Harbors = 20.0
	kExp.Greer.Capital = 12 + kExp.Greer.Roads + kExp.Greer.Canals + kExp.Greer.Aqueducts + kExp.Greer.Harbors
	kExp.GrainStores = kExp.GranaryCapacity() + 80.0
	treasExpBefore := kExp.Treasury
	RunAnnualEconomy(kExp, wExp, NewRNG(64), 1.0, "Normal")
	if !((kExp.Treasury - treasExpBefore) > (k.Treasury - treasBefore)) {
		t.Fatalf("trade partners & harbors should export more overflow grain for coin than an isolated realm")
	}
}

func TestComplementaryTradePactsIndustriousnessAndLatifundiaDisplacement(t *testing.T) {
	// 1. Complementary trade pacts: Veldria (forests>=80, soil>=82, mines>=80)
	wNoTrade := mustNewWorld(t, "thalassos", "", 71, 50)
	wTimber := mustNewWorld(t, "thalassos", "", 71, 50)
	wNoTrade.TradePacts = nil
	wTimber.TradePacts = []NationPair{MakePair("thalassos", "veldria")}
	tNo, tTim := wNoTrade.Nations["thalassos"], wTimber.Nations["thalassos"]

	extraG, extraC, hasTim, hasOre := TradeEndowmentBonuses(tTim, wTimber)
	if extraG <= 0 || extraC <= 0 || !hasTim || !hasOre {
		t.Fatalf("expected Veldria trade pact to supply grain, coin, timber, and ore; got g=%.1f c=%.1f tim=%v ore=%v",
			extraG, extraC, hasTim, hasOre)
	}

	// Halved scarcity overhead in EstimateGreerBreakdown
	tNo.Greer.Forests, tTim.Greer.Forests = 18.0, 18.0
	tNo.Greer.MineReserves, tTim.Greer.MineReserves = 15.0, 15.0
	bdNo := EstimateGreerBreakdown(tNo, wNoTrade, 1.0, 0.0)
	bdTim := EstimateGreerBreakdown(tTim, wTimber, 1.0, 0.0)
	if !(bdTim.DepletionOverheadPct < bdNo.DepletionOverheadPct*0.65) {
		t.Fatalf("timber+ore trade partner should halve depletion overhead: %.1f%% vs %.1f%%",
			bdTim.DepletionOverheadPct, bdNo.DepletionOverheadPct)
	}

	// quoteRepairs avoids 1.5x scarceForests surcharge with timber partner
	_, coinNo, _ := quoteRepairs(tNo, wNoTrade)
	_, coinTim, _ := quoteRepairs(tTim, wTimber)
	if !(coinTim < coinNo) {
		t.Fatalf("timber trade partner should reduce scarce-forest repair cost: %.0f vs %.0f", coinTim, coinNo)
	}

	// BuildWarships uses 25% less domestic timber and allows building down to Forests >= 13
	tNo.Greer.Forests, tTim.Greer.Forests = 15.0, 15.0
	tNo.Treasury, tTim.Treasury = 200.0, 200.0
	if ok, _ := BuildWarships(tNo, 2, wNoTrade); ok {
		t.Fatalf("without timber partner, Forests=15 should block building warships")
	}
	if ok, msg := BuildWarships(tTim, 2, wTimber); !ok {
		t.Fatalf("with timber partner Veldria, Forests=15 should permit building 2 warships: %s", msg)
	}

	// 2. Industriousness trait lifts craft output and urban coin
	wIndLo := mustNewWorld(t, "orestia", "", 72, 50)
	wIndHi := mustNewWorld(t, "orestia", "", 72, 50)
	wIndLo.Nations["orestia"].Industriousness = 4
	wIndHi.Nations["orestia"].Industriousness = 9
	if !(EstimateGreerBreakdown(wIndHi.Nations["orestia"], wIndHi, 1.0, 0.0).OutCraft >
		EstimateGreerBreakdown(wIndLo.Nations["orestia"], wIndLo, 1.0, 0.0).OutCraft) {
		t.Fatalf("higher Industriousness should boost craft output")
	}
	if !(EstimateArmyCoinBudget(wIndHi.Nations["orestia"], wIndHi) >
		EstimateArmyCoinBudget(wIndLo.Nations["orestia"], wIndLo)) {
		t.Fatalf("higher Industriousness should boost urban coin revenue")
	}

	// 3. Latifundia displaces Smallholders into UrbanFree even under moderate taxes
	wSmall := mustNewWorld(t, "orestia", "", 73, 50)
	wLatif := mustNewWorld(t, "orestia", "", 73, 50)
	nSmall, nLatif := wSmall.Nations["orestia"], wLatif.Nations["orestia"]
	nSmall.Policy.TaxLevel, nLatif.Policy.TaxLevel = "moderate", "moderate"
	nSmall.Policy.LandPolicy = "balanced"
	nLatif.Policy.LandPolicy = "favor_estates"
	nLatif.Slaves = 1100.0 // SlaveRatio > 0.35
	nSmall.Slaves = 200.0
	for range 3 {
		RunAnnualEconomy(nSmall, wSmall, NewRNG(73), 1.0, "Normal")
		RunAnnualEconomy(nLatif, wLatif, NewRNG(73), 1.0, "Normal")
	}
	if !(nLatif.Smallholders < nSmall.Smallholders-4.0) {
		t.Fatalf("latifundia should displace smallholders: estates=%.2fk vs balanced=%.2fk",
			nLatif.Smallholders, nSmall.Smallholders)
	}
	if !(nLatif.UrbanFree > nSmall.UrbanFree+2.0) {
		t.Fatalf("displaced smallholders should swell urban free population: estates=%.2fk vs balanced=%.2fk",
			nLatif.UrbanFree, nSmall.UrbanFree)
	}
}

func TestDedicatedGranariesAndMarketGrainSalesWithPriceDepression(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 81, 50)
	p := w.Nations["orestia"]
	p.Treasury = 500.0
	p.GrainStores = 220.0

	// 1. Building dedicated granaries is separate from CommissionPublicWork and adds +60k storage
	capBefore := p.GranaryCapacity()
	maintBefore := EstimateGreerBreakdown(p, w, 1.0, 0.0).Maintenance
	okWork, msgWork := CommissionPublicWork(p, w, "roads")
	if !okWork {
		t.Fatalf("CommissionPublicWork failed: %s", msgWork)
	}
	capAfterWork := p.GranaryCapacity()
	okGran, msgGran := BuildGranaries(p, w)
	if !okGran {
		t.Fatalf("BuildGranaries must succeed even after CommissionPublicWork in same year: %s", msgGran)
	}
	if RoundTo(p.GranaryCapacity()-capAfterWork, 1) != GranaryStoragePerComplex {
		t.Fatalf("expected +%.0fk storage from BuildGranaries, got %.1f -> %.1f",
			GranaryStoragePerComplex, capAfterWork, p.GranaryCapacity())
	}
	if p.Granaries != 1 || !(p.GranaryCapacity() > capBefore) {
		t.Fatalf("expected Granaries=1 and higher capacity")
	}
	// Second granary build same year is blocked
	if ok2, _ := BuildGranaries(p, w); ok2 {
		t.Fatalf("second BuildGranaries in same year must be blocked")
	}
	// Dedicated granaries carry modest upkeep
	if !(EstimateGreerBreakdown(p, w, 1.0, 0.0).Maintenance > maintBefore) {
		t.Fatalf("dedicated granaries should add modest maintenance")
	}

	// 2. Selling grain unloads excess for coin, strictly below buy price (no arbitrage), and depresses price with volume
	buyPrice := GrainPrice(p, w)
	_, procFirst, avgFirst, _ := QuoteGrainSale(p, w, 40.0)
	if !(avgFirst > 0 && avgFirst < buyPrice) {
		t.Fatalf("sell price %.2f must be positive and strictly below buy price %.2f", avgFirst, buyPrice)
	}
	treasBefore := p.Treasury
	okSell1, msgSell1 := SellGrain(p, w, 40.0)
	if !okSell1 {
		t.Fatalf("first SellGrain failed: %s", msgSell1)
	}
	if RoundTo(p.Treasury-treasBefore, 1) != procFirst {
		t.Fatalf("treasury gain %.1f != quoted %.1f", p.Treasury-treasBefore, procFirst)
	}

	// Second sale of 40k fetches a LOWER average price because market is saturated
	_, procSecond, avgSecond, _ := QuoteGrainSale(p, w, 40.0)
	if !(avgSecond < avgFirst && procSecond < procFirst) {
		t.Fatalf("heavy grain sales must depress subsequent prices: first=%.2f/k (%.1f) vs second=%.2f/k (%.1f)",
			avgFirst, procFirst, avgSecond, procSecond)
	}

	// Path-independence check: selling 80k in one go yields the same coin as two 40k sales
	wOne := mustNewWorld(t, "orestia", "", 81, 50)
	pOne := wOne.Nations["orestia"]
	pOne.Treasury = 500.0
	pOne.GrainStores = 220.0
	CommissionPublicWork(pOne, wOne, "roads")
	BuildGranaries(pOne, wOne)
	_, procOne80, _, _ := QuoteGrainSale(pOne, wOne, 80.0)
	if diff := procOne80 - (procFirst + procSecond); diff < -0.25 || diff > 0.25 {
		t.Fatalf("splitting grain sales should not exploit prices: 80k=%.1f vs 40k+40k=%.1f", procOne80, procFirst+procSecond)
	}

	// Sales tracking resets at year end
	RunAnnualEconomy(p, w, NewRNG(81), 1.0, "Normal")
	if p.GrainSoldThisYear != 0 {
		t.Fatalf("GrainSoldThisYear should reset after annual economy, got %.1f", p.GrainSoldThisYear)
	}
}

func TestBilateralRelativeSurplusTradePactsAndEnvoyReports(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 82, 50)
	o := w.Nations["orestia"]
	ar := w.Nations["ardasha"]

	// 1. Orestia (huge surplus) <-> Thalassos (deficit): Orestia EXPORTS grain for extra coin; Thalassos IMPORTS grain for less coin
	flows := ComputeWorldTradeFlows(w, nil)
	oPair := flows["orestia"].Pairs["thalassos"]
	thPair := flows["thalassos"].Pairs["orestia"]
	if !(oPair.GrainFlow < -5.0 && oPair.GrainCoin > 5.0) {
		t.Fatalf("surplus Orestia should export grain to Thalassos for coin: %+v", oPair)
	}
	if RoundTo(oPair.GrainFlow+thPair.GrainFlow, 1) != 0 || RoundTo(oPair.GrainCoin+thPair.GrainCoin, 1) != 0 {
		t.Fatalf("bilateral grain and coin transfer must conserve: o=%+v th=%+v", oPair, thPair)
	}
	if !(thPair.NetCoin < thPair.MerchCoin) {
		t.Fatalf("grain-importing Thalassos should pay coin out of trade revenue: net=%.1f vs merch=%.1f", thPair.NetCoin, thPair.MerchCoin)
	}

	// 2. Two overflowing breadbaskets (Orestia + Ardasha both full) must NOT dump extra grain on each other
	o.GrainStores = o.GranaryCapacity()
	ar.GrainStores = ar.GranaryCapacity()
	w.TradePacts = append(w.TradePacts, MakePair("orestia", "ardasha"))
	flowsFull := ComputeWorldTradeFlows(w, nil)
	if got := flowsFull["orestia"].Pairs["ardasha"].GrainFlow; got != 0 {
		t.Fatalf("two overflowing breadbaskets should not dump grain on each other, got %.1f", got)
	}
	if !(flowsFull["orestia"].Pairs["ardasha"].MerchCoin > 15.0) {
		t.Fatalf("two full breadbaskets should still earn merchandise coin from trade pact")
	}

	// 3. Reversal: if Orestia's granaries run empty and harvest collapses while Ardasha has surplus, grain flows Ardasha -> Orestia
	o.GrainStores = 5.0
	o.Smallholders = 250.0
	flowsRev := ComputeWorldTradeFlows(w, nil)
	revPair := flowsRev["orestia"].Pairs["ardasha"]
	if !(revPair.GrainFlow > 10.0 && revPair.GrainCoin < -5.0) {
		t.Fatalf("hungry Orestia should receive grain from surplus Ardasha in exchange for coin: %+v", revPair)
	}

	// 4. Envoys report accurate trade direction and allow ending a trade pact
	trActive := EvaluateTradeWith(w, "orestia", "ardasha")
	if !trActive.Active || trActive.GrainFlow <= 0 || !strings.Contains(trActive.Summary, "grain") {
		t.Fatalf("unexpected active envoy trade report: %+v", trActive)
	}
	okEnd, msgEnd := DiplomacyAction(w, "ardasha", "cancel_trade", NewRNG(82))
	if !okEnd || w.HasTradePact("orestia", "ardasha") {
		t.Fatalf("cancel_trade failed: ok=%v msg=%q", okEnd, msgEnd)
	}
	// Prospective envoy report matches what would happen if signed again
	trProsp := EvaluateTradeWith(w, "orestia", "ardasha")
	if trProsp.Active || trProsp.GrainFlow <= 0 || !strings.Contains(trProsp.Summary, "Envoys report") {
		t.Fatalf("unexpected prospective envoy trade report: %+v", trProsp)
	}
}

func TestGrainSurplusDrivesPopulationGrowthAndLaterWorksStrain(t *testing.T) {
	wBoom := mustNewWorld(t, "orestia", "", 85, 50)
	wLean := mustNewWorld(t, "orestia", "", 85, 50)
	wBoom.TradePacts = nil
	wLean.TradePacts = nil

	nBoom := wBoom.Nations["orestia"]
	nLean := wLean.Nations["orestia"]
	nBoom.Policy.CapitalStance, nLean.Policy.CapitalStance = "maintain", "maintain"
	// Boom has full granaries and fertile soil; Lean is kept at tight, near-zero grain balance
	nBoom.GrainStores = nBoom.GranaryCapacity()
	nLean.GrainStores = 25.0
	nLean.Greer.SoilFertility = 48.0

	popStart := nBoom.TotalPopulation()
	needStart := EstimateGrainBalance(nBoom, wBoom, 1.0, 0.0).PopNeed
	strainStart := EstimateGreerBreakdown(nBoom, wBoom, 1.0, 0.0).MaintPopStrain

	for yr := 1; yr <= 18; yr++ {
		wBoom.Year, wLean.Year = yr, yr
		RunAnnualEconomy(nBoom, wBoom, NewRNG(int64(85+yr)), 1.0, "Normal")
		// Keep nLean at tight (non-famine, low-surplus) grain stores so we isolate surplus effect
		nLean.GrainStores = Clamp(nLean.GrainStores, 20.0, 45.0)
		RunAnnualEconomy(nLean, wLean, NewRNG(int64(85+yr)), 1.0, "Normal")
	}

	if !(nBoom.TotalPopulation() > nLean.TotalPopulation()*1.18) {
		t.Fatalf("sustained grain surplus should boost 18-yr population growth: boom=%.1fk vs lean=%.1fk",
			nBoom.TotalPopulation(), nLean.TotalPopulation())
	}
	if !(nBoom.TotalPopulation() > popStart*1.35) {
		t.Fatalf("expected strong 18-yr boom growth over start %.1fk, got %.1fk", popStart, nBoom.TotalPopulation())
	}
	needEnd := EstimateGrainBalance(nBoom, wBoom, 1.0, 0.0).PopNeed
	if !(needEnd > needStart*1.35) {
		t.Fatalf("growing population should consume substantially more grain: %.1f -> %.1f", needStart, needEnd)
	}
	strainEnd := EstimateGreerBreakdown(nBoom, wBoom, 1.0, 0.0).MaintPopStrain
	if !(strainEnd > strainStart+4.0) {
		t.Fatalf("growing population should put rising maintenance strain on public works: %.2f -> %.2f", strainStart, strainEnd)
	}
}

func TestTighterFoodEconomyAndUrbanCraftsRebalance(t *testing.T) {
	// 1. Maritime/urban realms (Thalassos, Qart-Melqart) have real domestic grain deficits while agrarian realms (Orestia, Veldria) have modest surpluses.
	w := mustNewWorld(t, "orestia", "", 94, 50)
	w.TradePacts = nil
	gbTh := EstimateGrainBalance(w.Nations["thalassos"], w, 1.0, 0.0)
	gbQm := EstimateGrainBalance(w.Nations["qart_melqart"], w, 1.0, 0.0)
	gbOr := EstimateGrainBalance(w.Nations["orestia"], w, 1.0, 0.0)
	if !(gbTh.Net < -15.0) {
		t.Fatalf("expected Thalassos to run a genuine domestic grain deficit, got %.1f", gbTh.Net)
	}
	if !(gbQm.Net < 5.0) {
		t.Fatalf("expected Qart-Melqart to have a tight/deficit domestic grain balance, got %.1f", gbQm.Net)
	}
	if !(gbOr.Net > 15.0 && gbOr.Net < 90.0) {
		t.Fatalf("expected Orestia to run a realistic modest grain surplus (15..90), got %.1f", gbOr.Net)
	}

	// 2. Chartering towns & workshops (urban_crafts) shifts rural labor into urban crafts, lifts coin, and trims grain glut.
	wBal := mustNewWorld(t, "orestia", "", 95, 50)
	wUrb := mustNewWorld(t, "orestia", "", 95, 50)
	wBal.TradePacts, wUrb.TradePacts = nil, nil
	nBal, nUrb := wBal.Nations["orestia"], wUrb.Nations["orestia"]
	nBal.Policy.LandPolicy = "balanced"
	nUrb.Policy.LandPolicy = "urban_crafts"
	nBal.Policy.CapitalStance, nUrb.Policy.CapitalStance = "maintain", "maintain"
	for yr := 1; yr <= 5; yr++ {
		RunAnnualEconomy(nBal, wBal, NewRNG(int64(95+yr)), 1.0, "Normal")
		RunAnnualEconomy(nUrb, wUrb, NewRNG(int64(95+yr)), 1.0, "Normal")
	}
	if !(nUrb.UrbanFree > nBal.UrbanFree+40.0) {
		t.Fatalf("urban_crafts should shift farmers into townsfolk: urban=%.1fk vs balanced=%.1fk", nUrb.UrbanFree, nBal.UrbanFree)
	}
	if !(nUrb.Treasury > nBal.Treasury+20.0) {
		t.Fatalf("urban_crafts should raise coin revenue: treas=%.1f vs balanced=%.1f", nUrb.Treasury, nBal.Treasury)
	}
	gbBal := EstimateGrainBalance(nBal, wBal, 1.0, 0.0)
	gbUrb := EstimateGrainBalance(nUrb, wUrb, 1.0, 0.0)
	if !(gbUrb.Net < gbBal.Net-5.0) {
		t.Fatalf("urban_crafts should absorb surplus grain production: urban net=%.1f vs balanced net=%.1f", gbUrb.Net, gbBal.Net)
	}
}
