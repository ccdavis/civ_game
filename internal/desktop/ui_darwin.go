//go:build darwin

package desktop

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"runtime"
	"strings"
	"structs"
	"unsafe"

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

	nsControlStateOff int64 = 0
	nsControlStateOn  int64 = 1

	nsImageScaleProportionallyUpOrDown uintptr = 3
	nsBoxPrimary                       uintptr = 0
	nsFocusRingNone                    uintptr = 1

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
	artAltLbl objc.ID
	scrollVw  objc.ID
	docView   objc.ID
	fbLbl     objc.ID
	statusLbl objc.ID
	btnBack   objc.ID
	btnPrim   objc.ID

	fontTitle objc.ID
	fontBold  objc.ID
	fontBody  objc.ID
	fontMono  objc.ID

	screen     Screen
	mapRegions []MapHitRegion
	mapW, mapH int

	byTag      map[int64]macBinding
	textByView map[objc.ID]macBinding
	rebuilding bool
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

	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("alloc")).Send(sel("init"))
	defer pool.Send(sel("drain"))

	m := &macUI{
		app:        app,
		byTag:      make(map[int64]macBinding),
		textByView: make(map[objc.ID]macBinding),
	}
	activeMacUI = m

	flippedCls, mapCls, ctrlCls, err := registerMacClasses()
	if err != nil {
		return err
	}

	m.nsApp = objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
	m.nsApp.Send(sel("setActivationPolicy:"), int64(0)) // NSApplicationActivationPolicyRegular

	m.controller = objc.ID(ctrlCls).Send(sel("alloc")).Send(sel("init"))
	m.nsApp.Send(sel("setDelegate:"), m.controller)

	m.buildMenus()
	m.initFonts()
	m.buildWindow(flippedCls, mapCls)
	m.rebuildScreen()
	m.layoutWindow()

	m.window.Send(sel("center"))
	m.window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	m.nsApp.Send(sel("activateIgnoringOtherApps:"), true)
	m.nsApp.Send(sel("run"))
	return nil
}

func registerMacClasses() (flippedCls, mapCls, ctrlCls objc.Class, err error) {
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
				Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"),
				Fn:  func(_ objc.ID, _ objc.SEL, _ objc.ID) bool { return true },
			},
		},
	)
	if err != nil {
		return 0, 0, 0, err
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
	menuBar := allocInit("NSMenu")

	addTopMenu := func(title string) objc.ID {
		item := allocInit("NSMenuItem")
		sub := objc.ID(objc.GetClass("NSMenu")).Send(sel("alloc")).Send(sel("initWithTitle:"), nsString(title))
		item.Send(sel("setSubmenu:"), sub)
		menuBar.Send(sel("addItem:"), item)
		return sub
	}
	addItem := func(menu objc.ID, title, key string, action string, target objc.ID, tag int64) {
		it := objc.ID(objc.GetClass("NSMenuItem")).Send(sel("alloc")).Send(
			sel("initWithTitle:action:keyEquivalent:"),
			nsString(title), sel(action), nsString(key),
		)
		if target != 0 {
			it.Send(sel("setTarget:"), target)
		}
		it.Send(sel("setTag:"), tag)
		menu.Send(sel("addItem:"), it)
	}

	appMenu := addTopMenu("Kalyria")
	addItem(appMenu, "Quit Kalyria", "q", "terminate:", m.nsApp, 0)

	fileMenu := addTopMenu("File")
	addItem(fileMenu, "New / Load Chronicle...", "n", "onMenu:", m.controller, macMenuNewGame)
	addItem(fileMenu, "Save Copy to Disk...", "s", "onMenu:", m.controller, macMenuSaveCopy)

	viewMenu := addTopMenu("View")
	addItem(viewMenu, "Realm Overview", "o", "onMenu:", m.controller, macMenuOverview)
	addItem(viewMenu, "Chronicle", "l", "onMenu:", m.controller, macMenuChronicle)
	addItem(viewMenu, "Keyboard & VoiceOver Help", "?", "onMenu:", m.controller, macMenuHelp)

	councilMenu := addTopMenu("Council")
	addItem(councilMenu, "1. The Steward", "1", "onMenu:", m.controller, macMenuSteward)
	addItem(councilMenu, "2. The Scholars", "2", "onMenu:", m.controller, macMenuScholars)
	addItem(councilMenu, "3. The Marshal", "3", "onMenu:", m.controller, macMenuMarshal)
	addItem(councilMenu, "4. The Envoys", "4", "onMenu:", m.controller, macMenuEnvoys)
	addItem(councilMenu, "5. The Temple", "5", "onMenu:", m.controller, macMenuTemple)

	m.nsApp.Send(sel("setMainMenu:"), menuBar)
}

