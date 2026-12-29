package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"kalyria/internal/game"
	"kalyria/internal/web"
)

// The terminal and the browser are two faces of one game. This test plays the same chronicle
// through each, giving the same answer to every question, and requires the two worlds to come out
// identical: same realms, same wars, same treasuries, same chronicle.
//
// The answers: accept every envoy's proposal, call out the whole militia, stay in the capital,
// refuse foreign armies passage, and follow the general's advice in battle.
func TestTerminalAndBrowserPlayTheSameGame(t *testing.T) {
	const years = 14
	for _, seed := range []int64{11, 42} {
		terminal := playInTerminal(t, seed, years)
		browser := playInBrowser(t, seed, years)
		if !bytes.Equal(terminal, browser) {
			tl, bl := strings.Split(string(terminal), "\n"), strings.Split(string(browser), "\n")
			for i := 0; i < len(tl) && i < len(bl); i++ {
				if tl[i] != bl[i] {
					t.Fatalf("seed %d: after %d years the two worlds differ, first at line %d:\n  terminal: %s\n  browser:  %s",
						seed, years, i+1, strings.TrimSpace(tl[i]), strings.TrimSpace(bl[i]))
				}
			}
			t.Fatalf("seed %d: after %d years the two worlds differ in length (%d vs %d lines)", seed, years, len(tl), len(bl))
		}
	}
}

