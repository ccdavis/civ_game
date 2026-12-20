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
		n.UrbanFree = 30.0
		n.Tech.Philosophy = 0
		n.Tech.Focus = "mechanics"
		n.Policy.TechPatronage = "generous"
	}

	nFree.Smallholders = 80.0
	nFree.Slaves = 5.0
	nSlave.Smallholders = 25.0
	nSlave.Slaves = 60.0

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
	p := world.Nations["thalassos"]
	p.GrainStores = 2.0
	p.Treasury = 5.0
	p.Smallholders = 22.0
	p.UrbanFree = 80.0
	p.Slaves = 15.0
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
