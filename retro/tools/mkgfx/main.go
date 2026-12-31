// mkgfx renders Kalyria's procedural classical art and dynamic 31-province map into a compact
// c.1983 16-color IBM RGBI RLE packfile (KALYRIA.GFX) shared by Tandy 1000 / PCjr Mode 09h/08h,
// tweaked CGA 160x100 16-color, CGA 320x200 4-color, and EGA 320x200 16-color.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	"kalyria/internal/art"
	"kalyria/internal/game"
)

// Authentic 16-color IBM RGBI palette (CGA/PCjr/Tandy/EGA standard, with true CGA brown #AA5500).
var rgbiPal = [16]color.RGBA{
	{0x00, 0x00, 0x00, 0xFF}, // 0  Black
	{0x00, 0x00, 0xAA, 0xFF}, // 1  Blue
	{0x00, 0xAA, 0x00, 0xFF}, // 2  Green
	{0x00, 0xAA, 0xAA, 0xFF}, // 3  Cyan
	{0xAA, 0x00, 0x00, 0xFF}, // 4  Red
	{0xAA, 0x00, 0xAA, 0xFF}, // 5  Magenta
	{0xAA, 0x55, 0x00, 0xFF}, // 6  Brown
	{0xAA, 0xAA, 0xAA, 0xFF}, // 7  Light Gray
	{0x55, 0x55, 0x55, 0xFF}, // 8  Dark Gray
	{0x55, 0x55, 0xFF, 0xFF}, // 9  Light Blue
	{0x55, 0xFF, 0x55, 0xFF}, // 10 Light Green
	{0x55, 0xFF, 0xFF, 0xFF}, // 11 Light Cyan
	{0xFF, 0x55, 0x55, 0xFF}, // 12 Light Red
	{0xFF, 0x55, 0xFF, 0xFF}, // 13 Light Magenta
	{0xFF, 0xFF, 0x55, 0xFF}, // 14 Yellow
	{0xFF, 0xFF, 0xFF, 0xFF}, // 15 White
}

// Perceptual redmean color distance squared (much better hue preservation than naive Euclidean RGB).
func colorDistSq(r1, g1, b1, r2, g2, b2 float64) float64 {
	rm := 0.5 * (r1 + r2)
	dr := r1 - r2
	dg := g1 - g2
	db := b1 - b2
	return (2.0+rm/256.0)*dr*dr + 4.0*dg*dg + (2.0+(255.0-rm)/256.0)*db*db
}

// Precomputed candidate dither pairs (i <= j) whose RGBI distance isn't jarringly harsh.
type ditherPair struct {
	c1, c2 byte
	mr, mg, mb float64
	penalty    float64
}

var ditherPairs []ditherPair

func init() {
	for i := 0; i < 16; i++ {
		for j := i; j < 16; j++ {
			a, b := rgbiPal[i], rgbiPal[j]
			if i == j {
				ditherPairs = append(ditherPairs, ditherPair{
					c1: byte(i), c2: byte(j),
					mr: float64(a.R), mg: float64(a.G), mb: float64(a.B),
					penalty: 0,
				})
				continue
			}
			// Only allow subtle 50/50 pairs whose perceptual distance is moderate (no ugly red/cyan checkerboards).
			pairD := colorDistSq(float64(a.R), float64(a.G), float64(a.B), float64(b.R), float64(b.G), float64(b.B))
			if pairD > 200000 {
				continue
			}
			ditherPairs = append(ditherPairs, ditherPair{
				c1: byte(i), c2: byte(j),
				mr: 0.5 * float64(int(a.R)+int(b.R)),
				mg: 0.5 * float64(int(a.G)+int(b.G)),
				mb: 0.5 * float64(int(a.B)+int(b.B)),
				// Slight preference for solid colors so flat areas stay clean & compress tightly with RLE.
				penalty: 1800 + pairD*0.045,
			})
		}
	}
}

// quantizeRGBI converts an RGBA image to 4-bit IBM RGBI indices using contrast enhancement +
// perceptual selective 2x2 ordered checkerboard dithering (clean silhouettes + RLE-friendly).
func quantizeRGBI(img *image.RGBA, boostSat float64) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := make([]byte, w*h)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(b.Min.X+x, b.Min.Y+y)
			r, g, bl := float64(c.R), float64(c.G), float64(c.B)
			// Gentle saturation + contrast lift so muted SVG pastels pop in 16-color RGBI.
			lum := 0.299*r + 0.587*g + 0.114*bl
			r = clamp255(lum + (r-lum)*boostSat)
			g = clamp255(lum + (g-lum)*boostSat)
			bl = clamp255(lum + (bl-lum)*boostSat)

			// Keep crisp dark outlines pure black so silhouettes stay razor-sharp.
			if lum < 44 {
				out[y*w+x] = 0
				continue
			}

			bestD := 1e18
			bestP := ditherPairs[0]
			for _, dp := range ditherPairs {
				d := colorDistSq(r, g, bl, dp.mr, dp.mg, dp.mb) + dp.penalty
				if d < bestD {
					bestD = d
					bestP = dp
				}
			}
			if ((x + y) & 1) == 0 {
				out[y*w+x] = bestP.c1
			} else {
				out[y*w+x] = bestP.c2
			}
		}
	}
	return out
}

