package art

import (
	"fmt"
	"math"
)

// style is a manner of making pictures: its colours, its line, its border and its surface.
type style struct {
	id     string
	manner string // how the description names it
	pal    map[string]string
	line   float64 // width of the outlines
	eye    bool    // whether eyes are drawn whole
	emblem string  // colour of shield devices, if not the line colour
	border func(c *canvas, y, w float64, below bool)
	over   func(c *canvas, w, h float64) // the surface laid over all: grout, brick courses
	bare   bool                          // a plain ground, with landscape only hinted at
}

func pal(pairs ...string) map[string]string {
	m := make(map[string]string, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		m[pairs[i]] = pairs[i+1]
	}
	return m
}

const bandH = 15.0 // height of the border bands

var styles = map[string]*style{
	// Attic red-figure: the figures left in the colour of the clay on a black ground, with a little
	// added white and purple-red.
	"redfigure": {id: "redfigure", manner: "an Athenian red-figure vase", line: 0.9, eye: true, bare: true, border: meander,
		pal: pal("line", "#17110d", "ground", "#17110d", "ground2", "#17110d", "skin", "#d2703a", "hair", "#2a1a12", "metal", "#d87a42", "metal2", "#c9682f",
			"white", "#f0dfc4", "leather", "#c5622d", "wood", "#dd9a63", "stone", "#b85a2b", "stone2", "#8c4220", "mane", "#7c2f22", "horse", "#d2703a", "bay", "#c05f30",
			"elephant", "#c76734", "red", "#8f2f28", "blue", "#d2703a", "green", "#c9682f", "yellow", "#e0a468", "purple", "#7d2a34", "water", "#17110d", "water2", "#b85a2b",
			"foliage", "#c5622d", "trunk", "#c5622d", "roof", "#8f2f28", "wall", "#d2703a", "wall2", "#b85a2b", "sky", "#17110d", "band", "#d2703a", "bandline", "#17110d", "accent", "#8f2f28", "hill", "#6b3318", "earth", "#43210f", "field", "#b85a2b", "dark", "#17110d")},
	// Laconian black-figure: black on cream slip, details scratched through, much purple-red.
	"blackfigure": {id: "blackfigure", manner: "a Laconian black-figure cup", line: 0.8, bare: true, emblem: "#e9d3a4", border: pomegranates,
		pal: pal("line", "#e2c48f", "ground", "#e9d3a4", "ground2", "#dfc18a", "skin", "#1d1512", "hair", "#1d1512", "metal", "#1d1512", "metal2", "#2b1d17",
			"white", "#f7ecd2", "leather", "#1d1512", "wood", "#3a2318", "stone", "#1d1512", "stone2", "#7e2a2a", "mane", "#7e2a2a", "horse", "#1d1512", "bay", "#1d1512",
			"elephant", "#1d1512", "red", "#8d2b2b", "blue", "#1d1512", "green", "#1d1512", "yellow", "#8d2b2b", "purple", "#7e2a2a", "water", "#e9d3a4", "water2", "#1d1512",
			"foliage", "#1d1512", "trunk", "#1d1512", "roof", "#8d2b2b", "wall", "#1d1512", "wall2", "#3a2318", "sky", "#e9d3a4", "band", "#1d1512", "bandline", "#e9d3a4", "accent", "#8d2b2b", "hill", "#dfc18a", "earth", "#cfa566", "field", "#8d2b2b", "dark", "#1d1512")},
	"mosaic": {id: "mosaic", manner: "a Roman floor mosaic", line: 1.1, eye: true, emblem: "#f3e3b4", border: guilloche, over: tesserae,
		pal: pal("line", "#2c211c", "ground", "#efe3c8", "ground2", "#d9bf8c", "skin", "#c98a5e", "hair", "#3b2416", "metal", "#d9a63c", "metal2", "#8e979b",
			"white", "#f6efe0", "leather", "#6d3f22", "wood", "#8a5a30", "stone", "#a99f8c", "stone2", "#7f7566", "mane", "#4b2c1b", "horse", "#a8653a", "bay", "#7d4527",
			"elephant", "#8b8a88", "red", "#b3322a", "blue", "#2f6f9e", "green", "#4f7f3f", "yellow", "#dda932", "purple", "#6f2f56", "water", "#3f8fb0", "water2", "#8ec6d2",
			"foliage", "#5d8a3e", "trunk", "#6b4427", "roof", "#b9512f", "wall", "#dccba6", "wall2", "#b9a377", "sky", "#efe3c8", "band", "#efe3c8", "bandline", "#2c211c", "accent", "#b3322a", "hill", "#d9bf8c", "earth", "#c79c5c", "field", "#d3ab4a", "dark", "#2c211c")},
	"pompeian": {id: "pompeian", manner: "a Pompeian wall painting", line: 0.9, eye: true, emblem: "#f3e3b4", border: dado,
		pal: pal("line", "#4a2318", "ground", "#a9cfd2", "ground2", "#e6d6a8", "skin", "#c98a5e", "hair", "#3b2416", "metal", "#d9a63c", "metal2", "#8e979b",
			"white", "#f8f1e2", "leather", "#6d3f22", "wood", "#8a5a30", "stone", "#c9b998", "stone2", "#9b8b70", "mane", "#4b2c1b", "horse", "#a8653a", "bay", "#7d4527",
			"elephant", "#8b8a88", "red", "#a92a1f", "blue", "#2f7aa0", "green", "#4f8a55", "yellow", "#e3b23c", "purple", "#6f2f56", "water", "#4fa3b5", "water2", "#bfe2df",
			"foliage", "#4f8a4a", "trunk", "#6b4427", "roof", "#c0502b", "wall", "#f0e0b8", "wall2", "#d9b878", "sky", "#a9cfd2", "band", "#a92a1f", "bandline", "#f0cf73", "accent", "#1e1a1a", "hill", "#e6d6a8", "earth", "#b98f52", "field", "#dcb54c", "dark", "#3a2420")},
	// The Aegean painters: white plaster, blue, ochre and red, rocks in coloured waves.
	"aegean": {id: "aegean", manner: "an Aegean fresco", line: 1.0, eye: true, emblem: "#1f3f66", border: spirals,
		pal: pal("line", "#3a2a26", "ground", "#f4ecd8", "ground2", "#e9c878", "skin", "#a9522f", "hair", "#1c1a22", "metal", "#dca53a", "metal2", "#c98f36",
			"white", "#fbf6e8", "leather", "#8a4a26", "wood", "#b0702f", "stone", "#d98a5a", "stone2", "#5f93a8", "mane", "#2b2a35", "horse", "#c9a071", "bay", "#a9522f",
			"elephant", "#8fa3ad", "red", "#b8392b", "blue", "#2b7fae", "green", "#5f9a72", "yellow", "#e8b23c", "purple", "#7c3f63", "water", "#3f9cc2", "water2", "#a8dbe2",
			"foliage", "#4f9a8a", "trunk", "#9a5b2b", "roof", "#c8452f", "wall", "#f7edd2", "wall2", "#7fb8cc", "sky", "#f4ecd8", "band", "#f4ecd8", "bandline", "#2b7fae", "accent", "#b8392b", "hill", "#e9c878", "earth", "#e2a23f", "field", "#e8c25a", "dark", "#33424f")},
	// Glazed brick, after Susa: turquoise ground, yellow, white and brown, in courses.
	"brick": {id: "brick", manner: "a wall of Persian glazed brick", line: 1.3, eye: true, emblem: "#5a3416", border: rosettes, over: courses,
		pal: pal("line", "#2f2a22", "ground", "#2f8f95", "ground2", "#3aa3a0", "skin", "#8a5534", "hair", "#1f2a33", "metal", "#e6b93f", "metal2", "#c7cfc4",
			"white", "#f1ead2", "leather", "#e0a93a", "wood", "#c98a3a", "stone", "#c9b382", "stone2", "#8f7b52", "mane", "#1f3f5c", "horse", "#d9a24a", "bay", "#8a5534",
			"elephant", "#7f97a3", "red", "#b5552f", "blue", "#1f5f8f", "green", "#5a9a56", "yellow", "#efbf3f", "purple", "#6d4a7f", "water", "#1f5f8f", "water2", "#8fd0cf",
			"foliage", "#7fae4a", "trunk", "#8a5534", "roof", "#efbf3f", "wall", "#ead9a4", "wall2", "#d9a24a", "sky", "#2f8f95", "band", "#1f6f7c", "bandline", "#f1ead2", "accent", "#efbf3f", "hill", "#cfae62", "earth", "#b98f45", "field", "#e6b93f", "dark", "#1d4a52")},
	// Phoenician work: gilded relief on the purple that made Tyre rich.
	"gilded": {id: "gilded", manner: "Phoenician gilded relief on purple", line: 1.0, eye: true, emblem: "#5a1740", border: palmettes, over: glint,
		pal: pal("line", "#4a2a10", "ground", "#5a1740", "ground2", "#6d2350", "skin", "#e2b050", "hair", "#8a5a1c", "metal", "#f6dc8c", "metal2", "#dfe3e0",
			"white", "#fbf1cf", "leather", "#b9822f", "wood", "#c9953c", "stone", "#cf9d48", "stone2", "#a87830", "mane", "#a5701f", "horse", "#e6bd66", "bay", "#cf9d48",
			"elephant", "#dfe3e0", "red", "#c2412f", "blue", "#2f8fa8", "green", "#4f9f7a", "yellow", "#f6dc8c", "purple", "#a63a7c", "water", "#2f8fa8", "water2", "#bfe8e6",
			"foliage", "#6fb58a", "trunk", "#b9822f", "roof", "#c2412f", "wall", "#efd293", "wall2", "#d3a552", "sky", "#5a1740", "band", "#2a4f73", "bandline", "#f0cf73", "accent", "#c2412f", "hill", "#8f5f2c", "earth", "#b9822f", "field", "#e2b050", "dark", "#3a0e2a")},
	// Celtic metalwork: embossed silver and gilt with red and blue enamel.
	"celtic": {id: "celtic", manner: "a Celtic cauldron of embossed silver and enamel", line: 1.3, emblem: "#a92a22", border: scrolls, over: hammered,
		pal: pal("line", "#3b3a34", "ground", "#a9b3ae", "ground2", "#98a39d", "skin", "#e9e4d2", "hair", "#d9a441", "metal", "#e8c55e", "metal2", "#cfd8d6",
			"white", "#f6f4ea", "leather", "#b07a34", "wood", "#c08a3e", "stone", "#c4cbc4", "stone2", "#8d9892", "mane", "#d9a441", "horse", "#e3e2d6", "bay", "#d8c9a2",
			"elephant", "#c4cbc4", "red", "#b8302a", "blue", "#2f63a0", "green", "#3f8a5c", "yellow", "#e8c55e", "purple", "#6a4a8f", "water", "#2f63a0", "water2", "#cfe0ea",
			"foliage", "#3f8a5c", "trunk", "#b07a34", "roof", "#d9a441", "wall", "#e3dcc2", "wall2", "#b07a34", "sky", "#a9b3ae", "band", "#8f2620", "bandline", "#e8c55e", "accent", "#2f63a0", "hill", "#74835f", "earth", "#7f8a6a", "field", "#e8c55e", "dark", "#5a645e")},
	// Egyptian painting: flat clear colours on pale plaster, ruled ground lines.
	"egyptian": {id: "egyptian", manner: "an Egyptian wall painting", line: 0.9, eye: true, emblem: "#a83a24", border: khekher,
		pal: pal("line", "#3a1f14", "ground", "#f3e6c4", "ground2", "#eddaa8", "skin", "#a8502e", "hair", "#171a22", "metal", "#e6b02f", "metal2", "#5fa39a",
			"white", "#fdf8e8", "leather", "#8a4a22", "wood", "#b5702f", "stone", "#e2b87a", "stone2", "#c98f55", "mane", "#171a22", "horse", "#b5653a", "bay", "#8a4326",
			"elephant", "#93a5ab", "red", "#b8371f", "blue", "#1f6fa8", "green", "#2f8f63", "yellow", "#efc03a", "purple", "#7a4a6a", "water", "#4aa3c7", "water2", "#1f6fa8",
			"foliage", "#2f8f63", "trunk", "#a5602c", "roof", "#1f6fa8", "wall", "#f0d49a", "wall2", "#d9a860", "sky", "#f3e6c4", "band", "#fdf8e8", "bandline", "#1f6fa8", "accent", "#b8371f", "hill", "#eddaa8", "earth", "#d9a860", "field", "#8fb84a", "dark", "#5a2f1c")},
}

