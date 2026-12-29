package game

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

// A ruler who heeds the steward (let works go when the margin is thin, pay for repairs meanwhile) is
// spared the crises that a ruler who changes nothing goes through.
func TestHeedingTheStewardPreventsCrises(t *testing.T) {
	crises := map[bool]int{}
	for _, heeds := range []bool{false, true} {
		for _, id := range []string{"ardasha", "qart_melqart", "solyma", "kratos"} {
			for seed := int64(1); seed <= 12; seed++ {
				w := mustNewWorld(t, id, "", seed, 50)
				p := w.Nations[id]
				p.Policy.CapitalStance = "maintain"
				for w.Year <= 40 && !w.GameOver {
					p.StandingTroops = max(p.StandingTroops, 6000) // so that upkeep, not invasion, decides it
					p.InitTroopCohorts()
					if r := ReportOnWorks(w, p); heeds && r.Tone != "good" {
						p.Policy.CapitalStance = "retrench"
						PayForRepairs(p, w)
					} else if heeds && strings.Contains(r.State, "easily") {
						p.Policy.CapitalStance = "maintain"
					}
					SimulateYear(w, SimulateOptions{})
					if p.Greer.LastSurplus < 0 {
						crises[heeds]++
					}
				}
			}
		}
	}
	if crises[false] < 40 || crises[true]*5 > crises[false] {
		t.Fatalf("heeding the steward should prevent most crises: %d years of crisis without, %d with", crises[false], crises[true])
	}
}

// "Keep what we have" builds nothing new: it only mends what has fallen into ruin.
func TestKeepingWhatWeHaveBuildsNothing(t *testing.T) {
	g := GreerState{Capital: 60}
	if got := worksChange(g, "maintain", 40, 50); got != 0 {
		t.Fatalf("with no ruins to mend, nothing should be built: %.2f", got)
	}
	g.Waste = 0.3
	if got := worksChange(g, "maintain", 40, 50); got != 0.3 {
		t.Fatalf("it should mend the ruins and no more: %.2f", got)
	}
	if got := worksChange(g, "maintain", 1, 50); got != 0 {
		t.Fatalf("with a thin margin nothing is mended: %.2f", got)
	}
}

// Repairs ease one year's upkeep, once a year, and do not hide the lasting trouble.
func TestRepairsBuyAYearAndNoMore(t *testing.T) {
	w := mustNewWorld(t, "solyma", "", 5, 50)
	p := w.Nations["solyma"]
	p.Treasury, p.Stability = 1000, 35
	before := ReportOnWorks(w, p)
	if before.Tone != "bad" || len(before.Help) == 0 {
		t.Fatalf("the test needs a realm in trouble: %+v", before)
	}
	short := margin(p, w)
	if ok, msg := PayForRepairs(p, w); !ok {
		t.Fatal(msg)
	}
	if margin(p, w) <= short || p.Treasury >= 1000 {
		t.Fatal("repairs should cost coin and ease this year's upkeep")
	}
	after := ReportOnWorks(w, p)
	if after.Tone != "bad" || !strings.Contains(after.State, "this year only") || after.Stances["retrench"] != before.Stances["retrench"] {
		t.Fatalf("the steward should still warn of the lasting shortfall: %+v", after)
	}
	if ok, _ := PayForRepairs(p, w); ok {
		t.Fatal("repairs can be paid for once a year")
	}
	SimulateYear(w, SimulateOptions{})
	if p.RepairFund != 0 {
		t.Fatal("the money is spent by the year's end")
	}
	p.Treasury = 5
	if ok, _ := PayForRepairs(p, w); ok {
		t.Fatal("an empty treasury hires no one")
	}
}

// The steward's advice puts what really helps before what hardly does.
func TestAdviceIsRankedByWhatHelps(t *testing.T) {
	w := mustNewWorld(t, "ardasha", "", 5, 50)
	p := w.Nations["ardasha"]
	p.Stability = 30
	r := ReportOnWorks(w, p)
	if len(r.Help) != 3 || !strings.HasPrefix(r.Help[0].Text, "Letting some works go") {
		t.Fatalf("letting works go should head three remedies: %+v", r.Help)
	}
	for _, h := range r.Help {
		if strings.Contains(h.Text, "smaller army") {
			t.Fatalf("dismissing soldiers hardly helps, and should not crowd out what does: %+v", r.Help)
		}
	}
}

