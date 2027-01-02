//go:build darwin

package desktop

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"runtime"
	"strings"
	"structs"
	"unsafe"

	"kalyria/internal/art"
	"kalyria/internal/game"
	"kalyria/internal/web"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// CoreGraphics / Foundation geometry structs with C ABI layout.
type nsPoint struct {
	_    structs.HostLayout
	X, Y float64
}

type nsSize struct {
	_    structs.HostLayout
	W, H float64
}

type nsRect struct {
	_      structs.HostLayout
	Origin nsPoint
	Size   nsSize
}

type nsRange struct {
	_        structs.HostLayout
	Location uintptr
	Length   uintptr
}

const (
	nsWindowStyleTitled         uintptr = 1 << 0
	nsWindowStyleClosable       uintptr = 1 << 1
	nsWindowStyleMiniaturizable uintptr = 1 << 2
	nsWindowStyleResizable      uintptr = 1 << 3
	nsBackingStoreBuffered      uintptr = 2

	nsButtonTypeMomentaryPushIn uintptr = 0
	nsButtonTypeSwitch          uintptr = 3
	nsButtonTypeRadio           uintptr = 4
	nsBezelStyleRounded         uintptr = 1
	nsBezelStyleRegularSquare   uintptr = 2

	nsControlStateOff int64 = 0
	nsControlStateOn  int64 = 1

	nsImageScaleProportionallyUpOrDown uintptr = 3
	nsBoxPrimary                       uintptr = 0
	nsBoxCustom                        uintptr = 4
	nsBorderNone                       uintptr = 0
	nsBorderBezel                      uintptr = 2
	nsFocusRingNone                    uintptr = 1
	nsLineBreakByWordWrapping          uintptr = 0
	nsTextAlignmentLeft                uintptr = 0

	nsAlertStyleWarning      uintptr = 0
	nsAlertFirstButtonReturn int64   = 1000

	macMenuNewGame   int64 = 101
	macMenuSaveCopy  int64 = 102
	macMenuOverview  int64 = 201
	macMenuChronicle int64 = 202
	macMenuHelp      int64 = 203
	macMenuSteward   int64 = 301
	macMenuScholars  int64 = 302
	macMenuMarshal   int64 = 303
	macMenuEnvoys    int64 = 304
	macMenuTemple    int64 = 305

	macTagBack    int64 = 401
	macTagPrimary int64 = 402
	macTagDynBase int64 = 1000
)

type macBinding struct {
	kind      WidgetKind
	action    string
	arg       string
	secondary string
	view      objc.ID
}

type macSundialPlan struct {
	year          int
	fromSeason    int
	toSeason      int
	interruptNote string
}

type macUI struct {
	app *App

	nsApp       objc.ID
	window      objc.ID
	controller  objc.ID
	contentView objc.ID

	titleLbl  objc.ID
	subLbl    objc.ID
	mapView   objc.ID
	artView   objc.ID
	artAltSV  objc.ID
	artAltTV  objc.ID
	scrollVw  objc.ID
	docView   objc.ID
	fbSV      objc.ID
	fbTV      objc.ID
	statusLbl objc.ID
	btnBack   objc.ID
	btnPrim   objc.ID

	menuSaveCopy  objc.ID
	menuOverview  objc.ID
	menuChronicle objc.ID
	menuDoors     [5]objc.ID

	fontTitle objc.ID
	fontBold  objc.ID
	fontBody  objc.ID
	fontMono  objc.ID

	screen     Screen
	mapRegions []MapHitRegion
	mapW, mapH int
	lastMapKey string
	lastArtKey string

	byTag       map[int64]macBinding
	textByView  map[objc.ID]macBinding
	lastTitle   string
	lastRightW  float64
	rebuilding  bool
	skipConfirm bool

	// Classical hemicycle sundial interlude state
	sundialActive   bool
	sundialYear     int
	sundialStep     int
	sundialLastStep int
	sundialNote     string
	sundialTimer    objc.ID
	seasonReached   int
	pendingSundial  *macSundialPlan
}

var activeMacUI *macUI

// Run starts the native macOS AppKit desktop UI for Kalyria (pure Go via purego/objc, VoiceOver accessible).
func Run(app *App) error {
	runtime.LockOSThread()

	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		return fmt.Errorf("load Foundation: %w", err)
	}
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		return fmt.Errorf("load AppKit: %w", err)
	}

	pool := allocInit("NSAutoreleasePool")
	defer pool.Send(sel("drain"))

	app.SetInteractive(true)

	m := &macUI{
		app:           app,
		byTag:         make(map[int64]macBinding),
		textByView:    make(map[objc.ID]macBinding),
		seasonReached: -1,
	}
	activeMacUI = m

	flippedCls, mapCls, ctrlCls, err := registerMacClasses()
	if err != nil {
		return err
	}

	m.nsApp = objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
	m.nsApp.Send(sel("setActivationPolicy:"), int64(0)) // NSApplicationActivationPolicyRegular

	m.controller = allocInitClass(ctrlCls)
	m.nsApp.Send(sel("setDelegate:"), m.controller)

	m.buildMenus()
	m.initFonts()
	m.buildWindow(flippedCls, mapCls)
	m.layoutWindow()
	m.rebuildScreen()

	m.window.Send(sel("center"))
	m.window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	m.nsApp.Send(sel("activateIgnoringOtherApps:"), true)
	m.nsApp.Send(sel("run"))
	return nil
}

func registerMacClasses() (flippedCls, mapCls, ctrlCls objc.Class, err error) {
	flippedCls = objc.GetClass("KalyriaFlippedView")
	if flippedCls == 0 {
		flippedCls, err = objc.RegisterClass(
			"KalyriaFlippedView",
			objc.GetClass("NSView"),
			nil, nil,
			[]objc.MethodDef{
				{
					Cmd: sel("isFlipped"),
					Fn:  func(id objc.ID, _ objc.SEL) bool { return true },
				},
			},
		)
		if err != nil {
			return 0, 0, 0, err
		}
	}

	mapCls = objc.GetClass("KalyriaMapImageView")
	if mapCls == 0 {
		mapCls, err = objc.RegisterClass(
			"KalyriaMapImageView",
			objc.GetClass("NSImageView"),
			nil, nil,
			[]objc.MethodDef{
				{
					Cmd: sel("mouseDown:"),
					Fn: func(id objc.ID, _ objc.SEL, event objc.ID) {
						if activeMacUI != nil {
							activeMacUI.handleMapClick(id, event)
						}
					},
				},
			},
		)
		if err != nil {
			return 0, 0, 0, err
		}
	}

	ctrlCls = objc.GetClass("KalyriaController")
	if ctrlCls == 0 {
		ctrlCls, err = objc.RegisterClass(
			"KalyriaController",
			objc.GetClass("NSObject"),
			nil, nil,
			[]objc.MethodDef{
				{
					Cmd: sel("onControl:"),
					Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
						if activeMacUI != nil {
							activeMacUI.handleControl(sender)
						}
					},
				},
				{
					Cmd: sel("onMenu:"),
					Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
						if activeMacUI != nil {
							activeMacUI.handleMenu(sender)
						}
					},
				},
				{
					Cmd: sel("onSundialTick:"),
					Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
						if activeMacUI != nil {
							activeMacUI.onSundialTick()
						}
					},
				},
				{
					Cmd: sel("controlTextDidChange:"),
					Fn: func(_ objc.ID, _ objc.SEL, notif objc.ID) {
						if activeMacUI != nil {
							activeMacUI.handleTextChange(notif)
						}
					},
				},
				{
					Cmd: sel("windowDidResize:"),
					Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
						if activeMacUI != nil {
							activeMacUI.layoutWindow()
						}
					},
				},
				{
					Cmd: sel("windowShouldClose:"),
					Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) bool {
						if activeMacUI == nil {
							return true
						}
						ok := activeMacUI.confirmDiscardUnsaved("Exit Kalyria", "You have unsaved progress in this chronicle. Exit without saving?")
						if ok {
							activeMacUI.stopSundial()
						}
						return ok
					},
				},
				{
					Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"),
					Fn:  func(_ objc.ID, _ objc.SEL, _ objc.ID) bool { return true },
				},
			},
		)
		if err != nil {
			return 0, 0, 0, err
		}
	}
	return flippedCls, mapCls, ctrlCls, nil
}

