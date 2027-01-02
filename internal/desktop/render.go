package desktop

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"kalyria/internal/art"
	"kalyria/internal/game"
)

var (
	reDefsBlock  = regexp.MustCompile(`(?s)<defs>.*?</defs>`)
	rePatternURL = regexp.MustCompile(`fill="url\(#([^)]+)\)"`)
)

// RenderArt rasterizes any procedural Kalyria art.Picture (city, battle, muster, scene of office)
// into a crisp RGBA bitmap at (width, height), preserving aspect ratio on a warm stone backing.
func RenderArt(pic art.Picture, width, height int) (*image.RGBA, error) {
	if pic == nil || width <= 0 || height <= 0 {
		return image.NewRGBA(image.Rect(0, 0, max(1, width), max(1, height))), nil
	}
	return RenderSVG(pic.SVG(), width, height)
}

// RenderSVG rasterizes a Kalyria SVG string into an RGBA image of size (width, height).
func RenderSVG(svg string, width, height int) (*image.RGBA, error) {
	if width <= 0 {
		width = 480
	}
	if height <= 0 {
		height = 180
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	stoneBG := color.RGBA{0xF0, 0xE7, 0xD4, 0xFF}
	draw.Draw(dst, dst.Bounds(), &image.Uniform{stoneBG}, image.Point{}, draw.Src)

	if strings.TrimSpace(svg) == "" {
		drawRectBorder(dst, color.RGBA{0x8A, 0x73, 0x52, 0xFF})
		return dst, nil
	}

	// oksvg supports <linearGradient> but not SVG <pattern>; replace pattern fills cleanly.
	clean := cleanSVGForOKSVG(svg)
	icon, err := oksvg.ReadIconStream(strings.NewReader(clean))
	if err != nil {
		drawRectBorder(dst, color.RGBA{0x8A, 0x73, 0x52, 0xFF})
		return dst, err
	}

	vw := icon.ViewBox.W
	vh := icon.ViewBox.H
	if vw <= 0 || vh <= 0 {
		vw, vh = float64(width), float64(height)
	}
	pad := 2.0
	availW := math.Max(1.0, float64(width)-pad*2)
	availH := math.Max(1.0, float64(height)-pad*2)
	scale := math.Min(availW/vw, availH/vh)
	tw := vw * scale
	th := vh * scale
	ox := (float64(width) - tw) / 2.0
	oy := (float64(height) - th) / 2.0

	icon.SetTarget(ox, oy, tw, th)
	scanner := rasterx.NewScannerGV(width, height, dst, dst.Bounds())
	dasher := rasterx.NewDasher(width, height, scanner)
	icon.Draw(dasher, 1.0)
	drawRectBorder(dst, color.RGBA{0x7A, 0x62, 0x42, 0xFF})
	return dst, nil
}

func cleanSVGForOKSVG(svg string) string {
	// Keep linearGradient defs, but remove pattern defs and replace url(#pat) with warm ground tints.
	if !strings.Contains(svg, "<pattern") {
		return svg
	}
	out := reDefsBlock.ReplaceAllStringFunc(svg, func(blk string) string {
		if strings.Contains(blk, "<pattern") && !strings.Contains(blk, "<linearGradient") {
			return ""
		}
		return blk
	})
	out = rePatternURL.ReplaceAllStringFunc(out, func(m string) string {
		sub := rePatternURL.FindStringSubmatch(m)
		if len(sub) < 2 {
			return `fill="#e7dac0"`
		}
		id := sub[1]
		if strings.Contains(svg, `id="`+id+`"`) && strings.Contains(svg, "<linearGradient") && !strings.Contains(svg, `<pattern id="`+id+`"`) {
			return m
		}
		switch {
		case strings.Contains(id, "brick"):
			return `fill="#1b4372"`
		case strings.Contains(id, "mosaic"):
			return `fill="#e5d7bd"`
		default:
			return `fill="#e7dac0"`
		}
	})
	return out
}

// MapHitRegion maps a rendered province polygon in screen pixel coordinates back to its realm.
type MapHitRegion struct {
	ProvinceID   string
	ProvinceName string
	ProvinceKind string
	OwnerID      string
	OwnerName    string
	Points       []image.Point
}

// HitTest returns the province/owner under pixel (x, y) in a rendered map image.
func HitTestMap(regions []MapHitRegion, x, y int) (MapHitRegion, bool) {
	for _, r := range regions {
		if pointInPoly(x, y, r.Points) {
			return r, true
		}
	}
	return MapHitRegion{}, false
}

// RenderMap draws Kalyria's interactive province map directly from game.ProvinceSpecs into an RGBA
// image of size (width, height), returning both the bitmap and pixel-space hit-test regions.
func RenderMap(w *game.WorldState, width, height int) (*image.RGBA, []MapHitRegion) {
	if width <= 0 {
		width = 420
	}
	if height <= 0 {
		height = 300
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))

	// Sea backdrop (classic Aegean cartographic blue-grey)
	seaTop := color.RGBA{0xB7, 0xCF, 0xDA, 0xFF}
	seaBot := color.RGBA{0x9E, 0xBD, 0xCC, 0xFF}
	for y := range height {
		t := float64(y) / float64(max(1, height-1))
		c := lerpRGBA(seaTop, seaBot, t)
		for x := range width {
			dst.SetRGBA(x, y, c)
		}
	}
	// Subtle vintage map grid lines over the sea
	gridCol := color.RGBA{0x93, 0xB0, 0xBF, 0xFF}
	for gx := width / 6; gx < width; gx += width / 6 {
		for y := 0; y < height; y += 3 {
			dst.SetRGBA(gx, y, gridCol)
		}
	}
	for gy := height / 5; gy < height; gy += height / 5 {
		for x := 0; x < width; x += 3 {
			dst.SetRGBA(x, gy, gridCol)
		}
	}

	// Map world coordinates: Kalyria provinces span roughly x=[145..1075], y=[110..695] inside 1200x800.
	const (
		minX, maxX = 135.0, 1085.0
		minY, maxY = 105.0, 695.0
	)
	pad := 10.0
	scale := math.Min((float64(width)-pad*2)/(maxX-minX), (float64(height)-pad*2)/(maxY-minY))
	ox := (float64(width)-(maxX-minX)*scale)/2.0 - minX*scale
	oy := (float64(height)-(maxY-minY)*scale)/2.0 - minY*scale
	toPx := func(x, y float64) (float64, float64) {
		return ox + x*scale, oy + y*scale
	}

	scanner := rasterx.NewScannerGV(width, height, dst, dst.Bounds())
	dasher := rasterx.NewDasher(width, height, scanner)
	filler := rasterx.NewFiller(width, height, scanner)

	parchment := color.RGBA{0xF0, 0xE3, 0xC6, 0xFF}
	regions := make([]MapHitRegion, 0, len(game.KalyriaProvinces))

	// Track centroid of each nation's capital (or owned provinces) for labels & campaign arrows.
	capPos := map[string]image.Point{}
	realmCentroids := map[string][2]float64{}
	realmCounts := map[string]int{}

	// 1. Fill all 31 province polygons
	for _, spec := range game.KalyriaProvinces {
		poly := spec.ProvincePolygon()
		if len(poly) < 3 {
			continue
		}
		owner := spec.InitialOwner
		if w != nil {
			if cur, ok := w.ProvinceOwners[spec.ID]; ok && cur != "" {
				owner = cur
			}
		}
		ownerName := owner
		alive := true
		if w != nil && w.Nations[owner] != nil {
			ownerName = w.Nations[owner].ShortName
			alive = w.Nations[owner].Alive
		} else {
			ownerName = shortRealmFallback(owner)
		}

		colSpec := game.GetNationMapColor(owner)
		fillCol := parseHexColor(colSpec.Fill, color.RGBA{0x8C, 0x83, 0x77, 0xFF})
		if !alive {
			fillCol = color.RGBA{0x8C, 0x85, 0x7C, 0xFF}
		}
		blended := lerpRGBA(parchment, fillCol, 0.72)
		strokeCol := parseHexColor(colSpec.Stroke, color.RGBA{0x4A, 0x3D, 0x2E, 0xFF})

		pts := make([]image.Point, len(poly))
		cx, cy := 0.0, 0.0
		var p rasterx.Path
		for i, v := range poly {
			px, py := toPx(v.X, v.Y)
			pts[i] = image.Point{X: int(math.Round(px)), Y: int(math.Round(py))}
			cx += px
			cy += py
			fp := fixed.Point26_6{X: fixed.Int26_6(px * 64), Y: fixed.Int26_6(py * 64)}
			if i == 0 {
				p.Start(fp)
			} else {
				p.Line(fp)
			}
		}
		p.Stop(true)
		cx /= float64(len(poly))
		cy /= float64(len(poly))

		// Fill province
		filler.SetColor(blended)
		p.AddTo(filler)
		filler.Draw()
		filler.Clear()

		// Outline province
		dasher.SetColor(strokeCol)
		dasher.SetStroke(fixed.Int26_6(84), 0, nil, nil, nil, rasterx.Round, nil, 0)
		p.AddTo(dasher)
		dasher.Draw()
		dasher.Clear()

		regions = append(regions, MapHitRegion{
			ProvinceID:   spec.ID,
			ProvinceName: spec.Name,
			ProvinceKind: game.ProvinceKindLabel(spec.Kind),
			OwnerID:      owner,
			OwnerName:    ownerName,
			Points:       pts,
		})

		if spec.IsCapital {
			capPos[spec.InitialOwner] = image.Point{X: int(math.Round(cx)), Y: int(math.Round(cy))}
		}
		rc := realmCentroids[owner]
		rc[0] += cx
		rc[1] += cy
		realmCentroids[owner] = rc
		realmCounts[owner]++
	}

	// 2. Draw active campaign march arrows with arrowheads and distinct colors:
	//    crimson = invasion against player, navy/blue = player's own offensive, muted rust = AI vs AI.
	if w != nil {
		for _, cp := range w.Campaigns {
			src, ok1 := capPos[cp.AttackerID]
			dstPt, ok2 := capPos[cp.DefenderID]
			if !ok1 || !ok2 {
				continue
			}
			arrowCol := color.RGBA{0x8A, 0x4A, 0x24, 0xFF} // AI vs AI
			if cp.DefenderID == w.PlayerID {
				arrowCol = color.RGBA{0xC0, 0x16, 0x16, 0xFF} // Incoming invasion
			} else if cp.AttackerID == w.PlayerID {
				arrowCol = color.RGBA{0x1A, 0x4C, 0x9E, 0xFF} // Our campaign
			}
			dx := float64(dstPt.X - src.X)
			dy := float64(dstPt.Y - src.Y)
			dist := math.Hypot(dx, dy)
			if dist < 4 {
				continue
			}
			ux, uy := dx/dist, dy/dist
			// Stop slightly short of the capital dot so the arrowhead is crisp and visible.
			tipX := float64(dstPt.X) - ux*6.0
			tipY := float64(dstPt.Y) - uy*6.0

			var p rasterx.Path
			p.Start(fixed.Point26_6{X: fixed.Int26_6(float64(src.X) * 64), Y: fixed.Int26_6(float64(src.Y) * 64)})
			p.Line(fixed.Point26_6{X: fixed.Int26_6(tipX * 64), Y: fixed.Int26_6(tipY * 64)})
			p.Stop(false)
			dasher.SetColor(arrowCol)
			dasher.SetStroke(fixed.Int26_6(140), 0, nil, nil, nil, rasterx.Round, nil, 0)
			p.AddTo(dasher)
			dasher.Draw()
			dasher.Clear()

			// Filled triangular arrowhead
			headLen := 8.0
			headW := 4.5
			bx := tipX - ux*headLen
			by := tipY - uy*headLen
			lx, ly := bx-uy*headW, by+ux*headW
			rx, ry := bx+uy*headW, by-ux*headW
			var head rasterx.Path
			head.Start(fixed.Point26_6{X: fixed.Int26_6(tipX * 64), Y: fixed.Int26_6(tipY * 64)})
			head.Line(fixed.Point26_6{X: fixed.Int26_6(lx * 64), Y: fixed.Int26_6(ly * 64)})
			head.Line(fixed.Point26_6{X: fixed.Int26_6(rx * 64), Y: fixed.Int26_6(ry * 64)})
			head.Stop(true)
			filler.SetColor(arrowCol)
			head.AddTo(filler)
			filler.Draw()
			filler.Clear()
		}
	}

	// 3. Draw capital dots & crisp realm labels with parchment halos
	for _, nid := range game.NationOrder {
		cnt := realmCounts[nid]
		if cnt == 0 {
			continue
		}
		pt, ok := capPos[nid]
		if !ok || (w != nil && w.Nations[nid] != nil && !w.Nations[nid].Alive) {
			rc := realmCentroids[nid]
			pt = image.Point{X: int(math.Round(rc[0] / float64(cnt))), Y: int(math.Round(rc[1] / float64(cnt)))}
		}
		// Capital marker
		drawCircle(dst, pt.X, pt.Y, 3, color.RGBA{0x22, 0x14, 0x08, 0xFF})
		drawCircle(dst, pt.X, pt.Y, 2, color.RGBA{0xFC, 0xE7, 0xA8, 0xFF})

		label := shortRealmFallback(nid)
		if w != nil && w.Nations[nid] != nil {
			n := w.Nations[nid]
			label = n.ShortName
			if nid == w.PlayerID {
				label = "*" + label + "*"
			}
		}
		drawHaloLabel(dst, pt.X, pt.Y-7, label)
	}

	// 4. Title strip at top-left (basicfont.Face7x13 is 7-bit ASCII; avoid em-dash tofu glyph)
	title := "Kalyria & the Gulf of Saron"
	if w != nil {
		title = fmt.Sprintf("Kalyria - Year %d (%s)", w.Year, w.ClimatePhase)
	}
	drawHaloLabelLeft(dst, 8, 16, title)
	drawRectBorder(dst, color.RGBA{0x5A, 0x47, 0x30, 0xFF})
	return dst, regions
}

