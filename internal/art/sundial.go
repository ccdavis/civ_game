package art

import (
	"fmt"
	"math"
)

const (
	sundialW = 640.0
	sundialH = 260.0
)

// Season names and default stage captions matching the four quarters of a Kalyria year.
var (
	SeasonNames = [4]string{"Spring", "Summer", "Autumn", "Winter"}
	SeasonStage = [4]string{
		"Weather, Envoys & Foreign Courts",
		"Marches, Fleets & Campaigns",
		"Harvest, Trade & Granaries",
		"Temples, Laws & Year-End Reckoning",
	}
)

// Sundial draws the classical hemicycle sundial and revolving sun arc shown as the seasons turn
// between years, in the artistic manner of the player's realm.
type Sundial struct {
	Nation string
	Year   int
	Season int    // 0=Spring, 1=Summer, 2=Autumn, 3=Winter
	Step   int    // 0..11 across the solar arc (defaults to Season*3+1 if negative)
	Stage  string // optional seasonal stage caption for Words()
}

func (s Sundial) clampedSeason() int {
	if s.Season < 0 {
		return 0
	}
	if s.Season > 3 {
		return 3
	}
	return s.Season
}

func (s Sundial) clampedStep() int {
	st := s.Step
	if st < 0 {
		st = s.clampedSeason()*3 + 1
	}
	if st > 11 {
		st = 11
	}
	return st
}

// sunArcPoint computes the (x, y) position of the sun along the celestial arc for step 0..11.
func sunArcPoint(step int) (float64, float64) {
	// Arc sweeps from East (left) through Zenith (top center) to West (right).
	t := float64(step) / 11.0
	ang := math.Pi * (0.90 - 0.80*t) // ~162 deg down to ~18 deg
	cx, cy := sundialW/2.0, 148.0
	rx, ry := 238.0, 102.0
	return cx + math.Cos(ang)*rx, cy - math.Sin(ang)*ry
}

// dialShadowPoint computes the tip of the gnomon's shadow on the carved marble dial face.
func dialShadowPoint(step int) (float64, float64) {
	t := float64(step) / 11.0
	// Opposite the sun: sweeps from right (East shadow at morning) through center to left (West).
	ang := math.Pi * (0.14 + 0.72*t)
	cx, cy := sundialW/2.0, 212.0
	rx, ry := 98.0, 38.0
	return cx + math.Cos(ang)*rx, cy - math.Sin(ang)*ry
}

