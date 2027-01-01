// mkamigagfx renders Kalyria's procedural classical art and dynamic 31-province map into a
// native Commodore Amiga OCS/ECS 64-color Extra Half-Brite (EHB) planar RLE packfile
// (KALYRIA.AGX) with per-scene optimal 32-color 12-bit OCS palettes (0x0RGB -> 64 colors).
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

// Perceptual redmean color distance squared.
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

func clamp4(v int) uint16 {
	if v < 0 {
		return 0
	}
	if v > 15 {
		return 15
	}
	return uint16(v)
}

func rgbToOCS12(r, g, b float64) uint16 {
	r4 := clamp4(int(math.Round(r / 17.0)))
	g4 := clamp4(int(math.Round(g / 17.0)))
	b4 := clamp4(int(math.Round(b / 17.0)))
	return (r4 << 8) | (g4 << 4) | b4
}

func ocs12ToRGB(c uint16) (float64, float64, float64) {
	r := float64(((c >> 8) & 0xF) * 17)
	g := float64(((c >> 4) & 0xF) * 17)
	b := float64((c & 0xF) * 17)
	return r, g, b
}

// expandEHB64 expands 32 12-bit OCS colors into all 64 EHB colors (indices 32..63 are half-bright).
func expandEHB64(pal32 [32]uint16) [64][3]float64 {
	var out [64][3]float64
	for i := 0; i < 32; i++ {
		r4 := (pal32[i] >> 8) & 0xF
		g4 := (pal32[i] >> 4) & 0xF
		b4 := pal32[i] & 0xF
		out[i] = [3]float64{float64(r4 * 17), float64(g4 * 17), float64(b4 * 17)}
		// Real Denise EHB hardware shifts each 4-bit DAC channel right by 1 bit.
		out[i+32] = [3]float64{float64((r4 >> 1) * 17), float64((g4 >> 1) * 17), float64((b4 >> 1) * 17)}
	}
	return out
}

type rgbSample struct {
	r, g, b float64
	weight  float64
}

