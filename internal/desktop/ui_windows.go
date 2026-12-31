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
	tone      string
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

	brushBad  win.HBRUSH
	brushWarn win.HBRUSH
	brushGood win.HBRUSH

	screen Screen

	// Cached BGRA bitmaps for GDI StretchDIBits
	mapBGRA      []byte
	mapW, mapH   int
	mapRect      image.Rectangle
	mapRegions   []MapHitRegion
	hoverMapText string

	artBGRA    []byte
	artW, artH int
	artRect    image.Rectangle

	// Dynamic native controls inside rightPane
	hMenu       win.HMENU
	bindings    []ctrlBinding
	byID        map[uint16]*ctrlBinding
	toneByHwnd  map[win.HWND]string
	lastTitle   string
	lastRightW  int32
	scrollY     int32
	contentH    int32
	rebuilding  bool
	initialized bool
}

func dpiX(px int) int32 { return int32(ui.DpiX(px)) }
func dpiY(px int) int32 { return int32(ui.DpiY(px)) }

// Run starts the native 1990s Win32 desktop UI for Kalyria.
func Run(app *App) error {
	runtime.LockOSThread()

	w := &winUI{
		app:        app,
		byID:       make(map[uint16]*ctrlBinding),
		toneByHwnd: make(map[win.HWND]string),
	}

	hMenu := buildClassicMenuBar()
	w.hMenu = hMenu

	w.mainWnd = ui.NewMain(
		ui.OptsMain().
			Title("Kalyria — Classical Civilization Chronicle").
			Size(ui.Dpi(1080, 740)).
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

	// WS_EX_CONTROLPARENT is required so Win32 IsDialogMessage walks Tab, Shift+Tab,
	// radio arrow keys, and Alt+letter mnemonics into dynamic controls inside rightPane.
	w.rightPane = ui.NewControl(
		w.mainWnd,
		ui.OptsControl().
			Position(ui.Dpi(426, 56)).
			Size(ui.Dpi(620, 560)).
			ClassBrush(win.HBRUSH(co.COLOR_BTNFACE + 1)).
			Style(co.WS_CHILD | co.WS_VISIBLE | co.WS_VSCROLL | co.WS_CLIPCHILDREN | co.WS_CLIPSIBLINGS).
			ExStyle(co.WS_EX_CLIENTEDGE | co.WS_EX_CONTROLPARENT),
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
		w.createFontsAndBrushes()
		w.createFixedControls()
		w.initialized = true
		w.layoutChrome()
		w.rebuildScreen()
		return 0
	})

	w.mainWnd.On().WmClose(func() {
		if w.confirmDiscardUnsaved("Exit Kalyria", "You have unsaved progress in this chronicle. Exit without saving?") {
			_ = w.mainWnd.Hwnd().DestroyWindow()
		}
	})

	w.mainWnd.On().WmDestroy(func() {
		for _, f := range []win.HFONT{w.fontTitle, w.fontBold, w.fontBody, w.fontMono} {
			if f != 0 {
				_ = f.DeleteObject()
			}
		}
		for _, br := range []win.HBRUSH{w.brushBad, w.brushWarn, w.brushGood} {
			if br != 0 {
				_ = br.DeleteObject()
			}
		}
	})

	w.mainWnd.On().WmSize(func(_ ui.WmSize) {
		if w.initialized {
			w.layoutChrome()
		}
	})

	// Color-code the footer feedback box for errors vs success
	w.mainWnd.On().WmCtlColorStatic(func(p ui.WmCtlColor) win.HBRUSH {
		if p.HwndControl() == w.fbLbl && w.screen.FeedbackMsg != "" {
			if !w.screen.FeedbackOK && w.brushBad != 0 {
				_, _ = p.Hdc().SetTextColor(win.RGB(0x80, 0x0A, 0x0A))
				_, _ = p.Hdc().SetBkColor(win.RGB(0xFC, 0xE6, 0xE6))
				return w.brushBad
			}
			if w.screen.FeedbackOK && w.app.State().Feedback != nil && w.brushGood != 0 {
				_, _ = p.Hdc().SetTextColor(win.RGB(0x14, 0x52, 0x1D))
				_, _ = p.Hdc().SetBkColor(win.RGB(0xE8, 0xF5, 0xE8))
				return w.brushGood
			}
		}
		br, _ := win.GetSysColorBrush(co.COLOR_BTNFACE)
		return br
	})

	// Menu & fixed footer button commands
	w.mainWnd.On().WmCommandAccelMenu(menuNewGame, func() {
		if w.confirmDiscardUnsaved("New / Load Chronicle", "Return to the title screen? Any unsaved progress in the current game will be lost.") {
			w.dispatch("return_title", "", "")
		}
	})
	w.mainWnd.On().WmCommandAccelMenu(menuSaveCopy, func() {
		if w.screen.CanSave {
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

	// Footer buttons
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
			w.scrollBy(-dpiY(48))
		} else if delta < 0 {
			w.scrollBy(dpiY(48))
		}
		return 0
	})

	// Left pane: paint interactive map & scaled art frieze + handle map hover & clicks
	w.leftPane.On().WmPaint(func() {
		w.paintLeftPane()
	})
	w.leftPane.On().WmMouseMove(func(p ui.WmMouse) {
		if !w.screen.ShowMap || len(w.mapRegions) == 0 {
			return
		}
		pt := p.Pos()
		px, py := int(pt.X), int(pt.Y)
		var hover string
		if px >= w.mapRect.Min.X && px < w.mapRect.Max.X && py >= w.mapRect.Min.Y && py < w.mapRect.Max.Y {
			mx := px - w.mapRect.Min.X
			my := py - w.mapRect.Min.Y
			if hit, ok := HitTestMap(w.mapRegions, mx, my); ok {
				hover = fmt.Sprintf("Map: %s (%s) — %s (click to open)", hit.ProvinceName, hit.ProvinceKind, hit.OwnerName)
			}
		}
		if hover != w.hoverMapText {
			w.hoverMapText = hover
			if hover != "" {
				w.statusBar.Part(0).SetText(hover)
			} else {
				w.statusBar.Part(0).SetText(w.screen.StatusBar)
			}
		}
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

	// Right pane: color-code WidgetAlert tones (bad/warn/good)
	w.rightPane.On().WmCtlColorStatic(func(p ui.WmCtlColor) win.HBRUSH {
		if tone, ok := w.toneByHwnd[p.HwndControl()]; ok {
			switch tone {
			case "bad":
				if w.brushBad != 0 {
					_, _ = p.Hdc().SetTextColor(win.RGB(0x7A, 0x0B, 0x0B))
					_, _ = p.Hdc().SetBkColor(win.RGB(0xFC, 0xE6, 0xE6))
					return w.brushBad
				}
			case "warn":
				if w.brushWarn != 0 {
					_, _ = p.Hdc().SetTextColor(win.RGB(0x6B, 0x42, 0x00))
					_, _ = p.Hdc().SetBkColor(win.RGB(0xFF, 0xF4, 0xD6))
					return w.brushWarn
				}
			case "good":
				if w.brushGood != 0 {
					_, _ = p.Hdc().SetTextColor(win.RGB(0x14, 0x52, 0x1D))
					_, _ = p.Hdc().SetBkColor(win.RGB(0xE8, 0xF5, 0xE8))
					return w.brushGood
				}
			}
		}
		br, _ := win.GetSysColorBrush(co.COLOR_BTNFACE)
		return br
	})

	// Right pane: handle dynamic child control clicks, radio selection, edits, focus auto-scroll, and scrolling.
	for i := uint16(0); i < dynCtrlMax; i++ {
		id := dynCtrlBase + i
		w.rightPane.On().WmCommand(id, co.BN_CLICKED, func() { w.onDynCommand(id, co.BN_CLICKED) })
		w.rightPane.On().WmCommand(id, co.EN_CHANGE, func() { w.onDynCommand(id, co.EN_CHANGE) })
		w.rightPane.On().WmCommand(id, co.BN_SETFOCUS, func() { w.onDynFocus(id) })
		w.rightPane.On().WmCommand(id, co.EN_SETFOCUS, func() { w.onDynFocus(id) })
	}

	w.rightPane.On().WmVScroll(func(p ui.WmScroll) {
		w.handleVScroll(p.Request())
	})
	w.rightPane.On().Wm(co.WM(0x020A), func(p ui.Wm) uintptr { // WM_MOUSEWHEEL
		delta := int16(p.WParam.HiWord())
		if delta > 0 {
			w.scrollBy(-dpiY(48))
		} else if delta < 0 {
			w.scrollBy(dpiY(48))
		}
		return 0
	})
}

func (w *winUI) confirmDiscardUnsaved(caption, text string) bool {
	if !w.app.HasUnsavedProgress() {
		return true
	}
	res, err := w.mainWnd.Hwnd().MessageBox(text, caption, co.MB_YESNO|co.MB_ICONWARNING)
	return err == nil && res == co.ID_YES
}

// onDynFocus scrolls rightPane so the keyboard-focused control is always visible in the viewport.
func (w *winUI) onDynFocus(id uint16) {
	if w.rebuilding {
		return
	}
	b, ok := w.byID[id]
	if !ok {
		return
	}
	w.ensureBindingVisible(b)
}

func (w *winUI) ensureBindingVisible(b *ctrlBinding) {
	if b == nil {
		return
	}
	rc, _ := w.rightPane.Hwnd().GetClientRect()
	page := rc.Bottom - rc.Top
	if page <= 0 {
		return
	}
	margin := dpiY(12)
	top := b.baseY
	bot := b.baseY + b.h
	next := w.scrollY
	if top < w.scrollY+margin {
		next = max(int32(0), top-margin)
	} else if bot > w.scrollY+page-margin {
		next = bot - page + margin
	}
	maxPos := max(int32(0), w.contentH-page)
	if next > maxPos {
		next = maxPos
	}
	if next < 0 {
		next = 0
	}
	if next != w.scrollY {
		w.scrollY = next
		w.updateScrollBar()
	}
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

// winLabel prepares the label of a button, checkbox, radio button or group box.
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

func (w *winUI) createFontsAndBrushes() {
	makeFont := func(face string, pt int, weight co.FW) win.HFONT {
		var lf win.LOGFONT
		lf.Height = -dpiY(pt)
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

	makeSolid := func(r, g, b uint8) win.HBRUSH {
		lb := win.LOGBRUSH{Style: co.BRS_SOLID, Color: win.RGB(r, g, b)}
		h, _ := win.CreateBrushIndirect(&lb)
		return h
	}
	w.brushBad = makeSolid(0xFC, 0xE6, 0xE6)
	w.brushWarn = makeSolid(0xFF, 0xF4, 0xD6)
	w.brushGood = makeSolid(0xE8, 0xF5, 0xE8)
}

func (w *winUI) createFixedControls() {
	hInst, _ := w.mainWnd.Hwnd().HInstance()
	parent := w.mainWnd.Hwnd()

	w.titleLbl, _ = win.CreateWindowEx(0, win.ClassNameStr("STATIC"), "",
		co.WS_CHILD|co.WS_VISIBLE|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
		win.POINT{X: dpiX(10), Y: dpiY(6)}, win.SIZE{Cx: dpiX(800), Cy: dpiY(26)}, parent, 0, hInst, 0)
	setFont(w.titleLbl, w.fontTitle)

	w.subLbl, _ = win.CreateWindowEx(0, win.ClassNameStr("STATIC"), "",
		co.WS_CHILD|co.WS_VISIBLE|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
		win.POINT{X: dpiX(10), Y: dpiY(34)}, win.SIZE{Cx: dpiX(800), Cy: dpiY(20)}, parent, 0, hInst, 0)
	setFont(w.subLbl, w.fontBody)

	// Multiline scrollable read-only feedback banner so long engine messages never silently clip.
	w.fbLbl, _ = win.CreateWindowEx(co.WS_EX_STATICEDGE, win.ClassNameStr("EDIT"), "",
		co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS_VSCROLL|co.WS(co.ES_READONLY|co.ES_MULTILINE|co.ES_AUTOVSCROLL),
		win.POINT{X: dpiX(10), Y: dpiY(620)}, win.SIZE{Cx: dpiX(620), Cy: dpiY(44)}, parent, 0, hInst, 0)
	setFont(w.fbLbl, w.fontBold)

	// Multiline scrollable alt-text box beneath the art frieze.
	w.artAltLbl, _ = win.CreateWindowEx(0, win.ClassNameStr("EDIT"), "",
		co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS_VSCROLL|co.WS(co.ES_READONLY|co.ES_MULTILINE|co.ES_AUTOVSCROLL),
		win.POINT{X: dpiX(10), Y: dpiY(564)}, win.SIZE{Cx: dpiX(400), Cy: dpiY(52)}, parent, 0, hInst, 0)
	setFont(w.artAltLbl, w.fontBody)

	w.btnBack, _ = win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), "&Back",
		co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.BS_PUSHBUTTON),
		win.POINT{X: dpiX(760), Y: dpiY(626)}, win.SIZE{Cx: dpiX(110), Cy: dpiY(32)}, parent, win.HMENU(ctrlBackID), hInst, 0)
	setFont(w.btnBack, w.fontBody)

	w.btnPrimary, _ = win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), "&Begin Reign",
		co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.BS_PUSHBUTTON),
		win.POINT{X: dpiX(880), Y: dpiY(626)}, win.SIZE{Cx: dpiX(175), Cy: dpiY(32)}, parent, win.HMENU(ctrlPrimaryID), hInst, 0)
	setFont(w.btnPrimary, w.fontBold)
}

