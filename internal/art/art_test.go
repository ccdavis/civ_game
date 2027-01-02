package art

import (
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"

	"kalyria/internal/game"
)

var allTactics = []string{"", "phalanx_push", "shield_wall", "skirmish_harass", "flank_cavalry", "feigned_retreat", "irregular_ambush", "chariot_shock", "orderly_withdraw"}

func wellFormed(t *testing.T, name, svg string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("%s: not well-formed: %v", name, err)
		}
	}
	for _, bad := range []string{"NaN", "%!", "Inf"} {
		if strings.Contains(svg, bad) {
			t.Fatalf("%s: the drawing contains %q", name, bad)
		}
	}
	// Every colour role must have been answered by the style.
	if m := regexp.MustCompile(`(?:fill|stroke)="([a-z][a-z0-9]*)"`).FindAllStringSubmatch(svg, -1); m != nil {
		for _, x := range m {
			if x[1] != "none" {
				t.Fatalf("%s: no colour for %q", name, x[1])
			}
		}
	}
}

var leftover = regexp.MustCompile(`\b[AB]('s)?\b`)

// Every pairing of tactics, on every ground, between any two military traditions, can be drawn in every
// realm's manner and told in words, and no two pairings are told alike.
func TestEveryClashCanBeDrawnAndTold(t *testing.T) {
	doctrines := game.DoctrineOrder
	terrains := []string{"plain", "hills", "pass", "river", "coastal", "siege"}
	for a, ours := range allTactics {
		t.Run("ours "+ours, func(t *testing.T) {
			t.Parallel()
			for z, theirs := range allTactics {
				for g, terrain := range terrains {
					i := (a*len(allTactics)+z)*len(terrains) + g
					artist, foe := game.NationOrder[i%7], game.NationOrder[(i+1+i/7%6)%7]
					b := Battle{Artist: artist, Home: foe, Terrain: terrain, Edge: float64(i%3-1) * 0.7,
						Ours:   Side{Nation: artist, Name: "Us", Doctrine: doctrines[i%len(doctrines)], Tactic: ours, Troops: 4000, Fallen: i % 2 * 300, Ruler: i%4 == 0, Militia: ours == "irregular_ambush"},
						Theirs: Side{Nation: foe, Name: "Them", Doctrine: doctrines[(i/7)%len(doctrines)], Tactic: theirs, Troops: 6000, Fallen: i % 3 * 200, Walls: float64(i % 2 * 60)}}
					name := ours + " against " + theirs + ", " + terrain
					wellFormed(t, name, b.SVG())
					words := b.Words()
					if leftover.MatchString(words) || strings.Contains(words, "  ") || strings.Contains(words, "%!") || !strings.Contains(words, "our army") {
						t.Fatalf("%s: badly told: %s", name, words)
					}
				}
			}
		})
	}
}

func TestEveryMeetingOfTacticsIsToldApart(t *testing.T) {
	told := map[string]string{}
	for _, ours := range allTactics[1:] {
		for _, theirs := range allTactics[1:] {
			text, ok := meeting[[2]string{ours, theirs}]
			if !ok {
				text, ok = meeting[[2]string{theirs, ours}]
			}
			if !ok {
				t.Fatalf("nothing is told of %s meeting %s", ours, theirs)
			}
			pair := min(ours, theirs) + "|" + max(ours, theirs)
			if other, seen := told[text]; seen && other != pair {
				t.Fatalf("%s and %s are told alike: %s", pair, other, text)
			}
			told[text] = pair
		}
	}
	if len(told) != 36 {
		t.Fatalf("expected 36 different meetings, got %d", len(told))
	}
}

// Someone who hears the pictures must hear the truth, at the smallest numbers too.
func TestWordsAreTrueAtTheEdges(t *testing.T) {
	for ships, want := range map[int]string{0: "empty of warships", 1: "A few warships", 12: "A few warships", 22: "A squadron", 60: "A great fleet"} {
		v := City{Nation: "orestia", Name: "Orestium", Ships: ships}
		if !strings.Contains(v.Words(), want) || (v.hulls() == 0) != (ships == 0) {
			t.Errorf("%d ships should be told as %q: %s", ships, want, v.Words())
		}
	}
	empty := Muster{Nation: "kratos", Doctrine: "spartan"}
	wellFormed(t, "empty parade ground", empty.SVG())
	if !strings.Contains(empty.Words(), "is empty") {
		t.Errorf("no soldiers should be told as none: %s", empty.Words())
	}
	lost := Battle{Artist: "orestia", Home: "kratos", Terrain: "plain", Edge: -1,
		Ours:   Side{Nation: "orestia", Name: "Orestia", Doctrine: "roman", Tactic: "phalanx_push", Fallen: 3000},
		Theirs: Side{Nation: "kratos", Name: "Kratos", Doctrine: "spartan", Tactic: "shield_wall", Troops: 5000}}
	won := lost
	won.Ours.Troops = 3000
	if !strings.Contains(lost.Words(), "Of our army, no one is left standing") || len(lost.SVG()) >= len(won.SVG()) {
		t.Errorf("an army that is gone should not be shown fighting: %s", lost.Words())
	}
	wellFormed(t, "destroyed army", lost.SVG())
}

