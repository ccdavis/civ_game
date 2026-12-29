package art

import (
	"fmt"
	"math"
)

// shield draws a shield face-on about 0,0.
func (c *canvas) shield(k kit, s float64) {
	c.at(0, 0, s, s, func() {
		switch k.shield {
		case "round":
			c.shape(ell(0, 0, 16.5, 17.5), "metal")
			c.shape(ell(0, 0, 13.6, 14.6), k.face)
			c.emblem(k.emblem, 1)
		case "small":
			c.shape(ell(0, 0, 12, 12.6), "metal")
			c.shape(ell(0, 0, 9.8, 10.4), k.face)
			c.emblem(k.emblem, 0.72)
		case "oval": // the long curved scutum with its spine and boss
			c.shape(ell(0, 4, 11.6, 23), "metal")
			c.shape(ell(0, 4, 9.8, 21), k.face)
			c.stroke(line(0, -16, 0, 24), "metal", 2)
			c.emblem(k.emblem, 0.78)
			c.shape(ell(0, 4, 2.6, 5), "metal")
		case "hex":
			c.shape(poly(-6, -21, 6, -21, 12, 2, 6, 27, -6, 27, -12, 2), "metal")
			c.shape(poly(-4.6, -18.6, 4.6, -18.6, 9.8, 2, 4.6, 24.4, -4.6, 24.4, -9.8, 2), k.face)
			c.triskele(0, -9, 5.4)
			c.triskele(0, 14, 5.4)
			c.shape(ell(0, 2.5, 4.6, 4.6), "metal")
		case "violin": // the notched Persian shield
			d := "M0-22C9-22 12-14 11-6C10-2 7.6 0 7.6 2C7.6 4 10 6 11 10C12 18 9 25 0 25C-9 25-12 18-11 10C-10 6-7.6 4-7.6 2C-7.6 0-10-2-11-6C-12-14-9-22 0-22Z"
			c.shape(d, k.face)
			c.at(0, 0, 0.8, 0.86, func() { c.stroke(d, k.trim, 1.6) })
			c.shape(ell(0, 1.5, 4.4, 4.4), "metal")
		}
	})
}

func (c *canvas) emblem(name string, s float64) {
	ink := "line"
	if c.st.emblem != "" {
		ink = c.st.emblem
	}
	c.at(0, 0, s, s, func() {
		switch name {
		case "lambda":
			c.stroke("M-6.5 8L0-8.5L6.5 8", ink, 3.2)
		case "octopus":
			c.plain("M0-9.5C5-9.5 6-3 4-.6H-4C-6-3-5-9.5 0-9.5Z", ink)
			c.stroke("M-3-1C-10 0-9 7-5 5.6M-1.6-.6C-5 4-5 9-1.6 8.4M1.6-.6C5 4 5 9 1.6 8.4M3-1C10 0 9 7 5 5.6", ink, 1.9)
		case "eagle":
			c.plain("M0-7L2-4.4L10.6-8.6L8.4-1.6L3.6 1.4L4.4 8.4L0 5.6L-4.4 8.4L-3.6 1.4L-8.4-1.6L-10.6-8.6L-2-4.4Z", ink)
		case "crescent":
			c.plain("M-7-3.4A8 8 0 0 0 7-3.4A9.6 9.6 0 0 1-7-3.4Z", ink)
			c.plain(ell(0, -5.6, 2.8, 2.8), ink)
		case "sun":
			for i := range 12 {
				a := float64(i) * math.Pi / 6
				c.plain(poly(math.Cos(a-.13)*4, math.Sin(a-.13)*4, math.Cos(a)*11, math.Sin(a)*11, math.Cos(a+.13)*4, math.Sin(a+.13)*4), ink)
			}
			c.plain(ell(0, 0, 3.6, 3.6), ink)
		case "lotus":
			c.plain("M0 8C-3 2-3-4 0-9.6C3-4 3 2 0 8ZM-1.4 7C-7 4-9-1-8.6-6C-4-3-2 2-1.4 7ZM1.4 7C7 4 9-1 8.6-6C4-3 2 2 1.4 7Z", ink)
		}
	})
}

