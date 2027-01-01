// mkcoco3gfx renders Kalyria's procedural classical art and dynamic 31-province map into a
// native Tandy Color Computer 3 32-color split-band packed-nibble RLE packfile (KALYRIA.C3X).
// Each 320x112 fresco uses TWO optimal 16-color GIME RGB palettes (rows 0..55 and rows 56..111)
// chosen from the CoCo 3's 64-color RGB palette (bits 5..0 = R1 G1 B1 R0 G0 B0), switched
// mid-frame via the GIME 12-bit HSYNC Timer FIRQ = 32 simultaneous colors per painting above
// a crisp 640x113 80-column 4-color UI on the CoCo 3's 225-line screen!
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
	"sort"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	"kalyria/internal/art"
	"kalyria/internal/game"
)

func colorDistSq(r1, g1, b1, r2, g2, b2 float64) float64 {
	rm := 0.5 * (r1 + r2)
	dr := r1 - r2
	dg := g1 - g2
	db := b1 - b2
	return (2.0+rm/256.0)*dr*dr + 4.0*dg*dg + (2.0+(255.0-rm)/256.0)*db*db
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

func clamp2(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 3 {
		return 3
	}
	return uint8(v)
}

// rgbToGime6 converts 8-bit RGB into a CoCo 3 GIME 6-bit RGB palette byte:
// bit 5=R1, bit 4=G1, bit 3=B1, bit 2=R0, bit 1=G0, bit 0=B0.
func rgbToGime6(r, g, b float64) uint8 {
	r2 := clamp2(int(math.Round(r / 85.0)))
	g2 := clamp2(int(math.Round(g / 85.0)))
	b2 := clamp2(int(math.Round(b / 85.0)))
	return ((r2 & 2) << 4) | ((g2 & 2) << 3) | ((b2 & 2) << 2) |
		((r2 & 1) << 2) | ((g2 & 1) << 1) | (b2 & 1)
}

func gime6ToRGB(c uint8) (float64, float64, float64) {
	r2 := ((c >> 4) & 2) | ((c >> 2) & 1)
	g2 := ((c >> 3) & 2) | ((c >> 1) & 1)
	b2 := ((c >> 2) & 2) | (c & 1)
	return float64(r2 * 85), float64(g2 * 85), float64(b2 * 85)
}

type rgbSample struct {
	r, g, b float64
	weight  float64
	code    uint8
}

// buildGimePalette16 selects the best 16 CoCo 3 6-bit RGB colors for rows [y0, y1).
// Slot 0 is fixed as pure dark ink (0x00) for crisp borders/outlines.
func buildGimePalette16(img *image.RGBA, y0, y1 int) [16]uint8 {
	b := img.Bounds()
	w := b.Dx()
	var counts [64]float64
	for y := y0; y < y1; y++ {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(b.Min.X+x, b.Min.Y+y)
			g6 := rgbToGime6(float64(c.R), float64(c.G), float64(c.B))
			counts[g6]++
		}
	}
	samples := make([]rgbSample, 0, 64)
	for code := 0; code < 64; code++ {
		if counts[code] > 0 {
			rr, gg, bb := gime6ToRGB(uint8(code))
			samples = append(samples, rgbSample{r: rr, g: gg, b: bb, weight: counts[code], code: uint8(code)})
		}
	}
	sort.Slice(samples, func(i, j int) bool {
		if samples[i].weight != samples[j].weight {
			return samples[i].weight > samples[j].weight
		}
		return samples[i].code < samples[j].code
	})

	var pal [16]uint8
	pal[0] = 0x00
	used := map[uint8]bool{0x00: true}
	nPal := 1

	// If <= 16 distinct 6-bit colors exist in the band, take every single one losslessly!
	if len(samples) <= 16 {
		for _, s := range samples {
			if !used[s.code] && nPal < 16 {
				pal[nPal] = s.code
				used[s.code] = true
				nPal++
			}
		}
		return pal
	}

	// Pick top dominant colors, then weighted max-min distance for crisp highlights & accents.
	for _, s := range samples {
		if nPal >= 9 {
			break
		}
		if !used[s.code] {
			pal[nPal] = s.code
			used[s.code] = true
			nPal++
		}
	}
	for nPal < 16 {
		bestIdx := -1
		bestScore := -1.0
		for i, s := range samples {
			if used[s.code] {
				continue
			}
			minD := math.MaxFloat64
			for p := 0; p < nPal; p++ {
				pr, pg, pb := gime6ToRGB(pal[p])
				d := colorDistSq(s.r, s.g, s.b, pr, pg, pb)
				if d < minD {
					minD = d
				}
			}
			score := minD * math.Pow(s.weight, 0.35)
			if score > bestScore {
				bestScore = score
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			break
		}
		pal[nPal] = samples[bestIdx].code
		used[samples[bestIdx].code] = true
		nPal++
	}
	return pal
}

// quantizeBand16 maps rows [y0, y1) of img to a 16-color CoCo 3 palette using gentle
// serpentine Floyd-Steinberg dithering (0.48 strength) so 64-color RGB gradients look silky.
func quantizeBand16(img *image.RGBA, y0, y1 int, pal [16]uint8, out []byte) {
	b := img.Bounds()
	w := b.Dx()
	h := y1 - y0

	var pr, pg, pb [16]float64
	for i := 0; i < 16; i++ {
		pr[i], pg[i], pb[i] = gime6ToRGB(pal[i])
	}

	buf := make([][3]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(b.Min.X+x, b.Min.Y+y0+y)
			buf[y*w+x] = [3]float64{float64(c.R), float64(c.G), float64(c.B)}
		}
	}

	const dither = 0.30
	for y := 0; y < h; y++ {
		leftToRight := (y & 1) == 0
		xStart, xEnd, xStep := 0, w, 1
		if !leftToRight {
			xStart, xEnd, xStep = w-1, -1, -1
		}
		for x := xStart; x != xEnd; x += xStep {
			p := buf[y*w+x]
			r0 := clamp255(p[0])
			g0 := clamp255(p[1])
			b0 := clamp255(p[2])
			bestIdx := 0
			bestD := math.MaxFloat64
			for i := 0; i < 16; i++ {
				d := colorDistSq(r0, g0, b0, pr[i], pg[i], pb[i])
				if d < bestD {
					bestD = d
					bestIdx = i
				}
			}
			out[(y0+y)*w+x] = byte(bestIdx)
			er := (r0 - pr[bestIdx]) * dither
			eg := (g0 - pg[bestIdx]) * dither
			eb := (b0 - pb[bestIdx]) * dither
			addErr := func(nx, ny int, wt float64) {
				if nx >= 0 && nx < w && ny >= 0 && ny < h {
					q := &buf[ny*w+nx]
					q[0] += er * wt
					q[1] += eg * wt
					q[2] += eb * wt
				}
			}
			addErr(x+xStep, y, 7.0/16.0)
			addErr(x-xStep, y+1, 3.0/16.0)
			addErr(x, y+1, 5.0/16.0)
			addErr(x+xStep, y+1, 1.0/16.0)
		}
	}
}

