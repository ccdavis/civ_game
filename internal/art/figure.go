package art

import "fmt"

// kit is how a tradition arms its soldiers.
type kit struct {
	helmet string // corinthian, attic, montefortino, conical, tiara, phrygian, boar, none
	crest  string // colour role, or "" for none
	body   string // bronze, linen, mail, robe, tunic, trousers, bare
	cloth  string // colour role of tunic or robe
	trim   string
	shield string // round, small, oval, hex, violin, none
	face   string // colour of the shield
	emblem string // lambda, octopus, eagle, crescent, sun, lotus, boar, horse
	weapon string // spear, pike, pilum, bow, javelin, sling, club, sword
	greave bool
	beard  bool
	hair   string // short, long
}

// pose is the set of the limbs, in degrees from hanging straight down, forward being positive.
type pose struct {
	lean             float64 // of the trunk
	drop             float64 // how far the hips sink
	thighF, shinF    float64 // leading leg
	thighB, shinB    float64 // trailing leg
	armW, foreW      float64 // weapon arm
	armS, foreS      float64 // shield arm
	weaponAt         float64 // angle of the shaft from level, positive points up
	lookBack         bool
	shieldBack       bool // slung on the back
	throwing, drawBo bool
}

var poses = map[string]pose{
	"stand":  {lean: 0, thighF: 8, shinF: 2, thighB: -8, shinB: -10, armW: 28, foreW: 95, armS: 25, foreS: 80, weaponAt: 88},
	"march":  {lean: 7, thighF: 30, shinF: 4, thighB: -22, shinB: -42, armW: -35, foreW: 62, armS: 32, foreS: 85, weaponAt: 4},
	"thrust": {lean: 13, drop: 3, thighF: 46, shinF: -2, thighB: -30, shinB: -40, armW: 138, foreW: 98, armS: 38, foreS: 88, weaponAt: -7},
	"brace":  {lean: 9, drop: 7, thighF: 48, shinF: -12, thighB: -34, shinB: -46, armW: -20, foreW: 78, armS: 36, foreS: 84, weaponAt: 12},
	"kneel":  {lean: 6, drop: 24, thighF: 84, shinF: -6, thighB: -8, shinB: -84, armW: -20, foreW: 80, armS: 40, foreS: 86, weaponAt: 24},
	"throw":  {lean: -10, thighF: 34, shinF: 10, thighB: -24, shinB: -30, armW: -128, foreW: 172, armS: 70, foreS: 88, weaponAt: 16, throwing: true},
	"shoot":  {lean: -2, thighF: 26, shinF: 4, thighB: -20, shinB: -24, armW: 70, foreW: 250, armS: 92, foreS: 92, weaponAt: 14, drawBo: true},
	"run":    {lean: 14, thighF: 58, shinF: -8, thighB: -34, shinB: -88, armW: -40, foreW: 50, armS: 40, foreS: 95, weaponAt: 6},
	"flee":   {lean: 16, thighF: 58, shinF: -8, thighB: -34, shinB: -88, armW: -30, foreW: 60, armS: 30, foreS: 90, weaponAt: 24, lookBack: true, shieldBack: true},
	"walk":   {lean: 3, thighF: 20, shinF: 2, thighB: -16, shinB: -30, armW: 20, foreW: 88, armS: 10, foreS: 40, weaponAt: 72, shieldBack: true},
	"lurk":   {lean: 26, drop: 18, thighF: 78, shinF: -18, thighB: -4, shinB: -66, armW: -24, foreW: 74, armS: 40, foreS: 90, weaponAt: 10},
	"strike": {lean: 14, drop: 2, thighF: 44, shinF: 0, thighB: -30, shinB: -42, armW: 160, foreW: 142, armS: 36, foreS: 88, weaponAt: 62},
	"cheer":  {lean: -4, thighF: 14, shinF: 4, thighB: -12, shinB: -14, armW: 168, foreW: 176, armS: 28, foreS: 80, weaponAt: 80},
	"speak":  {lean: 2, thighF: 10, shinF: 2, thighB: -10, shinB: -12, armW: 66, foreW: 98, armS: 14, foreS: 62, weaponAt: 88},
}