func (c *canvas) triskele(x, y, r float64) {
	c.f(`<g transform="translate(%.1f %.1f)">`, x, y)
	for i := range 3 {
		c.f(`<path d="M0 0C%.1f %.1f %.1f %.1f %.1f %.1f" transform="rotate(%d)" fill="none" stroke="%s" stroke-width="%.1f" stroke-linecap="round"/>`,
			r*0.1, -r*0.7, r*0.9, -r*1.1, r*0.95, -r*0.2, i*120, c.col("metal"), r*0.26)
	}
	c.WriteString(`</g>`)
}

// weapon draws what is in the hand.
func (c *canvas) weapon(k kit, p pose, hand, other pt) {
	shaft := func(length, grip float64, head string) {
		c.turned(hand.x, hand.y, -p.weaponAt, func() {
			c.stroke(line(-length*grip, 0, length*(1-grip), 0), "line", 2.3)
			c.stroke(line(-length*grip, 0, length*(1-grip), 0), "wood", 1.4)
			tip := length * (1 - grip)
			switch head {
			case "leaf":
				c.shape(fmt.Sprintf("M%.1f 0C%.1f-3.4 %.1f-2.4 %.1f 0C%.1f 2.4 %.1f 3.4 %.1f 0Z", tip-2, tip+2, tip+6, tip+11, tip+6, tip+2, tip-2), "metal")
			case "thin":
				c.stroke(line(tip-16, 0, tip+4, 0), "metal", 1.2)
				c.shape(poly(tip+2, -1.8, tip+9, 0, tip+2, 1.8), "metal")
			}
			if head == "leaf" && k.weapon == "spear" { // the spike, or silver apple, at the butt
				c.shape(ell(-length*grip, 0, 2.2, 2), "metal")
			}
		})
	}
	switch k.weapon {
	case "pike":
		if p.weaponAt > 60 {
			shaft(150, 0.32, "leaf")
		} else {
			shaft(150, 0.22, "leaf")
		}
	case "spear":
		grip := 0.42
		if p.weaponAt > 60 {
			grip = 0.5
		}
		shaft(88, grip, "leaf")
	case "pilum":
		shaft(72, 0.5, "thin")
	case "javelin":
		shaft(52, 0.5, "leaf")
	case "sword":
		c.turned(hand.x, hand.y, -p.weaponAt, func() {
			c.shape("M-3-1.4H1V-4H3V-1.6L22-2L27 0L22 2L3 1.6V4H1V1.4H-3Z", "metal")
		})
	case "club":
		c.turned(hand.x, hand.y, -p.weaponAt, func() { c.shape("M-5-1.3L18-3.6C25-4.4 25 4.4 18 3.6L-5 1.3Z", "wood") })
	case "scythe":
		c.turned(hand.x, hand.y, -p.weaponAt, func() {
			c.stroke(line(-20, 0, 34, 0), "wood", 1.8)
			c.shape("M33-1C36-10 28-19 16-20C27-15 30-8 29-1Z", "metal")
		})
	case "sling":
		c.stroke(fmt.Sprintf("M%.1f %.1fq-6-14 6-20q9-3 12 5", hand.x, hand.y), "leather", 1.3)
		c.shape(ell(hand.x+17, hand.y-13, 2.4, 2.1), "stone")
	case "bow":
		if !p.drawBo {
			c.turned(hand.x, hand.y, 0, func() {
				c.stroke("M0-24C11-14 11 12 0 22", "line", 3)
				c.stroke("M0-24C11-14 11 12 0 22", "wood", 1.9)
				c.stroke(line(0, -24, 0, 22), "line", 0.5)
			})
			return
		}
		c.turned(other.x, other.y, -p.weaponAt, func() {
			c.stroke("M-7-25C-4-20 5-16 4-9C3-4 3 4 4 9C5 16-4 20-7 25", "line", 3.2)
			c.stroke("M-7-25C-4-20 5-16 4-9C3-4 3 4 4 9C5 16-4 20-7 25", "wood", 2)
			c.stroke(line(-7, -25, -27, 0, -7, 25), "line", 0.6)
			c.stroke(line(-27, 0, 8, 0), "line", 1.2)
			c.shape(poly(7, -1.7, 13, 0, 7, 1.7), "metal")
		})
	}
}

