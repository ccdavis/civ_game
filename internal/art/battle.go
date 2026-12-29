package art

import (
	"fmt"
	"math"
	"strings"
)

// Side is one army in a battle picture.
type Side struct {
	Nation, Name, Doctrine string
	Tactic                 string // "" before the first round: the army drawn up and waiting
	Troops, Fallen         int
	Militia                bool    // mostly citizens called from the fields
	Walls                  float64 // strength of the walls it fights from, 0 for none
	Ruler                  bool
}

// Battle is a moment of a battle. The side whose picture it is stands on the left.
type Battle struct {
	Artist       string // the realm that made the picture
	Home         string // the realm whose land it is
	Terrain      string
	Ours, Theirs Side
	Edge         float64 // above 0 we are pressing them back, below 0 they are pressing us
	Landing      string  // "ours" or "theirs" came by sea, if either
}

const battleW, battleH, groundY = 1000.0, 176.0, 158.0

var aggressive = map[string]bool{"phalanx_push": true, "flank_cavalry": true, "irregular_ambush": true, "chariot_shock": true}
var givingWay = map[string]bool{"feigned_retreat": true, "orderly_withdraw": true}

func (c *canvas) open(w, h float64) {
	c.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f">`, w, h)
	c.plain(rect(0, 0, w, h), "ground")
}

func (c *canvas) finish(w, h float64) string {
	c.st.border(c, 0, w, false)
	c.st.border(c, h-bandH, w, true)
	if c.st.over != nil {
		c.st.over(c, w, h)
	}
	c.stroke(rect(1, 1, w-2, h-2), "bandline", 2)
	c.WriteString("</svg>")
	return c.String()
}

// SVG draws the battle.
func (b Battle) SVG() string {
	c := &canvas{st: styleOf(battleStyle, b.Artist)}
	d := newDice(b.Terrain + b.Ours.Tactic + b.Theirs.Tactic + b.Theirs.Nation)
	c.open(battleW, battleH)
	b.landscape(c, d)

	front := battleW/2 + math.Max(-1, math.Min(1, b.Edge))*62
	gap := 74.0
	switch {
	case b.Ours.Tactic == "" || b.Theirs.Tactic == "":
		gap = 110
	case givingWay[b.Ours.Tactic] || givingWay[b.Theirs.Tactic]:
		gap = 56
	case b.Ours.Tactic == "skirmish_harass" || b.Theirs.Tactic == "skirmish_harass":
		gap = 66
		if aggressive[b.Ours.Tactic] || aggressive[b.Theirs.Tactic] {
			gap = 40
		}
	case aggressive[b.Ours.Tactic] || aggressive[b.Theirs.Tactic]:
		gap = 26
	}
	total := math.Max(1, float64(b.Ours.Troops+b.Theirs.Troops))
	ranks := func(s Side) int {
		low := 4.0
		if float64(s.Troops) < total*0.12 {
			low = 2 // all but gone
		}
		return int(math.Max(low, math.Min(10, math.Round(14*float64(s.Troops)/total))))
	}
	c.f(`<svg x="0" y="%.0f" width="%.0f" height="%.0f" viewBox="0 %.0f %.0f %.0f">`, bandH, battleW, battleH-2*bandH, bandH, battleW, battleH-2*bandH)
	c.fallen(b.Theirs, front+gap*0.5, -1, total)
	c.fallen(b.Ours, front-gap*0.5, 1, total)
	c.at(front+gap, groundY, -1, 1, func() { c.formation(b.Theirs, b.Ours, ranks(b.Theirs), b.Home, d) })
	c.at(front-gap, groundY, 1, 1, func() { c.formation(b.Ours, b.Theirs, ranks(b.Ours), b.Home, d) })
	c.volleys(b.Ours, b.Theirs, front-gap, front+gap, 1, d)
	c.volleys(b.Theirs, b.Ours, front+gap, front-gap, -1, d)
	c.WriteString("</svg>")
	return c.finish(battleW, battleH)
}

