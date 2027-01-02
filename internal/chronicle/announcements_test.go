package chronicle

import (
	"strings"
	"testing"

	"kalyria/internal/game"
)

func TestBuildStoryAnnouncements(t *testing.T) {
	w, err := game.CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	w.Normalize()
	p := w.Nations["orestia"]
	ys := CaptureYearStart(w, p)

	sum := game.YearSummary{
		Year:                3,
		ClimateAnnouncement: "A harsh drought settles across the Gulf of Saron.",
		BattleResults: []game.BattleResult{
			{
				AttackerID:          "orestia",
				DefenderID:          "kratos",
				Terrain:             "plain",
				WinnerSide:          "attacker",
				OverwhelmingVictory: true,
				RoundsFought:        3,
				Summary:             "Orestia crushed Kratos on the plain.",
			},
		},
		BattleNotes: []string{
			"FIFTH COLUMN! Sympathizers inside Kratos opened a postern gate.",
		},
		PlayerNotes: []string{
			"BREAKTHROUGH! Our scholars advanced Mechanics to Level 2.",
			"PLAGUE! Pestilence swept the crowded wards of Orestium.",
			"REFORM COMPLETE! The army now fights in the Roman tradition.",
		},
	}

	st := BuildStory(w, p, ys, sum)
	if len(st.Announcements) < 4 {
		t.Fatalf("expected at least 4 major announcements, got %d: %+v", len(st.Announcements), st.Announcements)
	}

	kinds := map[string]bool{}
	for _, a := range st.Announcements {
		kinds[a.Kind] = true
		if strings.TrimSpace(a.Title) == "" || strings.TrimSpace(a.Text) == "" {
			t.Errorf("blank announcement fields: %+v", a)
		}
	}
	for _, want := range []string{"victory", "treachery", "breakthrough", "calamity"} {
		if !kinds[want] {
			t.Errorf("missing expected announcement kind %q in %+v", want, st.Announcements)
		}
	}
}

func TestEndYearWarnings(t *testing.T) {
	w, err := game.CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	w.Normalize()
	p := w.Nations["orestia"]

	// A healthy starting realm should have no blocking pre-end-year warnings.
	p.GrainStores = 120
	p.Treasury = 200
	p.Policy.CapitalStance = "maintain"
	p.General.Loyalty = 80
	p.Deputy.Loyalty = 80
	if got := EndYearWarnings(w, p); len(got) != 0 {
		t.Fatalf("expected no warnings on healthy realm, got %+v", got)
	}

	// Trigger multiple critical crises and confirm each generates a crisp, actionable warning.
	p.GrainStores = 0
	p.Smallholders = 20
	p.UrbanFree = 600 // huge grain deficit -> imminent famine
	p.General.Loyalty = 25
	p.Religion.PendingRequest = &game.ReligiousRequest{
		Kind:      "donation",
		Title:     "Temple Endowment",
		YearsLeft: 1,
	}
	w.Wars = append(w.Wars, game.MakePair("orestia", "kratos"))
	p.StandingTroops = 0

	warns := EndYearWarnings(w, p)
	titles := map[string]bool{}
	for _, item := range warns {
		titles[item.Title] = true
		if item.Door == "" || item.Text == "" {
			t.Errorf("warning missing door or text: %+v", item)
		}
	}
	for _, want := range []string{"At War Without an Army", "Imminent Famine", "Priesthood Petition Expiring", "General Near Mutiny"} {
		if !titles[want] {
			t.Errorf("expected warning %q, got %+v", want, warns)
		}
	}
}