// buildEHBPalette computes a near-optimal 32-color 12-bit OCS palette whose 64 EHB colors
// minimize perceptual error across img. Color 0 is fixed as deep ink (0x0111 -> EHB32 = 0x0000).
func buildEHBPalette(img *image.RGBA) [32]uint16 {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	// Collect unique 12-bit quantized color histogram (at most 4096 entries -> super fast!).
	hist := make(map[uint16]*rgbSample, 512)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(b.Min.X+x, b.Min.Y+y)
			key := rgbToOCS12(float64(c.R), float64(c.G), float64(c.B))
			s, ok := hist[key]
			if !ok {
				rr, gg, bb := ocs12ToRGB(key)
				hist[key] = &rgbSample{r: rr, g: gg, b: bb, weight: 1}
			} else {
				s.weight++
			}
		}
	}
	samples := make([]rgbSample, 0, len(hist))
	for _, s := range hist {
		samples = append(samples, *s)
	}
	sort.Slice(samples, func(i, j int) bool {
		if samples[i].weight != samples[j].weight {
			return samples[i].weight > samples[j].weight
		}
		return samples[i].r+samples[i].g+samples[i].b > samples[j].r+samples[j].g+samples[j].b
	})

	var pal [32]uint16
	pal[0] = 0x0111 // Deep charcoal ink; EHB index 32 = 0x0000 pure black

	// Deterministic EHB-aware farthest-point / weighted seeding for slots 1..31:
	// Prefer brighter colors as base seeds because their EHB halves automatically cover shadows!
	used := map[uint16]bool{pal[0]: true}
	for slot := 1; slot < 32; slot++ {
		ehb := expandEHB64(pal)
		bestScore := -1.0
		bestCode := uint16(0x0FFF)
		for _, s := range samples {
			// Skip if exact code already chosen
			code := rgbToOCS12(s.r, s.g, s.b)
			if used[code] {
				continue
			}
			// Distance to nearest already-covered color among slots 0..slot-1 AND their EHB halves!
			minD := 1e18
			for k := 0; k < slot; k++ {
				d1 := colorDistSq(s.r, s.g, s.b, ehb[k][0], ehb[k][1], ehb[k][2])
				if d1 < minD {
					minD = d1
				}
				d2 := colorDistSq(s.r, s.g, s.b, ehb[k+32][0], ehb[k+32][1], ehb[k+32][2])
				if d2 < minD {
					minD = d2
				}
			}
			// Bias slightly toward brighter candidates so EHB half-bright pairs cover shadows well
			lum := 0.299*s.r + 0.587*s.g + 0.114*s.b
			brightBoost := 1.0 + 0.35*(lum/255.0)
			score := minD * math.Pow(s.weight, 0.45) * brightBoost
			if score > bestScore {
				bestScore = score
				bestCode = code
			}
		}
		// If sample is very dark (all channels <= 7), consider promoting to 2x if it helps cover brighter tones?
		// Actually keep bestCode directly so exact dark hues aren't lost; k-means will refine!
		pal[slot] = bestCode
		used[bestCode] = true
	}

	// EHB-aware K-Means refinement (14 iterations):
	// Each sample maps to nearest of all 64 EHB colors; base slot i is updated via exact
	// least-squares over both bright (i) and half-bright (i+32) clusters!
	for iter := 0; iter < 14; iter++ {
		ehb := expandEHB64(pal)
		var sumR, sumG, sumB, sumW [32]float64
		for _, s := range samples {
			bestIdx := 0
			bestD := 1e18
			for k := 0; k < 64; k++ {
				d := colorDistSq(s.r, s.g, s.b, ehb[k][0], ehb[k][1], ehb[k][2])
				if d < bestD {
					bestD = d
					bestIdx = k
				}
			}
			base := bestIdx & 31
			if base == 0 {
				continue
			}
			if bestIdx < 32 {
				sumR[base] += s.r * s.weight
				sumG[base] += s.g * s.weight
				sumB[base] += s.b * s.weight
				sumW[base] += s.weight
			} else {
				// Half-bright match: target is 0.5*base ≈ s -> minimizes w*(0.5*base - s)^2
				// Derivative wrt base: 0.25*w*base = 0.5*w*s
				sumR[base] += 0.5 * s.r * s.weight
				sumG[base] += 0.5 * s.g * s.weight
				sumB[base] += 0.5 * s.b * s.weight
				sumW[base] += 0.25 * s.weight
			}
		}
		changed := false
		for i := 1; i < 32; i++ {
			if sumW[i] > 0 {
				nr := clamp255(sumR[i] / sumW[i])
				ng := clamp255(sumG[i] / sumW[i])
				nb := clamp255(sumB[i] / sumW[i])
				nc := rgbToOCS12(nr, ng, nb)
				if nc != pal[i] {
					pal[i] = nc
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}

	// Sort slots 1..31 by luminance for clean visual palette layout (keeps slot 0 = ink).
	sub := pal[1:]
	sort.Slice(sub, func(i, j int) bool {
		r1, g1, b1 := ocs12ToRGB(sub[i])
		r2, g2, b2 := ocs12ToRGB(sub[j])
		l1 := 0.299*r1 + 0.587*g1 + 0.114*b1
		l2 := 0.299*r2 + 0.587*g2 + 0.114*b2
		return l1 < l2
	})
	return pal
}

var bayer4 = [4][4]float64{
	{-7.5, 0.5, -5.5, 2.5},
	{4.5, -3.5, 6.5, -1.5},
	{-4.5, 3.5, -6.5, 1.5},
	{7.5, -0.5, 5.5, -2.5},
}

// quantizeEHB64 maps RGBA pixels to 6-bit EHB indices (0..63) using gentle 4x4 ordered dithering.
func quantizeEHB64(img *image.RGBA, pal32 [32]uint16) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	ehb := expandEHB64(pal32)
	out := make([]byte, w*h)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(b.Min.X+x, b.Min.Y+y)
			r, g, bl := float64(c.R), float64(c.G), float64(c.B)
			lum := 0.299*r + 0.587*g + 0.114*bl
			if lum < 10 {
				out[y*w+x] = 32 // EHB pure black 0x0000
				continue
			}
			// Subtle Bayer dither (amplitude ~10 RGB levels -> silky gradients on 4-bit Amiga DAC!)
			dith := bayer4[y&3][x&3] * 1.15
			dr := clamp255(r + dith)
			dg := clamp255(g + dith)
			db := clamp255(bl + dith)

			bestIdx := byte(0)
			bestD := 1e18
			for k := 0; k < 64; k++ {
				d := colorDistSq(dr, dg, db, ehb[k][0], ehb[k][1], ehb[k][2])
				if d < bestD {
					bestD = d
					bestIdx = byte(k)
				}
			}
			out[y*w+x] = bestIdx
		}
	}
	return out
}