func (m *macUI) buildWindow(flippedCls, mapCls objc.Class) {
	frame := nsRect{Origin: nsPoint{X: 100, Y: 100}, Size: nsSize{W: 1060, H: 720}}
	style := nsWindowStyleTitled | nsWindowStyleClosable | nsWindowStyleMiniaturizable | nsWindowStyleResizable
	m.window = objc.ID(objc.GetClass("NSWindow")).Send(sel("alloc")).Send(
		sel("initWithContentRect:styleMask:backing:defer:"),
		frame, style, nsBackingStoreBuffered, false,
	)
	m.window.Send(sel("setTitle:"), nsString("Kalyria — Classical Civilization Chronicle"))
	m.window.Send(sel("setDelegate:"), m.controller)

	m.contentView = m.window.Send(sel("contentView"))

	m.titleLbl = makeLabel(nsRect{}, "", m.fontTitle)
	m.subLbl = makeLabel(nsRect{}, "", m.fontBody)
	m.artAltLbl = makeLabel(nsRect{}, "", m.fontBody)
	m.fbLbl = makeLabel(nsRect{}, "", m.fontBold)
	m.statusLbl = makeLabel(nsRect{}, "", m.fontBody)

	m.mapView = objc.ID(mapCls).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{})
	m.mapView.Send(sel("setImageScaling:"), nsImageScaleProportionallyUpOrDown)
	m.mapView.Send(sel("setAccessibilityRoleDescription:"), nsString("Interactive map of Kalyria"))

	m.artView = objc.ID(objc.GetClass("NSImageView")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{})
	m.artView.Send(sel("setImageScaling:"), nsImageScaleProportionallyUpOrDown)

	m.scrollVw = objc.ID(objc.GetClass("NSScrollView")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{})
	m.scrollVw.Send(sel("setHasVerticalScroller:"), true)
	m.scrollVw.Send(sel("setBorderType:"), uintptr(2)) // NSBezelBorder

	m.docView = objc.ID(flippedCls).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Size: nsSize{W: 580, H: 520}})
	m.scrollVw.Send(sel("setDocumentView:"), m.docView)

	m.btnBack = makeButton(nsRect{}, "Back", nsButtonTypeMomentaryPushIn, m.controller, macTagBack, m.fontBody)
	m.btnBack.Send(sel("setKeyEquivalent:"), nsString("\x1b"))

	m.btnPrim = makeButton(nsRect{}, "Begin Reign", nsButtonTypeMomentaryPushIn, m.controller, macTagPrimary, m.fontBold)
	m.btnPrim.Send(sel("setKeyEquivalent:"), nsString("\r"))

	for _, v := range []objc.ID{m.titleLbl, m.subLbl, m.mapView, m.artView, m.artAltLbl, m.scrollVw, m.fbLbl, m.btnBack, m.btnPrim, m.statusLbl} {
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
	statusH := 22.0
	footerH := 38.0
	topH := 56.0

	// AppKit default NSView origin is bottom-left!
	m.titleLbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: ch - 30}, Size: nsSize{W: cw - pad*2, H: 24}})
	m.subLbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: ch - 52}, Size: nsSize{W: cw - pad*2, H: 20}})

	bodyBottom := statusH + footerH + pad
	bodyH := ch - topH - bodyBottom
	if bodyH < 150 {
		bodyH = 150
	}

	leftW := cw * 0.39
	if leftW < 300 {
		leftW = 300
	}
	if leftW > 460 {
		leftW = 460
	}
	rightX := pad + leftW + pad
	rightW := cw - rightX - pad

	altH := 48.0
	visBottom := bodyBottom + altH + 6
	visH := bodyH - altH - 6

	m.artAltLbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: bodyBottom}, Size: nsSize{W: leftW, H: altH}})

	if m.screen.ShowMap {
		mapH := visH * 0.58
		artH := visH - mapH - 6
		m.mapView.Send(sel("setHidden:"), false)
		m.mapView.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: visBottom + artH + 6}, Size: nsSize{W: leftW, H: mapH}})
		m.artView.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: visBottom}, Size: nsSize{W: leftW, H: artH}})
		m.renderMapAndArt(int(leftW), int(mapH), int(leftW), int(artH))
	} else {
		m.mapView.Send(sel("setHidden:"), true)
		m.artView.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: visBottom}, Size: nsSize{W: leftW, H: visH}})
		m.renderMapAndArt(0, 0, int(leftW), int(visH))
	}

	m.scrollVw.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: rightX, Y: bodyBottom}, Size: nsSize{W: rightW, H: bodyH}})

	footerY := statusH + 8
	primW := 175.0
	backW := 100.0
	m.btnPrim.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: cw - pad - primW, Y: footerY}, Size: nsSize{W: primW, H: 30}})
	m.btnBack.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: cw - pad - primW - 8 - backW, Y: footerY}, Size: nsSize{W: backW, H: 30}})
	m.fbLbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: footerY + 4}, Size: nsSize{W: cw - pad*2 - primW - backW - 18, H: 24}})
	m.statusLbl.Send(sel("setFrame:"), nsRect{Origin: nsPoint{X: pad, Y: 4}, Size: nsSize{W: cw - pad*2, H: 18}})
}

