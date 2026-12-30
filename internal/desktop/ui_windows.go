//go:build windows

package desktop

import (
	"fmt"
	"image"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	menuNewGame   uint16 = 101
	menuSaveCopy  uint16 = 102
	menuExit      uint16 = 103
	menuOverview  uint16 = 201
	menuChronicle uint16 = 202
	menuHelp      uint16 = 203
	menuSteward   uint16 = 301
	menuScholars  uint16 = 302
	menuMarshal   uint16 = 303
	menuEnvoys    uint16 = 304
	menuTemple    uint16 = 305

	ctrlBackID    uint16 = 401
	ctrlPrimaryID uint16 = 402
	dynCtrlBase   uint16 = 1000
	// dynCtrlMax is how many controls one screen may give an id to. A handler is registered
	// for every id in the range when the window is made (see wireEvents).
	dynCtrlMax uint16 = 2000
)

type ctrlBinding struct {
	hwnd      win.HWND
	kind      WidgetKind
	action    string
	arg       string
	secondary string
	baseY     int32
	x, w, h   int32
}

type winUI struct {
	app *App

	mainWnd    *ui.Main
	leftPane   *ui.Control
	rightPane  *ui.Control
	statusBar  *ui.StatusBar
	btnBack    win.HWND
	btnPrimary win.HWND
	titleLbl   win.HWND
	subLbl     win.HWND
	fbLbl      win.HWND
	artAltLbl  win.HWND

	fontTitle win.HFONT
	fontBold  win.HFONT
	fontBody  win.HFONT
	fontMono  win.HFONT

	screen Screen

	// Cached BGRA bitmaps for GDI StretchDIBits
	mapBGRA    []byte
	mapW, mapH int
	mapRect    image.Rectangle
	mapRegions []MapHitRegion

	artBGRA    []byte
	artW, artH int
	artRect    image.Rectangle

	// Dynamic native controls inside rightPane
	hMenu       win.HMENU
	bindings    []ctrlBinding
	byID        map[uint16]*ctrlBinding
	lastTitle   string
	scrollY     int32
	contentH    int32
	rebuilding  bool
	initialized bool
}

// Run starts the native 1990s Win32 desktop UI for Kalyria.
func Run(app *App) error {
	runtime.LockOSThread()

	w := &winUI{
		app:  app,
		byID: make(map[uint16]*ctrlBinding),
	}

	hMenu := buildClassicMenuBar()
	w.hMenu = hMenu

	w.mainWnd = ui.NewMain(
		ui.OptsMain().
			Title("Kalyria — Classical Civilization Chronicle").
			Size(ui.Dpi(1060, 720)).
			Style(co.WS_OVERLAPPEDWINDOW | co.WS_CLIPCHILDREN | co.WS_VISIBLE).
			Menu(hMenu).
			Center(true),
	)

	w.leftPane = ui.NewControl(
		w.mainWnd,
		ui.OptsControl().
			Position(ui.Dpi(8, 56)).
			Size(ui.Dpi(410, 560)).
			ClassBrush(win.HBRUSH(co.COLOR_BTNFACE + 1)).
			Style(co.WS_CHILD | co.WS_VISIBLE | co.WS_CLIPCHILDREN | co.WS_CLIPSIBLINGS).
			ExStyle(co.WS_EX_CLIENTEDGE),
	)

	w.rightPane = ui.NewControl(
		w.mainWnd,
		ui.OptsControl().
			Position(ui.Dpi(426, 56)).
			Size(ui.Dpi(620, 560)).
			ClassBrush(win.HBRUSH(co.COLOR_BTNFACE + 1)).
			Style(co.WS_CHILD | co.WS_VISIBLE | co.WS_VSCROLL | co.WS_CLIPCHILDREN | co.WS_CLIPSIBLINGS).
			ExStyle(co.WS_EX_CLIENTEDGE),
	)

	w.statusBar = ui.NewStatusBar(
		w.mainWnd,
		ui.OptsStatusBar().
			FlexPart(1, "Kalyria — Classical Civilization Chronicle"),
	)

	w.wireEvents()
	w.mainWnd.RunAsMain()
	return nil
}