// encodePlanarRLE6 converts chunky 6-bit pixels (0..63) into 6 native Amiga bitplanes
// (plane 0..5, MSB-first 8 pixels per byte) and PackBits-RLE compresses each plane.
// PackBits format (identical to IFF ILBM ByteRun1!):
//   - cmd >= 0x80: repeat (cmd & 0x7F) + 2 copies of nextByte (2..129 bytes)
//   - cmd <  0x80: copy   (cmd & 0x7F) + 1 literal bytes (1..128 bytes)
func encodePlanarRLE6(pix []byte, w, h int) []byte {
	rowBytes := w / 8
	planeBuf := make([]byte, rowBytes*h)
	var out bytes.Buffer

	for plane := 0; plane < 6; plane++ {
		mask := byte(1 << uint(plane))
		for y := 0; y < h; y++ {
			srcRow := pix[y*w : (y+1)*w]
			dstRow := planeBuf[y*rowBytes : (y+1)*rowBytes]
			for xb := 0; xb < rowBytes; xb++ {
				var v byte
				base := xb * 8
				if (srcRow[base+0] & mask) != 0 {
					v |= 0x80
				}
				if (srcRow[base+1] & mask) != 0 {
					v |= 0x40
				}
				if (srcRow[base+2] & mask) != 0 {
					v |= 0x20
				}
				if (srcRow[base+3] & mask) != 0 {
					v |= 0x10
				}
				if (srcRow[base+4] & mask) != 0 {
					v |= 0x08
				}
				if (srcRow[base+5] & mask) != 0 {
					v |= 0x04
				}
				if (srcRow[base+6] & mask) != 0 {
					v |= 0x02
				}
				if (srcRow[base+7] & mask) != 0 {
					v |= 0x01
				}
				dstRow[xb] = v
			}
		}
		packBitsEncode(&out, planeBuf)
	}
	return out.Bytes()
}

func packBitsEncode(out *bytes.Buffer, data []byte) {
	n := len(data)
	i := 0
	for i < n {
		run := 1
		for i+run < n && run < 129 && data[i+run] == data[i] {
			run++
		}
		if run >= 3 {
			out.WriteByte(byte(0x80 | (run - 2)))
			out.WriteByte(data[i])
			i += run
			continue
		}
		start := i
		for i < n && (i-start) < 128 {
			r2 := 1
			for i+r2 < n && r2 < 3 && data[i+r2] == data[i] {
				r2++
			}
			if r2 >= 3 {
				break
			}
			i++
		}
		cnt := i - start
		out.WriteByte(byte(cnt - 1))
		out.Write(data[start:i])
	}
}