func shortRealmFallback(id string) string {
	names := map[string]string{
		"thalassos":    "Thalassos",
		"orestia":      "Orestia",
		"kratos":       "Kratos",
		"ardasha":      "Ardasha",
		"qart_melqart": "Qart-Melqart",
		"veldria":      "Veldria",
		"solyma":       "Solyma",
	}
	if s, ok := names[id]; ok {
		return s
	}
	return id
}

func parseHexColor(hex string, fallback color.RGBA) color.RGBA {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return fallback
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return fallback
	}
	return color.RGBA{
		R: uint8((v >> 16) & 0xFF),
		G: uint8((v >> 8) & 0xFF),
		B: uint8(v & 0xFF),
		A: 0xFF,
	}
}

func lerpRGBA(a, b color.RGBA, t float64) color.RGBA {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return color.RGBA{
		R: uint8(math.Round(float64(a.R)*(1-t) + float64(b.R)*t)),
		G: uint8(math.Round(float64(a.G)*(1-t) + float64(b.G)*t)),
		B: uint8(math.Round(float64(a.B)*(1-t) + float64(b.B)*t)),
		A: 0xFF,
	}
}

func drawRectBorder(img *image.RGBA, c color.RGBA) {
	b := img.Bounds()
	for x := b.Min.X; x < b.Max.X; x++ {
		img.SetRGBA(x, b.Min.Y, c)
		img.SetRGBA(x, b.Max.Y-1, c)
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		img.SetRGBA(b.Min.X, y, c)
		img.SetRGBA(b.Max.X-1, y, c)
	}
}