func (b Battle) landscape(c *canvas, d *dice) {
	kind := treeOf[b.Home]
	soil := func() {
		c.shape(rect(0, groundY-1, battleW, battleH-groundY), "earth")
	}
	switch b.Terrain {
	case "hills":
		if !c.st.bare {
			c.hills(battleW, 108, 34, "ground2", d, 5)
		}
		c.hills(battleW, 132, 26, "earth", d, 7)
		for _, x := range []float64{70, 330, 690, 930} {
			c.tree(kind, x, 122+d.between(-6, 4), 0.62)
		}
		soil()
	case "pass":
		c.cliffs(battleW, groundY)
		soil()
	case "river":
		if !c.st.bare {
			c.hills(battleW, 112, 16, "ground2", d, 6)
		}
		c.tree(kind, 60, 130, 0.8)
		c.tree(kind, 940, 130, 0.8)
		soil()
		c.f(`<svg x="430" y="%.0f" width="140" height="%.0f">`, 96.0, battleH-96)
		c.waves(0, 0, 140, battleH-96)
		c.WriteString("</svg>")
		c.stroke(fmt.Sprintf("M430 96C424 116 436 140 428 %.0fM570 96C576 116 564 140 572 %.0f", battleH, battleH), "line", 1.6)
		for _, x := range []float64{420, 580} {
			c.bush("palm", x, 118, 0.7)
		}
	case "coastal":
		c.waves(0, 78, battleW, 46)
		for i, x := range []float64{150, 400, 640, 860} {
			if i%2 == 0 {
				c.dolphin(x, 96, 0.8)
			}
		}
		if b.Landing != "" {
			sail := livery[b.Theirs.Nation].cloth
			x, s := 860.0, -1.0
			if b.Landing == "ours" {
				sail, x, s = livery[b.Ours.Nation].cloth, 140, 1
			}
			for i := range 2 {
				c.at(x+s*float64(i)*170, 96+float64(i)*8, -s, 1, func() { c.ship(0, 0, 0.95-float64(i)*0.2, true, sail) })
			}
		}
		c.shape(fmt.Sprintf("M0 118Q250 110 500 118T1000 118V%.0fH0Z", battleH), "earth")
	default: // plain, and before the walls
		if !c.st.bare {
			c.hills(battleW, 122, 10, "ground2", d, 5)
		}
		soil()
		for i := range 14 {
			c.wheat(30+float64(i)*72+d.between(-14, 14), 136+d.between(-6, 8), 0.62)
		}
	}
	// The walls, if one side fights from them.
	for i, s := range []Side{b.Ours, b.Theirs} {
		if s.Walls <= 0 || b.Terrain != "siege" {
			continue
		}
		h := 46 + math.Min(100, s.Walls)*0.36
		x := 0.0
		if i == 1 {
			x = battleW - 300
		}
		c.wall(s.Nation, x, groundY, 300, h, 3)
		gate := x + 226
		if i == 1 {
			gate = x + 46
		}
		c.shape(fmt.Sprintf("M%.0f %.0fv-26q13-15 26 0v26Z", gate, groundY), "dark")
		for j := range 3 { // archers on the wall
			ax, face := x+70+float64(j)*62, 1.0
			if i == 1 {
				ax, face = x+230-float64(j)*62, -1
			}
			c.at(ax, groundY-h+4, 0.42*face, 0.42, func() { c.soldier(lightKit(s.Doctrine, s.Nation).with("bow"), "shoot") })
		}
	}
}

