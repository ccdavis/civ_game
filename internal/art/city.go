package art

import (
	"fmt"
	"math"
	"strings"
)

// City is a capital as it stands this year.
type City struct {
	Nation, Name string
	Works        float64 // extent of the public works
	Peak         float64 // the greatest extent they ever reached: what is gone since lies in ruins
	Building     bool    // new works or paid repairs under way
	Walls        float64
	Temples      float64 // reach of the temples, 0 to 100
	GreatTemples int     // sanctuaries founded by the throne
	Ships        int
	People       float64 // thousands
	Soil         float64
	Forests      float64
	Fallow       bool
	Order        float64
	Festival     bool
	Rites        bool
	Grain        float64 // share of the granaries filled
}

const cityW, cityH, streetY = 1000.0, 204.0, 164.0

// work is one of the great public works, in the order a realm acquires them.
type work struct {
	at    float64 // extent of works at which it stands
	x, y  float64 // where
	w     float64 // breadth, for its ruins
	names map[string]string
	draw  func(c *canvas, n string, full float64)
}

// The names say what each people builds in that place.
var works = []work{
	{20, 292, 146, 46, map[string]string{"thalassos": "a row of domed granaries", "orestia": "a brick storehouse for grain", "kratos": "a plain stone granary", "ardasha": "the royal granary", "qart_melqart": "a warehouse with tall jars before it", "veldria": "a granary raised on posts", "solyma": "a row of tall grain silos"}, granary},
	{32, 0, 0, 0, map[string]string{"thalassos": "a paved road down to the harbour", "orestia": "a paved road with milestones", "kratos": "a hard straight road", "ardasha": "the royal road", "qart_melqart": "a paved street to the quays", "veldria": "a road laid with logs", "solyma": "a processional way"}, road},
	{44, 392, 134, 92, map[string]string{"thalassos": "a long painted colonnade by the market", "orestia": "a market hall with a red roof", "kratos": "a mess hall for the warriors", "ardasha": "a hall of a hundred columns", "qart_melqart": "a covered market with striped awnings", "veldria": "a great timber hall", "solyma": "the scribes' house on papyrus columns"}, market},
	{56, 20, 138, 220, map[string]string{"thalassos": "a stone channel bringing water from the hills", "orestia": "an aqueduct on tall arches", "kratos": "a channel cut to the mountain springs", "ardasha": "a raised canal", "qart_melqart": "an arched cistern channel", "veldria": "a timber mill-race", "solyma": "a canal with lifting poles that raise the water"}, aqueduct},
	{68, 508, 118, 90, map[string]string{"thalassos": "a theatre cut into the hillside", "orestia": "a theatre of white stone", "kratos": "a stepped dancing-floor", "ardasha": "a stepped tower in bands of colour", "qart_melqart": "tall houses six floors high", "veldria": "a ring of carved posts for the assembly", "solyma": "a stepped pyramid"}, theatre},
	{80, 606, 126, 40, map[string]string{"thalassos": "a gilded colossus of the sea god", "orestia": "a triumphal arch and a tall column", "kratos": "a bronze statue of a spearman", "ardasha": "a gate guarded by winged bulls", "qart_melqart": "a lighthouse with a burning lamp", "veldria": "a giant carved from a single oak", "solyma": "a pair of obelisks tipped with gold"}, monument},
}

// SVG draws the city.
func (v City) SVG() string {
	c := &canvas{st: styleOf(cityStyle, v.Nation)}
	d := newDice("city" + v.Nation)
	n := v.Nation
	c.open(cityW, cityH)

	// The sky and the far country.
	c.sun(n, 700, 38)
	if n == "thalassos" { // the painters of the islands loved swallows and banded rocks
		for i := range 4 {
			c.swallow(90+float64(i)*190, 34+d.between(-8, 10))
		}
		c.bandedRocks(d)
	} else {
		c.hills(cityW, 88, 26, "ground2", d, 5)
	}
	trees := int(math.Max(0, math.Min(16, (v.Forests-14)/5)))
	for i := range trees {
		x := 14 + float64(i)*17 + d.between(-5, 5)
		if i > 8 {
			x = 700 + float64(i-9)*42
		}
		c.tree(treeOf[n], x, 90+float64(i%3)*5, 0.55)
	}
	c.shape(fmt.Sprintf("M0 114C200 100 330 96 470 98C640 86 760 72 860 74C930 76 970 84 1000 90V%.0fH0Z", cityH), "earth")

	stands := func(w work) bool { return v.Works >= w.at }
	ruined := func(w work) bool { return !stands(w) && v.Peak >= w.at }

	// The waterworks stand furthest back, then the town on its rise.
	for _, i := range []int{3, 4, 5} {
		w := works[i]
		if stands(w) {
			c.at(w.x, w.y, 1, 1, func() { w.draw(c, n, 1) })
		} else if ruined(w) {
			c.ruin(w.x, w.y, w.w)
		}
	}
	c.houses(v, d)
	for _, i := range []int{2, 0} {
		w := works[i]
		if stands(w) {
			c.at(w.x, w.y, 1, 1, func() { w.draw(c, n, v.Grain) })
		} else if ruined(w) {
			c.ruin(w.x, w.y, w.w)
		}
	}

	// The sacred precinct, on its hill beside the town.
	c.shape("M664 140C700 108 760 90 820 90C890 90 950 102 1000 118V168H664Z", "hill")
	size := 0.62 + math.Min(100, v.Temples)*0.0046
	for i := range min(3, v.GreatTemples) {
		x := []float64{944, 706, 884}[i]
		y := []float64{114, 132, 146}[i]
		c.at(x, y, 0.62, 0.62, func() { c.temple(n, 1) })
	}
	c.at(818, 110, size, size, func() { c.temple(n, 0) })
	if v.Rites {
		c.altar(764, 144)
	}

	// The walls run before the town, and the water before the walls.
	if v.Walls >= 12 {
		h := 9 + math.Min(100, v.Walls)*0.24
		c.wall(n, 262, streetY, 392, h, 2+int(v.Walls/22))
		c.shape(fmt.Sprintf("M446 %.0fv%.1fq12-12 24 0v%.1fZ", streetY, -h*0.55, h*0.55), "dark")
	}
	c.shape(fmt.Sprintf("M0 %.0fH1000V%.0fH0Z", streetY, cityH), "earth")
	c.fields(v)
	if stands(works[1]) {
		road(c, n, 1)
	} else if ruined(works[1]) {
		c.f(`<path d="M250 171C330 168 420 169 520 174" fill="none" stroke="%s" stroke-width="5" stroke-dasharray="16 15"/>`, c.col("stone2"))
	}
	c.harbour(v)
	c.life(v, d)
	return c.finish(cityW, cityH)
}

