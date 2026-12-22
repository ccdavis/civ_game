package art

import (
	"fmt"
	"math"
)

// Picture is anything that can be drawn and described.
type Picture interface {
	SVG() string
	Words() string
}

// Muster is the realm's army on parade before its general.
type Muster struct {
	Nation, Doctrine string
	Troops           int
	Training         float64
	Walls            float64
}

func (m Muster) SVG() string {
	c := &canvas{st: styleOf(battleStyle, m.Nation)}
	d := newDice("muster" + m.Nation)
	c.open(battleW, battleH)
	if m.Walls >= 12 {
		c.wall(m.Nation, 0, 112, battleW, 18+m.Walls*0.32, 7)
	}
	c.shape(rect(0, 112, battleW, battleH-112), "earth")
	heavy, light := lineKit(m.Doctrine, m.Nation), lightKit(m.Doctrine, m.Nation)
	n := min(12, (m.Troops+899)/900)
	ragged := math.Max(0, 70-m.Training) / 6
	for i := range n { // the rear rank, seen between the shoulders of the front
		c.at(236+float64(i)*46+22, groundY-14+d.between(-ragged, ragged)*0.6, 0.86, 0.86, func() { c.soldier(light, "stand") })
	}
	for i := range n {
		how := "stand"
		if ragged > 4 && i%4 == 2 {
			how = "speak"
		}
		c.at(236+float64(i)*46, groundY+d.between(-ragged, 0)*0.5, 1, 1, func() { c.soldier(heavy, how) })
	}
	c.at(0, groundY, 1, 1, func() { c.standard(Side{Nation: m.Nation}, 206) })
	if n == 0 { // no one left to parade
		return c.finish(battleW, battleH)
	}
	hk, mount := horseKit(m.Doctrine, m.Nation)
	c.at(96, groundY, 1, 1, func() {
		if mount == "elephant" {
			c.elephant(hk)
		} else {
			c.rider(hk, "stand")
		}
	})
	// The general faces the ranks.
	general := heavy
	general.cloth, general.weapon, general.shield = "purple", "none", "none"
	c.at(880, groundY, -1.06, 1.06, func() { c.soldier(general, "speak") })
	return c.finish(battleW, battleH)
}

func (m Muster) Words() string {
	if m.Troops <= 0 {
		return fmt.Sprintf("In the manner of %s. The parade ground before the city walls is empty but for the standard.", styleOf(battleStyle, m.Nation).manner)
	}
	order := "in ranks as straight as a wall"
	switch {
	case m.Training < 45:
		order = "in ragged lines, some still talking among themselves"
	case m.Training < 70:
		order = "in fair order"
	}
	size := "A great army stands"
	if m.Troops < 3000 {
		size = "A handful of companies stands"
	} else if m.Troops < 7000 {
		size = "The army stands"
	}
	mount := "Cavalry waits"
	if m.Doctrine == "carthaginian" {
		mount = "A war elephant with a tower on its back waits"
	}
	return fmt.Sprintf("In the manner of %s. %s %s before the city walls: %s. %s on the flank while the general addresses the ranks.", styleOf(battleStyle, m.Nation).manner, size, order, armyInWords[m.Doctrine], mount)
}

// March is a foreign column on the road.
type March struct {
	Artist, Nation, Name, Doctrine, Home string
}

func (m March) SVG() string {
	c := &canvas{st: styleOf(battleStyle, m.Artist)}
	d := newDice("march" + m.Nation)
	c.open(battleW, battleH)
	if !c.st.bare {
		c.hills(battleW, 116, 22, "ground2", d, 5)
	}
	for _, x := range []float64{40, 210, 560, 780, 950} {
		c.tree(treeOf[m.Home], x, 122+d.between(-4, 6), 0.75)
	}
	c.shape(rect(0, 118, battleW, battleH-118), "earth")
	c.shape(rect(0, groundY-6, battleW, 15), "hill")
	heavy, light := lineKit(m.Doctrine, m.Nation), lightKit(m.Doctrine, m.Nation)
	hk, mount := horseKit(m.Doctrine, m.Nation)
	c.at(880, groundY, 1, 1, func() { c.rider(hk, "stand") })
	c.at(0, groundY, 1, 1, func() { c.standard(Side{Nation: m.Nation}, 806) })
	for i := range 9 {
		c.at(756-float64(i)*44, groundY, 1, 1, func() { c.soldier(heavy, "walk") })
	}
	if mount == "elephant" {
		c.at(270, groundY, 1, 1, func() { c.elephant(hk) })
	} else {
		for i := range 4 {
			c.at(344-float64(i)*42, groundY, 1, 1, func() { c.soldier(light, "walk") })
		}
	}
	// The baggage.
	c.at(120, groundY, 0.8, 0.8, func() { c.horse("bay", "stand", "red") })
	c.shape("M40 146L34 120H84L80 146Z", "wood")
	c.plain("M36 120Q60 98 82 120Z", "white")
	c.shape(ell(48, 150, 9, 9), "wood")
	c.shape(ell(74, 150, 9, 9), "wood")
	return c.finish(battleW, battleH)
}