func (w *winUI) wireEvents() {
	w.mainWnd.On().WmCreate(func(_ ui.WmCreate) int {
		w.createFonts()
		w.createFixedControls()
		w.initialized = true
		w.rebuildScreen()
		w.layoutChrome()
		return 0
	})

	w.mainWnd.On().WmDestroy(func() {
		for _, f := range []win.HFONT{w.fontTitle, w.fontBold, w.fontBody, w.fontMono} {
			if f != 0 {
				_ = f.DeleteObject()
			}
		}
	})

	w.mainWnd.On().WmSize(func(_ ui.WmSize) {
		if w.initialized {
			w.layoutChrome()
		}
	})

	// Menu & fixed footer button commands
	w.mainWnd.On().WmCommandAccelMenu(menuNewGame, func() { w.dispatch("return_title", "", "") })
	w.mainWnd.On().WmCommandAccelMenu(menuSaveCopy, func() {
		if w.screen.InGame {
			w.dispatch("overlay", "save", "")
		}
	})
	w.mainWnd.On().WmCommandAccelMenu(menuExit, func() { _ = w.mainWnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0) })
	w.mainWnd.On().WmCommandAccelMenu(menuOverview, func() {
		if w.screen.InGame {
			w.dispatch("overlay", "overview", "")
		}
	})
	w.mainWnd.On().WmCommandAccelMenu(menuChronicle, func() {
		if w.screen.InGame {
			w.dispatch("overlay", "chronicle", "")
		}
	})
	w.mainWnd.On().WmCommandAccelMenu(menuHelp, func() { w.dispatch("overlay", "help", "") })
	w.mainWnd.On().WmCommandAccelMenu(menuSteward, func() { w.openDoorIfInGame("steward") })
	w.mainWnd.On().WmCommandAccelMenu(menuScholars, func() { w.openDoorIfInGame("scholars") })
	w.mainWnd.On().WmCommandAccelMenu(menuMarshal, func() { w.openDoorIfInGame("marshal") })
	w.mainWnd.On().WmCommandAccelMenu(menuEnvoys, func() { w.openDoorIfInGame("envoys") })
	w.mainWnd.On().WmCommandAccelMenu(menuTemple, func() { w.openDoorIfInGame("temple") })

	// The footer buttons. windigo passes a WM_COMMAND only to handlers registered for its
	// control id and notification (WmCommand); a handler registered for the message as a whole
	// with Wm(co.WM_COMMAND, ...) is never called, so each id is registered by itself.
	goBack := func() {
		if w.screen.CanBack {
			w.dispatch("back", "", "")
		}
	}
	w.mainWnd.On().WmCommand(ctrlBackID, co.BN_CLICKED, goBack)
	w.mainWnd.On().WmCommand(2, co.BN_CLICKED, goBack) // 2 == IDCANCEL (Escape key via IsDialogMessage)
	w.mainWnd.On().WmCommand(ctrlPrimaryID, co.BN_CLICKED, func() {
		if w.screen.PrimaryAction != "" {
			w.dispatch(w.screen.PrimaryAction, w.screen.PrimaryArg, "")
		}
	})

	w.mainWnd.On().Wm(co.WM(0x020A), func(p ui.Wm) uintptr { // WM_MOUSEWHEEL
		delta := int16(p.WParam.HiWord())
		if delta > 0 {
			w.scrollBy(-48)
		} else if delta < 0 {
			w.scrollBy(48)
		}
		return 0
	})

	// Left pane: paint interactive map & scaled art frieze + handle map clicks
	w.leftPane.On().WmPaint(func() {
		w.paintLeftPane()
	})
	w.leftPane.On().WmLButtonDown(func(p ui.WmMouse) {
		if !w.screen.ShowMap || len(w.mapRegions) == 0 {
			return
		}
		pt := p.Pos()
		px, py := int(pt.X), int(pt.Y)
		if px >= w.mapRect.Min.X && px < w.mapRect.Max.X && py >= w.mapRect.Min.Y && py < w.mapRect.Max.Y {
			mx := px - w.mapRect.Min.X
			my := py - w.mapRect.Min.Y
			if hit, ok := HitTestMap(w.mapRegions, mx, my); ok {
				if w.app.ClickMap(hit.OwnerID) {
					w.rebuildScreen()
				}
			}
		}
	})

	// Right pane: handle dynamic child control clicks, radio selection, edits, scrolling.
	// The controls of a screen are made anew for each screen, with ids from dynCtrlBase up, but
	// handlers can only be registered before the window exists; so one is registered here for
	// every id a screen may use, and looks up what that id is bound to when it is called.
	for i := uint16(0); i < dynCtrlMax; i++ {
		id := dynCtrlBase + i
		w.rightPane.On().WmCommand(id, co.BN_CLICKED, func() { w.onDynCommand(id, co.BN_CLICKED) })
		w.rightPane.On().WmCommand(id, co.EN_CHANGE, func() { w.onDynCommand(id, co.EN_CHANGE) })
	}

	w.rightPane.On().WmVScroll(func(p ui.WmScroll) {
		w.handleVScroll(p.Request())
	})
	w.rightPane.On().Wm(co.WM(0x020A), func(p ui.Wm) uintptr { // WM_MOUSEWHEEL
		delta := int16(p.WParam.HiWord())
		if delta > 0 {
			w.scrollBy(-48)
		} else if delta < 0 {
			w.scrollBy(48)
		}
		return 0
	})
}

// onDynCommand handles a notification from one of the right pane's controls.
func (w *winUI) onDynCommand(id uint16, notif co.CMD) {
	if w.rebuilding {
		return
	}
	b, ok := w.byID[id]
	if !ok {
		return
	}
	switch b.kind {
	case WidgetButton, WidgetRadioGroup, WidgetCheckBox:
		if notif == co.BN_CLICKED {
			w.dispatch(b.action, b.arg, b.secondary)
		}
	case WidgetTextInput:
		if notif == co.EN_CHANGE {
			txt, _ := b.hwnd.GetWindowText()
			w.app.Dispatch(b.action, txt, "")
		}
	}
}

