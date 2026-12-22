package game

import (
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