// battleStyle and cityStyle say in which tradition each realm makes its pictures.
var battleStyle = map[string]string{"thalassos": "redfigure", "kratos": "blackfigure", "orestia": "mosaic", "ardasha": "brick", "qart_melqart": "gilded", "veldria": "celtic", "solyma": "egyptian"}
var cityStyle = map[string]string{"thalassos": "aegean", "kratos": "blackfigure", "orestia": "pompeian", "ardasha": "brick", "qart_melqart": "gilded", "veldria": "celtic", "solyma": "egyptian"}

func styleOf(m map[string]string, nation string) *style {
	if s := styles[m[nation]]; s != nil {
		return s
	}
	return styles["mosaic"]
}

// ---------- Borders ----------

func (c *canvas) bandBase(y, w float64) {
	c.plain(rect(0, y, w, bandH), "band")
	c.stroke(line(0, y+0.8, w, y+0.8), "bandline", 1.6)
	c.stroke(line(0, y+bandH-0.8, w, y+bandH-0.8), "bandline", 1.6)
}

func (c *canvas) repeat(w, step float64, draw func(x float64, i int)) {
	n := int(math.Round(w / step))
	for i := range n {
		draw((float64(i)+0.5)*w/float64(n), i)
	}
}

func meander(c *canvas, y, w float64, _ bool) {
	c.bandBase(y, w)
	c.repeat(w, 18, func(x float64, _ int) {
		c.stroke(line(x-9, y+12, x-9, y+3.4, x+6, y+3.4, x+6, y+9.6, x-3, y+9.6, x-3, y+6.6, x+2, y+6.6), "bandline", 1.5)
		c.stroke(line(x-9, y+12, x+9, y+12), "bandline", 1.5)
	})
}