// formation draws an army with its front at 0 and the enemy ahead of it to the right.
func (c *canvas) formation(s, foe Side, n int, home string, d *dice) {
	if s.Troops <= 0 {
		return // no one is left standing
	}
	heavy, light := lineKit(s.Doctrine, s.Nation), lightKit(s.Doctrine, s.Nation)
	man := func(k kit, how string, x, y, scale, face float64) {
		c.at(x, y, scale*face, scale, func() { c.soldier(k, how) })
	}
	who := func(i int, k kit) kit {
		if s.Militia && i%4 != 3 {
			return folkKit(s.Nation, i)
		}
		return k
	}
	tree := treeOf[home]
	switch s.Tactic {
	case "":
		c.standard(s, -float64(n)*38-20)
		for i := n - 1; i >= 0; i-- {
			man(who(i, heavy), "stand", -float64(i)*38, 0, 1, 1)
		}
		c.captain(s, -float64(n)*38-90)
	case "phalanx_push":
		c.captain(s, -float64(n)*37-100)
		c.standard(s, -float64(n)*37-20)
		loose := foe.Tactic == "feigned_retreat" || foe.Tactic == "skirmish_harass"
		for i := n - 1; i >= 0; i-- {
			x, how := -float64(i)*37, "march"
			if i < 3 {
				how = "thrust"
			}
			if s.Doctrine == "macedonian" && i < 4 {
				how = "march"
			}
			if s.Doctrine == "roman" && i < 2 && !loose {
				heavy.weapon, how = "sword", "strike"
			} else if s.Doctrine == "roman" {
				heavy.weapon = "pilum"
			}
			if loose { // the line strings out in the chase
				x -= float64(i*i) * 1.6
				if i%2 == 0 {
					how = "run"
				}
			}
			man(who(i, heavy), how, x, 0, 1, 1)
		}
	case "shield_wall":
		c.standard(s, -float64(n)*31-24)
		c.captain(s, -float64(n)*31-110)
		for i := n - 1; i >= 0; i-- {
			how := "brace"
			if i%2 == 0 {
				how = "kneel"
			}
			man(who(i, heavy), how, -float64(i)*31, 0, 1, 1)
		}
		for i := range 4 { // sharpened stakes before the line
			x := 20 + float64(i)*9
			c.stroke(line(x, 1, x+16, -19), "line", 4.2)
			c.stroke(line(x, 1, x+16, -19), "wood", 2.8)
		}
	case "skirmish_harass":
		c.captain(s, -430)
		m := min(n, 7)
		for i := m - 1; i >= 0; i-- {
			k := light
			how := map[string]string{"bow": "shoot"}[k.weapon]
			if how == "" {
				how = "throw"
			}
			if i%3 == 2 && k.weapon != "sling" {
				k.weapon, k.shield, how = "bow", "none", "shoot"
			}
			face := 1.0
			if i == 0 && aggressive[foe.Tactic] { // the foremost has thrown and runs
				k, how, face = light, "flee", -1
			}
			man(who(i, k), how, -8-float64(i)*52, -float64(i%2)*9, 1-0.05*float64(i%2), face)
		}
	case "flank_cavalry":
		hk, mount := horseKit(s.Doctrine, s.Nation)
		rear := ""
		if foe.Tactic == "shield_wall" {
			rear = "rear"
		}
		for i := 4; i >= 2; i-- { // foot holding the centre
			man(who(i, heavy), "march", -218-float64(i)*31, 0, 1, 1)
		}
		// One wing rides over the higher ground, round the enemy's flank.
		c.at(96, -52, 0.66, 0.66, func() { c.mounted(hk, "horse", "") })
		c.at(6, -58, 0.62, 0.62, func() { c.mounted(hk, "horse", "") })
		c.at(-168, -6, 0.9, 0.9, func() { c.mounted(hk, "horse", "") })
		c.at(-44, 0, 0.98, 0.98, func() { c.mounted(hk, mount, rear) })
		if s.Ruler {
			c.standard(s, -330)
		}
	case "chariot_shock":
		hk, _ := horseKit(s.Doctrine, s.Nation)
		for i := 4; i >= 2; i-- { // foot advancing behind the chariot screen
			man(who(i, heavy), "march", -232-float64(i)*32, 0, 1, 1)
		}
		c.at(-168, -8, 0.84, 0.84, func() { c.chariot(hk, s.Nation) })
		c.at(-36, 0, 0.94, 0.94, func() { c.chariot(hk, s.Nation) })
		if s.Ruler {
			c.standard(s, -340)
		}
	case "feigned_retreat":
		c.standard(s, -430)
		for i := min(3, n-1); i >= 0; i-- { // the hidden men
			x := -262 - float64(i)*44
			man(who(i, heavy), "lurk", x, 0, 1, 1)
			if i%2 == 0 {
				c.bush(tree, x+24, 3, 1.15)
			} else {
				c.rock(x+22, 3, 1.05)
			}
		}
		for i := 2; i >= 0; i-- { // the bait
			man(who(i, heavy), "flee", -12-float64(i)*62, 0, 1, -1)
		}
	case "irregular_ambush":
		for i := n - 1; i >= 0; i-- {
			x := -float64(i) * 47
			y, scale := 0.0, 1.0
			if i%3 == 1 {
				y, scale = -30, 0.8
				c.rock(x+4, y+16, 1.3)
			}
			how := []string{"strike", "throw", "lurk"}[i%3]
			k := folkKit(s.Nation, i)
			if k.weapon == "javelin" || k.weapon == "sling" {
				how = "throw"
			}
			man(k, how, x, y, scale, 1)
			if i%2 == 1 {
				c.bush(tree, x+20, 4, 0.95)
			}
			if i%4 == 2 {
				c.tree(tree, x-20, 2, 1.25)
			}
		}
	case "orderly_withdraw":
		for i := n - 1; i >= 1; i-- {
			man(who(i, heavy), "walk", -56-float64(i-1)*42, 0, 1, -1)
		}
		c.standard(s, -84-float64(n-1)*42)
		man(heavy, "brace", 0, 0, 1, 1) // the rearguard faces about
	}
}