func quantizeSplit32(img *image.RGBA) (pix []byte, palTop, palBot [16]uint8) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	split := h / 2 // 56 for 320x112
	pix = make([]byte, w*h)
	palTop = buildGimePalette16(img, 0, split)
	palBot = buildGimePalette16(img, split, h)
	quantizeBand16(img, 0, split, palTop, pix)
	quantizeBand16(img, split, h, palBot, pix)
	return
}

// packBitsRLE compresses a byte stream with simple PackBits RLE (same format as Amiga/ST):
//   0x00..0x7F -> N+1 literal bytes
//   0x80..0xFF -> (cmd&0x7F)+2 copies of next byte
func packBitsRLE(raw []byte) []byte {
	var out bytes.Buffer
	n := len(raw)
	i := 0
	for i < n {
		run := 1
		for i+run < n && raw[i+run] == raw[i] && run < 129 {
			run++
		}
		if run >= 3 {
			out.WriteByte(byte(0x80 | (run - 2)))
			out.WriteByte(raw[i])
			i += run
			continue
		}
		litStart := i
		litLen := 0
		for i < n && litLen < 128 {
			r2 := 1
			for i+r2 < n && raw[i+r2] == raw[i] && r2 < 3 {
				r2++
			}
			if r2 >= 3 {
				break
			}
			i++
			litLen++
		}
		out.WriteByte(byte(litLen - 1))
		out.Write(raw[litStart : litStart+litLen])
	}
	return out.Bytes()
}