func (m *macUI) renderMapAndArt(mw, mh, aw, ah int) {
	if mw > 20 && mh > 20 {
		img, regs := m.screen.MapImage(mw, mh)
		m.mapRegions = regs
		m.mapW, m.mapH = img.Bounds().Dx(), img.Bounds().Dy()
		if nsImg := rgbaToNSImage(img); nsImg != 0 {
			m.mapView.Send(sel("setImage:"), nsImg)
		}
		m.mapView.Send(sel("setAccessibilityLabel:"), nsString(m.screen.MapCaption))
	} else {
		m.mapRegions = nil
	}
	if aw > 20 && ah > 20 {
		artImg, _ := m.screen.PictureImage(aw, ah)
		if nsImg := rgbaToNSImage(artImg); nsImg != 0 {
			m.artView.Send(sel("setImage:"), nsImg)
		}
		m.artView.Send(sel("setAccessibilityLabel:"), nsString(m.screen.PictureAlt))
	}
}

func (m *macUI) rebuildScreen() {
	m.rebuilding = true
	defer func() { m.rebuilding = false }()

	m.screen = m.app.Screen()
	m.window.Send(sel("setTitle:"), nsString(m.screen.WindowTitle))
	m.titleLbl.Send(sel("setStringValue:"), nsString(m.screen.Title))
	m.subLbl.Send(sel("setStringValue:"), nsString(m.screen.Subtitle))
	m.artAltLbl.Send(sel("setStringValue:"), nsString(m.screen.PictureAlt))
	m.statusLbl.Send(sel("setStringValue:"), nsString(m.screen.StatusBar))

	fb := m.screen.FeedbackMsg
	if fb != "" && !m.screen.FeedbackOK && !strings.HasPrefix(fb, "Error:") {
		fb = "Error: " + fb
	}
	if fb == "" {
		fb = m.screen.MapCaption
	}
	m.fbLbl.Send(sel("setStringValue:"), nsString(fb))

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

	docW := 580.0
	if b := objc.Send[nsRect](m.scrollVw, sel("bounds")); b.Size.W > 200 {
		docW = b.Size.W - 26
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
			h := float64(macEstimateLines(wd.Text, int(availW), 7)*17 + 6)
			lbl := makeLabel(nsRect{Origin: nsPoint{X: 12, Y: y}, Size: nsSize{W: availW - 4, H: h}}, wd.Text, m.fontBody)
			m.docView.Send(sel("addSubview:"), lbl)
			y += h + 6

		case WidgetAlert:
			body := wd.Text
			if wd.Label != "" {
				body = wd.Label + "\n" + body
			}
			h := float64(min(180, max(38, macEstimateLines(body, int(availW-16), 7)*17+14)))
			box := objc.ID(objc.GetClass("NSBox")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: h}})
			box.Send(sel("setBoxType:"), nsBoxPrimary)
			box.Send(sel("setTitlePosition:"), uintptr(0)) // NSNoTitle
			lbl := makeLabel(nsRect{Origin: nsPoint{X: 8, Y: 4}, Size: nsSize{W: availW - 20, H: h - 10}}, body, m.fontBody)
			box.Send(sel("contentView")).Send(sel("addSubview:"), lbl)
			m.docView.Send(sel("addSubview:"), box)
			y += h + 8

		case WidgetReadOnlyBox:
			if wd.Label != "" {
				lbl := makeLabel(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 18}}, stripMnemonic(wd.Label), m.fontBold)
				m.docView.Send(sel("addSubview:"), lbl)
				y += 20
			}
			h := float64(min(280, max(90, macEstimateLines(wd.Text, int(availW-24), 7)*16+16)))
			sv := objc.ID(objc.GetClass("NSScrollView")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: h}})
			sv.Send(sel("setHasVerticalScroller:"), true)
			sv.Send(sel("setBorderType:"), uintptr(2))
			tv := objc.ID(objc.GetClass("NSTextView")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Size: nsSize{W: availW - 18, H: h}})
			tv.Send(sel("setEditable:"), false)
			tv.Send(sel("setSelectable:"), true)
			tv.Send(sel("setFont:"), m.fontMono)
			tv.Send(sel("setString:"), nsString(wd.Text))
			if wd.Label != "" {
				tv.Send(sel("setAccessibilityLabel:"), nsString(stripMnemonic(wd.Label)))
			}
			sv.Send(sel("setDocumentView:"), tv)
			m.docView.Send(sel("addSubview:"), sv)
			y += h + 10

		case WidgetCheckBox:
			tag := nextTag
			nextTag++
			cb := makeButton(nsRect{Origin: nsPoint{X: 12, Y: y}, Size: nsSize{W: availW - 4, H: 24}}, stripMnemonic(wd.Label), nsButtonTypeSwitch, m.controller, tag, m.fontBody)
			if wd.Checked {
				cb.Send(sel("setState:"), nsControlStateOn)
			} else {
				cb.Send(sel("setState:"), nsControlStateOff)
			}
			cb.Send(sel("setEnabled:"), !wd.Disabled)
			m.docView.Send(sel("addSubview:"), cb)
			m.byTag[tag] = macBinding{kind: WidgetCheckBox, action: wd.Action, arg: wd.Arg, secondary: wd.Secondary, view: cb}
			y += 28

		case WidgetTextInput:
			lbl := makeLabel(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 18}}, stripMnemonic(wd.Label), m.fontBold)
			m.docView.Send(sel("addSubview:"), lbl)
			y += 20
			tf := objc.ID(objc.GetClass("NSTextField")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 24}})
			tf.Send(sel("setFont:"), m.fontBody)
			tf.Send(sel("setStringValue:"), nsString(wd.Text))
			tf.Send(sel("setAccessibilityLabel:"), nsString(stripMnemonic(wd.Label)))
			tf.Send(sel("setDelegate:"), m.controller)
			m.docView.Send(sel("addSubview:"), tf)
			m.textByView[tf] = macBinding{kind: WidgetTextInput, action: wd.Action, arg: wd.Arg, view: tf}
			y += 32

		case WidgetRadioGroup:
			// Native NSBox grouping sibling NSButtonTypeRadio buttons for automatic macOS exclusivity & VoiceOver grouping.
			optH := 24.0
			boxH := 28.0 + float64(len(wd.Options))*optH + 10.0
			box := objc.ID(objc.GetClass("NSBox")).Send(sel("alloc")).Send(sel("initWithFrame:"), nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: boxH}})
			box.Send(sel("setTitle:"), nsString(stripMnemonic(wd.Label)))
			boxContent := box.Send(sel("contentView"))
			// Inside NSBox contentView, default coordinate origin is bottom-left.
			for i, opt := range wd.Options {
				tag := nextTag
				nextTag++
				lbl := stripMnemonic(opt.Label)
				if opt.Note != "" {
					lbl += " — " + opt.Note
				}
				ry := float64(len(wd.Options)-1-i)*optH + 6.0
				rb := makeButton(nsRect{Origin: nsPoint{X: 8, Y: ry}, Size: nsSize{W: availW - 28, H: 22}}, lbl, nsButtonTypeRadio, m.controller, tag, m.fontBody)
				if opt.Selected {
					rb.Send(sel("setState:"), nsControlStateOn)
				} else {
					rb.Send(sel("setState:"), nsControlStateOff)
				}
				rb.Send(sel("setEnabled:"), !(opt.Disabled || wd.Disabled))
				boxContent.Send(sel("addSubview:"), rb)
				arg1 := opt.Value
				arg2 := ""
				if wd.Arg != "" {
					arg1 = wd.Arg
					arg2 = opt.Value
				}
				m.byTag[tag] = macBinding{kind: WidgetRadioGroup, action: wd.Action, arg: arg1, secondary: arg2, view: rb}
			}
			m.docView.Send(sel("addSubview:"), box)
			y += boxH + 8

		case WidgetButton:
			tag := nextTag
			nextTag++
			btn := makeButton(nsRect{Origin: nsPoint{X: 10, Y: y}, Size: nsSize{W: availW, H: 30}}, stripMnemonic(wd.Label), nsButtonTypeMomentaryPushIn, m.controller, tag, m.fontBody)
			btn.Send(sel("setEnabled:"), !wd.Disabled)
			if wd.Text != "" {
				btn.Send(sel("setAccessibilityHelp:"), nsString(wd.Text))
			}
			m.docView.Send(sel("addSubview:"), btn)
			m.byTag[tag] = macBinding{kind: WidgetButton, action: wd.Action, arg: wd.Arg, secondary: wd.Secondary, view: btn}
			y += 32
			if wd.Text != "" {
				nh := float64(macEstimateLines(wd.Text, int(availW-16), 7)*16 + 4)
				note := makeLabel(nsRect{Origin: nsPoint{X: 18, Y: y}, Size: nsSize{W: availW - 18, H: nh}}, wd.Text, m.fontBody)
				m.docView.Send(sel("addSubview:"), note)
				y += nh + 6
			} else {
				y += 4
			}
		}
	}

	m.docView.Send(sel("setFrame:"), nsRect{Size: nsSize{W: docW, H: max(480.0, y+16)}})
	m.layoutWindow()
}