func (s Sundial) SVG() string {
	season := s.clampedSeason()
	step := s.clampedStep()

	c := &canvas{st: styleOf(cityStyle, s.Nation)}
	d := newDice(fmt.Sprintf("sundial-%s-%d", s.Nation, season))
	c.open(sundialW, sundialH)

	// Seasonal sky bands from top border down to horizon (y=152).
	var skyTop, skyMid, skyLow, hillCol, earthCol, sunCol, rayCol string
	switch season {
	case 0: // Spring: Aegean morning
		skyTop, skyMid, skyLow = "#3c83a6", "#64a8c4", "#a9d6df"
		hillCol, earthCol = "#5a8652", "#9e8856"
		sunCol, rayCol = "#f6d35e", "#fae59b"
	case 1: // Summer: High Mediterranean zenith
		skyTop, skyMid, skyLow = "#1f5f99", "#3c84bd", "#7eb9dc"
		hillCol, earthCol = "#7a8c48", "#c2a15e"
		sunCol, rayCol = "#ffe25c", "#fff0a6"
	case 2: // Autumn: Golden amber harvest dusk
		skyTop, skyMid, skyLow = "#783c24", "#b8632d", "#e3a252"
		hillCol, earthCol = "#7c5832", "#a57942"
		sunCol, rayCol = "#f5ae42", "#fbd27c"
	default: // Winter: Indigo twilight with stars
		skyTop, skyMid, skyLow = "#121d33", "#1d2e4f", "#2f476e"
		hillCol, earthCol = "#2c3d52", "#595e66"
		sunCol, rayCol = "#e6e2cf", "#b8c8dc"
	}

	c.plain(rect(0, bandH, sundialW, 48), skyTop)
	c.plain(rect(0, bandH+48, sundialW, 44), skyMid)
	c.plain(rect(0, bandH+92, sundialW, 46), skyLow)

	// Winter twilight stars & subtle dusk shimmer
	if season == 3 {
		stars := [][3]float64{
			{74, 38, 2.2}, {132, 54, 1.6}, {188, 32, 2.4}, {264, 46, 1.8},
			{348, 34, 2.1}, {416, 52, 1.6}, {486, 36, 2.3}, {554, 48, 1.9},
			{108, 86, 1.5}, {522, 82, 1.7}, {296, 72, 1.5}, {448, 76, 1.4},
		}
		for _, st := range stars {
			c.plain(ell(st[0], st[1], st[2], st[2]), "#f4f1df")
		}
	}

	// Dotted celestial solar path across the sky dome.
	for i := range 12 {
		ax, ay := sunArcPoint(i)
		r := 2.4
		if i == step {
			r = 3.2
		}
		c.plain(ell(ax, ay, r, r), "#efe6ce")
	}

	// Glowing sun disc with rays at current step.
	sx, sy := sunArcPoint(step)
	c.plain(ell(sx, sy, 23, 23), rayCol)
	for i := range 12 {
		a := float64(i) * math.Pi / 6.0
		r0, r1 := 18.0, 29.0
		if i%2 == 1 {
			r1 = 24.0
		}
		c.stroke(line(sx+math.Cos(a)*r0, sy+math.Sin(a)*r0, sx+math.Cos(a)*r1, sy+math.Sin(a)*r1), rayCol, 2.2)
	}
	c.shape(ell(sx, sy, 15, 15), sunCol)

	// Distant rolling hills & classical trees flanking the sanctuary terrace.
	c.hills(sundialW, 150, 24, hillCol, d, 5)
	treeKind := treeOf[s.Nation]
	if treeKind == "" {
		treeKind = "cypress"
	}
	for _, tx := range []float64{46, 98, 542, 594} {
		c.tree(treeKind, tx, 154+d.between(-3, 4), 0.78)
	}
	// Seasonal touches: wheat sheaves in summer/autumn on the flanking terraces.
	if season == 1 || season == 2 {
		for _, wx := range []float64{136, 150, 164, 476, 490, 504} {
			c.wheat(wx, 170, 1.15)
		}
	}

	// Sanctuary courtyard & horizon line.
	c.plain(rect(0, 152, sundialW, sundialH-bandH-152), earthCol)
	c.stroke(line(0, 152, sundialW, 152), "#d9be7a", 2.0)

	// Stepped classical marble plinth & hemicycle sundial altar.
	cx := sundialW / 2.0
	c.shape(rect(cx-186, 224, 372, 16), "#d6cbb5")
	c.shape(rect(cx-162, 212, 324, 13), "#e8dec8")
	c.shape(rect(cx-132, 162, 264, 52), "#efe6d2")

	// Carved concave hemicycle dial face.
	c.shape(fmt.Sprintf("M%.1f 212 A114 50 0 0 1 %.1f 212 Z", cx-114, cx+114), "#f7f1e1")
	c.stroke(fmt.Sprintf("M%.1f 212 A104 44 0 0 1 %.1f 212", cx-104, cx+104), "#9a7b3c", 1.8)

	// Twelve carved radial hour marks around the hemicycle.
	for i := range 12 {
		hx, hy := dialShadowPoint(i)
		// Small tick inward toward center
		dx, dy := cx-hx, 212.0-hy
		ln := math.Hypot(dx, dy)
		if ln > 1 {
			tx, ty := hx+dx/ln*7, hy+dy/ln*7
			c.stroke(line(hx, hy, tx, ty), "#6b5638", 1.6)
		}
		c.plain(ell(hx, hy, 2.2, 2.2), "#3a2d1d")
	}

	// Sweeping gnomon shadow cast across the marble dial opposite the sun.
	shX, shY := dialShadowPoint(step)
	c.plain(poly(cx-3, 212, cx+4, 212, shX+3, shY, shX-2, shY), "#3a3026")
	c.stroke(line(cx, 212, shX, shY), "#1e1812", 2.8)

	// Central carved bronze gnomon triangle.
	c.shape(poly(cx-3, 212, cx, 168, cx+18, 212), "#b88a32")
	c.stroke(line(cx, 212, cx, 168), "#f0cf73", 2.0)

	// Four seasonal marker medallions along the lower plinth step.
	for i := range 4 {
		mx := cx - 120 + float64(i)*80
		my := 232.0
		fill := "#8c7f6a"
		if i == season {
			fill = "#e3b23c"
		} else if i < season {
			fill = "#b89a5a"
		}
		c.shape(ell(mx, my, 5.5, 5.5), fill)
	}

	return c.finish(sundialW, sundialH)
}

func (s Sundial) Words() string {
	season := s.clampedSeason()
	skyDesc := [4]string{
		"a fresh morning sky of Spring as the sun rises in the east",
		"a bright azure Summer sky with the sun high at zenith",
		"a warm amber Autumn sky as the sun descends toward the west",
		"a deep starry Winter twilight sky",
	}[season]
	stage := s.Stage
	if stage == "" {
		stage = SeasonStage[season]
	}
	yr := ""
	if s.Year > 0 {
		yr = fmt.Sprintf(" Year %d, %s: %s.", s.Year, SeasonNames[season], stage)
	}
	return fmt.Sprintf(
		"In the manner of %s. A carved marble hemicycle sundial stands beneath %s, its bronze gnomon casting a shadow across the hour marks.%s",
		styleOf(cityStyle, s.Nation).manner, skyDesc, yr,
	)
}