// encodeCoCo4bppRLE converts a w x h 4-bit pixel array into CoCo 3 native packed-nibble
// bytes (2 pixels per byte: (left<<4)|right, 160 bytes/scanline) and PackBits-compresses it.
func encodeCoCo4bppRLE(pix []byte, w, h int) []byte {
	raw := make([]byte, (w/2)*h)
	di := 0
	for y := 0; y < h; y++ {
		row := pix[y*w : (y+1)*w]
		for x := 0; x < w; x += 2 {
			raw[di] = ((row[x] & 0x0F) << 4) | (row[x+1] & 0x0F)
			di++
		}
	}
	return packBitsRLE(raw)
}

func encodeByteRLE(pix []byte, w, h int) []byte {
	return packBitsRLE(pix[:w*h])
}

// ---- SVG Rendering Pipeline (reuses Kalyria's Go internal/art classical friezes) ----

var (
	reDefsBlock   = regexp.MustCompile(`(?s)<defs>.*?</defs>`)
	rePatternRect = regexp.MustCompile(`<rect[^>]*fill="url\(#[^)]+\)"[^>]*/?>`)
	rePatternURL  = regexp.MustCompile(`fill="url\(#([^)]+)\)"`)
)

func cleanSVG(svg string) string {
	if !strings.Contains(svg, "<pattern") {
		return svg
	}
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
	tw := float64(w) / (1.0 - 2.0*cropXFrac)
	ox := -(tw - float64(w)) / 2.0
	icon.SetTarget(ox, 0, tw, float64(h))
	scanner := rasterx.NewScannerGV(w, h, dst, dst.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1.0)
	return dst, nil
}

