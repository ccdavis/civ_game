package desktop

import "embed"

//go:embed assets/*
var EmbeddedAssets embed.FS

// CrestSVG returns the embedded Kalyria heraldic crest SVG for the title screen and About dialog.
func CrestSVG() string {
	b, err := EmbeddedAssets.ReadFile("assets/crest.svg")
	if err != nil {
		return ""
	}
	return string(b)
}