func (c *canvas) mounted(k kit, mount, how string) {
	if mount == "elephant" {
		c.at(-20, 0, 0.94, 0.94, func() { c.elephant(k) })
		return
	}
	c.rider(k, how)
}

// captain draws the ruler on horseback behind the line, when the ruler is there.
func (c *canvas) captain(s Side, x float64) {
	if !s.Ruler || x < -470 {
		return
	}
	k := lineKit(s.Doctrine, s.Nation)
	k.cloth, k.weapon = "purple", "spear"
	c.at(x, 0, 1, 1, func() { c.rider(k, "stand") })
}

// standard draws the realm's standard above the ranks.
func (c *canvas) standard(s Side, x float64) {
	l := livery[s.Nation]
	c.at(x, 0, 1, 1, func() {
		c.stroke(line(0, 0, 0, -118), "line", 3.2)
		c.stroke(line(0, 0, 0, -118), "wood", 2)
		if s.Nation == "veldria" { // the boar-headed war horn
			c.stroke("M0-96C0-112 2-120 10-126", "metal", 3)
			c.shape("M8-122C10-130 18-131 24-126L34-124L25-120L30-115L20-116C14-116 9-118 8-122Z", "metal")
			return
		}
		c.shape(rect(-13, -112, 26, 25), l.cloth)
		c.f(`<g transform="translate(0 -99.5) scale(.95)">`)
		alt := *c.st
		alt.emblem = c.col("yellow")
		if c.st.id == "blackfigure" && l.cloth != "white" {
			alt.emblem = c.col("white")
		} else if l.cloth == "yellow" || l.cloth == "white" {
			alt.emblem = c.col("accent")
		}
		old := c.st
		c.st = &alt
		c.emblem(l.emblem, 1)
		c.st = old
		c.WriteString("</g>")
		c.shape(ell(0, -119, 3, 3.4), "metal")
	})
}

