package game

import (
	"cmp"
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const BaseASCIIMap = `
                     THE CONTINENT OF KALYRIA & GULF OF SARON
  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
   ~  MYRTOAN             _.-~~-._      _.-~~-._     ^^^ NORTHERN TIMBERLANDS ^^^
     ~ OCEAN            .'  &&&   '-..-' && /\  '-.     &&  /\  /\   Copper
   ~               _.-'/  *Branford  &&    /  \    '-.._   /  \/  \  Hills  _.-~-.
        _.-.     .'   |  [VELDRIA] \      /    \  Twin  '-/   /\   '-.__.-'  .    '-.
   ~   ( /\ )    \     \  ~~Bran R. \    /      \ Rivers :   /  \      .   .   .     \
        '--'      '.   _'-._ . . . . \  / . . . .\ . . . : .'    '.     Eastern       '-._
     Ostrakon Isle  \ /     :         \/          \     .'         '.   Plains            \
       _.-~~-.       v Sound:  &&     ||   Great   |  .'             :            _.-~-.  /
     .' *Kyme \  _.-'  of   :         ||   River   : /   [ARDASHA]    :   ====== /     '-'
    / [THALASSOS]     Kyme .'  [ORESTIA]   Halyx  : /   *Susa-Kalyr=============/~~~~Estuary
    \   /\    / ~  _.-~~~-'   *Orestium    ||=====+========Royal Road==========='-.
     '.Cape  / ~  /  Gulf     /\     ||    ||    /:\                        .   .  '-.
   ~   \Lykos|   |  of Saron    \    ||  /\||/\ / : '._     .     .    Steppe    .    \
     ~  '---'  ~ |         _..--+\/\/||/Iron Pass :    '-._     .      Marches     .   |
   ~   (.)  ~    \   /\   /  /\  :   ||    ||  \   :       '-._    .     .     .      /
     ~    ~   ~   | /  \ | [KRATOS]  || /\ || /\\   '._ [SOLYMA]'-._              _.-'
       _.-~-._  ~ |/ /\ \| *Lakedor  : /  \||/  \:     *Heliopolis  '-.       _.-'
   ~ .'  /\   '-. \ Highland Basin  : / Terraced \:   ~  Oasis Canals  '-.  .'
    / *Qart-    /  \  /\      _.-.  :   Foothills :     ~~~   // || \\    '-'
   |  Hadasht  / ~  '._   _.-'    '-:_           _:_       _//_||_\\_   ~   ~
    \ [QART-  '-.  (.) '-'   ~   ~    '~-.___.-~'   '~-..-'  Halyx   '~-._    ~
     'MELQART]--'   (.)   Barrier Isles   SOUTHERN SEA       Delta        '~~~
  ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
  Legend: * Capital  [REALM]  :..: Borders  /\/\ Mountains  && Forests  === Roads  ||/~~ Rivers`

// RenderASCIIMap returns the ASCII reference map, optionally annotated with current realm status & wars.
func RenderASCIIMap(world *WorldState) string {
	lines := []string{strings.TrimRight(BaseASCIIMap, " \t\n\r")}
	if world == nil {
		return strings.Join(lines, "\n")
	}

	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("  CURRENT REALMS (Year %d | Climate: %s):", world.Year, world.ClimatePhase))
	lines = append(lines, "  "+strings.Repeat("-", 78))
	stageLabels := []string{"Stable", "Strained", "Maint.Crisis", "Decline I", "Decline II", "Contracted"}

	for nid, n := range world.AllNations() {
		marker := "   "
		if nid == world.PlayerID {
			marker = "YOU"
		} else if !n.Alive {
			marker = " X "
		}
		stage := stageLabels[min(n.Greer.CollapseStage, len(stageLabels)-1)]
		enemies := world.EnemiesOf(nid)
		var warNames []string
		for _, e := range enemies {
			warNames = append(warNames, world.Nations[e].ShortName)
		}
		warStr := ""
		if len(warNames) > 0 {
			warStr = " | WAR: " + strings.Join(warNames, ", ")
		}
		lines = append(lines, fmt.Sprintf(
			"  [%s] %-13s Prov:%d  Pop:%5.0fk  Cap:%4.0f (%-12s)%s",
			marker, n.ShortName, n.Provinces, n.TotalPopulation(), n.Greer.Capital, stage, warStr,
		))
	}

	if len(world.Campaigns) > 0 {
		lines = append(lines, "")
		lines = append(lines, "  ACTIVE MILITARY CAMPAIGNS:")
		for _, c := range world.Campaigns {
			atk := world.Nations[c.AttackerID].ShortName
			dfn := world.Nations[c.DefenderID].ShortName
			rulerTag := ""
			if c.RulerPresent {
				rulerTag = " [RULER WITH ARMY]"
			}
			lines = append(lines, fmt.Sprintf(
				"   -> %s marching on %s (%s, %s troops, terrain: %s)%s",
				atk, dfn, FormatObjective(c.Objective), FormatComma(c.TroopsCommitted), c.Terrain, rulerTag,
			))
		}
	}
	return strings.Join(lines, "\n")
}

// ---------------------------------------------------------------------------
// Deterministic Cartographic Geometry Helpers for the SVG Reference Map
// ---------------------------------------------------------------------------

type pt struct{ x, y float64 }

func detNoise(seed, step, idx int) float64 {
	val := math.Sin(float64(seed)*127.1+float64(step)*311.7+float64(idx)*74.7) * 43758.5453123
	frac := val - math.Floor(val)
	return frac*2.0 - 1.0
}

func subdividePolyline(pts []pt, iterations int, roughness, maxDisp float64, seed int, closed bool) []pt {
	curr := slices.Clone(pts)
	for step := range iterations {
		nxt := make([]pt, 0, len(curr)*2)
		n := len(curr)
		edgeCount := n - 1
		if closed {
			edgeCount = n
		}
		decay := math.Pow(0.56, float64(step))
		for i := range edgeCount {
			p1 := curr[i]
			p2 := curr[(i+1)%n]
			nxt = append(nxt, p1)
			dx := p2.x - p1.x
			dy := p2.y - p1.y
			segLen := math.Hypot(dx, dy)
			if segLen < 3.0 {
				continue
			}
			nx := -dy / segLen
			ny := dx / segLen
			tx := dx / segLen
			ty := dy / segLen

			amp := math.Min(maxDisp*decay, segLen*roughness)
			nOff := detNoise(seed, step, i*2) * amp
			tOff := detNoise(seed+19, step, i*2+1) * math.Min(amp*0.45, segLen*0.12)
			mx := 0.5*(p1.x+p2.x) + nx*nOff + tx*tOff
			my := 0.5*(p1.y+p2.y) + ny*nOff + ty*tOff
			nxt = append(nxt, pt{mx, my})
		}
		if !closed {
			nxt = append(nxt, curr[len(curr)-1])
		}
		curr = nxt
	}
	return curr
}

func pointsToSmoothPath(pts []pt, closed bool, tension float64) string {
	n := len(pts)
	if n < 2 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "M %.1f %.1f", pts[0].x, pts[0].y)
	count := n - 1
	if closed {
		count = n
	}
	for i := range count {
		var p0, p3 pt
		if closed {
			p0 = pts[(i-1+n)%n]
			p3 = pts[(i+2)%n]
		} else {
			if i > 0 {
				p0 = pts[i-1]
			} else {
				p0 = pts[0]
			}
			if i+2 < n {
				p3 = pts[i+2]
			} else {
				p3 = pts[n-1]
			}
		}
		p1 := pts[i]
		p2 := pts[(i+1)%n]

		c1x := p1.x + (p2.x-p0.x)*tension
		c1y := p1.y + (p2.y-p0.y)*tension
		c2x := p2.x - (p3.x-p1.x)*tension
		c2y := p2.y - (p3.y-p1.y)*tension
		fmt.Fprintf(&b, " C %.1f %.1f, %.1f %.1f, %.1f %.1f", c1x, c1y, c2x, c2y, p2.x, p2.y)
	}
	if closed {
		b.WriteString(" Z")
	}
	return b.String()
}

