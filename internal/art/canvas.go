// Package art draws the pictures of Kalyria: battles, cities and scenes of office, each in the manner
// of an ancient tradition that suits the realm that would have made it. Everything is drawn from
// scratch as SVG, and every picture comes with a description in words of what it shows, for those who
// cannot see it and for the terminal.
package art

import (
	"fmt"
	"math"
	"strings"
)

type pt struct{ x, y float64 }

// canvas collects the drawing. Colours are asked for by role ("skin", "metal", "red") and answered by
// the style, so that one drawing of a soldier serves a vase, a mosaic and a glazed brick wall.
type canvas struct {
	strings.Builder
	st *style
}

func (c *canvas) col(role string) string {
	if v, ok := c.st.pal[role]; ok {
		return v
	}
	return role // already a colour
}

func (c *canvas) f(format string, args ...any) { fmt.Fprintf(&c.Builder, format, args...) }

// shape draws one path with a fill and the style's outline.
func (c *canvas) shape(d, fill string) {
	c.f(`<path d="%s" fill="%s" stroke="%s" stroke-width="%.2f" stroke-linejoin="round"/>`, d, c.col(fill), c.col("line"), c.st.line)
}

// plain draws a path with a fill and no outline.
func (c *canvas) plain(d, fill string) { c.f(`<path d="%s" fill="%s"/>`, d, c.col(fill)) }

// stroke draws an open line.
func (c *canvas) stroke(d, colour string, w float64) {
	c.f(`<path d="%s" fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round"/>`, d, c.col(colour), w)
}

// joined draws several overlapping parts as one body: outlined together, with no lines at the joints.
func (c *canvas) joined(fill string, parts ...string) {
	d := strings.Join(parts, " ")
	c.f(`<path d="%s" fill="%s" stroke="%s" stroke-width="%.2f" stroke-linejoin="round"/>`, d, c.col(fill), c.col("line"), c.st.line*2)
	c.plain(d, fill)
}

// at draws within a frame moved to x, y and scaled; a negative sx faces the figure the other way.
func (c *canvas) at(x, y, sx, sy float64, draw func()) {
	c.f(`<g transform="translate(%.1f %.1f) scale(%.3f %.3f)">`, x, y, sx, sy)
	draw()
	c.WriteString(`</g>`)
}

func (c *canvas) turned(x, y, deg float64, draw func()) {
	c.f(`<g transform="translate(%.1f %.1f) rotate(%.1f)">`, x, y, deg)
	draw()
	c.WriteString(`</g>`)
}

// ---------- Paths ----------

func poly(pts ...float64) string {
	var b strings.Builder
	for i := 0; i+1 < len(pts); i += 2 {
		op := "L"
		if i == 0 {
			op = "M"
		}
		fmt.Fprintf(&b, "%s%.1f %.1f", op, pts[i], pts[i+1])
	}
	return b.String() + "Z"
}

func rect(x, y, w, h float64) string { return poly(x, y, x+w, y, x+w, y+h, x, y+h) }

func ell(cx, cy, rx, ry float64) string {
	return fmt.Sprintf("M%.1f %.1fa%.1f %.1f 0 1 0 %.1f 0a%.1f %.1f 0 1 0 %.1f 0Z", cx-rx, cy, rx, ry, 2*rx, rx, ry, -2*rx)
}

func line(pts ...float64) string { return strings.TrimSuffix(poly(pts...), "Z") }

// limb is a tapering rounded bar from a (radius ra) to b (radius rb).
func limb(a pt, ra float64, b pt, rb float64) string {
	d := math.Hypot(b.x-a.x, b.y-a.y)
	if d < 0.01 {
		return ell(a.x, a.y, ra, ra)
	}
	nx, ny := -(b.y-a.y)/d, (b.x-a.x)/d
	return fmt.Sprintf("M%.1f %.1fL%.1f %.1fA%.1f %.1f 0 0 0 %.1f %.1fL%.1f %.1fA%.1f %.1f 0 0 0 %.1f %.1fZ",
		a.x+nx*ra, a.y+ny*ra, b.x+nx*rb, b.y+ny*rb, rb, rb, b.x-nx*rb, b.y-ny*rb,
		a.x-nx*ra, a.y-ny*ra, ra, ra, a.x+nx*ra, a.y+ny*ra)
}

// swing is the point r away from p at an angle: 0 hangs straight down, 90 points forward.
func swing(p pt, deg, r float64) pt {
	a := deg * math.Pi / 180
	return pt{p.x + math.Sin(a)*r, p.y + math.Cos(a)*r}
}

// dice is a small repeatable source of variety, so that the same scene is always drawn the same.
type dice struct{ s uint64 }

func newDice(seed string) *dice {
	h := uint64(1469598103934665603)
	for i := 0; i < len(seed); i++ {
		h = (h ^ uint64(seed[i])) * 1099511628211
	}
	return &dice{h}
}

func (d *dice) f() float64 {
	d.s ^= d.s << 13
	d.s ^= d.s >> 7
	d.s ^= d.s << 17
	return float64(d.s%100000) / 100000
}

func (d *dice) between(a, b float64) float64 { return a + (b-a)*d.f() }