func (c *canvas) fallen(s Side, x, face, total float64) {
	if s.Fallen <= 0 {
		return
	}
	n := 1 + int(math.Min(2, 30*float64(s.Fallen)/total))
	k := lineKit(s.Doctrine, s.Nation)
	if s.Militia {
		k = folkKit(s.Nation, 1)
	}
	body := k
	body.weapon, body.shield = "none", "none"
	for i := range n {
		px := x - face*float64(i)*58
		c.at(px, groundY+1, face, 1, func() {
			c.turned(-34, -5, 84, func() { c.soldier(body, "stand") })
			if k.shield != "none" && i == 0 {
				c.at(-46, -7, 1, 0.42, func() { c.shield(k, 1) })
			}
		})
	}
}

// volleys draws arrows, javelins and stones in the air, and those stuck in shields.
func (c *canvas) volleys(s, foe Side, from, to, face float64, d *dice) {
	if s.Tactic != "skirmish_harass" || s.Troops <= 0 {
		return
	}
	for i := range 9 {
		t := (float64(i) + d.between(0.1, 0.9)) / 9
		x := from + (to+face*110-from)*t
		y := 78 - math.Sin(t*math.Pi)*42 + t*34
		deg := -34 + 68*t
		if face < 0 {
			deg = 180 - deg
		}
		c.arrow(x, y, deg, 0.8)
	}
	if foe.Tactic == "shield_wall" {
		for i := range 5 {
			deg := 24.0
			if face < 0 {
				deg = 156
			}
			c.arrow(to+face*(4+float64(i)*24), 112+d.between(-8, 14), deg, 0.62)
		}
	}
}

// ---------- In words ----------

var armyInWords = map[string]string{
	"athenian":     "spearmen in crested helmets and white linen corslets",
	"spartan":      "bronze-clad spearmen with long red crests",
	"roman":        "legionaries in mail with tall feathered helmets and long oval shields",
	"carthaginian": "spearmen in white with conical helmets and round shields",
	"persian":      "guardsmen in long patterned robes and fluted caps",
	"macedonian":   "a hedge of long pikes behind small gilded shields",
	"frontier":     "long-haired warriors in checked trousers with tall painted shields",
}

var horseInWords = map[string]string{"carthaginian": "a war elephant and horsemen", "persian": "horse archers", "macedonian": "lancers", "frontier": "riders with boar-crested helmets"}
var lightInWords = map[string]string{"persian": "archers in long robes", "carthaginian": "slingers", "frontier": "bowmen", "macedonian": "archers", "roman": "javelin men", "spartan": "javelin men", "athenian": "javelin men and archers"}

var placeInWords = map[string]string{
	"plain": "On an open plain among ripe wheat", "hills": "Among wooded hills", "pass": "Between the cliffs of a mountain pass",
	"river": "At a river crossing, with the water running between the armies", "coastal": "On a beach, with the sea and leaping dolphins behind", "siege": "Before the city walls",
}

func (s Side) force() string {
	if s.Militia {
		return "farmers with scythes, clubs and slings"
	}
	return armyInWords[s.Doctrine]
}

func (s Side) doing(us bool) string {
	who, are, their := "the soldiers of "+s.Name, "are", "their"
	if us {
		who, their = "our army", "its"
		are = "is"
	}
	horse := horseInWords[s.Doctrine]
	if horse == "" {
		horse = "horsemen"
	}
	switch s.Tactic {
	case "":
		return fmt.Sprintf("%s %s drawn up and waiting: %s", who, are, s.force())
	case "phalanx_push":
		return fmt.Sprintf("%s %s advancing in step, spears levelled: %s", who, are, s.force())
	case "shield_wall":
		return fmt.Sprintf("%s %s kneeling and standing behind locked shields and sharpened stakes: %s", who, are, s.force())
	case "skirmish_harass":
		light := lightInWords[s.Doctrine]
		if s.Militia {
			light = "farmers with slings and javelins"
		}
		return fmt.Sprintf("%s %s shooting from open order: %s", who, are, light)
	case "flank_cavalry":
		return fmt.Sprintf("%s %s charging with %s while one wing sweeps round over the high ground", who, are, horse)
	case "chariot_shock":
		cars := "two-wheeled war-chariots"
		if s.Nation == "ardasha" || s.Doctrine == "persian" {
			cars = "scythed war-chariots"
		}
		return fmt.Sprintf("%s %s thundering forward in %s with levelled weapons and spinning wheels", who, are, cars)
	case "feigned_retreat":
		return fmt.Sprintf("%s %s running, glancing back, while the rest of %s men crouch behind bushes and rocks", who, are, their)
	case "irregular_ambush":
		return fmt.Sprintf("%s %s springing out from trees and rocks: farmers with scythes, clubs and slings", who, are)
	case "orderly_withdraw":
		return fmt.Sprintf("%s %s marching off with shields on %s backs, one man facing about to guard the rear", who, are, their)
	}
	return who
}

