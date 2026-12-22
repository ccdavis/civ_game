package art

import (
	"fmt"
	"math"
)

// treeOf is the tree that stands for each country.
var treeOf = map[string]string{"thalassos": "pine", "orestia": "cypress", "kratos": "pine", "ardasha": "cypress", "qart_melqart": "palm", "veldria": "oak", "solyma": "palm"}

// tree draws a tree about 60 units high standing on x, y.
func (c *canvas) tree(kind string, x, y, s float64) {
	c.at(x, y, s, s, func() {
		switch kind {
		case "cypress":
			c.stroke(line(0, 0, 0, -10), "trunk", 3)
			c.shape("M0-64C8-44 9-20 5-8C2-5-2-5-5-8C-9-20-8-44 0-64Z", "foliage")
			c.stroke("M0-52V-12M-3-36L0-30L3-38M-4-22L0-16L4-24", "line", 0.6)
		case "palm":
			c.stroke("M0 0C2-14-1-26 1-42", "trunk", 4)
			c.stroke("M-2-6h5M-2-13h5M-3-20h5M-3-27h5M-2-34h5", "line", 0.7)
			for _, a := range []float64{-100, -62, -24, 24, 62, 100} {
				c.f(`<path d="M0 0C6-8 7-18 2-27C-3-18-5-8 0 0Z" transform="translate(1 -42) rotate(%.0f)" fill="%s" stroke="%s" stroke-width="0.7"/>`, a, c.col("foliage"), c.col("line"))
			}
			c.plain(ell(-3, -38, 2.4, 2.8), "red")
			c.plain(ell(4, -38, 2.4, 2.8), "red")
		case "pine":
			c.stroke("M0 0C-2-14 3-24 0-38M0-24L-9-34M1-28L10-38", "trunk", 3)
			c.shape("M-20-34C-22-42-12-46-8-44C-6-52 6-52 9-46C16-50 24-42 20-36C12-32-12-31-20-34Z", "foliage")
			c.shape("M-9-46C-10-54-2-58 3-55C9-56 12-50 9-47C4-45-5-44-9-46Z", "foliage")
		case "oak":
			c.stroke("M0 0C2-10-2-18 0-28M0-18L-9-28M0-20L9-30", "trunk", 4)
			c.shape("M-20-28C-26-34-20-43-13-42C-13-52 0-56 5-50C14-54 22-45 18-39C25-35 20-26 13-27C6-22-12-22-20-28Z", "foliage")
			c.stroke("M-12-34c3-3 6-2 7 1M1-42c3-3 6-2 7 1M6-31c2-2 5-2 6 0", "line", 0.7)
		default: // olive
			c.stroke("M0 0C-4-8 3-12 0-20M0-14L8-24M0-16L-8-25", "trunk", 4)
			c.shape("M-17-22C-20-32-8-38-2-34C6-40 18-33 16-24C10-18-10-17-17-22Z", "foliage")
		}
	})
}

func (c *canvas) rock(x, y, s float64) {
	c.at(x, y, s, s, func() {
		c.shape("M-24 1C-27-10-19-17-13-15C-12-26 2-29 7-20C14-23 25-14 24 1Z", "stone")
		c.stroke("M-15-12C-10-10-8-4-9 0M7-18C4-12 9-7 8 0", "line", 0.8)
	})
}

func (c *canvas) bush(kind string, x, y, s float64) {
	c.at(x, y, s, s, func() {
		if kind == "palm" { // papyrus
			for _, a := range []float64{-24, -10, 3, 16, 28} {
				c.f(`<g transform="rotate(%.0f)"><path d="M0 0V-26" stroke="%s" stroke-width="1.8"/><path d="M-6-34Q0-28 6-34L2-25H-2Z" fill="%s" stroke="%s" stroke-width=".6"/></g>`, a, c.col("foliage"), c.col("foliage"), c.col("line"))
			}
			return
		}
		c.shape("M-21 1C-28-8-18-17-11-14C-8-24 6-23 8-15C16-20 26-9 20 1Z", "foliage")
		c.stroke("M-10-8c3-4 6-3 7 0M6-9c3-3 6-2 7 1", "line", 0.7)
	})
}

// hills draws a rolling skyline.
func (c *canvas) hills(w, base, height float64, fill string, d *dice, n int) {
	step := w / float64(n)
	s := fmt.Sprintf("M0 %.1f", base)
	for i := range n {
		x := float64(i) * step
		s += fmt.Sprintf("Q%.1f %.1f %.1f %.1f", x+step/2, base-height*d.between(1.1, 2), x+step, base-height*d.between(0, 0.25))
	}
	c.shape(s+fmt.Sprintf("V%.1fH0Z", base+60), fill)
}

func (c *canvas) waves(x, y, w, h float64) {
	c.plain(rect(x, y, w, h), "water")
	for r := 0; float64(r)*8+5 < h; r++ {
		yy := y + 5 + float64(r)*8
		s := fmt.Sprintf("M%.1f %.1f", x+2, yy)
		for i := 0; float64(i)*12+14 < w; i++ {
			s += "q3-4 6 0t6 0"
		}
		c.stroke(s, "water2", 1.4)
	}
}

func (c *canvas) dolphin(x, y, s float64) {
	c.at(x, y, s, s, func() {
		c.shape("M-18 4C-10-10 6-12 16-2L22 0L15 3C8 6-2 0-12 6L-18 13L-20 5L-26 2Z", "blue")
		c.shape("M0-8L-3-15L6-7.6Z", "blue")
		c.stroke("M-10 2C-2-3 6-1 14 1", "white", 1.6)
		c.plain(ell(12, -2.6, 1, 1), "line")
	})
}