func TestSyncWorksInvariantLegacyDecodeAndTargetedFocus(t *testing.T) {
	// 1. Direct Capital mutation keeps 12 + Roads + Canals + Aqueducts + Harbors == Capital
	w := mustNewWorld(t, "orestia", "", 19, 50)
	p := w.Nations["orestia"]
	checkSum := func(label string, g GreerState) {
		t.Helper()
		total := RoundTo(12.0+g.Roads+g.Canals+g.Aqueducts+g.Harbors, 2)
		if math.Abs(total-g.Capital) > 0.02 {
			t.Fatalf("%s: 12 + sub-works (%.2f) != Capital (%.2f) [R=%.2f C=%.2f A=%.2f H=%.2f]",
				label, total, g.Capital, g.Roads, g.Canals, g.Aqueducts, g.Harbors)
		}
	}
	checkSum("initial orestia", p.Greer)

	p.Greer.Capital = 125.0
	p.Greer.SyncWorks(p.ID)
	checkSum("after direct Capital=125", p.Greer)

	p.Greer.Capital -= 17.3
	p.Greer.SyncWorks(p.ID)
	checkSum("after direct Capital-=17.3", p.Greer)

	// 2. Legacy JSON save without sub-works or works_focus migrates cleanly on DecodeWorld
	raw, err := EncodeWorld(w)
	if err != nil {
		t.Fatal(err)
	}
	// Strip the new fields to mimic a pre-overhaul save
	legacy := string(raw)
	for _, field := range []string{"\"roads\":", "\"canals\":", "\"aqueducts\":", "\"harbors\":", "\"works_focus\":"} {
		var filtered []string
		for _, line := range strings.Split(legacy, "\n") {
			if !strings.Contains(line, field) {
				filtered = append(filtered, line)
			}
		}
		legacy = strings.Join(filtered, "\n")
	}
	loaded, err := DecodeWorld([]byte(legacy))
	if err != nil {
		t.Fatalf("DecodeWorld on legacy save failed: %v", err)
	}
	for id, n := range loaded.AllNations() {
		if n.Policy.WorksFocus != "balanced" {
			t.Fatalf("legacy %s expected works_focus=balanced, got %q", id, n.Policy.WorksFocus)
		}
		checkSum("legacy "+id, n.Greer)
		if n.Greer.Capital > 12.0 && (n.Greer.Roads+n.Greer.Canals+n.Greer.Aqueducts+n.Greer.Harbors) <= 0 {
			t.Fatalf("legacy %s sub-works were not initialized", id)
		}
	}

	// 2b. Real legacy saves in saves/*.json load cleanly and satisfy the SyncWorks invariant
	if matches, err := filepath.Glob(filepath.Join("..", "..", "saves", "*.json")); err == nil {
		for _, savePath := range matches {
			sw, err := LoadWorld(savePath)
			if err != nil {
				t.Fatalf("LoadWorld(%s) failed: %v", savePath, err)
			}
			for id, n := range sw.AllNations() {
				if !ValidWorksFocus(n.Policy.WorksFocus) {
					t.Fatalf("%s (%s): invalid works_focus %q", savePath, id, n.Policy.WorksFocus)
				}
				checkSum(filepath.Base(savePath)+"/"+id, n.Greer)
			}
		}
	}

	// 3. Targeted expansion concentrates 70% in chosen network; targeted retrenchment spares the priority network first
	w2 := mustNewWorld(t, "orestia", "", 23, 50)
	o := w2.Nations["orestia"]
	o.Policy.CapitalStance = "expand"
	o.Policy.WorksFocus = "canals"
	canalsBefore, roadsBefore := o.Greer.Canals, o.Greer.Roads
	RunAnnualEconomy(o, w2, NewRNG(23), 1.0, "Normal")
	dCanals := o.Greer.Canals - canalsBefore
	dRoads := o.Greer.Roads - roadsBefore
	if !(dCanals > dRoads*4.0) {
		t.Fatalf("focused expansion on canals should concentrate growth: dCanals=%.2f vs dRoads=%.2f", dCanals, dRoads)
	}
	checkSum("after focused expand", o.Greer)

	o.Policy.CapitalStance = "retrench"
	o.Policy.WorksFocus = "aqueducts"
	roadsPreRet, aqPreRet := o.Greer.Roads, o.Greer.Aqueducts
	RunAnnualEconomy(o, w2, NewRNG(24), 1.0, "Normal")
	dropRoads := roadsPreRet - o.Greer.Roads
	dropAq := aqPreRet - o.Greer.Aqueducts
	if !(dropAq < 0.01 && dropRoads > 0.5) {
		t.Fatalf("focused retrenchment on aqueducts should spare aqueducts while trimming other networks: dropAq=%.2f vs dropRoads=%.2f", dropAq, dropRoads)
	}
	checkSum("after focused retrench", o.Greer)
}

