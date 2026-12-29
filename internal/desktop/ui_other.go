//go:build !windows && !darwin

package desktop

import "fmt"

// Run reports that the native desktop GUI targets Windows (Win32) and macOS (AppKit).
// On Linux, players can run the terminal edition or web edition via cmd/kalyria.
func Run(_ *App) error {
	return fmt.Errorf("kalyria-desktop native GUI is built for Windows (Win32) and macOS (AppKit); on Linux run `kalyria` for terminal mode or `kalyria -web` for the web UI")
}
