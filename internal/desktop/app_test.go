package desktop

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"kalyria/internal/game"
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

func assertNoDuplicateMnemonics(t *testing.T, where string, sc Screen) {
	t.Helper()
	mnem := map[rune][]string{}
	scan := func(lbl string) {
		s := strings.ReplaceAll(lbl, "&&", "")
		for i := 0; i < len(s)-1; i++ {
			if s[i] == '&' && s[i+1] != ' ' {
				ch := rune(strings.ToLower(s[i+1 : i+2])[0])
				mnem[ch] = append(mnem[ch], lbl)
				break
			}
		}
	}
	if sc.CanBack {
		bl := sc.BackLabel
		if bl == "" {
			bl = "&Back"
		}
		scan(bl)
	}
	if sc.PrimaryAction != "" {
		scan(sc.PrimaryLabel)
	}
	for _, w := range sc.Widgets {
		switch w.Kind {
		case WidgetButton, WidgetCheckBox, WidgetTextInput:
			scan(w.Label)
		case WidgetRadioGroup:
			for _, opt := range w.Options {
				scan(opt.Label)
			}
		}
	}
	for ch, lbls := range mnem {
		if len(lbls) > 1 {
			t.Errorf("%s: duplicate Alt+%c mnemonic on %v", where, ch, lbls)
		}
	}
}

