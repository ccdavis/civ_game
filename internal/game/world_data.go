package game

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// DoctrineOrder defines the canonical display order of military doctrines.
var DoctrineOrder = []string{
	"athenian",
	"spartan",
	"roman",
	"carthaginian",
	"persian",
	"macedonian",
	"frontier",
}

// Doctrines holds the seven classical military doctrines of Kalyria.
var Doctrines = map[string]MilitaryDoctrine{
	"athenian": {
		ID:                    "athenian",
		Name:                  "Civic Hoplite & Trireme Fleet (Athenian)",
		HistoricalInspiration: "Classical Athens",
		Organization:          "Citizen Hoplite Militia + Professional Rowers",
		Description: "A proud citizen-militia backed by a supreme oared navy and fortified ports. " +
			"Excels at sea control, amphibious raids, and protecting maritime trade, " +
			"but fields modest cavalry and relies on seasonal citizen call-ups on land.",
		HeavyInfantry:     1.05,
		LightInfantry:     0.95,
		Cavalry:           0.70,
		Naval:             1.45,
		Siege:             1.00,
		StandingRatio:     0.35,
		MercenaryReliance: 0.15,
		UpkeepCoinPerK:    8.5,
		UpkeepGrainPerK:   1.8,
		TrainingBase:      68.0,
		TerrainBonuses:    map[string]float64{"coastal": 0.25, "hills": 0.05, "plain": -0.05},
		ReformYears:       5,
		ReformCostCoin:    260.0,
		Strengths:         "Dominant navy, amphibious reach, strong coastal defense, low peacetime land upkeep.",
		Weaknesses:        "Weak cavalry on open plains; citizen militia suffers if campaigns drag through harvest.",
	},
	"spartan": {
		ID:                    "spartan",
		Name:                  "Warrior-Caste Phalanx (Spartan)",
		HistoricalInspiration: "Classical Sparta",
		Organization:          "Full-Time Standing Heavy Infantry Elite",
		Description: "A lifelong martial brotherhood drilled from youth into an unbreakable bronze phalanx. " +
			"Peerless in close combat and mountain passes, yet chronically short of manpower, " +
			"ships, and horsemen—and dependent on subject laborers back home.",
		HeavyInfantry:     1.48,
		LightInfantry:     0.75,
		Cavalry:           0.55,
		Naval:             0.55,
		Siege:             0.75,
		StandingRatio:     0.80,
		MercenaryReliance: 0.05,
		UpkeepCoinPerK:    6.0,
		UpkeepGrainPerK:   2.4,
		TrainingBase:      90.0,
		TerrainBonuses:    map[string]float64{"pass": 0.30, "river": 0.15, "plain": 0.10, "siege": -0.15},
		ReformYears:       7,
		ReformCostCoin:    320.0,
		Strengths:         "Unmatched heavy infantry discipline and morale; deadly in passes and pitched battle.",
		Weaknesses:        "Small manpower pool, weak navy & siegecraft, scarce cavalry, high domestic risk if away.",
	},
	"roman": {
		ID:                    "roman",
		Name:                  "Manipular Citizen-Levy & Engineers (Roman)",
		HistoricalInspiration: "Mid-to-Late Roman Republic",
		Organization:          "Disciplined Civic Levy Cohorts + Field Engineers",
		Description: "Flexible infantry lines drawn from smallholding farmers, trained in entrenchment, " +
			"road-building, and relentless siegecraft. Less dazzling than shock cavalry, " +
			"yet brutally resilient in rough ground and prolonged wars of attrition.",
		HeavyInfantry:     1.28,
		LightInfantry:     1.05,
		Cavalry:           0.85,
		Naval:             0.85,
		Siege:             1.35,
		StandingRatio:     0.45,
		MercenaryReliance: 0.05,
		UpkeepCoinPerK:    7.5,
		UpkeepGrainPerK:   2.1,
		TrainingBase:      78.0,
		TerrainBonuses:    map[string]float64{"hills": 0.20, "siege": 0.25, "river": 0.10, "plain": 0.08},
		ReformYears:       6,
		ReformCostCoin:    280.0,
		Strengths:         "Adaptable in all terrain, superior siegecraft, deep citizen reserves, rapid recovery.",
		Weaknesses:        "Vulnerable if smallholders are displaced by latifundia estates; modest cavalry.",
	},
	"carthaginian": {
		ID:                    "carthaginian",
		Name:                  "Mercenary & Naval Combine (Carthaginian)",
		HistoricalInspiration: "Carthage",
		Organization:          "Elite Citizen Guard + Specialist Mercenaries & Great Fleet",
		Description: "Wealthy maritime power combining a huge war fleet with hired specialists—" +
			"steppe horsemen, island slingers, heavy shock troops, and war beasts. " +
			"Devastating while the treasury flows, dangerous if pay falls into arrears.",
		HeavyInfantry:     1.00,
		LightInfantry:     1.20,
		Cavalry:           1.25,
		Naval:             1.40,
		Siege:             1.10,
		StandingRatio:     0.55,
		MercenaryReliance: 0.70,
		UpkeepCoinPerK:    12.5,
		UpkeepGrainPerK:   1.9,
		TrainingBase:      72.0,
		TerrainBonuses:    map[string]float64{"coastal": 0.22, "plain": 0.15, "hills": 0.05},
		ReformYears:       5,
		ReformCostCoin:    300.0,
		Strengths:         "Versatile combined arms, top-tier navy, spares citizen farmers from fighting.",
		Weaknesses:        "Very expensive in coin; mercenaries waver or mutiny if treasury runs dry or coin is debased.",
	},
	"persian": {
		ID:                    "persian",
		Name:                  "Imperial Cavalry & Provincial Levies (Persian)",
		HistoricalInspiration: "Achaemenid Persia",
		Organization:          "Standing Royal Guard + Vast Horse-Archer & Levy Host",
		Description: "A grand imperial host anchored by armored royal guards, swarms of horse archers, " +
			"shock cavalry, and massive provincial levies. Overwhelms foes on open plains, " +
			"though logistics are heavy and levies struggle in narrow mountain passes.",
		HeavyInfantry:     0.92,
		LightInfantry:     1.22,
		Cavalry:           1.45,
		Naval:             0.95,
		Siege:             1.12,
		StandingRatio:     0.50,
		MercenaryReliance: 0.25,
		UpkeepCoinPerK:    9.5,
		UpkeepGrainPerK:   2.3,
		TrainingBase:      66.0,
		TerrainBonuses:    map[string]float64{"plain": 0.28, "river": 0.05, "pass": -0.18},
		ReformYears:       6,
		ReformCostCoin:    310.0,
		Strengths:         "Dominant cavalry and archers, huge manpower pool, strong siege logistics.",
		Weaknesses:        "Struggles in mountain passes; heavy grain and maintenance footprint.",
	},
	"macedonian": {
		ID:                    "macedonian",
		Name:                  "Pike Phalanx & Companion Cavalry (Macedonian)",
		HistoricalInspiration: "Philip II & Alexander",
		Organization:          "Professional Hammer-and-Anvil Combined Arms",
		Description: "A tightly coordinated standing army pairing long-pike phalanxes as an immovable anvil " +
			"with elite noble shock cavalry as the hammer. Expensive and demanding to train, " +
			"yet lethal in decisive pitched battles.",
		HeavyInfantry:     1.32,
		LightInfantry:     1.00,
		Cavalry:           1.35,
		Naval:             0.75,
		Siege:             1.22,
		StandingRatio:     0.75,
		MercenaryReliance: 0.20,
		UpkeepCoinPerK:    11.0,
		UpkeepGrainPerK:   2.2,
		TrainingBase:      84.0,
		TerrainBonuses:    map[string]float64{"plain": 0.22, "river": 0.12, "hills": -0.05},
		ReformYears:       7,
		ReformCostCoin:    350.0,
		Strengths:         "Deadly combined-arms synergy, strong siege train, high professionalism.",
		Weaknesses:        "High standing coin upkeep; long and costly to reform into; modest navy.",
	},
	"frontier": {
		ID:                    "frontier",
		Name:                  "Frontier Militia & Forest Skirmishers",
		HistoricalInspiration: "Thracian / Samnite / Highland Confederacies",
		Organization:          "Decentralized Regional Militia & Light Infantry",
		Description: "Hardy local warbands, bowmen, and javelineers who know every ridge and ford. " +
			"Very cheap to maintain and punishing to invaders in rough terrain, " +
			"though outmatched by heavy phalanxes on open ground.",
		HeavyInfantry:     0.80,
		LightInfantry:     1.35,
		Cavalry:           0.95,
		Naval:             0.65,
		Siege:             0.70,
		StandingRatio:     0.20,
		MercenaryReliance: 0.05,
		UpkeepCoinPerK:    4.5,
		UpkeepGrainPerK:   1.5,
		TrainingBase:      62.0,
		TerrainBonuses:    map[string]float64{"hills": 0.28, "pass": 0.22, "river": 0.15, "plain": -0.15},
		ReformYears:       4,
		ReformCostCoin:    190.0,
		Strengths:         "Very low upkeep, excels in hills/passes/ambushes, minimal harvest disruption.",
		Weaknesses:        "Weak in open-field pitched battles and formal city sieges.",
	},
}