func (m *macUI) initFonts() {
	nsFont := objc.ID(objc.GetClass("NSFont"))
	m.fontTitle = nsFont.Send(sel("fontWithName:size:"), nsString("Georgia-Bold"), float64(18))
	if m.fontTitle == 0 {
		m.fontTitle = nsFont.Send(sel("boldSystemFontOfSize:"), float64(18))
	}
	m.fontBold = nsFont.Send(sel("boldSystemFontOfSize:"), float64(13))
	m.fontBody = nsFont.Send(sel("systemFontOfSize:"), float64(13))
	m.fontMono = nsFont.Send(sel("userFixedPitchFontOfSize:"), float64(12))
}

func (m *macUI) buildMenus() {
	menuBar := autorelease(allocInit("NSMenu"))

	addTopMenu := func(title string, autoEnable bool) objc.ID {
		item := autorelease(allocInit("NSMenuItem"))
		sub := autorelease(objc.ID(objc.GetClass("NSMenu")).Send(sel("alloc")).Send(sel("initWithTitle:"), nsString(title)))
		sub.Send(sel("setAutoenablesItems:"), autoEnable)
		item.Send(sel("setSubmenu:"), sub)
		menuBar.Send(sel("addItem:"), item)
		return sub
	}
	addItem := func(menu objc.ID, title, key string, action string, target objc.ID, tag int64) objc.ID {
		it := autorelease(objc.ID(objc.GetClass("NSMenuItem")).Send(sel("alloc")).Send(
			sel("initWithTitle:action:keyEquivalent:"),
			nsString(title), sel(action), nsString(key),
		))
		if target != 0 {
			it.Send(sel("setTarget:"), target)
		}
		it.Send(sel("setTag:"), tag)
		menu.Send(sel("addItem:"), it)
		return it
	}

	appMenu := addTopMenu("Kalyria", true)
	addItem(appMenu, "Quit Kalyria", "q", "terminate:", m.nsApp, 0)

	fileMenu := addTopMenu("File", false)
	addItem(fileMenu, "New / Load Chronicle...", "n", "onMenu:", m.controller, macMenuNewGame)
	m.menuSaveCopy = addItem(fileMenu, "Save Copy to Disk...", "s", "onMenu:", m.controller, macMenuSaveCopy)

	viewMenu := addTopMenu("View", false)
	m.menuOverview = addItem(viewMenu, "Realm Overview", "o", "onMenu:", m.controller, macMenuOverview)
	m.menuChronicle = addItem(viewMenu, "Chronicle", "l", "onMenu:", m.controller, macMenuChronicle)
	addItem(viewMenu, "Keyboard & VoiceOver Help", "?", "onMenu:", m.controller, macMenuHelp)

	councilMenu := addTopMenu("Council", false)
	m.menuDoors[0] = addItem(councilMenu, "1. The Steward", "1", "onMenu:", m.controller, macMenuSteward)
	m.menuDoors[1] = addItem(councilMenu, "2. The Scholars", "2", "onMenu:", m.controller, macMenuScholars)
	m.menuDoors[2] = addItem(councilMenu, "3. The Marshal", "3", "onMenu:", m.controller, macMenuMarshal)
	m.menuDoors[3] = addItem(councilMenu, "4. The Envoys", "4", "onMenu:", m.controller, macMenuEnvoys)
	m.menuDoors[4] = addItem(councilMenu, "5. The Temple", "5", "onMenu:", m.controller, macMenuTemple)

	m.nsApp.Send(sel("setMainMenu:"), menuBar)
}

func (m *macUI) buildWindow(flippedCls, mapCls objc.Class) {
	frame := nsRect{Origin: nsPoint{X: 100, Y: 100}, Size: nsSize{W: 1080, H: 740}}
	style := nsWindowStyleTitled | nsWindowStyleClosable | nsWindowStyleMiniaturizable | nsWindowStyleResizable
	m.window = objc.ID(objc.GetClass("NSWindow")).Send(sel("alloc")).Send(
		sel("initWithContentRect:styleMask:backing:defer:"),
		frame, style, nsBackingStoreBuffered, false,
	)
	m.window.Send(sel("setMinSize:"), nsSize{W: 780, H: 540})
	m.window.Send(sel("setTitle:"), nsString("Kalyria — Classical Civilization Chronicle"))
	m.window.Send(sel("setDelegate:"), m.controller)

	m.contentView = m.window.Send(sel("contentView"))

	m.titleLbl = makeLabel(nsRect{}, "", m.fontTitle)
	m.subLbl = makeLabel(nsRect{}, "", m.fontBody)
	m.statusLbl = makeLabel(nsRect{}, "", m.fontBody)

	m.artAltSV, m.artAltTV = makeScrollTextBox(nsRect{Size: nsSize{W: 400, H: 56}}, m.fontBody, nsBorderBezel)
	m.artAltTV.Send(sel("setAccessibilityLabel:"), nsString("Scene illustration description"))

	m.fbSV, m.fbTV = makeScrollTextBox(nsRect{Size: nsSize{W: 600, H: 46}}, m.fontBold, nsBorderBezel)
	m.fbTV.Send(sel("setAccessibilityLabel:"), nsString("Status feedback"))

	m.mapView = autorelease(objc.ID(mapCls).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{}))
	m.mapView.Send(sel("setImageScaling:"), nsImageScaleProportionallyUpOrDown)
	m.mapView.Send(sel("setAccessibilityRoleDescription:"), nsString("Interactive map of Kalyria"))

	m.artView = autorelease(objc.ID(objc.GetClass("NSImageView")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{}))
	m.artView.Send(sel("setImageScaling:"), nsImageScaleProportionallyUpOrDown)

	m.scrollVw = autorelease(objc.ID(objc.GetClass("NSScrollView")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{}))
	m.scrollVw.Send(sel("setHasVerticalScroller:"), true)
	m.scrollVw.Send(sel("setBorderType:"), nsBorderBezel)

	m.docView = autorelease(objc.ID(flippedCls).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Size: nsSize{W: 600, H: 520}}))
	m.scrollVw.Send(sel("setDocumentView:"), m.docView)

	m.btnBack = makePushButton(nsRect{}, "Back", nsBezelStyleRounded, m.controller, macTagBack, m.fontBody)
	m.btnBack.Send(sel("setKeyEquivalent:"), nsString("\x1b"))

	m.btnPrim = makePushButton(nsRect{}, "Begin Reign", nsBezelStyleRounded, m.controller, macTagPrimary, m.fontBold)
	m.btnPrim.Send(sel("setKeyEquivalent:"), nsString("\r"))

	for _, v := range []objc.ID{m.titleLbl, m.subLbl, m.mapView, m.artView, m.artAltSV, m.scrollVw, m.fbSV, m.btnBack, m.btnPrim, m.statusLbl} {
		m.contentView.Send(sel("addSubview:"), v)
	}
}

