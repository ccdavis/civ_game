package cli

import (
	"io"
	"os"
)

// Style provides optional ANSI terminal styling.
type Style struct {
	On bool
}

// NewStyle enables ANSI styling only when requested and output is a terminal.
func NewStyle(useColor bool, out io.Writer) Style {
	return Style{On: useColor && isTerminalWriter(out)}
}

func isTerminalWriter(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func isTerminalReader(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func (s Style) wrap(code, text string) string {
	if !s.On {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}

func (s Style) Bold(t string) string  { return s.wrap("1", t) }
func (s Style) Gold(t string) string  { return s.wrap("1;33", t) }
func (s Style) Cyan(t string) string  { return s.wrap("36", t) }
func (s Style) Green(t string) string { return s.wrap("32", t) }
func (s Style) Red(t string) string   { return s.wrap("1;31", t) }
func (s Style) Dim(t string) string   { return s.wrap("2", t) }