func TestAqueductCostMaintenancePlagueResistanceAndSqualor(t *testing.T) {
	// 1. Aqueducts are costlier to build and maintain than other works
	wAq := mustNewWorld(t, "orestia", "", 31, 50)
	wRd := mustNewWorld(t, "orestia", "", 31, 50)
	nAq := wAq.Nations["orestia"]
	nRd := wRd.Nations["orestia"]
	nAq.Treasury, nRd.Treasury = 500, 500
	oreBefore := nAq.Greer.MineReserves

	okAq, msgAq := CommissionPublicWork(nAq, wAq, "aqueducts")
	if !okAq {
		t.Fatalf("CommissionPublicWork(aqueducts) failed: %s", msgAq)
	}
	okRd, msgRd := CommissionPublicWork(nRd, wRd, "roads")
	if !okRd {
		t.Fatalf("CommissionPublicWork(roads) failed: %s", msgRd)
	}
	// Second commission same year is blocked
	if ok2, _ := CommissionPublicWork(nAq, wAq, "roads"); ok2 {
		t.Fatalf("second CommissionPublicWork in same year must be blocked")
	}
	if !(nAq.Treasury < nRd.Treasury) {
		t.Fatalf("aqueducts should cost more coin than roads: treas %.0f vs %.0f", nAq.Treasury, nRd.Treasury)
	}
	if !(nAq.Greer.MineReserves < oreBefore) {
		t.Fatalf("aqueducts should consume MineReserves: %.1f -> %.1f", oreBefore, nAq.Greer.MineReserves)
	}

	// Equal total Capital, but one heavy in aqueducts and one heavy in roads
	nAq.Greer.Capital = 66.0
	nAq.Greer.Roads, nAq.Greer.Canals, nAq.Greer.Aqueducts, nAq.Greer.Harbors = 10, 10, 24, 10
	nRd.Greer.Capital = 66.0
	nRd.Greer.Roads, nRd.Greer.Canals, nRd.Greer.Aqueducts, nRd.Greer.Harbors = 24, 10, 10, 10

	bdAq := EstimateGreerBreakdown(nAq, wAq, 1.0, 0.0)
	bdRd := EstimateGreerBreakdown(nRd, wRd, 1.0, 0.0)
	if !(bdAq.MaintBase > bdRd.MaintBase) {
		t.Fatalf("aqueduct-heavy realm must have higher Greer base maintenance: %.2f vs %.2f", bdAq.MaintBase, bdRd.MaintBase)
	}
	// Coin maintenance is also higher for aqueducts (verified via direct capital coin difference)
	nAq.Greer.Roads, nRd.Greer.Roads = 10, 10
	nAq.Greer.Canals, nRd.Greer.Canals = 10, 10
	nAq.Greer.Harbors, nRd.Greer.Harbors = 10, 10
	nAq.Greer.Aqueducts, nRd.Greer.Aqueducts = 24, 10
	nAq.Greer.Canals = 10
	nRd.Greer.Canals = 24 // same total Capital = 66, same Roads & Harbors (same revenue), only Aqueducts vs Canals differ
	budAq := EstimateArmyCoinBudget(nAq, wAq)
	budRd := EstimateArmyCoinBudget(nRd, wRd)
	if !(budAq < budRd) {
		t.Fatalf("aqueduct-heavy realm should have lower coin budget due to upkeep: %.2f vs %.2f", budAq, budRd)
	}

	// 2. Aqueducts significantly reduce plague risk & deaths in a large city, while squalor worsens them
	plaguesGood, plaguesBad := 0, 0
	deathsGood, deathsBad := 0.0, 0.0
	for seed := int64(1); seed <= 400; seed++ {
		w1 := mustNewWorld(t, "thalassos", "", seed, 50)
		n1 := w1.Nations["thalassos"]
		n1.UrbanFree = 700.0
		n1.Greer.Aqueducts = 28.0 // cov ~ 1.18
		n1.Greer.Capital = 12 + n1.Greer.Roads + n1.Greer.Canals + n1.Greer.Aqueducts + n1.Greer.Harbors
		uBefore1 := n1.UrbanFree
		for _, line := range RollRandomEvents(n1, w1, NewRNG(seed)) {
			if strings.Contains(line, "PLAGUE") {
				plaguesGood++
				deathsGood += uBefore1 - n1.UrbanFree
			}
		}

		w2 := mustNewWorld(t, "thalassos", "", seed, 50)
		n2 := w2.Nations["thalassos"]
		n2.UrbanFree = 700.0
		n2.Greer.Aqueducts = 2.0 // severe urban squalor (cov ~ 0.08)
		n2.Greer.Capital = 12 + n2.Greer.Roads + n2.Greer.Canals + n2.Greer.Aqueducts + n2.Greer.Harbors
		uBefore2 := n2.UrbanFree
		for _, line := range RollRandomEvents(n2, w2, NewRNG(seed)) {
			if strings.Contains(line, "PLAGUE") {
				plaguesBad++
				deathsBad += uBefore2 - n2.UrbanFree
			}
		}
	}
	if !(plaguesGood < plaguesBad) {
		t.Fatalf("aqueducts should reduce plague incidence: good=%d vs squalor=%d", plaguesGood, plaguesBad)
	}
	if plaguesGood > 0 && plaguesBad > 0 && !(deathsGood/float64(plaguesGood) < deathsBad/float64(plaguesBad)) {
		t.Fatalf("aqueducts should cut average urban plague deaths: good=%.2f vs squalor=%.2f",
			deathsGood/float64(plaguesGood), deathsBad/float64(plaguesBad))
	}

	// 3. Urban squalor also hurts annual urban survival and stability baseline
	wGood := mustNewWorld(t, "thalassos", "", 88, 50)
	wSqual := mustNewWorld(t, "thalassos", "", 88, 50)
	gN, sN := wGood.Nations["thalassos"], wSqual.Nations["thalassos"]
	gN.UrbanFree, sN.UrbanFree = 650.0, 650.0
	gN.Stability, sN.Stability = 65.0, 65.0
	gN.Greer.Aqueducts = 26.0
	gN.Greer.Canals = 4.0
	sN.Greer.Aqueducts = 2.0
	sN.Greer.Canals = 28.0 // same total Capital
	RunAnnualEconomy(gN, wGood, NewRNG(88), 1.0, "Normal")
	RunAnnualEconomy(sN, wSqual, NewRNG(88), 1.0, "Normal")
	if !(gN.UrbanFree > sN.UrbanFree) {
		t.Fatalf("clean aqueducts should allow urban population to grow faster than unsewered slums: %.2f vs %.2f", gN.UrbanFree, sN.UrbanFree)
	}
	if !(gN.Stability > sN.Stability) {
		t.Fatalf("urban squalor should drag down stability relative to clean waterworks: %.2f vs %.2f", gN.Stability, sN.Stability)
	}
}