func (m March) Words() string {
	return fmt.Sprintf("In the manner of %s. The army of %s comes along the road in a long column, with its standard and a horseman at the head and a loaded cart behind: %s.", styleOf(battleStyle, m.Artist).manner, m.Name, armyInWords[m.Doctrine])
}

// Envoys is an embassy from another realm.
type Envoys struct{ Artist, Doctrine, Nation, Name string }

func (e Envoys) SVG() string {
	c := &canvas{st: styleOf(battleStyle, e.Artist)}
	c.open(battleW, battleH)
	// A hall with painted columns and hangings.
	c.shape(rect(0, groundY-2, battleW, battleH-groundY+2), "earth")
	for i := range 8 {
		x := 40 + float64(i)*131.5
		c.shape(rect(x-7, 26, 14, 132), []string{"red", "blue"}[i%2])
		c.shape(rect(x-11, 20, 22, 8), "yellow")
		c.shape(rect(x-11, 152, 22, 7), "white")
		if i < 7 {
			c.stroke(fmt.Sprintf("M%.0f 24q%.0f 26 117.5 0", x+7, 58.7), "green", 3)
			c.plain(ell(x+66, 37, 3, 3), "yellow")
		}
	}
	// The ruler enthroned upon steps, with a guard on either side.
	c.shape(rect(150, 148, 130, 11), "stone")
	c.shape(rect(164, 138, 102, 11), "stone")
	guard := lineKit(e.Doctrine, e.Artist)
	c.at(110, groundY, 1, 1, func() { c.soldier(guard, "stand") })
	c.at(316, groundY, 1, 1, func() { c.soldier(guard, "stand") })
	c.shape("M184 138V68L194 58L200 68V104H232V138H224V114H194V138Z", "yellow")
	c.at(209, 138, 0.98, 0.98, func() {
		ruler := kit{helmet: "none", body: "robe", cloth: "purple", trim: "yellow", shield: "none", weapon: "none", hair: "long", beard: true}
		c.seated(ruler)
	})
	// Three envoys: one speaks, one carries a branch, one brings a gift.
	l := livery[e.Nation]
	k := kit{helmet: "none", body: "robe", cloth: l.cloth, trim: l.trim, shield: "none", weapon: "none", hair: "short", beard: true}
	if e.Nation == "ardasha" {
		k.helmet, k.crest = "tiara", "yellow"
	}
	if e.Nation == "qart_melqart" {
		k.helmet, k.crest = "conical", "purple"
	}
	if e.Nation == "veldria" {
		k.body, k.trim, k.hair = "trousers", "yellow", "long"
	}
	c.at(470, groundY, -1, 1, func() { c.soldier(k, "speak") })
	c.at(570, groundY, -1, 1, func() { c.soldier(k, "speak") })
	c.at(538, 104, 1, 1, func() {
		c.stroke("M0 8C-6-10-4-24 2-36", "trunk", 2.4)
		c.plain("M2-36q-12 2-12 10q10 0 12-10ZM-2-22q-12 0-13 9q11 1 13-9ZM0-28q12-2 15 7q-12 3-15-7ZM-3-12q12-3 15 6q-12 4-15-6Z", "foliage")
	})
	c.at(690, groundY, -1, 1, func() { c.soldier(k, "speak") })
	c.at(655, 104, 1, 1, func() { // a great painted jar
		c.shape("M-9 22C-22 10-20-14-8-20V-28H8V-20C20-14 22 10 9 22Z", "yellow")
		c.plain("M-17-4h34v7h-34Z", "accent")
		c.stroke("M-8-25C-18-26-19-14-15-10M8-25C18-26 19-14 15-10", "yellow", 2.6)
	})
	c.at(0, groundY, 1, 1, func() { c.standard(Side{Nation: e.Nation}, 770) })
	c.at(840, groundY, -0.95, 0.95, func() { c.horse("white", "stand", "red") })
	return c.finish(battleW, battleH)
}

func (e Envoys) Words() string {
	return fmt.Sprintf("In the manner of %s. You sit enthroned in purple between two guards, in a hall of red and blue columns hung with garlands. Before you stand three envoys of %s: one speaks, one holds out a green branch, and one brings a great painted jar.", styleOf(battleStyle, e.Artist).manner, e.Name)
}