// winLabel prepares the label of a button, checkbox, radio button or group box. Windows reads
// "&" there as marking the next character as the control's shortcut key. A label that means
// one says so with "&" before a letter ("&Begin Reign"); an "&" before a space is the word
// "and" in the game's own text ("Royal Roads & Steppe Marches") and is doubled to show as itself.
func winLabel(s string) string {
	return strings.ReplaceAll(s, "& ", "&& ")
}

func (w *winUI) openDoorIfInGame(door string) {
	if w.app.State().Phase == "council" {
		w.dispatch("door", door, "")
	}
}

func (w *winUI) dispatch(action, arg, arg2 string) {
	w.app.Dispatch(action, arg, arg2)
	w.rebuildScreen()
}

func (w *winUI) createFonts() {
	makeFont := func(face string, pt int32, weight co.FW) win.HFONT {
		var lf win.LOGFONT
		lf.Height = -int32(ui.DpiY(int(pt)))
		lf.Weight = weight
		lf.CharSet = co.CHARSET_DEFAULT
		lf.Quality = co.QUALITY_CLEARTYPE
		lf.SetFaceName(face)
		h, _ := win.CreateFontIndirect(&lf)
		return h
	}
	w.fontTitle = makeFont("Georgia", 18, co.FW_BOLD)
	w.fontBold = makeFont("MS Shell Dlg", 13, co.FW_BOLD)
	w.fontBody = makeFont("MS Shell Dlg", 13, co.FW_NORMAL)
	w.fontMono = makeFont("Courier New", 12, co.FW_NORMAL)
}

func (w *winUI) createFixedControls() {
	hInst, _ := w.mainWnd.Hwnd().HInstance()
	parent := w.mainWnd.Hwnd()

	w.titleLbl, _ = win.CreateWindowEx(0, win.ClassNameStr("STATIC"), "",
		co.WS_CHILD|co.WS_VISIBLE|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
		win.POINT{X: 10, Y: 6}, win.SIZE{Cx: 800, Cy: 24}, parent, 0, hInst, 0)
	setFont(w.titleLbl, w.fontTitle)

	w.subLbl, _ = win.CreateWindowEx(0, win.ClassNameStr("STATIC"), "",
		co.WS_CHILD|co.WS_VISIBLE|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
		win.POINT{X: 10, Y: 32}, win.SIZE{Cx: 800, Cy: 18}, parent, 0, hInst, 0)
	setFont(w.subLbl, w.fontBody)

	w.fbLbl, _ = win.CreateWindowEx(co.WS_EX_STATICEDGE, win.ClassNameStr("STATIC"), "",
		co.WS_CHILD|co.WS_VISIBLE|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
		win.POINT{X: 10, Y: 625}, win.SIZE{Cx: 620, Cy: 26}, parent, 0, hInst, 0)
	setFont(w.fbLbl, w.fontBold)

	w.artAltLbl, _ = win.CreateWindowEx(0, win.ClassNameStr("EDIT"), "",
		co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.ES_READONLY|co.ES_MULTILINE),
		win.POINT{X: 10, Y: 580}, win.SIZE{Cx: 400, Cy: 42}, parent, 0, hInst, 0)
	setFont(w.artAltLbl, w.fontBody)

	w.btnBack, _ = win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), "&Back",
		co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.BS_PUSHBUTTON),
		win.POINT{X: 760, Y: 624}, win.SIZE{Cx: 110, Cy: 30}, parent, win.HMENU(ctrlBackID), hInst, 0)
	setFont(w.btnBack, w.fontBody)

	w.btnPrimary, _ = win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), "&Begin Reign",
		co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.BS_DEFPUSHBUTTON),
		win.POINT{X: 880, Y: 624}, win.SIZE{Cx: 165, Cy: 30}, parent, win.HMENU(ctrlPrimaryID), hInst, 0)
	setFont(w.btnPrimary, w.fontBold)
}