// meeting tells what happens where two tactics meet. A stands for the first, B for the second.
var meeting = map[[2]string]string{
	{"phalanx_push", "phalanx_push"}:         "The two lines crash together, shield on shield.",
	{"phalanx_push", "shield_wall"}:          "A's spears drive hard against B's stakes and locked shields, splintering the timber.",
	{"phalanx_push", "skirmish_harass"}:      "Darts and arrows hail upon A's advancing wall while B's foremost skirmisher turns to flee.",
	{"phalanx_push", "flank_cavalry"}:        "A's line pushes forward as B's riders sweep round toward its open side.",
	{"phalanx_push", "feigned_retreat"}:      "A's line has broken step in the chase and strings out toward the men hidden by B.",
	{"phalanx_push", "irregular_ambush"}:     "A's column is struck from the trees before it can close its ranks.",
	{"phalanx_push", "orderly_withdraw"}:     "A presses after B, finding only the rearguard's locked shields.",
	{"shield_wall", "shield_wall"}:           "Neither side stirs. They watch each other over the rims of their shields.",
	{"shield_wall", "skirmish_harass"}:       "Arrows stand thick in A's locked shields, yet no foe comes within spear-reach.",
	{"shield_wall", "flank_cavalry"}:         "The leading horse of B rears before A's stakes, refusing the hedge of points.",
	{"shield_wall", "feigned_retreat"}:       "B's runners look back in vain; A's shield-wall has not stirred from its ground.",
	{"shield_wall", "irregular_ambush"}:      "The ambush set by B breaks on A's shields.",
	{"shield_wall", "orderly_withdraw"}:      "A holds its ground and watches B go.",
	{"skirmish_harass", "skirmish_harass"}:   "Arrows and javelins cross in the air between two scattered lines.",
	{"skirmish_harass", "flank_cavalry"}:     "B's horsemen ride down A's open skirmish line as the nearest footman casts away his arms in flight.",
	{"skirmish_harass", "feigned_retreat"}:   "A's shots follow B's runners, though no one breaks rank to give chase.",
	{"skirmish_harass", "irregular_ambush"}:  "Stones and arrows fly between the trees from both sides.",
	{"skirmish_harass", "orderly_withdraw"}:  "A's last arrows fall among B's slung shields.",
	{"flank_cavalry", "flank_cavalry"}:       "Horse meets horse in the middle of the field.",
	{"flank_cavalry", "feigned_retreat"}:     "A's riders gallop after the runners, straight toward the bushes where B's men lie in wait.",
	{"flank_cavalry", "irregular_ambush"}:    "A's horses shy as men leap up from the rocks on B's side.",
	{"flank_cavalry", "orderly_withdraw"}:    "A's horsemen ride along B's column, testing the rearguard for a gap.",
	{"feigned_retreat", "feigned_retreat"}:   "Both hosts feign flight at once, each glancing back in astonishment for a pursuer that never comes.",
	{"feigned_retreat", "irregular_ambush"}:  "Two ambuscades face one another across empty ground, each waiting for the other to step forward.",
	{"feigned_retreat", "orderly_withdraw"}:  "While A's bait flees one way, B's column marches calmly off the other, leaving an empty field between them.",
	{"irregular_ambush", "irregular_ambush"}: "Farmers fight farmers from tree to tree.",
	{"irregular_ambush", "orderly_withdraw"}: "A's farmers come out of hiding to find B already on the road.",
	{"orderly_withdraw", "orderly_withdraw"}: "Both hosts break off the engagement in good order, turning their standards from the field.",
	{"chariot_shock", "chariot_shock"}:       "War-chariots thunder headlong against war-chariots amidst clouds of dust and splintered spokes.",
	{"chariot_shock", "phalanx_push"}:        "A's war-chariots crash into the front of B's close-packed line, tearing wide gaps through the shields.",
	{"chariot_shock", "shield_wall"}:         "A's chariot teams swerve hard before B's locked shields and bristling stakes.",
	{"chariot_shock", "skirmish_harass"}:     "B's bowmen and javelineers pour darts into A's charging chariot teams, bringing horses and wheels down in the dust.",
	{"chariot_shock", "flank_cavalry"}:       "A's war-chariots cleave through the center as B's horsemen wheel round to strike the flanks.",
	{"chariot_shock", "feigned_retreat"}:     "A's chariots race after B's fleeing bait, plunging straight toward the men waiting in ambush.",
	{"chariot_shock", "irregular_ambush"}:    "A's chariot wheels snag and splinter as B's countrymen leap from the rough cover.",
	{"chariot_shock", "orderly_withdraw"}:    "A's war-chariots sweep across the ground B has already yielded in good order.",
}