// soldier draws one figure 100 units tall, standing on 0,0 and facing right.
func (c *canvas) soldier(k kit, how string) {
	p := poses[how]
	hip := pt{0, -49 + p.drop}
	neck := swing(hip, 180-p.lean, 33)
	shoulder := swing(hip, 180-p.lean, 29)
	head := swing(neck, 180-p.lean*0.4, 9.5)

	leg := func(th, sh float64) (pt, pt) {
		knee := swing(hip, th, 24)
		foot := swing(knee, sh, 23)
		return knee, foot
	}
	kneeB, footB := leg(p.thighB, p.shinB)
	kneeF, footF := leg(p.thighF, p.shinF)
	// Keep the lower foot on the ground.
	low := max(footB.y, footF.y)
	if how != "run" && how != "flee" {
		low = max(low, kneeB.y+3)
	}
	c.f(`<g transform="translate(0 %.1f)">`, -low-2)
	defer c.WriteString(`</g>`)

	elbowW := swing(shoulder, p.armW, 15)
	handW := swing(elbowW, p.foreW, 15)
	elbowS := swing(shoulder, p.armS, 14)
	handS := swing(elbowS, p.foreS, 13)

	if p.shieldBack && k.shield != "none" {
		c.at(neck.x-11, neck.y+20, 1, 1, func() { c.shield(k, 0.92) })
	}
	shaft := func() { c.weapon(k, p, handW, handS) }
	if !p.throwing && k.weapon != "bow" && (how == "march" || how == "brace" || how == "kneel" || how == "run" || how == "lurk") {
		shaft()
	}

	skin := "skin"
	legFill, footFill := skin, "leather"
	if k.body == "trousers" {
		legFill = k.trim
	}
	drawLeg := func(knee, foot pt) {
		toe := pt{foot.x + 7.5, foot.y + 1.2}
		if k.body == "robe" {
			c.joined(footFill, limb(foot, 2.6, toe, 1.8))
			return
		}
		c.joined(legFill, limb(hip, 6.4, knee, 4.3), limb(knee, 4.4, foot, 2.5))
		if k.body == "trousers" { // checked cloth
			for i := 1; i < 5; i++ {
				t := float64(i) / 5
				q := pt{knee.x + (foot.x-knee.x)*t, knee.y + (foot.y-knee.y)*t}
				c.stroke(line(q.x-3, q.y, q.x+3, q.y), "line", 0.7)
			}
		}
		if k.greave {
			c.joined("metal", limb(pt{knee.x, knee.y - 1}, 4.7, pt{foot.x, foot.y - 2}, 3.1))
			c.stroke(line(knee.x+1, knee.y+3, foot.x+1, foot.y-5), "line", 0.6)
		}
		c.joined(footFill, limb(foot, 2.7, toe, 1.8))
	}
	drawLeg(kneeB, footB)

	// The far arm, with the shield, passes behind the body.
	c.joined(skin, limb(shoulder, 4, elbowS, 3.4), limb(elbowS, 3.4, handS, 2.6))
	drawLeg(kneeF, footF)
	c.trunk(k, p, hip, neck, kneeF, footF, kneeB, footB)
	c.head(k, p, neck, head)

	if !p.shieldBack && k.shield != "none" && !p.drawBo {
		at := pt{(elbowS.x+handS.x)/2 + 3, (elbowS.y+handS.y)/2 + 2}
		c.at(at.x, at.y, 1, 1, func() { c.shield(k, 1) })
	}
	if p.throwing || k.weapon == "bow" || how == "thrust" || how == "strike" || how == "stand" || how == "walk" || how == "flee" || how == "cheer" || how == "speak" {
		shaft()
	}
	sleeve := k.cloth
	if k.body == "bare" {
		sleeve = skin
	}
	c.joined(skin, limb(shoulder, 4.2, elbowW, 3.6), limb(elbowW, 3.6, handW, 2.7))
	if k.body == "robe" {
		c.joined(sleeve, limb(shoulder, 5, elbowW, 5.4), limb(elbowW, 5.4, pt{(elbowW.x*2 + handW.x) / 3, (elbowW.y*2 + handW.y) / 3}, 5.8))
	} else {
		mid := pt{(shoulder.x + elbowW.x) / 2, (shoulder.y + elbowW.y) / 2}
		c.joined(sleeve, limb(shoulder, 5.2, mid, 4.9))
	}
}

