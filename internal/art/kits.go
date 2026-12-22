package art

// cloth is the colour each realm's soldiers wear, trim its second colour, and emblem the device on
// its shields.
var livery = map[string]struct{ cloth, trim, face, emblem string }{
	"thalassos":    {"blue", "white", "white", "octopus"},
	"orestia":      {"red", "white", "red", "eagle"},
	"kratos":       {"red", "yellow", "yellow", "lambda"},
	"ardasha":      {"yellow", "blue", "purple", "sun"},
	"qart_melqart": {"purple", "white", "white", "crescent"},
	"veldria":      {"green", "yellow", "red", "boar"},
	"solyma":       {"white", "blue", "yellow", "lotus"},
}

// lineKit arms the heavy foot of a military tradition in a realm's colours.
func lineKit(doctrine, nation string) kit {
	l := livery[nation]
	k := kit{cloth: l.cloth, trim: l.trim, face: l.face, emblem: l.emblem, hair: "short", shield: "round", weapon: "spear"}
	switch doctrine {
	case "athenian":
		k.helmet, k.crest, k.body, k.greave = "attic", l.cloth, "linen", true
		if l.cloth == "white" {
			k.crest = "blue"
		}
	case "spartan":
		k.helmet, k.crest, k.body, k.greave, k.beard, k.hair, k.cloth = "corinthian", "red", "bronze", true, true, "long", "red"
	case "roman":
		k.helmet, k.crest, k.body, k.shield, k.weapon = "montefortino", "red", "mail", "oval", "pilum"
	case "carthaginian":
		k.helmet, k.crest, k.body, k.beard = "conical", "purple", "linen", true
	case "persian":
		k.helmet, k.crest, k.body, k.shield, k.beard, k.hair = "tiara", "yellow", "robe", "violin", true, "long"
	case "macedonian":
		k.helmet, k.crest, k.body, k.shield, k.weapon, k.greave = "phrygian", "", "linen", "small", "pike", true
	default: // frontier
		k.helmet, k.crest, k.body, k.shield, k.beard, k.hair = "boar", "metal", "trousers", "hex", true, "long"
	}
	return k
}

// lightKit arms the skirmishers.
func lightKit(doctrine, nation string) kit {
	l := livery[nation]
	k := kit{helmet: "none", body: "tunic", cloth: l.cloth, trim: l.trim, face: l.face, emblem: l.emblem, shield: "small", weapon: "javelin", hair: "short"}
	switch doctrine {
	case "persian":
		k.helmet, k.crest, k.body, k.weapon, k.shield, k.beard = "tiara", "yellow", "robe", "bow", "none", true
	case "carthaginian": // slingers from the isles
		k.weapon, k.shield = "sling", "none"
	case "frontier":
		k.body, k.weapon, k.shield, k.hair, k.beard = "trousers", "bow", "none", "long", true
	case "macedonian":
		k.weapon, k.shield, k.body = "bow", "none", "bare"
	}
	return k
}

// horseKit arms the cavalry; mount says what it rides.
func horseKit(doctrine, nation string) (k kit, mount string) {
	k = lineKit(doctrine, nation)
	mount = "horse"
	switch doctrine {
	case "carthaginian":
		mount = "elephant"
	case "persian":
		k.weapon = "bow"
	}
	k.greave = false
	return k, mount
}

// folkKit is a citizen called from the fields.
func folkKit(nation string, i int) kit {
	l := livery[nation]
	k := kit{helmet: "none", body: "tunic", cloth: l.cloth, trim: "leather", shield: "none", hair: "short", beard: i%2 == 0}
	k.weapon = []string{"scythe", "sling", "club", "javelin"}[i%4]
	if i%3 == 1 {
		k.cloth = "white"
	}
	if nation == "veldria" {
		k.body, k.trim, k.hair = "trousers", "yellow", "long"
	}
	if nation == "solyma" {
		k.body, k.cloth, k.beard = "bare", "white", false
	}
	return k
}