// What stands in the city follows the game: works rise and fall into ruin, temples are founded, walls and
// ships come and go. The drawing and the words change together.
func TestSundialSeasonsDrawnAndTold(t *testing.T) {
	for _, id := range game.NationOrder {
		for season := range 4 {
			s := Sundial{Nation: id, Year: 5, Season: season, Step: season*3 + 1}
			wellFormed(t, fmt.Sprintf("sundial %s season %d", id, season), s.SVG())
			w := s.Words()
			if !strings.Contains(w, SeasonNames[season]) || !strings.Contains(w, "Year 5") || strings.Contains(w, "  ") {
				t.Fatalf("sundial words bad for %s season %d: %q", id, season, w)
			}
		}
	}
}

func TestCityFollowsTheGame(t *testing.T) {
	for _, id := range game.NationOrder {
		w, err := game.CreateNewWorld(id, "", 5, 50)
		if err != nil {
			t.Fatal(err)
		}
		n := w.Nations[id]
		n.Greer.Capital, n.Greer.Peak = 85, 85
		full := OfCity(w, n)
		wellFormed(t, id, full.SVG())
		for _, k := range works {
			if k.names[id] == "" || !strings.Contains(full.Words(), k.names[id]) {
				t.Errorf("%s: at its height the city should show %q: %s", id, k.names[id], full.Words())
			}
		}
		change := func(what string, do func(), want string) {
			t.Helper()
			before := OfCity(w, n)
			do()
			after := OfCity(w, n)
			wellFormed(t, id+" "+what, after.SVG())
			if before.SVG() == after.SVG() {
				t.Errorf("%s: %s should change the picture", id, what)
			}
			if before.Words() == after.Words() || !strings.Contains(after.Words(), want) {
				t.Errorf("%s: %s should be told with %q: %s", id, what, want, after.Words())
			}
		}
		change("losing works", func() { n.Greer.Capital = 50 }, "once stood")
		change("founding a temple", func() {
			n.Treasury, n.Greer.Forests = 500, 80
			if ok, msg := game.SponsorTempleProjectAction(n, w); !ok {
				t.Fatal(msg)
			}
		}, "that you founded")
		change("a festival", func() {
			n.GrainStores, w.PlayerID = 100, id
			if ok, msg := game.HoldCivicFestival(n, w); !ok {
				t.Fatal(msg)
			}
		}, "garlands")
		w.TurnActionsUsed = nil
		change("unrest", func() { n.Stability = 15 }, "angry crowd")
		change("losing the fleet", func() { n.Fleet = 0 }, "empty of warships")
		change("losing the walls", func() { n.Fortifications = 5 }, "no walls")
	}
}

// The smaller scenes draw and speak for every realm.
func TestOtherScenes(t *testing.T) {
	for _, id := range game.NationOrder {
		w, err := game.CreateNewWorld(id, "", 5, 50)
		if err != nil {
			t.Fatal(err)
		}
		n := w.Nations[id]
		other := "kratos"
		if id == other {
			other = "solyma"
		}
		c := &game.Campaign{ID: "C1", AttackerID: id, DefenderID: other, SickThisYear: 10}
		list := []Picture{OfMuster(w, n), OfMarch(w, other), OfEnvoys(w, other), OfCamp(w, c)}
		for _, focus := range []string{"agronomy", "mechanics", "civic", "philosophy", "none"} {
			n.Tech.Focus = focus
			list = append(list, OfScholars(n))
		}
		for _, p := range list {
			wellFormed(t, id, p.SVG())
			if words := p.Words(); len(words) < 60 || !strings.HasSuffix(words, ".") || strings.Contains(words, "  ") {
				t.Errorf("%s: %T is badly told: %q", id, p, words)
			}
		}
	}
}