func encodeByteRLE(pix []byte, w, h int) []byte {
	var out bytes.Buffer
	for y := 0; y < h; y++ {
		packBitsEncode(&out, pix[y*w:(y+1)*w])
	}
	return out.Bytes()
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
	// Classical bronze-gold double border
	gold := color.RGBA{0xEE, 0xCC, 0x55, 0xFF}
	dark := color.RGBA{0x11, 0x11, 0x11, 0xFF}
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

// Semantic map codes (0..30 = provinces, 31..38 = rich Mediterranean cartographic elements)
const (
	MAP_SEA     = 31 // Deep Aegean blue
	MAP_BORDER  = 32 // Crisp dark coastline / border ink
	MAP_RIVER   = 33 // Bright cerulean river
	MAP_GRID    = 34 // Subtle nautical graticule
	MAP_FRAME   = 35 // Classical gold cartouche border
	MAP_MTN     = 36 // Mountain ridge shadow
	MAP_SHALLOW = 37 // Shallow coastal shelf turquoise glow!
	MAP_STIPPLE = 38 // Internal province boundary (subtle)
)

// Amiga Map 32-color OCS palette (used with EHB for 64 colors: 0..31 base, 32..63 half-bright shadows!)
// Indices:
//   0: Deep ink/coastline (0x0112)   -> EHB 32: pure black 0x0001
//   1: Deep Aegean Sea    (0x0136)   -> EHB 33: abyssal sea
//   2: Shallow Coast Sea  (0x0258)   -> EHB 34: mid sea
//   3: Nautical Grid      (0x0247)
//   4: River Cerulean     (0x049D)
//   5: Gold Frame         (0x0DA4)
//   6: Mountain Peak      (0x0BA9)   -> EHB 38: mountain shadow
//   7: Bright White Cap   (0x0FFE)
//   8: Crimson Arrow      (0x0E32)
//   9: Cyan Highlight     (0x05EF)
//  10..16: 7 Classical Realm Colors (base = sunlit territory, +32 = EHB half-bright shaded rim!)
//    10 Thalassos    (Aegean Teal    0x03BC)
//    11 Orestia      (Imperial Red   0x0D54)
//    12 Kratos       (Iron Slate     0x09AB)
//    13 Ardasha      (Royal Gold     0x0EC4)
//    14 Qart-Melqart (Tyrian Purple  0x0B5C)
//    15 Veldria      (Forest Emerald 0x04B5)
//    16 Solyma       (Saffron Ochre  0x0C84)
var amigaMapPal = [32]uint16{
	0x0112, 0x0136, 0x0258, 0x0247, 0x049D, 0x0DA4, 0x0BA9, 0x0FFE,
	0x0E32, 0x05EF,
	0x03BC, 0x0D54, 0x09AB, 0x0EC4, 0x0B5C, 0x04B5, 0x0C84,
	// 17..31 extra warm parchment/relief tones
	0x0567, 0x0789, 0x0987, 0x0BA8, 0x0DC9, 0x0EDB, 0x0479, 0x0368,
	0x0643, 0x0854, 0x0A75, 0x07A6, 0x0B44, 0x0D93, 0x0FFF,
}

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
				if grid[py*w+px] < 31 || grid[py*w+px] == MAP_BORDER || grid[py*w+px] == MAP_STIPPLE {
					grid[py*w+px] = code
				}
			}
		}
	}
}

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
	// Bathymetric coastal shelf glow (3px radius around land in open sea!)
	for y := 3; y < h-3; y++ {
		for x := 3; x < w-3; x++ {
			if landMask[y*w+x] != 0 {
				continue
			}
			near := false
			for dy := -3; dy <= 3 && !near; dy++ {
				for dx := -3; dx <= 3; dx++ {
					if dx*dx+dy*dy <= 10 && landMask[(y+dy)*w+(x+dx)] != 0 {
						near = true
						break
					}
				}
			}
			if near {
				grid[y*w+x] = MAP_SHALLOW
			}
		}
	}
	// Subtle nautical graticule over deep sea
	for gx := 53; gx < w-4; gx += 53 {
		for y := 3; y < h-3; y += 3 {
			if grid[y*w+gx] == MAP_SEA {
				grid[y*w+gx] = MAP_GRID
			}
		}
	}
	for gy := 32; gy < h-4; gy += 32 {
		for x := 3; x < w-3; x += 3 {
			if grid[gy*w+x] == MAP_SEA {
				grid[gy*w+x] = MAP_GRID
			}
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

	capCoords := [7][2]float64{
		{254, 334}, {556, 330}, {466, 534}, {886, 338},
		{264, 616}, {462, 186}, {690, 536},
	}
	for i, cc := range capCoords {
		px, py := toPx(cc[0], cc[1])
		geo.capX[i] = int(math.Round(px))
		geo.capY[i] = int(math.Round(py))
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
	return grid, geo
}

type agxEntry struct {
	id      uint16
	name    string
	w, h    uint16
	flags   byte // 0 = 6-plane EHB planar RLE, 1 = dynamic semantic map byte RLE
	pal     [32]uint16
	data    []byte
	preview *image.RGBA
}

func ehbToPreviewRGBA(pix []byte, pal32 [32]uint16, w, h int) *image.RGBA {
	ehb := expandEHB64(pal32)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := ehb[pix[y*w+x]&63]
			img.SetRGBA(x, y, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 0xFF})
		}
	}
	return img
}