func (m *macUI) layoutWindow() {
	bounds := objc.Send[nsRect](m.contentView, sel("bounds"))
	cw := bounds.Size.W
	ch := bounds.Size.H
	if cw < 400 || ch < 300 {
		return
	}
	const pad = 12.0
	statusH := 20.0
	footerH := 48.0
	topH := 56.0

	// AppKit default NSView origin is bottom-left.
	m.titleLbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: ch - 30}, Size: nsSize{W: cw - pad*2, H: 24}})
	m.subLbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: ch - 52}, Size: nsSize{W: cw - pad*2, H: 20}})

	bodyBottom := statusH + footerH + pad
	bodyH := ch - topH - bodyBottom
	if bodyH < 150 {
		bodyH = 150
	}

	leftW := cw * 0.38
	if leftW < 300 {
		leftW = 300
	}
	if leftW > 460 {
		leftW = 460
	}
	rightX := pad + leftW + pad
	rightW := cw - rightX - pad

	altH := 58.0
	if !m.screen.ShowMap {
		altH = 84.0
	}
	visBottom := bodyBottom + altH + 6
	visH := bodyH - altH - 6

	m.artAltSV.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: bodyBottom}, Size: nsSize{W: leftW, H: altH}})
	syncScrollTextWidth(m.artAltSV, m.artAltTV)

	if m.screen.ShowMap {
		mapH := visH * 0.58
		artH := visH - mapH - 6
		m.mapView.Send(sel("setHidden:"), false)
		m.mapView.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: visBottom + artH + 6}, Size: nsSize{W: leftW, H: mapH}})
		m.artView.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: visBottom}, Size: nsSize{W: leftW, H: artH}})
		m.renderMapAndArt(int(leftW), int(mapH), int(leftW), int(artH))
	} else {
		m.mapView.Send(sel("setHidden:"), true)
		artH := math.Min(visH, leftW*0.62)
		artY := visBottom + (visH-artH)/2
		m.artView.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: artY}, Size: nsSize{W: leftW, H: artH}})
		m.renderMapAndArt(0, 0, int(leftW), int(artH))
	}

	m.scrollVw.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: rightX, Y: bodyBottom}, Size: nsSize{W: rightW, H: bodyH}})

	footerY := statusH + 6
	primW := 180.0
	backW := 100.0
	hasPrim := m.screen.PrimaryAction != ""
	hasBack := m.screen.CanBack
	rightEdge := cw - pad
	if hasPrim {
		m.btnPrim.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: rightEdge - primW, Y: footerY + 8}, Size: nsSize{W: primW, H: 32}})
		rightEdge -= primW + 8
	}
	if hasBack {
		m.btnBack.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: rightEdge - backW, Y: footerY + 8}, Size: nsSize{W: backW, H: 32}})
		rightEdge -= backW + 10
	}
	fbW := math.Max(120, rightEdge-pad)
	m.fbSV.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: footerY}, Size: nsSize{W: fbW, H: footerH - 4}})
	syncScrollTextWidth(m.fbSV, m.fbTV)
	m.statusLbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: 2}, Size: nsSize{W: cw - pad*2, H: 18}})

	// Reflow wrapped controls when the window is resized meaningfully.
	if !m.rebuilding && m.lastRightW > 0 && math.Abs(rightW-m.lastRightW) >= 12 {
		m.rebuildScreen()
	}
}

func (m *macUI) renderMapAndArt(mw, mh, aw, ah int) {
	pool := allocInit("NSAutoreleasePool")
	defer pool.Send(sel("drain"))

	if mw > 20 && mh > 20 {
		mapKey := m.computeMapCacheKey(mw, mh)
		if mapKey != m.lastMapKey {
			img, regs := m.screen.MapImage(mw, mh)
			m.mapRegions = regs
			m.mapW, m.mapH = img.Bounds().Dx(), img.Bounds().Dy()
			if nsImg := rgbaToNSImage(img); nsImg != 0 {
				m.mapView.Send(sel("setImage:"), nsImg)
			}
			m.lastMapKey = mapKey
		}
		m.mapView.Send(sel("setAccessibilityLabel:"), nsString(m.screen.MapCaption))
	} else {
		m.mapRegions = nil
		m.lastMapKey = ""
	}
	if aw > 20 && ah > 20 {
		artKey := fmt.Sprintf("%dx%d:%d:%s", aw, ah, len(m.screen.PictureSVG), m.screen.PictureAlt)
		if artKey != m.lastArtKey {
			artImg, _ := m.screen.PictureImage(aw, ah)
			if nsImg := rgbaToNSImage(artImg); nsImg != 0 {
				m.artView.Send(sel("setImage:"), nsImg)
			}
			m.lastArtKey = artKey
		}
		m.artView.Send(sel("setAccessibilityLabel:"), nsString(m.screen.PictureAlt))
	}
}