func (c *canvas) trunk(k kit, p pose, hip, neck, kneeF, footF, kneeB, footB pt) {
	chest := swing(neck, -p.lean, 9)
	torso := limb(chest, 8.4, hip, 6.8)
	// The skirt of the tunic, spread by the stride.
	skirtF := swing(hip, p.thighF*0.72, 17)
	skirtB := swing(hip, p.thighB*0.72, 17)
	skirt := fmt.Sprintf("M%.1f %.1fL%.1f %.1fL%.1f %.1fQ%.1f %.1f %.1f %.1fL%.1f %.1fZ", hip.x-7, hip.y-4, hip.x+7, hip.y-4,
		skirtF.x+6, skirtF.y, (skirtF.x+skirtB.x)/2, max(skirtF.y, skirtB.y)+4, skirtB.x-6, skirtB.y, hip.x-7, hip.y-4)
	switch k.body {
	case "robe":
		hemF, hemB := pt{footF.x + 2, footF.y - 5}, pt{footB.x - 3, footB.y - 5}
		if hemF.x < hemB.x {
			hemF, hemB = hemB, hemF
		}
		d := fmt.Sprintf("M%.1f %.1fL%.1f %.1fQ%.1f %.1f %.1f %.1fL%.1f %.1fQ%.1f %.1f %.1f %.1fZ", neck.x-7, neck.y+2, neck.x+7, neck.y+3,
			max(kneeF.x, hip.x)+9, hip.y+8, hemF.x+3, hemF.y, hemB.x-2, hemB.y, min(kneeB.x, hip.x)-8, hip.y+6, neck.x-7, neck.y+2)
		c.shape(d, k.cloth)
		// Woven rosettes and a bordered hem, as on the archers of Susa.
		for i := range 4 {
			t := 0.18 + float64(i)*0.2
			x, y := neck.x+(hemF.x+hemB.x-2*neck.x)/2*t, neck.y+(hemF.y-neck.y)*t+4
			for _, dx := range []float64{-4.4, 2.6} {
				c.plain(ell(x+dx, y+float64(i%2)*3, 1.5, 1.5), k.trim)
			}
		}
		c.stroke(line(hemB.x, hemB.y-3, hemF.x+1, hemF.y-3), k.trim, 1.8)
		c.stroke(line(hip.x-7, hip.y-3, hip.x+8, hip.y-3), k.trim, 2.2)
	case "bare":
		c.shape(skirt, k.cloth)
		c.joined("skin", torso)
		c.stroke(line(chest.x-1, chest.y+4, hip.x+1, hip.y-7), "line", 0.6)
	case "bronze":
		c.shape(skirt, k.cloth)
		c.pleats(hip, skirtF, skirtB)
		c.joined("metal", torso)
		c.stroke(fmt.Sprintf("M%.1f %.1fq4 5 8 0M%.1f %.1fv13M%.1f %.1fq6 4 12 0", chest.x-3, chest.y+1, chest.x+2, chest.y+4, hip.x-6, hip.y-4), "line", 0.8)
	case "linen":
		c.shape(skirt, k.cloth)
		c.pleats(hip, skirtF, skirtB)
		c.joined("white", torso)
		c.stroke(line(hip.x-7, hip.y-6, hip.x+7, hip.y-6), k.trim, 2.4)
		c.stroke(line(chest.x-6, chest.y-6, chest.x+1, chest.y+3), k.trim, 2)
		for i := range 5 { // the flaps of the corslet
			x := hip.x - 6 + float64(i)*3
			c.shape(rect(x, hip.y-1, 2.6, 7), "white")
		}
	case "mail":
		c.shape(skirt, k.cloth)
		c.joined("metal2", torso, limb(pt{hip.x, hip.y - 2}, 7, pt{hip.x, hip.y + 5}, 7.4))
		for i := range 4 {
			y := chest.y - 2 + float64(i)*6
			c.f(`<path d="%s" fill="none" stroke="%s" stroke-width="0.7" stroke-dasharray="1.2 1.4"/>`, line(chest.x-6, y, chest.x+6, y), c.col("line"))
		}
		c.stroke(line(hip.x-7.5, hip.y-3, hip.x+7.5, hip.y-3), "leather", 2.2)
	default: // tunic, trousers
		c.shape(skirt, k.cloth)
		c.pleats(hip, skirtF, skirtB)
		c.joined(k.cloth, torso)
		c.stroke(line(hip.x-6.6, hip.y-3, hip.x+6.6, hip.y-3), k.trim, 2.2)
	}
}