func (w *winUI) layoutChrome() {
	rc, _ := w.mainWnd.Hwnd().GetClientRect()
	cw := rc.Right - rc.Left
	ch := rc.Bottom - rc.Top
	if cw < 300 || ch < 240 {
		return
	}

	const (
		pad     int32 = 8
		topH    int32 = 54
		footerH int32 = 42
		statusH int32 = 24
	)

	moveCtrl(w.titleLbl, pad, 6, cw-pad*2, 24, true)
	moveCtrl(w.subLbl, pad, 31, cw-pad*2, 18, true)

	bodyY := topH
	bodyH := ch - topH - footerH - statusH
	if bodyH < 120 {
		bodyH = 120
	}

	leftW := cw * 39 / 100
	if leftW < 300 {
		leftW = 300
	}
	if leftW > 460 {
		leftW = 460
	}
	rightX := pad + leftW + pad
	rightW := cw - rightX - pad

	altH := int32(46)
	moveCtrl(w.leftPane.Hwnd(), pad, bodyY, leftW, bodyH-altH-4, true)
	moveCtrl(w.artAltLbl, pad, bodyY+bodyH-altH, leftW, altH, true)
	moveCtrl(w.rightPane.Hwnd(), rightX, bodyY, rightW, bodyH, true)

	footerY := bodyY + bodyH + 6
	btnW := int32(170)
	backW := int32(100)
	moveCtrl(w.btnPrimary, cw-pad-btnW, footerY, btnW, 30, true)
	moveCtrl(w.btnBack, cw-pad-btnW-8-backW, footerY, backW, 30, true)
	moveCtrl(w.fbLbl, pad, footerY+2, cw-pad*2-btnW-backW-16, 26, true)

	w.rerenderVisuals(int(leftW-6), int(bodyH-altH-10))
	w.reflowRightBindings()
	w.updateScrollBar()
}