func softRegionBlob(pts []pt, fill string, opacity float64, seed int) string {
	sub := subdividePolyline(pts, 2, 0.14, 12.0, seed, true)
	d := pointsToSmoothPath(sub, true, 0.22)
	return fmt.Sprintf(`<path d="%s" fill="%s" fill-opacity="%.2f" />`, d, fill, opacity)
}

func mountainSVG(cx, cy, w, h float64, variant int) string {
	skew := float64((variant%5)-2) * (w * 0.045)
	tx := cx + skew
	ty := cy - h
	lx := cx - w*0.54
	ly := cy + h*0.06
	rx := cx + w*0.56
	ry := cy + h*0.05

	mx := tx - w*0.07 + skew*0.3
	my := cy - h*0.46
	bx := tx + w*0.05
	by := cy + h*0.04
	spurX := mx - w*0.19
	spurY := cy - h*0.12

	cLX := (lx+tx)*0.5 + w*0.05
	cLY := (ly+ty)*0.5 + h*0.10
	cRX := (rx+tx)*0.5 - w*0.04
	cRY := (ry+ty)*0.5 + h*0.08

	sunFlank := fmt.Sprintf(
		"M %.1f %.1f Q %.1f %.1f %.1f %.1f L %.1f %.1f Q %.1f %.1f %.1f %.1f Z",
		lx+w*0.06, ly-1.0, cLX, cLY, tx, ty, mx, my, spurX+2, spurY, bx-w*0.08, by-1.5,
	)
	shadeFlank := fmt.Sprintf(
		"M %.1f %.1f Q %.1f %.1f %.1f %.1f Q %.1f %.1f %.1f %.1f L %.1f %.1f Z",
		tx, ty, cRX, cRY, rx, ry, (rx+bx)*0.5, by-h*0.10, bx, by, mx, my,
	)

	var hachures []string
	for _, frac := range []float64{0.25, 0.45, 0.66} {
		sx := tx + (rx-tx)*frac*0.85
		sy := ty + (ry-ty)*frac*0.92 + h*0.04
		ex := sx + w*(0.14-frac*0.05)
		ey := sy + h*(0.26-frac*0.10)
		hachures = append(hachures, fmt.Sprintf("M %.1f %.1f L %.1f %.1f", sx, sy, ex, ey))
	}
	hachureD := strings.Join(hachures, " ")

	return fmt.Sprintf(
		`<g><ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="#b69870" fill-opacity="0.22" />`+
			`<path d="%s" fill="#f5ead0" fill-opacity="0.62" />`+
			`<path d="%s" fill="#856848" fill-opacity="0.48" />`+
			`<path d="%s" stroke="#5c442a" stroke-width="0.85" stroke-linecap="round" stroke-opacity="0.65" />`+
			`<path d="M %.1f %.1f Q %.1f %.1f %.1f %.1f Q %.1f %.1f %.1f %.1f" fill="none" stroke="#4a341e" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />`+
			`<path d="M %.1f %.1f L %.1f %.1f Q %.1f %.1f %.1f %.1f M %.1f %.1f L %.1f %.1f" fill="none" stroke="#5b4127" stroke-width="1.05" stroke-linecap="round" /></g>`,
		cx, cy-h*0.08, w*0.50, h*0.24,
		sunFlank, shadeFlank, hachureD,
		lx, ly, cLX, cLY, tx, ty, cRX, cRY, rx, ry,
		tx, ty, mx, my, (mx+bx)*0.5+1.2, (my+by)*0.5, bx, by, mx, my, spurX, spurY,
	)
}

func hillSVG(cx, cy, w, h float64) string {
	lx, rx := cx-w*0.5, cx+w*0.5
	return fmt.Sprintf(
		`<g><path d="M %.1f %.1f Q %.1f %.1f %.1f %.1f Q %.1f %.1f %.1f %.1f Z" fill="#9c7f5a" fill-opacity="0.34" />`+
			`<path d="M %.1f %.1f Q %.1f %.1f %.1f %.1f" fill="none" stroke="#664e34" stroke-width="1.15" stroke-linecap="round" /></g>`,
		cx, cy-h*0.72, cx+w*0.28, cy-h*0.65, rx, cy, cx+w*0.2, cy-h*0.12, cx-w*0.04, cy,
		lx, cy, cx, cy-h*1.35, rx, cy,
	)
}

func treeClusterSVG(cx, cy, s float64) string {
	return fmt.Sprintf(
		`<g><ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="#5d6e43" fill-opacity="0.28" />`+
			`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#748c54" fill-opacity="0.86" stroke="#3f502a" stroke-width="0.8" />`+
			`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#627944" fill-opacity="0.88" stroke="#3f502a" stroke-width="0.8" />`+
			`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#839b61" fill-opacity="0.90" stroke="#3f502a" stroke-width="0.8" />`+
			`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#6e864e" fill-opacity="0.90" stroke="#3f502a" stroke-width="0.8" />`+
			`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="#8ca468" fill-opacity="0.92" stroke="#3b4b27" stroke-width="0.85" /></g>`,
		cx, cy+2.6*s, 7.8*s, 2.8*s,
		cx-4.5*s, cy+0.8*s, 3.4*s,
		cx+4.4*s, cy+1.0*s, 3.3*s,
		cx-1.8*s, cy-1.8*s, 3.7*s,
		cx+2.0*s, cy-1.5*s, 3.5*s,
		cx, cy+0.6*s, 3.6*s,
	)
}

type haloTextOpts struct {
	size        float64
	fill        string
	halo        string
	haloWidth   float64
	outerHalo   string
	outerWidth  float64
	weight      string
	style       string
	anchor      string
	haloOpacity float64
}

func haloText(x, y float64, text string, opt haloTextOpts) string {
	if opt.size == 0 {
		opt.size = 13.0
	}
	if opt.fill == "" {
		opt.fill = "#1c1007"
	}
	if opt.halo == "" {
		opt.halo = "#f7eed8"
	}
	if opt.haloWidth == 0 {
		opt.haloWidth = 5.0
	}
	if opt.outerWidth == 0 {
		opt.outerWidth = 9.0
	}
	if opt.anchor == "" {
		opt.anchor = "middle"
	}
	if opt.haloOpacity == 0 {
		opt.haloOpacity = 0.94
	}
	esc := html.EscapeString(text)
	wtAttr := ""
	if opt.weight != "" && opt.weight != "normal" {
		wtAttr = fmt.Sprintf(` font-weight="%s"`, opt.weight)
	}
	stAttr := ""
	if opt.style != "" && opt.style != "normal" {
		stAttr = fmt.Sprintf(` font-style="%s"`, opt.style)
	}
	common := fmt.Sprintf(`x="%.1f" y="%.1f" text-anchor="%s" font-family="Georgia, 'Times New Roman', serif" font-size="%g"%s%s`,
		x, y, opt.anchor, opt.size, wtAttr, stAttr)

	outerSVG := ""
	if opt.outerHalo != "" {
		outerSVG = fmt.Sprintf(`<text %s stroke="%s" stroke-width="%g" stroke-linejoin="round" stroke-linecap="round" stroke-opacity="0.52" fill="%s">%s</text>`,
			common, opt.outerHalo, opt.outerWidth, opt.outerHalo, esc)
	}
	return fmt.Sprintf(
		`%s<text %s stroke="%s" stroke-width="%g" stroke-linejoin="round" stroke-linecap="round" stroke-opacity="%g" fill="%s">%s</text><text %s fill="%s">%s</text>`,
		outerSVG, common, opt.halo, opt.haloWidth, opt.haloOpacity, opt.halo, esc, common, opt.fill, esc,
	)
}