func clamp255(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

var (
	reDefsBlock   = regexp.MustCompile(`(?s)<defs>.*?</defs>`)
	rePatternRect = regexp.MustCompile(`<rect[^>]*fill="url\(#[^)]+\)"[^>]*/?>`)
	rePatternURL  = regexp.MustCompile(`fill="url\(#([^)]+)\)"`)
)

func cleanSVG(svg string) string {
	if !strings.Contains(svg, "<pattern") {
		return svg
	}
	// Remove full-canvas <pattern> overlay rects (mosaic tesserae, brick courses, hammered silver)
	// that oksvg cannot render as translucent patterns and would otherwise paint opaque over the art.
	out := rePatternRect.ReplaceAllString(svg, "")
	out = reDefsBlock.ReplaceAllStringFunc(out, func(blk string) string {
		if strings.Contains(blk, "<pattern") && !strings.Contains(blk, "<linearGradient") {
			return ""
		}
		return blk
	})
	out = rePatternURL.ReplaceAllString(out, `fill="none"`)
	return out
}

// renderFriezeSVG rasterizes a wide classical SVG into (w, h) filling the entire frame
// cleanly (cropping a small horizontal margin so figures/monuments are large and crisp at 320px).
func renderFriezeSVG(svg string, w, h int, cropXFrac float64) (*image.RGBA, error) {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.RGBA{0x18, 0x14, 0x10, 0xFF}}, image.Point{}, draw.Src)

	icon, err := oksvg.ReadIconStream(strings.NewReader(cleanSVG(svg)))
	if err != nil {
		return dst, err
	}
	vw, vh := icon.ViewBox.W, icon.ViewBox.H
	if vw <= 0 || vh <= 0 {
		vw, vh = 1000, 176
	}
	// Slight horizontal crop + stretch to fill full (w, h) without black letterbox bars.
	tw := float64(w) / (1.0 - 2.0*cropXFrac)
	ox := -(tw - float64(w)) / 2.0
	icon.SetTarget(ox, 0, tw, float64(h))
	scanner := rasterx.NewScannerGV(w, h, dst, dst.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1.0)
	return dst, nil
}

// buildTitleImage renders the Kalyria Title Banner (320x112): Aegean city vista framed by classical border.
func buildTitleImage() (*image.RGBA, error) {
	// Use a grand Prosperous Thalassos + Orestia style classical temple & harbor panorama.
	city := art.City{
		Nation: "orestia", Name: "Kalyria",
		Works: 86, Peak: 86, Walls: 78, Temples: 85, GreatTemples: 2,
		Ships: 32, People: 2100, Soil: 88, Forests: 72, Order: 84,
		Festival: true, Rites: true, Grain: 0.9,
	}
	img, err := renderFriezeSVG(city.SVG(), 320, 112, 0.04)
	if err != nil {
		return nil, err
	}
	// Add a crisp 2-pixel classical gold/dark outer frame.
	gold := color.RGBA{0xFF, 0xFF, 0x55, 0xFF}
	dark := color.RGBA{0x00, 0x00, 0x00, 0xFF}
	for x := 0; x < 320; x++ {
		img.SetRGBA(x, 0, dark)
		img.SetRGBA(x, 1, gold)
		img.SetRGBA(x, 110, gold)
		img.SetRGBA(x, 111, dark)
	}
	for y := 0; y < 112; y++ {
		img.SetRGBA(0, y, dark)
		img.SetRGBA(1, y, gold)
		img.SetRGBA(318, y, gold)
		img.SetRGBA(319, y, dark)
	}
	return img, nil
}

// Map pixel semantic codes (0..30 = province IDs, 31..36 = terrain/chrome).
const (
	MAP_SEA    = 31
	MAP_BORDER = 32
	MAP_RIVER  = 33
	MAP_GRID   = 34
	MAP_FRAME  = 35
	MAP_MTN    = 36
)

type mapGeo struct {
	capX [7]int
	capY [7]int
	prvX [31]int
	prvY [31]int
}

type mPt struct{ x, y float64 }

func mapDetNoise(seed, step, idx int) float64 {
	val := math.Sin(float64(seed)*127.1+float64(step)*311.7+float64(idx)*74.7) * 43758.5453123
	frac := val - math.Floor(val)
	return frac*2.0 - 1.0
}

func mapSubdivide(pts []mPt, iterations int, roughness, maxDisp float64, seed int) []mPt {
	curr := make([]mPt, len(pts))
	copy(curr, pts)
	for step := 0; step < iterations; step++ {
		nxt := make([]mPt, 0, len(curr)*2)
		n := len(curr)
		decay := math.Pow(0.56, float64(step))
		for i := 0; i < n; i++ {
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
			nOff := mapDetNoise(seed, step, i*2) * amp
			tOff := mapDetNoise(seed+19, step, i*2+1) * math.Min(amp*0.45, segLen*0.12)
			nxt = append(nxt, mPt{0.5*(p1.x+p2.x) + nx*nOff + tx*tOff, 0.5*(p1.y+p2.y) + ny*nOff + ty*tOff})
		}
		curr = nxt
	}
	return curr
}