func (m *macUI) computeMapCacheKey(mw, mh int) string {
	w := m.screen.World
	if w == nil {
		return fmt.Sprintf("title:%dx%d", mw, mh)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%dx%d:%d:%s:%s:%d:", mw, mh, w.Year, w.ClimatePhase, w.PlayerID, len(w.Campaigns))
	for _, cp := range w.Campaigns {
		sb.WriteString(cp.AttackerID)
		sb.WriteByte('>')
		sb.WriteString(cp.DefenderID)
		sb.WriteByte(',')
	}
	for _, spec := range game.KalyriaProvinces {
		sb.WriteString(w.ProvinceOwners[spec.ID])
		sb.WriteByte(';')
	}
	return sb.String()
}

func (m *macUI) updateMenuStates() {
	inGame := m.screen.InGame && !m.sundialActive
	inCouncil := m.app.State().Phase == "council" && !m.sundialActive
	if m.menuSaveCopy != 0 {
		m.menuSaveCopy.Send(sel("setEnabled:"), m.screen.CanSave && !m.sundialActive)
	}
	if m.menuOverview != 0 {
		m.menuOverview.Send(sel("setEnabled:"), inGame)
	}
	if m.menuChronicle != 0 {
		m.menuChronicle.Send(sel("setEnabled:"), inGame)
	}
	for _, it := range m.menuDoors {
		if it != 0 {
			it.Send(sel("setEnabled:"), inCouncil)
		}
	}
}

func (m *macUI) rebuildScreen() {
	pool := allocInit("NSAutoreleasePool")
	defer pool.Send(sel("drain"))

	m.rebuilding = true
	defer func() { m.rebuilding = false }()

	prevTitle := m.lastTitle
	prevScrollY := 0.0
	if clip := m.scrollVw.Send(sel("contentView")); clip != 0 {
		prevScrollY = objc.Send[nsRect](clip, sel("bounds")).Origin.Y
	}

	if m.sundialActive {
		season := min(3, m.sundialStep/3)
		stage := art.SeasonStage[season]
		if m.sundialStep >= m.sundialLastStep && m.sundialNote != "" {
			stage = m.sundialNote
		}
		m.screen = m.app.SundialScreen(m.sundialYear, season, m.sundialStep, stage)
	} else {
		m.screen = m.app.Screen()
	}
	m.lastTitle = m.screen.Title
	m.updateMenuStates()

	m.window.Send(sel("setTitle:"), nsString(m.screen.WindowTitle))
	m.titleLbl.Send(sel("setStringValue:"), nsString(m.screen.Title))
	m.subLbl.Send(sel("setStringValue:"), nsString(m.screen.Subtitle))
	m.statusLbl.Send(sel("setStringValue:"), nsString(m.screen.StatusBar))

	// Update scrollable art alt-text
	m.artAltTV.Send(sel("setString:"), nsString(m.screen.PictureAlt))
	m.artAltTV.Send(sel("scrollRangeToVisible:"), nsRange{Location: 0, Length: 0})

	// Update color-coded scrollable feedback banner
	fb := m.screen.FeedbackMsg
	isErr := fb != "" && !m.screen.FeedbackOK
	isGood := fb != "" && m.screen.FeedbackOK && m.app.State().Feedback != nil
	if isErr && !strings.HasPrefix(fb, "Error:") {
		fb = "Error: " + fb
	}
	if fb == "" {
		fb = m.screen.MapCaption
	}
	m.fbTV.Send(sel("setString:"), nsString(fb))
	m.fbTV.Send(sel("scrollRangeToVisible:"), nsRange{Location: 0, Length: 0})
	switch {
	case isErr:
		m.fbTV.Send(sel("setBackgroundColor:"), rgbColor(0xFC, 0xE6, 0xE6))
		m.fbTV.Send(sel("setTextColor:"), rgbColor(0x80, 0x0A, 0x0A))
	case isGood:
		m.fbTV.Send(sel("setBackgroundColor:"), rgbColor(0xE8, 0xF5, 0xE8))
		m.fbTV.Send(sel("setTextColor:"), rgbColor(0x14, 0x52, 0x1D))
	default:
		nsColor := objc.ID(objc.GetClass("NSColor"))
		m.fbTV.Send(sel("setBackgroundColor:"), nsColor.Send(sel("textBackgroundColor")))
		m.fbTV.Send(sel("setTextColor:"), nsColor.Send(sel("labelColor")))
	}

	if m.screen.CanBack {
		lbl := stripMnemonic(m.screen.BackLabel)
		if lbl == "" {
			lbl = "Back"
		}
		m.btnBack.Send(sel("setTitle:"), nsString(lbl))
		m.btnBack.Send(sel("setHidden:"), false)
	} else {
		m.btnBack.Send(sel("setHidden:"), true)
	}

	if m.screen.PrimaryAction != "" {
		m.btnPrim.Send(sel("setTitle:"), nsString(stripMnemonic(m.screen.PrimaryLabel)))
		if m.screen.PrimaryDefault {
			m.btnPrim.Send(sel("setKeyEquivalent:"), nsString("\r"))
		} else {
			m.btnPrim.Send(sel("setKeyEquivalent:"), nsString(""))
		}
		m.btnPrim.Send(sel("setHidden:"), false)
	} else {
		m.btnPrim.Send(sel("setHidden:"), true)
	}

	// Clear existing subviews in docView
	subs := m.docView.Send(sel("subviews")).Send(sel("copy"))
	count := objc.Send[uintptr](subs, sel("count"))
	for i := uintptr(0); i < count; i++ {
		sv := subs.Send(sel("objectAtIndex:"), i)
		sv.Send(sel("removeFromSuperview"))
	}
	subs.Send(sel("release"))

	m.byTag = make(map[int64]macBinding)
	m.textByView = make(map[objc.ID]macBinding)

	svBounds := objc.Send[nsRect](m.scrollVw, sel("bounds"))
	docW := 590.0
	if svBounds.Size.W > 200 {
		m.lastRightW = svBounds.Size.W
		docW = svBounds.Size.W - 20
	}
	availW := docW - 20
	y := 10.0
	nextTag := macTagDynBase

	for _, wd := range m.screen.Widgets {
		switch wd.Kind {
		case WidgetGroup:
			y += 6
			lbl := makeLabel(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 20}}, "— "+stripMnemonic(wd.Label)+" —", m.fontBold)
			m.docView.Send(sel("addSubview:"), lbl)
			y += 24

		case WidgetText:
			lbl := makeLabel(nsRect{Origin: nsPoint{X: 12, Y: y}, Size: nsSize{W: availW - 4, H: 20}}, wd.Text, m.fontBody)
			h := measureLabelHeight(lbl, availW-4)
			lbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: 12, Y: y}, Size: nsSize{W: availW - 4, H: h}})
			m.docView.Send(sel("addSubview:"), lbl)
			y += h + 6

		case WidgetAlert:
			body := wd.Text
			hdr := wd.Label
			if prefix := macAlertTonePrefix(wd.Tone); prefix != "" && !strings.Contains(strings.ToUpper(hdr), prefix) && !strings.HasPrefix(strings.ToUpper(body), prefix) {
				if hdr != "" {
					hdr = "[" + prefix + "] " + hdr
				} else {
					body = "[" + prefix + "] " + body
				}
			}
			if hdr != "" {
				body = hdr + "\n" + body
			}
			innerW := availW - 20
			probe := makeLabel(nsRect{Size: nsSize{W: innerW, H: 20}}, body, m.fontBody)
			rawH := measureLabelHeight(probe, innerW) + 14
			h := math.Min(210, math.Max(38, rawH))

			if rawH > 210 {
				// Long alerts (such as detailed battle charts) render in a scrollable read-only text box.
				sv, tv := makeScrollTextBox(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: h}}, m.fontBody, nsBorderBezel)
				tv.Send(sel("setString:"), nsString(body))
				applyAlertColorsToTextView(tv, wd.Tone)
				tv.Send(sel("scrollRangeToVisible:"), nsRange{Location: 0, Length: 0})
				m.docView.Send(sel("addSubview:"), sv)
			} else {
				box := autorelease(objc.ID(objc.GetClass("NSBox")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: h}}))
				box.Send(sel("setTitlePosition:"), uintptr(0)) // NSNoTitle
				applyAlertColorsToBox(box, probe, wd.Tone)
				probe.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: 8, Y: 4}, Size: nsSize{W: innerW, H: h - 10}})
				box.Send(sel("contentView")).Send(sel("addSubview:"), probe)
				m.docView.Send(sel("addSubview:"), box)
			}
			y += h + 8

		case WidgetReadOnlyBox:
			if wd.Label != "" {
				lbl := makeLabel(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 18}}, stripMnemonic(wd.Label), m.fontBold)
				m.docView.Send(sel("addSubview:"), lbl)
				y += 20
			}
			h := float64(min(280, max(90, macEstimateLines(wd.Text, int(availW-24), 7)*16+16)))
			sv, tv := makeScrollTextBox(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: h}}, m.fontMono, nsBorderBezel)
			tv.Send(sel("setString:"), nsString(wd.Text))
			if wd.Label != "" {
				tv.Send(sel("setAccessibilityLabel:"), nsString(stripMnemonic(wd.Label)))
			}
			tv.Send(sel("scrollRangeToVisible:"), nsRange{Location: 0, Length: 0})
			m.docView.Send(sel("addSubview:"), sv)
			y += h + 10

		case WidgetCheckBox:
			tag := nextTag
			nextTag++
			cb := makeToggleButton(nsRect{Origin: nsPoint{X: 12, Y: y}, Size: nsSize{W: availW - 4, H: 24}}, stripMnemonic(wd.Label), nsButtonTypeSwitch, m.controller, tag, m.fontBody)
			h := measureButtonHeight(cb, availW-4, 24)
			cb.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: 12, Y: y}, Size: nsSize{W: availW - 4, H: h}})
			if wd.Checked {
				cb.Send(sel("setState:"), nsControlStateOn)
			} else {
				cb.Send(sel("setState:"), nsControlStateOff)
			}
			cb.Send(sel("setEnabled:"), !wd.Disabled)
			m.docView.Send(sel("addSubview:"), cb)
			m.byTag[tag] = macBinding{kind: WidgetCheckBox, action: wd.Action, arg: wd.Arg, secondary: wd.Secondary, view: cb}
			y += h + 6

		case WidgetTextInput:
			lbl := makeLabel(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 18}}, stripMnemonic(wd.Label), m.fontBold)
			lh := measureLabelHeight(lbl, availW)
			lbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: lh}})
			m.docView.Send(sel("addSubview:"), lbl)
			y += lh + 2
			tf := autorelease(objc.ID(objc.GetClass("NSTextField")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 24}}))
			tf.Send(sel("setFont:"), m.fontBody)
			tf.Send(sel("setStringValue:"), nsString(wd.Text))
			tf.Send(sel("setAccessibilityLabel:"), nsString(stripMnemonic(wd.Label)))
			tf.Send(sel("setDelegate:"), m.controller)
			m.docView.Send(sel("addSubview:"), tf)
			m.textByView[tf] = macBinding{kind: WidgetTextInput, action: wd.Action, arg: wd.Arg, view: tf}
			y += 32

		case WidgetRadioGroup:
			// Native NSBox grouping sibling NSButtonTypeRadio buttons for automatic macOS exclusivity & VoiceOver grouping.
			radioW := availW - 28
			type builtOpt struct {
				rb  objc.ID
				h   float64
				tag int64
				b   macBinding
			}
			built := make([]builtOpt, 0, len(wd.Options))
			totalInnerH := 6.0
			for _, opt := range wd.Options {
				tag := nextTag
				nextTag++
				lbl := stripMnemonic(opt.Label)
				if opt.Note != "" {
					lbl += " — " + opt.Note
				}
				rb := makeToggleButton(nsRect{Size: nsSize{W: radioW, H: 22}}, lbl, nsButtonTypeRadio, m.controller, tag, m.fontBody)
				rh := measureButtonHeight(rb, radioW, 22)
				if opt.Selected {
					rb.Send(sel("setState:"), nsControlStateOn)
				} else {
					rb.Send(sel("setState:"), nsControlStateOff)
				}
				rb.Send(sel("setEnabled:"), !(opt.Disabled || wd.Disabled))
				arg1 := opt.Value
				arg2 := ""
				if wd.Arg != "" {
					arg1 = wd.Arg
					arg2 = opt.Value
				}
				built = append(built, builtOpt{
					rb:  rb,
					h:   rh,
					tag: tag,
					b:   macBinding{kind: WidgetRadioGroup, action: wd.Action, arg: arg1, secondary: arg2, view: rb},
				})
				totalInnerH += rh + 4.0
			}
			boxH := 26.0 + totalInnerH + 6.0
			box := autorelease(objc.ID(objc.GetClass("NSBox")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: boxH}}))
			box.Send(sel("setTitle:"), nsString(stripMnemonic(wd.Label)))
			boxContent := box.Send(sel("contentView"))
			contentBounds := objc.Send[nsRect](boxContent, sel("bounds"))
			curTop := contentBounds.Size.H - 6.0
			if curTop < totalInnerH {
				curTop = totalInnerH
			}
			// Inside NSBox contentView, default coordinate origin is bottom-left.
			for _, bo := range built {
				curTop -= bo.h
				bo.rb.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: 8, Y: math.Max(4, curTop)}, Size: nsSize{W: radioW, H: bo.h}})
				boxContent.Send(sel("addSubview:"), bo.rb)
				m.byTag[bo.tag] = bo.b
				curTop -= 4.0
			}
			m.docView.Send(sel("addSubview:"), box)
			y += boxH + 8

		case WidgetButton:
			tag := nextTag
			nextTag++
			font := m.fontBody
			if wd.Tone == "bad" || wd.Tone == "warn" {
				font = m.fontBold
			}
			lbl := stripMnemonic(wd.Label)
			btn := makePushButton(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 30}}, lbl, nsBezelStyleRegularSquare, m.controller, tag, font)
			bh := measurePushButtonHeight(btn, availW, 30)
			btn.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: bh}})
			btn.Send(sel("setEnabled:"), !wd.Disabled)
			if wd.Text != "" {
				btn.Send(sel("setAccessibilityHelp:"), nsString(wd.Text))
			}
			m.docView.Send(sel("addSubview:"), btn)
			m.byTag[tag] = macBinding{kind: WidgetButton, action: wd.Action, arg: wd.Arg, secondary: wd.Secondary, view: btn}
			y += bh + 3
			if wd.Text != "" {
				note := makeLabel(nsRect{Origin: nsPoint{X: 18, Y: y}, Size: nsSize{W: availW - 18, H: 18}}, wd.Text, m.fontBody)
				nh := measureLabelHeight(note, availW-18)
				note.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: 18, Y: y}, Size: nsSize{W: availW - 18, H: nh}})
				m.docView.Send(sel("addSubview:"), note)
				y += nh + 6
			} else {
				y += 4
			}
		}
	}

	docH := math.Max(480.0, y+16)
	m.docView.Send(sel("setFrame:"), nsRect{Size: nsSize{W: docW, H: docH}})
	m.layoutWindow()

	// Preserve scroll position when updating the same screen; reset to top on navigation.
	targetY := 0.0
	if prevTitle == m.screen.Title {
		clipH := objc.Send[nsRect](m.scrollVw.Send(sel("contentView")), sel("bounds")).Size.H
		maxY := math.Max(0, docH-clipH)
		targetY = math.Min(math.Max(0, prevScrollY), maxY)
	}
	m.docView.Send(sel("scrollPoint:"), nsPoint{X: 0, Y: targetY})
}

