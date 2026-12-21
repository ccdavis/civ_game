package web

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
		if got := cleanNote(c.in); got != c.want {
			t.Errorf("cleanNote(%q)\n  got  %q\n  want %q", c.in, got, c.want)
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

	calm := buildBriefing(w, p)
	if len(calm) != 1 || calm[0].Tone != "good" {
		t.Fatalf("a fresh realm should get one calm line, got %+v", calm)
	}

	// No army, at war, priests captive, people restless: the army must come first.
	p.StandingTroops = 0
	p.Stability = 20
	if ok, msg := game.DiplomacyAction(w, "kratos", "declare_war", game.NewRNG(1)); !ok {
		t.Fatalf("declare war: %s", msg)
	}
	items := buildBriefing(w, p)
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
	ys := captureYearStart(w, p)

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
	st := buildStory(w, p, ys, sum)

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
	ys := captureYearStart(w, p)
	st := buildStory(w, p, ys, game.YearSummary{Year: 1})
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
	ep := buildEpitaph(w, p)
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

// A played-out session must never show terminal menu numbers and must always carry a story.
func TestSessionStoryHasNoMenuNumbers(t *testing.T) {
	tmp := t.TempDir()
	s, err := NewGameSession(tmp, tmp, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := int64(42)
	st := s.StartNewGame("orestia", "roman", &seed)
	if len(st.Briefing) == 0 {
		t.Fatal("council state should carry a briefing")
	}
	s.LaunchCampaign("thalassos", "conquer_border", 6000, 0, true, "", false)

	check := func(where, text string) {
		if reMenuRef.MatchString(text) {
			t.Errorf("%s still has a menu number: %q", where, text)
		}
	}
	for year := 0; year < 8; year++ {
		switch st.Phase {
		case "council":
			st = s.EndYear()
		case "field_camp":
			st = s.FieldCampChoice("ride_home")
		}
		for guard := 0; st.Phase == "prompt" && guard < 40; guard++ {
			pr := st.PendingPrompt
			switch pr.Kind {
			case "tactic":
				st = s.RespondPrompt(false, 0, pr.AdvisedTactic)
			case "militia":
				st = s.RespondPrompt(false, pr.MilitiaMax, "")
			default:
				st = s.RespondPrompt(false, 0, "")
			}
		}
		if st.Phase != "summary" {
			t.Fatalf("year %d: expected summary, got %q", year, st.Phase)
		}
		story := st.LastSummary.Story
		if story == nil || story.Headline == "" {
			t.Fatalf("year %d: missing story", year)
		}
		check("headline", story.Headline)
		for _, l := range story.Realm {
			check("realm", l.Text)
		}
		for _, l := range story.Minor {
			check("minor", l)
		}
		for _, l := range st.Chronicle {
			check("chronicle", l)
		}
		st = s.ContinueAfterSummary()
		for _, b := range st.Briefing {
			check("briefing", b.Text)
		}
		if st.Phase == "gameover" {
			break
		}
	}
}

func TestConquestIsToldAsTheEnd(t *testing.T) {
	w, p := newTestWorld(t)

	// Down to the capital: the briefing must say what is at stake.
	w.Nations["thalassos"].Provinces += p.Provinces - 1
	p.Provinces = 1
	w.NormalizeProvinces()
	warned := false
	for _, it := range buildBriefing(w, p) {
		if strings.Contains(it.Text, "nothing but Orestium") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("expected a last-province warning, got %+v", buildBriefing(w, p))
	}

	ys := captureYearStart(w, p)
	notes := game.ConquerRealm(w, w.Nations["thalassos"], p)
	st := buildStory(w, p, ys, game.YearSummary{Year: 1, BattleNotes: notes})
	if st.Headline != "Orestium falls to Thalassos" {
		t.Errorf("headline = %q", st.Headline)
	}
	if len(st.Realm) == 0 || st.Realm[0].Tone != "bad" || !strings.Contains(st.Realm[0].Text, "has fallen") {
		t.Errorf("the fall should lead the realm lines: %+v", st.Realm)
	}

	ep := buildEpitaph(w, p)
	if ep.Title != "The Last Ruler of Orestia" || !strings.Contains(ep.Verdict, "conquered by The League of Thalassos") {
		t.Errorf("epitaph = %q / %q", ep.Title, ep.Verdict)
	}

	// A realm the player conquers makes the headline too.
	w2, p2 := newTestWorld(t)
	ys2 := captureYearStart(w2, p2)
	notes2 := game.ConquerRealm(w2, p2, w2.Nations["veldria"])
	st2 := buildStory(w2, p2, ys2, game.YearSummary{Year: 1, BattleNotes: notes2})
	if st2.Headline != "Veldria is conquered" || len(st2.Realm) == 0 || st2.Realm[0].Tone != "good" {
		t.Errorf("headline = %q, realm = %+v", st2.Headline, st2.Realm)
	}
}

// A beaten realm's offer of peace must reach the player as a decision and take effect.
func TestPeaceOfferReachesThePlayer(t *testing.T) {
	for _, accept := range []bool{true, false} {
		tmp := t.TempDir()
		s, err := NewGameSession(tmp, tmp, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		seed := int64(42)
		st := s.StartNewGame("orestia", "roman", &seed)
		w := s.World
		thal, ore := w.Nations["thalassos"], w.Nations["orestia"]
		ore.ArmyTraining = 95
		thal.ArmyTraining = 30
		w.RemoveTradePact("thalassos", "orestia")
		w.Wars = append(w.Wars, game.MakePair("thalassos", "orestia"))
		for range 3 {
			game.RecordAttackOutcome(w, "thalassos", "orestia", false, true)
		}

		offered := false
		for year := 0; year < 15 && !offered; year++ {
			st = s.EndYear()
			for guard := 0; st.Phase == "prompt" && guard < 40; guard++ {
				pr := st.PendingPrompt
				switch pr.Kind {
				case "envoy":
					if pr.EnvoyKind != "peace" {
						st = s.RespondPrompt(false, 0, "")
						continue
					}
					offered = true
					if !strings.Contains(pr.Description, "The League of Thalassos sues for peace") {
						t.Fatalf("unexpected offer text: %q", pr.Description)
					}
					st = s.RespondPrompt(accept, 0, "")
				case "tactic":
					st = s.RespondPrompt(false, 0, pr.AdvisedTactic)
				case "militia":
					st = s.RespondPrompt(false, pr.MilitiaMax, "")
				default:
					st = s.RespondPrompt(false, 0, "")
				}
			}
			if st.Phase != "summary" {
				t.Fatalf("expected the year to end in a summary, got %q", st.Phase)
			}
			if offered {
				break
			}
			st = s.ContinueAfterSummary()
		}
		if !offered {
			t.Fatal("the beaten realm never sued for peace in fifteen years")
		}
		story := st.LastSummary.Story
		if accept {
			if w.AtWar("thalassos", "orestia") {
				t.Fatal("accepting should end the war")
			}
			if story.Headline != "Peace with Thalassos" {
				t.Errorf("headline = %q", story.Headline)
			}
		} else {
			if !w.AtWar("thalassos", "orestia") {
				t.Fatal("refusing should keep the war going")
			}
			found := false
			for _, l := range append(story.Realm, StoryLine{Text: strings.Join(story.Minor, " ")}) {
				if strings.Contains(l.Text, "sued for peace") && strings.Contains(l.Text, "refused") {
					found = true
				}
			}
			if !found {
				t.Errorf("the refusal should be told in the year's story: %+v / %q", story.Realm, story.Minor)
			}
		}
	}
}

// With one army abroad and an invader at the gates, the player must be told who is at home and who is away.
func TestHomeDefenceSaysWhoIsAway(t *testing.T) {
	tmp := t.TempDir()
	s, err := NewGameSession(tmp, tmp, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := int64(3)
	s.StartNewGame("orestia", "roman", &seed)
	w := s.World
	w.RemoveTradePact("thalassos", "orestia")
	w.Wars = append(w.Wars, game.MakePair("thalassos", "orestia"))
	w.Campaigns = append(w.Campaigns, &game.Campaign{
		ID: "E1", AttackerID: "thalassos", DefenderID: "orestia", Objective: "conquer_border",
		TroopsCommitted: 3500, DistanceYears: 1, Terrain: "hills", GeneralName: "Nikandros", SupplyLevel: 100,
	})
	st := s.LaunchCampaign("veldria", "conquer_border", 4000, 0, false, "", false)
	if st.Feedback == nil || !st.Feedback.OK {
		t.Fatalf("launch failed: %+v", st.Feedback)
	}

	st = s.EndYear()
	sawMilitia, sawBattle := false, false
	for guard := 0; st.Phase == "prompt" && guard < 60; guard++ {
		pr := st.PendingPrompt
		switch pr.Kind {
		case "militia":
			sawMilitia = true
			if !strings.Contains(pr.Description, "We have 2,500 regular soldiers at home.") ||
				!strings.Contains(pr.Description, "Another 4,000 of our soldiers are away") {
				t.Fatalf("the militia call should give both numbers, got: %q", pr.Description)
			}
			st = s.RespondPrompt(false, pr.MilitiaMax, "")
		case "visit":
			st = s.RespondPrompt(strings.Contains(pr.Description, "Thalassos has brought"), 0, "")
		case "tactic":
			if pr.Me.MilitiaTroops > 0 {
				sawBattle = true
				if pr.AwayTroops != 4000 {
					t.Fatalf("home-defence battle should report 4,000 away, got %d", pr.AwayTroops)
				}
				if pr.Me.RegularTroops > 2500 {
					t.Fatalf("only the 2,500 at home may fight here, got %d regulars", pr.Me.RegularTroops)
				}
			} else if pr.AwayTroops != 0 {
				t.Fatalf("a battle abroad should not talk about soldiers away: %d", pr.AwayTroops)
			}
			st = s.RespondPrompt(false, 0, pr.AdvisedTactic)
		default:
			st = s.RespondPrompt(false, 0, "")
		}
	}
	if !sawMilitia {
		t.Fatal("expected a militia call")
	}
	if !sawBattle {
		t.Fatal("expected to command the home-defence battle")
	}
}

// A distant realm is a year's march away: the player must be told so when sending the army, see no
// battle that year, and read about the march in the year's chronicle.
func TestDistantMarchIsToldToThePlayer(t *testing.T) {
	tmp := t.TempDir()
	s, err := NewGameSession(tmp, tmp, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := int64(5)
	s.StartNewGame("orestia", "roman", &seed)
	st := s.LaunchCampaign("solyma", "raid", 4000, 0, false, "", false)
	if st.Feedback == nil || !st.Feedback.OK || !strings.Contains(st.Feedback.Message, "a year's march away") {
		t.Fatalf("sending an army far away should say how long the march is: %+v", st.Feedback)
	}
	if len(st.Player.MyCampaigns) != 1 || st.Player.MyCampaigns[0].MarchYearsLeft != 1 {
		t.Fatalf("the campaign should be shown as still on the road: %+v", st.Player.MyCampaigns)
	}

	st = s.EndYear()
	for guard := 0; st.Phase == "prompt" && guard < 60; guard++ {
		pr := st.PendingPrompt
		if pr.Kind == "tactic" && pr.Enemy != nil && pr.Enemy.NationID == "solyma" && pr.Me.Fortifications == 0 {
			t.Fatal("no battle should be fought in Solyma in the year the army sets out")
		}
		switch pr.Kind {
		case "tactic":
			st = s.RespondPrompt(false, 0, pr.AdvisedTactic)
		case "militia":
			st = s.RespondPrompt(false, pr.MilitiaMax, "")
		default:
			st = s.RespondPrompt(false, 0, "")
		}
	}
	story := st.LastSummary.Story
	told := false
	for _, l := range story.Realm {
		if strings.Contains(l.Text, "spent the year on the march toward Solyma") {
			told = true
		}
	}
	for _, l := range story.Minor {
		if strings.Contains(l, "spent the year on the march toward Solyma") {
			told = true
		}
	}
	if !told {
		t.Fatalf("the chronicle should report the march: %+v / %q", story.Realm, story.Minor)
	}
}

// A rival's zealous faith among the player's own people must be raised in the spring briefing.
func TestBriefingWarnsOfARivalFaithAtHome(t *testing.T) {
	w, p := newTestWorld(t)
	for _, it := range buildBriefing(w, p) {
		if strings.Contains(it.Text, "the faith of") {
			t.Fatalf("no such warning expected at the start: %q", it.Text)
		}
	}
	flame := w.Nations["ardasha"].Religion.StateReligionID
	p.Religion.FaithShares = map[string]float64{p.Religion.StateReligionID: 0.78, flame: 0.22}
	warned := false
	for _, it := range buildBriefing(w, p) {
		if strings.Contains(it.Text, "22 in every hundred of our people follow the Eternal Flame, the faith of Ardasha") && it.Door == "temple" {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("expected a warning about the Eternal Flame: %+v", buildBriefing(w, p))
	}
}

// Warships sailing home from a distant campaign are not at home, and are shown with their army.
func TestWarshipsOnTheWayHomeAreNotAtHome(t *testing.T) {
	tmp := t.TempDir()
	s, err := NewGameSession(tmp, tmp, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := int64(5)
	s.StartNewGame("orestia", "roman", &seed)
	w := s.World
	p := w.Nations["orestia"]
	p.Fleet = 20
	w.ReturningArmies = append(w.ReturningArmies, game.ReturningArmy{NationID: "orestia", From: "solyma", Troops: 3000, Fleet: 8, YearsLeft: 1})
	st := s.State(false)
	if st.Player.HomeFleet != 12 {
		t.Fatalf("12 of 20 warships should be at home with 8 sailing back, got %d", st.Player.HomeFleet)
	}
	if len(st.Player.ReturningArmies) != 1 || st.Player.ReturningArmies[0].Fleet != 8 {
		t.Fatalf("the returning warships should be shown: %+v", st.Player.ReturningArmies)
	}
}