func (c *canvas) arrow(x, y, deg, s float64) {
	c.turned(x, y, deg, func() {
		c.stroke(line(-13*s, 0, 8*s, 0), "wood", 1.2)
		c.shape(poly(7*s, -1.8, 13*s, 0, 7*s, 1.8), "metal")
		c.stroke(line(-13*s, -2.4, -9*s, 0, -13*s, 2.4), "line", 0.8)
	})
}

// horse draws a horse about 78 units high at the ears, standing on 0,0 and facing right.
func (c *canvas) horse(coat, how string, tack string) {
	legs := func(front, back [2][2]float64, far bool) {
		off := 0.0
		if far {
			off = 5
		}
		sh, hp := pt{24 + off, -34}, pt{-25 + off, -35}
		var parts []string
		for i, set := range [][2][2]float64{front, back} {
			base := sh
			if i == 1 {
				base = hp
			}
			idx := 0
			if far {
				idx = 1
			}
			knee := swing(base, set[idx][0], 19)
			hoof := swing(knee, set[idx][1], 18)
			parts = append(parts, limb(base, 6.6, knee, 3.1), limb(knee, 3.1, hoof, 2.1), limb(hoof, 2.3, pt{hoof.x + 2.4, hoof.y + 2}, 2.5))
		}
		c.joined(coat, parts...)
	}
	front, back, tilt, lift := [2][2]float64{{72, 34}, {52, 10}}, [2][2]float64{{-52, -76}, {-34, -58}}, 0.0, 14.0
	switch how {
	case "rear":
		front, back, tilt, lift = [2][2]float64{{98, -10}, {76, -34}}, [2][2]float64{{4, -30}, {-14, -40}}, -28, 0
	case "stand":
		front, back, lift = [2][2]float64{{4, 0}, {34, -30}}, [2][2]float64{{-4, -14}, {-14, -22}}, 0
	}
	c.f(`<g transform="translate(0 %.1f) rotate(%.1f -22 0)">`, -lift+2, tilt)
	legs(front, back, true)
	c.shape("M-36-42C-48-42-52-30-50-16C-47-24-44-30-34-34Z", "mane")
	c.shape("M-37-40C-38-52-22-54-8-51C6-49 14-52 22-55C28-66 34-74 40-78L42-83L45-78C50-76 56-68 61-64C62-60 60-57 56-57L46-61C43-56 40-50 38-43C38-34 30-28 20-28C6-24-12-24-22-28C-32-28-37-34-37-40Z", coat)
	c.shape("M20-55C26-68 32-76 40-80L41-76C35-70 30-62 27-52Z", "mane")
	c.plain(ell(48, -70, 1.3, 1.2), "line")
	c.stroke("M40-68C44-64 46-62 46-60M59-61l-2-.6", "line", 0.8)
	c.stroke("M57-63L44-74M56-60C46-52 34-52 20-56", tack, 1.4)
	c.stroke("M34-52C30-44 28-38 22-32", tack, 2)
	legs(front, back, false)
	c.WriteString(`</g>`)
}