func (m *macUI) confirmDiscardUnsaved(title, info string) bool {
	if m.skipConfirm || !m.app.HasUnsavedProgress() {
		return true
	}
	alert := autorelease(allocInit("NSAlert"))
	alert.Send(sel("setAlertStyle:"), nsAlertStyleWarning)
	alert.Send(sel("setMessageText:"), nsString(title))
	alert.Send(sel("setInformativeText:"), nsString(info))
	alert.Send(sel("addButtonWithTitle:"), nsString("Discard & Continue"))
	alert.Send(sel("addButtonWithTitle:"), nsString("Cancel"))
	resp := objc.Send[int64](alert, sel("runModal"))
	return resp == nsAlertFirstButtonReturn
}

func (m *macUI) planSundial(prevPhase string, prevYear int, next web.UIState) *macSundialPlan {
	if m.skipConfirm || next.WorldMeta == nil {
		return nil
	}
	fromSpring := prevPhase == "council" || prevPhase == "field_camp"
	fromPrompt := prevPhase == "prompt"
	year := prevYear
	if next.Phase == "summary" && next.LastSummary != nil && next.LastSummary.Year > 0 {
		year = next.LastSummary.Year
	} else if year <= 0 {
		year = next.WorldMeta.Year
	}

	if fromSpring && next.Phase == "summary" {
		m.seasonReached = 3
		return &macSundialPlan{year: year, fromSeason: 0, toSeason: 3}
	}
	if fromSpring && next.Phase == "prompt" && next.PendingPrompt != nil {
		target := 1
		note := "War horns sound across the frontier..."
		if next.PendingPrompt.Season == "spring" {
			target = 0
			note = "Envoys & dispatches arrive at court..."
		}
		m.seasonReached = target
		return &macSundialPlan{year: year, fromSeason: 0, toSeason: target, interruptNote: note}
	}
	if fromPrompt && next.Phase == "prompt" && next.PendingPrompt != nil {
		target := 1
		if next.PendingPrompt.Season == "spring" {
			target = 0
		}
		if target > m.seasonReached {
			start := max(0, m.seasonReached+1)
			m.seasonReached = target
			return &macSundialPlan{year: year, fromSeason: start, toSeason: target, interruptNote: "Campaigns & battles join..."}
		}
		return nil
	}
	if fromPrompt && next.Phase == "summary" {
		start := max(2, m.seasonReached+1)
		m.seasonReached = 3
		return &macSundialPlan{year: year, fromSeason: min(start, 3), toSeason: 3}
	}
	return nil
}