func TestDesktopEngineContractsAndAlerts(t *testing.T) {
	seed := int64(4242)

	// 1. All radio options across doors & nations succeed without engine error, and mnemonics never collide.
	for _, nation := range []string{"thalassos", "orestia", "ardasha", "solyma"} {
		app, err := NewApp(t.TempDir(), "", &seed)
		if err != nil {
			t.Fatal(err)
		}
		assertNoDuplicateMnemonics(t, "title", app.Screen())
		app.Dispatch("setup_nation", nation, "")
		app.Dispatch("start_game", "", "")
		if !app.HasUnsavedProgress() {
			t.Errorf("%s: expected HasUnsavedProgress=true after start_game", nation)
		}
		assertNoDuplicateMnemonics(t, nation+"/council", app.Screen())

		for _, sub := range []string{"", "taxes", "land", "works", "slavery", "granary"} {
			app.Dispatch("door", "steward", sub)
			sc := app.Screen()
			assertScreenAccessible(t, nation+"/steward/"+sub, sc)
			assertNoDuplicateMnemonics(t, nation+"/steward/"+sub, sc)
			for _, w := range sc.Widgets {
				if w.Kind == WidgetRadioGroup {
					for _, opt := range w.Options {
						if opt.Disabled {
							continue
						}
						a1, a2 := opt.Value, ""
						if w.Arg != "" {
							a1, a2 = w.Arg, opt.Value
						}
						app.Dispatch(w.Action, a1, a2)
						if fb := app.State().Feedback; fb != nil && !fb.OK {
							t.Errorf("%s steward/%s radio %s=%s failed: %s", nation, sub, w.ID, opt.Value, fb.Message)
						}
					}
				}
			}
		}

		// Scholars
		app.Dispatch("door", "scholars", "")
		assertNoDuplicateMnemonics(t, nation+"/scholars", app.Screen())

		// Marshal -> readiness: short_term & career
		app.Dispatch("door", "marshal", "readiness")
		assertNoDuplicateMnemonics(t, nation+"/marshal/readiness", app.Screen())
		targetTerm := "career"
		if app.State().Player.ServiceTerm == "career" {
			targetTerm = "short_term"
		}
		app.Dispatch("military", "service_term", targetTerm)
		if fb := app.State().Feedback; fb == nil || !fb.OK {
			t.Fatalf("%s service_term=%s failed: %+v", nation, targetTerm, fb)
		}

		// Marshal -> forces: build 5 war-chariots when supported
		app.Dispatch("door", "marshal", "forces")
		scForces := app.Screen()
		assertNoDuplicateMnemonics(t, nation+"/marshal/forces", scForces)
		if app.State().Player.MaxChariots >= 5 && app.State().Player.MaxChariots-app.State().Player.Chariots >= 5 {
			app.Dispatch("military", "build_chariots", "5")
			if fb := app.State().Feedback; fb == nil || !fb.OK {
				t.Errorf("%s build_chariots(5) failed: %+v", nation, fb)
			}
		}

		// Temple: patronize, balanced, restrain all succeed; one-per-year actions disable cleanly
		app.Dispatch("door", "temple", "")
		assertNoDuplicateMnemonics(t, nation+"/temple", app.Screen())
		for _, pol := range []string{"patronize", "balanced", "restrain"} {
			app.Dispatch("religion", "policy", pol)
			if fb := app.State().Feedback; fb == nil || !fb.OK {
				t.Errorf("%s religion policy=%s failed: %+v", nation, pol, fb)
			}
		}
		app.Dispatch("religion", "donate", "")
		if fb := app.State().Feedback; fb == nil || !fb.OK {
			t.Errorf("%s religion donate failed: %+v", nation, fb)
		}
		for _, w := range app.Screen().Widgets {
			if w.Kind == WidgetButton && w.Action == "religion" && w.Arg == "donate" && !w.Disabled {
				t.Errorf("%s temple donate button should be disabled after use", nation)
			}
		}
	}

	// 2. Campaign objectives use valid engine IDs & overseas draft auto-assigns sufficient ships
	{
		app, _ := NewApp(t.TempDir(), "", &seed)
		app.Dispatch("setup_nation", "thalassos", "")
		app.Dispatch("start_game", "", "")
		app.Dispatch("door", "marshal", "campaigns")
		app.Dispatch("camp_objective", "conquer_border", "")
		app.Dispatch("launch_campaign", "", "")
		if fb := app.State().Feedback; fb == nil || !fb.OK {
			t.Fatalf("Thalassos overseas conquer_border campaign failed: %+v", fb)
		}
		if len(app.State().Player.MyCampaigns) == 0 || app.State().Player.MyCampaigns[0].Objective != "conquer_border" {
			t.Fatalf("expected stored objective conquer_border, got %+v", app.State().Player.MyCampaigns)
		}
	}

	// 3. Briefing link Page="field" routes to Marshal Campaigns (not War Room hub)
	{
		app, _ := NewApp(t.TempDir(), "", &seed)
		app.Dispatch("setup_nation", "orestia", "")
		app.Dispatch("start_game", "", "")
		app.Dispatch("door", "marshal", "field")
		if !strings.Contains(app.Screen().Title, "Campaign") {
			t.Errorf("expected briefing door=marshal page=field to open Campaigns, got %q", app.Screen().Title)
		}
	}

	// 4. Call Out Militia via desktop Dispatch succeeds & uses capital cap for besiege_capital
	{
		app, _ := NewApp(t.TempDir(), "", &seed)
		app.Dispatch("setup_nation", "orestia", "")
		app.Dispatch("start_game", "", "")
		// Launch an AI besiege_capital campaign against Orestia
		w := app.World()
		w.Wars = append(w.Wars, game.MakePair("kratos", "orestia"))
		w.Campaigns = append(w.Campaigns, &game.Campaign{
			ID:              "test_siege",
			AttackerID:      "kratos",
			DefenderID:      "orestia",
			Objective:       "besiege_capital",
			TroopsCommitted: 5000,
			Terrain:         "pass",
			DistanceYears:   1,
		})
		app.Refresh()

		// Marshal Hub should show emergency militia threat alert button
		app.Dispatch("door", "marshal", "")
		foundHubAlert := false
		for _, wdg := range app.Screen().Widgets {
			if wdg.Kind == WidgetButton && strings.Contains(wdg.Label, "INVASION THREAT") {
				foundHubAlert = true
			}
		}
		if !foundHubAlert {
			t.Errorf("expected INVASION THREAT militia button on Marshal Hub")
		}

		// Readiness should show capital cap and succeed when calling out militia
		app.Dispatch("door", "marshal", "readiness")
		capMax := app.State().Player.MilitiaCapCapital.MaxTroops
		app.Dispatch("military", "raise_militia", fmt.Sprintf("%d", capMax))
		if fb := app.State().Feedback; fb == nil || !fb.OK {
			t.Fatalf("raise_militia via desktop failed: %+v", fb)
		}
	}

	// 5. Blockade sortie enabled at HomeFleet >= 4 even when < BlockadeShipsNeeded
	{
		app, _ := NewApp(t.TempDir(), "", &seed)
		app.Dispatch("setup_nation", "solyma", "")
		app.Dispatch("start_game", "", "")
		w := app.World()
		w.Wars = append(w.Wars, game.MakePair("thalassos", "solyma"))
		w.Nations["solyma"].Fleet = 10
		w.Nations["thalassos"].Fleet = 65
		app.Refresh()
		app.Dispatch("door", "marshal", "forces")
		foundEnabledSortie := false
		for _, wdg := range app.Screen().Widgets {
			if wdg.Action == "military" && wdg.Arg == "break_blockade" && !wdg.Disabled {
				foundEnabledSortie = true
			}
		}
		if !foundEnabledSortie {
			t.Errorf("expected break_blockade button to be enabled with HomeFleet=10 >= 4")
		}
	}

	// 6. Envoys: cancel_trade requires two clicks; wartime gift is available
	{
		app, _ := NewApp(t.TempDir(), "", &seed)
		app.Dispatch("setup_nation", "orestia", "")
		app.Dispatch("start_game", "", "")
		// Find a trade partner
		var partner string
		for _, n := range app.State().Nations {
			if !n.IsPlayer && n.HasTrade {
				partner = n.ID
				break
			}
		}
		if partner != "" {
			app.Dispatch("door", "envoys", partner)
			app.Dispatch("diplomacy", partner, "cancel_trade")
			if !app.nationByID(partner).HasTrade {
				t.Errorf("cancel_trade should require two-click confirmation")
			}
			app.Dispatch("diplomacy", partner, "cancel_trade")
			if app.nationByID(partner).HasTrade {
				t.Errorf("second cancel_trade click should end the trade pact")
			}
		}
		// Declare war (2 clicks) and verify wartime gift button is present
		app.Dispatch("door", "envoys", "kratos")
		app.Dispatch("diplomacy", "kratos", "declare_war")
		app.Dispatch("diplomacy", "kratos", "declare_war")
		hasWarGift := false
		for _, wdg := range app.Screen().Widgets {
			if wdg.Action == "diplomacy" && wdg.Secondary == "gift" {
				hasWarGift = true
			}
		}
		if !hasWarGift {
			t.Errorf("expected wartime Gift button in Envoys -> Audience while at war")
		}
	}

	// 7. Save clears unsaved progress flag
	{
		app, _ := NewApp(t.TempDir(), "", &seed)
		app.Dispatch("setup_nation", "orestia", "")
		app.Dispatch("start_game", "", "")
		if !app.HasUnsavedProgress() {
			t.Errorf("expected unsaved progress before saving")
		}
		app.Dispatch("overlay", "save", "")
		app.Dispatch("save_filename", "orestia_check.json", "")
		app.Dispatch("save_copy", "", "")
		if app.HasUnsavedProgress() {
			t.Errorf("expected HasUnsavedProgress=false immediately after saving")
		}
	}
}