func (w *winUI) rebuildScreen() {
	w.rebuilding = true
	defer func() { w.rebuilding = false }()

	// Remember which control currently has keyboard focus (for NVDA/JAWS/Narrator continuity)
	var focusedKey string
	if curFocus := win.GetFocus(); curFocus != 0 {
		for _, b := range w.bindings {
			if b.hwnd == curFocus {
				focusedKey = b.action + "|" + b.arg + "|" + b.secondary
				break
			}
		}
	}
	prevTitle := w.lastTitle

	w.screen = w.app.Screen()
	w.lastTitle = w.screen.Title
	w.mainWnd.Hwnd().SetWindowText(w.screen.WindowTitle)
	w.titleLbl.SetWindowText(w.screen.Title)
	w.subLbl.SetWindowText(w.screen.Subtitle)

	// Enable/disable menu items to reflect active game phase
	if w.hMenu != 0 {
		inGame := w.screen.InGame
		inCouncil := w.app.State().Phase == "council"
		_ = w.hMenu.EnableMenuItemByCmd(inGame, menuSaveCopy, menuOverview, menuChronicle)
		_ = w.hMenu.EnableMenuItemByCmd(inCouncil, menuSteward, menuScholars, menuMarshal, menuEnvoys, menuTemple)
	}

	fb := w.screen.FeedbackMsg
	if fb == "" {
		fb = w.screen.MapCaption
	}
	w.fbLbl.SetWindowText(fb)
	w.artAltLbl.SetWindowText(w.screen.PictureAlt)
	w.statusBar.Part(0).SetText(w.screen.StatusBar)

	if w.screen.CanBack {
		lbl := w.screen.BackLabel
		if lbl == "" {
			lbl = "&Back"
		}
		w.btnBack.SetWindowText(lbl)
		w.btnBack.ShowWindow(co.SW_SHOW)
		w.btnBack.EnableWindow(true)
	} else {
		w.btnBack.ShowWindow(co.SW_HIDE)
	}

	if w.screen.PrimaryAction != "" {
		w.btnPrimary.SetWindowText(w.screen.PrimaryLabel)
		w.btnPrimary.ShowWindow(co.SW_SHOW)
		w.btnPrimary.EnableWindow(true)
	} else {
		w.btnPrimary.ShowWindow(co.SW_HIDE)
	}

	// Destroy previous dynamic child controls
	for _, b := range w.bindings {
		if b.hwnd != 0 {
			_ = b.hwnd.DestroyWindow()
		}
	}
	w.bindings = nil
	w.byID = make(map[uint16]*ctrlBinding)
	w.scrollY = 0

	// Build native Win32 child controls inside rightPane
	parent := w.rightPane.Hwnd()
	hInst, _ := parent.HInstance()
	rc, _ := parent.GetClientRect()
	availW := rc.Right - rc.Left - 24
	if availW < 260 {
		availW = 540
	}

	nextID := dynCtrlBase
	y := int32(10)

	addStatic := func(text string, font win.HFONT, x, width int32) int32 {
		lines := estimateLines(text, int(width), 7)
		h := int32(lines*17 + 4)
		hwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("STATIC"), text,
			co.WS_CHILD|co.WS_VISIBLE|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
			win.POINT{X: x, Y: y}, win.SIZE{Cx: width, Cy: h}, parent, 0, hInst, 0)
		setFont(hwnd, font)
		w.bindings = append(w.bindings, ctrlBinding{hwnd: hwnd, kind: WidgetText, baseY: y, x: x, w: width, h: h})
		return h
	}

	for _, wd := range w.screen.Widgets {
		switch wd.Kind {
		case WidgetGroup:
			y += 4
			h := int32(22)
			hwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("STATIC"), "— "+wd.Label+" —",
				co.WS_CHILD|co.WS_VISIBLE|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
				win.POINT{X: 10, Y: y}, win.SIZE{Cx: availW, Cy: h}, parent, 0, hInst, 0)
			setFont(hwnd, w.fontBold)
			w.bindings = append(w.bindings, ctrlBinding{hwnd: hwnd, kind: WidgetGroup, baseY: y, x: 10, w: availW, h: h})
			y += h + 4

		case WidgetText:
			h := addStatic(wd.Text, w.fontBody, 12, availW-4)
			y += h + 6

		case WidgetAlert:
			body := wd.Text
			if wd.Label != "" {
				body = wd.Label + "\r\n" + body
			}
			body = toCRLF(body)
			lines := estimateLines(body, int(availW-14), 7)
			h := int32(min(180, max(38, lines*17+12)))
			hwnd, _ := win.CreateWindowEx(co.WS_EX_STATICEDGE, win.ClassNameStr("EDIT"), body,
				co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.ES_READONLY|co.ES_MULTILINE|co.ES_AUTOVSCROLL),
				win.POINT{X: 10, Y: y}, win.SIZE{Cx: availW, Cy: h}, parent, 0, hInst, 0)
			setFont(hwnd, w.fontBody)
			w.bindings = append(w.bindings, ctrlBinding{hwnd: hwnd, kind: WidgetAlert, baseY: y, x: 10, w: availW, h: h})
			y += h + 8

		case WidgetReadOnlyBox:
			if wd.Label != "" {
				h := addStatic(wd.Label, w.fontBold, 10, availW)
				y += h + 2
			}
			body := toCRLF(wd.Text)
			lines := estimateLines(body, int(availW-24), 7)
			h := int32(min(300, max(80, lines*17+14)))
			hwnd, _ := win.CreateWindowEx(co.WS_EX_CLIENTEDGE, win.ClassNameStr("EDIT"), body,
				co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS_VSCROLL|co.WS(co.ES_READONLY|co.ES_MULTILINE|co.ES_AUTOVSCROLL),
				win.POINT{X: 10, Y: y}, win.SIZE{Cx: availW, Cy: h}, parent, 0, hInst, 0)
			setFont(hwnd, w.fontMono)
			w.bindings = append(w.bindings, ctrlBinding{hwnd: hwnd, kind: WidgetReadOnlyBox, baseY: y, x: 10, w: availW, h: h})
			y += h + 10

		case WidgetCheckBox:
			id := nextID
			nextID++
			h := int32(24)
			hwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), winLabel(wd.Label),
				co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.BS_AUTOCHECKBOX),
				win.POINT{X: 12, Y: y}, win.SIZE{Cx: availW - 4, Cy: h}, parent, win.HMENU(id), hInst, 0)
			setFont(hwnd, w.fontBody)
			if wd.Checked {
				_, _ = hwnd.SendMessage(co.BM_SETCHECK, win.WPARAM(co.BST_CHECKED), 0)
			}
			if wd.Disabled {
				hwnd.EnableWindow(false)
			}
			b := ctrlBinding{hwnd: hwnd, kind: WidgetCheckBox, action: wd.Action, arg: wd.Arg, secondary: wd.Secondary, baseY: y, x: 12, w: availW - 4, h: h}
			w.bindings = append(w.bindings, b)
			w.byID[id] = &w.bindings[len(w.bindings)-1]
			y += h + 6

		case WidgetTextInput:
			// The label is a static that takes "&" as a shortcut mark (no SS_NOPREFIX), so that
			// Alt and the letter move to the text box that follows it.
			lblH := int32(estimateLines(wd.Label, int(availW), 7)*17 + 4)
			lblHwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("STATIC"), winLabel(wd.Label),
				co.WS_CHILD|co.WS_VISIBLE|co.WS(co.SS_LEFT),
				win.POINT{X: 10, Y: y}, win.SIZE{Cx: availW, Cy: lblH}, parent, 0, hInst, 0)
			setFont(lblHwnd, w.fontBold)
			w.bindings = append(w.bindings, ctrlBinding{hwnd: lblHwnd, kind: WidgetText, baseY: y, x: 10, w: availW, h: lblH})
			y += lblH + 2
			id := nextID
			nextID++
			h := int32(25)
			hwnd, _ := win.CreateWindowEx(co.WS_EX_CLIENTEDGE, win.ClassNameStr("EDIT"), wd.Text,
				co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.ES_AUTOHSCROLL),
				win.POINT{X: 10, Y: y}, win.SIZE{Cx: availW, Cy: h}, parent, win.HMENU(id), hInst, 0)
			setFont(hwnd, w.fontBody)
			b := ctrlBinding{hwnd: hwnd, kind: WidgetTextInput, action: wd.Action, arg: wd.Arg, baseY: y, x: 10, w: availW, h: h}
			w.bindings = append(w.bindings, b)
			w.byID[id] = &w.bindings[len(w.bindings)-1]
			y += h + 8

		case WidgetRadioGroup:
			// Native Win32 GroupBox + BS_AUTORADIOBUTTONs (first has WS_GROUP | WS_TABSTOP)
			boxTop := y
			innerY := y + 20
			groupIdx := len(w.bindings)
			boxHwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), winLabel(wd.Label),
				co.WS_CHILD|co.WS_VISIBLE|co.WS(co.BS_GROUPBOX),
				win.POINT{X: 10, Y: boxTop}, win.SIZE{Cx: availW, Cy: 40}, parent, 0, hInst, 0)
			setFont(boxHwnd, w.fontBold)
			w.bindings = append(w.bindings, ctrlBinding{hwnd: boxHwnd, kind: WidgetGroup, baseY: boxTop, x: 10, w: availW, h: 40})

			for i, opt := range wd.Options {
				id := nextID
				nextID++
				style := co.WS_CHILD | co.WS_VISIBLE | co.WS(co.BS_AUTORADIOBUTTON)
				if i == 0 {
					style |= co.WS_GROUP | co.WS_TABSTOP
				}
				lbl := opt.Label
				if opt.Note != "" {
					lbl += " — " + opt.Note
				}
				rh := int32(22)
				if len(lbl) > 75 {
					rh = 34
					style |= co.WS(co.BS_MULTILINE)
				}
				rhwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), winLabel(lbl), style,
					win.POINT{X: 20, Y: innerY}, win.SIZE{Cx: availW - 22, Cy: rh}, parent, win.HMENU(id), hInst, 0)
				setFont(rhwnd, w.fontBody)
				if opt.Selected {
					_, _ = rhwnd.SendMessage(co.BM_SETCHECK, win.WPARAM(co.BST_CHECKED), 0)
				}
				if opt.Disabled || wd.Disabled {
					rhwnd.EnableWindow(false)
				}
				arg1 := opt.Value
				arg2 := ""
				if wd.Arg != "" {
					arg1 = wd.Arg
					arg2 = opt.Value
				}
				b := ctrlBinding{hwnd: rhwnd, kind: WidgetRadioGroup, action: wd.Action, arg: arg1, secondary: arg2, baseY: innerY, x: 20, w: availW - 22, h: rh}
				w.bindings = append(w.bindings, b)
				w.byID[id] = &w.bindings[len(w.bindings)-1]
				innerY += rh + 3
			}
			boxH := innerY - boxTop + 8
			w.bindings[groupIdx].h = boxH
			moveCtrl(boxHwnd, 10, boxTop, availW, boxH, false)
			y = boxTop + boxH + 8

		case WidgetButton:
			id := nextID
			nextID++
			bh := int32(29)
			hwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), winLabel(wd.Label),
				co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.BS_PUSHBUTTON|co.BS_LEFT),
				win.POINT{X: 10, Y: y}, win.SIZE{Cx: availW, Cy: bh}, parent, win.HMENU(id), hInst, 0)
			if wd.Tone == "bad" {
				setFont(hwnd, w.fontBold)
			} else {
				setFont(hwnd, w.fontBody)
			}
			if wd.Disabled {
				hwnd.EnableWindow(false)
			}
			b := ctrlBinding{hwnd: hwnd, kind: WidgetButton, action: wd.Action, arg: wd.Arg, secondary: wd.Secondary, baseY: y, x: 10, w: availW, h: bh}
			w.bindings = append(w.bindings, b)
			w.byID[id] = &w.bindings[len(w.bindings)-1]
			y += bh + 2
			if wd.Text != "" {
				nh := addStatic(wd.Text, w.fontBody, 18, availW-12)
				y += nh + 4
			} else {
				y += 4
			}
		}
	}

	w.contentH = y + 16
	// Re-point byID pointers after slice growth
	w.rebuildIDMap()

	// Restore keyboard focus gracefully for screen readers
	var focusTarget win.HWND
	if prevTitle == w.screen.Title && focusedKey != "" {
		for _, b := range w.bindings {
			if b.action+"|"+b.arg+"|"+b.secondary == focusedKey && b.hwnd != 0 {
				focusTarget = b.hwnd
				break
			}
		}
	}
	if focusTarget == 0 {
		for _, b := range w.bindings {
			if b.kind == WidgetButton || b.kind == WidgetRadioGroup || b.kind == WidgetCheckBox || b.kind == WidgetTextInput {
				focusTarget = b.hwnd
				break
			}
		}
	}
	if focusTarget == 0 && w.screen.PrimaryAction != "" {
		focusTarget = w.btnPrimary
	}
	if focusTarget != 0 {
		focusTarget.SetFocus()
	}

	rcLeft, _ := w.leftPane.Hwnd().GetClientRect()
	w.rerenderVisuals(int(rcLeft.Right-rcLeft.Left), int(rcLeft.Bottom-rcLeft.Top))
	w.updateScrollBar()
	_ = w.leftPane.Hwnd().InvalidateRect(nil, true)
	_ = w.rightPane.Hwnd().InvalidateRect(nil, true)
}