func pomegranates(c *canvas, y, w float64, below bool) {
	c.bandBase(y, w)
	c.repeat(w, 22, func(x float64, i int) {
		c.stroke(fmt.Sprintf("M%.1f %.1fq11 7 22 0", x-11, y+7.5), "bandline", 1)
		fill := "accent"
		if i%2 == 1 {
			fill = "bandline"
		}
		c.plain(ell(x, y+7, 4, 4), fill)
		c.plain(poly(x-2.2, y+3.6, x-1.2, y+1.6, x, y+3, x+1.2, y+1.6, x+2.2, y+3.6), fill)
	})
}

func guilloche(c *canvas, y, w float64, _ bool) {
	c.bandBase(y, w)
	cols := []string{"accent", "blue", "yellow"}
	c.repeat(w, 16, func(x float64, i int) {
		c.stroke(fmt.Sprintf("M%.1f %.1fc4 0 4 7 8 7s4-7 8-7", x-8, y+4), "line", 4.6)
		c.stroke(fmt.Sprintf("M%.1f %.1fc4 0 4 7 8 7s4-7 8-7", x-8, y+4), cols[i%3], 2.8)
		c.stroke(fmt.Sprintf("M%.1f %.1fc4 0 4-7 8-7s4 7 8 7", x-8, y+11), "line", 4.6)
		c.stroke(fmt.Sprintf("M%.1f %.1fc4 0 4-7 8-7s4 7 8 7", x-8, y+11), cols[(i+1)%3], 2.8)
		c.plain(ell(x, y+7.5, 1.3, 1.3), "white")
	})
}