func mapToPreviewRGBA(pix []byte, w, h int, geo mapGeo) *image.RGBA {
	ehb := expandEHB64(amigaMapPal)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := pix[y*w+x]
			var idx int
			switch {
			case v < 31:
				owner := game.KalyriaProvinces[v].InitialOwner
				switch owner {
				case "thalassos":
					idx = 10
				case "orestia":
					idx = 11
				case "kratos":
					idx = 12
				case "ardasha":
					idx = 13
				case "qart_melqart":
					idx = 14
				case "veldria":
					idx = 15
				default:
					idx = 16
				}
				// Subtle EHB half-bright topographic drop-shadow on SE coastal rims!
				if y > 0 && x > 0 && pix[(y-1)*w+(x-1)] == MAP_BORDER {
					idx += 32
				}
			case v == MAP_SEA:
				idx = 1
			case v == MAP_SHALLOW:
				idx = 2
			case v == MAP_GRID:
				idx = 3
			case v == MAP_RIVER:
				idx = 4
			case v == MAP_FRAME:
				idx = 5
			case v == MAP_MTN:
				idx = 6 + 32
			case v == MAP_STIPPLE:
				idx = 0
			default:
				idx = 32 // pure black coastline
			}
			c := ehb[idx]
			img.SetRGBA(x, y, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 0xFF})
		}
	}
	for i := 0; i < 7; i++ {
		cx, cy := geo.capX[i], geo.capY[i]
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if dx*dx+dy*dy <= 5 {
					col := color.RGBA{0x11, 0x11, 0x22, 0xFF}
					if dx*dx+dy*dy <= 2 {
						col = color.RGBA{0xFF, 0xFF, 0xEE, 0xFF}
					}
					img.SetRGBA(cx+dx, cy+dy, col)
				}
			}
		}
	}
	return img
}

