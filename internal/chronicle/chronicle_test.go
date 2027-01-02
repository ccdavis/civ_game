package chronicle

import (
	"strings"
	"testing"

	"kalyria/internal/game"
)

func TestCleanNote(t *testing.T) {
	cases := []struct{ in, want string }{
		{
			"PROVINCE CONQUERED! Thalassos annexed Upper Halyx from Orestia (now 5 vs 4 provinces) and took 5.0k war captives (enslaved)!",
			"Thalassos annexed Upper Halyx from Orestia (now 5 vs 4 provinces) and took 5.0k war captives (enslaved)!",
		},
		{
			"CAPTIVE PRIESTS: 3 priests of the College of Halyx Augurs remain held in foreign hands (-3.4 Priesthood Satisfaction, -1.0 Stability)! Ransom or exchange them in [4] Diplomacy.",
			"3 priests of the College of Halyx Augurs remain held in foreign hands! Your envoys can ransom or exchange them.",
		},
		{
			"PRIESTHOOD APPEAL (College of Halyx Augurs): Sacred Conquest against Ardasha — respond in [8] Religion & Temples.",
			"Priesthood Appeal (College of Halyx Augurs): Sacred Conquest against Ardasha — they await your answer at the temple.",
		},
		{
			"[Ardasha] EARTHQUAKE shook Ardasha! City walls cracked.",
			"Earthquake shook Ardasha! City walls cracked.",
		},
		{
			"GREAT FLOOD inundated Orestia's valleys—damaging dikes and stores, yet depositing rich silt (+8.5 soil fertility)!",
			"Great Flood inundated Orestia's valleys—damaging dikes and stores, yet depositing rich silt!",
		},
		{"A dry summer shrank grain yields in Orestia.", "A dry summer shrank grain yields in Orestia."},
	}
	for _, c := range cases {
		if got := CleanNote(c.in); got != c.want {
			t.Errorf("CleanNote(%q)\n  got  %q\n  want %q", c.in, got, c.want)
		}
	}
}

func newTestWorld(t *testing.T) (*game.WorldState, *game.Nation) {
	t.Helper()
	w, err := game.CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	w.Normalize()
	return w, w.Nations["orestia"]
}

func TestBriefingOrdersByConsequence(t *testing.T) {
	w, p := newTestWorld(t)

	calm := Briefing(w, p)
	if len(calm) != 1 || calm[0].Tone != "good" {
		t.Fatalf("a fresh realm should get one calm line, got %+v", calm)
	}

	// No army, at war, priests captive, people restless: the army must come first.
	p.StandingTroops = 0
	p.Stability = 20
	if ok, msg := game.DiplomacyAction(w, "kratos", "declare_war", game.NewRNG(1)); !ok {
		t.Fatalf("declare war: %s", msg)
	}
	items := Briefing(w, p)
	if len(items) < 2 {
		t.Fatalf("expected several briefing lines, got %+v", items)
	}
	if items[0].Tone != "bad" || items[0].Door != "marshal" || !strings.Contains(items[0].Text, "no army") {
		t.Fatalf("first line should be the missing army, got %+v", items[0])
	}
	foundOrder := false
	for _, it := range items {
		if it.Door == "steward" && strings.Contains(it.Text, "revolt") {
			foundOrder = true
		}
	}
	if !foundOrder {
		t.Fatalf("expected a line about unrest, got %+v", items)
	}
}