func (c *canvas) sun(n string, x, y float64) {
	switch n {
	case "solyma": // the winged disc
		c.shape(fmt.Sprintf("M%.0f %.0fC%.0f %.0f %.0f %.0f %.0f %.0fC%.0f %.0f %.0f %.0f %.0f %.0fZ", x, y-7, x-40, y-20, x-80, y-14, x-104, y-2, x-70, y+6, x-34, y+8, x, y+6), "blue")
		c.shape(fmt.Sprintf("M%.0f %.0fC%.0f %.0f %.0f %.0f %.0f %.0fC%.0f %.0f %.0f %.0f %.0f %.0fZ", x, y-7, x+40, y-20, x+80, y-14, x+104, y-2, x+70, y+6, x+34, y+8, x, y+6), "blue")
		c.shape(ell(x, y, 12, 12), "red")
	case "qart_melqart":
		c.at(x, y, 2.2, 2.2, func() {
			c.plain("M-9 2A9.4 9.4 0 0 0 9 2A11.4 11.4 0 0 1-9 2Z", "yellow")
			c.plain(ell(0, -3, 3.6, 3.6), "yellow")
		})
	case "veldria":
		c.shape(ell(x, y, 15, 15), "yellow")
		c.triskele(x, y, 10)
	case "ardasha": // the winged ring
		for _, s := range []float64{-1, 1} {
			c.at(x, y, s, 1, func() {
				c.shape("M9-7L78-10L84-3L76-2L80 3L66 3L68 8L9 6Z", "yellow")
				c.stroke("M20-6L20 5M34-7L34 6M48-8L48 6M62-8L62 4", "line", 0.8)
			})
		}
		c.shape(ell(x, y, 12, 12), "yellow")
		c.shape(ell(x, y, 7, 7), "sky")
	default:
		if !c.st.bare {
			c.shape(ell(x, y, 13, 13), "yellow")
		}
	}
}

func (c *canvas) swallow(x, y float64) {
	c.at(x, y, 1, 1, func() {
		c.shape("M12 0C6-4 0-4-4-2L-16-9L-9 0L-24 3L-13 4L-26 11L-6 5C2 6 8 4 12 0Z", "dark")
		c.plain("M10 0.6C6 4 0 5-4 4Z", "white")
		c.plain(ell(9, -0.6, 1.4, 1), "red")
	})
}

func (c *canvas) bandedRocks(d *dice) {
	for i, f := range []string{"stone2", "yellow", "red", "stone"} {
		y := 72 + float64(i)*9
		s := fmt.Sprintf("M0 %.0f", y)
		for x := 0.0; x < cityW; x += 100 {
			s += fmt.Sprintf("Q%.0f %.0f %.0f %.0f", x+50, y-d.between(16, 44), x+100, y-d.between(0, 7))
		}
		c.shape(s+"V118H0Z", f)
	}
}

func (c *canvas) houses(v City, d *dice) {
	n := v.Nation
	count := int(math.Max(6, math.Min(24, v.People/70)))
	c.shape("M250 168C300 120 400 108 470 110C560 110 640 128 664 168Z", "hill")
	for row := range 2 {
		for i := range count / 2 {
			x := 286 + float64(i)*352/float64(max(1, count/2-1)) + d.between(-5, 5) + float64(row)*10
			mid := 1 - math.Abs(x-462)/210
			y := 140 - mid*14 + float64(row)*17
			c.at(x, y, 1, 1, func() { c.house(n, i+row*7, d) })
		}
	}
}