func (w *winUI) rebuildIDMap() {
	// Ensure pointers inside w.byID remain valid after appends to w.bindings
	for k, old := range w.byID {
		for i := range w.bindings {
			if w.bindings[i].hwnd == old.hwnd {
				w.byID[k] = &w.bindings[i]
				break
			}
		}
	}
}

func (w *winUI) rerenderVisuals(paneW, paneH int) {
	if paneW < 100 || paneH < 100 {
		return
	}
	pad := 6
	w.mapBGRA = nil
	w.mapRegions = nil
	w.artBGRA = nil

	if w.screen.ShowMap {
		mapH := paneH * 58 / 100
		artH := paneH - mapH - pad*3
		if artH < 90 {
			artH = 90
			mapH = max(100, paneH-artH-pad*3)
		}
		mw := paneW - pad*2
		img, regs := w.screen.MapImage(mw, mapH)
		w.mapBGRA = rgbaToBGRA(img)
		w.mapW, w.mapH = img.Bounds().Dx(), img.Bounds().Dy()
		w.mapRect = image.Rect(pad, pad, pad+w.mapW, pad+w.mapH)
		w.mapRegions = regs

		artImg, _ := w.screen.PictureImage(mw, artH)
		w.artBGRA = rgbaToBGRA(artImg)
		w.artW, w.artH = artImg.Bounds().Dx(), artImg.Bounds().Dy()
		w.artRect = image.Rect(pad, pad*2+mapH, pad+w.artW, pad*2+mapH+w.artH)
	} else {
		aw := paneW - pad*2
		ah := min(paneH-pad*2, aw*2/3)
		artImg, _ := w.screen.PictureImage(aw, ah)
		w.artBGRA = rgbaToBGRA(artImg)
		w.artW, w.artH = artImg.Bounds().Dx(), artImg.Bounds().Dy()
		top := max(pad, (paneH-w.artH)/2)
		w.artRect = image.Rect(pad, top, pad+w.artW, top+w.artH)
	}
}

