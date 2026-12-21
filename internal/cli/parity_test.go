package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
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