// seated draws a robed figure on a throne whose seat is 36 above 0.
func (c *canvas) seated(k kit) {
	foot := pt{19, -4}
	neck, head := pt{-3, -70}, pt{-2, -80}
	c.joined("leather", limb(foot, 3, pt{foot.x + 9, foot.y + 1}, 2))
	c.shape("M-10-70C-14-52-12-34-8-30L14-28L15-6L25-6L27-38C22-46 10-46 5-46L5-70Z", k.cloth)
	c.stroke(line(14, -9, 26, -9), k.trim, 2.4)
	c.stroke(line(-10, -44, 6, -46), k.trim, 2.2)
	c.head(k, pose{}, neck, head)
	c.stroke("M-8-88L-5-93L-2-89L2-94L4-88Z", "yellow", 2.4)
	c.joined("skin", limb(pt{0, -64}, 4, pt{12, -54}, 3.4), limb(pt{12, -54}, 3.4, pt{24, -60}, 2.6))
	c.stroke(line(25, -4, 25, -86), "yellow", 2.4)
	c.shape(ell(25, -88, 3.6, 3.6), "yellow")
}

// Scholars is the realm's learned at their work.
type Scholars struct{ Nation, Focus string }

func (s Scholars) SVG() string {
	c := &canvas{st: styleOf(cityStyle, s.Nation)}
	c.open(battleW, battleH)
	c.shape(rect(0, groundY-2, battleW, battleH-groundY+2), "earth")
	// A shaded colonnade with a garden beyond it.
	for i := range 6 {
		c.tree(treeOf[s.Nation], 90+float64(i)*170, 138, 1.15)
	}
	c.shape(rect(0, 24, battleW, 10), "roof")
	for i := range 7 {
		x := 28 + float64(i)*157
		c.shape(poly(x-8, groundY-2, x-6.5, 40, x+6.5, 40, x+8, groundY-2), "white")
		c.shape(rect(x-11, 34, 22, 7), "blue")
		c.plain(rect(x-7.4, 124, 14.8, 32), "red")
	}
	l := livery[s.Nation]
	k := kit{helmet: "none", body: "robe", cloth: "white", trim: l.cloth, shield: "none", weapon: "none", hair: "short", beard: true}
	if l.cloth == "white" {
		k.trim = "blue"
	}
	young := k
	young.beard, young.cloth = false, l.cloth
	if l.cloth == "white" {
		young.cloth = "yellow"
	}
	person := func(x, face float64, kk kit, how string) {
		c.at(x, groundY, face, 1, func() { c.soldier(kk, how) })
	}
	// A chest of scrolls.
	c.at(168, groundY, 1, 1, func() {
		for i := range 5 {
			c.shape(rect(-15+float64(i)*6.4, -44+float64(i%2)*5, 5, 26), "white")
			c.shape(ell(-12.5+float64(i)*6.4, -44+float64(i%2)*5, 3.2, 1.8), "red")
		}
		c.shape(rect(-19, -24, 38, 24), "wood")
	})
	person(250, 1, k, "speak")
	person(700, -1, young, "speak")
	person(780, -1, young, "stand")
	switch s.Focus {
	case "agronomy":
		c.at(430, groundY, 1, 1, func() { // a plough and a sheaf
			c.stroke("M-70-4L30-24L84-34M-46-8L-66-44M-20-14L-4 2", "wood", 5)
			c.shape("M-12-8L12 4L-6 4Z", "metal")
		})
		for i := range 6 {
			c.wheat(540+float64(i)*14, groundY, 1.7)
		}
	case "mechanics":
		c.at(500, groundY, 1, 1, func() { // a water wheel and gearing
			c.shape(ell(0, -48, 48, 48), "wood")
			c.shape(ell(0, -48, 39, 39), "ground")
			for i := range 6 {
				a := float64(i) * math.Pi / 6
				c.stroke(line(-math.Cos(a)*44, -48-math.Sin(a)*44, math.Cos(a)*44, -48+math.Sin(a)*44), "wood", 3)
			}
			c.shape(ell(0, -48, 8, 8), "metal")
			c.shape(ell(72, -22, 21, 21), "metal")
			for i := range 10 {
				a := float64(i) * math.Pi / 5
				c.shape(ell(72+math.Cos(a)*22, -22+math.Sin(a)*22, 3.4, 3.4), "metal")
			}
			c.shape(ell(72, -22, 6, 6), "wood")
		})
	case "civic":
		c.at(490, groundY, 1, 1, func() { // the scales, with weights and heaps of coin
			c.stroke("M0 0V-92M-52-82H52", "metal", 4)
			for _, x := range []float64{-52, 52} {
				c.stroke(line(x, -82, x-20, -42), "line", 1)
				c.stroke(line(x, -82, x+20, -42), "line", 1)
				c.shape(fmt.Sprintf("M%.0f-42h48q-24 24-48 0Z", x-24), "metal")
				for i := range 4 {
					c.shape(ell(x-10+float64(i)*7, -45, 4.6, 3), "yellow")
				}
			}
			c.shape(rect(-26, -8, 52, 8), "stone")
		})
	case "philosophy":
		c.at(500, groundY, 1, 1, func() { // the sphere of the heavens
			c.shape(ell(0, -58, 40, 40), "blue")
			c.stroke("M-40-58a40 13 0 0 0 80 0M0-98a14 40 0 0 0 0 80M-34-80L34-36", "yellow", 2.6)
			for _, q := range [][2]float64{{-16, -76}, {12, -84}, {20, -52}, {-10, -40}, {-24, -56}} {
				c.plain(ell(q[0], q[1], 2.4, 2.4), "white")
			}
			c.stroke("M0-18V-6M-22 0L0-10L22 0", "metal", 4)
		})
		person(610, -1, k, "stand")
	default:
		person(470, -1, young, "speak")
		person(560, 1, k, "speak")
	}
	person(880, -1, k, "stand")
	return c.finish(battleW, battleH)
}