func TestStoryHeadlineAndSorting(t *testing.T) {
	w, p := newTestWorld(t)
	ys := CaptureYearStart(w, p)

	p.Provinces--
	w.Nations["thalassos"].Provinces++
	lostName := w.TransferBorderProvince("thalassos", "orestia")
	if lostName == "" {
		t.Fatal("expected a border province to transfer")
	}
	p.Treasury -= 60

	sum := game.YearSummary{
		Year: 1,
		BattleNotes: []string{
			"MILITIA CALLED OUT! Orestia raised 5,891 home-defense militia (-5.9k civilians, Train 38, Eff 65%; active for this year only).",
			"Enslaved 15 captured Thalassos soldiers (added 0.01k foreign slaves; Slave Unrest 17).",
			"PROVINCE CONQUERED! Thalassos annexed " + lostName + " from Orestia (now 5 vs 4 provinces) and took 5.0k war captives (enslaved)!",
		},
		PlayerNotes: []string{
			"End-of-year mustering: 33 short-term soldiers (4-yr service) mustered out to civilian life.",
			"A dry summer shrank grain yields in Orestia.",
		},
		WorldNews: []string{
			"Kratos dispatched 4,753 troops under Leonydas the Stern to conquer border against Solyma.",
			"Thalassos and Solyma signed a maritime/overland trade pact.",
			"WAR DECLARED! The Sun-Temples of Solyma declared war on The Iron Ephorate of Kratos and is mustering forces!",
			"MEETING ENGAGEMENT: VICTORY FOR KRATOS on pass ground! (Kratos lost 416, 14 captured; Solyma lost 2,293, 1,240 captured).",
		},
		BattleResults: []game.BattleResult{
			{AttackerID: "thalassos", DefenderID: "orestia", Terrain: "river", WinnerSide: "attacker", AttackerLosses: 300, DefenderLosses: 1700, DefenderCaptured: 900, RoundsFought: 3},
			{AttackerID: "kratos", DefenderID: "solyma", Terrain: "pass", WinnerSide: "attacker", RoundsFought: 2},
		},
	}
	st := BuildStory(w, p, ys, sum)

	if want := lostName + " is lost to Thalassos"; st.Headline != want {
		t.Errorf("headline = %q, want %q", st.Headline, want)
	}
	if len(st.Battles) != 1 || st.Battles[0].Outcome != "lost" || !strings.Contains(st.Battles[0].Text, "1,700 men (900 taken captive)") {
		t.Errorf("unexpected battle account: %+v", st.Battles)
	}
	if len(st.Realm) == 0 || st.Realm[0].Tone != "bad" || !strings.Contains(st.Realm[0].Text, "from us") {
		t.Errorf("the lost province should lead the realm lines: %+v", st.Realm)
	}
	if len(st.Minor) != 3 {
		t.Errorf("expected 3 bookkeeping lines set aside, got %d: %q", len(st.Minor), st.Minor)
	}
	if len(st.World) == 0 || !strings.Contains(st.World[0].Text, "declared war") {
		t.Errorf("war should lead the world news: %+v", st.World)
	}
	for _, l := range st.World {
		if strings.Contains(l.Text, "Victory for") || strings.Contains(l.Text, "dispatched") {
			t.Errorf("world news should not carry raw battle or dispatch lines: %q", l.Text)
		}
	}
	foundProv := false
	for _, d := range st.Deltas {
		if d.Label == "Provinces" && d.Tone == "bad" {
			foundProv = true
		}
	}
	if !foundProv {
		t.Errorf("expected a provinces before/after line, got %+v", st.Deltas)
	}
}

func TestQuietYearHeadline(t *testing.T) {
	w, p := newTestWorld(t)
	ys := CaptureYearStart(w, p)
	st := BuildStory(w, p, ys, game.YearSummary{Year: 1})
	if st.Headline != "A quiet year" {
		t.Errorf("headline = %q", st.Headline)
	}
}

func TestEpitaph(t *testing.T) {
	w, p := newTestWorld(t)
	w.Chronicle = append(w.Chronicle,
		"Year 4: PROVINCE CONQUERED! Thalassos annexed Upper Halyx from Orestia (now 5 vs 4 provinces)!",
		"Year 5: Thalassos and Solyma signed a maritime/overland trade pact.",
	)
	p.Provinces--
	w.Nations["thalassos"].Provinces++
	w.TransferBorderProvince("thalassos", "orestia")
	ep := BuildEpitaph(w, p)
	if ep.Title != "The Diminished" {
		t.Errorf("title = %q", ep.Title)
	}
	if !strings.Contains(ep.Verdict, "shrank from 5 provinces to 4") {
		t.Errorf("verdict = %q", ep.Verdict)
	}
	if len(ep.Moments) == 0 || !strings.HasPrefix(ep.Moments[len(ep.Moments)-1], "Year 4: Thalassos annexed") {
		t.Errorf("moments = %q", ep.Moments)
	}
}

