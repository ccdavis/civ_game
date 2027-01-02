//go:build darwin

package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"kalyria/internal/game"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var mainThreadWork = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	codeCh := make(chan int, 1)
	go func() {
		codeCh <- m.Run()
	}()
	for {
		select {
		case fn := <-mainThreadWork:
			fn()
		case code := <-codeCh:
			os.Exit(code)
		}
	}
}

func onMainThread(fn func()) {
	done := make(chan struct{})
	mainThreadWork <- func() {
		defer close(done)
		fn()
	}
	<-done
}

func initMacAppKitForTest(t *testing.T) (objc.Class, objc.Class, objc.Class) {
	t.Helper()
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		t.Fatalf("load Foundation: %v", err)
	}
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		t.Fatalf("load AppKit: %v", err)
	}
	flippedCls, mapCls, ctrlCls, err := registerMacClasses()
	if err != nil {
		t.Fatalf("registerMacClasses: %v", err)
	}
	return flippedCls, mapCls, ctrlCls
}

func TestStripMnemonicPreservesLiteralAmpersand(t *testing.T) {
	cases := [][2]string{
		{"&1. The Steward — Treasury, Land, Public Works, Slavery & Granaries", "1. The Steward — Treasury, Land, Public Works, Slavery & Granaries"},
		{"&Begin Reign", "Begin Reign"},
		{"&Keyboard && Screen-Reader Help", "Keyboard & Screen-Reader Help"},
		{"Records & Realm", "Records & Realm"},
		{"Ruler's &Name (optional)", "Ruler's Name (optional)"},
	}
	for _, tc := range cases {
		if got := stripMnemonic(tc[0]); got != tc[1] {
			t.Errorf("stripMnemonic(%q) = %q, want %q", tc[0], got, tc[1])
		}
	}
}

