package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kalyria/internal/chronicle"
	"kalyria/internal/game"
)

func scriptedPrompt(inputs []string, fallback string) func(string) (string, bool) {
	idx := 0
	return func(prompt string) (string, bool) {
		if strings.Contains(prompt, "Press Enter") {
			return "", true
		}
		if idx < len(inputs) {
			v := inputs[idx]
			idx++
			return v, true
		}
		return fallback, true
	}
}

func TestScriptedCLISession(t *testing.T) {
	tmp := t.TempDir()
	var buf bytes.Buffer
	seed := int64(42)
	app := New(Config{
		UseColor: false,
		SaveDir:  filepath.Join(tmp, "saves"),
		MapDir:   filepath.Join(tmp, "maps"),
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"1", "2", "", "5", "0", "q", "n"}, "q"),
	})
	app.Run("", &seed)

	out := buf.String()
	for _, want := range []string{"KALYRIA: CHRONICLES OF THE LONG DESCENT", "YEAR 1", "CHRONICLE OF YEAR 1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q", want)
		}
	}
	if _, err := os.Stat(filepath.Join(tmp, "maps", "kalyria_map.svg")); err != nil {
		t.Fatalf("expected SVG map generated: %v", err)
	}
}

func TestCLIMarchingOutYearOneKeepsPlayerDomesticPolicy(t *testing.T) {
	tmp := t.TempDir()
	var buf bytes.Buffer
	seed := int64(42)
	inputs := []string{
		"1", "2", "",
		"1", "1", "1", "0", // Domestic -> Tax -> Low -> Back
		"3", "5", "2", "1", "3000", "y", "0", // Military -> Launch vs Kratos -> Raid -> 3000 -> March y -> Back
		"0", // End Year 1
	}
	idx := 0
	app := New(Config{
		UseColor: false,
		SaveDir:  filepath.Join(tmp, "saves"),
		MapDir:   filepath.Join(tmp, "maps"),
		Out:      &buf,
		PromptFn: func(prompt string) (string, bool) {
			if strings.Contains(prompt, "Choose Round") {
				return "4", true
			}
			if strings.Contains(prompt, "Save before quitting") {
				return "n", true
			}
			if idx < len(inputs) {
				v := inputs[idx]
				idx++
				return v, true
			}
			return "q", true
		},
	})
	app.Run("", &seed)

	if app.World == nil {
		t.Fatalf("expected world initialized")
	}
	if app.World.Nations["orestia"].Policy.TaxLevel != "low" {
		t.Fatalf("deputy wrongly overwrote year 1 tax policy: got %s", app.World.Nations["orestia"].Policy.TaxLevel)
	}
	if app.World.Year != 2 {
		t.Fatalf("expected year 2, got %d", app.World.Year)
	}
}

func TestCLIReloadSaveSwitchesWorldCleanly(t *testing.T) {
	tmp := t.TempDir()
	saved, err := game.CreateNewWorld("veldria", "", 77, 50)
	if err != nil {
		t.Fatal(err)
	}
	saved.Year = 9
	saveFile := filepath.Join(tmp, "saves", "veldria_yr9.json")
	if _, err := game.SaveWorld(saved, saveFile); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	seed := int64(42)
	app := New(Config{
		UseColor: false,
		SaveDir:  filepath.Join(tmp, "saves"),
		MapDir:   filepath.Join(tmp, "maps"),
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"1", "2", "", "7", "2", "1", "q", "n"}, "q"),
	})
	app.Run("", &seed)

	if app.World == nil || app.World.PlayerID != "veldria" || app.World.Year != 9 {
		t.Fatalf("expected reloaded veldria yr 9, got %+v", app.World)
	}
	if !strings.Contains(buf.String(), "YEAR 9") {
		t.Fatalf("expected YEAR 9 in CLI output")
	}
}

func TestCLIMissingLoadFileHandlesErrorGracefully(t *testing.T) {
	tmp := t.TempDir()
	var buf bytes.Buffer
	app := New(Config{
		UseColor: false,
		SaveDir:  filepath.Join(tmp, "saves"),
		MapDir:   filepath.Join(tmp, "maps"),
		Out:      &buf,
	})
	app.Run(filepath.Join(tmp, "does_not_exist.json"), nil)
	if !strings.Contains(buf.String(), "Failed to load save") {
		t.Fatalf("expected graceful error message, got %q", buf.String())
	}
}