func buildTitleImage() (*image.RGBA, error) {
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
	gold := color.RGBA{0xFF, 0xAA, 0x00, 0xFF}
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

// ---- Dynamic Organic Mediterranean 31-Province Map (320x160) ----

const (
	MAP_SEA     = 31
	MAP_BORDER  = 32
	MAP_RIVER   = 33
	MAP_GRID    = 34
	MAP_FRAME   = 35
	MAP_MTN     = 36
	MAP_SHALLOW = 37
	MAP_STIPPLE = 38
)

// 16-color CoCo 3 GIME 6-bit RGB Map Palette (bits: R1 G1 B1 R0 G0 B0)
// Chosen carefully from the 64 CoCo 3 RGB colors for maximum contrast & Mediterranean beauty!
var cocoMapPal = [16]uint8{
	0x01, //  0: Deep Aegean Sea      (0, 0, 85)
	0x09, //  1: Shallow Coastal Shelf(0, 85, 170) -> wait: 001001 = R0 G0 B3 (0,0,255); use 0x0B = (0,85,255) -> let's compute via rgbToGime6!
	0x08, //  2: Nautical Grid
	0x1B, //  3: River Cerulean
	0x00, //  4: Dark Ink Coastline / Border
	0x07, //  5: Mountain Ridge
	0x36, //  6: Gold Cartouche Frame & Player Tag
	0x3F, //  7: Bright Ivory Capital Dot
	0x24, //  8: Crimson Campaign Arrow
	0x1F, //  9: Thalassos    (Aegean Teal)
	0x24, // 10: Orestia      (Imperial Red)
	0x38, // 11: Kratos       (Iron Slate)
	0x36, // 12: Ardasha      (Royal Gold)
	0x2D, // 13: Qart-Melqart (Tyrian Purple)
	0x12, // 14: Veldria      (Forest Emerald)
	0x34, // 15: Solyma       (Saffron Ochre)
}

func initCoCoMapPal() {
	// Express exact 8-bit RGB targets -> guaranteed valid CoCo 3 GIME 6-bit RGB bytes!
	targets := [16][3]float64{
		{0, 0, 85},      //  0: Deep Aegean Sea
		{0, 85, 170},    //  1: Shallow Coastal Shelf
		{0, 85, 85},     //  2: Nautical Grid
		{85, 170, 255},  //  3: River Cerulean
		{0, 0, 0},       //  4: Dark Ink Coastline / Border
		{85, 85, 85},    //  5: Mountain Ridge
		{255, 170, 0},   //  6: Gold Frame & Player Tag
		{255, 255, 255}, //  7: Bright White Capital Dot
		{255, 0, 0},     //  8: Crimson Campaign Arrow
		{0, 170, 255},   //  9: Thalassos    (Aegean Teal)
		{170, 0, 0},     // 10: Orestia      (Imperial Crimson)
		{170, 170, 170}, // 11: Kratos       (Iron Slate)
		{255, 255, 85},  // 12: Ardasha      (Royal Gold)
		{170, 85, 255},  // 13: Qart-Melqart (Tyrian Purple)
		{0, 170, 85},    // 14: Veldria      (Forest Emerald)
		{170, 85, 0},    // 15: Solyma       (Saffron Ochre)
	}
	for i := 0; i < 16; i++ {
		cocoMapPal[i] = rgbToGime6(targets[i][0], targets[i][1], targets[i][2])
	}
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

func mapSmooth(pts []mPt, iterations int) []mPt {
	curr := pts
	for it := 0; it < iterations; it++ {
		n := len(curr)
		nxt := make([]mPt, 0, n*2)
		for i := 0; i < n; i++ {
			p0 := curr[i]
			p1 := curr[(i+1)%n]
			nxt = append(nxt,
				mPt{0.75*p0.x + 0.25*p1.x, 0.75*p0.y + 0.25*p1.y},
				mPt{0.25*p0.x + 0.75*p1.x, 0.25*p0.y + 0.75*p1.y},
			)
		}
		curr = nxt
	}
	return curr
}

func buildOrganicPoly(ctrl []mPt, subIter int, rough, maxD float64, smoothIter, seed int) []mPt {
	return mapSmooth(mapSubdivide(ctrl, subIter, rough, maxD, seed), smoothIter)
}

func rasterFillPoly(mask []byte, w, h int, poly []mPt, val byte) {
	if len(poly) < 3 {
		return
	}
	minY, maxY := h-1, 0
	for _, p := range poly {
		iy := int(math.Floor(p.y))
		if iy < minY {
			minY = iy
		}
		if iy > maxY {
			maxY = iy
		}
	}
	if minY < 0 {
		minY = 0
	}
	if maxY >= h {
		maxY = h - 1
	}
	xs := make([]float64, 0, 16)
	n := len(poly)
	for y := minY; y <= maxY; y++ {
		fy := float64(y) + 0.5
		xs = xs[:0]
		for i := 0; i < n; i++ {
			a := poly[i]
			b := poly[(i+1)%n]
			if (a.y <= fy && b.y > fy) || (b.y <= fy && a.y > fy) {
				t := (fy - a.y) / (b.y - a.y)
				xs = append(xs, a.x+t*(b.x-a.x))
			}
		}
		sort.Float64s(xs)
		for k := 0; k+1 < len(xs); k += 2 {
			x0 := int(math.Ceil(xs[k] - 0.5))
			x1 := int(math.Floor(xs[k+1] - 0.5))
			if x0 < 0 {
				x0 = 0
			}
			if x1 >= w {
				x1 = w - 1
			}
			for x := x0; x <= x1; x++ {
				mask[y*w+x] = val
			}
		}
	}
}

func evalCubic(p0, p1, p2, p3 [2]float64, steps int) [][2]float64 {
	pts := make([][2]float64, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		u := 1 - t
		x := u*u*u*p0[0] + 3*u*u*t*p1[0] + 3*u*t*t*p2[0] + t*t*t*p3[0]
		y := u*u*u*p0[1] + 3*u*u*t*p1[1] + 3*u*t*t*p2[1] + t*t*t*p3[1]
		pts = append(pts, [2]float64{x, y})
	}
	return pts
}

func drawPolylineOnGrid(grid []byte, w, h int, pts [][2]float64, toPx func(float64, float64) (float64, float64), code byte) {
	for i := 0; i+1 < len(pts); i++ {
		x0, y0 := toPx(pts[i][0], pts[i][1])
		x1, y1 := toPx(pts[i+1][0], pts[i+1][1])
		steps := int(math.Ceil(math.Hypot(x1-x0, y1-y0)*1.5)) + 1
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			px := int(math.Round(x0 + (x1-x0)*t))
			py := int(math.Round(y0 + (y1-y0)*t))
			if px >= 1 && px < w-1 && py >= 1 && py < h-1 {
				if grid[py*w+px] < 31 || grid[py*w+px] == MAP_BORDER || grid[py*w+px] == MAP_STIPPLE {
					grid[py*w+px] = code
				}
			}
		}
	}
}

func pointInPolyF(px, py float64, poly [][2]float64) bool {
	inside := false
	n := len(poly)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		xi, yi := poly[i][0], poly[i][1]
		xj, yj := poly[j][0], poly[j][1]
		if ((yi > py) != (yj > py)) && (px < (xj-xi)*(py-yi)/(yj-yi+1e-12)+xi) {
			inside = !inside
		}
	}
	return inside
}