// Words describes the picture.
func (b Battle) Words() string {
	st := styleOf(battleStyle, b.Artist)
	var out strings.Builder
	fmt.Fprintf(&out, "In the manner of %s. %s, on the left %s; on the right %s.", st.manner, placeInWords[b.Terrain], b.Ours.doing(true), b.Theirs.doing(false))
	if b.Ours.Tactic != "" && b.Theirs.Tactic != "" {
		text, ok := meeting[[2]string{b.Ours.Tactic, b.Theirs.Tactic}]
		a, z := "our army", b.Theirs.Name
		if !ok {
			text, a, z = meeting[[2]string{b.Theirs.Tactic, b.Ours.Tactic}], z, a
		}
		out.WriteString(" " + putNames(text, a, z))
	}
	switch {
	case b.Ours.Fallen > 0 && b.Theirs.Fallen > 0:
		out.WriteString(" The dead of both sides lie between them.")
	case b.Ours.Fallen > 0:
		out.WriteString(" Our dead lie between them.")
	case b.Theirs.Fallen > 0:
		out.WriteString(" Their dead lie between them.")
	}
	switch {
	case b.Ours.Tactic == "" || b.Theirs.Tactic == "":
	case b.Ours.Troops <= 0:
		out.WriteString(" Of our army, no one is left standing.")
	case b.Theirs.Troops <= 0:
		out.WriteString(" Of theirs, no one is left standing.")
	case b.Edge > 0.3:
		out.WriteString(" Our line is pressing the enemy back.")
	case b.Edge < -0.3:
		out.WriteString(" Our ranks are giving ground.")
	}
	if b.Ours.Ruler && b.Ours.Troops > 0 {
		out.WriteString(" Behind the ranks you sit your horse, cloaked in royal purple.")
	}
	return out.String()
}

// putNames writes two names into a sentence in place of the letters A and B, minding the capital at
// the start of a sentence.
func putNames(text, a, b string) string {
	words := strings.Split(text, " ")
	start := true
	for i, w := range words {
		for letter, name := range map[string]string{"A": a, "B": b} {
			if bare := strings.TrimRight(w, ".,"); bare == letter || bare == letter+"'s" {
				if start {
					name = strings.ToUpper(name[:1]) + name[1:]
				}
				words[i] = name + strings.TrimPrefix(w, letter)
			}
		}
		start = strings.HasSuffix(w, ".")
	}
	return strings.Join(words, " ")
}
