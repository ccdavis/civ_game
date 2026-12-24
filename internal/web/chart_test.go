package web

import (
	"testing"

	"kalyria/internal/chronicle"
)

// The chart must account for every soldier: whoever stood in the ranks before a round is, after it,
// standing, fallen or captured, and the whole battle's chart agrees with the last round's.
func TestTheBattleChartAddsUp(t *testing.T) {
	rounds, ended, sick, captured := 0, 0, 0, 0
	for seed := int64(1); seed <= 40; seed++ {
		g, err := NewGameSession(t.TempDir(), "", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		g.StartNewGame("orestia", "roman", &seed)
		target := []string{"kratos", "ardasha", "solyma", "veldria"}[seed%4]
		g.LaunchCampaign(target, "conquer_border", 5000, 0, true, "", false)
		for range 4 {
			var last *chronicle.BattleChart
			st := g.EndYear()
			for i := 0; st.Phase == "prompt"; i++ {
				pr := st.PendingPrompt
				if pr.Kind == "tactic" {
					c := pr.Chart
					if c == nil || c.Ours.Now != pr.Me.Troops || c.Theirs.Now != pr.Enemy.Troops || c.Fought != (pr.RoundNum > 1) {
						t.Fatalf("seed %d, round %d: %+v", seed, pr.RoundNum, c)
					}
					hosts := []chronicle.Host{c.Ours, c.Theirs}
					for side, h := range hosts {
						if h.Fallen < 0 || h.Captured < 0 || h.Now+h.Sick+h.Fallen+h.Captured > h.Began {
							t.Fatalf("seed %d, round %d: more men than there were: %+v", seed, pr.RoundNum, h)
						}
						sick += h.Rejoined
						captured += h.Captured
						if last != nil && pr.RoundNum > 2 {
							was := []chronicle.Host{last.Ours, last.Theirs}[side]
							if was.Now-h.Fallen-h.Captured+h.Rejoined != h.Now {
								t.Fatalf("seed %d, round %d: %+v does not follow from %+v", seed, pr.RoundNum, h, was)
							}
						}
					}
					last = c
					rounds++
				}
				if pr.Kind == "post_visit" && pr.Chart == nil {
					t.Fatal("the battle just over should be shown")
				}
				tactic := pr.AdvisedTactic
				if len(pr.Tactics) > 0 && i%3 == 0 {
					tactic = pr.Tactics[i%len(pr.Tactics)].ID
				}
				st = g.RespondPrompt(true, pr.MilitiaMax, tactic)
			}
			for i, b := range st.LastSummary.Story.Battles {
				c := b.Chart
				if c == nil || c.Ours.Now+c.Ours.Fallen+c.Ours.Captured != c.Ours.Began || c.Theirs.Now+c.Theirs.Fallen+c.Theirs.Captured != c.Theirs.Began {
					t.Fatalf("seed %d, battle %d: %+v", seed, i, c)
				}
				ended++
			}
			if st = g.ContinueAfterSummary(); st.Phase == "field_camp" {
				g.FieldCampChoice("recall")
				if g.Phase != "council" && g.Phase != "field_camp" {
					break
				}
			}
			if g.World.GameOver {
				break
			}
		}
	}
	if rounds < 40 || ended < 20 || sick == 0 || captured == 0 {
		t.Fatalf("too little was tried: %d rounds, %d battles, %d recovered, %d captured", rounds, ended, sick, captured)
	}
}