func buildDynamicMap(w, h int) []byte {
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
		mass byte
	}{
		{[]mPt{{288, 256}, {302, 254}, {306, 264}, {292, 268}}, 1},
		{[]mPt{{284, 356}, {298, 358}, {294, 370}, {280, 366}}, 1},
		{[]mPt{{260, 398}, {274, 402}, {268, 414}, {256, 408}}, 1},
		{[]mPt{{162, 358}, {176, 356}, {178, 368}, {164, 370}}, 1},
		{[]mPt{{198, 226}, {210, 224}, {212, 234}, {200, 236}}, 1},
		{[]mPt{{354, 634}, {368, 632}, {370, 644}, {356, 646}}, 2},
		{[]mPt{{340, 654}, {352, 654}, {352, 664}, {340, 664}}, 2},
		{[]mPt{{1054, 344}, {1072, 340}, {1076, 354}, {1058, 356}}, 3},
	}

	toPxPoly := func(pts []mPt) []mPt {
		out := make([]mPt, len(pts))
		for i, p := range pts {
			px, py := toPx(p.x, p.y)
			out[i] = mPt{px, py}
		}
		return out
	}

	landMask := make([]byte, w*h)
	rasterFillPoly(landMask, w, h, toPxPoly(buildOrganicPoly(mainlandCtrl, 2, 0.14, 7.0, 1, 101)), 3)
	rasterFillPoly(landMask, w, h, toPxPoly(buildOrganicPoly(thalassosCtrl, 2, 0.14, 5.0, 1, 202)), 1)
	rasterFillPoly(landMask, w, h, toPxPoly(buildOrganicPoly(ostrakonCtrl, 2, 0.12, 4.0, 1, 303)), 1)
	rasterFillPoly(landMask, w, h, toPxPoly(buildOrganicPoly(qartCtrl, 2, 0.14, 5.0, 1, 404)), 2)
	for idx, isl := range minorIslandsCtrl {
		rasterFillPoly(landMask, w, h, toPxPoly(buildOrganicPoly(isl.pts, 1, 0.10, 2.0, 1, 500+idx)), isl.mass)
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

	grid := make([]byte, w*h)
	for i := range grid {
		grid[i] = MAP_SEA
	}
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			if landMask[y*w+x] != 0 {
				continue
			}
			near := false
			for dy := -2; dy <= 2 && !near; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if dx*dx+dy*dy <= 5 {
						nx, ny := x+dx, y+dy
						if nx >= 0 && nx < w && ny >= 0 && ny < h && landMask[ny*w+nx] != 0 {
							near = true
							break
						}
					}
				}
			}
			if near {
				grid[y*w+x] = MAP_SHALLOW
			} else if (y%24 == 0 && x%3 == 0) || (x%32 == 0 && y%3 == 0) {
				grid[y*w+x] = MAP_GRID
			}
		}
	}

	var prvX, prvY [31]int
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
		prvX[pid] = int(math.Round(cx / float64(len(pts))))
		prvY[pid] = int(math.Round(cy / float64(len(pts))))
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
				dx := float64(x - prvX[pid])
				dy := float64(y - prvY[pid])
				d := dx*dx + dy*dy
				if d < bestD {
					bestD = d
					bestPid = byte(pid)
				}
			}
			grid[y*w+x] = bestPid
		}
	}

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
				grid[y*w+x] = MAP_STIPPLE
			}
		}
	}

	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{588, 152}, [2]float64{578, 182}, [2]float64{562, 204}, [2]float64{556, 232}, 20), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{556, 232}, [2]float64{548, 268}, [2]float64{564, 298}, [2]float64{558, 332}, 24), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{558, 332}, [2]float64{552, 368}, [2]float64{594, 402}, [2]float64{628, 438}, 24), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{628, 438}, [2]float64{660, 472}, [2]float64{682, 502}, [2]float64{692, 538}, 24), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{692, 538}, [2]float64{698, 564}, [2]float64{704, 580}, [2]float64{706, 592}, 14), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{706, 592}, [2]float64{690, 608}, [2]float64{674, 624}, [2]float64{662, 642}, 14), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{706, 592}, [2]float64{714, 610}, [2]float64{720, 628}, [2]float64{724, 646}, 14), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{706, 592}, [2]float64{724, 608}, [2]float64{740, 626}, [2]float64{752, 642}, 14), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{492, 166}, [2]float64{508, 192}, [2]float64{530, 214}, [2]float64{556, 232}, 16), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{404, 214}, [2]float64{426, 202}, [2]float64{446, 196}, [2]float64{460, 152}, 16), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{756, 226}, [2]float64{792, 266}, [2]float64{836, 310}, [2]float64{886, 336}, 24), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{886, 336}, [2]float64{932, 352}, [2]float64{974, 348}, [2]float64{1012, 344}, 20), toPx, MAP_RIVER)
	drawPolylineOnGrid(grid, w, h, evalCubic([2]float64{476, 492}, [2]float64{470, 516}, [2]float64{462, 544}, [2]float64{444, 610}, 18), toPx, MAP_RIVER)

	mtns := [][2]float64{
		{586, 150}, {622, 152}, {662, 150}, {702, 156}, {740, 168},
		{448, 460}, {484, 452}, {556, 456}, {418, 512}, {562, 512}, {546, 566}, {496, 594},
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

	for x := 0; x < w; x++ {
		grid[x] = MAP_FRAME
		grid[(h-1)*w+x] = MAP_FRAME
	}
	for y := 0; y < h; y++ {
		grid[y*w] = MAP_FRAME
		grid[y*w+(w-1)] = MAP_FRAME
	}
	return grid
}