func (s Scholars) Words() string {
	doing := map[string]string{
		"agronomy":   "around a new plough and sheaves of tall wheat",
		"mechanics":  "around a model water wheel and its toothed gears",
		"civic":      "around a great pair of scales heaped with coin",
		"philosophy": "around a blue globe of the heavens set with stars",
	}[s.Focus]
	if doing == "" {
		doing = "in quiet discourse beneath the portico"
	}
	return fmt.Sprintf("In the manner of %s. In a shaded colonnade with a garden beyond, bearded scholars in white and their young pupils stand %s. A chest of scrolls stands open.", styleOf(cityStyle, s.Nation).manner, doing)
}

// Camp is the army's camp in the field.
type Camp struct {
	Nation, Doctrine, Home string
	Ruler, Sick            bool
}

func (m Camp) SVG() string {
	c := &canvas{st: styleOf(battleStyle, m.Nation)}
	d := newDice("camp" + m.Nation)
	c.open(battleW, battleH)
	if !c.st.bare {
		c.hills(battleW, 112, 20, "ground2", d, 6)
	}
	for _, x := range []float64{30, 960, 905} {
		c.tree(treeOf[m.Home], x, 124, 0.95)
	}
	c.shape(rect(0, 120, battleW, battleH-120), "earth")
	l := livery[m.Nation]
	tent := func(x, s float64, col string) {
		c.at(x, groundY-4, s, s, func() {
			c.shape("M-46 0L-34-44L0-70L34-44L46 0Z", col)
			c.shape("M-10 0L0-52L10 0Z", "dark")
			c.stroke("M-34-44L34-44M-20 0L-14-54M20 0L14-54", "line", 0.9)
			c.stroke("M0-70V-82", "wood", 2)
			c.plain("M0-82L15-77L0-72Z", "red")
		})
	}
	tent(120, 0.86, "white")
	tent(230, 0.86, l.cloth)
	tent(840, 0.86, "white")
	if m.Ruler {
		tent(700, 1.32, "purple")
	} else {
		tent(710, 1.0, l.cloth)
	}
	k := lineKit(m.Doctrine, m.Nation)
	c.at(320, groundY, 1, 1, func() { c.soldier(k, "stand") })
	c.at(612, groundY, -1, 1, func() { c.soldier(k, "stand") })
	c.at(0, groundY, 1, 1, func() { c.standard(Side{Nation: m.Nation}, 576) })
	rest := k
	rest.helmet, rest.shield, rest.weapon = "none", "none", "none"
	c.at(398, groundY, 1, 1, func() { c.soldier(rest, "kneel") })
	c.at(506, groundY, -1, 1, func() { c.soldier(rest, "kneel") })
	c.stroke("M436 158L470 150M470 158L436 150", "trunk", 5)
	c.flame(453, 151, 2.2)
	c.smoke(455, 112, "stone2")
	c.at(376, 128, 0.9, 0.9, func() { c.turned(0, 14, 90, func() { c.shield(k, 0.6) }) })
	if m.Sick {
		for i := range 2 {
			c.at(196+float64(i)*70, groundY+4, 1, 1, func() { c.turned(-34, -5, 84, func() { c.soldier(rest, "stand") }) })
		}
	}
	return c.finish(battleW, battleH)
}

func (m Camp) Words() string {
	s := fmt.Sprintf("In the manner of %s. Evening in the camp: tents with red pennants, two men warming their hands at a fire, and sentries by the standard.", styleOf(battleStyle, m.Nation).manner)
	if m.Ruler {
		s += " The great purple tent is yours."
	}
	if m.Sick {
		s += " Sick men lie on the ground before the tents."
	}
	return s
}
