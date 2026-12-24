package chronicle

import (
	"fmt"

	"kalyria/internal/game"
)

// Host is one army in a battle chart. Everyone it began with is still in the ranks, sick, or lost, and
// those lost since the chart was last shown are counted as fallen or captured.
type Host struct {
	Name      string  `json:"name"`
	Began     int     `json:"began"`
	Now       int     `json:"now"`
	Sick      int     `json:"sick,omitempty"`     // in camp, and missing the coming round
	Rejoined  int     `json:"rejoined,omitempty"` // recovered, and back in the ranks since the last round
	Fallen    int     `json:"fallen,omitempty"`
	Captured  int     `json:"captured,omitempty"`
	Morale    float64 `json:"morale"`
	MoraleWas float64 `json:"morale_was"`
}

// BattleChart sets the two armies against each other, in numbers.
type BattleChart struct {
	Title   string `json:"title"`
	Fought  bool   `json:"fought"` // false before the first round, when nothing has been lost
	Morale  bool   `json:"has_morale"`
	Ours    Host   `json:"ours"`
	Theirs  Host   `json:"theirs"`
	Caption string `json:"caption,omitempty"`
}

// RoundChart shows the armies as they stand, and what the round just fought cost them.
func RoundChart(me, foe game.BattleSideState, fought []game.BattleRoundReport) *BattleChart {
	host := func(name string, s game.BattleSideState) Host {
		return Host{Name: name, Began: max(s.InitialTroops, s.Troops+s.Sick), Now: s.Troops, Sick: s.Sick, Morale: s.Morale, MoraleWas: s.Morale}
	}
	c := &BattleChart{Title: "The armies face each other", Morale: true, Ours: host("Our army", me), Theirs: host(foe.Name, foe)}
	if len(fought) == 0 {
		return c
	}
	r := fought[len(fought)-1]
	c.Fought, c.Caption = true, r.Narrative
	mine, other := &c.Ours, &c.Theirs
	if me.IsDefender {
		mine, other = other, mine
	}
	// mine is now the attacker's side of the chart, and other the defender's.
	tally := func(h *Host, ready, lost, captured int, moraleWas float64) {
		h.Captured = min(captured, lost)
		h.Fallen = lost - h.Captured
		h.Rejoined = max(0, h.Now-(ready-lost))
		h.MoraleWas = moraleWas
	}
	tally(mine, r.AttackerReady, r.AttackerLost, r.AttackerCaptured, r.AttackerMoraleWas)
	tally(other, r.DefenderReady, r.DefenderLost, r.DefenderCaptured, r.DefenderMoraleWas)

	ourEdge, theirEdge := "attacker", "defender"
	if me.IsDefender {
		ourEdge, theirEdge = theirEdge, ourEdge
	}
	switch r.Edge {
	case ourEdge:
		c.Title = fmt.Sprintf("We had the better of round %d", r.RoundNum)
	case theirEdge:
		c.Title = fmt.Sprintf("%s had the better of round %d", foe.Name, r.RoundNum)
	default:
		c.Title = fmt.Sprintf("Neither side gained in round %d", r.RoundNum)
	}
	return c
}

// ResultChart shows what a whole battle cost both armies.
func ResultChart(w *game.WorldState, pid string, br game.BattleResult) *BattleChart {
	st := battleStory(w, pid, br)
	c := *st.Chart
	c.Title, c.Caption = st.Title, st.Text
	return &c
}

func wholeBattle(foe string, playerAttacks bool, br game.BattleResult) *BattleChart {
	host := func(began, lost, captured int) Host {
		captured = min(captured, lost)
		return Host{Began: began, Now: max(0, began-lost), Fallen: lost - captured, Captured: captured}
	}
	atk := host(br.AttackerInitial, br.AttackerLosses, br.AttackerCaptured)
	dfn := host(br.DefenderInitial, br.DefenderLosses, br.DefenderCaptured)
	c := &BattleChart{Fought: true, Ours: dfn, Theirs: atk}
	if playerAttacks {
		c.Ours, c.Theirs = atk, dfn
	}
	c.Ours.Name, c.Theirs.Name = "Our army", foe
	return c
}