func (w *winUI) paintLeftPane() {
	var ps win.PAINTSTRUCT
	hdc, err := w.leftPane.Hwnd().BeginPaint(&ps)
	if err != nil {
		return
	}
	defer w.leftPane.Hwnd().EndPaint(&ps)

	if len(w.mapBGRA) > 0 && w.mapW > 0 && w.mapH > 0 {
		drawBGRA(hdc, w.mapRect.Min.X, w.mapRect.Min.Y, w.mapW, w.mapH, w.mapBGRA)
	}
	if len(w.artBGRA) > 0 && w.artW > 0 && w.artH > 0 {
		drawBGRA(hdc, w.artRect.Min.X, w.artRect.Min.Y, w.artW, w.artH, w.artBGRA)
	}
}

func drawBGRA(hdc win.HDC, x, y, width, height int, bgra []byte) {
	var bmi win.BITMAPINFO
	bmi.BmiHeader.SetBiSize()
	bmi.BmiHeader.Width = int32(width)
	bmi.BmiHeader.Height = -int32(height) // top-down DIB
	bmi.BmiHeader.Planes = 1
	bmi.BmiHeader.BitCount = co.BITCOUNT(32)
	bmi.BmiHeader.Compression = co.BI_RGB
	_, _ = hdc.StretchDIBits(
		win.POINT{X: int32(x), Y: int32(y)},
		win.SIZE{Cx: int32(width), Cy: int32(height)},
		win.POINT{},
		win.SIZE{Cx: int32(width), Cy: int32(height)},
		&bgra[0],
		&bmi,
		co.DIB_COLORS_RGB,
		co.ROP_SRCCOPY,
	)
}

func rgbaToBGRA(img *image.RGBA) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		srcRow := img.Pix[y*img.Stride : y*img.Stride+w*4]
		dstRow := out[y*w*4 : (y+1)*w*4]
		for x := 0; x < w; x++ {
			i := x * 4
			dstRow[i+0] = srcRow[i+2] // B
			dstRow[i+1] = srcRow[i+1] // G
			dstRow[i+2] = srcRow[i+0] // R
			dstRow[i+3] = srcRow[i+3] // A
		}
	}
	return out
}

func (w *winUI) updateScrollBar() {
	rc, _ := w.rightPane.Hwnd().GetClientRect()
	page := rc.Bottom - rc.Top
	if page < 1 {
		page = 1
	}
	maxPos := max(int32(0), w.contentH-page)
	if w.scrollY > maxPos {
		w.scrollY = maxPos
	}
	var si win.SCROLLINFO
	si.SetCbSize()
	si.Mask = co.SIF_RANGE | co.SIF_PAGE | co.SIF_POS
	si.Min = 0
	si.Max = max(int32(0), w.contentH)
	si.Page = uint32(page)
	si.Pos = w.scrollY
	w.rightPane.Hwnd().SetScrollInfo(co.SBB_VERT, &si, true)
	w.reflowRightBindings()
}