func TestDesktopSundialWarningsAndDispatches(t *testing.T) {
	seed := int64(5)
	app, err := NewApp(t.TempDir(), "", &seed)
	if err != nil {
		t.Fatal(err)
	}
	app.SetInteractive(true)
	app.Dispatch("setup_nation", "orestia", "")
	app.Dispatch("start_game", "", "")

	// 1. Sundial scene renders and rasterizes cleanly across all 4 seasons.
	for season := range 4 {
		sc := app.SundialScreen(1, season, season*3+1, "")
		assertScreenAccessible(t, fmt.Sprintf("sundial/%d", season), sc)
		assertNoDuplicateMnemonics(t, fmt.Sprintf("sundial/%d", season), sc)
		img, err := sc.PictureImage(420, 220)
		if err != nil || img == nil || img.Bounds().Dx() != 420 {
			t.Fatalf("sundial season %d rasterize failed: img=%v err=%v", season, img, err)
		}
	}

	// 2. Pre-end-year warning intercepts end_year when a critical crisis exists.
	app.World().Nations["orestia"].General.Loyalty = 20
	app.Refresh()
	app.Dispatch("end_year", "", "")
	scWarn := app.Screen()
	if !strings.Contains(scWarn.Title, "Before the Council Rises") {
		t.Fatalf("expected pre-end-year warning overlay, got screen %q", scWarn.Title)
	}
	assertScreenAccessible(t, "end_year_warn", scWarn)
	assertNoDuplicateMnemonics(t, "end_year_warn", scWarn)

	// Dismiss back to council, restore loyalty, launch battle led by ruler, and verify round dispatch + battle aftermath dispatch.
	app.Dispatch("back", "", "")
	app.World().Nations["orestia"].General.Loyalty = 85
	app.Refresh()
	if st := app.Session.LaunchCampaign("kratos", "conquer_border", 5000, 0, true, "", false); !st.Feedback.OK {
		t.Fatalf("launch failed: %s", st.Feedback.Message)
	}
	app.Refresh()
	app.Dispatch("confirm_end_year", "", "")

	sawRoundDispatch := false
	sawBattleAftermath := false
	for guard := 0; guard < 40; guard++ {
		if app.HasPendingDispatch() {
			scDisp := app.Screen()
			assertScreenAccessible(t, "battle_dispatch", scDisp)
			assertNoDuplicateMnemonics(t, "battle_dispatch", scDisp)
			sawBattleAftermath = true
			app.Dispatch("next_dispatch", "", "")
			continue
		}
		if app.State().Phase != "prompt" {
			break
		}
		pr := app.State().PendingPrompt
		if pr.Kind == "tactic" && pr.RoundNum >= 2 {
			scTac := app.Screen()
			for _, w := range scTac.Widgets {
				if w.Kind == WidgetAlert && strings.Contains(w.Label, "Field Dispatch") {
					sawRoundDispatch = true
				}
			}
		}
		switch pr.Kind {
		case "tactic":
			app.Dispatch("prompt_tactic", pr.AdvisedTactic, "")
		case "militia":
			app.Dispatch("prompt_militia", "0", "")
		default:
			app.Dispatch("prompt_bool", "false", "")
		}
	}
	if app.HasPendingDispatch() {
		scDisp := app.Screen()
		assertScreenAccessible(t, "battle_dispatch_end", scDisp)
		assertNoDuplicateMnemonics(t, "battle_dispatch_end", scDisp)
		sawBattleAftermath = true
		app.Dispatch("next_dispatch", "", "")
	}
	if !sawRoundDispatch {
		t.Errorf("expected round-by-round Field Dispatch alert on Round 2+ of tactic prompt")
	}
	if !sawBattleAftermath {
		t.Errorf("expected immediate Battle Dispatch aftermath screen after player-commanded battle")
	}
}

