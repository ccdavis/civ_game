package art

import (
	"os"
	"testing"
)

// TestSheet writes contact sheets for looking at; set ART_SHEET to a folder.
func TestSheet(t *testing.T) {
	dir := os.Getenv("ART_SHEET")
	if dir == "" {
		t.Skip("set ART_SHEET to draw contact sheets")
	}
	c := &canvas{st: styles["aegean"]}
	nations := []string{"thalassos", "orestia", "kratos", "ardasha", "qart_melqart", "veldria", "solyma"}
	docs := []string{"athenian", "roman", "spartan", "persian", "carthaginian", "frontier", "macedonian"}
	names := []string{"stand", "march", "thrust", "brace", "kneel", "throw", "shoot", "run", "flee", "walk", "lurk", "strike"}
	c.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1500 1240" width="1500" height="1240">`)
	for i := range nations {
		c.st = styles[battleStyle[nations[i]]]
		y := float64(i) * 150
		c.plain(rect(0, y, 1500, 150), "ground")
		c.st.border(c, y, 1500, false)
		for j, p := range names {
			k := lineKit(docs[i], nations[i])
			if p == "throw" || p == "shoot" {
				k = lightKit(docs[i], nations[i])
			}
			if p == "shoot" {
				k.weapon, k.shield = "bow", "none"
			}
			if p == "strike" {
				k.weapon = "sword"
			}
			c.at(60+float64(j)*88, y+142, 1.1, 1.1, func() { c.soldier(k, p) })
		}
		hk, mount := horseKit(docs[i], nations[i])
		if mount == "elephant" {
			c.at(1220, y+145, 0.95, 0.95, func() { c.elephant(hk) })
		} else {
			c.at(1180, y+142, 1.05, 1.05, func() { c.rider(hk, "") })
		}
		c.at(1360, y+142, 1.05, 1.05, func() { c.rider(hk, "rear") })
		if c.st.over != nil {
			c.at(0, y, 1, 1, func() { c.st.over(c, 1500, 150) })
		}
	}
	c.f(`</svg>`)
	if err := os.WriteFile(dir+"/figures.svg", []byte(c.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBattleSheet(t *testing.T) {
	dir := os.Getenv("ART_SHEET")
	if dir == "" {
		t.Skip("set ART_SHEET to draw contact sheets")
	}
	side := func(n, d, tac string, troops, fallen int) Side {
		return Side{Nation: n, Name: n, Doctrine: d, Tactic: tac, Troops: troops, Fallen: fallen}
	}
	list := []Battle{
		{Artist: "orestia", Home: "kratos", Terrain: "pass", Ours: side("orestia", "roman", "phalanx_push", 5000, 300), Theirs: side("kratos", "spartan", "shield_wall", 5000, 100)},
		{Artist: "kratos", Home: "orestia", Terrain: "hills", Ours: side("kratos", "spartan", "phalanx_push", 5000, 100), Theirs: side("orestia", "roman", "feigned_retreat", 4000, 0), Edge: 0.6},
		{Artist: "thalassos", Home: "solyma", Terrain: "coastal", Ours: side("thalassos", "athenian", "skirmish_harass", 4000, 100), Theirs: side("solyma", "macedonian", "phalanx_push", 5000, 200), Landing: "ours"},
		{Artist: "ardasha", Home: "veldria", Terrain: "river", Ours: side("ardasha", "persian", "flank_cavalry", 7000, 100), Theirs: side("veldria", "frontier", "shield_wall", 4000, 300)},
		{Artist: "qart_melqart", Home: "thalassos", Terrain: "siege", Ours: side("qart_melqart", "carthaginian", "flank_cavalry", 7000, 100), Theirs: side("thalassos", "athenian", "phalanx_push", 4000, 300)},
		{Artist: "veldria", Home: "veldria", Terrain: "hills", Ours: side("veldria", "frontier", "irregular_ambush", 6000, 100), Theirs: side("ardasha", "persian", "phalanx_push", 6000, 300), Edge: 0.3},
		{Artist: "solyma", Home: "solyma", Terrain: "plain", Ours: side("solyma", "macedonian", "", 5000, 0), Theirs: side("kratos", "spartan", "", 6000, 0)},
		{Artist: "solyma", Home: "solyma", Terrain: "plain", Ours: side("solyma", "macedonian", "phalanx_push", 5000, 100), Theirs: side("qart_melqart", "carthaginian", "orderly_withdraw", 6000, 0)},
	}
	list[4].Theirs.Walls = 60
	list[6].Ours.Ruler = true
	list[5].Ours.Militia = true
	c := &canvas{st: styles["mosaic"]}
	c.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2020 730" width="2020" height="730">`)
	for i, b := range list {
		c.f(`<svg x="%d" y="%d" width="1000" height="176">%s</svg>`, i%2*1015, i/2*183, b.SVG())
		t.Log(b.Words())
	}
	c.f(`</svg>`)
	if err := os.WriteFile(dir+"/battles.svg", []byte(c.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCitySheet(t *testing.T) {
	dir := os.Getenv("ART_SHEET")
	if dir == "" {
		t.Skip("set ART_SHEET to draw contact sheets")
	}
	full := City{Works: 90, Walls: 60, Temples: 60, GreatTemples: 2, Ships: 40, People: 150, Soil: 85, Forests: 70, Order: 70, Grain: 0.8}
	poor := City{Works: 47, Peak: 72, Walls: 25, Temples: 30, Ships: 9, People: 90, Soil: 45, Forests: 24, Order: 20, Grain: 0.2, Building: true}
	c := &canvas{st: styles["mosaic"]}
	c.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2020 1700" width="2020" height="1700">`)
	for i, n := range []string{"thalassos", "orestia", "kratos", "ardasha", "qart_melqart", "veldria", "solyma"} {
		for j, v := range []City{full, poor} {
			v.Nation, v.Name = n, n
			if i == 1 && j == 0 {
				v.Festival, v.Rites = true, true
			}
			if i == 6 && j == 0 {
				v.Fallow, v.Rites = true, true
			}
			c.f(`<svg x="%d" y="%d" width="1000" height="204">%s</svg>`, j*1015, i*210, v.SVG())
			if i == 0 || i == 6 {
				t.Log(v.Words())
			}
		}
	}
	c.f(`</svg>`)
	if err := os.WriteFile(dir+"/cities.svg", []byte(c.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSceneSheet(t *testing.T) {
	dir := os.Getenv("ART_SHEET")
	if dir == "" {
		t.Skip("set ART_SHEET to draw contact sheets")
	}
	list := []Picture{
		Muster{Nation: "qart_melqart", Doctrine: "carthaginian", Troops: 9000, Training: 90, Walls: 60}, Muster{Nation: "thalassos", Doctrine: "athenian", Troops: 4000, Training: 35, Walls: 20},
		March{Artist: "orestia", Nation: "ardasha", Name: "Ardasha", Doctrine: "persian", Home: "orestia"}, March{Artist: "solyma", Nation: "qart_melqart", Name: "Qart", Doctrine: "carthaginian", Home: "solyma"},
		Envoys{Artist: "orestia", Doctrine: "roman", Nation: "ardasha", Name: "Ardasha"}, Envoys{Artist: "kratos", Doctrine: "spartan", Nation: "solyma", Name: "Solyma"},
		Scholars{Nation: "thalassos", Focus: "philosophy"}, Scholars{Nation: "orestia", Focus: "mechanics"}, Scholars{Nation: "solyma", Focus: "civic"}, Scholars{Nation: "ardasha", Focus: "agronomy"},
		Camp{Nation: "orestia", Doctrine: "roman", Home: "kratos", Ruler: true, Sick: true}, Camp{Nation: "veldria", Doctrine: "frontier", Home: "veldria"},
	}
	c := &canvas{st: styles["mosaic"]}
	c.f(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2020 1100" width="2020" height="1100">`)
	for i, p := range list {
		c.f(`<svg x="%d" y="%d" width="1000" height="176">%s</svg>`, i%2*1015, i/2*183, p.SVG())
	}
	c.f(`</svg>`)
	if err := os.WriteFile(dir+"/scenes.svg", []byte(c.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