func TestEpitaphArdashaMillionsAndMiddleYears(t *testing.T) {
	w, err := game.CreateNewWorld("ardasha", "persian", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	w.Normalize()
	p := w.Nations["ardasha"]
	w.Year = 14
	p.Alive = false
	p.Provinces = 0
	p.Smallholders, p.UrbanFree, p.Slaves = 210, 120, 90
	p.ConqueredBy = "orestia"

	w.Chronicle = []string{
		"Year 1: The Golden Satrapy of Ardasha declared war on The Republic of Orestia.",
		"Year 2: MAINTENANCE CRISIS: Output (89.0) fell short of maintenance (93.0); 2.4 of roads, canals, and public works decayed into ruin.",
		"Year 3: SEVERE DECLINE (Stage 3): Depleted lands can no longer sustain your infrastructure (Output 85.0 < Maint 92.0); 4.5 of infrastructure fell into ruin!",
		"Year 4: SEVERE DECLINE (Stage 3): Depleted lands can no longer sustain your infrastructure (Output 81.0 < Maint 90.0); 4.5 of infrastructure fell into ruin!",
		"Year 5: PLAGUE in Ardasha! Pestilence swept the crowded wards, carrying off ~8.0% of the people.",
		"Year 5: Thalassos and Solyma signed a maritime/overland trade pact.",
		"Year 6: FAMINE! With the granaries empty, roughly 6.0% of the people perished or fled, kindling bitter unrest.",
		"Year 7: PROVINCE CONQUERED! Orestia annexed Susiana from Ardasha (now 6 vs 5 provinces) and took 3.2k war captives (enslaved)!",
		"Year 8: REALM CONQUERED! The Iron Ephorate of Kratos has fallen: Thalassos took Lakedor, its last stronghold.",
		"Year 9: Peace concluded between Ardasha and Orestia (4-yr truce).",
		"Year 11: MILITARY MUTINY! Disaffected cohorts under Gen. Artaphernes marched to demand arrears.",
		"Year 13: REALM CONQUERED! The Golden Satrapy of Ardasha has fallen: Orestia took Susa-Kalyr, its last stronghold.",
	}

	ep := BuildEpitaph(w, p)

	// Population must format in millions (2.30M), never 2300k.
	var peopleRow *EpitaphRow
	for i := range ep.Rows {
		if ep.Rows[i].Label == "People" {
			peopleRow = &ep.Rows[i]
		}
	}
	if peopleRow == nil {
		t.Fatalf("missing People row in epitaph: %+v", ep.Rows)
	}
	if peopleRow.Then != "2.30M" || peopleRow.Now != "420k" {
		t.Errorf("People row = %+v, want Then=2.30M Now=420k", *peopleRow)
	}
	if got := fmtK(1250); got != "1.25M" {
		t.Errorf("fmtK(1250) = %q, want 1.25M", got)
	}

	// Epitaph moments must span the middle years (not just Year 1 and Year 13),
	// deduplicate repeated decline lines, and exclude foreign-only entries.
	if len(ep.Moments) < 6 {
		t.Fatalf("expected at least 6 memorable moments across the 13-year reign, got %d: %q", len(ep.Moments), ep.Moments)
	}
	joined := strings.Join(ep.Moments, "\n")
	for _, want := range []string{"Year 1:", "Year 5:", "Year 6:", "Year 7:", "Year 9:", "Year 13:"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected %s in epitaph moments, got:\n%s", want, joined)
		}
	}
	for _, forbid := range []string{"Thalassos and Solyma", "Kratos has fallen"} {
		if strings.Contains(joined, forbid) {
			t.Errorf("foreign-only entry %q leaked into Ardasha epitaph:\n%s", forbid, joined)
		}
	}
	if strings.Count(joined, "The realm can no longer maintain") > 1 {
		t.Errorf("repeated decline sentence should be deduplicated:\n%s", joined)
	}

	// CleanEntries should also turn player decline/crisis entries into plain prose.
	cleaned := CleanEntries(w.Chronicle)
	if !strings.Contains(cleaned[1], "Upkeep exceeded the realm's output") {
		t.Errorf("CleanEntries did not rewrite player maintenance crisis: %q", cleaned[1])
	}
	if !strings.Contains(cleaned[2], "The realm can no longer maintain") {
		t.Errorf("CleanEntries did not rewrite player severe decline: %q", cleaned[2])
	}
}

// A rival's zealous faith among the player's own people must be raised in the spring briefing.
func TestBriefingWarnsOfARivalFaithAtHome(t *testing.T) {
	w, p := newTestWorld(t)
	for _, it := range Briefing(w, p) {
		if strings.Contains(it.Text, "the faith of") {
			t.Fatalf("no such warning expected at the start: %q", it.Text)
		}
	}
	flame := w.Nations["ardasha"].Religion.StateReligionID
	p.Religion.FaithShares = map[string]float64{p.Religion.StateReligionID: 0.78, flame: 0.22}
	warned := false
	for _, it := range Briefing(w, p) {
		if strings.Contains(it.Text, "22 in every hundred of our people follow the Eternal Flame, the faith of Ardasha") && it.Door == "temple" {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("expected a warning about the Eternal Flame: %+v", Briefing(w, p))
	}
}

// When upkeep outruns the realm, the briefing says so, says what would help, and points to the page.
func TestBriefingSaysWhatWouldEaseTheUpkeep(t *testing.T) {
	w, p := newTestWorld(t)
	p.Greer.Capital, p.Stability = 110, 30
	for _, it := range Briefing(w, p) {
		if it.Page == "works" {
			if it.Tone != "bad" || !strings.Contains(it.Text, "What would help most: letting some works go.") {
				t.Fatalf("unhelpful warning: %+v", it)
			}
			return
		}
	}
	t.Fatal("no warning about the public works")
}