func saveBytes(t *testing.T, w *game.WorldState) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world.json")
	if _, err := game.SaveWorld(w, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

var advisedTactic = regexp.MustCompile(`advises \[(\d+)\]`)

func playInTerminal(t *testing.T, seed int64, years int) []byte {
	t.Helper()
	var out bytes.Buffer
	var c *CLI
	var saved []byte
	titleVisits := 0
	answer := func(prompt string) (string, bool) {
		switch {
		case strings.Contains(prompt, "Select option"):
			titleVisits++
			if titleVisits > 1 {
				return "q", true
			}
			return "1", true
		case strings.Contains(prompt, "Pick a civilization"):
			return "2", true // Orestia
		case strings.Contains(prompt, "Select doctrine"):
			return "", true // its native tradition
		case strings.Contains(prompt, "Council order"):
			if c.World.Year > years || c.World.GameOver {
				if saved == nil {
					saved = saveBytes(t, c.World)
				}
				return "q", true
			}
			return "0", true
		case strings.Contains(prompt, "Your answer (y / n)"):
			return "y", true
		case strings.Contains(prompt, "Raise emergency home militia"):
			return "y", true
		case strings.Contains(prompt, "visit the battlefield"):
			return "n", true
		case strings.Contains(prompt, "military passage"):
			return "n", true
		case strings.Contains(prompt, "tactic"):
			all := advisedTactic.FindAllStringSubmatch(out.String(), -1)
			if len(all) == 0 {
				t.Fatalf("no advised tactic on screen before prompt %q", prompt)
			}
			return all[len(all)-1][1], true
		case strings.Contains(prompt, "Save"), strings.Contains(prompt, "save"):
			return "n", true
		}
		return "", true
	}
	tmp := t.TempDir()
	c = New(Config{UseColor: false, SaveDir: tmp, MapDir: tmp, Out: &out, PromptFn: answer})
	c.Run("", &seed)
	if saved == nil {
		if c.World == nil {
			t.Fatalf("the terminal game ended without a world; last output:\n%s", tail(out.String(), 1500))
		}
		saved = saveBytes(t, c.World) // the chronicle ended before the last year was reached
	}
	if c.World.Year < 6 && !c.World.GameOver {
		t.Fatalf("the terminal game stopped in year %d; last output:\n%s", c.World.Year, tail(out.String(), 1500))
	}
	return saved
}

func playInBrowser(t *testing.T, seed int64, years int) []byte {
	t.Helper()
	tmp := t.TempDir()
	s, err := web.NewGameSession(tmp, tmp, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	st := s.StartNewGame("orestia", "roman", &seed)
	for s.World.Year <= years && st.Phase == "council" {
		st = s.EndYear()
		for guard := 0; st.Phase == "prompt" && guard < 200; guard++ {
			pr := st.PendingPrompt
			switch pr.Kind {
			case "envoy":
				st = s.RespondPrompt(true, 0, "")
			case "militia":
				st = s.RespondPrompt(false, pr.MilitiaMax, "")
			case "tactic":
				st = s.RespondPrompt(false, 0, pr.AdvisedTactic)
			default: // visit, post_visit, transit: no
				st = s.RespondPrompt(false, 0, "")
			}
		}
		if st.Phase != "summary" {
			t.Fatalf("browser game: expected the year to end in a summary, got %q", st.Phase)
		}
		st = s.ContinueAfterSummary()
	}
	return saveBytes(t, s.World)
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// Every order that can be given in the council must be available in both, and do exactly the same.
// Each step gives one order through the browser's session and through the terminal's menus.
func TestEveryCouncilOrderWorksInBothAlike(t *testing.T) {
	orders := []struct {
		name string
		web  func(s *web.GameSession)
		keys []string // at the council menu, coming back to it
	}{
		{"tax", func(s *web.GameSession) { s.SetDomesticPolicy("tax_level", "low") }, []string{"1", "1", "1", "0"}},
		{"land", func(s *web.GameSession) { s.SetDomesticPolicy("land_policy", "fallow_restoration") }, []string{"1", "2", "4", "0"}},
		{"land urban crafts", func(s *web.GameSession) { s.SetDomesticPolicy("land_policy", "urban_crafts") }, []string{"1", "2", "5", "0"}},
		{"works", func(s *web.GameSession) { s.SetDomesticPolicy("capital_stance", "maintain") }, []string{"1", "3", "1", "2", "0", "0"}},
		{"works focus", func(s *web.GameSession) { s.SetDomesticPolicy("works_focus", "aqueducts") }, []string{"1", "3", "2", "4", "0", "0"}},
		{"commission work", func(s *web.GameSession) { s.DomesticAction("commission_work", "aqueducts") }, []string{"1", "3", "4", "3", "0", "0"}},
		{"repairs", func(s *web.GameSession) { s.DomesticAction("repairs") }, []string{"1", "3", "3", "0", "0"}},
		{"slavery", func(s *web.GameSession) { s.SetDomesticPolicy("slavery_policy", "restrict_manumit") }, []string{"1", "4", "3", "0"}},
		{"coin", func(s *web.GameSession) { s.SetDomesticPolicy("coin_policy", "mild_debase") }, []string{"1", "5", "2", "0"}},
		{"grain", func(s *web.GameSession) { s.BuyGrain(20) }, []string{"1", "6", "20", "0"}},
		{"sell grain", func(s *web.GameSession) { s.SellGrain(20) }, []string{"1", "10", "20", "0"}},
		{"build granaries", func(s *web.GameSession) { s.DomesticAction("build_granaries") }, []string{"1", "11", "0"}},
		{"farmland", func(s *web.GameSession) { s.DomesticAction("ag_invest") }, []string{"1", "7", "0"}},
		{"festival", func(s *web.GameSession) { s.DomesticAction("festival") }, []string{"1", "8", "0"}},
		{"free prisoners", func(s *web.GameSession) { s.DomesticAction("free_prisoners") }, []string{"1", "9", "3", "0", "0"}},
		{"enslave prisoners", func(s *web.GameSession) { s.DomesticAction("enslave_prisoners") }, []string{"1", "9", "2", "0", "0"}},
		{"free slaves", func(s *web.GameSession) { s.DomesticAction("manumit_slaves") }, []string{"1", "9", "4", "0", "0"}},
		{"captives", func(s *web.GameSession) { s.SetDomesticPolicy("captive_policy", "hold_prisoners") }, []string{"1", "9", "1", "2", "0", "0"}},
		{"study", func(s *web.GameSession) { s.SetTech("civic", "") }, []string{"2", "1", "3", "0"}},
		{"patronage", func(s *web.GameSession) { s.SetTech("", "generous") }, []string{"2", "2", "3", "0"}},
		{"recruit", func(s *web.GameSession) { s.MilitaryAction("recruit", 1000, "") }, []string{"3", "1", "1000", "0"}},
		{"dismiss", func(s *web.GameSession) { s.MilitaryAction("disband", 500, "") }, []string{"3", "2", "500", "0"}},
		{"recruit cavalry", func(s *web.GameSession) { s.MilitaryAction("recruit_cavalry", 250, "") }, []string{"3", "10", "1", "250", "0", "0"}},
		{"disband cavalry", func(s *web.GameSession) { s.MilitaryAction("disband_cavalry", 250, "") }, []string{"3", "10", "2", "250", "0", "0"}},
		{"build chariots", func(s *web.GameSession) { s.MilitaryAction("build_chariots", 5, "") }, []string{"3", "10", "3", "5", "0", "0"}},
		{"disband chariots", func(s *web.GameSession) { s.MilitaryAction("disband_chariots", 5, "") }, []string{"3", "10", "4", "5", "0", "0"}},
		{"ships", func(s *web.GameSession) { s.MilitaryAction("build_ships", 5, "") }, []string{"3", "3", "5", "0"}},
		{"break blockade", func(s *web.GameSession) { s.MilitaryAction("break_blockade", 0, "") }, []string{"3", "b", "0"}},
		{"drill", func(s *web.GameSession) { s.MilitaryAction("drill", 0, "") }, []string{"3", "4", "1", "0"}},
		{"walls", func(s *web.GameSession) { s.MilitaryAction("fortify", 0, "") }, []string{"3", "4", "2", "0"}},
		{"service", func(s *web.GameSession) { s.MilitaryAction("service_term", 0, "career") }, []string{"3", "9", "2", "0"}},
		{"deputy", func(s *web.GameSession) { s.MilitaryAction("appoint_deputy", 1, "") }, []string{"3", "7", "1", "2", "0"}},
		{"general", func(s *web.GameSession) { s.MilitaryAction("appoint_general", 1, "") }, []string{"3", "7", "2", "2", "0"}},
		{"reward general", func(s *web.GameSession) { s.MilitaryAction("reward_general", 0, "") }, []string{"3", "7", "3", "0"}},
		{"reward deputy", func(s *web.GameSession) { s.MilitaryAction("reward_deputy", 0, "") }, []string{"3", "7", "4", "0"}},
		{"reform", func(s *web.GameSession) { s.MilitaryAction("reform", 0, "athenian") }, []string{"3", "6", "1", "0"}},
		{"militia", func(s *web.GameSession) { s.MilitaryAction("raise_militia", 400, "") }, []string{"3", "m", "400", "0"}},
		{"gift", func(s *web.GameSession) { s.DiplomacyAction("veldria", "gift") }, []string{"4", "5", "1", "0"}},
		{"trade", func(s *web.GameSession) { s.DiplomacyAction("veldria", "trade") }, []string{"4", "5", "2", "0"}},
		{"cancel trade", func(s *web.GameSession) { s.DiplomacyAction("veldria", "cancel_trade") }, []string{"4", "5", "2", "y", "0"}},
		{"alliance", func(s *web.GameSession) { s.DiplomacyAction("veldria", "alliance") }, []string{"4", "5", "3", "0"}},
		{"spies", func(s *web.GameSession) { s.CovertAction("solyma", game.CovertOpOrder[0], "") }, []string{"4", "6", "7", "1", "0"}},
		{"faith abroad", func(s *web.GameSession) { s.CovertAction("kratos", "spread_faith", "") }, []string{"4", "2", "7", "SPREAD", "0"}},
		{"exchange", func(s *web.GameSession) { s.PrisonerExchange("ardasha", game.PrisonerExchangeOrder[0]) }, []string{"4", "3", "8", "1", "0"}},
		{"peace", func(s *web.GameSession) { s.DiplomacyAction("ardasha", "peace") }, []string{"4", "3", "5", "0"}},
		{"paid peace", func(s *web.GameSession) { s.DiplomacyAction("ardasha", "peace_indemnity") }, []string{"4", "3", "6", "0"}},
		{"priests' policy", func(s *web.GameSession) { s.ReligionAction("policy", "restrain", false) }, []string{"8", "1", "3", "0"}},
		{"priests' request", func(s *web.GameSession) { s.ReligionAction("answer_request", "", true) }, []string{"8", "2", "y", "0"}},
		{"donate", func(s *web.GameSession) { s.ReligionAction("donate", "", false) }, []string{"8", "3", "0"}},
		{"temple", func(s *web.GameSession) { s.ReligionAction("project", "", false) }, []string{"8", "4", "0"}},
		{"rites", func(s *web.GameSession) { s.ReligionAction("rites", "", false) }, []string{"8", "5", "0"}},
		{"missionaries", func(s *web.GameSession) { s.ReligionAction("missionary", "", false) }, []string{"8", "6", "0"}},
		{"campaign", func(s *web.GameSession) { s.LaunchCampaign("kratos", "raid", 2000, 0, false, "", false) }, []string{"3", "5", "2", "1", "2000", "n", "0"}},
		{"campaign supply", func(s *web.GameSession) {
			s.MilitaryAction("campaign_supply", 0, s.World.Campaigns[len(s.World.Campaigns)-1].ID+":forage")
		}, []string{"3", "s", "1", "2", "0"}},
		{"recall", func(s *web.GameSession) {
			s.MilitaryAction("recall_campaign", 0, s.World.Campaigns[len(s.World.Campaigns)-1].ID)
		}, []string{"3", "8", "1", "0"}},
		{"campaign from audience", func(s *web.GameSession) { s.LaunchCampaign("thalassos", "raid", 1500, 15, true, "", false) }, []string{"4", "1", "m", "1", "1500", "15", "y", "0"}},
		{"new state faith", func(s *web.GameSession) { s.ReligionAction("adopt", "FAITH", false) }, []string{"8", "7", "1", "0"}},
		{"war", func(s *web.GameSession) { s.DiplomacyAction("solyma", "declare_war") }, []string{"4", "6", "4", "y", "0"}},
	}

	tmp := t.TempDir()
	w, err := game.CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	// A rich realm with a war, captives on both sides, an invader at the border, a request from the
	// priests and a strong minority faith, so that every order has something to act on.
	p := w.Nations["orestia"]
	p.Treasury, p.GrainStores, p.StandingTroops = 5000, 120, 6000
	p.Fleet = 15
	p.Tech.Mechanics = 1
	w.Nations["ardasha"].Fleet = 45
	w.Wars = append(w.Wars, game.MakePair("orestia", "ardasha"))
	w.Campaigns = append(w.Campaigns, &game.Campaign{ID: "C90", AttackerID: "ardasha", DefenderID: "orestia", Objective: "conquer_border", TroopsCommitted: 4000, DistanceYears: 1, Terrain: "plain", GeneralName: "Artabanes", SupplyLevel: 100})
	w.CaptureMilitary("ardasha", "orestia", 600)
	w.CaptureMilitary("orestia", "ardasha", 800)
	p.Religion.PendingRequest = &game.ReligiousRequest{Kind: "donation", Title: "Offering", CoinCost: 40, YearsLeft: 2}
	minority := w.Nations["veldria"].Religion.StateReligionID
	p.Religion.FaithShares = map[string]float64{p.Religion.StateReligionID: 0.6, minority: 0.4}
	start := filepath.Join(tmp, "start.json")
	if _, err := game.SaveWorld(w, start); err != nil {
		t.Fatal(err)
	}

	session, err := web.NewGameSession(tmp, tmp, start, nil)
	if err != nil {
		t.Fatal(err)
	}
	tw, err := game.LoadWorld(start)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range orders {
		before := saveBytes(t, session.World)
		if o.name == "new state faith" {
			session.ReligionAction("adopt", minority, false)
		} else {
			o.web(session)
		}
		browser := saveBytes(t, session.World)
		if bytes.Equal(before, browser) && !strings.Contains("free prisoners free slaves enslave prisoners exchange peace alliance", o.name) {
			t.Errorf("%s: the order did nothing in the browser: %+v", o.name, session.Feedback)
		}

		var out bytes.Buffer
		keys := append(append([]string{}, o.keys...), "0")
		c := New(Config{SaveDir: tmp, MapDir: tmp, Out: &out, PromptFn: func(prompt string) (string, bool) {
			if len(keys) == 0 {
				t.Fatalf("%s: the terminal wants more keys at %q\n%s", o.name, prompt, tail(out.String(), 1500))
			}
			k := keys[0]
			keys = keys[1:]
			if k == "SPREAD" {
				for i, id := range game.CovertOpOrder {
					if id == "spread_faith" {
						k = strconv.Itoa(i + 1)
					}
				}
			}
			return k, true
		}})
		c.World = tw
		if got := c.capitalCouncilMenu(tw, tw.Nations["orestia"]); got != "advance" || len(keys) != 0 {
			t.Fatalf("%s: the terminal came back with %q and %d keys unused\n%s", o.name, got, len(keys), tail(out.String(), 1500))
		}
		if terminal := saveBytes(t, tw); !bytes.Equal(terminal, browser) {
			tl, bl := strings.Split(string(terminal), "\n"), strings.Split(string(browser), "\n")
			for i := 0; i < min(len(tl), len(bl)); i++ {
				if tl[i] != bl[i] {
					t.Fatalf("%s: the worlds differ at line %d:\n  terminal: %s\n  browser:  %s\n%s", o.name, i+1, strings.TrimSpace(tl[i]), strings.TrimSpace(bl[i]), tail(out.String(), 900))
				}
			}
			t.Fatalf("%s: the worlds differ in length\n%s", o.name, tail(out.String(), 900))
		}
	}
}