func captureViewPNG(t *testing.T, view objc.ID, outPath string) {
	t.Helper()
	target := view
	if sup := view.Send(sel("superview")); sup != 0 {
		target = sup
	}
	bounds := objc.Send[nsRect](target, sel("bounds"))
	rep := target.Send(sel("bitmapImageRepForCachingDisplayInRect:"), bounds)
	if rep == 0 {
		t.Fatalf("bitmapImageRepForCachingDisplayInRect returned nil")
	}
	target.Send(sel("cacheDisplayInRect:toBitmapImageRep:"), bounds, rep)
	dict := objc.ID(objc.GetClass("NSDictionary")).Send(sel("dictionary"))
	nsData := rep.Send(sel("representationUsingType:properties:"), uintptr(4), dict)
	if nsData == 0 {
		t.Fatalf("representationUsingType returned nil")
	}
	length := objc.Send[uintptr](nsData, sel("length"))
	ptr := objc.Send[*byte](nsData, sel("bytes"))
	if length == 0 || ptr == nil {
		t.Fatalf("empty PNG data")
	}
	data := unsafe.Slice(ptr, int(length))
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMacUIVisualAndWiringAudit(t *testing.T) {
	onMainThread(func() {
		runMacUIVisualAndWiringAudit(t)
	})
}

func runMacUIVisualAndWiringAudit(t *testing.T) {
	flippedCls, mapCls, ctrlCls := initMacAppKitForTest(t)
	pool := allocInit("NSAutoreleasePool")
	defer pool.Send(sel("drain"))

	seed := int64(4242)
	app, err := NewApp(t.TempDir(), "", &seed)
	if err != nil {
		t.Fatal(err)
	}

	m := &macUI{
		app:         app,
		byTag:       make(map[int64]macBinding),
		textByView:  make(map[objc.ID]macBinding),
		skipConfirm: true,
	}
	activeMacUI = m

	m.nsApp = objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
	m.nsApp.Send(sel("setActivationPolicy:"), int64(1))
	m.controller = allocInitClass(ctrlCls)
	m.nsApp.Send(sel("setDelegate:"), m.controller)

	m.buildMenus()
	m.initFonts()
	m.buildWindow(flippedCls, mapCls)
	m.layoutWindow()
	m.rebuildScreen()

	shotDir := os.Getenv("KALYRIA_SHOT_DIR")
	maybeShot := func(name string) {
		if shotDir != "" {
			captureViewPNG(t, m.contentView, filepath.Join(shotDir, name))
		}
	}

	maybeShot("01_title.png")
	auditMacScreen(t, "title", m)

	// Menus must be disabled on Title screen.
	if objc.Send[bool](m.menuSaveCopy, sel("isEnabled")) {
		t.Errorf("Save Copy menu should be disabled on Title screen")
	}
	if objc.Send[bool](m.menuOverview, sel("isEnabled")) {
		t.Errorf("Overview menu should be disabled on Title screen")
	}
	if objc.Send[bool](m.menuDoors[0], sel("isEnabled")) {
		t.Errorf("Council menu items should be disabled on Title screen")
	}

	// Real KalyriaMapImageView mouseDown: click on Orestia, then back to Thalassos.
	sendRealMapClick(t, m, "orestia")
	if app.setupNation != "orestia" {
		t.Errorf("real map mouseDown on Orestia failed: setupNation=%q", app.setupNation)
	}
	sendRealMapClick(t, m, "thalassos")
	if app.setupNation != "thalassos" {
		t.Errorf("real map mouseDown on Thalassos failed: setupNation=%q", app.setupNation)
	}

	// Click Primary button ("Begin Reign") via real AppKit performClick:.
	m.btnPrim.Send(sel("performClick:"), objc.ID(0))
	if app.State().Phase != "council" {
		t.Fatalf("expected council after clicking Begin Reign, got %q", app.State().Phase)
	}
	if !objc.Send[bool](m.menuSaveCopy, sel("isEnabled")) || !objc.Send[bool](m.menuDoors[0], sel("isEnabled")) {
		t.Errorf("in-game & council menus should be enabled in council phase")
	}
	maybeShot("02_council.png")
	auditMacScreen(t, "council", m)

	// Verify literal '&' preserved in button titles.
	foundStewardAmp := false
	for _, b := range m.byTag {
		if b.action == "door" && b.arg == "steward" {
			title := fromNSString(b.view.Send(sel("title")))
			if !strings.Contains(title, "Slavery & Granaries") {
				t.Errorf("Steward button lost literal '&': %q", title)
			} else {
				foundStewardAmp = true
			}
		}
	}
	if !foundStewardAmp {
		t.Errorf("Steward button not found")
	}

	// Steward -> Public Works.
	clickMacControlContaining(t, m, "The Steward")
	maybeShot("03_steward.png")
	auditMacScreen(t, "steward", m)

	clickMacControlContaining(t, m, "Public Works & Civic Maintenance")
	maybeShot("04_works.png")
	auditMacScreen(t, "works", m)

	// Scroll position preserved on same-screen radio click, reset to 0 on navigation.
	m.docView.Send(sel("scrollPoint:"), nsPoint{X: 0, Y: 120})
	clickMacControlContaining(t, m, "Roads & Bridges")
	clipOrigin := objc.Send[nsRect](m.scrollVw.Send(sel("contentView")), sel("bounds")).Origin
	if clipOrigin.Y < 50 {
		t.Errorf("expected scroll position preserved on same-screen radio click, got Y=%.1f", clipOrigin.Y)
	}

	m.btnBack.Send(sel("performClick:"), objc.ID(0))
	m.btnBack.Send(sel("performClick:"), objc.ID(0))
	clickMacControlContaining(t, m, "The Marshal")
	clickMacControlContaining(t, m, "Plan a Campaign & Armies")
	clipOrigin = objc.Send[nsRect](m.scrollVw.Send(sel("contentView")), sel("bounds")).Origin
	if clipOrigin.Y != 0 {
		t.Errorf("expected scroll reset to 0 on new screen, got Y=%.1f", clipOrigin.Y)
	}
	maybeShot("05_campaigns.png")
	auditMacScreen(t, "campaigns", m)

	// Overview overlay and narrow resize reflow.
	m.handleMenu(m.menuOverview)
	maybeShot("06_overview.png")
	auditMacScreen(t, "overview", m)

	m.window.Send(sel("setContentSize:"), nsSize{W: 860, H: 620})
	m.layoutWindow()
	maybeShot("07_resized_narrow.png")
	auditMacScreen(t, "resized_narrow", m)

	m.window.Send(sel("close"))
}

func sendRealMapClick(t *testing.T, m *macUI, ownerID string) {
	t.Helper()
	var target *MapHitRegion
	for i := range m.mapRegions {
		if m.mapRegions[i].OwnerID == ownerID && len(m.mapRegions[i].Points) >= 3 {
			target = &m.mapRegions[i]
			break
		}
	}
	if target == nil {
		t.Fatalf("no map region for %s", ownerID)
	}
	var sx, sy int
	for _, pt := range target.Points {
		sx += pt.X
		sy += pt.Y
	}
	px := float64(sx / len(target.Points))
	py := float64(sy / len(target.Points))
	bounds := objc.Send[nsRect](m.mapView, sel("bounds"))
	localPt := nsPoint{
		X: px * bounds.Size.W / float64(m.mapW),
		Y: bounds.Size.H - py*bounds.Size.H/float64(m.mapH),
	}
	winPt := objc.Send[nsPoint](m.mapView, sel("convertPoint:toView:"), localPt, objc.ID(0))
	winNum := objc.Send[int64](m.window, sel("windowNumber"))
	ev := objc.ID(objc.GetClass("NSEvent")).Send(
		sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
		uintptr(1), winPt, uintptr(0), float64(0), winNum, objc.ID(0), int64(1), int64(1), float32(1.0),
	)
	if ev == 0 {
		t.Fatalf("failed to create synthetic NSEvent")
	}
	m.mapView.Send(sel("mouseDown:"), ev)
}

func clickMacControlContaining(t *testing.T, m *macUI, substr string) {
	t.Helper()
	for _, b := range m.byTag {
		if b.kind == WidgetButton || b.kind == WidgetRadioGroup || b.kind == WidgetCheckBox {
			title := fromNSString(b.view.Send(sel("title")))
			if strings.Contains(title, substr) {
				b.view.Send(sel("performClick:"), objc.ID(0))
				return
			}
		}
	}
	t.Fatalf("no control found containing %q on screen %q", substr, m.screen.Title)
}

func auditMacScreen(t *testing.T, name string, m *macUI) {
	t.Helper()
	for _, b := range m.byTag {
		if b.kind == WidgetButton || b.kind == WidgetRadioGroup || b.kind == WidgetCheckBox {
			fr := objc.Send[nsRect](b.view, sel("frame"))
			cell := b.view.Send(sel("cell"))
			availW := fr.Size.W
			if b.kind == WidgetButton {
				availW -= 16
			}
			needed := objc.Send[nsSize](cell, sel("cellSizeForBounds:"), nsRect{Size: nsSize{W: availW, H: 10000}})
			title := fromNSString(b.view.Send(sel("title")))
			if needed.H > fr.Size.H+2 {
				t.Errorf("[%s] VERTICAL CLIP kind=%d frame=%.0fx%.0f needed=%.0fx%.0f title=%q", name, b.kind, fr.Size.W, fr.Size.H, needed.W, needed.H, title)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Multi-Nation Live AppKit Playthroughs (Conservative + Conquest per Nation)
// ---------------------------------------------------------------------------

type playStats struct {
	nation       string
	style        string
	years        int
	clicks       int
	startPop     float64
	endPop       float64
	startTech    int
	endTech      int
	startProvs   int
	endProvs     int
	battles      int
	prompts      map[string]int
	endedBy      string
	unexpected   []string
	clippedCtrls int
}

func (s playStats) String() string {
	return fmt.Sprintf("%-12s [%-12s] yrs=%2d clicks=%4d pop=%4.0f->%4.0fK tech=%2d->%2d provs=%d->%d battles=%2d prompts=%v end=%s clipped=%d errs=%d",
		s.nation, s.style, s.years, s.clicks, s.startPop, s.endPop, s.startTech, s.endTech, s.startProvs, s.endProvs, s.battles, s.prompts, s.endedBy, s.clippedCtrls, len(s.unexpected))
}

type macDriver struct {
	t           *testing.T
	m           *macUI
	stats       *playStats
	seenErrs    map[string]bool
	seenClipped map[string]bool
}

func newMacDriver(t *testing.T, flippedCls, mapCls, ctrlCls objc.Class, nation, style string, seed int64) *macDriver {
	t.Helper()
	app, err := NewApp(t.TempDir(), "", &seed)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	m := &macUI{
		app:         app,
		byTag:       make(map[int64]macBinding),
		textByView:  make(map[objc.ID]macBinding),
		skipConfirm: true,
	}
	activeMacUI = m

	m.nsApp = objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
	m.nsApp.Send(sel("setActivationPolicy:"), int64(1))
	m.controller = allocInitClass(ctrlCls)
	m.nsApp.Send(sel("setDelegate:"), m.controller)

	m.buildMenus()
	m.initFonts()
	m.buildWindow(flippedCls, mapCls)
	m.layoutWindow()
	m.rebuildScreen()

	return &macDriver{
		t:           t,
		m:           m,
		stats:       &playStats{nation: nation, style: style, prompts: make(map[string]int)},
		seenErrs:    make(map[string]bool),
		seenClipped: make(map[string]bool),
	}
}

func (d *macDriver) close() {
	if d.m != nil && d.m.window != 0 {
		d.m.window.Send(sel("close"))
	}
}

func (d *macDriver) checkScreen() {
	sc := d.m.screen
	for _, b := range d.m.byTag {
		if b.kind == WidgetButton || b.kind == WidgetRadioGroup || b.kind == WidgetCheckBox {
			fr := objc.Send[nsRect](b.view, sel("frame"))
			cell := b.view.Send(sel("cell"))
			availW := fr.Size.W
			if b.kind == WidgetButton {
				availW -= 16
			}
			needed := objc.Send[nsSize](cell, sel("cellSizeForBounds:"), nsRect{Size: nsSize{W: availW, H: 10000}})
			if needed.H > fr.Size.H+2 {
				key := fmt.Sprintf("%s|%d|%s", sc.Title, b.kind, b.action)
				if !d.seenClipped[key] {
					d.seenClipped[key] = true
					d.stats.clippedCtrls++
				}
			}
		}
	}
}

func (d *macDriver) recordError(ctx string) {
	fb := d.m.app.State().Feedback
	if fb != nil && !fb.OK {
		key := ctx + " => " + fb.Message
		if !d.seenErrs[key] {
			d.seenErrs[key] = true
			d.stats.unexpected = append(d.stats.unexpected, key)
		}
	}
}

func (d *macDriver) clickPrimary() bool {
	if objc.Send[bool](d.m.btnPrim, sel("isHidden")) {
		return false
	}
	title := fromNSString(d.m.btnPrim.Send(sel("title")))
	d.stats.clicks++
	d.m.btnPrim.Send(sel("performClick:"), objc.ID(0))
	d.checkScreen()
	d.recordError("primary:" + title)
	return true
}

func (d *macDriver) clickBack() bool {
	if objc.Send[bool](d.m.btnBack, sel("isHidden")) {
		return false
	}
	d.stats.clicks++
	d.m.btnBack.Send(sel("performClick:"), objc.ID(0))
	d.checkScreen()
	return true
}

func (d *macDriver) clickMenu(tag int64) bool {
	menuBar := d.m.nsApp.Send(sel("mainMenu"))
	n := objc.Send[int64](menuBar, sel("numberOfItems"))
	for i := int64(0); i < n; i++ {
		sub := menuBar.Send(sel("itemAtIndex:"), i).Send(sel("submenu"))
		if sub == 0 {
			continue
		}
		sn := objc.Send[int64](sub, sel("numberOfItems"))
		for j := int64(0); j < sn; j++ {
			it := sub.Send(sel("itemAtIndex:"), j)
			if objc.Send[int64](it, sel("tag")) == tag {
				if !objc.Send[bool](it, sel("isEnabled")) {
					return false
				}
				d.stats.clicks++
				d.m.handleMenu(it)
				d.checkScreen()
				return true
			}
		}
	}
	return false
}

func (d *macDriver) findEnabled(match func(macBinding, string) bool) (macBinding, bool) {
	for _, b := range d.m.byTag {
		if !objc.Send[bool](b.view, sel("isEnabled")) {
			continue
		}
		title := fromNSString(b.view.Send(sel("title")))
		if match(b, title) {
			return b, true
		}
	}
	return macBinding{}, false
}

func (d *macDriver) clickBinding(b macBinding, expectOK bool) bool {
	if !objc.Send[bool](b.view, sel("isEnabled")) {
		return false
	}
	title := fromNSString(b.view.Send(sel("title")))
	d.stats.clicks++
	b.view.Send(sel("performClick:"), objc.ID(0))
	d.checkScreen()
	if expectOK {
		d.recordError(fmt.Sprintf("%s(%s,%s) [%s]", b.action, b.arg, b.secondary, title))
	}
	return true
}

func (d *macDriver) clickRadio(action, arg, secondary string) bool {
	b, ok := d.findEnabled(func(b macBinding, _ string) bool {
		if b.kind != WidgetRadioGroup || b.action != action {
			return false
		}
		if arg != "" && b.arg != arg {
			return false
		}
		if secondary != "" && b.secondary != secondary {
			return false
		}
		return objc.Send[int64](b.view, sel("state")) != nsControlStateOn
	})
	if !ok {
		return false
	}
	return d.clickBinding(b, true)
}

func (d *macDriver) clickButton(action, arg, secondary string, expectOK bool) bool {
	b, ok := d.findEnabled(func(b macBinding, _ string) bool {
		if b.kind != WidgetButton || b.action != action {
			return false
		}
		if arg != "" && b.arg != arg {
			return false
		}
		if secondary != "" && b.secondary != secondary {
			return false
		}
		return true
	})
	if !ok {
		return false
	}
	return d.clickBinding(b, expectOK)
}

func (d *macDriver) setTextInput(action, text string) bool {
	for tf, b := range d.m.textByView {
		if b.action == action {
			tf.Send(sel("setStringValue:"), nsString(text))
			notif := objc.ID(objc.GetClass("NSNotification")).Send(
				sel("notificationWithName:object:"),
				nsString("NSControlTextDidChangeNotification"),
				tf,
			)
			d.m.handleTextChange(notif)
			d.stats.clicks++
			return true
		}
	}
	return false
}

func (d *macDriver) clickMapNation(ownerID string) bool {
	if !d.m.screen.ShowMap || len(d.m.mapRegions) == 0 || d.m.mapW <= 0 || d.m.mapH <= 0 {
		return false
	}
	for _, r := range d.m.mapRegions {
		if r.OwnerID != ownerID || len(r.Points) < 3 {
			continue
		}
		var sx, sy int
		for _, pt := range r.Points {
			sx += pt.X
			sy += pt.Y
		}
		px := float64(sx / len(r.Points))
		py := float64(sy / len(r.Points))
		if hit, ok := HitTestMap(d.m.mapRegions, int(px), int(py)); !ok || hit.OwnerID != ownerID {
			continue
		}
		bounds := objc.Send[nsRect](d.m.mapView, sel("bounds"))
		localPt := nsPoint{
			X: px * bounds.Size.W / float64(d.m.mapW),
			Y: bounds.Size.H - py*bounds.Size.H/float64(d.m.mapH),
		}
		winPt := objc.Send[nsPoint](d.m.mapView, sel("convertPoint:toView:"), localPt, objc.ID(0))
		winNum := objc.Send[int64](d.m.window, sel("windowNumber"))
		ev := objc.ID(objc.GetClass("NSEvent")).Send(
			sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
			uintptr(1), winPt, uintptr(0), float64(0), winNum, objc.ID(0), int64(1), int64(1), float32(1.0),
		)
		if ev != 0 {
			d.m.mapView.Send(sel("mouseDown:"), ev)
			d.stats.clicks++
			d.checkScreen()
			return true
		}
	}
	return false
}

func (d *macDriver) startGame(nation, ruler string, useMap bool) {
	d.checkScreen()
	if useMap && d.m.app.setupNation != nation {
		if !d.clickMapNation(nation) {
			d.clickRadio("setup_nation", nation, "")
		}
	} else {
		d.clickRadio("setup_nation", nation, "")
	}
	if d.m.app.setupNation != nation {
		d.t.Fatalf("failed to select nation %s (got %s)", nation, d.m.app.setupNation)
	}
	d.setTextInput("setup_ruler", ruler)
	if !d.clickPrimary() {
		d.t.Fatalf("failed to click Begin Reign for %s", nation)
	}
	if d.m.app.State().Phase != "council" {
		d.t.Fatalf("expected council after start_game for %s, got %s", nation, d.m.app.State().Phase)
	}
	p := d.m.app.State().Player
	d.stats.startPop = p.TotalPop
	d.stats.startTech = p.Tech.Agronomy + p.Tech.Mechanics + p.Tech.Civic + p.Tech.Philosophy
	d.stats.startProvs = p.Provinces
}

func (d *macDriver) handleMidYearPrompts(aggressive bool) {
	for guard := 0; guard < 60 && d.m.app.State().Phase == "prompt"; guard++ {
		pr := d.m.app.State().PendingPrompt
		if pr == nil {
			break
		}
		d.stats.prompts[pr.Kind]++
		d.checkScreen()
		switch pr.Kind {
		case "transit":
			if aggressive {
				d.clickButton("prompt_bool", "false", "", true)
			} else {
				d.clickButton("prompt_bool", "true", "", true)
			}
		case "envoy":
			if !aggressive {
				d.clickButton("prompt_bool", "true", "", true)
			} else if strings.Contains(strings.ToLower(pr.Title), "peace") {
				d.clickButton("prompt_bool", "false", "", true)
			} else {
				d.clickButton("prompt_bool", "true", "", true)
			}
		case "militia":
			if pr.MilitiaMax >= 400 && d.stats.prompts["militia"]%2 == 1 {
				amt := fmt.Sprintf("%d", (pr.MilitiaMax/2/100)*100)
				d.setTextInput("prompt_militia_input", amt)
				d.clickButton("prompt_militia", "input", "", true)
			} else if pr.MilitiaMax >= 200 {
				d.clickButton("prompt_militia", fmt.Sprintf("%d", pr.MilitiaMax), "", true)
			} else {
				d.clickButton("prompt_militia", "0", "", true)
			}
		case "visit":
			if aggressive {
				d.clickButton("prompt_bool", "true", "", true)
			} else {
				d.clickButton("prompt_bool", "false", "", true)
			}
		case "post_visit":
			if d.stats.prompts["post_visit"]%2 == 1 {
				d.clickButton("prompt_bool", "true", "", true)
			} else {
				d.clickButton("prompt_bool", "false", "", true)
			}
		case "tactic":
			if pr.RoundNum == 1 {
				d.stats.battles++
			}
			if !d.clickButton("prompt_tactic", pr.AdvisedTactic, "", true) {
				d.clickButton("prompt_tactic", "", "", true)
			}
		default:
			d.t.Fatalf("unknown prompt kind: %q", pr.Kind)
		}
	}
	if d.m.app.State().Phase == "prompt" {
		d.t.Fatalf("stuck in prompt loop for %s/%s", d.stats.nation, d.stats.style)
	}
}

func (d *macDriver) advanceSummary() {
	if d.m.app.State().Phase == "summary" {
		d.checkScreen()
		d.clickRadio("summary_battle_pic", "1", "")
		if !d.clickPrimary() {
			d.t.Fatalf("no primary button on summary screen")
		}
	}
}

func (d *macDriver) playConservativeYear(yr int) {
	p := d.m.app.State().Player
	if p == nil {
		return
	}

	if yr == 1 {
		d.clickMenu(macMenuOverview)
		d.clickBack()
		d.clickMenu(macMenuChronicle)
		d.clickBack()
		d.clickMenu(macMenuHelp)
		d.clickBack()
		d.clickMenu(macMenuSaveCopy)
		d.setTextInput("save_filename", d.stats.nation+"_cons_yr1.json")
		d.clickButton("save_copy", "", "", true)
		if d.stats.nation == "thalassos" {
			d.clickMenu(macMenuNewGame)
			if d.m.app.State().Phase != "title" {
				d.t.Errorf("New / Load Chronicle menu did not return to title")
			}
			d.clickButton("load_save", "", "", true)
			if d.m.app.State().Phase != "council" {
				d.t.Errorf("Load saved chronicle button did not restore council")
			}
		}
	}

	// Steward: taxes, land, works, slavery, granary.
	if yr == 1 || yr%3 == 0 || p.GrainStores < 50 || p.GrainStores > p.GranaryCapacity*0.85 || p.Stability < 65 || p.AqueductCoveragePct < 60 {
		d.clickMenu(macMenuSteward)

		d.clickButton("sub", "taxes", "", true)
		if p.Treasury < 180 {
			d.clickRadio("policy", "tax_level", "moderate")
		} else {
			d.clickRadio("policy", "tax_level", "low")
		}
		d.clickRadio("policy", "coin_policy", "sound_coin")
		d.clickBack()

		d.clickButton("sub", "land", "", true)
		p = d.m.app.State().Player
		if p.SoilFertility < 55 {
			d.clickRadio("policy", "land_policy", "fallow_restoration")
		} else if p.GrainStores >= p.GranaryCapacity*0.85 && p.GrainEstNet > 15 {
			d.clickRadio("policy", "land_policy", "urban_crafts")
		} else {
			d.clickRadio("policy", "land_policy", "favor_smallholders")
		}
		if p.Treasury >= 120 && p.SoilFertility < 95 {
			d.clickButton("domestic", "ag_invest", "", true)
		}
		d.clickBack()

		d.clickButton("sub", "works", "", true)
		p = d.m.app.State().Player
		if p.UrbanFree > 350 && p.AqueductCoveragePct < 65 {
			d.clickRadio("policy", "works_focus", "aqueducts")
			if p.Treasury >= 140 {
				d.clickButton("domestic", "commission_work", "aqueducts", true)
			}
		} else if p.EstSurplus > 8 {
			d.clickRadio("policy", "capital_stance", "expand")
			d.clickRadio("policy", "works_focus", "canals")
		} else if p.EstSurplus < -2 {
			d.clickRadio("policy", "capital_stance", "retrench")
		} else {
			d.clickRadio("policy", "capital_stance", "maintain")
		}
		if p.Works.Tone == "bad" || p.Works.Tone == "warn" {
			d.clickButton("domestic", "repairs", "", true)
		}
		d.clickBack()

		if yr == 1 || p.EligSlavesFreeK >= 0.5 || p.EligMilPrisoners > 0 {
			d.clickButton("sub", "slavery", "", true)
			d.clickRadio("policy", "slavery_policy", "restrict_manumit")
			d.clickRadio("policy", "captive_policy", "hold_prisoners")
			d.clickButton("domestic", "free_prisoners", "", true)
			d.clickButton("domestic", "manumit_slaves", "", true)
			d.clickBack()
		}

		d.clickButton("sub", "granary", "", true)
		p = d.m.app.State().Player
		if p.GrainStores >= p.GranaryCapacity*0.85 && p.GrainEstNet > 10 {
			if p.Granaries < p.MaxGranaries && p.Treasury >= p.GranaryBuildCoin+40 {
				d.clickButton("domestic", "build_granaries", "", true)
			} else {
				d.clickButton("sell_grain", "40", "", true)
			}
		}
		p = d.m.app.State().Player
		if p.GrainStores < 40 && p.Treasury >= p.GrainPriceK*40 {
			d.clickButton("buy_grain", "40", "", true)
		} else if p.GrainStores < 25 && p.Treasury >= p.GrainPriceK*20 {
			d.clickButton("buy_grain", "20", "", true)
		}
		if p.Stability < 65 && p.Treasury >= 90 && p.GrainStores >= 30 {
			d.clickButton("domestic", "festival", "", true)
		}
		d.clickBack()
		d.clickBack()
	}

	// Scholars: advance all branches.
	if yr == 1 || yr%2 == 0 {
		d.clickMenu(macMenuScholars)
		p = d.m.app.State().Player
		focus := "agronomy"
		best := p.Tech.Agronomy
		if p.Tech.Civic < best {
			best = p.Tech.Civic
			focus = "civic"
		}
		if p.Tech.Philosophy < best {
			best = p.Tech.Philosophy
			focus = "philosophy"
		}
		if p.Tech.Mechanics < best {
			focus = "mechanics"
		}
		d.clickRadio("tech_focus", focus, "")
		if p.Treasury >= 180 {
			d.clickRadio("tech_patronage", "generous", "")
		} else if p.Treasury >= 70 {
			d.clickRadio("tech_patronage", "modest", "")
		} else {
			d.clickRadio("tech_patronage", "none", "")
		}
		d.clickBack()
	}

	// Marshal: defensive garrison & readiness.
	p = d.m.app.State().Player
	if p.StandingTroops < min(6000, p.SustainableTroops) || len(p.IncomingCampaigns) > 0 || p.BlockadeSeverityPct >= 15 || p.General.Loyalty < 50 {
		d.clickMenu(macMenuMarshal)
		if p.BlockadeSeverityPct >= 15 {
			d.clickButton("military", "break_blockade", "", false)
		}
		if p.StandingTroops < min(5000, p.SustainableTroops) && p.Treasury >= 120 {
			d.clickButton("sub", "forces", "", true)
			d.clickButton("military", "recruit", "1000", false)
			d.clickBack()
		}
		if len(p.IncomingCampaigns) > 0 || (p.ArmyTraining < 65 && p.Treasury >= 150) {
			d.clickButton("sub", "readiness", "", true)
			if p.MilitiaThreatObj != "" && !p.MilitiaRaised {
				d.clickButton("military", "raise_militia", "", true)
			}
			if p.Treasury >= 120 {
				d.clickButton("military", "drill", "", true)
				d.clickButton("military", "fortify", "", true)
			}
			d.clickBack()
		}
		if p.General.Loyalty < 50 && p.Treasury >= 80 {
			d.clickButton("sub", "officers", "", true)
			d.clickButton("military", "reward_general", "", true)
			d.clickBack()
		}
		d.clickBack()
	}

	// Envoys: trade, peace, alliances, ransom priests.
	if yr%2 == 1 {
		d.clickMenu(macMenuEnvoys)
		for _, n := range d.m.app.aliveForeignNations() {
			if n.AtWar || (!n.HasTrade && n.Relation >= -15) || n.TargetHoldsPriests > 0 || (yr%6 == 1 && !n.IsAllied && n.Relation >= 35) {
				if !d.clickButton("envoy_select", n.ID, "", true) {
					continue
				}
				if n.AtWar {
					d.clickButton("diplomacy", n.ID, "peace", false)
					if d.m.app.nationByID(n.ID).AtWar {
						d.clickButton("diplomacy", n.ID, "peace_indemnity", false)
					}
				} else {
					if !n.HasTrade {
						d.clickButton("diplomacy", n.ID, "trade", false)
					}
					if !n.IsAllied && n.Relation >= 35 {
						d.clickButton("diplomacy", n.ID, "alliance", false)
					}
				}
				if n.TargetHoldsPriests > 0 {
					d.clickRadio("sub", "captives", "")
					d.clickButton("prisoner_exchange", n.ID, "", false)
				}
				d.clickBack()
				break
			}
		}
		d.clickBack()
	}

	// Temple: petitions, donations, rites.
	p = d.m.app.State().Player
	if (p.PendingRequest != nil && !p.PendingRequest.Accepted) || p.PriesthoodSatisfaction < 45 || yr == 2 {
		d.clickMenu(macMenuTemple)
		p = d.m.app.State().Player
		if p.PendingRequest != nil && !p.PendingRequest.Accepted {
			d.clickButton("religion", "answer_request", "accept", true)
		}
		if p.PriesthoodSatisfaction < 45 && p.Treasury >= 90 {
			d.clickButton("religion", "donate", "", true)
		}
		if yr == 2 && p.Treasury >= 100 && p.GrainStores >= 20 {
			d.clickButton("religion", "rites", "", true)
		}
		d.clickBack()
	}
}

func (d *macDriver) playAggressiveYear(yr int) {
	p := d.m.app.State().Player
	if p == nil {
		return
	}

	// Steward: fund war chest, buy/sell grain, hold festivals if needed.
	if yr == 1 || p.Treasury < 150 || p.GrainStores < 45 || p.GrainStores > p.GranaryCapacity*0.85 || p.Stability < 45 {
		d.clickMenu(macMenuSteward)
		d.clickButton("sub", "taxes", "", true)
		if p.Treasury < 250 && p.Stability > 50 {
			d.clickRadio("policy", "tax_level", "heavy")
		} else {
			d.clickRadio("policy", "tax_level", "moderate")
		}
		d.clickBack()

		if yr == 1 {
			d.clickButton("sub", "slavery", "", true)
			d.clickRadio("policy", "captive_policy", "hold_prisoners")
			d.clickBack()
		}

		d.clickButton("sub", "granary", "", true)
		p = d.m.app.State().Player
		if p.GrainStores < 45 && p.Treasury >= p.GrainPriceK*40 {
			d.clickButton("buy_grain", "40", "", true)
		} else if p.GrainStores < 30 && p.Treasury >= p.GrainPriceK*20 {
			d.clickButton("buy_grain", "20", "", true)
		} else if p.GrainStores > p.GranaryCapacity*0.85 {
			d.clickButton("sell_grain", "40", "", true)
		}
		if p.Stability < 45 && p.Treasury >= 80 && p.GrainStores >= 25 {
			d.clickButton("domestic", "festival", "", true)
		}
		d.clickBack()
		d.clickBack()
	}

	if yr == 1 {
		d.clickMenu(macMenuScholars)
		d.clickRadio("tech_focus", "mechanics", "")
		d.clickRadio("tech_patronage", "modest", "")
		d.clickBack()
	}

	// Marshal: muster, mounted arms, warships, drill, officers, campaigns.
	d.clickMenu(macMenuMarshal)
	p = d.m.app.State().Player

	if p.BlockadeSeverityPct >= 15 {
		d.clickButton("military", "break_blockade", "", false)
	}

	d.clickButton("sub", "forces", "", true)
	p = d.m.app.State().Player
	if p.Treasury >= 120 && p.StandingTroops < p.MaxLevyPool-1000 && p.GrainStores >= 35 {
		if p.Treasury >= 300 && p.StandingTroops < p.MaxLevyPool-5000 {
			d.clickButton("military", "recruit", "5000", false)
		} else if p.Treasury >= 160 && p.StandingTroops < p.MaxLevyPool-2000 {
			d.clickButton("military", "recruit", "2000", false)
		} else {
			d.clickButton("military", "recruit", "1000", false)
		}
	}
	p = d.m.app.State().Player
	if p.IsCoastal && p.HomeFleet < 30 && p.Treasury >= 180 {
		d.clickButton("military", "build_ships", "5", false)
	}
	p = d.m.app.State().Player
	if p.MaxFastCavalry-p.FastCavalry >= 250 && p.Treasury >= 150 && yr%3 == 1 {
		d.clickButton("military", "recruit_cavalry", "250", false)
	}
	p = d.m.app.State().Player
	if p.MaxChariots-p.Chariots >= 5 && p.Treasury >= 150 && yr%4 == 1 {
		d.clickButton("military", "build_chariots", "5", false)
	}
	d.clickBack()

	if yr%2 == 1 || p.MilitiaThreatObj != "" {
		d.clickButton("sub", "readiness", "", true)
		p = d.m.app.State().Player
		if p.MilitiaThreatObj != "" && !p.MilitiaRaised {
			d.clickButton("military", "raise_militia", "", true)
		}
		if p.Treasury >= 100 && p.ArmyTraining < p.DrillCeiling {
			d.clickButton("military", "drill", "", true)
		}
		if yr == 2 && p.ServiceTerm == "short_term" {
			d.clickRadio("military", "service_term", "career")
		}
		d.clickBack()
	}

	if p.General.Loyalty < 55 || p.Deputy.Loyalty < 55 || yr == 5 {
		d.clickButton("sub", "officers", "", true)
		p = d.m.app.State().Player
		if p.General.Loyalty < 55 && p.Treasury >= 60 {
			d.clickButton("military", "reward_general", "", true)
		}
		if p.Deputy.Loyalty < 55 && p.Treasury >= 60 {
			d.clickButton("military", "reward_deputy", "", true)
		}
		if yr == 5 && d.stats.nation == "orestia" && p.Treasury >= 120 {
			d.clickButton("military", "appoint_general", "0", true)
			d.clickButton("military", "appoint_deputy", "0", true)
		}
		d.clickBack()
	}

	d.clickButton("sub", "campaigns", "", true)
	p = d.m.app.State().Player
	for _, cp := range p.MyCampaigns {
		if cp.SupplyLevel < 55 && cp.SupplyMode == "depot" {
			d.clickRadio("military", "campaign_supply", cp.ID+":forage")
		}
	}
	if len(p.MyCampaigns) < 2 && p.HomeTroops >= 3500 {
		targets := d.m.app.aliveForeignNations()
		var chosen *string
		for _, n := range targets {
			if n.TruceYears == 0 && n.AtWar && (n.IsDirectNeighbor || n.FrontierProvince != "" || (p.IsCoastal && p.HomeFleet >= 15)) {
				id := n.ID
				chosen = &id
				break
			}
		}
		if chosen == nil {
			for _, n := range targets {
				if n.TruceYears == 0 && (n.IsDirectNeighbor || n.FrontierProvince != "") {
					id := n.ID
					chosen = &id
					break
				}
			}
		}
		if chosen == nil {
			for _, n := range targets {
				if n.TruceYears == 0 {
					id := n.ID
					chosen = &id
					break
				}
			}
		}
		if chosen != nil {
			d.clickRadio("camp_target", *chosen, "")
			tgt := d.m.app.nationByID(*chosen)
			obj := "conquer_border"
			if tgt != nil && tgt.Provinces <= 1 {
				obj = "besiege_capital"
			} else if yr%5 == 0 {
				obj = "besiege_capital"
			} else if yr%4 == 0 && p.IsCoastal && tgt != nil && tgt.IsCoastal {
				obj = "naval_raid"
			} else if yr%3 == 0 {
				obj = "raid"
			}
			d.clickRadio("camp_objective", obj, "")
			if yr == 3 && !d.m.app.camp.RulerLeads {
				if b, ok := d.findEnabled(func(b macBinding, _ string) bool { return b.action == "camp_ruler" }); ok {
					d.clickBinding(b, true)
				}
			}
			if b, ok := d.findEnabled(func(b macBinding, _ string) bool {
				return b.action == "camp_force" && objc.Send[int64](b.view, sel("state")) != nsControlStateOn
			}); ok {
				d.clickBinding(b, true)
			}
			d.clickButton("launch_campaign", "", "", false)
		}
	}
	d.clickBack()
	d.clickBack()

	if yr%3 == 2 {
		d.clickMenu(macMenuEnvoys)
		for _, n := range d.m.app.aliveForeignNations() {
			if n.HasCaptives || n.AtWar {
				if !d.clickButton("envoy_select", n.ID, "", true) {
					continue
				}
				if n.AtWar && n.PeaceEval != nil && n.PeaceEval.WhiteScore >= 12 {
					d.clickButton("diplomacy", n.ID, "peace_demand", false)
				}
				if n.HasCaptives {
					d.clickRadio("sub", "captives", "")
					d.clickButton("prisoner_exchange", n.ID, "", false)
				}
				if yr == 2 && !n.CovertUsed && p.Treasury >= 90 {
					d.clickRadio("sub", "spies", "")
					d.clickButton("covert", n.ID, "", false)
				}
				d.clickBack()
				break
			}
		}
		d.clickBack()
	}

	p = d.m.app.State().Player
	if (p.PendingRequest != nil && !p.PendingRequest.Accepted) || (len(p.MyCampaigns) > 0 && !p.RitesHeldThisYear && p.Treasury >= 60 && p.GrainStores >= 20) {
		d.clickMenu(macMenuTemple)
		p = d.m.app.State().Player
		if p.PendingRequest != nil && !p.PendingRequest.Accepted {
			d.clickButton("religion", "answer_request", "accept", true)
		}
		if len(p.MyCampaigns) > 0 && p.Treasury >= 60 && p.GrainStores >= 20 {
			d.clickButton("religion", "rites", "", true)
		}
		d.clickBack()
	}
}

func (d *macDriver) runFullGame(nation, style string, maxYears int) {
	aggressive := style == "conquest"
	d.startGame(nation, "Archon "+strings.ToUpper(nation[:1])+nation[1:], !aggressive)

	for yr := 1; yr <= maxYears; yr++ {
		phase := d.m.app.State().Phase
		if phase == "gameover" {
			d.stats.endedBy = "gameover"
			break
		}
		if phase == "field_camp" {
			d.checkScreen()
			p := d.m.app.State().Player
			if p.RulerCampaign != nil {
				if yr%2 == 0 {
					d.clickButton("field_camp", "ride_home", "", true)
				} else {
					d.clickButton("field_camp", "stay", "", true)
				}
			} else {
				d.clickButton("field_camp", "continue_return", "", true)
			}
		} else if phase == "council" {
			if aggressive {
				d.playAggressiveYear(yr)
			} else {
				d.playConservativeYear(yr)
			}
			if !d.clickPrimary() {
				d.t.Fatalf("%s/%s yr %d: could not click End the Year (screen=%q)", nation, style, yr, d.m.screen.Title)
			}
		}
		d.handleMidYearPrompts(aggressive)
		d.advanceSummary()
		d.stats.years = yr
		if d.m.app.State().Phase == "gameover" {
			d.stats.endedBy = "gameover"
			break
		}
	}
	if d.stats.endedBy == "" {
		d.stats.endedBy = fmt.Sprintf("yr%d", d.stats.years)
	}
	if p := d.m.app.State().Player; p != nil {
		d.stats.endPop = p.TotalPop
		d.stats.endTech = p.Tech.Agronomy + p.Tech.Mechanics + p.Tech.Civic + p.Tech.Philosophy
		d.stats.endProvs = p.Provinces
	}
}

func TestMacUIPlaythroughAllNations(t *testing.T) {
	onMainThread(func() {
		runMacUIPlaythroughAllNations(t)
	})
}

func runMacUIPlaythroughAllNations(t *testing.T) {
	flippedCls, mapCls, ctrlCls := initMacAppKitForTest(t)

	only := os.Getenv("KALYRIA_NATION")
	maxYears := 5
	if os.Getenv("KALYRIA_FULL_PLAYTEST") == "1" {
		maxYears = 50
	}

	var allStats []playStats
	for i, nation := range game.NationOrder {
		if only != "" && !strings.Contains(only, nation) {
			continue
		}
		for j, style := range []string{"conservative", "conquest"} {
			pool := allocInit("NSAutoreleasePool")
			seed := int64(1000 + i*100 + j*17)
			drv := newMacDriver(t, flippedCls, mapCls, ctrlCls, nation, style, seed)
			drv.runFullGame(nation, style, maxYears)
			if drv.m.app.State().Phase == "gameover" && drv.m.app.State().Player != nil && drv.m.app.State().Player.Alive {
				drv.checkScreen()
				if nation == "solyma" && style == "conservative" {
					drv.clickButton("endless_mode", "", "", true)
					if drv.m.app.State().Phase != "council" {
						t.Errorf("endless_mode button did not return to council")
					}
				}
			}
			st := *drv.stats
			drv.close()
			pool.Send(sel("drain"))

			allStats = append(allStats, st)
			t.Log(st.String())
			for _, u := range st.unexpected {
				t.Errorf("  [UNEXPECTED ERR] %s/%s: %s", nation, style, u)
			}
			if st.clippedCtrls > 0 {
				t.Errorf("  [CLIPPED] %s/%s had %d clipped controls", nation, style, st.clippedCtrls)
			}
		}
	}
	totalClicks := 0
	totalErrs := 0
	totalClipped := 0
	for _, s := range allStats {
		totalClicks += s.clicks
		totalErrs += len(s.unexpected)
		totalClipped += s.clippedCtrls
	}
	t.Logf("=== %d-GAME SUMMARY (%d yr cap): total AppKit clicks=%d, clipped=%d, unexpected enabled-control errors=%d ===",
		len(allStats), maxYears, totalClicks, totalClipped, totalErrs)
}