type c3xEntry struct {
	id      uint16
	name    string
	w, h    uint16
	flags   byte // 0 = CoCo 3 4bpp packed-nibble RLE + 2x16 GIME palettes, 1 = dynamic map byte RLE
	palTop  [16]uint8
	palBot  [16]uint8
	data    []byte
	preview *image.RGBA
}

func split32PreviewRGBA(pix []byte, palTop, palBot [16]uint8, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	split := h / 2
	for y := 0; y < h; y++ {
		pal := palTop
		if y >= split {
			pal = palBot
		}
		for x := 0; x < w; x++ {
			r, g, b := gime6ToRGB(pal[pix[y*w+x]&15])
			img.SetRGBA(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 0xFF})
		}
	}
	return img
}

func mapPreviewRGBA(pix []byte, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := pix[y*w+x]
			var idx int
			switch {
			case v < 31:
				switch game.KalyriaProvinces[v].InitialOwner {
				case "thalassos":
					idx = 9
				case "orestia":
					idx = 10
				case "kratos":
					idx = 11
				case "ardasha":
					idx = 12
				case "qart_melqart":
					idx = 13
				case "veldria":
					idx = 14
				default:
					idx = 15
				}
			case v == MAP_SEA:
				idx = 0
			case v == MAP_SHALLOW:
				idx = 1
			case v == MAP_GRID:
				idx = 2
			case v == MAP_RIVER:
				idx = 3
			case v == MAP_MTN:
				idx = 5
			case v == MAP_FRAME:
				idx = 6
			default:
				idx = 4
			}
			r, g, b := gime6ToRGB(cocoMapPal[idx])
			img.SetRGBA(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 0xFF})
		}
	}
	return img
}