func evalCubic(p0, c1, c2, p3 [2]float64, steps int) [][2]float64 {
	out := make([][2]float64, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		u := 1.0 - t
		x := u*u*u*p0[0] + 3*u*u*t*c1[0] + 3*u*t*t*c2[0] + t*t*t*p3[0]
		y := u*u*u*p0[1] + 3*u*u*t*c1[1] + 3*u*t*t*c2[1] + t*t*t*p3[1]
		out = append(out, [2]float64{x, y})
	}
	return out
}

// buildDynamicMap builds a 320x160 organic-coastline province-ID raster clipped to Kalyria's
// canonical mainland, Thalassos archipelago, Qart-Melqart island, and barrier isles (matching
// internal/game/mapview.go), with separated island channels, real rivers, and mountain ridges.
func buildDynamicMap(w, h int) ([]byte, mapGeo) {
	const (
		minX, maxX = 104.0, 1112.0
		minY, maxY = 104.0, 684.0
	)
	pad := 5.0
	scale := math.Min((float64(w)-pad*2)/(maxX-minX), (float64(h)-pad*2)/(maxY-minY))
	ox := (float64(w)-(maxX-minX)*scale)/2.0 - minX*scale
	oy := (float64(h)-(maxY-minY)*scale)/2.0 - minY*scale
	toPx := func(x, y float64) (float64, float64) {
		return ox + x*scale, oy + y*scale
	}

	// Canonical organic landmass control points from internal/game/mapview.go
	mainlandCtrl := []mPt{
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
	thalassosCtrl := []mPt{
		{222, 268}, {254, 274}, {278, 296}, {282, 320}, {256, 334}, {274, 354}, {258, 380},
		{238, 404}, {220, 418}, {202, 392}, {208, 364}, {184, 346}, {174, 318}, {192, 290},
	}
	ostrakonCtrl := []mPt{
		{132, 224}, {158, 214}, {184, 222}, {190, 238}, {172, 250}, {154, 242}, {136, 248}, {124, 236},
	}
	qartCtrl := []mPt{
		{174, 598}, {208, 578}, {248, 576}, {274, 594}, {264, 616}, {294, 608}, {322, 584}, {344, 590},
		{340, 618}, {318, 646}, {282, 668}, {236, 674}, {192, 662}, {166, 638}, {162, 614},
	}
	minorIslandsCtrl := []struct {
		pts  []mPt
		mass byte // 1=thalassos, 2=qart, 3=mainland
	}{
		{[]mPt{{288, 256}, {302, 254}, {306, 264}, {292, 268}}, 1},
		{[]mPt{{284, 356}, {298, 358}, {294, 370}, {280, 366}}, 1},
		{[]mPt{{260, 398}, {274, 402}, {268, 414}, {256, 408}}, 1},
		{[]mPt{{162, 358}, {176, 356}, {178, 368}, {164, 370}}, 1},
		{[]mPt{{108, 246}, {118, 244}, {120, 252}, {110, 254}}, 1},
		{[]mPt{{354, 604}, {370, 600}, {374, 612}, {358, 618}}, 2},
		{[]mPt{{368, 632}, {386, 630}, {390, 642}, {372, 646}}, 2},
		{[]mPt{{340, 656}, {360, 654}, {362, 666}, {344, 668}}, 2},
		{[]mPt{{188, 560}, {204, 556}, {208, 566}, {192, 568}}, 2},
		{[]mPt{{140, 594}, {154, 590}, {156, 602}, {142, 606}}, 2},
		{[]mPt{{318, 146}, {332, 142}, {334, 152}, {320, 154}}, 3},
		{[]mPt{{456, 112}, {472, 110}, {474, 118}, {458, 120}}, 3},
		{[]mPt{{816, 146}, {828, 144}, {830, 152}, {818, 154}}, 3},
		{[]mPt{{704, 654}, {718, 654}, {716, 661}, {702, 660}}, 3},
		{[]mPt{{738, 652}, {750, 653}, {748, 659}, {736, 658}}, 3},
		{[]mPt{{1058, 344}, {1074, 342}, {1076, 354}, {1060, 354}}, 3},
	}

	toPolyPx := func(pts []mPt) [][2]float64 {
		out := make([][2]float64, len(pts))
		for i, p := range pts {
			px, py := toPx(p.x, p.y)
			out[i] = [2]float64{px, py}
		}
		return out
	}

	// Build organic landmass mask: 0=sea, 1=thalassos, 2=qart, 3=mainland
	landMask := make([]byte, w*h)
	stampMask := func(poly [][2]float64, val byte) {
		minPx, maxPx := float64(w), 0.0
		minPy, maxPy := float64(h), 0.0
		for _, v := range poly {
			if v[0] < minPx {
				minPx = v[0]
			}
			if v[0] > maxPx {
				maxPx = v[0]
			}
			if v[1] < minPy {
				minPy = v[1]
			}
			if v[1] > maxPy {
				maxPy = v[1]
			}
		}
		x0 := max(1, int(math.Floor(minPx)))
		x1 := min(w-2, int(math.Ceil(maxPx)))
		y0 := max(1, int(math.Floor(minPy)))
		y1 := min(h-2, int(math.Ceil(maxPy)))
		for y := y0; y <= y1; y++ {
			fy := float64(y) + 0.5
			for x := x0; x <= x1; x++ {
				if pointInPolyF(float64(x)+0.5, fy, poly) {
					landMask[y*w+x] = val
				}
			}
		}
	}

	stampMask(toPolyPx(mapSubdivide(mainlandCtrl, 3, 0.16, 7.5, 23)), 3)
	stampMask(toPolyPx(mapSubdivide(thalassosCtrl, 3, 0.18, 5.5, 41)), 1)
	stampMask(toPolyPx(mapSubdivide(ostrakonCtrl, 3, 0.18, 4.0, 59)), 1)
	stampMask(toPolyPx(mapSubdivide(qartCtrl, 3, 0.17, 5.5, 73)), 2)
	for idx, mi := range minorIslandsCtrl {
		stampMask(toPolyPx(mapSubdivide(mi.pts, 2, 0.18, 2.5, 101+idx*7)), mi.mass)
	}

	grid := make([]byte, w*h)
	for i := range grid {
		grid[i] = MAP_SEA
	}
	// Subtle nautical graticule over sea
	for gx := 53; gx < w-4; gx += 53 {
		for y := 3; y < h-3; y += 3 {
			grid[y*w+gx] = MAP_GRID
		}
	}
	for gy := 32; gy < h-4; gy += 32 {
		for x := 3; x < w-3; x += 3 {
			grid[gy*w+x] = MAP_GRID
		}
	}

	provMass := func(owner string) byte {
		switch owner {
		case "thalassos":
			return 1
		case "qart_melqart":
			return 2
		default:
			return 3
		}
	}

	var geo mapGeo
	// Clip each province polygon cleanly against its landmass organic coastline mask!
	for pid, spec := range game.KalyriaProvinces {
		poly := spec.ProvincePolygon()
		if len(poly) < 3 {
			continue
		}
		pts := make([][2]float64, len(poly))
		minPx, maxPx := float64(w), 0.0
		minPy, maxPy := float64(h), 0.0
		cx, cy := 0.0, 0.0
		for i, v := range poly {
			px, py := toPx(v.X, v.Y)
			pts[i] = [2]float64{px, py}
			if px < minPx {
				minPx = px
			}
			if px > maxPx {
				maxPx = px
			}
			if py < minPy {
				minPy = py
			}
			if py > maxPy {
				maxPy = py
			}
			cx += px
			cy += py
		}
		cx /= float64(len(pts))
		cy /= float64(len(pts))
		geo.prvX[pid] = int(math.Round(cx))
		geo.prvY[pid] = int(math.Round(cy))

		wantMass := provMass(spec.InitialOwner)
		x0 := max(1, int(math.Floor(minPx)))
		x1 := min(w-2, int(math.Ceil(maxPx)))
		y0 := max(1, int(math.Floor(minPy)))
		y1 := min(h-2, int(math.Ceil(maxPy)))
		for y := y0; y <= y1; y++ {
			fy := float64(y) + 0.5
			for x := x0; x <= x1; x++ {
				if landMask[y*w+x] != wantMass {
					continue
				}
				if pointInPolyF(float64(x)+0.5, fy, pts) {
					grid[y*w+x] = byte(pid)
				}
			}
		}
	}

	// Fill any organic landmass pixel (e.g. minor barrier isle or curved headland slightly outside
	// a province bounding polygon) with the nearest province on the same landmass!
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			lm := landMask[y*w+x]
			if lm == 0 || grid[y*w+x] < 31 {
				continue
			}
			bestD := 1e18
			bestPid := byte(0)
			for pid, spec := range game.KalyriaProvinces {
				if provMass(spec.InitialOwner) != lm {
					continue
				}
				dx := float64(x - geo.prvX[pid])
				dy := float64(y - geo.prvY[pid])
				d := dx*dx + dy*dy
				if d < bestD {
					bestD = d
					bestPid = byte(pid)
				}
			}
			grid[y*w+x] = bestPid
		}
	}

	// Canonical capital coordinates from internal/game/mapview.go (on real coastal/river cities)
	capCoords := [7][2]float64{
		{254, 334}, // 0 Thalassos (Kyme-on-the-Sound)
		{556, 330}, // 1 Orestia (Orestium)
		{466, 534}, // 2 Kratos (Lakedor)
		{886, 338}, // 3 Ardasha (Susa-Kalyr)
		{264, 616}, // 4 Qart-Melqart (Qart-Hadasht)
		{462, 186}, // 5 Veldria (Branford)
		{690, 536}, // 6 Solyma (Heliopolis-Solyma)
	}
	for i, cc := range capCoords {
		px, py := toPx(cc[0], cc[1])
		geo.capX[i] = int(math.Round(px))
		geo.capY[i] = int(math.Round(py))
	}

	// Draw crisp 1-pixel coastline & inter-province borders.
	orig := make([]byte, len(grid))
	copy(orig, grid)
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			v := orig[y*w+x]
			if v >= 31 {
				continue
			}
			r := orig[y*w+x+1]
			d := orig[(y+1)*w+x]
			l := orig[y*w+x-1]
			u := orig[(y-1)*w+x]
			if r >= 31 || d >= 31 || l >= 31 || u >= 31 {
				grid[y*w+x] = MAP_BORDER
			} else if (r != v || d != v) && ((x+y)&1) == 0 {
				// Subtle stippled internal province borders so organic coastlines pop!
				grid[y*w+x] = MAP_BORDER
			}
		}
	}

	// Draw canonical curved rivers from internal/game/mapview.go
	// Great River Halyx + Delta branches
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{588, 152}, [2]float64{578, 182}, [2]float64{562, 204}, [2]float64{556, 232}, 20), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{556, 232}, [2]float64{548, 268}, [2]float64{564, 298}, [2]float64{558, 332}, 24), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{558, 332}, [2]float64{552, 368}, [2]float64{594, 402}, [2]float64{628, 438}, 24), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{628, 438}, [2]float64{660, 472}, [2]float64{682, 502}, [2]float64{692, 538}, 24), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{692, 538}, [2]float64{698, 564}, [2]float64{704, 580}, [2]float64{706, 592}, 14), toPx, MAP_RIVER)
	// Halyx Delta mouths
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{706, 592}, [2]float64{690, 608}, [2]float64{674, 624}, [2]float64{662, 642}, 14), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{706, 592}, [2]float64{714, 610}, [2]float64{720, 628}, [2]float64{724, 646}, 14), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{706, 592}, [2]float64{724, 608}, [2]float64{740, 626}, [2]float64{752, 642}, 14), toPx, MAP_RIVER)
	// Twin Rivers tributary & Bran River (Veldria)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{492, 166}, [2]float64{508, 192}, [2]float64{530, 214}, [2]float64{556, 232}, 16), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{404, 214}, [2]float64{426, 202}, [2]float64{446, 196}, [2]float64{460, 152}, 16), toPx, MAP_RIVER)
	// Eastern Susa-Kalyr River into the Estuary (Ardasha)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{756, 226}, [2]float64{792, 266}, [2]float64{836, 310}, [2]float64{886, 336}, 24), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{886, 336}, [2]float64{932, 352}, [2]float64{974, 348}, [2]float64{1012, 344}, 20), toPx, MAP_RIVER)
	// Kratos Highland River
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{476, 492}, [2]float64{470, 516}, [2]float64{462, 544}, [2]float64{444, 610}, 18), toPx, MAP_RIVER)

	// Draw subtle 3-pixel cartographic mountain chevrons (^) over canonical mountain ranges
	mtns := [][2]float64{
		// Northern Copper Hills
		{586, 150}, {622, 152}, {662, 150}, {702, 156}, {740, 168},
		// Kratos Highland Ring & Iron Pass
		{448, 460}, {484, 452}, {556, 456}, {418, 512}, {562, 512}, {546, 566}, {496, 594},
		// Solyma Foothills & Qart ridge
		{618, 468}, {728, 442}, {202, 626},
	}
	for _, m := range mtns {
		px, py := toPx(m[0], m[1])
		mx, my := int(math.Round(px)), int(math.Round(py))
		pts := [][2]int{{mx, my - 1}, {mx - 1, my}, {mx + 1, my}, {mx - 2, my + 1}, {mx + 2, my + 1}}
		for _, dp := range pts {
			if dp[0] >= 1 && dp[0] < w-1 && dp[1] >= 1 && dp[1] < h-1 {
				if grid[dp[1]*w+dp[0]] < 31 {
					grid[dp[1]*w+dp[0]] = MAP_MTN
				}
			}
		}
	}

	// 1-pixel border frame
	for x := 0; x < w; x++ {
		grid[x] = MAP_FRAME
		grid[(h-1)*w+x] = MAP_FRAME
	}
	for y := 0; y < h; y++ {
		grid[y*w] = MAP_FRAME
		grid[y*w+(w-1)] = MAP_FRAME
	}
	return grid, geo
}