func drawCircle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	b := img.Bounds()
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				px, py := cx+dx, cy+dy
				if px >= b.Min.X && px < b.Max.X && py >= b.Min.Y && py < b.Max.Y {
					img.SetRGBA(px, py, c)
				}
			}
		}
	}
}

func drawHaloLabel(img *image.RGBA, cx, y int, text string) {
	w := len(text) * 7
	x := cx - w/2
	if x < 4 {
		x = 4
	}
	if x+w > img.Bounds().Max.X-4 {
		x = max(4, img.Bounds().Max.X-4-w)
	}
	if y < 12 {
		y = 12
	}
	drawHaloLabelLeft(img, x, y, text)
}

func drawHaloLabelLeft(img *image.RGBA, x, y int, text string) {
	halo := color.RGBA{0xF9, 0xF1, 0xDC, 0xFF}
	ink := color.RGBA{0x1B, 0x10, 0x07, 0xFF}
	for _, off := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, 1}, {-1, 1}, {1, -1}} {
		d := &font.Drawer{
			Dst:  img,
			Src:  image.NewUniform(halo),
			Face: basicfont.Face7x13,
			Dot:  fixed.P(x+off[0], y+off[1]),
		}
		d.DrawString(text)
	}
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(ink),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

func pointInPoly(x, y int, poly []image.Point) bool {
	if len(poly) < 3 {
		return false
	}
	inside := false
	j := len(poly) - 1
	for i := range poly {
		xi, yi := poly[i].X, poly[i].Y
		xj, yj := poly[j].X, poly[j].Y
		if ((yi > y) != (yj > y)) && (float64(x) < float64(xj-xi)*float64(y-yi)/float64(yj-yi)+float64(xi)) {
			inside = !inside
		}
		j = i
	}
	return inside
}