func dado(c *canvas, y, w float64, below bool) {
	c.bandBase(y, w)
	if below {
		c.plain(rect(0, y+2.4, w, bandH-4.6), "accent")
	}
	c.repeat(w, 60, func(x float64, i int) { // garlands
		c.stroke(fmt.Sprintf("M%.1f %.1fq30 13 60 0", x-30, y+3), "green", 2.6)
		c.plain(ell(x, y+9.4, 1.7, 1.7), "yellow")
		c.plain(ell(x-30, y+4, 2.4, 2.4), "yellow")
	})
}

func spirals(c *canvas, y, w float64, _ bool) {
	c.bandBase(y, w)
	c.repeat(w, 24, func(x float64, i int) {
		c.stroke(fmt.Sprintf("M%.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1f",
			x-12, y+11.6, x-6, y+11.6, x-7, y+3, x, y+3, x+6, y+3, x+6, y+12, x, y+11, x-4, y+10, x-3, y+5.6, x+1, y+7), "bandline", 1.9)
		c.stroke(line(x-12, y+11.6, x-9, y+11.4), "bandline", 1.9)
		if i%2 == 0 {
			c.plain(ell(x+0.4, y+7.4, 1.4, 1.4), "accent")
		} else {
			c.plain(ell(x+0.4, y+7.4, 1.4, 1.4), "yellow")
		}
	})
}