func drawPolylineOnGrid(grid []byte, w, h int, pts [][2]float64, toPx func(float64, float64) (float64, float64), code byte) {
	for i := 0; i+1 < len(pts); i++ {
		x0, y0 := toPx(pts[i][0], pts[i][1])
		x1, y1 := toPx(pts[i+1][0], pts[i+1][1])
		steps := int(math.Ceil(math.Hypot(x1-x0, y1-y0))) * 2
		if steps < 1 {
			steps = 1
		}
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			px := int(math.Round(x0 + (x1-x0)*t))
			py := int(math.Round(y0 + (y1-y0)*t))
			if px >= 1 && px < w-1 && py >= 1 && py < h-1 {
				if grid[py*w+px] < 31 || grid[py*w+px] == MAP_BORDER {
					grid[py*w+px] = code
				}
			}
		}
	}
}

func pointInPolyF(x, y float64, pts [][2]float64) bool {
	inside := false
	j := len(pts) - 1
	for i := 0; i < len(pts); i++ {
		xi, yi := pts[i][0], pts[i][1]
		xj, yj := pts[j][0], pts[j][1]
		if ((yi > y) != (yj > y)) && (x < (xj-xi)*(y-yi)/(yj-yi)+xi) {
			inside = !inside
		}
		j = i
	}
	return inside
}