func saveContactSheet(entries []agxEntry, outPath string) error {
	cols := 3
	cellW, cellH := 328, 124
	rows := (len(entries) + cols - 1) / cols
	sheet := image.NewRGBA(image.Rect(0, 0, cols*cellW+8, rows*cellH+8))
	draw.Draw(sheet, sheet.Bounds(), &image.Uniform{color.RGBA{0x14, 0x16, 0x1C, 0xFF}}, image.Point{}, draw.Src)
	for i, e := range entries {
		cx := (i % cols) * cellW + 4
		cy := (i / cols) * cellH + 4
		src := e.preview
		sb := src.Bounds()
		for y := 0; y < sb.Dy() && y < cellH-4; y++ {
			for x := 0; x < sb.Dx() && x < cellW-4; x++ {
				sheet.SetRGBA(cx+x, cy+y, src.RGBAAt(x, y))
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
	outAgx := flag.String("out", "retro/amiga/KALYRIA.AGX", "output KALYRIA.AGX path")
	previewDir := flag.String("preview", "", "optional directory to save PNG previews")
	flag.Parse()

	var entries []agxEntry
	addEHB := func(id uint16, name string, img *image.RGBA) {
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		pal := buildEHBPalette(img)
		pix := quantizeEHB64(img, pal)
		rle := encodePlanarRLE6(pix, w, h)
		entries = append(entries, agxEntry{
			id: id, name: name, w: uint16(w), h: uint16(h), flags: 0,
			pal: pal, data: rle, preview: ehbToPreviewRGBA(pix, pal, w, h),
		})
	}

	// 0: Title Banner (320x112)
	titleImg, err := buildTitleImage()
	if err != nil {
		panic(err)
	}
	addEHB(0, "title", titleImg)

	// 1: Dynamic Province Map (320x160, Flags=1)
	mapGrid, geo := buildDynamicMap(320, 160)
	mapRLE := encodeByteRLE(mapGrid, 320, 160)
	entries = append(entries, agxEntry{
		id: 1, name: "map_dynamic", w: 320, h: 160, flags: 1,
		pal: amigaMapPal, data: mapRLE, preview: mapToPreviewRGBA(mapGrid, 320, 160, geo),
	})

	// 2..8: Prosperous Cities (320x112 — taller than DOS's 104 to fill full 112px EHB top pane!)
	// 9..15: Declining/Ruined Cities (320x112)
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
		addEHB(uint16(2+i), "city_good_"+nid, img)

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
		addEHB(uint16(9+i), "city_ruin_"+nid, img2)
	}

	// 16..21: 6 Battle Terrains (320x112)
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
		addEHB(uint16(16+i), "battle_"+bs.terrain, img)
	}

	// 22..26: 5 Scenes of State & Campaign (320x112)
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
		addEHB(uint16(22+i), sp.name, img)
	}

	// Write KALYRIA.AGX (BIG-ENDIAN native 68000 format!):
	//   Header (8B): "KAGX", uint16 ver=1, uint16 count=N
	//   Dir (N*16B): uint16 id, uint16 w, uint16 h, byte flags, byte planes(6), uint32 off, uint32 len
	//   Each payload: 32 x uint16 big-endian 12-bit OCS palette (64 bytes) followed by RLE stream!
	if err := os.MkdirAll(filepath.Dir(*outAgx), 0755); err != nil {
		panic(err)
	}
	var buf bytes.Buffer
	buf.WriteString("KAGX")
	_ = binary.Write(&buf, binary.BigEndian, uint16(1))
	_ = binary.Write(&buf, binary.BigEndian, uint16(len(entries)))

	dataOff := uint32(8 + len(entries)*16)
	for _, e := range entries {
		payloadLen := uint32(64 + len(e.data))
		_ = binary.Write(&buf, binary.BigEndian, e.id)
		_ = binary.Write(&buf, binary.BigEndian, e.w)
		_ = binary.Write(&buf, binary.BigEndian, e.h)
		buf.WriteByte(e.flags)
		buf.WriteByte(6)
		_ = binary.Write(&buf, binary.BigEndian, dataOff)
		_ = binary.Write(&buf, binary.BigEndian, payloadLen)
		dataOff += payloadLen
	}
	for _, e := range entries {
		for c := 0; c < 32; c++ {
			_ = binary.Write(&buf, binary.BigEndian, e.pal[c])
		}
		buf.Write(e.data)
	}
	if err := os.WriteFile(*outAgx, buf.Bytes(), 0644); err != nil {
		panic(err)
	}

	fmt.Printf("mkamigagfx: wrote %d EHB64 images -> %s (%d bytes, %.1f KB)\n",
		len(entries), *outAgx, buf.Len(), float64(buf.Len())/1024.0)
	for _, e := range entries {
		raw := int(e.w) * int(e.h) * 6 / 8
		if e.flags == 1 {
			raw = int(e.w) * int(e.h)
		}
		fmt.Printf("  [%2d] %-18s %dx%d f=%d  %5d B (%.1f%% of raw)\n",
			e.id, e.name, e.w, e.h, e.flags, len(e.data)+64, 100.0*float64(len(e.data)+64)/float64(raw))
	}

	if *previewDir != "" {
		_ = os.MkdirAll(*previewDir, 0755)
		if err := saveContactSheet(entries, filepath.Join(*previewDir, "amiga_ehb64_sheet.png")); err != nil {
			panic(err)
		}
		for _, idx := range []int{0, 1, 2, 3, 16, 21, 24} {
			f, err := os.Create(filepath.Join(*previewDir, fmt.Sprintf("%02d_%s.png", idx, entries[idx].name)))
			if err == nil {
				_ = png.Encode(f, entries[idx].preview)
				_ = f.Close()
			}
		}
		fmt.Printf("mkamigagfx: wrote previews to %s\n", *previewDir)
	}
}