func rosettes(c *canvas, y, w float64, below bool) {
	c.bandBase(y, w)
	c.repeat(w, 24, func(x float64, _ int) {
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			c.plain(ell(x+math.Cos(a)*3.5, y+7.5+math.Sin(a)*3.5, 1.7, 1.7), "bandline")
		}
		c.plain(ell(x, y+7.5, 2, 2), "accent")
		c.plain(poly(x+8, y+12.4, x+12, y+2.6, x+16, y+12.4), "accent")
		c.plain(poly(x+10, y+12.4, x+12, y+7.4, x+14, y+12.4), "blue")
	})
}

func palmettes(c *canvas, y, w float64, _ bool) {
	c.bandBase(y, w)
	c.repeat(w, 28, func(x float64, i int) {
		if i%6 == 3 { // the sign of Tanit
			c.plain(poly(x-4.4, y+12.6, x, y+5.4, x+4.4, y+12.6), "bandline")
			c.stroke(line(x-4.6, y+5.8, x+4.6, y+5.8), "bandline", 1.3)
			c.plain(ell(x, y+3.8, 1.7, 1.7), "bandline")
		} else {
			for _, a := range []float64{-62, -32, 0, 32, 62} {
				c.f(`<path d="M0 0C-1.6-4-1-7 0-9.4C1-7 1.6-4 0 0Z" transform="translate(%.1f %.1f) rotate(%.0f)" fill="%s"/>`, x, y+12.6, a, c.col([]string{"bandline", "accent"}[i%2]))
			}
		}
		c.stroke(fmt.Sprintf("M%.1f %.1fq5-6 9 0", x+9.5, y+12), "bandline", 1.2)
	})
}

func scrolls(c *canvas, y, w float64, _ bool) {
	c.bandBase(y, w)
	c.repeat(w, 34, func(x float64, i int) {
		up := 1.0
		if i%2 == 1 {
			up = -1
		}
		c.stroke(fmt.Sprintf("M%.1f %.1fc8 %.1f 12 %.1f 17 0c4 %.1f 9 %.1f 11 %.1f", x-17, y+7.5, -7*up, -7*up, 5*up, 5*up, 1*up), "bandline", 2)
		c.plain(ell(x+9, y+7.5+1.6*up, 2.2, 2.2), "accent")
		c.plain(ell(x-8, y+7.5+1.4*up, 1.6, 1.6), "bandline")
	})
}