// encodePairRLE packs pairs of 4-bit pixels into bytes ((hi<<4)|lo, identical to Tandy/PCjr
// Mode 09h VRAM layout) and applies PackBits RLE on the packed bytes row-by-row:
//   - cmd >= 0x80: repeat (cmd&0x7F)+2 packed pixel-pairs (4..258 pixels!) of nextByte
//   - cmd <  0x80: (cmd&0x7F)+1 literal packed pixel-pairs (2..256 pixels)
// Because 50% checkerboard dithering repeats the exact same packed byte (c1<<4|c2) across each
// scanline, this compresses BOTH flat solids and ordered dithers up to 64:1!
func encodeNibbleRLE(pix []byte, w, h int) []byte {
	var out bytes.Buffer
	rowPairs := make([]byte, w/2)
	for y := 0; y < h; y++ {
		row := pix[y*w : (y+1)*w]
		for p := 0; p < w/2; p++ {
			rowPairs[p] = ((row[p*2] & 0x0F) << 4) | (row[p*2+1] & 0x0F)
		}
		n := len(rowPairs)
		x := 0
		for x < n {
			run := 1
			for x+run < n && run < 129 && rowPairs[x+run] == rowPairs[x] {
				run++
			}
			if run >= 3 {
				out.WriteByte(byte(0x80 | (run - 2)))
				out.WriteByte(rowPairs[x])
				x += run
				continue
			}
			start := x
			for x < n && (x-start) < 128 {
				r2 := 1
				for x+r2 < n && r2 < 3 && rowPairs[x+r2] == rowPairs[x] {
					r2++
				}
				if r2 >= 3 {
					break
				}
				x++
			}
			cnt := x - start
			out.WriteByte(byte(cnt - 1))
			out.Write(rowPairs[start:x])
		}
	}
	return out.Bytes()
}