func TestCLICovertOperationsMenuFlow(t *testing.T) {
	tmp := t.TempDir()
	var buf bytes.Buffer
	seed := int64(42)
	app := New(Config{
		UseColor: false,
		SaveDir:  filepath.Join(tmp, "saves"),
		MapDir:   filepath.Join(tmp, "maps"),
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"1", "1", "", "4", "4", "7", "1", "0", "q", "n"}, "q"),
	})
	app.Run("", &seed)

	out := buf.String()
	for _, want := range []string{
		"COVERT OPERATIONS & SABOTAGE",
		game.CovertOps["sabotage_forts"].Name,
		game.CovertOps["undermine_alliance"].Name,
		"Active modifiers:",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("covert ops CLI output missing %q", want)
		}
	}
}

func TestCLIBattleAdviceAndTransitAndPrisonerPrompts(t *testing.T) {
	// 1. Battle tactic prompt with general's advice
	var buf bytes.Buffer
	app := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"4"}, "4"),
	})
	orestia := game.BattleSideState{
		NationID:        "orestia",
		Name:            "Orestia",
		DoctrineID:      "roman",
		Troops:          5500,
		InitialTroops:   5500,
		Morale:          65.0,
		Training:        90.0,
		CommanderSkill:  8,
		CommanderTrait:  "Siegecraft",
		CommanderName:   "Marcus Valerios",
		RulerCommanding: true,
		Fortifications:  88.0,
	}
	ardasha := game.BattleSideState{
		NationID:       "ardasha",
		Name:           "Ardasha",
		DoctrineID:     "persian",
		Troops:         7500,
		InitialTroops:  7500,
		Morale:         61.0,
		Training:       60.0,
		CommanderSkill: 7,
		CommanderTrait: "Aggressive",
		CommanderName:  "Artaphernes",
	}
	chosen := app.PromptBattleTactic(orestia, ardasha, "plain", 1, nil)
	if chosen != "shield_wall" {
		t.Fatalf("expected shield_wall, got %s", chosen)
	}
	out := buf.String()
	for _, want := range []string{
		"Gen. Marcus Valerios (Siegecraft, Skill 8/10) advises [4] Defensive Anchor & Entrench:",
		"[advised]",
		"Ardasha's Persian doctrine excels on open plains",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("battle prompt output missing %q\n%s", want, out)
		}
	}

	// 2. Transit prompt
	buf.Reset()
	w, err := game.CreateNewWorld("orestia", "", 55, 50)
	if err != nil {
		t.Fatal(err)
	}
	app2 := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"n"}, "n"),
	})
	app2.World = w
	if app2.PromptTransitRequest("kratos", "ardasha", 5000, false) {
		t.Fatalf("expected transit denied")
	}
	out2 := buf.String()
	if !strings.Contains(out2, "FOREIGN MILITARY PASSAGE REQUEST") || !strings.Contains(out2, "Kratos") || !strings.Contains(out2, "Ardasha") {
		t.Fatalf("unexpected transit prompt output: %s", out2)
	}

	// 3. Prisoner exchange flow
	buf.Reset()
	w3, err := game.CreateNewWorld("orestia", "", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	w3.AddMilitaryPrisoners("orestia", "ardasha", 200)
	w3.AddMilitaryPrisoners("ardasha", "orestia", 200)
	app3 := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"1"}, "0"),
	})
	app3.World = w3
	app3.PrisonerExchangeFlow(w3, w3.Nations["orestia"], w3.Nations["ardasha"], game.NewRNG(1))
	out3 := buf.String()
	if !strings.Contains(out3, "PRISONER EXCHANGE WITH") || !strings.Contains(out3, "PRISONER EXCHANGE COMPLETE") {
		t.Fatalf("unexpected prisoner exchange output: %s", out3)
	}
	if w3.GetMilitaryPrisoners("ardasha", "orestia") != 0 {
		t.Fatalf("expected prisoners cleared after exchange")
	}
}