func khekher(c *canvas, y, w float64, below bool) {
	c.plain(rect(0, y, w, bandH), "band")
	cols := []string{"blue", "red", "green", "yellow"}
	c.repeat(w, 14, func(x float64, i int) { // the coloured block border
		by := y + bandH - 5
		if below {
			by = y
		}
		c.plain(rect(x-6, by+0.8, 12, 3.4), cols[i%4])
		c.plain(rect(x+6, by, 1.6, 5), "line")
	})
	if below {
		c.plain(rect(0, y+6, w, 5), "accent")
		c.plain(rect(0, y+11, w, 2), "yellow")
		return
	}
	c.repeat(w, 9.5, func(x float64, i int) { // knotted reeds
		c.plain(fmt.Sprintf("M%.1f %.1fq-1-4 1.8-6q-2.6-2-1.8-3.6h6.4q.8 1.6-1.8 3.6q2.8 2 1.8 6Z", x-3.2, y+9.8), cols[i%3])
	})
	c.stroke(line(0, y+9.9, w, y+9.9), "line", 0.8)
}

// ---------- Surfaces ----------

func tesserae(c *canvas, w, h float64) {
	d := newDice("tesserae")
	c.WriteString(`<defs><pattern id="tess" width="60" height="60" patternUnits="userSpaceOnUse">`)
	for y := range 20 {
		for x := range 20 {
			op := d.between(0, 0.13)
			col := "#fff"
			if d.f() < 0.5 {
				col = "#201008"
			}
			c.f(`<path d="M%d %dh3v3h-3z" fill="%s" fill-opacity="%.2f"/>`, x*3, y*3, col, op)
		}
	}
	c.WriteString(`<path d="M0 0H60`)
	for i := range 20 {
		c.f(`M0 %dH60M%d 0V60`, i*3, i*3)
	}
	c.f(`" stroke="#e6dcc6" stroke-opacity=".42" stroke-width=".55" fill="none"/></pattern></defs><path d="%s" fill="url(#tess)"/>`, rect(0, 0, w, h))
}

func courses(c *canvas, w, h float64) {
	d := newDice("courses")
	c.WriteString(`<defs><pattern id="brick" width="136" height="60" patternUnits="userSpaceOnUse">`)
	for row := range 6 {
		off := float64(row%2) * 17
		for i := -1; i < 4; i++ {
			col := "#fff"
			if d.f() < 0.55 {
				col = "#0a2a30"
			}
			c.f(`<path d="%s" fill="%s" fill-opacity="%.2f"/>`, rect(off+float64(i)*34, float64(row)*10, 34, 10), col, d.between(0.01, 0.13))
		}
	}
	c.WriteString(`<path d="`)
	for row := range 6 {
		c.f("M0 %dH136", row*10)
		for i := range 4 {
			c.f("M%.0f %dv10", float64(row%2)*17+float64(i)*34, row*10)
		}
	}
	c.f(`" stroke="#173f45" stroke-opacity=".5" stroke-width=".8" fill="none"/></pattern></defs><path d="%s" fill="url(#brick)"/>`, rect(0, 0, w, h))
}

func glint(c *canvas, w, h float64) {
	c.f(`<defs><linearGradient id="glint" x1="0" y1="0" x2="0.25" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".2"/><stop offset=".45" stop-color="#fff" stop-opacity="0"/><stop offset="1" stop-color="#1a0010" stop-opacity=".28"/></linearGradient></defs><path d="%s" fill="url(#glint)"/>`, rect(0, 0, w, h))
}

func hammered(c *canvas, w, h float64) {
	d := newDice("hammered")
	c.WriteString(`<defs><pattern id="ham" width="40" height="40" patternUnits="userSpaceOnUse">`)
	for range 26 {
		c.f(`<circle cx="%.1f" cy="%.1f" r="1.5" fill="#fff" fill-opacity=".13"/><circle cx="%.1f" cy="%.1f" r="1.4" fill="#1e2422" fill-opacity=".09"/>`, d.between(2, 38), d.between(2, 38), d.between(2, 38), d.between(2, 38))
	}
	c.f(`</pattern></defs><path d="%s" fill="url(#ham)"/>`, rect(0, 0, w, h))
}
