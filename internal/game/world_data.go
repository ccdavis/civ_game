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
		Organization:          "Citizen Hoplite Levy & Paid Oarsmen",
		Description: "A citizen levy of bronze-clad spearmen backed by swift trireme squadrons and walled harbors. " +
			"Master of the sea lanes and sudden descents upon a hostile coast, " +
			"it fields few horsemen and depends ashore upon husbandmen who must return to their harvests.",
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
		Strengths:         "Mastery at sea, swift coastal raids, stout harbor defenses, and modest peacetime land upkeep.",
		Weaknesses:        "Thin cavalry on open plains; citizen levies chafe when campaigns drag past the harvest.",
	},
	"spartan": {
		ID:                    "spartan",
		Name:                  "Warrior-Caste Phalanx (Spartan)",
		HistoricalInspiration: "Classical Sparta",
		Organization:          "Sworn Brotherhood of Heavy Spearmen",
		Description: "A sworn brotherhood bred from boyhood to war and drilled into an unbroken wall of bronze shields. " +
			"Peerless in close battle and narrow defiles, it is ever straitened for citizen numbers, " +
			"ships, and horse, since its warriors live off the labor of bound helots at home.",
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
		Strengths:         "Unmatched discipline and nerve in the heavy line; formidable in defiles and pitched battle.",
		Weaknesses:        "Scant citizen reserves, weak fleet and siegecraft, few horsemen, and grave peril at home when the army marches afar.",
	},
	"roman": {
		ID:                    "roman",
		Name:                  "Manipular Citizen-Levy & Engineers (Roman)",
		HistoricalInspiration: "Mid-to-Late Roman Republic",
		Organization:          "Citizen Cohorts & Camp Engineers",
		Description: "Supple lines of heavy infantry drawn from freeholding farmers, schooled as thoroughly with pick and spade " +
			"as with javelin and sword. Though lacking the dash of eastern horsemen, these cohorts fortify every camp, " +
			"press sieges methodically, and endure long wars that break flashier hosts.",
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
		Strengths:         "Steady on every ground, masterful in siegeworks and entrenched camps, and sustained by deep citizen reserves.",
		Weaknesses:        "Modest cavalry; its recruiting base withers if great latifundia estates swallow the freeholding peasantry.",
	},
	"carthaginian": {
		ID:                    "carthaginian",
		Name:                  "Mercenary & Naval Combine (Carthaginian)",
		HistoricalInspiration: "Carthage",
		Organization:          "Sacred Citizen Band, Hired Auxiliaries & War Fleet",
		Description: "A rich seafaring armament uniting a great fleet of war-galleys with hired companies from every shore: " +
			"steppe horsemen, island slingers, veteran spearmen, and war beasts. " +
			"So long as silver flows from the counting-houses it strikes hard, but an empty chest turns its own camps mutinous.",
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
		Strengths:         "Supple combined arms and formidable sea power that spare citizen husbandmen from the ranks.",
		Weaknesses:        "Costly in coin; hired companies waver or mutiny when pay falls into arrears or the coinage is debased.",
	},
	"persian": {
		ID:                    "persian",
		Name:                  "Imperial Cavalry & Provincial Levies (Persian)",
		HistoricalInspiration: "Achaemenid Persia",
		Organization:          "Standing Royal Guard, Noble Cavalry & Satrapal Levies",
		Description: "A vast imperial host built around an armored royal guard, clouds of horse-archers, " +
			"noble lancers, and the levies of many provinces. On wide plains it sweeps lesser armies from the field, " +
			"though its baggage trains are heavy to feed and its multitudes crowd awkwardly in narrow mountain passes.",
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
		Strengths:         "Commanding cavalry and archery, deep provincial levies, and ample engineers for a siege.",
		Weaknesses:        "Cramped and vulnerable in mountain passes; demands heavy stores of grain and coin to keep the field.",
	},
	"macedonian": {
		ID:                    "macedonian",
		Name:                  "Pike Phalanx & Companion Cavalry (Macedonian)",
		HistoricalInspiration: "Philip II & Alexander",
		Organization:          "Standing Pike Phalanx & Noble Companion Horse",
		Description: "A standing royal army drilled to fight as hammer and anvil: dense syntagmata of long pikes pin the enemy line " +
			"while heavy companion cavalry drive home the decisive blow. Costly to maintain and slow to school, " +
			"it is unmatched in a set-piece battle on open ground.",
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
		Strengths:         "Deadly concert of pike and heavy horse, seasoned regular ranks, and formidable siege engines.",
		Weaknesses:        "Heavy standing outlay in silver, long years required to train, and only a modest war fleet.",
	},
	"frontier": {
		ID:                    "frontier",
		Name:                  "Frontier Militia & Forest Skirmishers",
		HistoricalInspiration: "Thracian / Samnite / Highland Confederacies",
		Organization:          "Clan Warbands, Woodsmen & Highland Skirmishers",
		Description: "Hardy clan warbands, bowmen, and javelineers who know every timbered ridge, hollow road, and river ford. " +
			"Light upon the treasury and ruinous to invaders in broken country, " +
			"they lack the weight of armor to stand before a heavy phalanx on level ground.",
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
		Strengths:         "Lightest upkeep of all traditions, deadly in hills, woods, and passes, and sparing of the harvest.",
		Weaknesses:        "Ill-suited to pitched battle on open plains or the slow reduction of walled cities.",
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
Bounded on the west by the wide Myrtoan Ocean lies the continent of KALYRIA, a land of
alluvial river valleys, terraced limestone highlands, cedar-clad northern ridges, arid
southern oases, and island-strewn inner seas.

Its peoples stand in the full tide of a classical age. Iron shares break the valley loam,
bronze-clad spearmen and trireme fleets contest the straits, and stamped silver passes
from hand to hand in the harbor markets while upland villages still reckon their dues in
barley and oil. Across the older plains, senator and grandee buy up indebted crofts to
work wide estates with captives taken in war.

Seven powers contend for primacy around the Gulf of Saron, yet every throne answers to an
older reckoning than rival spears. Roads, canals, granaries, fleets, and magistracies must
all be kept in repair out of the yearly yield of soil, forest, and mine. When a state's
works outgrow the land that feeds them, its splendors become its burden, and the long
descent into ruin begins.
`

// CreateInitialNations builds the seven distinct civilizations of Kalyria.
// Uses Go 1.27 promoted field selectors in struct literals for NationIdentity, NationTraits, and Officer.
func CreateInitialNations() map[string]*Nation {
	nations := initialNations()
	for id, n := range nations {
		n.Guile = defaultGuile[id]
		if !ValidWorksFocus(n.Policy.WorksFocus) {
			n.Policy.WorksFocus = "balanced"
		}
		n.Greer.SyncWorks(id)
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
			SocietyDesc:  "A seafaring merchant league of shipwrights, potters, and silver-changers. Though rich in coin and civic pride, its stony headlands cannot feed its crowded ports; Thalassos lives by its oars, its trade pacts, and grain brought over the water.",
			CurrencyName: "Silver Staters",
			IsCoastal:    true,
			IsIsland:     true,

			Attractiveness:  9,
			Friendliness:    6,
			Warlikeness:     5,
			Industriousness: 9,

			Smallholders: 520.0,
			UrbanFree:    620.0,
			Slaves:       340.0,
			EstateShare:  0.25,

			Monetization: 0.68,
			Treasury:     340.0,
			CoinPurity:   0.98,
			GrainStores:  95.0,
			Provinces:    4,

			DoctrineID:     "athenian",
			StandingTroops: 4500,
			FastCavalry:    200,
			Chariots:       0,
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
			SocietyDesc:  "A vigorous civic republic raised upon freeholding country towns along the Halyx. Its legions draw their strength from those small farms, even as senatorial grandees buy up debt-burdened plots to work broad estates with captives of war.",
			CurrencyName: "Silver Drachms",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  8,
			Friendliness:    6,
			Warlikeness:     7,
			Industriousness: 8,

			Smallholders: 980.0,
			UrbanFree:    400.0,
			Slaves:       380.0,
			EstateShare:  0.35,

			Monetization: 0.45,
			Treasury:     240.0,
			CoinPurity:   0.95,
			GrainStores:  145.0,
			Provinces:    5,

			DoctrineID:     "roman",
			StandingTroops: 6500,
			FastCavalry:    500,
			Chariots:       0,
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
			SocietyDesc:  "A stern warrior oligarchy set over a subjected multitude of bound helots. Silver and foreign trade are spurned by law for iron spits and the discipline of the barracks; feared on every field of battle, Kratos rules in unceasing dread of a rising among its bondmen.",
			CurrencyName: "Iron Obeloi",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  3,
			Friendliness:    2,
			Warlikeness:     9,
			Industriousness: 5,

			Smallholders: 320.0,
			UrbanFree:    140.0,
			Slaves:       780.0,
			EstateShare:  0.62,

			Monetization: 0.16,
			Treasury:     120.0,
			CoinPurity:   0.90,
			GrainStores:  135.0,
			Provinces:    4,

			DoctrineID:     "spartan",
			StandingTroops: 8200,
			FastCavalry:    150,
			Chariots:       0,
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
			SocietyDesc:  "A splendid eastern monarchy of royal post-roads, watered gardens, horse-breeding plains, and full tribute-chests. Its might and magnificence awe its neighbors, though the yearly upkeep of so many palaces, canals, and garrisons already strains even its wide domains.",
			CurrencyName: "Gold Dariks",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  8,
			Friendliness:    5,
			Warlikeness:     7,
			Industriousness: 7,

			Smallholders: 1080.0,
			UrbanFree:    580.0,
			Slaves:       640.0,
			EstateShare:  0.48,

			Monetization: 0.52,
			Treasury:     430.0,
			CoinPurity:   0.97,
			GrainStores:  185.0,
			Provinces:    6,

			DoctrineID:     "persian",
			StandingTroops: 10500,
			FastCavalry:    1400,
			Chariots:       24,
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
			SocietyDesc:  "A mercantile commonwealth of master mariners, silver-factors, and coastal planters. Foreign wares and hired soldiers throng its double harbors, while great slave-worked plantations ship oil and wheat abroad at a steady cost to the thin soils of the cape.",
			CurrencyName: "Silver Shekels",
			IsCoastal:    true,
			IsIsland:     true,

			Attractiveness:  8,
			Friendliness:    6,
			Warlikeness:     6,
			Industriousness: 9,

			Smallholders: 440.0,
			UrbanFree:    560.0,
			Slaves:       580.0,
			EstateShare:  0.58,

			Monetization: 0.72,
			Treasury:     410.0,
			CoinPurity:   0.96,
			GrainStores:  120.0,
			Provinces:    4,

			DoctrineID:     "carthaginian",
			StandingTroops: 7000,
			FastCavalry:    900,
			Chariots:       0,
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
			SocietyDesc:  "A loose confederacy of freeholding clans, timber-rafters, and hill-miners in the north. Stamped coin is scarce beyond its market fords and great stone monuments are few, leaving Veldria rich in unbroken soil, tall timber, and room to grow unburdened by costly public works.",
			CurrencyName: "Copper Talons",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  6,
			Friendliness:    8,
			Warlikeness:     4,
			Industriousness: 7,

			Smallholders: 940.0,
			UrbanFree:    200.0,
			Slaves:       100.0,
			EstateShare:  0.12,

			Monetization: 0.22,
			Treasury:     130.0,
			CoinPurity:   0.94,
			GrainStores:  130.0,
			Provinces:    4,

			DoctrineID:     "frontier",
			StandingTroops: 4200,
			FastCavalry:    450,
			Chariots:       14,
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
			SocietyDesc:  "The oldest seat of letters in Kalyria, governed from ancient temple-precincts by astronomers, physicians, canal-wardens, and scribes. Honored everywhere for learning and peace, it nonetheless tills fields grown salt from ages of irrigation and felled hillsides that leave scant margin for misfortune.",
			CurrencyName: "Electrum Minas",
			IsCoastal:    true,
			IsIsland:     false,

			Attractiveness:  9,
			Friendliness:    8,
			Warlikeness:     3,
			Industriousness: 8,

			Smallholders: 660.0,
			UrbanFree:    480.0,
			Slaves:       260.0,
			EstateShare:  0.32,

			Monetization: 0.50,
			Treasury:     280.0,
			CoinPurity:   0.96,
			GrainStores:  135.0,
			Provinces:    4,

			DoctrineID:     "macedonian",
			StandingTroops: 5000,
			FastCavalry:    400,
			Chariots:       28,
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
			fmt.Sprintf("Year 1: You ascend to the rule of %s at %s, marshaling its forces in the %s tradition.",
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