func buildMainlandAndIslands() map[string]string {
	mainlandCtrl := []pt{
		{344, 162}, {366, 132}, {404, 120}, {438, 132}, {460, 152}, {482, 128}, {522, 114}, {566, 112},
		{604, 128}, {638, 138}, {672, 118}, {716, 112}, {758, 126}, {784, 152}, {804, 174}, {838, 164},
		{884, 152}, {936, 164}, {984, 192}, {1036, 220}, {1082, 252}, {1098, 286}, {1072, 316}, {1038, 328},
		{1012, 344}, {1048, 366}, {1086, 396}, {1104, 438}, {1088, 484}, {1054, 524}, {1008, 552}, {962, 562},
		{922, 578}, {882, 594}, {838, 612}, {792, 626}, {754, 644}, {738, 635}, {724, 648}, {708, 634},
		{694, 640}, {678, 633}, {662, 644}, {632, 626}, {590, 614}, {548, 612}, {516, 624}, {492, 640},
		{470, 614}, {444, 612}, {418, 638}, {394, 608}, {378, 572}, {392, 538}, {374, 504}, {396, 474},
		{424, 444}, {446, 412}, {422, 382}, {386, 368}, {348, 352}, {320, 328}, {316, 298}, {332, 278},
		{352, 260}, {334, 232}, {348, 202}, {332, 180},
	}
	mainlandPts := subdividePolyline(mainlandCtrl, 3, 0.16, 7.5, 23, true)

	thalassosCtrl := []pt{
		{222, 268}, {254, 274}, {278, 296}, {282, 320}, {256, 334}, {274, 354}, {258, 380},
		{238, 404}, {220, 418}, {202, 392}, {208, 364}, {184, 346}, {174, 318}, {192, 290},
	}
	thalassosPts := subdividePolyline(thalassosCtrl, 3, 0.18, 5.5, 41, true)

	ostrakonCtrl := []pt{
		{132, 224}, {158, 214}, {184, 222}, {190, 238}, {172, 250}, {154, 242}, {136, 248}, {124, 236},
	}
	ostrakonPts := subdividePolyline(ostrakonCtrl, 3, 0.18, 4.0, 59, true)

	qartCtrl := []pt{
		{174, 598}, {208, 578}, {248, 576}, {274, 594}, {264, 616}, {294, 608}, {322, 584}, {344, 590},
		{340, 618}, {318, 646}, {282, 668}, {236, 674}, {192, 662}, {166, 638}, {162, 614},
	}
	qartPts := subdividePolyline(qartCtrl, 3, 0.17, 5.5, 73, true)

	minorIslandsCtrl := [][]pt{
		{{290, 256}, {304, 254}, {308, 264}, {294, 268}},
		{{288, 356}, {302, 358}, {298, 370}, {284, 366}},
		{{260, 398}, {274, 402}, {268, 414}, {256, 408}},
		{{162, 358}, {176, 356}, {178, 368}, {164, 370}},
		{{108, 246}, {118, 244}, {120, 252}, {110, 254}},
		{{358, 604}, {374, 600}, {378, 612}, {362, 618}},
		{{372, 632}, {390, 630}, {394, 642}, {376, 646}},
		{{340, 656}, {360, 654}, {362, 666}, {344, 668}},
		{{188, 560}, {204, 556}, {208, 566}, {192, 568}},
		{{140, 594}, {154, 590}, {156, 602}, {142, 606}},
		{{318, 146}, {332, 142}, {334, 152}, {320, 154}},
		{{456, 112}, {472, 110}, {474, 118}, {458, 120}},
		{{816, 146}, {828, 144}, {830, 152}, {818, 154}},
		{{704, 654}, {718, 654}, {716, 661}, {702, 660}},
		{{738, 652}, {750, 653}, {748, 659}, {736, 658}},
		{{1058, 344}, {1074, 342}, {1076, 354}, {1060, 354}},
	}
	minorPaths := make([]string, 0, len(minorIslandsCtrl))
	for idx, ictrl := range minorIslandsCtrl {
		ipts := subdividePolyline(ictrl, 2, 0.18, 2.5, 101+idx*7, true)
		minorPaths = append(minorPaths, pointsToSmoothPath(ipts, true, 0.18))
	}

	return map[string]string{
		"mainland":  pointsToSmoothPath(mainlandPts, true, 0.18),
		"thalassos": pointsToSmoothPath(thalassosPts, true, 0.18),
		"ostrakon":  pointsToSmoothPath(ostrakonPts, true, 0.18),
		"qart":      pointsToSmoothPath(qartPts, true, 0.18),
		"minor_all": strings.Join(minorPaths, " "),
	}
}

func curvedRoutePath(srcID, dstID string, x1, y1, x2, y2, offsetScale float64) (string, float64, float64) {
	type routeKey struct{ a, b string }
	cubicRoutes := map[routeKey][2]pt{
		{"ardasha", "qart_melqart"}:   {{965.0, 675.0}, {520.0, 720.0}},
		{"solyma", "qart_melqart"}:    {{580.0, 695.0}, {410.0, 690.0}},
		{"thalassos", "solyma"}:       {{250.0, 520.0}, {460.0, 710.0}},
		{"thalassos", "qart_melqart"}: {{195.0, 445.0}, {195.0, 535.0}},
		{"thalassos", "kratos"}:       {{288.0, 428.0}, {348.0, 498.0}},
		{"orestia", "thalassos"}:      {{445.0, 372.0}, {340.0, 356.0}},
		{"orestia", "solyma"}:         {{615.0, 382.0}, {675.0, 452.0}},
	}
	var c1, c2 pt
	found := false
	if pts, ok := cubicRoutes[routeKey{srcID, dstID}]; ok {
		c1, c2 = pts[0], pts[1]
		found = true
	} else if pts, ok := cubicRoutes[routeKey{dstID, srcID}]; ok {
		c1, c2 = pts[1], pts[0]
		found = true
	}
	if found {
		c1.y += offsetScale * 0.6
		c2.y += offsetScale * 0.6
		d1 := math.Max(1.0, math.Hypot(c1.x-x1, c1.y-y1))
		d2 := math.Max(1.0, math.Hypot(c2.x-x2, c2.y-y2))
		sx, sy := x1+(c1.x-x1)/d1*13.0, y1+(c1.y-y1)/d1*13.0
		ex, ey := x2+(c2.x-x2)/d2*13.0, y2+(c2.y-y2)/d2*13.0
		bmx := 0.125*sx + 0.375*c1.x + 0.375*c2.x + 0.125*ex
		bmy := 0.125*sy + 0.375*c1.y + 0.375*c2.y + 0.125*ey
		return fmt.Sprintf("M %.1f %.1f C %.1f %.1f, %.1f %.1f, %.1f %.1f", sx, sy, c1.x, c1.y, c2.x, c2.y, ex, ey), bmx, bmy
	}

	mx := 0.5 * (x1 + x2)
	my := 0.5 * (y1 + y2)
	dx := x2 - x1
	dy := y2 - y1
	dist := math.Max(1.0, math.Hypot(dx, dy))
	nx, ny := -dy/dist, dx/dist
	bend := 20.0 + offsetScale
	cx, cy := mx+nx*bend, my+ny*bend

	d1 := math.Max(1.0, math.Hypot(cx-x1, cy-y1))
	d2 := math.Max(1.0, math.Hypot(cx-x2, cy-y2))
	sx, sy := x1+(cx-x1)/d1*13.0, y1+(cy-y1)/d1*13.0
	ex, ey := x2+(cx-x2)/d2*13.0, y2+(cy-y2)/d2*13.0
	bmx := 0.25*sx + 0.5*cx + 0.25*ex
	bmy := 0.25*sy + 0.5*cy + 0.25*ey
	return fmt.Sprintf("M %.1f %.1f Q %.1f %.1f %.1f %.1f", sx, sy, cx, cy, ex, ey), bmx, bmy
}

// GenerateSVGMap creates a high-detail classical parchment SVG reference map of Kalyria
// with province control shading and writes it to outputPath.
func GenerateSVGMap(outputPath string, world *WorldState) (string, error) {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return "", err
	}
	svg := RenderSVGMap(world)
	if err := os.WriteFile(outputPath, []byte(svg), 0o644); err != nil {
		return "", err
	}
	return outputPath, nil
}