func (c *canvas) house(n string, i int, d *dice) {
	w, h := d.between(19, 27), d.between(15, 24)
	door := func() { c.plain(rect(-3, -9, 6, 9), "dark") }
	switch n {
	case "thalassos": // flat-roofed island houses, each a different colour, with horns on the roof
		c.shape(rect(-w/2, -h, w, h), []string{"wall", "wall2", "yellow", "white", "stone"}[i%5])
		c.shape(rect(-w/2-1, -h-3, w+2, 3), []string{"red", "blue"}[i%2])
		c.plain(rect(-w/2+3, -h+4, 5, 5), "dark")
		c.plain(rect(w/2-8, -h+4, 5, 5), "dark")
		door()
		if i%4 == 0 {
			c.shape("M-6-3L-7-11L-2-7H2L7-11L6-3Z", "white")
		}
	case "orestia", "kratos":
		c.shape(rect(-w/2, -h*0.72, w, h*0.72), []string{"wall", "white", "wall2"}[i%3])
		c.shape(poly(-w/2-3, -h*0.72, 0, -h*0.72-9, w/2+3, -h*0.72), "roof")
		door()
	case "ardasha":
		c.shape(rect(-w/2, -h, w, h), []string{"wall", "wall2"}[i%2])
		for j := range 3 {
			c.shape(rect(-w/2+float64(j)*(w-5)/2, -h-4, 5, 4), "wall")
		}
		c.plain(rect(-w/2+3, -h+5, w-6, 2.4), "blue")
		door()
	case "qart_melqart": // tall houses crowded together
		h += 9
		c.shape(rect(-w/2, -h, w, h), []string{"wall", "white", "wall2"}[i%3])
		for f := range 3 {
			for j := range 2 {
				c.plain(rect(-w/2+4+float64(j)*(w-13), -h+4+float64(f)*8, 5, 4.4), "dark")
			}
		}
		c.plain(rect(-w/2, -h, w, 2), "red")
	case "veldria": // round houses under thatch
		c.shape(rect(-w/2, -9, w, 9), "wall")
		for j := 1; j < 5; j++ {
			c.stroke(line(-w/2+float64(j)*w/5, -9, -w/2+float64(j)*w/5, 0), "wood", 1)
		}
		c.shape(fmt.Sprintf("M%.1f-7Q%.1f-22 0-29Q%.1f-22 %.1f-7Q0-3 %.1f-7Z", -w/2-5, -w*0.3, w*0.3, w/2+5, -w/2-5), "roof")
		c.stroke("M-4-24L-9-8M4-24L9-8M0-26V-6", "line", 0.6)
		door()
	case "solyma":
		c.shape(poly(-w/2-1, 0, -w/2+2, -h, w/2-2, -h, w/2+1, 0), []string{"wall", "white", "wall2"}[i%3])
		c.plain(rect(-w/2+1.6, -h, w-3.2, 2.6), []string{"blue", "red", "green"}[i%3])
		c.plain(rect(-w/2+4, -h+6, 4, 4), "dark")
		door()
	}
}

// ---------- The public works ----------

func granary(c *canvas, n string, full float64) {
	switch n {
	case "thalassos", "solyma":
		for i := range 3 {
			x := -20 + float64(i)*20
			c.shape(fmt.Sprintf("M%.0f 0V-22Q%.0f-40 %.0f-40Q%.0f-40 %.0f-22V0Z", x-9, x-9, x, x+9, x+9), []string{"white", "wall"}[i%2])
			c.plain(rect(x-3, -26, 6, 5), "dark")
			if full > float64(i)*0.3+0.1 {
				c.plain(fmt.Sprintf("M%.0f 0Q%.0f-9 %.0f 0Z", x-8, x, x+8), "field")
			}
		}
	case "veldria":
		for _, x := range []float64{-20, -7, 7, 20} {
			c.stroke(line(x, 0, x, -10), "wood", 3)
		}
		c.shape(rect(-26, -26, 52, 16), "wood")
		c.shape(poly(-32, -26, 0, -46, 32, -26), "roof")
	default:
		c.shape(rect(-27, -25, 54, 25), "wall")
		for i := range 5 {
			c.shape(rect(-25+float64(i)*11.4, -25, 3.4, 25), "wall2")
		}
		if n == "ardasha" || n == "qart_melqart" {
			c.shape(rect(-29, -30, 58, 5), "red")
			for i := range 3 { // tall jars
				c.shape(fmt.Sprintf("M%.0f 0C%.0f-4 %.0f-12 %.0f-15h6C%.0f-12 %.0f-4 %.0f 0Z", -14+float64(i)*14, -19+float64(i)*14, -18+float64(i)*14, -15+float64(i)*14, -6+float64(i)*14, -5+float64(i)*14, -10+float64(i)*14), "red")
			}
		} else {
			c.shape(poly(-31, -25, 0, -38, 31, -25), "roof")
		}
	}
}

func road(c *canvas, n string, _ float64) {
	d := "M250 171C330 168 420 169 520 174"
	if n == "thalassos" || n == "qart_melqart" {
		d = "M250 171C360 167 480 168 640 176"
	}
	c.stroke(d, "line", 10)
	c.stroke(d, "stone", 8)
	c.f(`<path d="%s" fill="none" stroke="%s" stroke-width="8" stroke-dasharray="1.2 9"/>`, d, c.col("line"))
	if n == "orestia" || n == "ardasha" || n == "kratos" {
		for _, x := range []float64{300, 400} {
			c.shape(rect(x, 152, 5, 13), "white")
		}
	}
	// A loaded cart on its way to market.
	c.at(350, 169, 0.34, 0.34, func() { c.horse("bay", "stand", "red") })
	c.shape("M306 167L303 158H328L326 167Z", "wood")
	c.plain("M305 158Q316 149 327 158Z", "field")
	c.shape(ell(311, 168, 4, 4), "wood")
	c.shape(ell(322, 168, 4, 4), "wood")
}

