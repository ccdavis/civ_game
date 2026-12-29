package desktop

import (
	"path/filepath"
	"strings"
	"testing"
)

func assertScreenAccessible(t *testing.T, name string, sc Screen) {
	t.Helper()
	if strings.TrimSpace(sc.Title) == "" {
		t.Errorf("%s: empty Title", name)
	}
	if strings.TrimSpace(sc.PictureAlt) == "" {
		t.Errorf("%s: empty PictureAlt for screen readers", name)
	}
	for i, w := range sc.Widgets {
		switch w.Kind {
		case WidgetButton, WidgetCheckBox, WidgetTextInput, WidgetGroup, WidgetReadOnlyBox:
			if strings.TrimSpace(w.Label) == "" {
				t.Errorf("%s: widget[%d] (kind %d) has empty Label", name, i, w.Kind)
			}
		case WidgetRadioGroup:
			if strings.TrimSpace(w.Label) == "" {
				t.Errorf("%s: radio group[%d] has empty Label", name, i)
			}
			if len(w.Options) == 0 {
				t.Errorf("%s: radio group[%d] (%s) has no options", name, i, w.Label)
			}
			for j, opt := range w.Options {
				if strings.TrimSpace(opt.Label) == "" {
					t.Errorf("%s: radio group[%d].Options[%d] has empty Label", name, i, j)
				}
			}
		}
	}
}

func TestDesktopAppFullFlowAndAccessibility(t *testing.T) {
	saveDir := t.TempDir()
	seed := int64(4242)
	app, err := NewApp(saveDir, "", &seed)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}

	// 1. Title screen
	sc := app.Screen()
	assertScreenAccessible(t, "title", sc)
	if !sc.ShowMap {
		t.Errorf("title should show map")
	}
	app.ClickMap("solyma")
	app.Dispatch("setup_ruler", "King Hiram", "")
	app.Dispatch("start_game", "", "")

	if app.State().Phase != "council" {
		t.Fatalf("expected council phase after start_game, got %q", app.State().Phase)
	}
	if app.State().Player.ID != "solyma" {
		t.Fatalf("expected solyma after ClickMap, got %q", app.State().Player.ID)
	}
	if app.State().WorldMeta.RulerName != "King Hiram" {
		t.Fatalf("expected ruler King Hiram, got %q", app.State().WorldMeta.RulerName)
	}

	// 2. Visit Council Hall and every door & subpage, exercising native radio & button controls
	assertScreenAccessible(t, "council", app.Screen())

	for _, sub := range []string{"", "taxes", "land", "works", "slavery", "granary"} {
		app.Dispatch("door", "steward", sub)
		assertScreenAccessible(t, "steward/"+sub, app.Screen())
	}
	// Test policies via radio groups
	app.Dispatch("policy", "land_policy", "urban_crafts")
	if app.State().Player.Policy.LandPolicy != "urban_crafts" {
		t.Fatalf("land_policy did not update to urban_crafts")
	}
	app.Dispatch("policy", "works_focus", "aqueducts")
	if app.State().Player.Policy.WorksFocus != "aqueducts" {
		t.Fatalf("works_focus did not update to aqueducts")
	}

	// Scholars
	app.Dispatch("door", "scholars", "")
	assertScreenAccessible(t, "scholars", app.Screen())
	app.Dispatch("tech_focus", "civic", "")
	app.Dispatch("tech_patronage", "modest", "")
	if app.State().Player.Tech.Focus != "civic" || app.State().Player.Policy.TechPatronage != "modest" {
		t.Fatalf("scholars radio actions failed")
	}

	// Marshal + all subpages + live Campaign Counsel
	for _, sub := range []string{"", "forces", "readiness", "campaigns", "officers"} {
		app.Dispatch("door", "marshal", sub)
		assertScreenAccessible(t, "marshal/"+sub, app.Screen())
	}
	app.Dispatch("camp_ruler", "", "")
	app.Dispatch("launch_campaign", "", "")

	// Envoys + clicking a foreign realm on the map
	app.Dispatch("door", "envoys", "")
	assertScreenAccessible(t, "envoys", app.Screen())
	app.ClickMap("thalassos")
	for _, sub := range []string{"audience", "captives", "spies"} {
		app.Dispatch("sub", sub, "")
		assertScreenAccessible(t, "envoys/thalassos/"+sub, app.Screen())
	}

	// Temple
	app.Dispatch("door", "temple", "")
	assertScreenAccessible(t, "temple", app.Screen())

	// Overlays
	for _, ov := range []string{"overview", "chronicle", "save", "help"} {
		app.Dispatch("overlay", ov, "")
		assertScreenAccessible(t, "overlay/"+ov, app.Screen())
	}

	// Save copy & verify file exists
	app.Dispatch("overlay", "save", "")
	app.Dispatch("save_filename", "solyma_test.json", "")
	app.Dispatch("save_copy", "", "")
	saves := app.ListSaveFiles()
	if len(saves) != 1 || filepath.Base(saves[0]) != "solyma_test.json" {
		t.Fatalf("expected solyma_test.json in saves, got %v", saves)
	}

	// 3. Advance 3 full years, handling any mid-year prompts and field camp cleanly
	for yr := 0; yr < 3; yr++ {
		if app.State().Phase == "council" {
			app.Dispatch("end_year", "", "")
		} else if app.State().Phase == "field_camp" {
			assertScreenAccessible(t, "field_camp", app.Screen())
			app.Dispatch("field_camp", "stay", "")
		}
		for guard := 0; guard < 40 && app.State().Phase == "prompt"; guard++ {
			pr := app.State().PendingPrompt
			assertScreenAccessible(t, "prompt/"+pr.Kind, app.Screen())
			switch pr.Kind {
			case "transit", "envoy", "visit", "post_visit":
				app.Dispatch("prompt_bool", "false", "")
			case "militia":
				app.Dispatch("prompt_militia", "0", "")
			case "tactic":
				app.Dispatch("prompt_tactic", pr.AdvisedTactic, "")
			}
		}
		if app.State().Phase == "summary" {
			assertScreenAccessible(t, "summary", app.Screen())
			app.Dispatch("continue_summary", "", "")
		}
		if app.State().Phase == "gameover" {
			assertScreenAccessible(t, "gameover", app.Screen())
			break
		}
	}

	// 4. Reload saved chronicle from disk
	if err := app.LoadSaveFile(saves[0]); err != nil {
		t.Fatalf("LoadSaveFile: %v", err)
	}
	if app.State().WorldMeta.Year != 1 || app.State().Player.ID != "solyma" {
		t.Fatalf("reloaded state mismatch: year=%d player=%s", app.State().WorldMeta.Year, app.State().Player.ID)
	}
}