// encodeByteRLE encodes a byte-per-pixel raster (values 0..35 for dynamic province map) row-by-row.
func encodeByteRLE(pix []byte, w, h int) []byte {
	var out bytes.Buffer
	for y := 0; y < h; y++ {
		row := pix[y*w : (y+1)*w]
		x := 0
		for x < w {
			run := 1
			for x+run < w && run < 129 && row[x+run] == row[x] {
				run++
			}
			if run >= 3 {
				out.WriteByte(byte(0x80 | (run - 2)))
				out.WriteByte(row[x])
				x += run
				continue
			}
			start := x
			for x < w && (x-start) < 128 {
				r2 := 1
				for x+r2 < w && r2 < 3 && row[x+r2] == row[x] {
					r2++
				}
				if r2 >= 3 {
					break
				}
				x++
			}
			cnt := x - start
			out.WriteByte(byte(cnt - 1))
			out.Write(row[start:x])
		}
	}
	return out.Bytes()
}

type gfxEntry struct {
	id      uint16
	name    string
	w, h    uint16
	flags   byte
	data    []byte
	preview *image.RGBA
}

func indicesToRGBA(pix []byte, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, rgbiPal[pix[y*w+x]&0x0F])
		}
	}
	return img
}

func mapToPreviewRGBA(pix []byte, w, h int, geo mapGeo) *image.RGBA {
	// Default realm RGBI palette for preview (matches KGfx.pas!)
	natCol := [7]byte{11, 12, 7, 14, 13, 10, 6} // Thal=LCyan, Ore=LRed, Kra=LGray, Ard=Yel, Qart=LMag, Vel=LGrn, Sol=Brown
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := pix[y*w+x]
			var c byte
			switch {
			case v < 31:
				owner := game.KalyriaProvinces[v].InitialOwner
				switch owner {
				case "thalassos":
					c = natCol[0]
				case "orestia":
					c = natCol[1]
				case "kratos":
					c = natCol[2]
				case "ardasha":
					c = natCol[3]
				case "qart_melqart":
					c = natCol[4]
				case "veldria":
					c = natCol[5]
				default:
					c = natCol[6]
				}
			case v == MAP_SEA:
				c = 1 // Blue
			case v == MAP_BORDER:
				c = 0 // Black
			case v == MAP_RIVER:
				c = 9 // Light Blue
			case v == MAP_GRID:
				c = 3 // Cyan
			case v == MAP_MTN:
				c = 8 // Dark Gray mountain peaks
			default:
				c = 14 // Yellow frame
			}
			img.SetRGBA(x, y, rgbiPal[c])
		}
	}
	// Draw white/black capital dots on preview
	for i := 0; i < 7; i++ {
		cx, cy := geo.capX[i], geo.capY[i]
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if dx*dx+dy*dy <= 5 {
					col := rgbiPal[0]
					if dx*dx+dy*dy <= 2 {
						col = rgbiPal[15]
					}
					img.SetRGBA(cx+dx, cy+dy, col)
				}
			}
		}
	}
	return img
}