// RouteInfo describes the direct or transit route between two realms.
type RouteInfo struct {
	Distance   int
	Terrain    string
	Route      string // land, sea, transit, distant
	TransitIDs []string
	Path       []string
	NeedsSea   bool
}

// Geography maps each realm to its direct neighbors and route metadata. A bordering realm, or one
// a single voyage away, is reached and fought within the year (Distance 1); see marches.go.
var Geography = map[string]map[string]RouteInfo{
	"thalassos": {
		"veldria":      {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"orestia":      {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"kratos":       {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"qart_melqart": {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"solyma":       {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
	},
	"veldria": {
		"thalassos": {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"orestia":   {Distance: 1, Terrain: "river", Route: "land"},
		"ardasha":   {Distance: 1, Terrain: "hills", Route: "land"},
	},
	"orestia": {
		"thalassos": {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"veldria":   {Distance: 1, Terrain: "river", Route: "land"},
		"ardasha":   {Distance: 1, Terrain: "plain", Route: "land"},
		"kratos":    {Distance: 1, Terrain: "pass", Route: "land"},
		"solyma":    {Distance: 1, Terrain: "river", Route: "land"},
	},
	"kratos": {
		"orestia":      {Distance: 1, Terrain: "pass", Route: "land"},
		"thalassos":    {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"qart_melqart": {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"solyma":       {Distance: 1, Terrain: "pass", Route: "land"},
	},
	"ardasha": {
		"veldria":      {Distance: 1, Terrain: "hills", Route: "land"},
		"orestia":      {Distance: 1, Terrain: "plain", Route: "land"},
		"solyma":       {Distance: 1, Terrain: "plain", Route: "land"},
		"qart_melqart": {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
	},
	"qart_melqart": {
		"thalassos": {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"kratos":    {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"solyma":    {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"ardasha":   {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
	},
	"solyma": {
		"orestia":      {Distance: 1, Terrain: "river", Route: "land"},
		"kratos":       {Distance: 1, Terrain: "pass", Route: "land"},
		"ardasha":      {Distance: 1, Terrain: "plain", Route: "land"},
		"qart_melqart": {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
		"thalassos":    {Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true},
	},
}

// NeighborOrder defines deterministic neighbor iteration order for Geography lookups.
func OrderedNeighbors(src string) []string {
	nbMap := Geography[src]
	res := make([]string, 0, len(nbMap))
	for _, id := range NationOrder {
		if _, ok := nbMap[id]; ok {
			res = append(res, id)
		}
	}
	return res
}

// IsDirectNeighbor reports whether dst is directly reachable from src without crossing a third nation.
func IsDirectNeighbor(src, dst string) bool {
	_, ok := Geography[src][dst]
	return ok
}

// FindTransitRoutes returns shortest transit routes between non-adjacent nations (empty if direct neighbors).
func FindTransitRoutes(src, dst string, allowSea bool) []RouteInfo {
	if src == dst || IsDirectNeighbor(src, dst) {
		return nil
	}
	if _, ok := Geography[src]; !ok {
		return nil
	}
	if _, ok := Geography[dst]; !ok {
		return nil
	}

	queue := [][]string{{src}}
	var found [][]string
	bestLen := -1

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		if bestLen >= 0 && len(path) > bestLen {
			break
		}
		cur := path[len(path)-1]
		if cur == dst {
			bestLen = len(path)
			found = append(found, path)
			continue
		}
		for _, nb := range OrderedNeighbors(cur) {
			if slices.Contains(path, nb) {
				continue
			}
			info := Geography[cur][nb]
			if !allowSea && info.Route == "sea" {
				continue
			}
			nextPath := make([]string, len(path)+1)
			copy(nextPath, path)
			nextPath[len(path)] = nb
			queue = append(queue, nextPath)
		}
	}

	routes := make([]RouteInfo, 0, len(found))
	for _, path := range found {
		needsSea := false
		landLegs := 0
		var lastLeg RouteInfo
		for i := 0; i < len(path)-1; i++ {
			leg := Geography[path[i]][path[i+1]]
			if leg.Route == "sea" {
				needsSea = true
			} else {
				landLegs++
			}
			lastLeg = leg
		}
		// Only marching overland across another realm takes a year; a voyage does not.
		dist := 1
		if landLegs >= 2 {
			dist = 2
		}
		routeKind := "land"
		if needsSea {
			routeKind = "sea"
		}
		transitIDs := slices.Clone(path[1 : len(path)-1])
		routes = append(routes, RouteInfo{
			Path:       path,
			TransitIDs: transitIDs,
			NeedsSea:   needsSea,
			Distance:   dist,
			Terrain:    lastLeg.Terrain,
			Route:      routeKind,
		})
	}

	slices.SortFunc(routes, func(a, b RouteInfo) int {
		if a.NeedsSea != b.NeedsSea {
			if !a.NeedsSea {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(a.Distance, b.Distance); c != 0 {
			return c
		}
		return cmp.Compare(strings.Join(a.TransitIDs, ","), strings.Join(b.TransitIDs, ","))
	})
	return routes
}

// GetRouteInfo returns distance, terrain, and route kind between two nations.
func GetRouteInfo(src, dst string) RouteInfo {
	if info, ok := Geography[src][dst]; ok {
		return info
	}
	transitRoutes := FindTransitRoutes(src, dst, true)
	if len(transitRoutes) > 0 {
		best := transitRoutes[0]
		routeKind := "transit"
		if best.NeedsSea {
			routeKind = "sea"
		}
		return RouteInfo{
			Distance:   best.Distance,
			Terrain:    best.Terrain,
			Route:      routeKind,
			TransitIDs: slices.Clone(best.TransitIDs),
			Path:       slices.Clone(best.Path),
			NeedsSea:   best.NeedsSea,
		}
	}
	return RouteInfo{Distance: 2, Terrain: "plain", Route: "distant"}
}

// WorldOverview is the introductory lore text for Kalyria.
const WorldOverview = `THE CONTINENT OF KALYRIA & THE GULF OF SARON
============================================
West of the endless Myrtoan Ocean lies the continent of KALYRIA—a sun-baked realm of
fertile river valleys, terraced limestone highlands, cedar-clad northern ridges, arid
southern oases, and island-studded seas.

Civilization stands at a classical crossroads: iron plows and bronze-armored phalanxes,
trireme fleets, silver coinage circulating in bustling harbors while country folk still
barter grain and olive oil, and great estates worked by enslaved captives steadily crowding
out ancient smallholding villages.

Seven realms vie for survival, prosperity, or hegemony—yet every ruler faces an older foe
than rival armies: the quiet arithmetic of soil, timber, ore, and maintenance. Build your
roads, temples, fleets, and bureaucracy beyond what your land can sustain, and even the
proudest empire begins the long, stair-step decline.
`

// CreateInitialNations builds the seven distinct civilizations of Kalyria.
// Uses Go 1.27 promoted field selectors in struct literals for NationIdentity, NationTraits, and Officer.
func CreateInitialNations() map[string]*Nation {
	nations := initialNations()
	for id, n := range nations {
		n.Guile = defaultGuile[id]
		n.Greer.Peak = n.Greer.Capital
	}
	return nations
}

func initialNations() map[string]*Nation {
	return map[string]*Nation{
		"thalassos": {
			ID:           "thalassos",
			Name:         "The League of Thalassos",
			ShortName:    "Thalassos",
			Capital:      "Kyme-on-the-Sound",
			RegionDesc:   "Western Archipelago & Rocky Headlands on the Gulf of Saron",
			SocietyDesc:  "A lively maritime merchant-republic of craftsmen, shipwrights, and silver-traders. Rich in coin and civic brilliance, yet its rocky soil cannot feed its cities alone—it depends on sea lanes, tribute, and grain imports.",
			CurrencyName: "Silver Staters",
			IsCoastal:    true,
			IsIsland:     true,

			Attractiveness:  9,
			Friendliness:    6,
			Warlikeness:     5,
			Industriousness: 9,

			Smallholders: 52.0,
			UrbanFree:    62.0,
			Slaves:       34.0,
			EstateShare:  0.25,

			Monetization: 0.68,
			Treasury:     340.0,
			CoinPurity:   0.98,
			GrainStores:  95.0,
			Provinces:    4,

			DoctrineID:     "athenian",
			StandingTroops: 4500,
			Fleet:          65,
			ArmyTraining:   70.0,
			Fortifications: 65.0,
			General:        General{Name: "Nikandros of Kyme", Competence: 7, Trait: "Tactician", Loyalty: 75.0},
			Deputy:         Deputy{Name: "Kallias", Title: "First Archon", Competence: 7, Personality: "Scholarly Patron", Loyalty: 75.0},

			Stability:   74.0,
			SlaveUnrest: 18.0,
			Prestige:    66.0,

			Greer: GreerState{
				SoilFertility:   66.0,
				Forests:         62.0,
				MineReserves:    68.0,
				VirginLand:      24.0,
				Capital:         66.0,
				LastProduction:  69.0,
				LastMaintenance: 63.0,
				LastSurplus:     6.0,
				CrisisType:      "none",
			},
			Tech:          TechState{Agronomy: 0, Mechanics: 1, Civic: 1, Philosophy: 1, Focus: "mechanics"},
			Policy:        PolicyState{TaxLevel: "moderate", LandPolicy: "balanced", CapitalStance: "maintain", TechPatronage: "modest", SlaveryPolicy: "status_quo", CoinPolicy: "sound_coin"},
			RulerLocation: "capital",
			Alive:         true,
			LastWeather:   "Normal",
		},
		"orestia": {
			ID:           "orestia",
			Name:         "The Republic of Orestia",
			ShortName:    "Orestia",
			Capital:      "Orestium",
			RegionDesc:   "Fertile Central Valley of the Great River Halyx",
			SocietyDesc:  "A sturdy, ambitious civic republic built on free farming villages—now feeling the pull of senatorial latifundia estates buying up debt-ridden farms with war captives. Balanced, resilient, and positioned at the crossroads of the continent.",
			CurrencyName: "Silver Drachms",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  8,
			Friendliness:    6,
			Warlikeness:     7,
			Industriousness: 8,

			Smallholders: 98.0,
			UrbanFree:    40.0,
			Slaves:       38.0,
			EstateShare:  0.35,

			Monetization: 0.45,
			Treasury:     240.0,
			CoinPurity:   0.95,
			GrainStores:  145.0,
			Provinces:    5,

			DoctrineID:     "roman",
			StandingTroops: 6500,
			Fleet:          22,
			ArmyTraining:   76.0,
			Fortifications: 62.0,
			General:        General{Name: "Marcus Valerios", Competence: 8, Trait: "Siegecraft", Loyalty: 75.0},
			Deputy:         Deputy{Name: "Gaius Tellenus", Title: "Proconsul", Competence: 7, Personality: "Cautious Steward", Loyalty: 75.0},

			Stability:   76.0,
			SlaveUnrest: 20.0,
			Prestige:    60.0,

			Greer: GreerState{
				SoilFertility:   92.0,
				Forests:         78.0,
				MineReserves:    72.0,
				VirginLand:      48.0,
				Capital:         56.0,
				LastProduction:  66.0,
				LastMaintenance: 53.0,
				LastSurplus:     13.0,
				CrisisType:      "none",
			},
			Tech:          TechState{Agronomy: 1, Mechanics: 0, Civic: 1, Philosophy: 0, Focus: "agronomy"},
			Policy:        PolicyState{TaxLevel: "moderate", LandPolicy: "balanced", CapitalStance: "expand", TechPatronage: "modest", SlaveryPolicy: "status_quo", CoinPolicy: "sound_coin"},
			RulerLocation: "capital",
			Alive:         true,
			LastWeather:   "Normal",
		},
		"kratos": {
			ID:           "kratos",
			Name:         "The Iron Ephorate of Kratos",
			ShortName:    "Kratos",
			Capital:      "Lakedor",
			RegionDesc:   "Fortified Highland Basin & Southern Mountain Passes",
			SocietyDesc:  "An austere, xenophobic warrior-oligarchy ruling a vast bound helot population. Trade and silver are officially scorned in favor of iron tokens and barracks discipline. Feared on every battlefield, yet forever haunted by the threat of servile revolt.",
			CurrencyName: "Iron Obeloi",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  3,
			Friendliness:    2,
			Warlikeness:     9,
			Industriousness: 5,

			Smallholders: 32.0,
			UrbanFree:    14.0,
			Slaves:       78.0,
			EstateShare:  0.62,

			Monetization: 0.16,
			Treasury:     120.0,
			CoinPurity:   0.90,
			GrainStores:  135.0,
			Provinces:    4,

			DoctrineID:     "spartan",
			StandingTroops: 8200,
			Fleet:          10,
			ArmyTraining:   92.0,
			Fortifications: 58.0,
			General:        General{Name: "Leonydas the Stern", Competence: 9, Trait: "Inspirational", Loyalty: 75.0},
			Deputy:         Deputy{Name: "Ephor Theron", Title: "Chief Ephor", Competence: 6, Personality: "Warhawk", Loyalty: 75.0},

			Stability:   70.0,
			SlaveUnrest: 38.0,
			Prestige:    68.0,

			Greer: GreerState{
				SoilFertility:   78.0,
				Forests:         74.0,
				MineReserves:    76.0,
				VirginLand:      40.0,
				Capital:         40.0,
				LastProduction:  48.0,
				LastMaintenance: 39.0,
				LastSurplus:     9.0,
				CrisisType:      "none",
			},
			Tech:          TechState{Agronomy: 0, Mechanics: 0, Civic: 0, Philosophy: 0, Focus: "none"},
			Policy:        PolicyState{TaxLevel: "moderate", LandPolicy: "favor_estates", CapitalStance: "maintain", TechPatronage: "none", SlaveryPolicy: "status_quo", CoinPolicy: "sound_coin"},
			RulerLocation: "capital",
			Alive:         true,
			LastWeather:   "Normal",
		},
		"ardasha": {
			ID:           "ardasha",
			Name:         "The Golden Satrapy of Ardasha",
			ShortName:    "Ardasha",
			Capital:      "Susa-Kalyr",
			RegionDesc:   "Broad Eastern Plains, Royal Roads & Steppe Marches",
			SocietyDesc:  "A glittering imperial monarchy with royal highways, irrigated estates, horse-breeding steppes, and vast tribute coffers. Enormously rich and imposing, yet its immense palaces, roads, and canals already press hard against its maintenance threshold.",
			CurrencyName: "Gold Dariks",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  8,
			Friendliness:    5,
			Warlikeness:     7,
			Industriousness: 7,

			Smallholders: 108.0,
			UrbanFree:    58.0,
			Slaves:       64.0,
			EstateShare:  0.48,

			Monetization: 0.52,
			Treasury:     430.0,
			CoinPurity:   0.97,
			GrainStores:  185.0,
			Provinces:    6,

			DoctrineID:     "persian",
			StandingTroops: 10500,
			Fleet:          30,
			ArmyTraining:   68.0,
			Fortifications: 68.0,
			General:        General{Name: "Artaphernes", Competence: 7, Trait: "Aggressive", Loyalty: 75.0},
			Deputy:         Deputy{Name: "Mardonios", Title: "Grand Vizier", Competence: 6, Personality: "Ambitious Oligarch", Loyalty: 75.0},

			Stability:   68.0,
			SlaveUnrest: 24.0,
			Prestige:    82.0,

			Greer: GreerState{
				SoilFertility:   82.0,
				Forests:         56.0,
				MineReserves:    78.0,
				VirginLand:      30.0,
				Capital:         92.0,
				LastProduction:  93.0,
				LastMaintenance: 90.0,
				LastSurplus:     3.0,
				CrisisType:      "none",
			},
			Tech:          TechState{Agronomy: 1, Mechanics: 1, Civic: 1, Philosophy: 0, Focus: "civic"},
			Policy:        PolicyState{TaxLevel: "heavy", LandPolicy: "favor_estates", CapitalStance: "expand", TechPatronage: "modest", SlaveryPolicy: "status_quo", CoinPolicy: "sound_coin"},
			RulerLocation: "capital",
			Alive:         true,
			LastWeather:   "Normal",
		},
		"qart_melqart": {
			ID:           "qart_melqart",
			Name:         "The Suffetate of Qart-Melqart",
			ShortName:    "Qart-Melqart",
			Capital:      "Qart-Hadasht",
			RegionDesc:   "Southern Barrier Isles & Fertile Cape across the Gulf of Saron",
			SocietyDesc:  "A shrewd maritime plutocracy of navigators, silver-miners, and plantation lords. Its harbors overflow with foreign wares and hired mercenaries, while slave-worked coastal estates export olive oil and grain—quietly exhausting the fragile coastal topsoil.",
			CurrencyName: "Silver Shekels",
			IsCoastal:    true,
			IsIsland:     true,

			Attractiveness:  8,
			Friendliness:    6,
			Warlikeness:     6,
			Industriousness: 9,

			Smallholders: 44.0,
			UrbanFree:    56.0,
			Slaves:       58.0,
			EstateShare:  0.58,

			Monetization: 0.72,
			Treasury:     410.0,
			CoinPurity:   0.96,
			GrainStores:  120.0,
			Provinces:    4,

			DoctrineID:     "carthaginian",
			StandingTroops: 7000,
			Fleet:          60,
			ArmyTraining:   73.0,
			Fortifications: 72.0,
			General:        General{Name: "Hamilcar Barqa", Competence: 8, Trait: "Tactician", Loyalty: 75.0},
			Deputy:         Deputy{Name: "Hanno the Elder", Title: "Senior Suffete", Competence: 8, Personality: "Cautious Steward", Loyalty: 75.0},

			Stability:   72.0,
			SlaveUnrest: 28.0,
			Prestige:    70.0,

			Greer: GreerState{
				SoilFertility:   74.0,
				Forests:         58.0,
				MineReserves:    88.0,
				VirginLand:      26.0,
				Capital:         72.0,
				LastProduction:  77.0,
				LastMaintenance: 70.0,
				LastSurplus:     7.0,
				CrisisType:      "none",
			},
			Tech:          TechState{Agronomy: 1, Mechanics: 1, Civic: 1, Philosophy: 0, Focus: "civic"},
			Policy:        PolicyState{TaxLevel: "moderate", LandPolicy: "favor_estates", CapitalStance: "maintain", TechPatronage: "modest", SlaveryPolicy: "status_quo", CoinPolicy: "sound_coin"},
			RulerLocation: "capital",
			Alive:         true,
			LastWeather:   "Normal",
		},
		"veldria": {
			ID:           "veldria",
			Name:         "The River Confederacy of Veldria",
			ShortName:    "Veldria",
			Capital:      "Branford",
			RegionDesc:   "Northern Timberlands, Twin Rivers & Copper Hills",
			SocietyDesc:  "A rugged, neighborly league of free smallholding clans, river rafters, and hill-miners. Coinage is still rare outside market towns and grand monuments are few—giving Veldria abundant virgin soil, dense forests, and vast room to grow without maintenance strain.",
			CurrencyName: "Copper Talons",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  6,
			Friendliness:    8,
			Warlikeness:     4,
			Industriousness: 7,

			Smallholders: 94.0,
			UrbanFree:    20.0,
			Slaves:       10.0,
			EstateShare:  0.12,

			Monetization: 0.22,
			Treasury:     130.0,
			CoinPurity:   0.94,
			GrainStores:  130.0,
			Provinces:    4,

			DoctrineID:     "frontier",
			StandingTroops: 4200,
			Fleet:          12,
			ArmyTraining:   62.0,
			Fortifications: 48.0,
			General:        General{Name: "Brenn of the Ashwood", Competence: 7, Trait: "Cautious", Loyalty: 75.0},
			Deputy:         Deputy{Name: "Alden", Title: "High Elder", Competence: 7, Personality: "Populist Reformer", Loyalty: 75.0},

			Stability:   82.0,
			SlaveUnrest: 6.0,
			Prestige:    42.0,

			Greer: GreerState{
				SoilFertility:   98.0,
				Forests:         112.0,
				MineReserves:    102.0,
				VirginLand:      82.0,
				Capital:         32.0,
				LastProduction:  50.0,
				LastMaintenance: 29.0,
				LastSurplus:     21.0,
				CrisisType:      "none",
			},
			Tech:          TechState{Agronomy: 0, Mechanics: 0, Civic: 0, Philosophy: 0, Focus: "agronomy"},
			Policy:        PolicyState{TaxLevel: "low", LandPolicy: "favor_smallholders", CapitalStance: "expand", TechPatronage: "modest", SlaveryPolicy: "status_quo", CoinPolicy: "sound_coin"},
			RulerLocation: "capital",
			Alive:         true,
			LastWeather:   "Normal",
		},
		"solyma": {
			ID:           "solyma",
			Name:         "The Sun-Temples of Solyma",
			ShortName:    "Solyma",
			Capital:      "Heliopolis-Solyma",
			RegionDesc:   "Ancient Southern River Oasis & Terraced Foothills",
			SocietyDesc:  "The oldest literate civilization in Kalyria: astronomers, physicians, stone-canal engineers, and temple scribes. Widely admired and peaceful, yet centuries of dense irrigation have salinized soils and thinned its forests, leaving a grand capital teetering close to ecological limits.",
			CurrencyName: "Electrum Minas",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  9,
			Friendliness:    8,
			Warlikeness:     3,
			Industriousness: 8,

			Smallholders: 66.0,
			UrbanFree:    48.0,
			Slaves:       26.0,
			EstateShare:  0.32,

			Monetization: 0.50,
			Treasury:     280.0,
			CoinPurity:   0.96,
			GrainStores:  135.0,
			Provinces:    4,

			DoctrineID:     "macedonian",
			StandingTroops: 5000,
			Fleet:          18,
			ArmyTraining:   74.0,
			Fortifications: 70.0,
			General:        General{Name: "Philon the Guardian", Competence: 6, Trait: "Cautious", Loyalty: 75.0},
			Deputy:         Deputy{Name: "Amasis", Title: "High Scribe", Competence: 8, Personality: "Scholarly Patron", Loyalty: 75.0},

			Stability:   78.0,
			SlaveUnrest: 14.0,
			Prestige:    78.0,

			Greer: GreerState{
				SoilFertility:   64.0,
				Forests:         44.0,
				MineReserves:    56.0,
				VirginLand:      18.0,
				Capital:         80.0,
				LastProduction:  79.0,
				LastMaintenance: 78.0,
				LastSurplus:     1.0,
				CrisisType:      "none",
			},
			Tech:          TechState{Agronomy: 1, Mechanics: 1, Civic: 1, Philosophy: 2, Focus: "philosophy"},
			Policy:        PolicyState{TaxLevel: "moderate", LandPolicy: "fallow_restoration", CapitalStance: "maintain", TechPatronage: "generous", SlaveryPolicy: "status_quo", CoinPolicy: "sound_coin"},
			RulerLocation: "capital",
			Alive:         true,
			LastWeather:   "Normal",
		},
	}
}

// CreateInitialRelations builds the initial diplomatic matrix (-100..+100).
func CreateInitialRelations() map[string]map[string]int {
	rel := make(map[string]map[string]int, len(NationOrder))
	for _, a := range NationOrder {
		rel[a] = make(map[string]int, len(NationOrder)-1)
		for _, b := range NationOrder {
			if a != b {
				rel[a][b] = 0
			}
		}
	}
	setPair := func(a, b string, val int) {
		rel[a][b] = val
		rel[b][a] = val
	}

	// Maritime commercial rivals
	setPair("thalassos", "qart_melqart", -25)
	// Ideological rivals (like Athens & Sparta)
	setPair("thalassos", "kratos", -35)
	// Friendly northern trade
	setPair("thalassos", "veldria", 28)
	setPair("thalassos", "orestia", 15)
	setPair("thalassos", "solyma", 22)
	setPair("thalassos", "ardasha", -10)

	// Central power tensions
	setPair("orestia", "veldria", 20)
	setPair("orestia", "kratos", -18)
	setPair("orestia", "ardasha", -22)
	setPair("orestia", "qart_melqart", -12)
	setPair("orestia", "solyma", 18)

	// Spartan isolation / border friction
	setPair("kratos", "solyma", -15)
	setPair("kratos", "qart_melqart", 5)
	setPair("kratos", "ardasha", -10)
	setPair("kratos", "veldria", -8)

	// Imperial East
	setPair("ardasha", "solyma", -15)
	setPair("ardasha", "veldria", -12)
	setPair("ardasha", "qart_melqart", 14)

	// Southern commerce & learning
	setPair("qart_melqart", "solyma", 24)
	setPair("qart_melqart", "veldria", 5)
	setPair("veldria", "solyma", 20)

	return rel
}

// CreateNewWorld creates a fresh WorldState for a new chronicle.
func CreateNewWorld(playerID, chosenDoctrineID string, seed int64, maxYears int) (*WorldState, error) {
	if maxYears <= 0 {
		maxYears = 50
	}
	nations := CreateInitialNations()
	player, ok := nations[playerID]
	if !ok {
		return nil, fmt.Errorf("unknown nation id: %s", playerID)
	}

	if chosenDoctrineID != "" {
		if doc, ok := Doctrines[chosenDoctrineID]; ok {
			player.DoctrineID = chosenDoctrineID
			player.ArmyTraining = RoundTo((player.ArmyTraining+doc.TrainingBase)/2.0, 1)
			if doc.Naval >= 1.3 && player.IsCoastal && player.Fleet < 35 {
				player.Fleet = 35
			} else if doc.ID == "spartan" {
				player.StandingTroops = max(player.StandingTroops, 7000)
			}
		}
	}

	world := &WorldState{
		Year:             1,
		MaxYears:         maxYears,
		RulesVersion:     currentRules,
		PlayerID:         playerID,
		ClimatePhase:     "Temperate",
		ClimateYearsLeft: 4,
		Nations:          nations,
		Relations:        CreateInitialRelations(),
		Wars:             []NationPair{},
		TradePacts: []NationPair{
			MakePair("thalassos", "veldria"),
			MakePair("qart_melqart", "solyma"),
			MakePair("orestia", "thalassos"),
		},
		Alliances:           []NationPair{},
		Tributes:            make(map[string]Tribute),
		Truces:              make(map[string]int),
		UnderminedAlliances: make(map[string]int),
		MilitaryPrisoners:   make(map[string]map[string]int),
		CivilianCaptives:    make(map[string]map[string]float64),
		TurnActionsUsed:     []string{},
		Campaigns:           []*Campaign{},
		Chronicle: []string{
			fmt.Sprintf("Year 1: You ascend to lead %s from %s under the %s tradition.",
				player.Name, player.Capital, Doctrines[player.DoctrineID].Name),
		},
		RNGSeed:         seed,
		NextCampaignNum: 1,
	}

	// Initialize service terms, captive policies, troop cohorts, and sync Greer P / M_p / Surplus
	world.Normalize()
	for _, n := range world.AllNations() {
		prod, maint := CalculateProductionAndMaintenance(n, world, 1.0, 0.0)
		n.Greer.LastProduction = prod
		n.Greer.LastMaintenance = maint
		n.Greer.LastSurplus = RoundTo(prod-maint, 2)
	}
	return world, nil
}
