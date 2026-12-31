package desktop

import (
	"image"

	"kalyria/internal/game"
)

// WidgetKind identifies one native control in a declarative desktop Screen.
type WidgetKind int

const (
	WidgetText       WidgetKind = iota // Read-only paragraph or status note
	WidgetAlert                        // Emphasized advisor notice (Tone: "", "good", "warn", "bad")
	WidgetRadioGroup                   // Native mutually-exclusive radio buttons inside a GroupBox / NSBox
	WidgetCheckBox                     // Native checkbox toggling a boolean state
	WidgetTextInput                    // Native single-line text input (EDIT / NSTextField)
	WidgetButton                       // Native push button with optional explanatory note
	WidgetGroup                        // Visual section/GroupBox header grouping the controls that follow
	WidgetReadOnlyBox                  // Multi-line scrollable read-only text box (chronicle, overview, battle log)
)

// RadioOption is one radio button inside a WidgetRadioGroup.
type RadioOption struct {
	Value    string
	Label    string
	Note     string
	Selected bool
	Disabled bool
}

// Widget describes one native UI control rendered by the Windows (Win32) or macOS (AppKit) backend.
type Widget struct {
	Kind      WidgetKind
	ID        string // Action or field identifier
	Label     string // Primary accessible label (may include '&' mnemonic on Windows)
	Text      string // Secondary text, description, or multi-line body
	Tone      string // "", "good", "warn", "bad"
	Disabled  bool
	Checked   bool
	Options   []RadioOption
	Action    string // Command name dispatched to App.Dispatch(action, arg)
	Arg       string
	Secondary string // Optional second argument
}

// Screen is a complete, platform-independent snapshot of the current desktop window state.
type Screen struct {
	WindowTitle string
	Title       string
	Subtitle    string
	StatusBar   string
	FeedbackOK  bool
	FeedbackMsg string

	// Visual art & map
	ShowMap    bool
	MapCaption string
	PictureSVG string
	PictureAlt string // Screen-reader accessible description of the art frieze
	World      *game.WorldState

	// Native controls in top-to-bottom tab order
	Widgets []Widget

	// Footer controls
	CanBack        bool
	BackLabel      string
	PrimaryLabel   string
	PrimaryAction  string
	PrimaryArg     string
	PrimaryDefault bool // If true, Enter activates PrimaryAction as the dialog default button

	// In-game menu state
	InGame  bool
	CanSave bool // True when saving to disk is currently allowed (in-game and not mid-year prompt)
}

// MapImage renders the current world map at (width, height) along with hit-test regions.
func (s Screen) MapImage(width, height int) (*image.RGBA, []MapHitRegion) {
	return RenderMap(s.World, width, height)
}

// PictureImage renders the current screen's art frieze (or crest) at (width, height).
func (s Screen) PictureImage(width, height int) (*image.RGBA, error) {
	return RenderSVG(s.PictureSVG, width, height)
}