func (m *macUI) handleControl(sender objc.ID) {
	if m.rebuilding {
		return
	}
	tag := objc.Send[int64](sender, sel("tag"))
	switch tag {
	case macTagBack:
		if m.screen.CanBack {
			m.app.Dispatch("back", "", "")
			m.rebuildScreen()
		}
		return
	case macTagPrimary:
		if m.screen.PrimaryAction != "" {
			m.app.Dispatch(m.screen.PrimaryAction, m.screen.PrimaryArg, "")
			m.rebuildScreen()
		}
		return
	}
	if b, ok := m.byTag[tag]; ok {
		m.app.Dispatch(b.action, b.arg, b.secondary)
		m.rebuildScreen()
	}
}

func (m *macUI) handleMenu(sender objc.ID) {
	tag := objc.Send[int64](sender, sel("tag"))
	switch tag {
	case macMenuNewGame:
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
	// Convert from bottom-left AppKit coordinates to top-left bitmap coordinates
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
	return objc.ID(objc.GetClass("NSImage")).Send(sel("alloc")).Send(sel("initWithData:"), nsData)
}

func makeLabel(frame nsRect, text string, font objc.ID) objc.ID {
	tf := objc.ID(objc.GetClass("NSTextField")).Send(sel("alloc")).Send(sel("initWithFrame:"), frame)
	tf.Send(sel("setBezeled:"), false)
	tf.Send(sel("setDrawsBackground:"), false)
	tf.Send(sel("setEditable:"), false)
	tf.Send(sel("setSelectable:"), true)
	tf.Send(sel("setFocusRingType:"), nsFocusRingNone)
	if font != 0 {
		tf.Send(sel("setFont:"), font)
	}
	tf.Send(sel("setStringValue:"), nsString(text))
	return tf
}

func makeButton(frame nsRect, title string, btnType uintptr, target objc.ID, tag int64, font objc.ID) objc.ID {
	btn := objc.ID(objc.GetClass("NSButton")).Send(sel("alloc")).Send(sel("initWithFrame:"), frame)
	btn.Send(sel("setButtonType:"), btnType)
	if btnType == nsButtonTypeMomentaryPushIn {
		btn.Send(sel("setBezelStyle:"), nsBezelStyleRounded)
	}
	btn.Send(sel("setTitle:"), nsString(title))
	if font != 0 {
		btn.Send(sel("setFont:"), font)
	}
	btn.Send(sel("setTarget:"), target)
	btn.Send(sel("setAction:"), sel("onControl:"))
	btn.Send(sel("setTag:"), tag)
	return btn
}

func sel(name string) objc.SEL {
	return objc.RegisterName(name)
}

func allocInit(className string) objc.ID {
	return objc.ID(objc.GetClass(className)).Send(sel("alloc")).Send(sel("init"))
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

func stripMnemonic(s string) string {
	s = strings.ReplaceAll(s, "&&", "\x00")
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