// rider draws a horseman, the horse standing on 0,0.
func (c *canvas) rider(k kit, how string) {
	seat, tilt := -14.0, 0.0
	if how == "rear" {
		seat, tilt = -10, -24
	} else if how == "stand" {
		seat = 0
	}
	hs := map[string]string{"rear": "rear", "stand": "stand"}[how]
	c.horse(k.horse(), hs, k.trim)
	c.f(`<g transform="rotate(%.1f -20 0) translate(-3 %.1f)">`, tilt, seat)
	c.shape("M-16-52C-8-50 8-50 14-54L16-46C6-40-10-40-18-44Z", k.cloth) // saddle cloth
	hip := pt{-2, -52}
	neck := swing(hip, 172, 31)
	shoulder := swing(hip, 172, 27)
	knee := swing(hip, 52, 21)
	foot := swing(knee, -14, 20)
	legFill := "skin"
	if k.body == "trousers" || k.body == "robe" {
		legFill = k.trim
	}
	elbowS := swing(shoulder, 34, 13)
	c.joined("skin", limb(shoulder, 3.6, elbowS, 3.1), limb(elbowS, 3.1, swing(elbowS, 84, 13), 2.4))
	if k.shield != "none" && k.weapon != "bow" {
		c.at(neck.x-10, neck.y+20, 0.8, 0.8, func() { c.shield(kit{shield: "small", face: k.face, emblem: k.emblem, trim: k.trim}, 1) })
	}
	r := k
	if r.body == "robe" {
		r.body = "tunic"
	}
	c.trunk(r, pose{lean: 8, thighF: 40, thighB: 20}, hip, neck, knee, foot, knee, foot)
	c.joined(legFill, limb(hip, 6, knee, 4.2), limb(knee, 4.2, foot, 2.5))
	c.joined("leather", limb(foot, 2.6, pt{foot.x + 7, foot.y + 1}, 1.8))
	head := swing(neck, 176, 9.5)
	if k.weapon == "bow" { // the horse archer turns in the saddle to shoot
		elbow := swing(shoulder, 88, 14)
		hand := swing(elbow, 92, 13)
		c.head(k, pose{}, neck, head)
		c.weapon(k, pose{weaponAt: 10, drawBo: true}, pt{}, hand)
		e2 := swing(shoulder, 60, 13)
		c.joined("skin", limb(shoulder, 3.8, elbow, 3.2), limb(elbow, 3.2, hand, 2.4))
		c.joined(k.cloth, limb(shoulder, 4.6, e2, 4), limb(e2, 4, swing(shoulder, 80, 6), 3))
	} else {
		c.head(k, pose{}, neck, head)
		elbow := swing(shoulder, -46, 14)
		hand := swing(elbow, 58, 14)
		lance := k
		lance.weapon = "spear"
		c.weapon(lance, pose{weaponAt: -4}, hand, pt{})
		c.joined("skin", limb(shoulder, 4, elbow, 3.4), limb(elbow, 3.4, hand, 2.6))
		c.joined(k.cloth, limb(shoulder, 4.9, swing(shoulder, -46, 7), 4.6))
	}
	c.WriteString(`</g>`)
}

func (k kit) horse() string {
	switch k.shield {
	case "violin", "hex":
		return "white"
	case "oval":
		return "bay"
	}
	return "horse"
}