func (c *canvas) pleats(hip, f, b pt) {
	for _, t := range []float64{0.25, 0.5, 0.75} {
		c.stroke(line(hip.x-4+8*t, hip.y+2, b.x+(f.x-b.x)*t, b.y+(f.y-b.y)*t), "line", 0.6)
	}
}

func (c *canvas) head(k kit, p pose, neck, head pt) {
	face := 1.0
	if p.lookBack {
		face = -1
	}
	c.joined("skin", limb(neck, 3.4, head, 3.4))
	c.at(head.x, head.y, face, 1, func() {
		// A profile: brow, straight nose, lips and chin.
		c.shape("M-5 6.5C-8 2-7.5-7 0-7.6C4-7.8 5.6-5 5.6-3L7.8 1.4L6 2L6.4 4.2L5 6.8C3 8-1 7.6-2 9Z", "skin")
		if k.beard {
			c.shape("M-3 3.4C0 5 4 4 6 4.4L5.6 8L3 11.5C0 11.6-3 8-3.6 5Z", "hair")
		}
		// The eye is drawn from the front, as every ancient painter drew it.
		if c.st.eye {
			c.plain("M1.2-2.6q2.2-1.9 4 .1q-2 1.7-4-.1Z", "white")
			c.plain(ell(3.1, -2.5, 0.85, 0.95), "line")
		} else {
			c.stroke("M1.6-2.6h2.6", "line", 0.9)
		}
		switch k.helmet {
		case "corinthian":
			c.crestOn(k, 0)
			c.shape("M-6.5 7C-9 0-8.6-9.4 0-9.8C6.4-10 7.4-5 7.2-1.8L3.4-2.8L2.8.4L6.8 1.2L6.4 8.4L2 7L-1 4.6L-3 7.6Z", "metal")
			c.stroke("M-6.6-2.6C-2-5 3-5.4 7-3.6", "line", 0.7)
		case "attic":
			c.crestOn(k, 0)
			c.shape("M-7 6C-9-1-8-9.4 0-9.8C6-10 7.6-5.6 7-4L-1-3L-1.4 4.8L-4.4 6.4Z", "metal")
			c.stroke("M-6-3.4C-2-5.6 3-5.8 7-4.4", "line", 0.7)
		case "montefortino": // the Republic's bronze pot with its knob and tall feathers
			for i, dx := range []float64{-2.2, 0, 2.2} {
				c.shape(fmt.Sprintf("M%.1f-10C%.1f-16 %.1f-21 %.1f-23C%.1f-21 %.1f-16 %.1f-10Z", dx-1, dx-2.4, dx-2, dx*1.5, dx+2, dx+2.2, dx+1), []string{k.crest, "line", k.crest}[i])
			}
			c.shape("M-8-1.8C-8-8.6-3-11 0-11.2C4-11 7-8 7.4-3.4L8.8-2.4L-10-.6Z", "metal")
			c.shape("M-3-2.2L.6-2.6L.4 4.6L-1.8 5.6Z", "metal")
		case "conical":
			c.shape("M-7.4-1C-7-7-3-11 0-18C3-11 6.6-8 7-3.4Z", "metal")
			c.stroke("M-7.4-2.4L7.2-4.2", k.crest, 1.8)
			c.shape("M-6.6-1L-2.6-1.6L-3.4 6L-6.4 5.4Z", "metal")
		case "tiara": // the fluted cap of the king's guard
			c.shape("M-6.8-3L-8-14.6L6.4-15.6L6.6-4.6Z", k.crest)
			for i := range 5 {
				x := -5.4 + float64(i)*2.6
				c.stroke(line(x, -4, x-.6, -14.8), "line", 0.6)
			}
			c.shape("M-6.6-3C-9 0-9 5-6.4 8.4L-2.6 6L-3-2.6Z", "hair")
			c.stroke("M-6.8-3.4L6.8-4.8", k.trim, 2)
		case "phrygian":
			c.crestOn(k, -1)
			c.shape("M-7 5C-9-2-8.4-10-1-13C2-16.4 7-15 6.8-11.6C5.4-11.6 5.6-10 6.4-7.6C7.2-6 7.2-5 7-4L-1-3L-1.4 4.4L-4.4 6Z", "metal")
		case "boar":
			c.shape("M-6.6-3C-9 1-9 6-7 10L-3 7L-3-2.4Z", "hair")
			c.shape("M-7.6-1.4C-8-8.6-3-11 0-11C4.4-10.8 7-7.6 7.4-3.2Z", "metal")
			// A little bronze boar for a crest.
			c.shape("M-5-11.4L-5.6-14.4C-4-18 1-18.6 3-16.6L6.4-15.6L4-13.8L3.4-11.4L2-13L-2.6-13L-3.4-11.2Z", k.crest)
		default:
			c.hairOf(k)
		}
		if k.helmet != "tiara" && k.helmet != "boar" && k.helmet != "none" && k.hair == "long" {
			c.shape("M-6 5C-8.6 8-9 11-7.6 14.4L-3.6 11L-3.4 6.6Z", "hair")
		}
	})
}

func (c *canvas) hairOf(k kit) {
	if k.hair == "long" {
		c.shape("M5.6-4.6C4-9.8-5-10.4-7.4-4.6C-9.4 1-9 7-7.6 11L-2.6 8C-4 4-3.4-1-1.6-3.4Z", "hair")
		return
	}
	c.shape("M5.6-4.6C4-9.8-5-10.4-7.4-4.6C-8.6-1-7.4 3-5.4 5L-3-1.8Z", "hair")
	if k.trim != "" {
		c.stroke("M-7.6-3.2C-3-5.4 2-5.6 5.8-4.4", k.trim, 1.4)
	}
}

func (c *canvas) crestOn(k kit, dy float64) {
	if k.crest == "" {
		return
	}
	c.at(0, dy, 1, 1, func() {
		c.shape("M7-9.6C5-17.6-6-18.4-10-9C-12-3-12 4-13.4 9.6L-9.2 7.4C-9-1-8.6-7-4-9.8C0-11.6 4-11 7-9.6Z", k.crest)
		c.stroke("M5.4-11.4C1-14.4-6-13-9-5C-10-1-10.4 3-11 7.2", "line", 0.6)
	})
}