// RenderSVGMap renders the classical parchment SVG map of Kalyria with every province shaded
// according to its controlling country.
func RenderSVGMap(world *WorldState) string {
	shapes := buildMainlandAndIslands()
	allLandD := strings.Join([]string{
		shapes["mainland"],
		shapes["thalassos"],
		shapes["ostrakon"],
		shapes["qart"],
		shapes["minor_all"],
	}, " ")

	if world != nil {
		world.NormalizeProvinces()
	}

	// Build shaded province polygons and dynamic internal vs international border segments.
	ownerOf := func(p ProvinceSpec) string {
		if world != nil && world.ProvinceOwners != nil {
			if o, ok := world.ProvinceOwners[p.ID]; ok && o != "" {
				return o
			}
		}
		return p.InitialOwner
	}
	nationShortName := func(nid string) string {
		if world != nil && world.Nations[nid] != nil {
			return world.Nations[nid].ShortName
		}
		fallback := map[string]string{
			"thalassos": "Thalassos", "veldria": "Veldria", "orestia": "Orestia",
			"kratos": "Kratos", "ardasha": "Ardasha", "qart_melqart": "Qart-Melqart", "solyma": "Solyma",
		}
		if s, ok := fallback[nid]; ok {
			return s
		}
		return nid
	}

	type edgeOwnerInfo struct {
		a, b    pt
		owners  []string
		provIDs []string
	}
	edgeMap := make(map[string]*edgeOwnerInfo)
	var edgeOrder []string

	provincePolys := make([]string, 0, len(KalyriaProvinces))
	for _, p := range KalyriaProvinces {
		owner := ownerOf(p)
		alive := isProvinceOwnerAlive(world, owner)
		col := GetNationMapColor(owner)
		fill := col.Fill
		opacity := ProvinceFillOpacity
		if !alive {
			fill = "#8c857c"
			opacity = 0.34
		}
		ownerName := nationShortName(owner)
		statusSuffix := ""
		if !alive {
			statusSuffix = " (Collapsed)"
		} else if p.InitialOwner != owner {
			statusSuffix = fmt.Sprintf(" (formerly %s)", nationShortName(p.InitialOwner))
		}
		tip := fmt.Sprintf("%s — Controlled by %s%s", p.Name, ownerName, statusSuffix)
		provincePolys = append(provincePolys, fmt.Sprintf(
			`<polygon class="kalyria-province" data-province-id="%s" data-province-name="%s" data-owner-id="%s" data-owner-name="%s" points="%s" fill="%s" fill-opacity="%.2f" stroke="%s" stroke-width="0.9" stroke-opacity="0.32" stroke-dasharray="3,2"><title>%s</title></polygon>`,
			html.EscapeString(p.ID), html.EscapeString(p.Name), html.EscapeString(owner), html.EscapeString(ownerName),
			polygonPointsAttr(p.Polygon), fill, opacity, col.Stroke, html.EscapeString(tip),
		))

		for i := range p.Polygon {
			a := p.Polygon[i]
			b := p.Polygon[(i+1)%len(p.Polygon)]
			k := edgeKey(a, b)
			info, ok := edgeMap[k]
			if !ok {
				info = &edgeOwnerInfo{a: a, b: b}
				edgeMap[k] = info
				edgeOrder = append(edgeOrder, k)
			}
			info.owners = append(info.owners, owner)
			info.provIDs = append(info.provIDs, p.ID)
		}
	}

	var dynNationalBorders []string
	for _, k := range edgeOrder {
		info := edgeMap[k]
		if len(info.owners) == 2 && info.owners[0] != info.owners[1] {
			dynNationalBorders = append(dynNationalBorders,
				fmt.Sprintf("M %.1f %.1f L %.1f %.1f", info.a.x, info.a.y, info.b.x, info.b.y))
		}
	}
	dynBorderD := strings.Join(dynNationalBorders, " ")

	// Realm shading swatch legend (2 columns x 4 rows in bottom-left sea)
	var realmSwatches []string
	for i, nid := range NationOrder {
		col := GetNationMapColor(nid)
		alive := isProvinceOwnerAlive(world, nid)
		fill := col.Fill
		if !alive {
			fill = "#8c857c"
		}
		colIdx := i / 4
		rowIdx := i % 4
		sx := 14 + colIdx*142
		sy := 24 + rowIdx*17
		label := nationShortName(nid)
		if world != nil && world.Nations[nid] != nil {
			n := world.Nations[nid]
			if !n.Alive {
				label = fmt.Sprintf("%s (X)", n.ShortName)
			} else {
				label = fmt.Sprintf("%s (%d)", n.ShortName, n.Provinces)
			}
		}
		realmSwatches = append(realmSwatches, fmt.Sprintf(
			`<rect x="%d" y="%d" width="12" height="10" rx="2" fill="%s" fill-opacity="0.84" stroke="%s" stroke-width="1.0" />`+
				`<text x="%d" y="%d" font-family="Georgia, serif" font-size="10.5" fill="#24150a">%s</text>`,
			sx, sy-8, fill, col.Stroke, sx+18, sy, html.EscapeString(label),
		))
	}

	type coordSpec struct {
		cx, cy, lx, ty, sy float64
		title, capName     string
	}
	coords := map[string]coordSpec{
		"thalassos":    {254, 334, 186, 286, 356, "League of Thalassos", "Kyme-on-the-Sound"},
		"veldria":      {462, 186, 488, 166, 207, "River Confederacy of Veldria", "Branford"},
		"orestia":      {556, 330, 556, 307, 351, "Republic of Orestia", "Orestium"},
		"kratos":       {466, 534, 468, 511, 555, "Iron Ephorate of Kratos", "Lakedor"},
		"ardasha":      {886, 338, 886, 315, 359, "Golden Satrapy of Ardasha", "Susa-Kalyr"},
		"qart_melqart": {264, 616, 250, 574, 642, "Suffetate of Qart-Melqart", "Qart-Hadasht"},
		"solyma":       {690, 536, 694, 513, 557, "Sun-Temples of Solyma", "Heliopolis-Solyma"},
	}

	biomeLayers := []string{
		softRegionBlob([]pt{{356, 174}, {442, 142}, {562, 134}, {656, 152}, {636, 212}, {528, 246}, {416, 252}, {354, 232}}, "#c2cca0", 0.48, 301),
		softRegionBlob([]pt{{372, 178}, {452, 152}, {558, 148}, {602, 186}, {518, 228}, {408, 232}}, "#b5c391", 0.42, 307),
		softRegionBlob([]pt{{575, 138}, {712, 128}, {788, 168}, {766, 218}, {668, 224}, {582, 184}}, "#d2b78e", 0.50, 313),
		softRegionBlob([]pt{{434, 286}, {546, 258}, {644, 288}, {666, 366}, {618, 418}, {496, 418}, {424, 366}}, "#cbd4a2", 0.48, 319),
		softRegionBlob([]pt{{486, 294}, {566, 278}, {622, 316}, {624, 382}, {542, 396}, {478, 354}}, "#c1cd96", 0.38, 325),
		softRegionBlob([]pt{{396, 482}, {474, 448}, {558, 460}, {564, 542}, {536, 604}, {446, 608}, {394, 578}}, "#cbb28e", 0.55, 331),
		softRegionBlob([]pt{{424, 494}, {484, 472}, {538, 486}, {538, 556}, {486, 586}, {426, 562}}, "#bfa37d", 0.45, 337),
		softRegionBlob([]pt{{722, 226}, {884, 178}, {1036, 248}, {1068, 396}, {1048, 502}, {944, 558}, {854, 556}, {756, 462}, {706, 356}}, "#e3c68c", 0.50, 343),
		softRegionBlob([]pt{{788, 258}, {926, 222}, {1026, 278}, {1052, 434}, {994, 522}, {892, 524}, {796, 432}}, "#dec082", 0.40, 349),
		softRegionBlob([]pt{{776, 268}, {878, 308}, {996, 326}, {1006, 358}, {886, 362}, {792, 316}}, "#c3cf9a", 0.52, 355),
		softRegionBlob([]pt{{578, 468}, {694, 432}, {792, 496}, {856, 578}, {776, 618}, {572, 602}}, "#ecd196", 0.52, 361),
		softRegionBlob([]pt{{656, 466}, {706, 472}, {732, 548}, {762, 632}, {706, 640}, {654, 632}, {662, 546}}, "#bccb94", 0.62, 367),
		softRegionBlob([]pt{{204, 298}, {248, 292}, {258, 352}, {228, 386}, {198, 348}}, "#cfb68e", 0.50, 373),
		softRegionBlob([]pt{{188, 612}, {256, 598}, {318, 608}, {304, 648}, {234, 656}, {184, 638}}, "#cfb68e", 0.48, 379),
	}

	riversSVG := `
    <g fill="none" stroke-linecap="round" stroke-linejoin="round">
      <path d="M 588 152 C 578 182, 562 204, 556 232 C 548 268, 564 298, 558 332
               C 552 368, 594 402, 628 438 C 660 472, 682 502, 692 538 C 698 564, 704 580, 706 592"
            stroke="#f4ead2" stroke-width="5.2" stroke-opacity="0.65" />
      <path d="M 588 152 C 578 182, 562 204, 556 232" stroke="#367599" stroke-width="1.8" />
      <path d="M 556 232 C 548 268, 564 298, 558 332 C 552 368, 594 402, 628 438" stroke="#317094" stroke-width="2.7" />
      <path d="M 628 438 C 660 472, 682 502, 692 538 C 698 564, 704 580, 706 592" stroke="#2c6b8f" stroke-width="3.4" />
      <path d="M 706 592 C 690 608, 674 624, 662 644" stroke="#2c6b8f" stroke-width="2.1" />
      <path d="M 706 592 C 702 608, 698 624, 694 640" stroke="#2c6b8f" stroke-width="2.4" />
      <path d="M 706 592 C 714 610, 720 628, 724 648" stroke="#2c6b8f" stroke-width="2.2" />
      <path d="M 706 592 C 724 608, 740 626, 754 644" stroke="#2c6b8f" stroke-width="1.8" />
      <path d="M 684 615 C 696 620, 708 620, 718 616" stroke="#367599" stroke-width="1.2" />
      <path d="M 678 514 L 652 524 M 686 528 L 654 542 M 694 526 L 726 518 M 696 544 L 732 540"
            stroke="#4585a6" stroke-width="1.05" stroke-dasharray="3,2" stroke-opacity="0.8" />
      <path d="M 492 166 C 508 192, 530 214, 556 232" stroke="#367599" stroke-width="1.7" />
      <path d="M 538 156 C 544 184, 550 206, 556 232" stroke="#367599" stroke-width="1.5" />
      <path d="M 642 268 C 612 286, 586 304, 560 318" stroke="#367599" stroke-width="1.4" />
      <path d="M 494 398 C 524 386, 552 376, 574 378" stroke="#367599" stroke-width="1.3" />
      <path d="M 738 446 C 708 462, 684 476, 668 486" stroke="#367599" stroke-width="1.25" />
      <path d="M 404 214 C 426 202, 446 196, 458 180 C 462 168, 461 160, 460 152" stroke="#347296" stroke-width="2.1" />
      <path d="M 432 224 C 442 208, 450 196, 456 184" stroke="#367599" stroke-width="1.2" />
      <path d="M 756 226 C 792 266, 836 310, 886 336 C 932 352, 974 348, 1012 344" stroke="#317094" stroke-width="2.4" />
      <path d="M 852 228 C 866 266, 876 300, 886 336" stroke="#367599" stroke-width="1.4" />
      <path d="M 942 426 C 958 394, 974 368, 988 347" stroke="#367599" stroke-width="1.3" />
      <path d="M 476 492 C 470 516, 462 544, 454 574 C 448 592, 445 602, 444 612" stroke="#367599" stroke-width="1.7" />
    </g>`

	borderPolylines := [][]pt{
		{{352, 260}, {398, 256}, {446, 262}, {492, 252}, {534, 254}},
		{{534, 254}, {594, 240}, {654, 224}, {712, 204}, {762, 188}, {804, 174}},
		{{534, 254}, {596, 276}, {652, 304}, {682, 356}, {696, 412}},
		{{424, 444}, {460, 441}, {498, 438}, {534, 444}, {568, 452}},
		{{568, 452}, {612, 442}, {654, 428}, {696, 412}},
		{{568, 452}, {572, 496}, {564, 540}, {555, 578}, {548, 612}},
		{{696, 412}, {748, 450}, {798, 496}, {844, 546}, {882, 594}},
	}
	borderPaths := make([]string, 0, len(borderPolylines))
	for idx, bctrl := range borderPolylines {
		bpts := subdividePolyline(bctrl, 2, 0.09, 4.5, 211+idx*13, false)
		borderPaths = append(borderPaths, pointsToSmoothPath(bpts, false, 0.18))
	}
	allBordersD := strings.Join(borderPaths, " ")

	maritimeBordersSVG := `
    <g fill="none" stroke="#4a6a79" stroke-width="1.45" stroke-dasharray="4,4" stroke-opacity="0.72">
      <path d="M 294 242 C 310 278, 298 318, 304 352 C 308 378, 294 406, 276 426" />
      <path d="M 332 562 C 358 574, 378 594, 400 624" />
    </g>`

	roadsSVG := `
    <g fill="none" stroke="#7a4b2a" stroke-width="1.45" stroke-dasharray="4.5,3" stroke-linecap="round" stroke-opacity="0.72">
      <path d="M 886 338 C 805 342, 725 338, 650 332 C 605 328, 580 330, 556 330 C 480 336, 405 344, 326 326" />
      <path d="M 556 330 C 544 282, 512 228, 462 186" />
      <path d="M 462 186 C 555 188, 650 200, 756 246 C 810 274, 852 308, 886 338" stroke-opacity="0.52" />
      <path d="M 556 330 C 546 376, 534 410, 522 442 C 504 478, 484 506, 466 534" />
      <path d="M 522 442 C 578 474, 636 508, 690 536 C 768 512, 834 432, 886 338" stroke-opacity="0.56" />
    </g>`

	type mtn struct{ x, y, w, h float64 }
	mountainsSpec := []mtn{
		{572, 152, 30, 21}, {598, 148, 36, 26}, {626, 154, 32, 22}, {658, 150, 28, 19},
		{694, 154, 34, 24}, {724, 162, 38, 27}, {754, 172, 32, 22}, {676, 176, 28, 18}, {710, 184, 30, 20},
		{378, 242, 26, 17}, {398, 256, 28, 19}, {372, 294, 25, 16},
		{158, 234, 22, 14}, {224, 302, 24, 15}, {226, 376, 26, 17},
		{440, 464, 30, 21}, {466, 456, 38, 27}, {494, 452, 35, 25}, {552, 454, 35, 25}, {578, 464, 33, 23},
		{414, 496, 30, 21}, {420, 532, 32, 22}, {560, 496, 34, 24}, {566, 530, 35, 25},
		{552, 564, 32, 22}, {536, 592, 28, 19}, {414, 578, 30, 21}, {494, 600, 28, 19},
		{618, 468, 28, 18}, {718, 434, 30, 20}, {744, 452, 26, 17},
		{194, 624, 28, 18}, {220, 644, 26, 16},
	}
	slices.SortStableFunc(mountainsSpec, func(a, b mtn) int { return cmp.Compare(a.y, b.y) })
	mtnParts := make([]string, len(mountainsSpec))
	for i, m := range mountainsSpec {
		mtnParts[i] = mountainSVG(m.x, m.y, m.w, m.h, i)
	}
	mountainsSVG := strings.Join(mtnParts, "\n    ")

	hillsSpec := []mtn{
		{544, 156, 18, 9}, {644, 172, 20, 10}, {740, 198, 22, 11}, {774, 194, 20, 10},
		{798, 208, 18, 9}, {654, 252, 20, 9}, {676, 274, 18, 8}, {416, 322, 20, 9},
		{444, 364, 20, 9}, {476, 382, 18, 8}, {602, 488, 20, 9}, {626, 504, 18, 8},
		{746, 476, 20, 9}, {772, 494, 18, 8}, {938, 208, 22, 9}, {974, 226, 20, 8},
		{1018, 252, 18, 8}, {998, 496, 20, 8}, {246, 652, 18, 8}, {302, 636, 18, 8},
	}
	hillParts := make([]string, len(hillsSpec))
	for i, h := range hillsSpec {
		hillParts[i] = hillSVG(h.x, h.y, h.w, h.h)
	}
	hillsSVG := strings.Join(hillParts, "\n    ")

	type treeSpec struct{ x, y, s float64 }
	forestCoords := []treeSpec{
		{372, 168, 1.0}, {392, 154, 1.05}, {414, 164, 0.98}, {432, 152, 0.92},
		{382, 190, 1.0}, {406, 186, 0.95}, {366, 212, 0.92}, {424, 232, 0.95},
		{504, 142, 1.02}, {524, 134, 1.0}, {514, 158, 0.95}, {552, 168, 0.92},
		{578, 184, 0.98}, {602, 178, 0.95}, {624, 194, 0.92}, {484, 218, 0.92},
		{388, 282, 0.9}, {414, 292, 0.86}, {446, 284, 0.85}, {618, 314, 0.85},
		{828, 212, 0.86}, {848, 226, 0.82},
		{202, 326, 0.82}, {298, 620, 0.82}, {222, 600, 0.82},
	}
	forestParts := make([]string, len(forestCoords))
	for i, f := range forestCoords {
		forestParts[i] = treeClusterSVG(f.x, f.y, f.s)
	}
	forestsSVG := strings.Join(forestParts, "\n    ")

	var tufts []string
	for _, g := range []pt{
		{812, 274}, {862, 266}, {942, 278}, {996, 292}, {1036, 404},
		{974, 418}, {916, 444}, {992, 466}, {1046, 462}, {938, 514},
		{886, 528}, {972, 534}, {788, 378}, {836, 404},
	} {
		tufts = append(tufts, fmt.Sprintf(
			`<path d="M %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f" stroke="#7e6a45" stroke-width="0.95" stroke-opacity="0.58" />`,
			g.x-4, g.y, g.x-6, g.y-5, g.x, g.y, g.x, g.y-6, g.x+4, g.y, g.x+6, g.y-5,
		))
	}
	for _, m := range []pt{{676, 628}, {708, 624}, {738, 628}, {688, 604}, {722, 606}} {
		tufts = append(tufts, fmt.Sprintf(
			`<path d="M %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f" stroke="#446b46" stroke-width="1.0" stroke-opacity="0.75" />`,
			m.x-5, m.y, m.x+5, m.y, m.x-2, m.y, m.x-3, m.y-6, m.x+1, m.y, m.x+2, m.y-7,
		))
	}
	tuftsSVG := strings.Join(tufts, "\n    ")

	var tradeLines, allianceLines, warLines []string
	if world != nil {
		for _, pair := range world.TradePacts {
			a, b := pair[0], pair[1]
			ca, okA := coords[a]
			cb, okB := coords[b]
			if okA && okB {
				dStr, _, _ := curvedRoutePath(a, b, ca.cx, ca.cy, cb.cx, cb.cy, -8.0)
				tradeLines = append(tradeLines, fmt.Sprintf(
					`<path d="%s" fill="none" stroke="#f7ebd2" stroke-width="4.6" stroke-opacity="0.80" />`+
						`<path d="%s" fill="none" stroke="#1d5e96" stroke-width="2.15" stroke-dasharray="3,4.5" stroke-linecap="round" stroke-opacity="0.95" />`, dStr, dStr,
				))
			}
		}
		for _, pair := range world.Alliances {
			a, b := pair[0], pair[1]
			ca, okA := coords[a]
			cb, okB := coords[b]
			if okA && okB {
				dStr, _, _ := curvedRoutePath(a, b, ca.cx, ca.cy, cb.cx, cb.cy, 10.0)
				allianceLines = append(allianceLines, fmt.Sprintf(
					// A pale line underneath keeps the coloured one legible over any realm's shading.
					`<path d="%s" fill="none" stroke="#f7ebd2" stroke-width="5.0" stroke-opacity="0.85" />`+
						`<path d="%s" fill="none" stroke="#236b48" stroke-width="2.3" stroke-dasharray="8,4" stroke-linecap="round" stroke-opacity="0.95" />`, dStr, dStr,
				))
			}
		}
		activeCampPairs := make(map[NationPair]bool, len(world.Campaigns))
		for _, c := range world.Campaigns {
			activeCampPairs[MakePair(c.AttackerID, c.DefenderID)] = true
		}
		for _, pair := range world.Wars {
			a, b := pair[0], pair[1]
			ca, okA := coords[a]
			cb, okB := coords[b]
			if okA && okB {
				dStr, bmx, bmy := curvedRoutePath(a, b, ca.cx, ca.cy, cb.cx, cb.cy, 0.0)
				warLines = append(warLines, fmt.Sprintf(
					`<path d="%s" fill="none" stroke="#f7ebd2" stroke-width="6.0" stroke-opacity="0.90" />`+
						`<path d="%s" fill="none" stroke="#a61c19" stroke-width="3.1" stroke-dasharray="9,5" stroke-linecap="round" stroke-opacity="1" />`,
					dStr, dStr,
				))
				if activeCampPairs[MakePair(a, b)] {
					warLines = append(warLines, fmt.Sprintf(
						`<g transform="translate(%.1f,%.1f)"><circle cx="0" cy="0" r="8.5" fill="#f7ecd4" stroke="#9e1b18" stroke-width="1.6" />`+
							`<path d="M -4.5 -4.5 L 4.5 4.5 M 4.5 -4.5 L -4.5 4.5" stroke="#9e1b18" stroke-width="1.8" stroke-linecap="round" /></g>`,
						bmx, bmy,
					))
				}
			}
		}
	}

	featureLabels := []string{
		haloText(158, 156, "M Y R T O A N", haloTextOpts{size: 14.5, fill: "#1e4355", halo: "#b3ced9", haloWidth: 4.0, style: "italic", haloOpacity: 0.72}),
		haloText(158, 178, "O C E A N", haloTextOpts{size: 14.5, fill: "#1e4355", halo: "#b3ced9", haloWidth: 4.0, style: "italic", haloOpacity: 0.72}),
		haloText(304, 462, "G U L F   O F", haloTextOpts{size: 13.0, fill: "#1e4355", halo: "#bfd8e1", haloWidth: 4.0, style: "italic", haloOpacity: 0.75}),
		haloText(304, 481, "S A R O N", haloTextOpts{size: 13.0, fill: "#1e4355", halo: "#bfd8e1", haloWidth: 4.0, style: "italic", haloOpacity: 0.75}),
		haloText(575, 744, "S O U T H E R N   S E A", haloTextOpts{size: 14.5, fill: "#1e4355", halo: "#aecad5", haloWidth: 4.0, style: "italic", haloOpacity: 0.72}),
		haloText(154, 263, "Ostrakon Isle", haloTextOpts{size: 10.5, fill: "#264452", halo: "#cbe0e7", haloWidth: 3.5, style: "italic"}),
		haloText(220, 436, "Cape Lykos", haloTextOpts{size: 10.2, fill: "#264452", halo: "#cbe0e7", haloWidth: 3.5, style: "italic"}),
		haloText(312, 238, "Sound of Kyme", haloTextOpts{size: 9.8, fill: "#264452", halo: "#cbe0e7", haloWidth: 3.2, style: "italic"}),
		haloText(378, 682, "Barrier Isles", haloTextOpts{size: 10.2, fill: "#264452", halo: "#cbe0e7", haloWidth: 3.5, style: "italic"}),
		haloText(712, 676, "Halyx Delta", haloTextOpts{size: 10.5, fill: "#264452", halo: "#cbe0e7", haloWidth: 3.5, style: "italic"}),
		haloText(596, 130, "Northern Timberlands", haloTextOpts{size: 10.5, fill: "#3d2f1d", halo: "#efe2c4", haloWidth: 3.8, style: "italic"}),
		haloText(742, 214, "Copper Hills", haloTextOpts{size: 10.5, fill: "#4a3520", halo: "#efe2c4", haloWidth: 3.8, style: "italic"}),
		haloText(520, 236, "Twin Rivers", haloTextOpts{size: 10.0, fill: "#285670", halo: "#efe2c4", haloWidth: 3.6, style: "italic"}),
		haloText(588, 396, "Great River Halyx", haloTextOpts{size: 10.5, fill: "#24516b", halo: "#efe2c4", haloWidth: 3.8, style: "italic"}),
		haloText(522, 433, "Iron Pass", haloTextOpts{size: 10.4, fill: "#4a2a16", halo: "#f5e9ce", haloWidth: 4.0, weight: "bold", style: "italic"}),
		haloText(480, 582, "Highland Basin", haloTextOpts{size: 10.0, fill: "#4a3520", halo: "#e8d6b3", haloWidth: 3.5, style: "italic"}),
		haloText(756, 588, "Oasis Terraces", haloTextOpts{size: 10.2, fill: "#45351f", halo: "#efe2c4", haloWidth: 3.6, style: "italic"}),
		haloText(828, 258, "Eastern Plains", haloTextOpts{size: 11.0, fill: "#4a3520", halo: "#efe2c4", haloWidth: 3.8, style: "italic"}),
		haloText(756, 331, "Royal Road", haloTextOpts{size: 9.8, fill: "#5c3920", halo: "#efe2c4", haloWidth: 3.5, style: "italic"}),
		haloText(966, 488, "Steppe Marches", haloTextOpts{size: 11.0, fill: "#4a3520", halo: "#efe2c4", haloWidth: 3.8, style: "italic"}),
	}

	var nationMarkers []string
	for _, nid := range NationOrder {
		c := coords[nid]
		isPlayer := world != nil && world.PlayerID == nid
		isAlive := true
		if world != nil && world.Nations[nid] != nil {
			isAlive = world.Nations[nid].Alive
		}

		dotFill, titleColor, subColor := "#6e3219", "#170c04", "#362211"
		if !isAlive {
			dotFill, titleColor, subColor = "#7f7a72", "#5e5850", "#6b645b"
		} else if isPlayer {
			dotFill, titleColor, subColor = "#c58f0a", "#170c04", "#3a210e"
		}

		playerRing := ""
		if isPlayer && isAlive {
			playerRing = fmt.Sprintf(`<circle cx="%g" cy="%g" r="13.5" fill="#f9eed6" fill-opacity="0.50" stroke="#991b1b" stroke-width="2.4" />`, c.cx, c.cy)
		}

		sub := c.capName
		if world != nil && world.Nations[nid] != nil {
			n := world.Nations[nid]
			if !n.Alive {
				sub = fmt.Sprintf("%s (Collapsed)", c.capName)
			} else {
				sub = fmt.Sprintf("%s (%d prov, %.0fk)", c.capName, n.Provinces, n.TotalPopulation())
			}
		}

		var starEmblem string
		if isPlayer && isAlive {
			starEmblem = fmt.Sprintf(
				`<polygon points="%g,%g %g,%g %g,%g %g,%g %g,%g %g,%g %g,%g %g,%g %g,%g %g,%g" fill="%s" stroke="#5a3204" stroke-width="0.6" />`,
				c.cx, c.cy-5.5, c.cx+1.4, c.cy-1.8, c.cx+5.2, c.cy-1.8,
				c.cx+2.1, c.cy+0.6, c.cx+3.3, c.cy+4.4, c.cx, c.cy+2.1,
				c.cx-3.3, c.cy+4.4, c.cx-2.1, c.cy+0.6, c.cx-5.2, c.cy-1.8, c.cx-1.4, c.cy-1.8,
				dotFill,
			)
		} else {
			starEmblem = fmt.Sprintf(`<circle cx="%g" cy="%g" r="4.6" fill="%s" />`, c.cx, c.cy, dotFill)
		}

		nationMarkers = append(nationMarkers, fmt.Sprintf(`
            <g>
              %s
              <circle cx="%g" cy="%g" r="8.2" fill="#f7edd6" stroke="#382211" stroke-width="1.65" />
              %s
              %s
              %s
            </g>`,
			playerRing, c.cx, c.cy, starEmblem,
			haloText(c.lx, c.ty, c.title, haloTextOpts{size: 14.5, fill: titleColor, halo: "#f8f0dc", haloWidth: 5.4, outerHalo: "#ead8b1", outerWidth: 9.5, weight: "bold"}),
			haloText(c.lx, c.sy, sub, haloTextOpts{size: 11.5, fill: subColor, halo: "#f8f0dc", haloWidth: 4.6, outerHalo: "#ead8b1", outerWidth: 8.0, weight: "bold", style: "italic"}),
		))
	}

	rawYearLabel := "Classical Era Reference Map"
	if world != nil {
		rawYearLabel = fmt.Sprintf("Year %d — Climate: %s", world.Year, world.ClimatePhase)
	}
	yearLabel := html.EscapeString(rawYearLabel)

	var rhumbLines []string
	for deg := 0; deg < 360; deg += 22 {
		rad := float64(deg) * math.Pi / 180.0
		rx2 := 165.0 + math.Cos(rad)*1250.0
		ry2 := 435.0 + math.Sin(rad)*1250.0
		rhumbLines = append(rhumbLines, fmt.Sprintf(`<line x1="165" y1="435" x2="%.1f" y2="%.1f" />`, rx2, ry2))
	}

	var frameTicks []string
	for ix, x0 := 0, 20; x0 < 1160; ix, x0 = ix+1, x0+60 {
		wTick := min(60, 1180-x0)
		fillC := "#f4e7cb"
		if ix%2 == 0 {
			fillC = "#5a4027"
		}
		frameTicks = append(frameTicks, fmt.Sprintf(`<rect x="%d" y="14" width="%d" height="6" fill="%s" />`, x0, wTick, fillC))
		frameTicks = append(frameTicks, fmt.Sprintf(`<rect x="%d" y="800" width="%d" height="6" fill="%s" />`, x0, wTick, fillC))
	}
	for iy, y0 := 0, 20; y0 < 780; iy, y0 = iy+1, y0+60 {
		hTick := min(60, 800-y0)
		fillC := "#f4e7cb"
		if iy%2 == 0 {
			fillC = "#5a4027"
		}
		frameTicks = append(frameTicks, fmt.Sprintf(`<rect x="14" y="%d" width="6" height="%d" fill="%s" />`, y0, hTick, fillC))
		frameTicks = append(frameTicks, fmt.Sprintf(`<rect x="1180" y="%d" width="6" height="%d" fill="%s" />`, y0, hTick, fillC))
	}

	compassN := haloText(0, -43, "N", haloTextOpts{size: 12.5, fill: "#211308", halo: "#b3ced9", haloWidth: 3.5, weight: "bold"})

	svg := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1200 820" width="1200" height="820">
  <defs>
    <clipPath id="kalyria-land-clip">
      <path d="%s" />
    </clipPath>
  </defs>
  <rect width="1200" height="820" fill="#9bbbc8" />
  <ellipse cx="140" cy="380" rx="260" ry="340" fill="#89acba" fill-opacity="0.45" />
  <ellipse cx="620" cy="780" rx="520" ry="150" fill="#89acba" fill-opacity="0.42" />
  <ellipse cx="325" cy="465" rx="145" ry="125" fill="#b4d0da" fill-opacity="0.45" />

  <g stroke="#6c909f" stroke-width="0.6" stroke-opacity="0.38">
    <line x1="20" y1="205" x2="1180" y2="205" />
    <line x1="20" y1="410" x2="1180" y2="410" />
    <line x1="20" y1="615" x2="1180" y2="615" />
    <line x1="300" y1="20" x2="300" y2="800" />
    <line x1="600" y1="20" x2="600" y2="800" />
    <line x1="900" y1="20" x2="900" y2="800" />
  </g>
  <g stroke="#698d9c" stroke-width="0.45" stroke-opacity="0.24">
    %s
  </g>

  <g fill="none" stroke-linejoin="round" stroke-linecap="round">
    <path d="%s" stroke="#b4d0da" stroke-width="38" stroke-opacity="0.50" />
    <path d="%s" stroke="#618594" stroke-width="19" stroke-opacity="0.26" />
    <path d="%s" stroke="#c4dce4" stroke-width="16.8" stroke-opacity="0.92" />
    <path d="%s" stroke="#517685" stroke-width="9.5" stroke-opacity="0.36" />
    <path d="%s" stroke="#d9eaef" stroke-width="7.4" stroke-opacity="0.95" />
  </g>

  <path d="%s" fill="#ede0bf" />

  <g clip-path="url(#kalyria-land-clip)">
    %s
  </g>

  <g id="kalyria-provinces" clip-path="url(#kalyria-land-clip)">
    %s
  </g>

  %s

  <path d="%s" fill="none" stroke="#3f2917" stroke-width="2.35" stroke-linejoin="round" />

  <g clip-path="url(#kalyria-land-clip)" pointer-events="none">
    <path d="%s" fill="none" stroke="#b56c49" stroke-width="7.0" stroke-linecap="round" stroke-linejoin="round" stroke-opacity="0.24" />
    <path d="%s" fill="none" stroke="#4e1d11" stroke-width="2.35" stroke-dasharray="8,3.5,2,3.5" stroke-linecap="round" stroke-linejoin="round" stroke-opacity="0.92" />
  </g>
  %s

  %s

  <g pointer-events="none">
    %s
    %s
    %s
    %s
  </g>

  <g pointer-events="none">
    %s
    %s
    %s
  </g>

  <g pointer-events="none">
    %s
  </g>

  <g pointer-events="none">
    %s
  </g>

  <g transform="translate(34, 32)">
    <rect x="3" y="4" width="320" height="68" rx="5" fill="#3a2818" fill-opacity="0.24" />
    <rect x="0" y="0" width="320" height="68" rx="5" fill="#f7edd6" stroke="#5a3e24" stroke-width="2.2" />
    <rect x="5" y="5" width="310" height="58" rx="3" fill="none" stroke="#9e7f56" stroke-width="0.9" />
    <text x="160" y="29" text-anchor="middle" font-family="Georgia, 'Times New Roman', serif" font-size="16.5" font-weight="bold" fill="#211308">THE CONTINENT OF KALYRIA</text>
    <text x="160" y="50" text-anchor="middle" font-family="Georgia, 'Times New Roman', serif" font-size="12.2" font-style="italic" fill="#543a21">%s</text>
  </g>

  <g transform="translate(838, 32)">
    <rect x="3" y="4" width="328" height="84" rx="5" fill="#3a2818" fill-opacity="0.22" />
    <rect x="0" y="0" width="328" height="84" rx="5" fill="#f7edd6" stroke="#5a3e24" stroke-width="2.0" />
    <rect x="4.5" y="4.5" width="319" height="75" rx="3" fill="none" stroke="#9e7f56" stroke-width="0.8" />
    <line x1="16" y1="22" x2="52" y2="22" stroke="#b56c49" stroke-width="5.5" stroke-opacity="0.3" />
    <line x1="16" y1="22" x2="52" y2="22" stroke="#5c2214" stroke-width="2.1" stroke-dasharray="7,3,2,3" />
    <text x="60" y="26" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Realm Border</text>
    <line x1="16" y1="44" x2="52" y2="44" stroke="#1d5e96" stroke-width="2.1" stroke-dasharray="3,4" />
    <text x="60" y="48" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Trade Pact</text>
    <line x1="16" y1="66" x2="52" y2="66" stroke="#236b48" stroke-width="2.2" stroke-dasharray="7,4" />
    <text x="60" y="70" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Alliance</text>
    <line x1="172" y1="22" x2="208" y2="22" stroke="#a61c19" stroke-width="3.0" stroke-dasharray="8,4" />
    <text x="216" y="26" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Active War</text>
    <line x1="172" y1="44" x2="208" y2="44" stroke="#7a4b2a" stroke-width="1.5" stroke-dasharray="4,2.5" />
    <text x="216" y="48" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Ancient Road</text>
    <circle cx="190" cy="66" r="8.5" fill="none" stroke="#991b1b" stroke-width="1.8" />
    <circle cx="190" cy="66" r="5.5" fill="#f7edd6" stroke="#382211" stroke-width="1.2" />
    <polygon points="190,62.0 191.0,64.7 193.8,64.7 191.5,66.4 192.4,69.1 190,67.5 187.6,69.1 188.5,66.4 186.2,64.7 189.0,64.7" fill="#c58f0a" stroke="#5a3204" stroke-width="0.4" />
    <text x="216" y="70" font-family="Georgia, serif" font-size="11.2" fill="#24150a">Your Capital</text>
  </g>

  <g transform="translate(34, 694)">
    <rect x="3" y="4" width="296" height="92" rx="5" fill="#3a2818" fill-opacity="0.22" />
    <rect x="0" y="0" width="296" height="92" rx="5" fill="#f7edd6" stroke="#5a3e24" stroke-width="1.8" />
    <rect x="4" y="4" width="288" height="84" rx="3" fill="none" stroke="#9e7f56" stroke-width="0.7" />
    <text x="14" y="13" font-family="Georgia, serif" font-size="9.2" font-weight="bold" fill="#543a21">PROVINCE CONTROL</text>
    %s
  </g>

  <g transform="translate(1098, 718)">
    <circle cx="0" cy="0" r="38" fill="#f7edd6" fill-opacity="0.92" stroke="#5a3e24" stroke-width="1.6" />
    <circle cx="0" cy="0" r="33" fill="none" stroke="#8f724d" stroke-width="0.8" />
    <polygon points="0,0 18,-18 6,-2" fill="#8f724d" />
    <polygon points="0,0 18,-18 2,-6" fill="#d9c39a" />
    <polygon points="0,0 18,18 6,2" fill="#8f724d" />
    <polygon points="0,0 18,18 2,6" fill="#d9c39a" />
    <polygon points="0,0 -18,18 -6,2" fill="#8f724d" />
    <polygon points="0,0 -18,18 -2,6" fill="#d9c39a" />
    <polygon points="0,0 -18,-18 -6,-2" fill="#8f724d" />
    <polygon points="0,0 -18,-18 -2,-6" fill="#d9c39a" />
    <polygon points="0,-31 6,-6 0,0" fill="#4a311b" />
    <polygon points="0,-31 -6,-6 0,0" fill="#b8986c" />
    <polygon points="0,31 6,6 0,0" fill="#b8986c" />
    <polygon points="0,31 -6,6 0,0" fill="#5e4126" />
    <polygon points="31,0 6,6 0,0" fill="#5e4126" />
    <polygon points="31,0 6,-6 0,0" fill="#b8986c" />
    <polygon points="-31,0 -6,6 0,0" fill="#b8986c" />
    <polygon points="-31,0 -6,-6 0,0" fill="#5e4126" />
    <circle cx="0" cy="0" r="3.5" fill="#f7edd6" stroke="#4a311b" stroke-width="1.2" />
    %s
  </g>

  <g transform="translate(918, 756)">
    <rect x="-10" y="-16" width="136" height="32" rx="4" fill="#f7edd6" fill-opacity="0.86" stroke="#6e5134" stroke-width="1.1" />
    <rect x="0" y="0" width="28" height="4.5" fill="#4a311b" stroke="#4a311b" stroke-width="0.6" />
    <rect x="28" y="0" width="28" height="4.5" fill="#f7edd6" stroke="#4a311b" stroke-width="0.6" />
    <rect x="56" y="0" width="28" height="4.5" fill="#4a311b" stroke="#4a311b" stroke-width="0.6" />
    <rect x="84" y="0" width="28" height="4.5" fill="#f7edd6" stroke="#4a311b" stroke-width="0.6" />
    <text x="0" y="-4" text-anchor="middle" font-family="Georgia, serif" font-size="8.8" fill="#2c1d10">0</text>
    <text x="56" y="-4" text-anchor="middle" font-family="Georgia, serif" font-size="8.8" fill="#2c1d10">100</text>
    <text x="112" y="-4" text-anchor="middle" font-family="Georgia, serif" font-size="8.8" fill="#2c1d10">200</text>
    <text x="56" y="13" text-anchor="middle" font-family="Georgia, serif" font-size="8.8" font-style="italic" fill="#4a3320">Leagues</text>
  </g>

  <g pointer-events="none">
    %s
    <rect x="14" y="14" width="1172" height="792" fill="none" stroke="#422c19" stroke-width="2.2" />
    <rect x="20" y="20" width="1160" height="780" fill="none" stroke="#5a3e24" stroke-width="1.2" />
  </g>
</svg>
`,
		allLandD,
		strings.Join(rhumbLines, ""),
		allLandD, allLandD, allLandD, allLandD, allLandD, allLandD,
		strings.Join(biomeLayers, ""),
		strings.Join(provincePolys, "\n    "),
		riversSVG,
		allLandD,
		dynBorderD, dynBorderD,
		maritimeBordersSVG,
		roadsSVG,
		hillsSVG, mountainsSVG, forestsSVG, tuftsSVG,
		strings.Join(tradeLines, ""), strings.Join(allianceLines, ""), strings.Join(warLines, ""),
		strings.Join(featureLabels, ""),
		strings.Join(nationMarkers, ""),
		yearLabel,
		strings.Join(realmSwatches, "\n    "),
		compassN,
		strings.Join(frameTicks, ""),
	)
	_ = allBordersD
	return svg
}