// elephant draws a war elephant with its tower, 120 units high and facing right.
func (c *canvas) elephant(k kit) {
	leg := func(x, a float64) string {
		top := pt{x, -44}
		knee := swing(top, a, 22)
		foot := swing(knee, a*0.3, 20)
		return limb(top, 11, knee, 8) + limb(knee, 8, foot, 7.4)
	}
	c.joined("elephant", leg(-22, 18), leg(30, -14))
	// Tower and crew.
	c.at(-10, -91, 0.48, 0.48, func() { c.soldier(k.with("bow"), "shoot") })
	c.at(12, -91, 0.48, 0.48, func() { c.soldier(k.with("javelin"), "throw") })
	c.shape(rect(-26, -108, 50, 24), k.cloth)
	for i := range 5 {
		c.shape(rect(-26+float64(i)*11, -113, 6, 7), k.cloth)
	}
	c.stroke(line(-26, -96, 24, -96), k.trim, 2.4)
	c.shape("M-50-52C-52-78-30-90-4-88C18-88 34-86 46-92C60-96 72-86 72-72C74-62 72-54 76-42C79-32 80-22 88-18C92-16 95-20 94-23L98-22C99-14 92-10 85-12C74-16 70-28 66-40L58-50C54-40 44-34 30-32C6-28-20-28-36-34C-46-38-50-44-50-52Z", "elephant")
	c.joined("elephant", leg(-36, -10), leg(42, 16))
	c.shape("M40-90C28-88 26-70 34-58C42-54 52-62 54-76C54-86 50-92 40-90Z", "elephant")
	c.shape("M66-50C74-46 84-46 92-54C88-42 76-38 66-42Z", "white")
	c.plain(ell(62, -76, 1.8, 1.7), "line")
	c.shape(rect(-34, -86, 66, 7), k.trim)
	c.stroke("M-50-54C-56-46-56-38-54-32", "line", 1.6)
}

// chariot draws a classical two-wheeled war-chariot with galloping team, spoked wheel,
// and scythed axle-blade for eastern chariot traditions, standing on 0,0 and facing right.
func (c *canvas) chariot(k kit, nation string) {
	// Galloping war-horse harnessed ahead of the yoke.
	c.at(48, 0, 0.96, 0.96, func() { c.horse(k.horse(), "", k.trim) })
	// Draught pole & yoke binding horse to chariot bed.
	c.stroke("M-12-24C16-24 44-34 72-50", "line", 4.0)
	c.stroke("M-12-24C16-24 44-34 72-50", "wood", 2.4)
	c.stroke(line(44, -56, 44, -40), k.trim, 2.2)
	// Charioteer / warrior standing in the car.
	wk := k
	wk.greave = false
	wk.shield = "none"
	how := "thrust"
	if wk.weapon == "bow" {
		how = "shoot"
	} else {
		wk.weapon = "spear"
	}
	c.at(-22, -23, 0.72, 0.72, func() { c.soldier(wk, how) })
	// Chariot box with curved breastwork in national colours.
	c.shape("M-46-22H-4C-2-36-4-48-10-54C-20-52-32-50-44-46L-46-22Z", k.cloth)
	c.stroke("M-44-46C-32-50-20-52-10-54", k.trim, 2.6)
	c.stroke(line(-45, -34, -4, -36), k.trim, 1.8)
	c.at(-22, -37, 0.52, 0.52, func() { c.emblem(k.emblem, 1) })
	// Spoked wheel.
	wx, wy, wr := -26.0, -20.0, 19.0
	c.stroke(ell(wx, wy, wr, wr), "line", 4.6)
	c.stroke(ell(wx, wy, wr, wr), "metal", 3.0)
	c.stroke(ell(wx, wy, wr-2.4, wr-2.4), "wood", 1.8)
	for i := range 8 {
		a := float64(i) * math.Pi / 4
		c.stroke(line(wx, wy, wx+math.Cos(a)*(wr-2.2), wy+math.Sin(a)*(wr-2.2)), "wood", 1.6)
	}
	c.shape(ell(wx, wy, 4.2, 4.2), "metal")
	// Scythed axle-blade for Ardasha / Persian war-chariots.
	if nation == "ardasha" || k.helmet == "tiara" {
		c.shape(fmt.Sprintf("M%.1f %.1fL%.1f %.1fC%.1f %.1f %.1f %.1f %.1f %.1fL%.1f %.1fZ",
			wx+2, wy-2, wx+24, wy-5, wx+31, wy-3, wx+33, wy+4, wx+26, wy+6, wx+2, wy+2), "metal")
	}
}

func (k kit) with(weapon string) kit { k.weapon = weapon; return k }