func (w *winUI) layoutChrome() {
	rc, _ := w.mainWnd.Hwnd().GetClientRect()
	cw := rc.Right - rc.Left
	ch := rc.Bottom - rc.Top
	if cw < dpiX(320) || ch < dpiY(260) {
		return
	}

	pad := dpiX(8)
	padY := dpiY(8)
	titleH := dpiY(26)
	subH := dpiY(20)
	topH := dpiY(58)
	footerH := dpiY(56)
	statusH := dpiY(24)

	moveCtrl(w.titleLbl, pad, dpiY(6), cw-pad*2, titleH, true)
	moveCtrl(w.subLbl, pad, dpiY(33), cw-pad*2, subH, true)

	bodyY := topH
	bodyH := ch - topH - footerH - statusH
	if bodyH < dpiY(140) {
		bodyH = dpiY(140)
	}

	leftW := cw * 38 / 100
	minLeft := dpiX(300)
	maxLeft := dpiX(470)
	if leftW < minLeft {
		leftW = minLeft
	}
	if leftW > maxLeft {
		leftW = maxLeft
	}
	rightX := pad + leftW + pad
	rightW := cw - rightX - pad

	altH := dpiY(56)
	moveCtrl(w.leftPane.Hwnd(), pad, bodyY, leftW, bodyH-altH-dpiY(4), true)
	moveCtrl(w.artAltLbl, pad, bodyY+bodyH-altH, leftW, altH, true)
	moveCtrl(w.rightPane.Hwnd(), rightX, bodyY, rightW, bodyH, true)

	footerY := bodyY + bodyH + dpiY(6)
	btnW := dpiX(175)
	backW := dpiX(100)
	btnH := dpiY(32)
	fbH := footerH - padY
	moveCtrl(w.btnPrimary, cw-pad-btnW, footerY+(fbH-btnH)/2, btnW, btnH, true)
	moveCtrl(w.btnBack, cw-pad-btnW-pad-backW, footerY+(fbH-btnH)/2, backW, btnH, true)
	moveCtrl(w.fbLbl, pad, footerY, cw-pad*2-btnW-backW-pad*2, fbH, true)

	w.rerenderVisuals(int(leftW-dpiX(6)), int(bodyH-altH-dpiY(10)))

	// If rightPane width changed meaningfully during resize, rebuild wrapped control sizes.
	if w.lastRightW > 0 && abs32(rightW-w.lastRightW) >= dpiX(12) && len(w.bindings) > 0 {
		w.rebuildScreen()
		return
	}
	w.updateScrollBar()
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func (w *winUI) rebuildScreen() {
	w.rebuilding = true
	defer func() { w.rebuilding = false }()

	// Remember keyboard focus and scroll position when updating the same screen.
	var focusedKey string
	if curFocus := win.GetFocus(); curFocus != 0 {
		for _, b := range w.bindings {
			if b.hwnd == curFocus && (b.action != "" || b.kind == WidgetTextInput) {
				focusedKey = b.action + "|" + b.arg + "|" + b.secondary
				break
			}
		}
	}
	prevTitle := w.lastTitle
	prevScrollY := w.scrollY

	w.screen = w.app.Screen()
	w.lastTitle = w.screen.Title
	w.hoverMapText = ""
	w.mainWnd.Hwnd().SetWindowText(w.screen.WindowTitle)
	w.titleLbl.SetWindowText(w.screen.Title)
	w.subLbl.SetWindowText(w.screen.Subtitle)

	// Enable/disable menu items to reflect active game phase
	if w.hMenu != 0 {
		inGame := w.screen.InGame
		inCouncil := w.app.State().Phase == "council"
		_ = w.hMenu.EnableMenuItemByCmd(w.screen.CanSave, menuSaveCopy)
		_ = w.hMenu.EnableMenuItemByCmd(inGame, menuOverview, menuChronicle)
		_ = w.hMenu.EnableMenuItemByCmd(inCouncil, menuSteward, menuScholars, menuMarshal, menuEnvoys, menuTemple)
	}

	fb := w.screen.FeedbackMsg
	if fb != "" && !w.screen.FeedbackOK && !strings.HasPrefix(fb, "Error:") {
		fb = "Error: " + fb
	}
	if fb == "" {
		fb = w.screen.MapCaption
	}
	w.fbLbl.SetWindowText(toCRLF(fb))
	_ = w.fbLbl.InvalidateRect(nil, true)
	w.artAltLbl.SetWindowText(toCRLF(w.screen.PictureAlt))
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
		style := co.BS_PUSHBUTTON
		if w.screen.PrimaryDefault {
			style = co.BS_DEFPUSHBUTTON
		}
		_, _ = w.btnPrimary.SendMessage(co.BM_SETSTYLE, win.WPARAM(style), 1)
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
	w.toneByHwnd = make(map[win.HWND]string)
	if prevTitle == w.screen.Title {
		w.scrollY = prevScrollY
	} else {
		w.scrollY = 0
	}

	// Build native Win32 child controls inside rightPane with DPI-scaled dimensions
	parent := w.rightPane.Hwnd()
	hInst, _ := parent.HInstance()
	rc, _ := parent.GetClientRect()
	rightW := rc.Right - rc.Left
	w.lastRightW = rightW
	availW := rightW - dpiX(24)
	if availW < dpiX(260) {
		availW = dpiX(540)
	}

	lineH := dpiY(18)
	avgCharPx := max(5, int(dpiX(7)))
	padX := dpiX(10)
	nextID := dynCtrlBase
	y := dpiY(10)

	addStatic := func(text string, font win.HFONT, x, width int32) int32 {
		lines := estimateLines(text, int(width), avgCharPx)
		h := int32(lines)*lineH + dpiY(4)
		hwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("STATIC"), text,
			co.WS_CHILD|co.WS_VISIBLE|co.WS_GROUP|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
			win.POINT{X: x, Y: y}, win.SIZE{Cx: width, Cy: h}, parent, 0, hInst, 0)
		setFont(hwnd, font)
		w.bindings = append(w.bindings, ctrlBinding{hwnd: hwnd, kind: WidgetText, baseY: y, x: x, w: width, h: h})
		return h
	}

	for _, wd := range w.screen.Widgets {
		switch wd.Kind {
		case WidgetGroup:
			y += dpiY(4)
			h := dpiY(22)
			hwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("STATIC"), "— "+wd.Label+" —",
				co.WS_CHILD|co.WS_VISIBLE|co.WS_GROUP|co.WS(co.SS_LEFT|co.SS_NOPREFIX),
				win.POINT{X: padX, Y: y}, win.SIZE{Cx: availW, Cy: h}, parent, 0, hInst, 0)
			setFont(hwnd, w.fontBold)
			w.bindings = append(w.bindings, ctrlBinding{hwnd: hwnd, kind: WidgetGroup, baseY: y, x: padX, w: availW, h: h})
			y += h + dpiY(4)

		case WidgetText:
			h := addStatic(wd.Text, w.fontBody, padX+dpiX(2), availW-dpiX(4))
			y += h + dpiY(6)

		case WidgetAlert:
			body := wd.Text
			hdr := wd.Label
			if prefix := alertTonePrefix(wd.Tone); prefix != "" && !strings.Contains(strings.ToUpper(hdr), prefix) && !strings.HasPrefix(strings.ToUpper(body), prefix) {
				if hdr != "" {
					hdr = "[" + prefix + "] " + hdr
				} else {
					body = "[" + prefix + "] " + body
				}
			}
			if hdr != "" {
				body = hdr + "\r\n" + body
			}
			body = toCRLF(body)
			lines := estimateLines(body, int(availW-dpiX(28)), avgCharPx)
			rawH := int32(lines)*lineH + dpiY(14)
			maxAlertH := dpiY(200)
			minAlertH := dpiY(40)
			style := co.WS_CHILD | co.WS_VISIBLE | co.WS_GROUP | co.WS_TABSTOP | co.WS(co.ES_READONLY|co.ES_MULTILINE|co.ES_AUTOVSCROLL)
			if rawH > maxAlertH {
				style |= co.WS_VSCROLL
			}
			h := min(maxAlertH, max(minAlertH, rawH))
			id := nextID
			nextID++
			hwnd, _ := win.CreateWindowEx(co.WS_EX_STATICEDGE, win.ClassNameStr("EDIT"), body,
				style, win.POINT{X: padX, Y: y}, win.SIZE{Cx: availW, Cy: h}, parent, win.HMENU(id), hInst, 0)
			setFont(hwnd, w.fontBody)
			if wd.Tone != "" {
				w.toneByHwnd[hwnd] = wd.Tone
			}
			b := ctrlBinding{hwnd: hwnd, kind: WidgetAlert, tone: wd.Tone, baseY: y, x: padX, w: availW, h: h}
			w.bindings = append(w.bindings, b)
			w.byID[id] = &w.bindings[len(w.bindings)-1]
			y += h + dpiY(8)

		case WidgetReadOnlyBox:
			if wd.Label != "" {
				h := addStatic(wd.Label, w.fontBold, padX, availW)
				y += h + dpiY(2)
			}
			body := toCRLF(wd.Text)
			lines := estimateLines(body, int(availW-dpiX(28)), avgCharPx)
			h := min(dpiY(300), max(dpiY(84), int32(lines)*lineH+dpiY(14)))
			id := nextID
			nextID++
			hwnd, _ := win.CreateWindowEx(co.WS_EX_CLIENTEDGE, win.ClassNameStr("EDIT"), body,
				co.WS_CHILD|co.WS_VISIBLE|co.WS_GROUP|co.WS_TABSTOP|co.WS_VSCROLL|co.WS(co.ES_READONLY|co.ES_MULTILINE|co.ES_AUTOVSCROLL),
				win.POINT{X: padX, Y: y}, win.SIZE{Cx: availW, Cy: h}, parent, win.HMENU(id), hInst, 0)
			setFont(hwnd, w.fontMono)
			b := ctrlBinding{hwnd: hwnd, kind: WidgetReadOnlyBox, baseY: y, x: padX, w: availW, h: h}
			w.bindings = append(w.bindings, b)
			w.byID[id] = &w.bindings[len(w.bindings)-1]
			y += h + dpiY(10)

		case WidgetCheckBox:
			id := nextID
			nextID++
			cbLines := estimateLines(wd.Label, int(availW-dpiX(32)), avgCharPx)
			h := max(dpiY(24), int32(cbLines)*lineH+dpiY(6))
			style := co.WS_CHILD | co.WS_VISIBLE | co.WS_GROUP | co.WS_TABSTOP | co.WS(co.BS_AUTOCHECKBOX|co.BS_NOTIFY)
			if cbLines > 1 {
				style |= co.WS(co.BS_MULTILINE)
			}
			hwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), winLabel(wd.Label),
				style, win.POINT{X: padX + dpiX(2), Y: y}, win.SIZE{Cx: availW - dpiX(4), Cy: h}, parent, win.HMENU(id), hInst, 0)
			setFont(hwnd, w.fontBody)
			if wd.Checked {
				_, _ = hwnd.SendMessage(co.BM_SETCHECK, win.WPARAM(co.BST_CHECKED), 0)
			}
			if wd.Disabled {
				hwnd.EnableWindow(false)
			}
			b := ctrlBinding{hwnd: hwnd, kind: WidgetCheckBox, action: wd.Action, arg: wd.Arg, secondary: wd.Secondary, baseY: y, x: padX + dpiX(2), w: availW - dpiX(4), h: h}
			w.bindings = append(w.bindings, b)
			w.byID[id] = &w.bindings[len(w.bindings)-1]
			y += h + dpiY(6)

		case WidgetTextInput:
			lblLines := estimateLines(wd.Label, int(availW), avgCharPx)
			lblH := int32(lblLines)*lineH + dpiY(4)
			lblHwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("STATIC"), winLabel(wd.Label),
				co.WS_CHILD|co.WS_VISIBLE|co.WS_GROUP|co.WS(co.SS_LEFT),
				win.POINT{X: padX, Y: y}, win.SIZE{Cx: availW, Cy: lblH}, parent, 0, hInst, 0)
			setFont(lblHwnd, w.fontBold)
			w.bindings = append(w.bindings, ctrlBinding{hwnd: lblHwnd, kind: WidgetText, baseY: y, x: padX, w: availW, h: lblH})
			y += lblH + dpiY(2)
			id := nextID
			nextID++
			h := dpiY(26)
			hwnd, _ := win.CreateWindowEx(co.WS_EX_CLIENTEDGE, win.ClassNameStr("EDIT"), wd.Text,
				co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS(co.ES_AUTOHSCROLL),
				win.POINT{X: padX, Y: y}, win.SIZE{Cx: availW, Cy: h}, parent, win.HMENU(id), hInst, 0)
			setFont(hwnd, w.fontBody)
			b := ctrlBinding{hwnd: hwnd, kind: WidgetTextInput, action: wd.Action, arg: wd.Arg, baseY: y, x: padX, w: availW, h: h}
			w.bindings = append(w.bindings, b)
			w.byID[id] = &w.bindings[len(w.bindings)-1]
			y += h + dpiY(8)

		case WidgetRadioGroup:
			boxTop := y
			innerY := y + dpiY(22)
			groupIdx := len(w.bindings)
			boxHwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), winLabel(wd.Label),
				co.WS_CHILD|co.WS_VISIBLE|co.WS_GROUP|co.WS(co.BS_GROUPBOX),
				win.POINT{X: padX, Y: boxTop}, win.SIZE{Cx: availW, Cy: dpiY(40)}, parent, 0, hInst, 0)
			setFont(boxHwnd, w.fontBold)
			w.bindings = append(w.bindings, ctrlBinding{hwnd: boxHwnd, kind: WidgetGroup, baseY: boxTop, x: padX, w: availW, h: dpiY(40)})

			radioW := availW - dpiX(24)
			for i, opt := range wd.Options {
				id := nextID
				nextID++
				style := co.WS_CHILD | co.WS_VISIBLE | co.WS(co.BS_AUTORADIOBUTTON|co.BS_NOTIFY)
				if i == 0 {
					style |= co.WS_GROUP | co.WS_TABSTOP
				}
				lbl := opt.Label
				if opt.Note != "" {
					lbl += " — " + opt.Note
				}
				rLines := estimateLines(lbl, int(radioW-dpiX(26)), avgCharPx)
				rh := max(dpiY(22), int32(rLines)*lineH+dpiY(6))
				if rLines > 1 {
					style |= co.WS(co.BS_MULTILINE)
				}
				rhwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), winLabel(lbl), style,
					win.POINT{X: padX + dpiX(10), Y: innerY}, win.SIZE{Cx: radioW, Cy: rh}, parent, win.HMENU(id), hInst, 0)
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
				b := ctrlBinding{hwnd: rhwnd, kind: WidgetRadioGroup, action: wd.Action, arg: arg1, secondary: arg2, baseY: innerY, x: padX + dpiX(10), w: radioW, h: rh}
				w.bindings = append(w.bindings, b)
				w.byID[id] = &w.bindings[len(w.bindings)-1]
				innerY += rh + dpiY(4)
			}
			boxH := innerY - boxTop + dpiY(8)
			w.bindings[groupIdx].h = boxH
			moveCtrl(boxHwnd, padX, boxTop, availW, boxH, false)
			y = boxTop + boxH + dpiY(8)

		case WidgetButton:
			id := nextID
			nextID++
			bLines := estimateLines(wd.Label, int(availW-dpiX(22)), avgCharPx)
			bh := max(dpiY(30), int32(bLines)*lineH+dpiY(10))
			style := co.WS_CHILD | co.WS_VISIBLE | co.WS_GROUP | co.WS_TABSTOP | co.WS(co.BS_PUSHBUTTON|co.BS_LEFT|co.BS_NOTIFY)
			if bLines > 1 {
				style |= co.WS(co.BS_MULTILINE)
			}
			hwnd, _ := win.CreateWindowEx(0, win.ClassNameStr("BUTTON"), winLabel(wd.Label),
				style, win.POINT{X: padX, Y: y}, win.SIZE{Cx: availW, Cy: bh}, parent, win.HMENU(id), hInst, 0)
			if wd.Tone == "bad" || wd.Tone == "warn" {
				setFont(hwnd, w.fontBold)
			} else {
				setFont(hwnd, w.fontBody)
			}
			if wd.Disabled {
				hwnd.EnableWindow(false)
			}
			b := ctrlBinding{hwnd: hwnd, kind: WidgetButton, tone: wd.Tone, action: wd.Action, arg: wd.Arg, secondary: wd.Secondary, baseY: y, x: padX, w: availW, h: bh}
			w.bindings = append(w.bindings, b)
			w.byID[id] = &w.bindings[len(w.bindings)-1]
			y += bh + dpiY(2)
			if wd.Text != "" {
				nh := addStatic(wd.Text, w.fontBody, padX+dpiX(8), availW-dpiX(12))
				y += nh + dpiY(5)
			} else {
				y += dpiY(4)
			}
		}
	}

	w.contentH = y + dpiY(16)
	w.rebuildIDMap()

	// Restore keyboard focus gracefully for screen readers
	var focusBinding *ctrlBinding
	if prevTitle == w.screen.Title && focusedKey != "" {
		for i := range w.bindings {
			b := &w.bindings[i]
			if b.action+"|"+b.arg+"|"+b.secondary == focusedKey && b.hwnd != 0 {
				focusBinding = b
				break
			}
		}
	}
	if focusBinding == nil {
		for i := range w.bindings {
			b := &w.bindings[i]
			if b.kind == WidgetButton || b.kind == WidgetRadioGroup || b.kind == WidgetCheckBox || b.kind == WidgetTextInput {
				focusBinding = b
				break
			}
		}
	}
	if focusBinding != nil {
		focusBinding.hwnd.SetFocus()
	} else if w.screen.PrimaryAction != "" {
		w.btnPrimary.SetFocus()
	}

	rcLeft, _ := w.leftPane.Hwnd().GetClientRect()
	w.rerenderVisuals(int(rcLeft.Right-rcLeft.Left), int(rcLeft.Bottom-rcLeft.Top))
	w.updateScrollBar()
	if focusBinding != nil && prevTitle == w.screen.Title {
		w.ensureBindingVisible(focusBinding)
	}
	_ = w.leftPane.Hwnd().InvalidateRect(nil, true)
	_ = w.rightPane.Hwnd().InvalidateRect(nil, true)
}

func alertTonePrefix(tone string) string {
	switch tone {
	case "bad":
		return "URGENT"
	case "warn":
		return "WARNING"
	default:
		return ""
	}
}

func (w *winUI) rebuildIDMap() {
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
	pad := int(dpiX(6))
	w.mapBGRA = nil
	w.mapRegions = nil
	w.artBGRA = nil

	if w.screen.ShowMap {
		mapH := paneH * 58 / 100
		artH := paneH - mapH - pad*3
		minArt := int(dpiY(90))
		if artH < minArt {
			artH = minArt
			mapH = max(int(dpiY(100)), paneH-artH-pad*3)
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
	step := dpiY(28)
	switch req {
	case co.SB_REQ_LINEUP:
		w.scrollBy(-step)
	case co.SB_REQ_LINEDOWN:
		w.scrollBy(step)
	case co.SB_REQ_PAGEUP:
		w.scrollBy(-page + step)
	case co.SB_REQ_PAGEDOWN:
		w.scrollBy(page - step)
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