// ship draws an oared warship with an eye at its prow, facing right, 90 units long.
func (c *canvas) ship(x, y, s float64, sail bool, sailCol string) {
	c.at(x, y, s, s, func() {
		if sail {
			c.stroke(line(0, -8, 0, -52), "wood", 2.4)
			c.shape("M-22-48C-14-46 14-46 22-48C26-38 25-26 21-17C10-21-10-21-21-17C-17-26-18-38-22-48Z", sailCol)
			c.stroke("M-7-47C-5-36-5-28-7-19M8-47C10-36 10-28 8-19M-20-34C-8-37 10-37 24-34", "line", 0.6)
		}
		for i := range 9 {
			ox := -30 + float64(i)*7
			c.stroke(line(ox, -4, ox-7, 9), "wood", 1.3)
		}
		c.shape("M-44-12C-52-20-50-32-40-32C-45-27-42-20-34-13H36C40-16 41-24 39-32L45-24C46-15 45-9 50-5L58-1L44 1C38 5-28 5-36 1C-41-3-42-8-44-12Z", "wood")
		c.stroke(line(-36, -9, 40, -9), "accent", 2.2)
		c.plain("M36-5q4-4 8 0q-4 3.4-8 0Z", "white")
		c.plain(ell(40, -5, 1.3, 1.3), "line")
		for i := range 5 {
			c.shape(ell(-24+float64(i)*12, -13, 4, 4), []string{"yellow", "white", "red"}[i%3])
		}
	})
}

// cliffs draws the walls of a pass at both ends of the picture.
func (c *canvas) cliffs(w, base float64) {
	for _, side := range []float64{1, -1} {
		x := 0.0
		if side < 0 {
			x = w
		}
		c.at(x, base, side, 1, func() {
			for i, f := range []string{"stone2", "stone"} {
				k := 1 - float64(i)*0.3
				c.shape(fmt.Sprintf("M0 4L0-136L%.0f-132L%.0f-112L%.0f-98L%.0f-74L%.0f-60L%.0f-30L%.0f 4Z", 210*k, 232*k, 190*k, 214*k, 168*k, 186*k, 150*k), f)
			}
			c.stroke("M10-112L60-104L92-110M14-82L74-76L112-84M8-50L52-44L100-52M20-22L70-18", "line", 1)
		})
		px := 190.0
		if side < 0 {
			px = w - 190
		}
		c.tree("pine", px, base-98, 0.5)
	}
}

func (c *canvas) wheat(x, y, s float64) {
	c.at(x, y, s, s, func() {
		for _, a := range []float64{-14, 0, 13} {
			c.f(`<g transform="rotate(%.0f)">`, a)
			c.stroke("M0 0V-13", "field", 1.2)
			c.plain("M0-22C2.6-18 2.6-14 0-12C-2.6-14-2.6-18 0-22Z", "field")
			c.WriteString("</g>")
		}
	})
}

// wall draws a stretch of city wall with towers, from x to x+w, standing on y.
func (c *canvas) wall(nation string, x, y, w, h float64, towers int) {
	fill := "wall2"
	if nation == "veldria" { // timber-laced ramparts
		c.shape(rect(x, y-h, w, h), "wood")
		for i := 0.0; i < w-4; i += 9 {
			c.shape(poly(x+i, y, x+i, y-h-4, x+i+4, y-h-10, x+i+8, y-h-4, x+i+8, y), "wood")
		}
		c.stroke(line(x, y-h*0.45, x+w, y-h*0.45), "line", 1.6)
	} else {
		c.shape(rect(x, y-h, w, h), fill)
		for i := 0; float64(i)*11+7 <= w; i++ {
			cx := x + float64(i)*11
			switch nation {
			case "ardasha", "solyma": // stepped battlements
				c.shape(poly(cx, y-h, cx, y-h-4, cx+2, y-h-4, cx+2, y-h-8, cx+6, y-h-8, cx+6, y-h-4, cx+8, y-h-4, cx+8, y-h), fill)
			default:
				c.shape(rect(cx, y-h-6, 7, 6), fill)
			}
		}
		for r := 1; float64(r)*9 < h; r++ {
			yy := y - float64(r)*9
			c.stroke(line(x, yy, x+w, yy), "line", 0.45)
			for i := 0; float64(i)*16+float64(r%2)*8 < w; i++ {
				bx := x + float64(i)*16 + float64(r%2)*8
				c.stroke(line(bx, yy, bx, yy+9), "line", 0.45)
			}
		}
	}
	for i := range towers {
		tx := x + (w-26)*float64(i)/math.Max(1, float64(towers-1))
		c.shape(rect(tx, y-h*1.4, 26, h*1.4), "wall")
		if nation == "veldria" || nation == "orestia" {
			c.shape(poly(tx-4, y-h*1.4, tx+13, y-h*1.4-15, tx+30, y-h*1.4), "roof")
		} else {
			for j := range 3 {
				c.shape(rect(tx+float64(j)*9.6, y-h*1.4-6, 6.6, 6), "wall")
			}
			c.stroke(line(tx, y-h*1.4+5, tx+26, y-h*1.4+5), "accent", 2.4)
		}
		c.plain(rect(tx+11, y-h*1.1, 4, 9), "dark")
	}
}