func TestCommissionPublicWorkImportsTimberWhenForestsScarce(t *testing.T) {
	w := mustNewWorld(t, "solyma", "", 77, 50)
	s := w.Nations["solyma"]
	s.Treasury = 500.0
	s.Greer.Forests = 12.0 // depleted forests (floor)
	aqBefore := s.Greer.Aqueducts
	covBefore := AqueductCoverage(s)

	q, ok := QuoteCommissionPublicWork(s, w, "aqueducts")
	if !ok || !q.ImportedTimber || q.TimberCost != 0 || !(q.CoinCost > 95.0) {
		t.Fatalf("expected imported-timber quote with surcharge when forests=12, got %+v", q)
	}
	okC, msg := CommissionPublicWork(s, w, "aqueducts")
	if !okC {
		t.Fatalf("CommissionPublicWork(aqueducts) should succeed via imported timber when treasury can pay: %s", msg)
	}
	if !(s.Greer.Aqueducts > aqBefore+4.0) || !(AqueductCoverage(s) > covBefore) {
		t.Fatalf("commissioned aqueducts should raise extent and coverage: aq %.2f->%.2f cov %.2f->%.2f",
			aqBefore, s.Greer.Aqueducts, covBefore, AqueductCoverage(s))
	}

	// Regression check against saves/solyma_year19.json: commissioning aqueducts succeeds with thin forests
	// and retrenching with works_focus="aqueducts" spares the newly built aqueducts.
	solymaSave := filepath.Join("..", "..", "saves", "solyma_year19.json")
	if sw, err := LoadWorld(solymaSave); err == nil {
		sol := sw.Nations["solyma"]
		aq0 := sol.Greer.Aqueducts
		okS, msgS := CommissionPublicWork(sol, sw, "aqueducts")
		if !okS {
			t.Fatalf("Solyma year 19 CommissionPublicWork(aqueducts) failed: %s", msgS)
		}
		aqAfterComm := sol.Greer.Aqueducts
		if !(aqAfterComm > aq0+4.0) {
			t.Fatalf("Solyma year 19 aqueducts should increase after commission: %.2f -> %.2f", aq0, aqAfterComm)
		}
		RunAnnualEconomy(sol, sw, NewRNG(19), 1.0, "Normal")
		if sol.Greer.Aqueducts < aqAfterComm-0.01 {
			t.Fatalf("Solyma year 19 retrenchment with works_focus=aqueducts should spare aqueducts: %.2f -> %.2f",
				aqAfterComm, sol.Greer.Aqueducts)
		}
	}
}