func TestCLIColorAlignmentAndZeroNetFormatting(t *testing.T) {
	var buf bytes.Buffer
	app := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"4"}, "4"),
	})
	app.Style.On = true // force ANSI styling on non-TTY buffer to verify padding!

	me := game.BattleSideState{NationID: "orestia", Name: "Orestia", DoctrineID: "roman", Troops: 5000, InitialTroops: 5000, Morale: 70, Training: 80, CommanderSkill: 8, CommanderTrait: "Siegecraft", CommanderName: "Marcus"}
	foe := game.BattleSideState{NationID: "kratos", Name: "Kratos", DoctrineID: "spartan", Troops: 5000, InitialTroops: 5000, Morale: 70, Training: 80, CommanderSkill: 8, CommanderTrait: "Inspirational", CommanderName: "Leonydas"}
	app.PromptBattleTactic(me, foe, "plain", 1, nil)

	// Verify ANSI bold wraps the padded 30-char tactic name so "—" aligns across every tactic line
	out := buf.String()
	expected := "\033[1m" + "Advance Heavy Line            " + "\033[0m —"
	if !strings.Contains(out, expected) {
		t.Fatalf("expected ANSI bold to wrap padded 30-char tactic name, got:\n%s", out)
	}

	// Verify tiny negative nets (-0.2) do not render as "-0/yr" in the banner
	buf.Reset()
	app.Style.On = false
	w, err := game.CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	w.Nations["orestia"].LastCoinNet = -0.2
	w.Nations["orestia"].LastGrainNet = -0.3
	app.printBanner(w, w.Nations["orestia"])
	banner := buf.String()
	if strings.Contains(banner, "-0/yr") {
		t.Fatalf("banner should not render negative zero (-0/yr):\n%s", banner)
	}
}

func TestCLIPolishFixesMenusChronicleAndRansom(t *testing.T) {
	// 1. Quiet year summary prints calm message instead of empty block
	var buf bytes.Buffer
	app := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: scriptedPrompt(nil, ""),
	})
	w, err := game.CreateNewWorld("orestia", "macedonian", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	app.World = w
	app.printYearSummary(game.YearSummary{Year: 5}, &chronicle.Story{Headline: "A quiet year"})
	if !strings.Contains(buf.String(), "A calm, uneventful year passed across Kalyria.") {
		t.Fatalf("expected calm quiet-year line, got:\n%s", buf.String())
	}

	// 2. menuTech prints 0% (not -0%) when slave drag is zero
	buf.Reset()
	p := w.Nations["orestia"]
	p.Slaves = 0.0
	app.promptFn = scriptedPrompt([]string{"0"}, "0")
	app.menuTech(p)
	if strings.Contains(buf.String(), "-0%") {
		t.Fatalf("menuTech should not print -0%%:\n%s", buf.String())
	}

	// 3. menuMilitary shows fractional recruit cost, (incl. mercs), "Ruler leading" (never ruler_present=),
	//    and launchCampaignFlow displays [TRUCE Xy] and [ALLY]
	buf.Reset()
	p.StandingTroops = 6000
	p.DoctrineID = "carthaginian" // has MercenaryReliance > 0
	p.CoinPurity = 0.87
	w.Alliances = append(w.Alliances, game.MakePair("orestia", "veldria"))
	w.SetTruce("orestia", "solyma", 3)
	game.LaunchPlayerCampaign(w, "kratos", "raid", 2500, 0, true, "", false)
	// Enter menuMilitary -> [5] Launch Campaign -> [0] cancel -> [0] exit menuMilitary
	app.promptFn = scriptedPrompt([]string{"5", "0", "0"}, "0")
	app.menuMilitary(w, p)
	milOut := buf.String()
	if strings.Contains(milOut, "ruler_present=") {
		t.Fatalf("menuMilitary leaked raw ruler_present=:\n%s", milOut)
	}
	for _, want := range []string{"Ruler leading", "(incl. mercs)", "[TRUCE 3y]", "[ALLY]"} {
		if !strings.Contains(milOut, want) {
			t.Fatalf("menuMilitary missing %q:\n%s", want, milOut)
		}
	}

	// 4. menuDiplomacy shows [9] Demand Victor's Peace when dominating and executes it
	buf.Reset()
	w2, err := game.CreateNewWorld("orestia", "macedonian", 43, 50)
	if err != nil {
		t.Fatal(err)
	}
	w2.Wars = append(w2.Wars, game.MakePair("orestia", "ardasha"))
	w2.Nations["orestia"].StandingTroops = 9000
	w2.Nations["ardasha"].StandingTroops = 900
	w2.Nations["ardasha"].Treasury = 150.0
	w2.Nations["ardasha"].Stability = 40.0
	w2.AddMilitaryPrisoners("orestia", "ardasha", 1000)
	// Select Ardasha ([3] in NationOrder excluding orestia: thalassos=1, kratos=2, ardasha=3)
	app2 := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"3", "9", "0"}, "0"),
	})
	app2.World = w2
	app2.menuDiplomacy(w2, w2.Nations["orestia"])
	dipOut := buf.String()
	if !strings.Contains(dipOut, "[9] Demand Victor's Peace") || !strings.Contains(dipOut, "VICTOR'S PEACE IMPOSED!") {
		t.Fatalf("expected Demand Victor's Peace option and execution, got:\n%s", dipOut)
	}
	if w2.AtWar("orestia", "ardasha") {
		t.Fatalf("expected war ended via CLI [9] Demand Victor's Peace")
	}

	// 5. PrisonerExchangeFlow shows and executes [6] Ransom Captives for Coin
	buf.Reset()
	w3, err := game.CreateNewWorld("orestia", "macedonian", 44, 50)
	if err != nil {
		t.Fatal(err)
	}
	w3.AddMilitaryPrisoners("orestia", "ardasha", 800)
	w3.Nations["ardasha"].Treasury = 200.0
	app3 := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"6"}, "0"),
	})
	app3.World = w3
	app3.PrisonerExchangeFlow(w3, w3.Nations["orestia"], w3.Nations["ardasha"], game.NewRNG(1))
	ranOut := buf.String()
	if !strings.Contains(ranOut, "Ransom Captives for Coin") || !strings.Contains(ranOut, "CAPTIVES RANSOMED!") {
		t.Fatalf("expected Ransom Captives for Coin flow, got:\n%s", ranOut)
	}
	if w3.GetMilitaryPrisoners("orestia", "ardasha") != 0 {
		t.Fatalf("expected prisoners cleared after ransom")
	}

	// 6. showLedger does not emit "+ 24.3k" (extra space between + and digits) or "War hit -0%"
	buf.Reset()
	app3.showLedger(w3, w3.Nations["orestia"])
	ledgerOut := buf.String()
	if plusSpaceRe.MatchString(ledgerOut) {
		t.Fatalf("showLedger should not have space after '+' sign:\n%s", ledgerOut)
	}
	if strings.Contains(ledgerOut, "-0%") {
		t.Fatalf("showLedger should not print -0%%:\n%s", ledgerOut)
	}
}