func (m *macUI) stopSundial() {
	if m.sundialTimer != 0 {
		m.sundialTimer.Send(sel("invalidate"))
		m.sundialTimer = 0
	}
	m.sundialActive = false
}

func (m *macUI) startSundial(plan *macSundialPlan) {
	if plan == nil {
		m.rebuildScreen()
		return
	}
	m.stopSundial()
	m.sundialActive = true
	m.sundialYear = plan.year
	m.sundialStep = plan.fromSeason * 3
	m.sundialLastStep = plan.toSeason*3 + 2
	m.sundialNote = plan.interruptNote
	m.rebuildScreen()
	m.sundialTimer = objc.ID(objc.GetClass("NSTimer")).Send(
		sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"),
		float64(0.17), m.controller, sel("onSundialTick:"), objc.ID(0), true,
	)
}

func (m *macUI) onSundialTick() {
	if !m.sundialActive {
		m.stopSundial()
		return
	}
	if m.sundialStep >= m.sundialLastStep {
		m.stopSundial()
		m.rebuildScreen()
		return
	}
	m.sundialStep++
	m.rebuildScreen()
}

func (m *macUI) dispatchAndRefresh(action, arg, arg2 string) {
	if m.sundialActive {
		m.stopSundial()
		m.rebuildScreen()
		return
	}
	prevSt := m.app.State()
	prevPhase := prevSt.Phase
	prevYear := 0
	if prevSt.WorldMeta != nil {
		prevYear = prevSt.WorldMeta.Year
	}

	m.app.Dispatch(action, arg, arg2)
	nextSt := m.app.State()

	if nextSt.Phase == "council" || nextSt.Phase == "field_camp" || nextSt.Phase == "title" {
		m.seasonReached = -1
		m.pendingSundial = nil
	}

	if action == "next_dispatch" {
		if !m.app.HasPendingDispatch() && m.pendingSundial != nil {
			plan := m.pendingSundial
			m.pendingSundial = nil
			m.startSundial(plan)
			return
		}
		m.rebuildScreen()
		return
	}

	if plan := m.planSundial(prevPhase, prevYear, nextSt); plan != nil {
		if m.app.HasPendingDispatch() {
			m.pendingSundial = plan
			m.rebuildScreen()
			return
		}
		m.startSundial(plan)
		return
	}
	m.rebuildScreen()
}

func (m *macUI) handleControl(sender objc.ID) {
	if m.rebuilding {
		return
	}
	tag := objc.Send[int64](sender, sel("tag"))
	if m.sundialActive {
		m.stopSundial()
		m.rebuildScreen()
		return
	}
	switch tag {
	case macTagBack:
		if m.screen.CanBack {
			m.dispatchAndRefresh("back", "", "")
		}
		return
	case macTagPrimary:
		if m.screen.PrimaryAction != "" {
			m.dispatchAndRefresh(m.screen.PrimaryAction, m.screen.PrimaryArg, "")
		}
		return
	}
	if b, ok := m.byTag[tag]; ok {
		m.dispatchAndRefresh(b.action, b.arg, b.secondary)
	}
}