func TestDesktopArdashaPopulationFormatting(t *testing.T) {
	saveDir := t.TempDir()
	seed := int64(42)
	app, err := NewApp(saveDir, "", &seed)
	if err != nil {
		t.Fatal(err)
	}
	app.Dispatch("setup_nation", "ardasha", "")
	scTitle := app.Screen()
	for _, w := range scTitle.Widgets {
		if strings.Contains(w.Text, "2300K") || strings.Contains(w.Label, "2300K") {
			t.Errorf("title screen still shows 2300K: %+v", w)
		}
		for _, opt := range w.Options {
			if strings.Contains(opt.Label, "2300K") {
				t.Errorf("nation selector still shows 2300K: %q", opt.Label)
			}
		}
	}

	app.Dispatch("start_game", "", "")
	scCouncil := app.Screen()
	if strings.Contains(scCouncil.StatusBar, "2300K") || !strings.Contains(scCouncil.StatusBar, "Pop: 2.30M") {
		t.Errorf("status bar population = %q, want Pop: 2.30M", scCouncil.StatusBar)
	}

	app.Dispatch("overlay", "overview", "")
	scOverview := app.Screen()
	foundPop := false
	for _, w := range scOverview.Widgets {
		if strings.Contains(w.Text, "2300K") || strings.Contains(w.Text, "1080K") {
			t.Errorf("overview still shows raw thousands-of-thousands: %q", w.Text)
		}
		if strings.Contains(w.Text, "Population: 2.30M (Smallholders 1.08M") {
			foundPop = true
		}
	}
	if !foundPop {
		t.Errorf("expected formatted Population: 2.30M (Smallholders 1.08M...) in overview")
	}
}