func saveContactSheet(entries []gfxEntry, outPath string, scaleHalf bool) error {
	cols := 3
	cellW, cellH := 328, 128
	if scaleHalf {
		cellW, cellH = 168, 72
	}
	rows := (len(entries) + cols - 1) / cols
	sheet := image.NewRGBA(image.Rect(0, 0, cols*cellW+8, rows*cellH+8))
	draw.Draw(sheet, sheet.Bounds(), &image.Uniform{color.RGBA{0x18, 0x18, 0x20, 0xFF}}, image.Point{}, draw.Src)
	for i, e := range entries {
		cx := (i % cols) * cellW + 4
		cy := (i / cols) * cellH + 4
		src := e.preview
		sb := src.Bounds()
		if !scaleHalf {
			for y := 0; y < sb.Dy() && y < cellH-4; y++ {
				for x := 0; x < sb.Dx() && x < cellW-4; x++ {
					sheet.SetRGBA(cx+x, cy+y, src.RGBAAt(x, y))
				}
			}
		} else {
			// Simulate CGA 160x100 (2x2 subsample!)
			for y := 0; y < sb.Dy()/2 && y < cellH-4; y++ {
				for x := 0; x < sb.Dx()/2 && x < cellW-4; x++ {
					sheet.SetRGBA(cx+x, cy+y, src.RGBAAt(x*2, y*2))
				}
			}
		}
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, sheet)
}