func (m *macUI) handleMenu(sender objc.ID) {
	if m.sundialActive {
		m.stopSundial()
	}
	tag := objc.Send[int64](sender, sel("tag"))
	switch tag {
	case macMenuNewGame:
		if !m.confirmDiscardUnsaved("New / Load Chronicle", "Return to the title screen? Any unsaved progress in the current game will be lost.") {
			return
		}
		m.seasonReached = -1
		m.pendingSundial = nil
		m.app.Dispatch("return_title", "", "")
	case macMenuSaveCopy:
		if m.screen.CanSave {
			m.app.Dispatch("overlay", "save", "")
		}
	case macMenuOverview:
		if m.screen.InGame {
			m.app.Dispatch("overlay", "overview", "")
		}
	case macMenuChronicle:
		if m.screen.InGame {
			m.app.Dispatch("overlay", "chronicle", "")
		}
	case macMenuHelp:
		m.app.Dispatch("overlay", "help", "")
	case macMenuSteward:
		if m.app.State().Phase == "council" {
			m.app.Dispatch("door", "steward", "")
		}
	case macMenuScholars:
		if m.app.State().Phase == "council" {
			m.app.Dispatch("door", "scholars", "")
		}
	case macMenuMarshal:
		if m.app.State().Phase == "council" {
			m.app.Dispatch("door", "marshal", "")
		}
	case macMenuEnvoys:
		if m.app.State().Phase == "council" {
			m.app.Dispatch("door", "envoys", "")
		}
	case macMenuTemple:
		if m.app.State().Phase == "council" {
			m.app.Dispatch("door", "temple", "")
		}
	default:
		return
	}
	m.rebuildScreen()
}

func (m *macUI) handleTextChange(notif objc.ID) {
	if m.rebuilding {
		return
	}
	field := notif.Send(sel("object"))
	if b, ok := m.textByView[field]; ok {
		s := fromNSString(field.Send(sel("stringValue")))
		m.app.Dispatch(b.action, s, "")
	}
}

func (m *macUI) handleMapClick(view, event objc.ID) {
	if !m.screen.ShowMap || len(m.mapRegions) == 0 || m.mapW <= 0 || m.mapH <= 0 {
		return
	}
	winPt := objc.Send[nsPoint](event, sel("locationInWindow"))
	localPt := objc.Send[nsPoint](view, sel("convertPoint:fromView:"), winPt, objc.ID(0))
	bounds := objc.Send[nsRect](view, sel("bounds"))
	if bounds.Size.W <= 0 || bounds.Size.H <= 0 {
		return
	}
	// Convert from bottom-left AppKit coordinates to top-left bitmap coordinates.
	px := int(localPt.X * float64(m.mapW) / bounds.Size.W)
	py := int((bounds.Size.H - localPt.Y) * float64(m.mapH) / bounds.Size.H)
	if hit, ok := HitTestMap(m.mapRegions, px, py); ok {
		if m.app.ClickMap(hit.OwnerID) {
			m.rebuildScreen()
		}
	}
}

func rgbaToNSImage(img *image.RGBA) objc.ID {
	if img == nil {
		return 0
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return 0
	}
	data := buf.Bytes()
	if len(data) == 0 {
		return 0
	}
	nsData := objc.ID(objc.GetClass("NSData")).Send(
		sel("dataWithBytes:length:"),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
	)
	return autorelease(objc.ID(objc.GetClass("NSImage")).Send(sel("alloc")).Send(sel("initWithData:"), nsData))
}

func makeLabel(frame nsRect, text string, font objc.ID) objc.ID {
	tf := autorelease(objc.ID(objc.GetClass("NSTextField")).Send(sel("alloc")).Send(sel("initWithFrame:"), frame))
	tf.Send(sel("setBezeled:"), false)
	tf.Send(sel("setDrawsBackground:"), false)
	tf.Send(sel("setEditable:"), false)
	tf.Send(sel("setSelectable:"), true)
	tf.Send(sel("setFocusRingType:"), nsFocusRingNone)
	tf.Send(sel("setUsesSingleLineMode:"), false)
	tf.Send(sel("setLineBreakMode:"), nsLineBreakByWordWrapping)
	if cell := tf.Send(sel("cell")); cell != 0 {
		cell.Send(sel("setWraps:"), true)
		cell.Send(sel("setScrollable:"), false)
		cell.Send(sel("setLineBreakMode:"), nsLineBreakByWordWrapping)
	}
	if font != 0 {
		tf.Send(sel("setFont:"), font)
	}
	tf.Send(sel("setStringValue:"), nsString(text))
	return tf
}

func makePushButton(frame nsRect, title string, bezel uintptr, target objc.ID, tag int64, font objc.ID) objc.ID {
	btn := autorelease(objc.ID(objc.GetClass("NSButton")).Send(sel("alloc")).Send(sel("initWithFrame:"), frame))
	btn.Send(sel("setButtonType:"), nsButtonTypeMomentaryPushIn)
	btn.Send(sel("setBezelStyle:"), bezel)
	btn.Send(sel("setTitle:"), nsString(title))
	if font != 0 {
		btn.Send(sel("setFont:"), font)
	}
	if bezel == nsBezelStyleRegularSquare {
		btn.Send(sel("setAlignment:"), nsTextAlignmentLeft)
		if cell := btn.Send(sel("cell")); cell != 0 {
			cell.Send(sel("setWraps:"), true)
			cell.Send(sel("setLineBreakMode:"), nsLineBreakByWordWrapping)
		}
	}
	btn.Send(sel("setTarget:"), target)
	btn.Send(sel("setAction:"), sel("onControl:"))
	btn.Send(sel("setTag:"), tag)
	return btn
}

func makeToggleButton(frame nsRect, title string, btnType uintptr, target objc.ID, tag int64, font objc.ID) objc.ID {
	btn := autorelease(objc.ID(objc.GetClass("NSButton")).Send(sel("alloc")).Send(sel("initWithFrame:"), frame))
	btn.Send(sel("setButtonType:"), btnType)
	btn.Send(sel("setTitle:"), nsString(title))
	if font != 0 {
		btn.Send(sel("setFont:"), font)
	}
	if cell := btn.Send(sel("cell")); cell != 0 {
		cell.Send(sel("setWraps:"), true)
		cell.Send(sel("setLineBreakMode:"), nsLineBreakByWordWrapping)
	}
	btn.Send(sel("setTarget:"), target)
	btn.Send(sel("setAction:"), sel("onControl:"))
	btn.Send(sel("setTag:"), tag)
	return btn
}

func makeScrollTextBox(frame nsRect, font objc.ID, border uintptr) (sv, tv objc.ID) {
	sv = autorelease(objc.ID(objc.GetClass("NSScrollView")).Send(sel("alloc")).Send(sel("initWithFrame:"), frame))
	sv.Send(sel("setHasVerticalScroller:"), true)
	sv.Send(sel("setAutohidesScrollers:"), true)
	sv.Send(sel("setBorderType:"), border)

	innerW := math.Max(40, frame.Size.W-16)
	tv = autorelease(objc.ID(objc.GetClass("NSTextView")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Size: nsSize{W: innerW, H: frame.Size.H}}))
	tv.Send(sel("setEditable:"), false)
	tv.Send(sel("setSelectable:"), true)
	tv.Send(sel("setTextContainerInset:"), nsSize{W: 4, H: 4})
	tv.Send(sel("setVerticallyResizable:"), true)
	tv.Send(sel("setHorizontallyResizable:"), false)
	tv.Send(sel("setMinSize:"), nsSize{W: 0, H: frame.Size.H})
	tv.Send(sel("setMaxSize:"), nsSize{W: 1e7, H: 1e7})
	if tc := tv.Send(sel("textContainer")); tc != 0 {
		tc.Send(sel("setContainerSize:"), nsSize{W: innerW, H: 1e7})
		tc.Send(sel("setWidthTracksTextView:"), true)
	}
	if font != 0 {
		tv.Send(sel("setFont:"), font)
	}
	sv.Send(sel("setDocumentView:"), tv)
	return sv, tv
}