func main() {
	outC3x := flag.String("out", "retro/coco3/KALYRIA.C3X", "output CoCo 3 32-color split-band packfile")
	previewDir := flag.String("preview", "", "optional directory to write CoCo 3 contact sheet PNG")
	flag.Parse()

	initCoCoMapPal()
	var entries []c3xEntry

	addSplit32 := func(id uint16, name string, img *image.RGBA) {
		pix, palTop, palBot := quantizeSplit32(img)
		rle := encodeCoCo4bppRLE(pix, img.Bounds().Dx(), img.Bounds().Dy())
		entries = append(entries, c3xEntry{
			id: id, name: name, w: uint16(img.Bounds().Dx()), h: uint16(img.Bounds().Dy()),
			flags: 0, palTop: palTop, palBot: palBot, data: rle,
			preview: split32PreviewRGBA(pix, palTop, palBot, img.Bounds().Dx(), img.Bounds().Dy()),
		})
	}

	titleImg, err := buildTitleImage()
	if err != nil {
		panic(err)
	}
	addSplit32(0, "title", titleImg)

	mapGrid := buildDynamicMap(320, 160)
	entries = append(entries, c3xEntry{
		id: 1, name: "map_dynamic", w: 320, h: 160, flags: 1,
		palTop: cocoMapPal, palBot: cocoMapPal, data: encodeByteRLE(mapGrid, 320, 160),
		preview: mapPreviewRGBA(mapGrid, 320, 160),
	})

	nations := []string{"thalassos", "orestia", "kratos", "ardasha", "qart_melqart", "veldria", "solyma"}
	for i, nid := range nations {
		pros := art.City{
			Nation: nid, Name: nid,
			Works: 82, Peak: 82, Walls: 70, Temples: 80, GreatTemples: 2,
			Ships: 28, People: 1900, Soil: 82, Forests: 70, Order: 80,
			Festival: false, Rites: true, Grain: 0.85,
		}
		img, err := renderFriezeSVG(pros.SVG(), 320, 112, 0.03)
		if err != nil {
			panic(err)
		}
		addSplit32(uint16(2+i), "city_good_"+nid, img)

		decl := art.City{
			Nation: nid, Name: nid,
			Works: 34, Peak: 84, Walls: 28, Temples: 40, GreatTemples: 0,
			Ships: 6, People: 900, Soil: 35, Forests: 22, Order: 38,
			Festival: false, Rites: false, Grain: 0.20,
		}
		img2, err := renderFriezeSVG(decl.SVG(), 320, 112, 0.03)
		if err != nil {
			panic(err)
		}
		addSplit32(uint16(9+i), "city_ruin_"+nid, img2)
	}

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
		img, err := renderFriezeSVG(b.SVG(), 320, 112, 0.04)
		if err != nil {
			panic(err)
		}
		addSplit32(uint16(16+i), "battle_"+bs.terrain, img)
	}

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
		img, err := renderFriezeSVG(sp.pic.SVG(), 320, 112, 0.03)
		if err != nil {
			panic(err)
		}
		addSplit32(uint16(22+i), sp.name, img)
	}

	// Write KALYRIA.C3X (Big-Endian 6809 format):
	//   Header (8B): "KC3X", uint16 ver=1, uint16 count=N
	//   Dir (N*16B): uint16 id, uint16 w, uint16 h, byte flags, byte splitY(56), uint32 off, uint32 len
	//   Each payload: 16B palTop + 16B palBot (32B native GIME RGB bytes) + PackBits RLE stream
	if err := os.MkdirAll(filepath.Dir(*outC3x), 0755); err != nil {
		panic(err)
	}
	var buf bytes.Buffer
	buf.WriteString("KC3X")
	binary.Write(&buf, binary.BigEndian, uint16(1))
	binary.Write(&buf, binary.BigEndian, uint16(len(entries)))

	dirStart := buf.Len()
	for range entries {
		buf.Write(make([]byte, 16))
	}

	dirBytes := make([]byte, len(entries)*16)
	for i, e := range entries {
		off := uint32(buf.Len())
		buf.Write(e.palTop[:])
		buf.Write(e.palBot[:])
		buf.Write(e.data)
		totalLen := uint32(32 + len(e.data))

		d := dirBytes[i*16 : (i+1)*16]
		binary.BigEndian.PutUint16(d[0:2], e.id)
		binary.BigEndian.PutUint16(d[2:4], e.w)
		binary.BigEndian.PutUint16(d[4:6], e.h)
		d[6] = e.flags
		d[7] = 56
		binary.BigEndian.PutUint32(d[8:12], off)
		binary.BigEndian.PutUint32(d[12:16], totalLen)
	}
	outBytes := buf.Bytes()
	copy(outBytes[dirStart:dirStart+len(dirBytes)], dirBytes)
	if err := os.WriteFile(*outC3x, outBytes, 0644); err != nil {
		panic(err)
	}

	fmt.Printf("mkcoco3gfx: wrote %s (%d entries, %d bytes / %.1f KB)\n",
		*outC3x, len(entries), len(outBytes), float64(len(outBytes))/1024.0)

	if *previewDir != "" {
		if err := os.MkdirAll(*previewDir, 0755); err != nil {
			panic(err)
		}
		sample := []int{0, 2, 5, 16, 21, 22, 24, 1}
		sheet := image.NewRGBA(image.Rect(0, 0, 320*2+12, 160*4+20))
		draw.Draw(sheet, sheet.Bounds(), &image.Uniform{color.RGBA{12, 18, 32, 255}}, image.Point{}, draw.Src)
		for k, idx := range sample {
			col := k % 2
			row := k / 2
			img := entries[idx].preview
			ox := 4 + col*324
			oy := 4 + row*164
			draw.Draw(sheet, image.Rect(ox, oy, ox+img.Bounds().Dx(), oy+img.Bounds().Dy()), img, image.Point{}, draw.Src)
		}
		f, err := os.Create(filepath.Join(*previewDir, "coco3_split32_sheet.png"))
		if err != nil {
			panic(err)
		}
		defer f.Close()
		png.Encode(f, sheet)
	}
}