func main() {
	outGfx := flag.String("out", "retro/pascal/KALYRIA.GFX", "output KALYRIA.GFX path")
	outInc := flag.String("inc", "retro/pascal/KMapGeo.inc", "output KMapGeo.inc path")
	previewDir := flag.String("preview", "", "optional directory to save PNG previews")
	flag.Parse()

	var entries []gfxEntry
	addArt := func(id uint16, name string, img *image.RGBA, boostSat float64) {
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		pix := quantizeRGBI(img, boostSat)
		rle := encodeNibbleRLE(pix, w, h)
		entries = append(entries, gfxEntry{
			id: id, name: name, w: uint16(w), h: uint16(h), flags: 0,
			data: rle, preview: indicesToRGBA(pix, w, h),
		})
	}

	// 0: Title Banner (320x112)
	titleImg, err := buildTitleImage()
	if err != nil {
		panic(err)
	}
	addArt(0, "title", titleImg, 1.25)

	// 1: Dynamic Province Map (320x160, Flags=1)
	mapGrid, geo := buildDynamicMap(320, 160)
	mapRLE := encodeByteRLE(mapGrid, 320, 160)
	entries = append(entries, gfxEntry{
		id: 1, name: "map_dynamic", w: 320, h: 160, flags: 1,
		data: mapRLE, preview: mapToPreviewRGBA(mapGrid, 320, 160, geo),
	})

	// 2..8: Prosperous Cities for all 7 nations (320x104)
	// 9..15: Declining/Ruined Cities for all 7 nations (320x104)
	nations := []string{"thalassos", "orestia", "kratos", "ardasha", "qart_melqart", "veldria", "solyma"}
	for i, nid := range nations {
		pros := art.City{
			Nation: nid, Name: nid,
			Works: 82, Peak: 82, Walls: 70, Temples: 80, GreatTemples: 2,
			Ships: 28, People: 1900, Soil: 82, Forests: 70, Order: 80,
			Festival: false, Rites: true, Grain: 0.85,
		}
		img, err := renderFriezeSVG(pros.SVG(), 320, 104, 0.03)
		if err != nil {
			panic(err)
		}
		addArt(uint16(2+i), "city_good_"+nid, img, 1.28)

		decl := art.City{
			Nation: nid, Name: nid,
			Works: 34, Peak: 84, Walls: 28, Temples: 40, GreatTemples: 0,
			Ships: 6, People: 900, Soil: 35, Forests: 22, Order: 38,
			Festival: false, Rites: false, Grain: 0.20,
		}
		img2, err := renderFriezeSVG(decl.SVG(), 320, 104, 0.03)
		if err != nil {
			panic(err)
		}
		addArt(uint16(9+i), "city_ruin_"+nid, img2, 1.22)
	}

	// 16..21: 6 Battle Terrains (320x104)
	battleSpecs := []struct {
		terrain, artist, home, atkNat, atkDoc, dfnNat, dfnDoc, atkTac, dfnTac, landing string
		walls                                                                           float64
	}{
		{"plain", "orestia", "ardasha", "orestia", "roman", "ardasha", "persian", "phalanx_push", "flank_cavalry", "", 0},
		{"hills", "thalassos", "veldria", "thalassos", "athenian", "veldria", "frontier", "skirmish_harass", "irregular_ambush", "", 0},
		{"pass", "kratos", "kratos", "kratos", "spartan", "ardasha", "persian", "phalanx_push", "flank_cavalry", "", 0},
		{"river", "solyma", "solyma", "solyma", "macedonian", "orestia", "roman", "shield_wall", "phalanx_push", "", 0},
		{"coastal", "qart_melqart", "thalassos", "qart_melqart", "carthaginian", "thalassos", "athenian", "flank_cavalry", "shield_wall", "ours", 0},
		{"siege", "orestia", "ardasha", "orestia", "roman", "ardasha", "persian", "phalanx_push", "shield_wall", "", 75},
	}
	for i, bs := range battleSpecs {
		b := art.Battle{
			Artist: bs.artist, Home: bs.home, Terrain: bs.terrain, Landing: bs.landing,
			Ours:   art.Side{Nation: bs.atkNat, Name: bs.atkNat, Doctrine: bs.atkDoc, Tactic: bs.atkTac, Troops: 7000, Fallen: 420, Ruler: true},
			Theirs: art.Side{Nation: bs.dfnNat, Name: bs.dfnNat, Doctrine: bs.dfnDoc, Tactic: bs.dfnTac, Troops: 6800, Fallen: 510, Walls: bs.walls},
			Edge:   0.25,
		}
		img, err := renderFriezeSVG(b.SVG(), 320, 104, 0.04)
		if err != nil {
			panic(err)
		}
		addArt(uint16(16+i), "battle_"+bs.terrain, img, 1.30)
	}

	// 22..26: 5 Scenes of State & Campaign (320x104)
	scenePics := []struct {
		name string
		pic  art.Picture
	}{
		{"scene_muster", art.Muster{Nation: "orestia", Doctrine: "roman", Troops: 8000, Training: 80, Walls: 65}},
		{"scene_march", art.March{Artist: "orestia", Nation: "ardasha", Name: "Ardasha", Doctrine: "persian", Home: "orestia"}},
		{"scene_envoys", art.Envoys{Artist: "orestia", Doctrine: "roman", Nation: "qart_melqart", Name: "Qart-Melqart"}},
		{"scene_scholars", art.Scholars{Nation: "solyma", Focus: "philosophy"}},
		{"scene_camp", art.Camp{Nation: "orestia", Doctrine: "roman", Home: "kratos", Ruler: true, Sick: false}},
	}
	for i, sp := range scenePics {
		img, err := renderFriezeSVG(sp.pic.SVG(), 320, 104, 0.03)
		if err != nil {
			panic(err)
		}
		addArt(uint16(22+i), sp.name, img, 1.28)
	}

	// Write KALYRIA.GFX packfile:
	//   Header (8B): "KGFX", uint16 ver=1, uint16 count=N
	//   Dir (N*16B): uint16 id, uint16 w, uint16 h, byte flags, byte res, uint32 off, uint32 len
	//   Data payloads...
	if err := os.MkdirAll(filepath.Dir(*outGfx), 0755); err != nil {
		panic(err)
	}
	var buf bytes.Buffer
	buf.WriteString("KGFX")
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(len(entries)))

	dataOff := uint32(8 + len(entries)*16)
	for _, e := range entries {
		_ = binary.Write(&buf, binary.LittleEndian, e.id)
		_ = binary.Write(&buf, binary.LittleEndian, e.w)
		_ = binary.Write(&buf, binary.LittleEndian, e.h)
		buf.WriteByte(e.flags)
		buf.WriteByte(0)
		_ = binary.Write(&buf, binary.LittleEndian, dataOff)
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(e.data)))
		dataOff += uint32(len(e.data))
	}
	for _, e := range entries {
		buf.Write(e.data)
	}
	if err := os.WriteFile(*outGfx, buf.Bytes(), 0644); err != nil {
		panic(err)
	}

	// Write KMapGeo.inc for Turbo Pascal capital & province coordinates
	var inc strings.Builder
	inc.WriteString("{ Auto-generated by retro/tools/mkgfx - map pixel coordinates for 320x160 dynamic map }\n")
	inc.WriteString("const\n")
	inc.WriteString("  MapCapX: array[0..6] of Word = (")
	for i := 0; i < 7; i++ {
		if i > 0 {
			inc.WriteString(", ")
		}
		fmt.Fprintf(&inc, "%d", geo.capX[i])
	}
	inc.WriteString(");\n  MapCapY: array[0..6] of Word = (")
	for i := 0; i < 7; i++ {
		if i > 0 {
			inc.WriteString(", ")
		}
		fmt.Fprintf(&inc, "%d", geo.capY[i])
	}
	inc.WriteString(");\n")
	if err := os.WriteFile(*outInc, []byte(inc.String()), 0644); err != nil {
		panic(err)
	}

	fmt.Printf("mkgfx: wrote %d images -> %s (%d bytes, %.1f KB)\n",
		len(entries), *outGfx, buf.Len(), float64(buf.Len())/1024.0)
	for _, e := range entries {
		raw := int(e.w) * int(e.h) / 2
		if e.flags == 1 {
			raw = int(e.w) * int(e.h)
		}
		fmt.Printf("  [%2d] %-18s %dx%d f=%d  %5d B (%.1f%% of raw)\n",
			e.id, e.name, e.w, e.h, e.flags, len(e.data), 100.0*float64(len(e.data))/float64(raw))
	}

	if *previewDir != "" {
		_ = os.MkdirAll(*previewDir, 0755)
		if err := saveContactSheet(entries, filepath.Join(*previewDir, "sheet_320_tandy_ega.png"), false); err != nil {
			panic(err)
		}
		if err := saveContactSheet(entries, filepath.Join(*previewDir, "sheet_160_cga16.png"), true); err != nil {
			panic(err)
		}
		// Also save full-res individual previews of the Map, Title, and a Battle/City sample
		for _, idx := range []int{0, 1, 2, 3, 16, 21, 24} {
			f, err := os.Create(filepath.Join(*previewDir, fmt.Sprintf("%02d_%s.png", idx, entries[idx].name)))
			if err == nil {
				_ = png.Encode(f, entries[idx].preview)
				_ = f.Close()
			}
		}
		fmt.Printf("mkgfx: wrote previews to %s\n", *previewDir)
	}
}