func TestCLILeaveCancelWorksHighlightAndTruceGuard(t *testing.T) {
	w, err := game.CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Pressing 'c' at leave prompt stays in the game
	var buf bytes.Buffer
	app := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: scriptedPrompt([]string{"c"}, "n"),
	})
	app.World = w
	if got := app.leave(w, "q"); got != "" {
		t.Fatalf("expected leave cancel 'c' to return empty string, got %q", got)
	}

	// 2. printWorks renders r.Highlight (e.g., aqueduct pestilence warning)
	buf.Reset()
	app.printWorks(game.WorksReport{
		State:     "Public works are strained.",
		Weighs:    "Upkeep is heavy.",
		Highlight: "Crowded quarters risk pestilence unless aqueducts expand.",
		Tone:      "warn",
	})
	if !strings.Contains(buf.String(), "pestilence") {
		t.Fatalf("expected printWorks to render Highlight, got:\n%s", buf.String())
	}

	// 3. launchCampaignFlow refuses truce target immediately without extra prompts
	buf.Reset()
	w.SetTruce("orestia", "kratos", 3)
	promptCalls := 0
	app2 := New(Config{
		UseColor: false,
		Out:      &buf,
		PromptFn: func(prompt string) (string, bool) {
			promptCalls++
			return "", true
		},
	})
	app2.World = w
	app2.launchCampaignFlow(w, w.Nations["orestia"], w.Nations["kratos"])
	if promptCalls != 0 {
		t.Fatalf("expected immediate truce refusal with 0 prompts, got %d prompts", promptCalls)
	}
	if !strings.Contains(buf.String(), "Peace Truce") {
		t.Fatalf("expected truce refusal message, got:\n%s", buf.String())
	}
}