func (c *canvas) columns(x0, x1, y, h float64, n int, fill, cap string) {
	for i := range n {
		x := x0 + (x1-x0)*float64(i)/float64(n-1)
		c.shape(poly(x-2.4, y, x-1.9, y-h, x+1.9, y-h, x+2.4, y), fill)
		c.plain(rect(x-3.2, y-h-1.4, 6.4, 2.4), cap)
	}
}

func market(c *canvas, n string, _ float64) {
	switch n {
	case "solyma": // bundled papyrus columns, painted
		c.shape(rect(-46, -4, 92, 4), "stone")
		for i := range 7 {
			x := -40 + float64(i)*13.3
			c.shape(fmt.Sprintf("M%.1f-4V-24C%.1f-30 %.1f-32 %.1f-34h6C%.1f-32 %.1f-30 %.1f-24V-4Z", x-2.4, x-4, x-3.4, x-3, x+3.4, x+4, x+2.4), []string{"green", "yellow"}[i%2])
			c.plain(rect(x-2.6, -13, 5.2, 2.6), "red")
		}
		c.shape(rect(-48, -42, 96, 8), "wall")
		c.plain(rect(-47, -40, 94, 2.6), "blue")
	case "ardasha": // tall thin columns with bulls back to back
		c.shape(poly(-52, 0, -48, -8, 48, -8, 52, 0), "stone")
		for i := range 8 {
			x := -42 + float64(i)*12
			c.shape(rect(x-1.6, -44, 3.2, 36), "white")
			c.shape(fmt.Sprintf("M%.1f-44q0-6 5-6h1q5 0 5 6Z", x-5.5), "yellow")
		}
		c.shape(rect(-50, -58, 100, 8), "wall2")
		c.plain(rect(-49, -55, 98, 2.6), "blue")
		for i := range 9 {
			c.shape(poly(-50+float64(i)*11.8, -58, -48+float64(i)*11.8, -63, -44+float64(i)*11.8, -63, -42+float64(i)*11.8, -58), "wall2")
		}
	case "veldria":
		c.shape(rect(-44, -16, 88, 16), "wood")
		for i := range 11 {
			c.stroke(line(-44+float64(i)*8.8, -16, -44+float64(i)*8.8, 0), "line", 0.8)
		}
		c.shape("M-54-14C-40-34-30-42-30-46H30C30-42 40-34 54-14Z", "roof")
		c.stroke("M-30-46L-38-54M30-46L38-54", "wood", 3)
		c.plain(rect(-6, -13, 12, 13), "dark")
	case "qart_melqart":
		c.shape(rect(-46, -20, 92, 20), "wall")
		for i := range 6 {
			x := -46 + float64(i)*15.4
			c.shape(fmt.Sprintf("M%.1f-20h15.4l-2 9q-6 4-12 0Z", x), []string{"red", "white", "blue"}[i%3])
		}
		c.shape(rect(-48, -26, 96, 6), "yellow")
	default:
		c.shape(rect(-46, -4, 92, 4), "stone")
		c.plain(rect(-42, -26, 84, 22), []string{"blue", "red"}[btoi(n != "thalassos")])
		c.columns(-41, 41, -4, 21, 9, "white", "yellow")
		c.shape(rect(-46, -31, 92, 5), "white")
		c.shape(poly(-49, -31, -40, -40, 40, -40, 49, -31), "roof")
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func aqueduct(c *canvas, n string, _ float64) {
	switch n {
	case "veldria", "solyma", "ardasha": // a raised bank and channel
		c.shape("M0-14L230-4V6H0Z", "stone2")
		c.stroke("M2-15L230-5", "water", 4)
		if n == "solyma" {
			for _, x := range []float64{44, 104, 164} {
				c.stroke(line(x, -8, x, -34), "wood", 2)
				c.stroke(line(x-20, -24, x+18, -42), "wood", 1.8)
				c.stroke(line(x+18, -42, x+18, -18), "line", 0.8)
				c.shape(ell(x-20, -24, 4, 3.6), "stone2")
				c.shape(rect(x+15, -18, 6, 6), "red")
			}
		}
		if n == "veldria" {
			c.at(196, -10, 1, 1, func() {
				c.shape(ell(0, 0, 15, 15), "wood")
				c.shape(ell(0, 0, 11, 11), "earth")
				c.stroke("M-14 0H14M0-14V14M-10-10L10 10M10-10L-10 10", "wood", 2)
			})
		}
	case "thalassos", "kratos":
		c.shape("M0-28L236-8V-1L0-19Z", "stone")
		c.stroke("M0-27L236-7", "water", 2.6)
		for i := range 6 {
			x := 14 + float64(i)*40
			c.shape(rect(x, -24+x*0.08, 8, 26-x*0.08), "stone2")
		}
	default:
		top, high := -46.0, 46.0
		if n == "qart_melqart" {
			top, high = -36, 36
		}
		c.shape(rect(0, top, 234, 8), "wall")
		c.stroke(line(0, top+1, 234, top+1), "water", 2.4)
		for i := range 9 {
			x := float64(i) * 26
			c.shape(fmt.Sprintf("M%.0f 0V%.0fh26V0h-4V%.0fa9 9 0 0 0-18 0V0Z", x, top+8, -high+24), "wall")
		}
	}
}

func theatre(c *canvas, n string, _ float64) {
	switch n {
	case "ardasha": // a ziggurat, each stage its own colour
		for i, f := range []string{"white", "dark", "red", "blue", "yellow"} {
			k := float64(i)
			c.shape(rect(-46+k*9, -12-k*11, 92-k*18, 12), f)
		}
		c.stroke("M0 0L0-46", "wall", 5)
		c.shape(rect(-6, -68, 12, 12), "wall")
	case "solyma":
		for i := range 5 {
			k := float64(i)
			c.shape(poly(-48+k*9.4, -k*11, -46+k*9.4, -11-k*11, 46-k*9.4, -11-k*11, 48-k*9.4, -k*11), []string{"wall", "wall2"}[i%2])
		}
	case "qart_melqart":
		for i, x := range []float64{-38, -13, 13, 37} {
			h := []float64{54, 66, 60, 48}[i]
			c.shape(rect(x-11, -h, 22, h), []string{"white", "wall"}[i%2])
			for f := 0.0; f < h/9-1; f++ {
				c.plain(rect(x-7, -h+5+f*9, 5, 4.6), "dark")
				c.plain(rect(x+2, -h+5+f*9, 5, 4.6), "dark")
			}
			c.plain(rect(x-11, -h, 22, 2.4), "red")
		}
	case "veldria":
		for i := range 9 {
			a := math.Pi * float64(i) / 8
			x, y := -math.Cos(a)*40, -math.Sin(a)*13
			c.shape(fmt.Sprintf("M%.1f %.1fv-24l3.4-5l3.4 5v24Z", x-3.4, y), "wood")
			c.plain(rect(x-3, y-17, 6, 3), []string{"red", "yellow", "blue"}[i%3])
		}
	default:
		for i := range 5 {
			r := 46 - float64(i)*8
			c.shape(fmt.Sprintf("M%.0f 0A%.0f %.0f 0 0 1 %.0f 0Z", -r, r, r*0.92, r), []string{"white", "stone"}[i%2])
		}
		c.stroke("M0-42V-8M-24-34L-8-8M24-34L8-8", "line", 0.7)
		c.shape(ell(0, -1, 10, 3), "earth")
	}
}

func monument(c *canvas, n string, _ float64) {
	c.shape(rect(-15, -9, 30, 9), "stone")
	statue := func(k kit, s float64, how string) { c.at(0, -9, s, s, func() { c.soldier(k, how) }) }
	switch n {
	case "thalassos":
		k := kit{helmet: "none", body: "bare", cloth: "blue", trim: "yellow", shield: "none", weapon: "spear", hair: "long", beard: true}
		c.gild(func() { statue(k, 0.78, "cheer") })
	case "kratos":
		c.gild(func() { statue(lineKit("spartan", "kratos"), 0.72, "stand") })
	case "orestia":
		c.shape("M-24 0V-40H12V0H4V-18a10 10 0 0 0-20 0V0Z", "white")
		c.shape(rect(-27, -46, 42, 6), "yellow")
		c.at(-6, -46, 0.3, 0.3, func() { c.horse("yellow", "stand", "red") })
		c.shape(rect(24, -62, 7, 62), "white")
		c.stroke("M24-52l7-5M24-42l7-5M24-32l7-5M24-22l7-5M24-12l7-5", "line", 0.7)
		c.shape(ell(27.5, -66, 4, 5), "yellow")
	case "ardasha":
		for _, s := range []float64{-1, 1} {
			c.at(s*13, 0, s, 1, func() {
				c.shape(rect(-2, -56, 14, 56), "wall")
				c.shape("M10 0V-20C4-26 6-32 10-34L18-37C18-44 26-46 28-40L27-32L22-28V0H18V-14H14V0Z", "white")
				c.shape("M10-32C2-36-2-46 0-52C8-46 14-40 16-34Z", "yellow")
				c.shape(rect(19, -50, 8, 7), "yellow")
			})
		}
		c.shape(rect(-27, -62, 54, 7), "blue")
	case "qart_melqart":
		c.shape(poly(-13, -9, -10, -40, 10, -40, 13, -9), "white")
		c.shape(poly(-8, -40, -6, -62, 6, -62, 8, -40), "wall")
		c.shape(rect(-9, -66, 18, 4), "red")
		c.flame(0, -66, 1.3)
	case "veldria":
		c.shape("M-9-8L-7-58C-7-70 7-70 7-58L9-8Z", "wood")
		c.plain(ell(-3, -58, 1.5, 1.8), "dark")
		c.plain(ell(3, -58, 1.5, 1.8), "dark")
		c.stroke("M-4-51q4 3 8 0M-7-44h14M-8-34h16", "line", 1.2)
		c.triskele(0, -24, 7)
		c.shape("M-6-66C-14-72-14-82-8-86C-8-78-4-74 0-70C4-74 8-78 8-86C14-82 14-72 6-66Z", "yellow")
	case "solyma":
		for _, x := range []float64{-13, 13} {
			c.shape(poly(x-6, -6, x-3.6, -62, x, -70, x+3.6, -62, x+6, -6), "red")
			c.plain(poly(x-3.6, -62, x, -70, x+3.6, -62), "yellow")
			for i := range 5 {
				y := -54 + float64(i)*9
				c.stroke(line(x-1.6, y, x+1.6, y, x, y+4), "yellow", 0.9)
			}
		}
	}
}

// gild paints whatever is drawn within in gold.
func (c *canvas) gild(draw func()) {
	old := c.st
	g := *old
	g.pal = map[string]string{}
	for k, v := range old.pal {
		g.pal[k] = v
	}
	for _, k := range []string{"skin", "metal", "metal2", "white", "blue", "red", "leather", "wood", "hair", "yellow"} {
		g.pal[k] = old.pal["yellow"]
	}
	if old.id == "blackfigure" {
		for _, k := range []string{"skin", "metal", "red", "hair"} {
			g.pal[k] = "#a8752c"
		}
		g.pal["line"] = "#2b1a10"
	}
	c.st = &g
	draw()
	c.st = old
}

func (c *canvas) flame(x, y, s float64) {
	c.at(x, y, s, s, func() {
		c.shape("M-5 0C-9-7-2-9-3-16C3-12 8-7 5 0Z", "red")
		c.plain("M-2 0C-4-4 0-6 0-9C3-6 4-3 2 0Z", "yellow")
	})
}

func (c *canvas) smoke(x, y float64, col string) {
	c.f(`<path d="M%.0f %.0fc-12-12 12-20 0-34c-10-12 10-20 2-34" fill="none" stroke="%s" stroke-width="7" stroke-linecap="round" stroke-opacity=".5"/>`, x, y, c.col(col))
}

func (c *canvas) altar(x, y float64) {
	c.shape(rect(x-9, y-11, 18, 11), "white")
	c.shape(rect(x-11, y-14, 22, 3), "red")
	c.flame(x, y-14, 0.9)
	c.smoke(x+2, y-28, "stone2")
}

// ruin draws what is left of a building.
func (c *canvas) ruin(x, y, w float64) {
	w = math.Min(w, 90)
	c.at(x+w/2-20, y, 1, 1, func() {
		c.shape("M-34 0L-32-10L-24-9L-22-24L-14-21L-13-6L-4-7L-2-17L4-15L6-4L16-6L20-12L26-9L30 0Z", "stone2")
		c.shape(rect(-30, -4, 14, 5), "stone")
		c.shape(ell(14, -2, 5, 4), "stone")
		c.shape(ell(23, -1, 4, 3), "stone")
		c.stroke("M8 0c0-7-3-9-2-14M20 0c2-6 5-8 4-13", "foliage", 1.6)
	})
}

// scaffold draws a timber crane and staging.
func (c *canvas) scaffold(x, y float64) {
	c.at(x, y, 1, 1, func() {
		c.stroke("M-16 0V-40M0 0V-40M16 0V-40M-18-13H18M-18-27H18M-18-40H18M-16 0L0-13M0-13L16-27", "wood", 1.8)
		c.stroke("M26 0L34-56L44 0M34-56L6-50M34-56L52-30", "wood", 2.2)
		c.stroke("M8-50V-44", "line", 0.9)
		c.shape(rect(3, -45, 10, 7), "stone")
	})
}

// ---------- Temples ----------

// temple draws a sanctuary about 110 wide and 84 high; variant 1 is one of those the throne has founded.
func (c *canvas) temple(n string, variant int) {
	switch n {
	case "thalassos", "kratos", "orestia":
		base := 0.0
		if n == "orestia" { // a high podium with steps in front
			c.shape(rect(-50, -16, 100, 16), "white")
			for i := range 4 {
				c.shape(rect(-20-float64(i)*2, -16+float64(i)*4, 40+float64(i)*4, 4), "stone")
			}
			base = -16
		} else {
			for i := range 3 {
				c.shape(rect(-56+float64(i)*3, -4-float64(i)*4, 112-float64(i)*6, 4), "stone")
			}
			base = -12
		}
		inner := "red"
		if n == "thalassos" {
			inner = "blue"
		}
		if variant == 1 && n != "kratos" {
			inner = "yellow"
		}
		c.plain(rect(-42, base-36, 84, 36), inner)
		c.plain(rect(-8, base-26, 16, 26), "dark")
		c.columns(-44, 44, base, 34, 6, "white", "yellow")
		c.shape(rect(-50, base-44, 100, 9), "white")
		for i := range 11 { // painted triglyphs
			c.plain(rect(-48+float64(i)*9.4, base-43, 3.6, 7), "blue")
		}
		c.shape(poly(-54, base-44, 0, base-68, 54, base-44), "red")
		c.shape(poly(-43, base-46, 0, base-64, 43, base-46), []string{"blue", "yellow"}[variant%2])
		// Gilded figures in the gable.
		c.plain(ell(0, base-53, 4.4, 6), "yellow")
		c.plain("M-9-"+f0(-base+47)+"l-12 0l9-6ZM9-"+f0(-base+47)+"l12 0l-9-6Z", "yellow")
		for _, x := range []float64{-54, 0, 54} {
			y := base - 45
			if x == 0 {
				y = base - 69
			}
			c.shape(fmt.Sprintf("M%.0f %.0fq-6-4 0-10q6 6 0 10Z", x, y), "yellow")
		}
	case "ardasha": // the fire on its stepped tower
		for i := range 4 {
			k := float64(i)
			c.shape(rect(-50+k*8, -11-k*11, 100-k*16, 11), []string{"wall", "wall2"}[i%2])
			c.plain(rect(-50+k*8, -9-k*11, 100-k*16, 2.6), []string{"blue", "white"}[i%2])
		}
		c.shape(rect(-15, -66, 30, 22), "wall")
		c.plain(rect(-5, -60, 10, 16), "dark")
		c.shape(rect(-18, -71, 36, 5), "yellow")
		c.flame(0, -71, 1.5)
	case "qart_melqart": // two free-standing pillars before a flat-roofed shrine
		c.shape(rect(-52, -7, 104, 7), "stone")
		c.shape(rect(-34, -50, 68, 43), "wall")
		c.shape("M-38-50C-36-56-40-58-41-62H41C40-58 36-56 38-50Z", "yellow")
		c.plain(rect(-34, -47, 68, 3), "red")
		c.plain(rect(-9, -34, 18, 27), "dark")
		c.at(0, -55, 0.7, 0.7, func() { c.emblem("crescent", 1) })
		for _, x := range []float64{-45, 45} {
			c.shape(rect(x-4, -60, 8, 53), []string{"yellow", "green"}[btoi(x > 0)])
			c.shape("M"+f0(x-7)+"-60C"+f0(x-8)+"-68 "+f0(x+8)+"-68 "+f0(x+7)+"-60Z", "yellow")
		}
	case "veldria": // a tall square shrine in a grove, within a painted verandah
		c.shape(rect(-46, -7, 92, 7), "stone")
		c.columns(-42, 42, -7, 20, 7, "wood", "red")
		c.shape(poly(-52, -28, -20, -42, 20, -42, 52, -28), "roof")
		c.shape(rect(-20, -62, 40, 20), "wall")
		c.plain(rect(-20, -53, 40, 3), "red")
		c.shape(poly(-27, -62, 0, -86, 27, -62), "roof")
		c.triskele(0, -51, 6)
		c.at(-64, 0, 1, 1, func() { c.tree("oak", 0, 0, 1) })
		if variant == 0 {
			c.at(64, 0, 1, 1, func() { c.tree("oak", 0, 0, 1) })
		}
	case "solyma": // the pylon, with its flagstaffs and painted kings
		for _, s := range []float64{-1, 1} {
			c.at(s*31, 0, s, 1, func() {
				c.stroke(line(-6, -4, -6, -84), "wood", 2)
				c.shape("M-6-84L12-80L-6-75Z", []string{"red", "blue"}[btoi(s > 0)])
				c.shape(poly(-21, 0, -17, -58, 19, -58, 25, 0), "wall")
				c.shape("M-20-58C-18-62-20-64-21-66H23C22-64 20-62 22-58Z", "blue")
				c.at(-2, -10, 0.38, 0.38, func() {
					c.soldier(kit{helmet: "none", body: "bare", cloth: "white", trim: "blue", shield: "none", weapon: "club", hair: "long"}, "strike")
				})
				c.plain(rect(8, -48, 8, 3), "red")
				c.plain(rect(8, -42, 8, 3), "green")
				c.plain(rect(8, -36, 8, 3), "blue")
			})
		}
		c.shape(rect(-12, -40, 24, 40), "wall2")
		c.plain(rect(-7, -30, 14, 30), "dark")
		c.shape(ell(0, -36, 4, 4), "red")
		c.plain("M-4-37C-10-41-16-39-19-36C-14-34-8-33-4-35ZM4-37C10-41 16-39 19-36C14-34 8-33 4-35Z", "blue")
	}
}

func f0(v float64) string { return fmt.Sprintf("%.0f", v) }

// ---------- The land and the life of the city ----------

func (c *canvas) fields(v City) {
	rich := math.Max(0, math.Min(1, (v.Soil-40)/60))
	for i := range 4 {
		x := 8 + float64(i)*58
		fill := "hill"
		switch {
		case v.Fallow && i%2 == 0:
			fill = "foliage"
		case rich < 0.25:
			fill = "stone2"
		}
		c.shape(poly(x+8, streetY-8, x+56, streetY-8, x+50, cityH-18, x-6, cityH-18), fill)
		for r := range 5 {
			fx := x + 4 + float64(r)*10
			c.stroke(line(fx+4, streetY-6, fx-4, cityH-20), "line", 0.5)
			if fill == "hill" && float64(r) < 2+rich*4 {
				c.wheat(fx+3, streetY+7, 0.6+rich*0.25)
				c.wheat(fx, streetY+19, 0.6+rich*0.25)
			}
		}
	}
	// A ploughman, or sheep on the resting land.
	if v.Fallow {
		for _, x := range []float64{92, 112, 200} {
			c.shape(ell(x, streetY+10, 7, 4.6), "white")
			c.shape(ell(x+7, streetY+7, 2.6, 2.4), "dark")
			c.stroke(line(x-3, streetY+14, x-3, streetY+18), "dark", 1.2)
			c.stroke(line(x+3, streetY+14, x+3, streetY+18), "dark", 1.2)
		}
	}
}

// hulls is how many ships are drawn: one for each dozen or part of it, up to five.
func (v City) hulls() int { return min(5, (v.Ships+11)/12) }

func (c *canvas) harbour(v City) {
	n := v.Nation
	y := streetY + 2
	c.shape(fmt.Sprintf("M560 %.0fC600 %.0f 640 %.0f 700 %.0fH1000V%.0fH540C556 %.0f 548 %.0f 560 %.0fZ", y+12, y+4, y, y, cityH, y+34, y+22, y+12), "water")
	for r := range 4 {
		yy := y + 6 + float64(r)*8
		s := fmt.Sprintf("M%.0f %.0f", 590-float64(r)*8, yy)
		for x := 590.0; x < 990; x += 12 {
			s += "q3-4 6 0t6 0"
		}
		c.stroke(s, "water2", 1.2)
	}
	for i := range v.hulls() {
		c.ship(640+float64(i)*78, y+22-float64(i%2)*7, 0.56, i%2 == 0, livery[n].cloth)
	}
	if n == "thalassos" {
		c.dolphin(596, y+22, 0.5)
	}
	if n == "solyma" {
		c.bush("palm", 566, y+16, 0.7)
	}
}

func (c *canvas) life(v City, d *dice) {
	if v.Building {
		c.scaffold(568, 144)
	}
	switch {
	case v.Festival: // garlands across the street, and dancers
		for i := range 6 {
			c.stroke(fmt.Sprintf("M%.0f 150q14 12 28 0", 372+float64(i)*28), []string{"red", "yellow", "green"}[i%3], 2.4)
		}
		for i := range 5 {
			k := folkKit(v.Nation, i)
			k.weapon = "none"
			c.at(400+float64(i)*24, streetY+16, 0.3, 0.3, func() { c.soldier(k, []string{"cheer", "speak"}[i%2]) })
		}
	case v.Order < 30: // smoke over the roofs and an angry crowd
		c.smoke(340, 118, "dark")
		c.smoke(470, 106, "dark")
		c.flame(340, 128, 1)
		for i := range 6 {
			k := folkKit(v.Nation, i)
			k.weapon = []string{"club", "scythe"}[i%2]
			c.at(396+float64(i)*20, streetY+17, 0.3, 0.3, func() { c.soldier(k, "strike") })
		}
	default:
		for i := range 3 {
			k := folkKit(v.Nation, i)
			k.weapon = "none"
			c.at(430+float64(i)*42+d.between(-6, 6), streetY+16, 0.28, 0.28, func() { c.soldier(k, []string{"walk", "speak", "stand"}[i]) })
		}
	}
}

// ---------- In words ----------

var templeInWords = map[string][2]string{
	"thalassos":    {"a temple with white columns before a blue wall and gilded figures in its red gable", "temple with yellow walls"},
	"orestia":      {"a temple on a high podium with a painted gable", "temple with a golden gable"},
	"kratos":       {"a stern temple with pale columns on black steps and a red roof", "temple"},
	"ardasha":      {"a stepped tower in bands of blue and white with the sacred fire burning on top", "fire tower"},
	"qart_melqart": {"a flat-roofed shrine behind two pillars, one of gold and one of green", "shrine with twin pillars"},
	"veldria":      {"a tall timber shrine in an oak grove", "timber shrine"},
	"solyma":       {"a temple gateway of two sloping towers painted with kings, with banners flying from its staffs", "painted gateway"},
}

func listed(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

var small = []string{"no", "one", "two", "three", "four", "five", "six"}

// Words describes the picture.
func (v City) Words() string {
	n := v.Nation
	var out strings.Builder
	fmt.Fprintf(&out, "%s, in the manner of %s.", v.Name, styleOf(cityStyle, n).manner)
	var standing, fallen []string
	for _, w := range works {
		if v.Works >= w.at {
			standing = append(standing, w.names[n])
		} else if v.Peak >= w.at {
			fallen = append(fallen, w.names[n])
		}
	}
	if len(standing) > 0 {
		fmt.Fprintf(&out, " Among its houses you can see %s.", listed(standing))
	} else {
		out.WriteString(" It is little more than houses.")
	}
	if len(fallen) > 0 {
		fmt.Fprintf(&out, " Rubble and weeds mark where %s once stood.", listed(fallen))
	}
	if v.Building {
		out.WriteString(" Cranes and scaffolding are up.")
	}
	t := templeInWords[n]
	where := " On the hill beside the town stands "
	switch {
	case v.Temples < 25:
		where = " On the hill beside the town stands, small and poorly kept, "
	case v.Temples >= 70:
		where = " Over the town towers "
	}
	out.WriteString(where + t[0])
	switch g := min(3, v.GreatTemples); {
	case g == 1:
		fmt.Fprintf(&out, ", and near it a new %s that you founded", t[1])
	case g > 1:
		fmt.Fprintf(&out, ", with %s more sanctuaries that you founded around it", small[g])
	}
	out.WriteString(".")
	if v.Rites {
		out.WriteString(" Smoke rises from the altar.")
	}
	switch {
	case v.Walls < 12:
		out.WriteString(" It has no walls to speak of.")
	case v.Walls < 40:
		out.WriteString(" Its walls are low.")
	case v.Walls < 70:
		out.WriteString(" Strong walls with towers run before it.")
	default:
		out.WriteString(" High walls with many towers run before it.")
	}
	switch v.hulls() {
	case 0:
		out.WriteString(" The water is empty of warships.")
	case 1:
		out.WriteString(" A few warships lie at the quay.")
	case 2, 3:
		out.WriteString(" A squadron of warships rides at anchor.")
	default:
		out.WriteString(" A great fleet of warships rides at anchor.")
	}
	switch {
	case v.Fallow:
		out.WriteString(" Sheep graze on the resting fields.")
	case v.Soil < 50:
		out.WriteString(" The fields are thin and grey.")
	default:
		out.WriteString(" Wheat stands in the fields.")
	}
	if v.Forests < 30 {
		out.WriteString(" The hills are nearly bare of trees.")
	}
	switch {
	case v.Festival:
		out.WriteString(" Across the streets hang garlands, where townsfolk dance in festival.")
	case v.Order < 30:
		out.WriteString(" Dark smoke curls above the roofs while an angry crowd surges through the street.")
	}
	return out.String()
}
