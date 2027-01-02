package web

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"kalyria/internal/chronicle"
	"kalyria/internal/game"
)

// menuNumber matches a terminal menu number, which must never reach the browser.
var menuNumber = regexp.MustCompile(`\[\d+\]`)

func newTestWorld(t *testing.T) (*game.WorldState, *game.Nation) {
	t.Helper()
	w, err := game.CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	w.Normalize()
	return w, w.Nations["orestia"]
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
	s.World.Nations["orestia"].Fleet = 60
	if sent := s.LaunchCampaign("thalassos", "conquer_border", 6000, 60, true, "", false); !sent.Feedback.OK {
		t.Fatal(sent.Feedback.Message)
	}

	check := func(where, text string) {
		if menuNumber.MatchString(text) {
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
	for _, it := range chronicle.Briefing(w, p) {
		if strings.Contains(it.Text, "nothing but Orestium") {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("expected a last-province warning, got %+v", chronicle.Briefing(w, p))
	}

	ys := chronicle.CaptureYearStart(w, p)
	notes := game.ConquerRealm(w, w.Nations["thalassos"], p)
	st := chronicle.BuildStory(w, p, ys, game.YearSummary{Year: 1, BattleNotes: notes})
	if st.Headline != "Orestium falls to Thalassos" {
		t.Errorf("headline = %q", st.Headline)
	}
	if len(st.Realm) == 0 || st.Realm[0].Tone != "bad" || !strings.Contains(st.Realm[0].Text, "has fallen") {
		t.Errorf("the fall should lead the realm lines: %+v", st.Realm)
	}

	ep := chronicle.BuildEpitaph(w, p)
	if ep.Title != "The Last Ruler of Orestia" || !strings.Contains(ep.Verdict, "conquered by The League of Thalassos") {
		t.Errorf("epitaph = %q / %q", ep.Title, ep.Verdict)
	}

	// A realm the player conquers makes the headline too.
	w2, p2 := newTestWorld(t)
	ys2 := chronicle.CaptureYearStart(w2, p2)
	notes2 := game.ConquerRealm(w2, p2, w2.Nations["veldria"])
	st2 := chronicle.BuildStory(w2, p2, ys2, game.YearSummary{Year: 1, BattleNotes: notes2})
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
		for _, id := range game.NationOrder { // this is about one war: no one else starts another
			if id != "orestia" && id != "thalassos" {
				w.SetTruce("orestia", id, 60)
			}
		}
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
			for _, l := range append(story.Realm, chronicle.StoryLine{Text: strings.Join(story.Minor, " ")}) {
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
				!strings.Contains(pr.Description, "Another "+game.FormatComma(w.Nations["orestia"].StandingTroops-2500)+" of our soldiers are away") {
				t.Fatalf("the militia call should give both numbers, got: %q", pr.Description)
			}
			st = s.RespondPrompt(false, pr.MilitiaMax, "")
		case "visit":
			st = s.RespondPrompt(strings.Contains(pr.Description, "Thalassos has brought"), 0, "")
		case "tactic":
			if pr.Me.MilitiaTroops > 0 {
				sawBattle = true
				if pr.AwayTroops != w.Nations["orestia"].StandingTroops-w.GarrisonAtHome("orestia") || pr.AwayTroops < 3000 {
					t.Fatalf("home-defence battle should report the 4,000 sent, less the sick, as away, got %d", pr.AwayTroops)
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
	s.StartNewGame("kratos", "roman", &seed)
	// Orestia, an ally, lets the army cross: only a march overland through another realm takes a year.
	s.World.Alliances = append(s.World.Alliances, game.MakePair("kratos", "orestia"))
	st := s.LaunchCampaign("ardasha", "raid", 4000, 0, false, "orestia", false)
	if st.Feedback == nil || !st.Feedback.OK || !strings.Contains(st.Feedback.Message, "a year's march away") {
		t.Fatalf("sending an army far away should say how long the march is: %+v", st.Feedback)
	}
	if len(st.Player.MyCampaigns) != 1 || st.Player.MyCampaigns[0].MarchYearsLeft != 1 {
		t.Fatalf("the campaign should be shown as still on the road: %+v", st.Player.MyCampaigns)
	}

	st = s.EndYear()
	for guard := 0; st.Phase == "prompt" && guard < 60; guard++ {
		pr := st.PendingPrompt
		if pr.Kind == "tactic" && pr.Enemy != nil && pr.Enemy.NationID == "ardasha" && pr.Me.Fortifications == 0 {
			t.Fatal("no battle should be fought in Ardasha in the year the army sets out")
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
		if strings.Contains(l.Text, "spent the year on the march toward Ardasha") {
			told = true
		}
	}
	for _, l := range story.Minor {
		if strings.Contains(l, "spent the year on the march toward Ardasha") {
			told = true
		}
	}
	if !told {
		t.Fatalf("the chronicle should report the march: %+v / %q", story.Realm, story.Minor)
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

// Every picture the browser is offered can be fetched and is described, and a battle's picture shows the
// tactics of the round just fought.
func TestPicturesAreOfferedAndDrawn(t *testing.T) {
	tmp := t.TempDir()
	srv, err := NewServer(tmp, "", nil, Hosting{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	seed := int64(5)
	st, err := srv.newGame(srv.local, "orestia", "roman", "", &seed)
	if err != nil {
		t.Fatal(err)
	}
	lg, err := srv.openGame(srv.local, st.GameID)
	if err != nil {
		t.Fatal(err)
	}
	s := lg.session
	check := func(where string, st UIState, want ...string) {
		t.Helper()
		for _, name := range want {
			if _, ok := st.Pictures[name]; !ok {
				t.Fatalf("%s: no picture %q among %d", where, name, len(st.Pictures))
			}
		}
		for name, pic := range st.Pictures {
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/"+pic.Src, nil))
			if rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "<svg") || len(pic.Alt) < 60 {
				t.Fatalf("%s: %s: status %d, described as %q", where, name, rec.Code, pic.Alt)
			}
		}
	}
	check("council", st, "city", "muster", "scholars", "city-kratos")
	s.LaunchCampaign("kratos", "conquer_border", 5000, 0, true, "", false)
	st = s.EndYear()
	fought := false
	for guard := 0; st.Phase == "prompt" && guard < 60; guard++ {
		check("prompt "+st.PendingPrompt.Kind, st, "prompt")
		alt := st.Pictures["prompt"].Alt
		if pr := st.PendingPrompt; pr.Kind == "tactic" {
			if pr.RoundNum == 1 && !strings.Contains(alt, "drawn up and waiting") {
				t.Fatalf("before the first round the armies should be waiting: %s", alt)
			}
			if pr.RoundNum == 2 {
				fought = true
				if !strings.Contains(alt, "our army is charging") {
					t.Fatalf("the picture should show the charge that was ordered: %s", alt)
				}
			}
		}
		st = s.RespondPrompt(false, 0, "flank_cavalry")
	}
	if !fought {
		t.Fatal("the battle never reached a second round")
	}
	check("year's end", st, "battle-0", "city")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/games/"+st.GameID+"/art/nothing.svg", nil))
	if rec.Code != 404 {
		t.Fatalf("a picture that does not exist should not be found: %d", rec.Code)
	}
}

func TestBattleDispatchesSeasonAndEndYearWarnings(t *testing.T) {
	srv, err := NewServer(t.TempDir(), "", nil, Hosting{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	seed := int64(5)
	st, err := srv.newGame(srv.local, "orestia", "roman", "", &seed)
	if err != nil {
		t.Fatal(err)
	}
	lg, err := srv.openGame(srv.local, st.GameID)
	if err != nil {
		t.Fatal(err)
	}
	s := lg.session

	// Trigger a critical crisis and confirm EndYearWarnings surfaces it in council UIState.
	p := s.World.Nations[s.World.PlayerID]
	p.General.Loyalty = 25
	st = s.State(false)
	if len(st.EndYearWarnings) == 0 {
		t.Fatalf("expected EndYearWarnings when general loyalty is 25")
	}

	// Launch a battle led by the ruler and confirm Season + immediate BattleDispatches appear.
	s.LaunchCampaign("kratos", "conquer_border", 5000, 0, true, "", false)
	st = s.EndYear()
	sawSummerSeason := false
	sawDispatch := false
	for guard := 0; st.Phase == "prompt" && guard < 60; guard++ {
		if st.PendingPrompt.Kind == "tactic" && st.PendingPrompt.Season == "summer" {
			sawSummerSeason = true
		}
		if len(st.BattleDispatches) > 0 {
			sawDispatch = true
		}
		st = s.RespondPrompt(false, 0, st.PendingPrompt.AdvisedTactic)
	}
	if len(st.BattleDispatches) > 0 {
		sawDispatch = true
		d := st.BattleDispatches[0]
		if d.Title == "" || d.Summary == "" || d.Chart == nil {
			t.Fatalf("incomplete battle dispatch: %+v", d)
		}
		if d.PictureKey != "" {
			if _, ok := st.Pictures[d.PictureKey]; !ok {
				t.Fatalf("dispatch picture %q missing from UIState.Pictures", d.PictureKey)
			}
		}
	}
	if !sawSummerSeason {
		t.Fatalf("expected summer season on tactic prompt")
	}
	if !sawDispatch {
		t.Fatalf("expected BattleDispatches after player-commanded battle")
	}
}

func TestArdashaMultiYearChronicleAndEpitaph(t *testing.T) {
	tmp := t.TempDir()
	s, err := NewGameSession(tmp, tmp, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := int64(42)
	st := s.StartNewGame("ardasha", "persian", &seed)

	// Declare war and launch an offensive so battles, crises, and diplomacy unfold across years.
	st = s.DiplomacyAction("orestia", "declare_war")
	if !st.Feedback.OK {
		t.Fatalf("declare_war failed: %s", st.Feedback.Message)
	}
	st = s.LaunchCampaign("orestia", "conquer_border", 8000, 0, false, "", false)
	if !st.Feedback.OK {
		t.Fatalf("launch failed: %s", st.Feedback.Message)
	}

	for year := 0; year < 6 && st.Phase != "gameover"; year++ {
		if st.Phase == "council" {
			st = s.EndYear()
		} else if st.Phase == "field_camp" {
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
		if st.Phase == "summary" {
			st = s.ContinueAfterSummary()
		}
	}

	ep := chronicle.BuildEpitaph(s.World, s.World.Nations["ardasha"])
	for _, r := range ep.Rows {
		if r.Label == "People" && r.Then != "2.30M" {
			t.Errorf("Ardasha starting People = %q, want 2.30M", r.Then)
		}
	}
	if len(ep.Moments) < 2 {
		t.Fatalf("expected multiple memorable moments across a war-filled Ardasha reign, got %q (chronicle=%q)", ep.Moments, s.World.Chronicle)
	}
	// Verify distinct years are represented.
	years := map[string]bool{}
	for _, m := range ep.Moments {
		if idx := strings.Index(m, ":"); idx > 0 {
			years[m[:idx]] = true
		}
	}
	if len(years) < 2 {
		t.Errorf("expected moments from multiple years, got %q", ep.Moments)
	}
}