func syncScrollTextWidth(sv, tv objc.ID) {
	if sv == 0 || tv == 0 {
		return
	}
	cs := objc.Send[nsSize](sv, sel("contentSize"))
	if cs.W < 40 {
		return
	}
	fr := objc.Send[nsRect](tv, sel("frame"))
	tv.Send(sel("setFrame:"), nsRect{Origin: fr.Origin, Size: nsSize{W: cs.W, H: math.Max(cs.H, fr.Size.H)}})
	tv.Send(sel("setMinSize:"), nsSize{W: 0, H: cs.H})
	if tc := tv.Send(sel("textContainer")); tc != 0 {
		tc.Send(sel("setContainerSize:"), nsSize{W: cs.W, H: 1e7})
	}
}

func measureLabelHeight(tf objc.ID, width float64) float64 {
	if cell := tf.Send(sel("cell")); cell != 0 {
		sz := objc.Send[nsSize](cell, sel("cellSizeForBounds:"), nsRect{Size: nsSize{W: math.Max(40, width), H: 10000}})
		return math.Max(18, math.Ceil(sz.H)+4)
	}
	return 20
}

func measureButtonHeight(btn objc.ID, width, minH float64) float64 {
	if cell := btn.Send(sel("cell")); cell != 0 {
		sz := objc.Send[nsSize](cell, sel("cellSizeForBounds:"), nsRect{Size: nsSize{W: math.Max(40, width), H: 10000}})
		return math.Max(minH, math.Ceil(sz.H)+4)
	}
	return minH
}

func measurePushButtonHeight(btn objc.ID, width, minH float64) float64 {
	if cell := btn.Send(sel("cell")); cell != 0 {
		sz := objc.Send[nsSize](cell, sel("cellSizeForBounds:"), nsRect{Size: nsSize{W: math.Max(40, width-16), H: 10000}})
		return math.Max(minH, math.Ceil(sz.H)+12)
	}
	return minH
}

func macAlertTonePrefix(tone string) string {
	switch tone {
	case "bad":
		return "URGENT"
	case "warn":
		return "WARNING"
	default:
		return ""
	}
}

func applyAlertColorsToBox(box, lbl objc.ID, tone string) {
	switch tone {
	case "bad":
		box.Send(sel("setBoxType:"), nsBoxCustom)
		box.Send(sel("setFillColor:"), rgbColor(0xFC, 0xE6, 0xE6))
		box.Send(sel("setBorderColor:"), rgbColor(0xC8, 0x6A, 0x6A))
		box.Send(sel("setBorderWidth:"), float64(1.0))
		box.Send(sel("setCornerRadius:"), float64(5.0))
		lbl.Send(sel("setTextColor:"), rgbColor(0x7A, 0x0B, 0x0B))
	case "warn":
		box.Send(sel("setBoxType:"), nsBoxCustom)
		box.Send(sel("setFillColor:"), rgbColor(0xFF, 0xF4, 0xD6))
		box.Send(sel("setBorderColor:"), rgbColor(0xC4, 0x9B, 0x38))
		box.Send(sel("setBorderWidth:"), float64(1.0))
		box.Send(sel("setCornerRadius:"), float64(5.0))
		lbl.Send(sel("setTextColor:"), rgbColor(0x5C, 0x38, 0x00))
	case "good":
		box.Send(sel("setBoxType:"), nsBoxCustom)
		box.Send(sel("setFillColor:"), rgbColor(0xE8, 0xF5, 0xE8))
		box.Send(sel("setBorderColor:"), rgbColor(0x6A, 0xA6, 0x72))
		box.Send(sel("setBorderWidth:"), float64(1.0))
		box.Send(sel("setCornerRadius:"), float64(5.0))
		lbl.Send(sel("setTextColor:"), rgbColor(0x14, 0x52, 0x1D))
	default:
		box.Send(sel("setBoxType:"), nsBoxPrimary)
	}
}

func applyAlertColorsToTextView(tv objc.ID, tone string) {
	switch tone {
	case "bad":
		tv.Send(sel("setBackgroundColor:"), rgbColor(0xFC, 0xE6, 0xE6))
		tv.Send(sel("setTextColor:"), rgbColor(0x7A, 0x0B, 0x0B))
	case "warn":
		tv.Send(sel("setBackgroundColor:"), rgbColor(0xFF, 0xF4, 0xD6))
		tv.Send(sel("setTextColor:"), rgbColor(0x5C, 0x38, 0x00))
	case "good":
		tv.Send(sel("setBackgroundColor:"), rgbColor(0xE8, 0xF5, 0xE8))
		tv.Send(sel("setTextColor:"), rgbColor(0x14, 0x52, 0x1D))
	}
}

func rgbColor(r, g, b uint8) objc.ID {
	return objc.ID(objc.GetClass("NSColor")).Send(
		sel("colorWithSRGBRed:green:blue:alpha:"),
		float64(r)/255.0, float64(g)/255.0, float64(b)/255.0, float64(1.0),
	)
}

func sel(name string) objc.SEL {
	return objc.RegisterName(name)
}

func allocInit(className string) objc.ID {
	return objc.ID(objc.GetClass(className)).Send(sel("alloc")).Send(sel("init"))
}

func allocInitClass(cls objc.Class) objc.ID {
	return objc.ID(cls).Send(sel("alloc")).Send(sel("init"))
}

func autorelease(id objc.ID) objc.ID {
	if id != 0 {
		id.Send(sel("autorelease"))
	}
	return id
}

func nsString(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), s)
}

func fromNSString(id objc.ID) string {
	if id == 0 {
		return ""
	}
	ptr := objc.Send[*byte](id, sel("UTF8String"))
	if ptr == nil {
		return ""
	}
	var out []byte
	for p := ptr; *p != 0; p = (*byte)(unsafe.Add(unsafe.Pointer(p), 1)) {
		out = append(out, *p)
	}
	return string(out)
}

// stripMnemonic removes Windows Alt-key '&X' shortcut markers while preserving literal
// ampersands written as '& ' (e.g., "Taxes & Coinage") or '&&'.
func stripMnemonic(s string) string {
	s = strings.ReplaceAll(s, "&&", "\x00")
	s = strings.ReplaceAll(s, "& ", "\x00 ")
	s = strings.ReplaceAll(s, "&", "")
	return strings.ReplaceAll(s, "\x00", "&")
}

func macEstimateLines(s string, widthPx, avgCharPx int) int {
	if widthPx < 40 {
		widthPx = 40
	}
	cols := max(12, widthPx/max(1, avgCharPx))
	total := 0
	for _, line := range strings.Split(s, "\n") {
		if len(line) == 0 {
			total++
		} else {
			total += (len(line) + cols - 1) / cols
		}
	}
	return max(1, total)
}