func (w *winUI) handleVScroll(req co.SB_REQ) {
	rc, _ := w.rightPane.Hwnd().GetClientRect()
	page := rc.Bottom - rc.Top
	switch req {
	case co.SB_REQ_LINEUP:
		w.scrollBy(-28)
	case co.SB_REQ_LINEDOWN:
		w.scrollBy(28)
	case co.SB_REQ_PAGEUP:
		w.scrollBy(-page + 28)
	case co.SB_REQ_PAGEDOWN:
		w.scrollBy(page - 28)
	case co.SB_REQ_THUMBTRACK, co.SB_REQ_THUMBPOSITION:
		var si win.SCROLLINFO
		si.SetCbSize()
		si.Mask = co.SIF_TRACKPOS
		if err := w.rightPane.Hwnd().GetScrollInfo(co.SBB_VERT, &si); err == nil {
			w.scrollY = si.TrackPos
			w.updateScrollBar()
		}
	}
}

func (w *winUI) scrollBy(delta int32) {
	rc, _ := w.rightPane.Hwnd().GetClientRect()
	page := rc.Bottom - rc.Top
	maxPos := max(int32(0), w.contentH-page)
	next := w.scrollY + delta
	if next < 0 {
		next = 0
	}
	if next > maxPos {
		next = maxPos
	}
	if next != w.scrollY {
		w.scrollY = next
		w.updateScrollBar()
	}
}

func (w *winUI) reflowRightBindings() {
	for _, b := range w.bindings {
		if b.hwnd != 0 {
			moveCtrl(b.hwnd, b.x, b.baseY-w.scrollY, b.w, b.h, true)
		}
	}
	_ = w.rightPane.Hwnd().InvalidateRect(nil, true)
}

func moveCtrl(hwnd win.HWND, x, y, width, height int32, repaint bool) {
	if hwnd != 0 {
		_ = hwnd.MoveWindow(win.POINT{X: x, Y: y}, win.SIZE{Cx: width, Cy: height}, repaint)
	}
}

func buildClassicMenuBar() win.HMENU {
	bar, _ := win.CreateMenu()
	fileMenu, _ := win.CreatePopupMenu()
	addMenuItem(fileMenu, 0, menuNewGame, "&New / Load Chronicle...")
	addMenuItem(fileMenu, 1, menuSaveCopy, "&Save Copy to Disk...")
	addMenuSep(fileMenu, 2)
	addMenuItem(fileMenu, 3, menuExit, "E&xit")

	viewMenu, _ := win.CreatePopupMenu()
	addMenuItem(viewMenu, 0, menuOverview, "Realm &Overview")
	addMenuItem(viewMenu, 1, menuChronicle, "&Chronicle")
	addMenuSep(viewMenu, 2)
	addMenuItem(viewMenu, 3, menuHelp, "&Keyboard && Screen-Reader Help")

	councilMenu, _ := win.CreatePopupMenu()
	addMenuItem(councilMenu, 0, menuSteward, "&1. The Steward")
	addMenuItem(councilMenu, 1, menuScholars, "&2. The Scholars")
	addMenuItem(councilMenu, 2, menuMarshal, "&3. The Marshal")
	addMenuItem(councilMenu, 3, menuEnvoys, "&4. The Envoys")
	addMenuItem(councilMenu, 4, menuTemple, "&5. The Temple")

	addSubMenu(bar, 0, fileMenu, "&File")
	addSubMenu(bar, 1, viewMenu, "&View")
	addSubMenu(bar, 2, councilMenu, "&Council")
	return bar
}

func addMenuItem(menu win.HMENU, pos int, id uint16, text string) {
	u16, _ := syscall.UTF16PtrFromString(text)
	var mii win.MENUITEMINFO
	mii.SetCbSize()
	mii.FMask = co.MIIM_ID | co.MIIM_STRING
	mii.WId = uint32(id)
	mii.DwTypeData = u16
	_ = menu.InsertMenuItemByPos(pos, &mii)
}

func addMenuSep(menu win.HMENU, pos int) {
	var mii win.MENUITEMINFO
	mii.SetCbSize()
	mii.FMask = co.MIIM_FTYPE
	mii.FType = co.MFT_SEPARATOR
	_ = menu.InsertMenuItemByPos(pos, &mii)
}

func addSubMenu(bar win.HMENU, pos int, sub win.HMENU, text string) {
	u16, _ := syscall.UTF16PtrFromString(text)
	var mii win.MENUITEMINFO
	mii.SetCbSize()
	mii.FMask = co.MIIM_SUBMENU | co.MIIM_STRING
	mii.HSubMenu = sub
	mii.DwTypeData = u16
	_ = bar.InsertMenuItemByPos(pos, &mii)
}

func setFont(hwnd win.HWND, hFont win.HFONT) {
	if hwnd != 0 && hFont != 0 {
		_, _ = hwnd.SendMessage(co.WM_SETFONT, win.WPARAM(hFont), win.LPARAM(1))
	}
}

func toCRLF(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\n", "\r\n")
}

func estimateLines(s string, widthPx, avgCharPx int) int {
	if widthPx < 40 {
		widthPx = 40
	}
	cols := max(12, widthPx/max(1, avgCharPx))
	total := 0
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		n := len(line)
		if n == 0 {
			total++
		} else {
			total += (n + cols - 1) / cols
		}
	}
	return max(1, total)
}

var _ = unsafe.Sizeof(0)
var _ = fmt.Sprintf
