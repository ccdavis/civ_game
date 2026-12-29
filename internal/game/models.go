package game

import (
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"
	"unicode"
)

// NationOrder defines the canonical display and simulation order of Kalyria's seven realms.
var NationOrder = []string{
	"thalassos",
	"orestia",
	"kratos",
	"ardasha",
	"qart_melqart",
	"veldria",
	"solyma",
}

// MilitaryDoctrine describes a classical military organization and combat profile.
type MilitaryDoctrine struct {
	ID                    string             `json:"id"`
	Name                  string             `json:"name"`
	HistoricalInspiration string             `json:"historical_inspiration"`
	Organization          string             `json:"organization"`
	Description           string             `json:"description"`
	HeavyInfantry         float64            `json:"heavy_infantry"`
	LightInfantry         float64            `json:"light_infantry"`
	Cavalry               float64            `json:"cavalry"`
	Naval                 float64            `json:"naval"`
	Siege                 float64            `json:"siege"`
	StandingRatio         float64            `json:"standing_ratio"`
	MercenaryReliance     float64            `json:"mercenary_reliance"`
	UpkeepCoinPerK        float64            `json:"upkeep_coin_per_k"`
	UpkeepGrainPerK       float64            `json:"upkeep_grain_per_k"`
	TrainingBase          float64            `json:"training_base"`
	TerrainBonuses        map[string]float64 `json:"terrain_bonuses"`
	ReformYears           int                `json:"reform_years"`
	ReformCostCoin        float64            `json:"reform_cost_coin"`
	Strengths             string             `json:"strengths"`
	Weaknesses            string             `json:"weaknesses"`
}

// Officer holds common attributes embedded by General and Deputy.
// Go 1.27 promoted field selectors allow initializing these directly in General/Deputy struct literals.
type Officer struct {
	Name        string  `json:"name"`
	Competence  int     `json:"competence"` // 1..10
	Loyalty     float64 `json:"loyalty"`
	YearsInPost int     `json:"years_in_post,omitempty"`
}

// General commands a realm's armies in the field.
type General struct {
	Officer
	Trait       string `json:"trait"` // Aggressive, Cautious, Tactician, Siegecraft, Inspirational, Reckless
	BattlesWon  int    `json:"battles_won"`
	BattlesLost int    `json:"battles_lost"`
}

// Deputy governs the capital when the ruler is away on campaign.
type Deputy struct {
	Officer
	Title       string `json:"title"`
	Personality string `json:"personality"` // Cautious Steward, Ambitious Oligarch, Populist Reformer, Warhawk, Scholarly Patron, Corrupt Favorite
}

// Titled is the deputy's title and name together, without repeating a title the name already
// carries: "Chief Ephor" and "Ephor Theron" make "Chief Ephor Theron".
func (d Deputy) Titled() string {
	last := d.Title[strings.LastIndex(d.Title, " ")+1:]
	if last != "" {
		return strings.TrimSpace(d.Title + " " + strings.TrimPrefix(d.Name, last+" "))
	}
	return strings.TrimSpace(d.Title + " " + d.Name)
}

// TechState tracks slow classical technological progress across four domains.
type TechState struct {
	Agronomy           int     `json:"agronomy"`
	AgronomyProgress   float64 `json:"agronomy_progress"`
	Mechanics          int     `json:"mechanics"`
	MechanicsProgress  float64 `json:"mechanics_progress"`
	Civic              int     `json:"civic"`
	CivicProgress      float64 `json:"civic_progress"`
	Philosophy         int     `json:"philosophy"`
	PhilosophyProgress float64 `json:"philosophy_progress"`
	Focus              string  `json:"focus"` // agronomy, mechanics, civic, philosophy, none
}

// TotalLevel returns the sum of all four technology levels.
func (t TechState) TotalLevel() int {
	return t.Agronomy + t.Mechanics + t.Civic + t.Philosophy
}

// GreerState tracks Greer's catabolic collapse variables: Resources, Capital, Maintenance, Waste.
type GreerState struct {
	SoilFertility float64 `json:"soil_fertility"` // 10..120
	Forests       float64 `json:"forests"`        // 10..120
	MineReserves  float64 `json:"mine_reserves"`  // 0..120
	VirginLand    float64 `json:"virgin_land"`    // 0..100

	Capital   float64 `json:"capital"`                // 12..160
	Roads     float64 `json:"roads,omitempty"`        // Paved Roads, Stone Bridges & Post-Stations
	Canals    float64 `json:"canals,omitempty"`       // Irrigation Canals, Sluices & Flood-Dikes
	Aqueducts float64 `json:"aqueducts,omitempty"`    // Aqueducts, Cisterns & Urban Sewers
	Harbors   float64 `json:"harbors,omitempty"`      // Harbors, Public Granaries & Market Halls
	Waste     float64 `json:"waste"`                  // Cumulative abandoned/decayed capital
	Peak      float64 `json:"peak_capital,omitempty"` // the most Capital has ever been

	LastCapital     float64 `json:"last_capital,omitempty"` // Capital as last year began
	LastProduction  float64 `json:"last_production"`
	LastMaintenance float64 `json:"last_maintenance"`
	LastSurplus     float64 `json:"last_surplus"`
	CrisisType      string  `json:"crisis_type"`    // none, maintenance, depletion
	CollapseStage   int     `json:"collapse_stage"` // 0..5
	CrisisStreak    int     `json:"crisis_streak"`
}

// ValidWorksFocus reports whether v is one of the valid public works focus values.
func ValidWorksFocus(v string) bool {
	return v == "balanced" || v == "roads" || v == "canals" || v == "aqueducts" || v == "harbors"
}

func initialWorksWeights(nationID string) (roads, canals, aqueducts, harbors float64) {
	switch nationID {
	case "thalassos":
		return 0.22, 0.15, 0.26, 0.37
	case "orestia":
		return 0.34, 0.20, 0.25, 0.21
	case "kratos":
		return 0.43, 0.25, 0.11, 0.21
	case "ardasha":
		return 0.325, 0.30, 0.20, 0.175
	case "qart_melqart":
		return 0.18, 0.18, 0.24, 0.40
	case "veldria":
		return 0.35, 0.30, 0.05, 0.30
	case "solyma":
		return 0.15, 0.38, 0.265, 0.205
	default:
		return 0.25, 0.25, 0.25, 0.25
	}
}

func (g *GreerState) workPtr(kind string) *float64 {
	switch kind {
	case "roads":
		return &g.Roads
	case "canals":
		return &g.Canals
	case "aqueducts":
		return &g.Aqueducts
	case "harbors":
		return &g.Harbors
	default:
		return nil
	}
}

func (g *GreerState) reconcileWorksRemainder(target float64) {
	sum := g.Roads + g.Canals + g.Aqueducts + g.Harbors
	diff := RoundTo(target-sum, 2)
	if diff == 0 {
		return
	}
	ptrs := []*float64{&g.Roads, &g.Canals, &g.Aqueducts, &g.Harbors}
	best := ptrs[0]
	for _, p := range ptrs[1:] {
		if *p > *best {
			best = p
		}
	}
	*best = RoundTo(math.Max(0.0, *best+diff), 2)
}

// SyncWorks keeps the four public works networks synchronized with Capital
// so that Capital == 12.0 + Roads + Canals + Aqueducts + Harbors.
func (g *GreerState) SyncWorks(nationID string) {
	g.Capital = Clamp(g.Capital, 12.0, 160.0)
	if g.Roads < 0 {
		g.Roads = 0
	}
	if g.Canals < 0 {
		g.Canals = 0
	}
	if g.Aqueducts < 0 {
		g.Aqueducts = 0
	}
	if g.Harbors < 0 {
		g.Harbors = 0
	}
	target := math.Max(0.0, g.Capital-12.0)
	if target <= 0.001 {
		g.Roads, g.Canals, g.Aqueducts, g.Harbors = 0, 0, 0, 0
		g.Capital = 12.0
		return
	}
	sum := g.Roads + g.Canals + g.Aqueducts + g.Harbors
	if sum <= 0.001 {
		wR, wC, wA, wH := initialWorksWeights(nationID)
		g.Roads = RoundTo(target*wR, 2)
		g.Canals = RoundTo(target*wC, 2)
		g.Aqueducts = RoundTo(target*wA, 2)
		g.Harbors = RoundTo(target*wH, 2)
		g.reconcileWorksRemainder(RoundTo(target, 2))
		g.Capital = Clamp(RoundTo(12.0+g.Roads+g.Canals+g.Aqueducts+g.Harbors, 2), 12.0, 160.0)
		return
	}
	if math.Abs(sum-target) > 0.01 {
		scale := target / sum
		g.Roads = RoundTo(g.Roads*scale, 2)
		g.Canals = RoundTo(g.Canals*scale, 2)
		g.Aqueducts = RoundTo(g.Aqueducts*scale, 2)
		g.Harbors = RoundTo(g.Harbors*scale, 2)
		g.reconcileWorksRemainder(RoundTo(target, 2))
		g.Capital = Clamp(RoundTo(12.0+g.Roads+g.Canals+g.Aqueducts+g.Harbors, 2), 12.0, 160.0)
	}
}

// AdjustWork adds delta to one public works network, clamping the work >= 0 and total Capital <= 160.0.
func (g *GreerState) AdjustWork(kind string, delta float64) float64 {
	ptr := g.workPtr(kind)
	if ptr == nil || delta == 0 {
		return 0
	}
	before := *ptr
	if delta > 0 {
		room := math.Max(0.0, 160.0-(12.0+g.Roads+g.Canals+g.Aqueducts+g.Harbors))
		delta = math.Min(delta, room)
	}
	*ptr = RoundTo(math.Max(0.0, before+delta), 2)
	g.Capital = Clamp(RoundTo(12.0+g.Roads+g.Canals+g.Aqueducts+g.Harbors, 2), 12.0, 160.0)
	g.Peak = math.Max(g.Peak, g.Capital)
	return RoundTo(*ptr-before, 2)
}

// PolicyState tracks a realm's domestic policy levers.
type PolicyState struct {
	TaxLevel      string `json:"tax_level"`                // low, moderate, heavy, punitive
	LandPolicy    string `json:"land_policy"`              // favor_smallholders, balanced, favor_estates, fallow_restoration, urban_crafts
	CapitalStance string `json:"capital_stance"`           // expand, maintain, retrench
	WorksFocus    string `json:"works_focus,omitempty"`    // balanced, roads, canals, aqueducts, harbors
	TechPatronage string `json:"tech_patronage"`           // none, modest, generous
	SlaveryPolicy string `json:"slavery_policy"`           // expand_slavery, status_quo, restrict_manumit
	CoinPolicy    string `json:"coin_policy"`              // sound_coin, mild_debase, heavy_debase
	CaptivePolicy string `json:"captive_policy,omitempty"` // enslave, hold_prisoners
}

// TroopCohort tracks a batch of soldiers by enlistment term and years served.
type TroopCohort struct {
	Count       int    `json:"count"`
	Term        string `json:"term"`         // "short_term" (4 yrs) or "career" (25 yrs)
	YearsServed int    `json:"years_served"` // 0..3 for short_term, 0..24 for career
}

// CaptiveCohort tracks war captives held either as prisoners (paying upkeep) or as foreign slaves.
type CaptiveCohort struct {
	OriginID            string  `json:"origin_id"`
	Kind                string  `json:"kind"`                            // "military", "civilian", or "priest"
	Status              string  `json:"status"`                          // "prisoner" or "slave"
	Count               int     `json:"count,omitempty"`                 // headcount for military & priest captives
	AmountK             float64 `json:"amount_k,omitempty"`              // thousands for civilian captives
	YearsHeld           int     `json:"years_held"`                      // years in current status (2+ prisoner release, 3+ slave manumission)
	ForeignRestiveYears int     `json:"foreign_restive_years,omitempty"` // remaining years of heightened foreign-slave restiveness
}

// Campaign represents an active military expedition.
type Campaign struct {
	ID                string  `json:"id"`
	AttackerID        string  `json:"attacker_id"`
	DefenderID        string  `json:"defender_id"`
	Objective         string  `json:"objective"` // raid, conquer_border, besiege_capital, naval_raid
	TroopsCommitted   int     `json:"troops_committed"`
	CavalryCommitted  int     `json:"cavalry_committed,omitempty"`
	ChariotsCommitted int     `json:"chariots_committed,omitempty"`
	FleetCommitted    int     `json:"fleet_committed"`
	DistanceYears     int     `json:"distance_years"` // 1 = fought within the year, 2 = a year's march each way
	Terrain           string  `json:"terrain"`        // plain, hills, pass, river, coastal, siege
	GeneralName       string  `json:"general_name"`
	RulerPresent      bool    `json:"ruler_present"`
	TurnsActive       int     `json:"turns_active"`
	Progress          float64 `json:"progress"`
	SupplyLevel       float64 `json:"supply_level"`
	SupplyMode        string  `json:"supply_mode,omitempty"` // "depot" (home supply trains/ships) or "forage" (living off enemy land)
	Frontier          bool    `json:"frontier,omitempty"`    // bound for a province next door, by land (see FrontierRoute)
	// MarchYearsLeft is how many more years the army must march before it reaches its target and
	// can fight; YearsAway is how many year-ends it has spent away from home (see marches.go).
	MarchYearsLeft int `json:"march_years_left,omitempty"`
	YearsAway      int `json:"years_away,omitempty"`
	sentHome       bool
	SurpriseAttack bool `json:"surprise_attack"`
	// DeadOfSickness counts all the campaign has lost to disease; SickThisYear only an epidemic in
	// this year's camp (see sickness.go).
	DeadOfSickness int      `json:"dead_of_sickness,omitempty"`
	SickThisYear   int      `json:"sick_this_year,omitempty"`
	unfit          int      // sick but recovering: they miss the first round of this year's battle
	TransitPath    []string `json:"transit_path,omitempty"`
}

// NationIdentity holds static descriptive identity fields embedded in Nation.
type NationIdentity struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ShortName    string `json:"short_name"`
	Capital      string `json:"capital"`
	RegionDesc   string `json:"region_desc"`
	SocietyDesc  string `json:"society_desc"`
	CurrencyName string `json:"currency_name"`
	IsCoastal    bool   `json:"is_coastal"`
	IsIsland     bool   `json:"is_island"`
}

// NationTraits holds diplomatic & temperamental character traits (1..10) embedded in Nation.
type NationTraits struct {
	Attractiveness  int `json:"attractiveness"`
	Friendliness    int `json:"friendliness"`
	Warlikeness     int `json:"warlikeness"`
	Industriousness int `json:"industriousness"`
	// Guile is how readily the realm plots: secret preparation before a war, agents in wartime,
	// meddling in peace (see envoys.go). Shown to the player as "Cunning".
	Guile int `json:"guile,omitempty"`
}

// Nation represents one of the seven civilizations of Kalyria.
type Nation struct {
	NationIdentity
	NationTraits

	// RepairFund is upkeep the treasury has paid for this year (see PayForRepairs).
	RepairFund float64 `json:"repair_fund,omitempty"`

	// Population in thousands
	Smallholders float64 `json:"smallholders"`
	UrbanFree    float64 `json:"urban_free"`
	Slaves       float64 `json:"slaves"`
	EstateShare  float64 `json:"estate_share"` // 0.05..0.75

	// Economy
	Monetization      float64 `json:"monetization"` // 0.10..0.85
	Treasury          float64 `json:"treasury"`
	CoinPurity        float64 `json:"coin_purity"` // 0.40..1.00
	GrainStores       float64 `json:"grain_stores"`
	Granaries         int     `json:"granaries,omitempty"`            // dedicated public granary complexes beyond general civic works
	GrainSoldThisYear float64 `json:"grain_sold_this_year,omitempty"` // excess grain sold on the open market this year (depresses prices)
	Provinces         int     `json:"provinces"`

	// Military
	DoctrineID              string        `json:"doctrine_id"`
	ServiceTerm             string        `json:"service_term,omitempty"` // "short_term" (4 yr) or "career" (25 yr)
	StandingTroops          int           `json:"standing_troops"`
	TroopCohorts            []TroopCohort `json:"troop_cohorts,omitempty"`
	ShortTermRaisedThisYear int           `json:"short_term_raised_this_year,omitempty"`
	LastShortTermMustered   int           `json:"last_short_term_mustered,omitempty"`
	LastCareerRetired       int           `json:"last_career_retired,omitempty"`
	MilitiaTroops           int           `json:"militia_troops,omitempty"`
	MilitiaInitialThisYear  int           `json:"militia_initial_this_year,omitempty"`
	MilitiaRaisedThisYear   bool          `json:"militia_raised_this_year,omitempty"`
	FastCavalry             int           `json:"fast_cavalry,omitempty"`
	Chariots                int           `json:"chariots,omitempty"`
	Fleet                   int           `json:"fleet"`
	ArmyTraining            float64       `json:"army_training"` // 20..100
	// FailedAttacks counts, per foe, attacks in a row that this realm has lost against it (see lessons.go).
	FailedAttacks map[string]int `json:"failed_attacks,omitempty"`
	// PeaceRefusedUntil records, per foe, the year before which this realm will not ask that foe for peace again.
	PeaceRefusedUntil map[string]int `json:"peace_refused_until,omitempty"`
	// Design is a settled intention to attack a neighbour once prepared; EnvoyMemory records, per
	// kind of proposal, the year before which this realm will not put it to the player again.
	Design          *WarDesign     `json:"design,omitempty"`
	EnvoyMemory     map[string]int `json:"envoy_memory,omitempty"`
	Fortifications  float64        `json:"fortifications"` // 10..100
	General         General        `json:"general"`
	Deputy          Deputy         `json:"deputy"`
	ReformTargetID  *string        `json:"reform_target_id"`
	ReformYearsLeft int            `json:"reform_years_left"`

	// Social & political
	Stability          float64         `json:"stability"`
	SlaveUnrest        float64         `json:"slave_unrest"`
	AssimilationUnrest float64         `json:"assimilation_unrest,omitempty"`
	Prestige           float64         `json:"prestige"`
	Captives           []CaptiveCohort `json:"captives,omitempty"`

	// Sub-states
	Greer    GreerState  `json:"greer"`
	Tech     TechState   `json:"tech"`
	Policy   PolicyState `json:"policy"`
	Religion TempleState `json:"religion"`

	// Ruler whereabouts: "capital", "returning", or campaign.ID
	RulerLocation string `json:"ruler_location"`
	Alive         bool   `json:"alive"`
	// ConqueredBy names the realm that took this realm's last province, if it fell by conquest.
	ConqueredBy string `json:"conquered_by,omitempty"`

	// Last year summary deltas
	LastCoinNet           float64 `json:"last_coin_net"`
	LastGrainNet          float64 `json:"last_grain_net"`
	LastBirthsK           float64 `json:"last_births_k,omitempty"`
	LastDeathsK           float64 `json:"last_deaths_k,omitempty"`
	BattleDeathsThisYearK float64 `json:"battle_deaths_this_year_k,omitempty"`
	LastWeather           string  `json:"last_weather"`
	PlagueCooldown        int     `json:"plague_cooldown"`
}

func (n *Nation) TotalPopulation() float64 {
	return n.Smallholders + n.UrbanFree + n.Slaves
}

func (n *Nation) FreePopulation() float64 {
	return n.Smallholders + n.UrbanFree
}

func (n *Nation) SlaveRatio() float64 {
	total := n.TotalPopulation()
	if total <= 0 {
		return 0.0
	}
	return n.Slaves / total
}

const (
	MaxDedicatedGranaries    = 12
	GranaryStoragePerComplex = 60.0
	GranaryBuildCoin         = 40.0
	GranaryBuildTimber       = 1.5
	GranaryUpkeepCoin        = 1.5
	GranaryUpkeepGreer       = 0.5
)

func (n *Nation) GranaryCapacity() float64 {
	g := n.Greer
	g.SyncWorks(n.ID)
	return math.Max(40.0, g.Capital*1.6+g.Harbors*5.2+float64(n.Tech.Civic)*25.0+float64(n.Provinces)*18.0+float64(max(0, n.Granaries))*GranaryStoragePerComplex)
}

func (n *Nation) MaxLevyPool(doc MilitaryDoctrine) int {
	citizenBase := n.Smallholders*12.0 + n.UrbanFree*7.5
	mercBonus := doc.MercenaryReliance * (n.Treasury * 14.0)
	switch doc.ID {
	case "spartan":
		citizenBase *= 0.65
	case "persian":
		citizenBase *= 1.30
	case "roman":
		citizenBase *= 1.15
	}
	return int(math.Max(1500.0, citizenBase+mercBonus))
}

// FormatPopK formats a population count stored in thousands (e.g. 1760 -> "1.76M", 420 -> "420k", 4.5 -> "4.5k").
func FormatPopK(k float64) string {
	if k >= 999.5 {
		return fmt.Sprintf("%.2fM", k/1000.0)
	}
	if k >= 10.0 {
		return fmt.Sprintf("%.0fk", k)
	}
	return fmt.Sprintf("%.1fk", k)
}

const (
	ShortTermServiceYears = 4
	CareerServiceYears    = 25
	MinPrisonerFreeYears  = 2
	MinSlaveManumitYears  = 3
	ForeignSlaveRestYears = 4
	MaxMilitiaPopFraction = 0.04 // Upper bound: ~4% of threatened local free populace (~15-20% of fit adult free men)
)

// MilitiaCapability describes a nation's emergency home-defense militia potential for an invasion objective.
type MilitiaCapability struct {
	MaxPopFraction float64 // fraction of threatened free population (strictly <= 0.40)
	ScopePopK      float64 // threatened free population in thousands
	MaxTroops      int     // maximum militia headcount that can be raised right now
	Training       float64 // substantially lower than regular army
	Effectiveness  float64 // combat power multiplier relative to regular soldiers
	Objective      string  // "conquer_border" or "besiege_capital"
	Summary        string
}

// EstimateMilitiaCapability calculates how large and effective an emergency home-defense militia
// this nation can raise against a province conquest ("conquer_border") or capital attack ("besiege_capital").
func (n *Nation) EstimateMilitiaCapability(objective string) MilitiaCapability {
	// 1. Doctrine baseline (Frontier is by far the best at raising & fighting with militias)
	var docCap, docTrain, docEff float64
	switch n.DoctrineID {
	case "frontier":
		docCap, docTrain, docEff = 0.032, 44.0, 0.78
	case "roman":
		docCap, docTrain, docEff = 0.020, 36.0, 0.62
	case "athenian":
		docCap, docTrain, docEff = 0.018, 33.0, 0.58
	case "persian":
		docCap, docTrain, docEff = 0.014, 26.0, 0.50
	case "macedonian":
		docCap, docTrain, docEff = 0.014, 28.0, 0.52
	case "carthaginian":
		docCap, docTrain, docEff = 0.012, 25.0, 0.48
	case "spartan":
		docCap, docTrain, docEff = 0.012, 34.0, 0.55
	default:
		docCap, docTrain, docEff = 0.015, 28.0, 0.52
	}

	// 2. Country cultural / societal modifier
	var cCap, cTrain, cEff float64
	switch n.ID {
	case "veldria":
		cCap, cTrain, cEff = 0.008, 4.0, 0.06
	case "orestia":
		cCap, cTrain, cEff = 0.002, 2.0, 0.03
	case "thalassos":
		cCap, cTrain, cEff = 0.001, 0.0, 0.02
	case "solyma":
		cCap, cTrain, cEff = 0.001, 0.0, 0.00
	case "ardasha":
		cCap, cTrain, cEff = -0.001, -2.0, -0.02
	case "qart_melqart":
		cCap, cTrain, cEff = -0.002, -2.0, -0.03
	case "kratos":
		cCap, cTrain, cEff = -0.002, 2.0, 0.00
	}

	// Social cohesion adjustments (severe instability or extreme latifundia hurts turnout)
	socPen := 0.0
	if n.Stability < 45.0 {
		socPen += (45.0 - n.Stability) * 0.00015
	}
	if n.EstateShare > 0.55 {
		socPen += (n.EstateShare - 0.55) * 0.015
	}

	maxFrac := Clamp(docCap+cCap-socPen, 0.006, MaxMilitiaPopFraction)
	train := Clamp(docTrain+cTrain, 18.0, 50.0)
	eff := Clamp(docEff+cEff, 0.40, 0.86)

	// 3. Threatened free population scope
	freePopK := n.FreePopulation()
	provs := float64(max(1, n.Provinces))
	scopePopK := freePopK / provs
	if objective == "besiege_capital" {
		scopePopK = math.Min(freePopK, freePopK*math.Min(1.0, 1.5/provs))
	}

	maxFromScope := int(math.Floor(scopePopK * 1000.0 * maxFrac))
	// Enforce absolute 4% ceiling of total free population AND preserve minimum civil society (100k free pop)
	absPopCap := int(math.Floor(freePopK * 1000.0 * MaxMilitiaPopFraction))
	civilFloorCap := max(0, int(math.Floor((freePopK-100.0)*1000.0)))
	maxTroops := min(maxFromScope, min(absPopCap, civilFloorCap))
	if maxTroops < 0 {
		maxTroops = 0
	}

	summary := fmt.Sprintf(
		"Up to %s militia (%.1f%% of %s local free folk | Training %.0f, Effectiveness %.0f%%)",
		FormatComma(maxTroops), maxFrac*100, FormatPopK(scopePopK), train, eff*100,
	)
	return MilitiaCapability{
		MaxPopFraction: RoundTo(maxFrac, 3),
		ScopePopK:      RoundTo(scopePopK, 2),
		MaxTroops:      maxTroops,
		Training:       RoundTo(train, 1),
		Effectiveness:  RoundTo(eff, 2),
		Objective:      objective,
		Summary:        summary,
	}
}

// DefaultServiceTerm returns a doctrine's historical default service model ("short_term" or "career").
func DefaultServiceTerm(doctrineID string) string {
	switch doctrineID {
	case "spartan", "macedonian", "carthaginian":
		return "career"
	default:
		return "short_term"
	}
}

// DefaultCaptivePolicy returns the default captive disposition ("enslave" or "hold_prisoners").
func DefaultCaptivePolicy(nationID, slaveryPolicy string) string {
	if slaveryPolicy == "restrict_manumit" || nationID == "veldria" {
		return "hold_prisoners"
	}
	return "enslave"
}

// InitTroopCohorts distributes StandingTroops into realistic service-year cohorts if uninitialized.
func (n *Nation) InitTroopCohorts() {
	if n.ServiceTerm != "short_term" && n.ServiceTerm != "career" {
		n.ServiceTerm = DefaultServiceTerm(n.DoctrineID)
	}
	if n.StandingTroops <= 0 {
		n.TroopCohorts = nil
		return
	}
	if len(n.TroopCohorts) > 0 {
		n.ReconcileTroopCohorts()
		return
	}
	if n.ServiceTerm == "short_term" {
		weights := []float64{0.30, 0.27, 0.23, 0.20}
		rem := n.StandingTroops
		for yr, wt := range weights {
			cnt := int(math.Round(float64(n.StandingTroops) * wt))
			if yr == len(weights)-1 || cnt > rem {
				cnt = rem
			}
			if cnt > 0 {
				n.TroopCohorts = append(n.TroopCohorts, TroopCohort{Count: cnt, Term: "short_term", YearsServed: yr})
				rem -= cnt
			}
		}
		return
	}
	// Career (25-year) exponential decay distribution reflecting ancient mortality & war attrition
	weights := make([]float64, CareerServiceYears)
	sumW := 0.0
	for yr := range CareerServiceYears {
		w := math.Pow(0.90, float64(yr))
		weights[yr] = w
		sumW += w
	}
	rem := n.StandingTroops
	for yr, w := range weights {
		cnt := int(math.Round(float64(n.StandingTroops) * (w / sumW)))
		if yr == len(weights)-1 || cnt > rem {
			cnt = rem
		}
		if cnt > 0 {
			n.TroopCohorts = append(n.TroopCohorts, TroopCohort{Count: cnt, Term: "career", YearsServed: yr})
			rem -= cnt
		}
	}
}

// ReconcileTroopCohorts ensures sum(TroopCohorts) == StandingTroops and strips empty cohorts.
func (n *Nation) ReconcileTroopCohorts() {
	if n.ServiceTerm != "short_term" && n.ServiceTerm != "career" {
		n.ServiceTerm = DefaultServiceTerm(n.DoctrineID)
	}
	if n.StandingTroops <= 0 {
		n.StandingTroops = 0
		n.TroopCohorts = nil
		return
	}
	// Merge duplicate (term, yearsServed) cohorts and strip <= 0
	type key struct {
		term string
		yrs  int
	}
	merged := make(map[key]int, len(n.TroopCohorts))
	order := make([]key, 0, len(n.TroopCohorts))
	total := 0
	for _, c := range n.TroopCohorts {
		if c.Count <= 0 {
			continue
		}
		term := c.Term
		if term != "short_term" && term != "career" {
			term = n.ServiceTerm
		}
		k := key{term: term, yrs: max(0, c.YearsServed)}
		if _, exists := merged[k]; !exists {
			order = append(order, k)
		}
		merged[k] += c.Count
		total += c.Count
	}
	n.TroopCohorts = n.TroopCohorts[:0]
	for _, k := range order {
		n.TroopCohorts = append(n.TroopCohorts, TroopCohort{Count: merged[k], Term: k.term, YearsServed: k.yrs})
	}
	if total == 0 {
		n.InitTroopCohorts()
		return
	}
	if total < n.StandingTroops {
		n.AddTroopsToCohorts(n.StandingTroops-total, n.ServiceTerm, 0)
	} else if total > n.StandingTroops {
		n.RemoveTroopsProportionally(total - n.StandingTroops)
	}
}

// AddTroopsToCohorts adds soldiers to the matching (term, yearsServed) cohort.
func (n *Nation) AddTroopsToCohorts(count int, term string, yearsServed int) {
	if count <= 0 {
		return
	}
	if term != "short_term" && term != "career" {
		term = n.ServiceTerm
		if term != "short_term" && term != "career" {
			term = DefaultServiceTerm(n.DoctrineID)
		}
	}
	yearsServed = max(0, yearsServed)
	for i := range n.TroopCohorts {
		if n.TroopCohorts[i].Term == term && n.TroopCohorts[i].YearsServed == yearsServed {
			n.TroopCohorts[i].Count += count
			return
		}
	}
	n.TroopCohorts = append(n.TroopCohorts, TroopCohort{Count: count, Term: term, YearsServed: yearsServed})
}

// RemoveTroopsProportionally removes count soldiers proportionally across all cohorts.
func (n *Nation) RemoveTroopsProportionally(count int) {
	if count <= 0 || len(n.TroopCohorts) == 0 {
		return
	}
	total := 0
	for _, c := range n.TroopCohorts {
		total += c.Count
	}
	if total <= 0 {
		n.TroopCohorts = nil
		return
	}
	if count >= total {
		n.TroopCohorts = nil
		return
	}
	removed := 0
	for i := range n.TroopCohorts {
		share := int(math.Floor(float64(n.TroopCohorts[i].Count) * float64(count) / float64(total)))
		if share > n.TroopCohorts[i].Count {
			share = n.TroopCohorts[i].Count
		}
		n.TroopCohorts[i].Count -= share
		removed += share
	}
	leftover := count - removed
	for i := 0; i < len(n.TroopCohorts) && leftover > 0; i++ {
		if n.TroopCohorts[i].Count > 0 {
			take := min(n.TroopCohorts[i].Count, leftover)
			n.TroopCohorts[i].Count -= take
			leftover -= take
		}
	}
	n.TroopCohorts = slices.DeleteFunc(n.TroopCohorts, func(c TroopCohort) bool { return c.Count <= 0 })
}

// RemoveTroopsForDisband removes count soldiers starting from least-experienced cohorts first.
func (n *Nation) RemoveTroopsForDisband(count int) {
	if count <= 0 || len(n.TroopCohorts) == 0 {
		return
	}
	// Build indices sorted by (short_term first, lowest YearsServed first)
	idxs := make([]int, len(n.TroopCohorts))
	for i := range idxs {
		idxs[i] = i
	}
	slices.SortFunc(idxs, func(a, b int) int {
		ca, cb := n.TroopCohorts[a], n.TroopCohorts[b]
		if ca.Term != cb.Term {
			if ca.Term == "short_term" {
				return -1
			}
			return 1
		}
		if ca.YearsServed != cb.YearsServed {
			if ca.YearsServed < cb.YearsServed {
				return -1
			}
			return 1
		}
		return a - b
	})
	rem := count
	for _, idx := range idxs {
		if rem <= 0 {
			break
		}
		take := min(n.TroopCohorts[idx].Count, rem)
		n.TroopCohorts[idx].Count -= take
		rem -= take
	}
	n.TroopCohorts = slices.DeleteFunc(n.TroopCohorts, func(c TroopCohort) bool { return c.Count <= 0 })
}

// ShortTermTroopCount returns total soldiers currently serving 4-year short-term enlistments.
func (n *Nation) ShortTermTroopCount() int {
	sum := 0
	for _, c := range n.TroopCohorts {
		if c.Term == "short_term" {
			sum += c.Count
		}
	}
	return sum
}

// CareerTroopCount returns total soldiers currently serving 25-year career enlistments.
func (n *Nation) CareerTroopCount() int {
	sum := 0
	for _, c := range n.TroopCohorts {
		if c.Term == "career" {
			sum += c.Count
		}
	}
	return sum
}

// AverageServiceYears returns weighted mean years served across all active troop cohorts.
func (n *Nation) AverageServiceYears() float64 {
	if len(n.TroopCohorts) == 0 {
		return 0.0
	}
	total, weighted := 0, 0.0
	for _, c := range n.TroopCohorts {
		if c.Count > 0 {
			total += c.Count
			weighted += float64(c.Count) * float64(c.YearsServed)
		}
	}
	if total <= 0 {
		return 0.0
	}
	return RoundTo(weighted/float64(total), 1)
}

// VeteranCombatBonus returns the combat skill multiplier bonus (0.0 .. +0.18) from experienced cohorts.
func (n *Nation) VeteranCombatBonus() float64 {
	if len(n.TroopCohorts) == 0 {
		return 0.0
	}
	total := 0
	weighted := 0.0
	for _, c := range n.TroopCohorts {
		if c.Count <= 0 {
			continue
		}
		var vet float64
		switch {
		case c.YearsServed <= 0:
			vet = 0.0
		case c.YearsServed == 1:
			vet = 0.02
		case c.YearsServed == 2:
			vet = 0.045
		case c.YearsServed == 3:
			vet = 0.07
		default:
			vet = 0.08 + math.Min(0.12, float64(c.YearsServed-4)*0.01)
		}
		total += c.Count
		weighted += float64(c.Count) * vet
	}
	if total <= 0 {
		return 0.0
	}
	return RoundTo(Clamp(weighted/float64(total), 0.0, 0.18), 3)
}

// QuoteRecruitCost returns the (coin, grain) cost to recruit amount soldiers under term ("short_term" or "career").
// Short-term levies start cheaper than career troops, but their price escalates as more are mobilized.
func (n *Nation) QuoteRecruitCost(amount int, term string) (float64, float64) {
	if amount <= 0 {
		return 0, 0
	}
	doc := Doctrines[n.DoctrineID]
	if term != "short_term" && term != "career" {
		term = n.ServiceTerm
		if term != "short_term" && term != "career" {
			term = DefaultServiceTerm(n.DoctrineID)
		}
	}
	if term == "career" {
		coinPerK := 42.0 + doc.MercenaryReliance*22.0
		return RoundTo((float64(amount)/1000.0)*coinPerK, 1), RoundTo((float64(amount)/1000.0)*7.0, 1)
	}
	// Short-term escalating tranche pricing (chunked in 100-man increments so raising 2000 == 1000 + 1000)
	maxPool := float64(max(2000, n.MaxLevyPool(doc)))
	basePerK := 20.0 + doc.MercenaryReliance*16.0
	existingST := n.ShortTermTroopCount()
	if existingST == 0 && len(n.TroopCohorts) == 0 && n.ServiceTerm == "short_term" {
		existingST = n.StandingTroops
	}
	coin := 0.0
	raised := 0
	for raised < amount {
		chunk := min(100, amount-raised)
		midST := float64(existingST+raised) + float64(chunk)*0.5
		midRush := float64(n.ShortTermRaisedThisYear+raised) + float64(chunk)*0.5
		mobRatio := midST / maxPool
		rushRatio := midRush / 2000.0
		mult := 1.0 + 1.5*mobRatio*mobRatio + 0.35*rushRatio
		coin += (float64(chunk) / 1000.0) * basePerK * mult
		raised += chunk
	}
	grain := (float64(amount) / 1000.0) * 5.0
	return RoundTo(coin, 1), RoundTo(grain, 1)
}

// DrawCiviliansForTroops removes amount/1000.0 civilians from Smallholders and UrbanFree to enlist as soldiers.
func (n *Nation) DrawCiviliansForTroops(amount int) (bool, string) {
	if amount <= 0 {
		return false, "The number of recruits must be greater than zero."
	}
	amtK := float64(amount) / 1000.0
	const minFreePopK = 100.0
	availK := n.FreePopulation() - minFreePopK
	if availK < amtK {
		maxRecruit := max(0, int(math.Floor(availK*1000.0)))
		return false, fmt.Sprintf("Too few free citizens remain to levy %s recruits; at most %s can be called up without stripping the fields and towns.", FormatComma(amount), FormatComma(maxRecruit))
	}
	free := n.FreePopulation()
	smallShare := 0.65
	if free > 0 {
		smallShare = n.Smallholders / free
	}
	takeSmall := math.Min(amtK*smallShare, math.Max(0.0, n.Smallholders-60.0))
	takeUrban := amtK - takeSmall
	if takeUrban > n.UrbanFree {
		overflow := takeUrban - n.UrbanFree
		takeUrban = n.UrbanFree
		takeSmall = math.Min(n.Smallholders-40.0, takeSmall+overflow)
	}
	n.Smallholders = math.Max(40.0, n.Smallholders-takeSmall)
	n.UrbanFree = math.Max(0.0, n.UrbanFree-takeUrban)
	return true, ""
}

// ReturnSoldiersToCivilians converts amount soldiers (amount/1000.0k) back into Smallholders and UrbanFree.
func (n *Nation) ReturnSoldiersToCivilians(amount int) {
	if amount <= 0 {
		return
	}
	amtK := float64(amount) / 1000.0
	free := n.FreePopulation()
	smallShare := 0.65
	if free > 1.0 {
		smallShare = Clamp(n.Smallholders/free, 0.25, 0.85)
	}
	n.Smallholders += amtK * smallShare
	n.UrbanFree += amtK * (1.0 - smallShare)
}

// HeldPrisonerCounts returns total military headcount and civilian thousands currently held as prisoners (not enslaved).
func (n *Nation) HeldPrisonerCounts() (int, float64) {
	mil := 0
	civK := 0.0
	for _, c := range n.Captives {
		if c.Status != "prisoner" {
			continue
		}
		if c.Kind == "military" {
			mil += c.Count
		} else if c.Kind == "civilian" {
			civK += c.AmountK
		}
	}
	return mil, RoundTo(civK, 3)
}

// EligiblePrisonerCounts returns prisoners held >= MinPrisonerFreeYears (2 yrs) who may be freed into citizens.
func (n *Nation) EligiblePrisonerCounts() (int, float64) {
	mil := 0
	civK := 0.0
	for _, c := range n.Captives {
		if c.Status != "prisoner" || c.YearsHeld < MinPrisonerFreeYears {
			continue
		}
		if c.Kind == "military" {
			mil += c.Count
		} else if c.Kind == "civilian" {
			civK += c.AmountK
		}
	}
	return mil, RoundTo(civK, 3)
}

// ForeignSlaveCounts returns (totalForeignSlavesK, restiveHeadcountK, eligibleManumitK).
// All three values are actual headcounts in thousands (restiveHeadcountK <= totalForeignSlavesK).
func (n *Nation) ForeignSlaveCounts() (float64, float64, float64) {
	totalK := 0.0
	restiveK := 0.0
	eligK := 0.0
	for _, c := range n.Captives {
		if c.Status != "slave" {
			continue
		}
		var k float64
		if c.Kind == "military" {
			k = float64(c.Count) / 1000.0
		} else {
			k = c.AmountK
		}
		if k <= 0 {
			continue
		}
		totalK += k
		if c.ForeignRestiveYears > 0 {
			restiveK += k
		}
		if c.YearsHeld >= MinSlaveManumitYears {
			eligK += k
		}
	}
	return RoundTo(totalK, 3), RoundTo(restiveK, 3), RoundTo(eligK, 3)
}

// ForeignSlaveRestiveWeight returns the unrest-weighted volume of recently enslaved foreign captives
// (captured soldiers carry 1.35x unrest weight relative to civilians while ForeignRestiveYears > 0).
func (n *Nation) ForeignSlaveRestiveWeight() float64 {
	weighted := 0.0
	for _, c := range n.Captives {
		if c.Status != "slave" || c.ForeignRestiveYears <= 0 {
			continue
		}
		if c.Kind == "military" {
			weighted += (float64(c.Count) / 1000.0) * 1.35
		} else {
			weighted += c.AmountK
		}
	}
	return RoundTo(weighted, 3)
}

// PrisonerUpkeep returns annual (coin, grain) upkeep required to guard and feed held prisoners.
func (n *Nation) PrisonerUpkeep() (float64, float64) {
	mil, civK := n.HeldPrisonerCounts()
	milK := float64(mil) / 1000.0
	coin := milK*4.0 + civK*1.8
	grain := milK*1.05 + civK*0.30
	return RoundTo(coin, 2), RoundTo(grain, 2)
}

// ScaleCaptives scales captive cohorts (optionally filtering by status: "prisoner", "slave", or "" for all) by factor.
func (n *Nation) ScaleCaptives(statusFilter string, factor float64) {
	if factor >= 1.0 || len(n.Captives) == 0 {
		return
	}
	factor = math.Max(0.0, factor)
	kept := n.Captives[:0]
	for _, c := range n.Captives {
		if statusFilter != "" && c.Status != statusFilter {
			kept = append(kept, c)
			continue
		}
		if c.Kind == "military" || c.Kind == "priest" {
			c.Count = int(math.Floor(float64(c.Count) * factor))
			if c.Count > 0 {
				kept = append(kept, c)
			}
		} else {
			c.AmountK = RoundTo(c.AmountK*factor, 3)
			if c.AmountK > 0.01 {
				kept = append(kept, c)
			}
		}
	}
	n.Captives = kept
}

// BattleEvent represents an impending confrontation between two realms.
type BattleEvent struct {
	CampaignID            string
	AttackerID            string
	DefenderID            string
	Terrain               string
	AttackerTroops        int
	DefenderTroops        int
	DefenderMilitiaTroops int
	AttackerCavalry       int
	DefenderCavalry       int
	AttackerChariots      int
	DefenderChariots      int
	AttackerFleet         int
	DefenderFleet         int
	Weather               string
	IsPlayerInvolved      bool
	PlayerSide            string // "attacker", "defender", or ""
	PlayerAlreadyPresent  bool
	Complicated           bool
	Description           string
	IsSurpriseAttack      bool
	IsMeetingEngagement   bool
	DefenderCampaignID    string
	DefenderGeneralName   string
	DefenderRulerPresent  bool
	// WallsBetrayed is the fraction of the defender's wall bonus lost in this battle to
	// co-religionists of the attacker acting from inside; FifthColumn tells what they did.
	WallsBetrayed float64
	FifthColumn   string
	// AttackerSick and DefenderSick are soldiers, counted among the troops above, too sick to fight the
	// first round (see sickness.go).
	AttackerSick, DefenderSick int
	// AttackerSupply and DefenderSupply are supply levels (15..100); 0 defaults to 100 in ResolveBattle.
	AttackerSupply float64
	DefenderSupply float64
}

// Tribute represents an annual war tribute paid by a tributary to an overlord.
type Tribute struct {
	Overlord string  `json:"overlord"`
	Amount   float64 `json:"amount"`
}

// NationPair is an ordered canonical pair of nation IDs ([0] <= [1]).
type NationPair [2]string

// MakePair returns a sorted NationPair.
func MakePair(a, b string) NationPair {
	if a <= b {
		return NationPair{a, b}
	}
	return NationPair{b, a}
}

// WorldState is the complete persistent state of a Kalyria chronicle.
type WorldState struct {
	Year                int                           `json:"year"`
	MaxYears            int                           `json:"max_years"`
	PlayerID            string                        `json:"player_id"`
	RulerName           string                        `json:"ruler_name,omitempty"` // as the player wishes to be called; may be empty
	ClimatePhase        string                        `json:"climate_phase"`
	ClimateYearsLeft    int                           `json:"climate_years_left"`
	Nations             map[string]*Nation            `json:"nations"`
	Relations           map[string]map[string]int     `json:"relations"`
	Wars                []NationPair                  `json:"wars"`
	TradePacts          []NationPair                  `json:"trade_pacts"`
	Alliances           []NationPair                  `json:"alliances"`
	Tributes            map[string]Tribute            `json:"tributes"`
	Truces              map[string]int                `json:"truces"`
	UnderminedAlliances map[string]int                `json:"undermined_alliances"`
	MilitaryPrisoners   map[string]map[string]int     `json:"military_prisoners"`
	CivilianCaptives    map[string]map[string]float64 `json:"civilian_captives"`
	CapturedPriests     map[string]map[string]int     `json:"captured_priests,omitempty"`
	ProvinceOwners      map[string]string             `json:"province_owners,omitempty"`
	TurnActionsUsed     []string                      `json:"turn_actions_used"`
	Campaigns           []*Campaign                   `json:"campaigns"`
	Chronicle           []string                      `json:"chronicle"`
	RNGSeed             int64                         `json:"rng_seed"`
	NextCampaignNum     int                           `json:"next_campaign_num"`
	GameOver            bool                          `json:"game_over"`
	EndlessMode         bool                          `json:"endless_mode"`
	// DeputyYear is the last year the player's deputy governed for an absent ruler, and DeputyLetter
	// what they wrote. Saved, so that loading a game made in the field does not run the year twice.
	DeputyYear   int      `json:"deputy_year,omitempty"`
	DeputyLetter []string `json:"deputy_letter,omitempty"`
	// RulesVersion is the currentRules the save was made under, absent from older saves.
	RulesVersion int `json:"rules_version,omitempty"`
	// ReturningArmies are forces on the road home from distant campaigns (see marches.go).
	ReturningArmies []ReturningArmy `json:"returning_armies,omitempty"`

	// seasonGarrison and seasonFleet hold, during the campaigning season only, the soldiers and
	// ships each realm had at home when the season began, less what it has since lost defending
	// its own land. An army that finishes or abandons a campaign during the season is on the road
	// home until the year ends, so it must not be counted as defending the homeland that year.
	// Both are nil outside the season and are never saved.
	seasonGarrison map[string]int
	seasonFleet    map[string]int
	seasonCavalry  map[string]int
	seasonChariots map[string]int

	// tributePaid is what each tributary has paid in tributeYear (see settleTribute); never saved.
	tributePaid map[string]float64
	// unfitAtHome is the share of each invaded realm's garrison sick this season; never saved.
	unfitAtHome map[string]float64
	tributeYear int
	// annualTrade caches settled bilateral grain/coin trade flows during SimulateYear's economy pass; never saved.
	annualTrade map[string]NationTradeFlow
}

// maxRulerName is the most characters a ruler's name may have.
const maxRulerName = 40

// CleanRulerName makes a name typed by the player fit to print: one line, no unprintable characters,
// and not too long. Anything else is the player's own affair.
func CleanRulerName(name string) string {
	name = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case r == unicode.ReplacementChar || !unicode.IsGraphic(r):
			return -1
		}
		return r
	}, name)
	runes := []rune(strings.Join(strings.Fields(name), " "))
	return strings.TrimSpace(string(runes[:min(len(runes), maxRulerName)]))
}

// BeginCampaignSeason fixes who is at home for the season's battles.
func (w *WorldState) BeginCampaignSeason() {
	w.ReconcileCampaignForces()
	w.seasonGarrison = make(map[string]int, len(w.Nations))
	w.seasonFleet = make(map[string]int, len(w.Nations))
	w.seasonCavalry = make(map[string]int, len(w.Nations))
	w.seasonChariots = make(map[string]int, len(w.Nations))
	for id := range w.Nations {
		w.seasonGarrison[id] = w.HomeTroops(id)
		w.seasonFleet[id] = w.homeFleet(id)
		w.seasonCavalry[id] = w.HomeCavalry(id)
		w.seasonChariots[id] = w.HomeChariots(id)
	}
}

// EndCampaignSeason releases the season's bookkeeping: returning armies are home again.
func (w *WorldState) EndCampaignSeason() {
	w.seasonGarrison = nil
	w.seasonFleet = nil
	w.seasonCavalry = nil
	w.seasonChariots = nil
}

// NoteHomeLosses records what a realm lost defending its own land this season.
func (w *WorldState) NoteHomeLosses(nationID string, soldiers, ships int) {
	if w.seasonGarrison == nil {
		return
	}
	w.seasonGarrison[nationID] = max(0, w.seasonGarrison[nationID]-max(0, soldiers))
	w.seasonFleet[nationID] = max(0, w.seasonFleet[nationID]-max(0, ships))
}

// NoteHomeMountedLosses records cavalry and war-chariot losses sustained defending the homeland this season.
func (w *WorldState) NoteHomeMountedLosses(nationID string, cavalry, chariots int) {
	if w.seasonCavalry != nil {
		w.seasonCavalry[nationID] = max(0, w.seasonCavalry[nationID]-max(0, cavalry))
	}
	if w.seasonChariots != nil {
		w.seasonChariots[nationID] = max(0, w.seasonChariots[nationID]-max(0, chariots))
	}
}

// HomeCavalry returns fast horsemen not currently away on campaign or on the homeward march.
func (w *WorldState) HomeCavalry(nationID string) int {
	n := w.Nations[nationID]
	if n == nil {
		return 0
	}
	away := 0
	for _, c := range w.Campaigns {
		if c.AttackerID == nationID {
			away += c.CavalryCommitted
		}
	}
	return max(0, n.FastCavalry-away-w.CavalryOnRoadHome(nationID))
}

// CavalryAtHome is GarrisonAtHome for fast cavalry.
func (w *WorldState) CavalryAtHome(nationID string) int {
	home := w.HomeCavalry(nationID)
	if w.seasonCavalry != nil {
		if start, ok := w.seasonCavalry[nationID]; ok {
			return min(home, start)
		}
	}
	return home
}

// HomeChariots returns war-chariots not currently away on campaign or on the homeward march.
func (w *WorldState) HomeChariots(nationID string) int {
	n := w.Nations[nationID]
	if n == nil {
		return 0
	}
	away := 0
	for _, c := range w.Campaigns {
		if c.AttackerID == nationID {
			away += c.ChariotsCommitted
		}
	}
	return max(0, n.Chariots-away-w.ChariotsOnRoadHome(nationID))
}

// ChariotsAtHome is GarrisonAtHome for war-chariots.
func (w *WorldState) ChariotsAtHome(nationID string) int {
	home := w.HomeChariots(nationID)
	if w.seasonChariots != nil {
		if start, ok := w.seasonChariots[nationID]; ok {
			return min(home, start)
		}
	}
	return home
}

func (w *WorldState) homeFleet(nationID string) int {
	n := w.Nations[nationID]
	if n == nil {
		return 0
	}
	away := 0
	for _, c := range w.Campaigns {
		if c.AttackerID == nationID {
			away += c.FleetCommitted
		}
	}
	return max(0, n.Fleet-away-w.FleetOnRoadHome(nationID))
}

// GarrisonAtHome returns the soldiers who can actually defend the homeland right now: those not
// on campaign and, during the campaigning season, not on the road back from one that ended this year.
func (w *WorldState) GarrisonAtHome(nationID string) int {
	home := w.HomeTroops(nationID)
	if w.seasonGarrison != nil {
		if start, ok := w.seasonGarrison[nationID]; ok {
			return min(home, start)
		}
	}
	return home
}

// FleetAtHome is GarrisonAtHome for warships.
func (w *WorldState) FleetAtHome(nationID string) int {
	home := w.homeFleet(nationID)
	if w.seasonFleet != nil {
		if start, ok := w.seasonFleet[nationID]; ok {
			return min(home, start)
		}
	}
	return home
}

// Normalize ensures all maps and slices are non-nil after loading legacy JSON saves.
func (w *WorldState) Normalize() {
	if w.Nations == nil {
		w.Nations = make(map[string]*Nation)
	}
	// Drop whatever a damaged file holds that the engine could not play with.
	for id, n := range w.Nations {
		if n == nil || !slices.Contains(NationOrder, id) {
			delete(w.Nations, id)
		}
	}
	w.Campaigns = slices.DeleteFunc(w.Campaigns, func(c *Campaign) bool {
		return c == nil || w.Nations[c.AttackerID] == nil || w.Nations[c.DefenderID] == nil
	})
	for _, c := range w.Campaigns {
		if c.SupplyMode != "depot" && c.SupplyMode != "forage" {
			c.SupplyMode = "depot"
		}
		if c.SupplyLevel <= 0 {
			c.SupplyLevel = 100.0
		} else {
			c.SupplyLevel = Clamp(c.SupplyLevel, 15.0, 100.0)
		}
		c.CavalryCommitted = max(0, c.CavalryCommitted)
		c.ChariotsCommitted = max(0, c.ChariotsCommitted)
	}
	w.ReturningArmies = slices.DeleteFunc(w.ReturningArmies, func(r ReturningArmy) bool {
		return w.Nations[r.NationID] == nil || w.Nations[r.From] == nil
	})
	for i := range w.ReturningArmies {
		w.ReturningArmies[i].Cavalry = max(0, w.ReturningArmies[i].Cavalry)
		w.ReturningArmies[i].Chariots = max(0, w.ReturningArmies[i].Chariots)
	}
	for id, n := range w.Nations {
		n.FastCavalry = max(0, n.FastCavalry)
		n.Chariots = max(0, n.Chariots)
		n.Granaries = min(MaxDedicatedGranaries, max(0, n.Granaries))
		if n.GrainSoldThisYear < 0 {
			n.GrainSoldThisYear = 0
		}
		n.Greer.CollapseStage = max(0, n.Greer.CollapseStage)
		if n.Greer.Peak == 0 { // a save from before it was remembered
			n.Greer.Peak = n.Greer.Capital
		}
		t := &n.Tech
		t.Agronomy, t.Mechanics, t.Civic, t.Philosophy = max(0, t.Agronomy), max(0, t.Mechanics), max(0, t.Civic), max(0, t.Philosophy)
		if n.Guile == 0 { // saves made before the trait existed
			n.Guile = defaultGuile[id]
		}
		if n.General.Loyalty <= 0 {
			n.General.Loyalty = 75.0
		} else {
			n.General.Loyalty = Clamp(n.General.Loyalty, 5.0, 100.0)
		}
		n.General.YearsInPost = max(0, n.General.YearsInPost)
		if n.Deputy.Loyalty <= 0 {
			n.Deputy.Loyalty = 75.0
		} else {
			n.Deputy.Loyalty = Clamp(n.Deputy.Loyalty, 5.0, 100.0)
		}
		n.Deputy.YearsInPost = max(0, n.Deputy.YearsInPost)
	}
	if w.Relations == nil {
		w.Relations = make(map[string]map[string]int)
	}
	if w.Wars == nil {
		w.Wars = []NationPair{}
	}
	if w.TradePacts == nil {
		w.TradePacts = []NationPair{}
	}
	if w.Alliances == nil {
		w.Alliances = []NationPair{}
	}
	if w.Tributes == nil {
		w.Tributes = make(map[string]Tribute)
	}
	if w.Truces == nil {
		w.Truces = make(map[string]int)
	}
	if w.UnderminedAlliances == nil {
		w.UnderminedAlliances = make(map[string]int)
	}
	if w.MilitaryPrisoners == nil {
		w.MilitaryPrisoners = make(map[string]map[string]int)
	}
	if w.CivilianCaptives == nil {
		w.CivilianCaptives = make(map[string]map[string]float64)
	}
	if w.CapturedPriests == nil {
		w.CapturedPriests = make(map[string]map[string]int)
	}
	if w.TurnActionsUsed == nil {
		w.TurnActionsUsed = []string{}
	}
	if w.Campaigns == nil {
		w.Campaigns = []*Campaign{}
	}
	if w.Chronicle == nil {
		w.Chronicle = []string{}
	}
	if w.NextCampaignNum <= 0 {
		w.NextCampaignNum = 1
	}
	for nid, n := range w.Nations {
		if n.LastWeather == "" {
			n.LastWeather = "Normal"
		}
		if n.RulerLocation == "" {
			n.RulerLocation = "capital"
		}
		if n.Greer.CrisisType == "" {
			n.Greer.CrisisType = "none"
		}
		if n.Tech.Focus == "" {
			n.Tech.Focus = "agronomy"
		}
		if n.ServiceTerm != "short_term" && n.ServiceTerm != "career" {
			n.ServiceTerm = DefaultServiceTerm(n.DoctrineID)
		}
		if n.Policy.CaptivePolicy != "enslave" && n.Policy.CaptivePolicy != "hold_prisoners" {
			n.Policy.CaptivePolicy = DefaultCaptivePolicy(nid, n.Policy.SlaveryPolicy)
		}
		if !ValidWorksFocus(n.Policy.WorksFocus) {
			n.Policy.WorksFocus = "balanced"
		}
		n.Greer.SyncWorks(nid)
		n.Religion.Normalize(nid)
		n.InitTroopCohorts()
	}

	// Migrate legacy saves that only have MilitaryPrisoners / CivilianCaptives maps (without Captives slices).
	for _, holderID := range w.OrderedNationIDs() {
		holder := w.Nations[holderID]
		if holder == nil || len(holder.Captives) > 0 {
			continue
		}
		if inner, ok := w.MilitaryPrisoners[holderID]; ok {
			for _, originID := range w.OrderedNationIDs() {
				if cnt := inner[originID]; cnt > 0 && originID != holderID {
					holder.Captives = append(holder.Captives, CaptiveCohort{
						OriginID:  originID,
						Kind:      "military",
						Status:    "prisoner",
						Count:     cnt,
						YearsHeld: 1,
					})
				}
			}
		}
		if inner, ok := w.CivilianCaptives[holderID]; ok {
			for _, originID := range w.OrderedNationIDs() {
				if amt := inner[originID]; amt > 0.01 && originID != holderID {
					// Legacy saves already added raided civilians to holder.Slaves.
					holder.Captives = append(holder.Captives, CaptiveCohort{
						OriginID:            originID,
						Kind:                "civilian",
						Status:              "slave",
						AmountK:             RoundTo(amt, 3),
						YearsHeld:           1,
						ForeignRestiveYears: 3,
					})
				}
			}
		}
		if inner, ok := w.CapturedPriests[holderID]; ok {
			for _, originID := range w.OrderedNationIDs() {
				if cnt := inner[originID]; cnt > 0 && originID != holderID {
					holder.Captives = append(holder.Captives, CaptiveCohort{
						OriginID:  originID,
						Kind:      "priest",
						Status:    "prisoner",
						Count:     cnt,
						YearsHeld: 1,
					})
				}
			}
		}
	}
	w.SyncCaptiveMaps()
	w.NormalizeProvinces()
}

// OrderedNationIDs returns all nation IDs present in WorldState in deterministic canonical order.
func (w *WorldState) OrderedNationIDs() []string {
	ids := make([]string, 0, len(w.Nations))
	seen := make(map[string]bool, len(w.Nations))
	for _, id := range NationOrder {
		if _, ok := w.Nations[id]; ok {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	var extras []string
	for id := range w.Nations {
		if !seen[id] {
			extras = append(extras, id)
		}
	}
	slices.Sort(extras)
	return append(ids, extras...)
}

// AllNations yields (id, *Nation) in deterministic canonical order using Go's iter.Seq2.
func (w *WorldState) AllNations() iter.Seq2[string, *Nation] {
	return func(yield func(string, *Nation) bool) {
		for _, id := range w.OrderedNationIDs() {
			if !yield(id, w.Nations[id]) {
				return
			}
		}
	}
}

// AliveNations yields (id, *Nation) for every living realm in deterministic canonical order.
func (w *WorldState) AliveNations() iter.Seq2[string, *Nation] {
	return func(yield func(string, *Nation) bool) {
		for _, id := range w.OrderedNationIDs() {
			n := w.Nations[id]
			if n.Alive {
				if !yield(id, n) {
					return
				}
			}
		}
	}
}

func (w *WorldState) AtWar(a, b string) bool {
	return slices.Contains(w.Wars, MakePair(a, b))
}

func (w *WorldState) HasTradePact(a, b string) bool {
	return slices.Contains(w.TradePacts, MakePair(a, b))
}

func (w *WorldState) IsAllied(a, b string) bool {
	return slices.Contains(w.Alliances, MakePair(a, b))
}

func (w *WorldState) RemoveWar(a, b string) {
	p := MakePair(a, b)
	w.Wars = slices.DeleteFunc(w.Wars, func(x NationPair) bool { return x == p })
}

func (w *WorldState) RemoveTradePact(a, b string) {
	p := MakePair(a, b)
	w.TradePacts = slices.DeleteFunc(w.TradePacts, func(x NationPair) bool { return x == p })
}

func (w *WorldState) RemoveAlliance(a, b string) {
	p := MakePair(a, b)
	w.Alliances = slices.DeleteFunc(w.Alliances, func(x NationPair) bool { return x == p })
}

func (w *WorldState) TruceKey(a, b string) string {
	p := MakePair(a, b)
	return p[0] + ":" + p[1]
}

func (w *WorldState) TruceYears(a, b string) int {
	return w.Truces[w.TruceKey(a, b)]
}

func (w *WorldState) SetTruce(a, b string, years int) {
	if years <= 0 {
		years = 4
	}
	w.Truces[w.TruceKey(a, b)] = years
}

func (w *WorldState) AllianceStrain(a, b string) int {
	return w.UnderminedAlliances[w.TruceKey(a, b)]
}

func (w *WorldState) SetAllianceStrain(a, b string, years int) {
	key := w.TruceKey(a, b)
	if cur := w.UnderminedAlliances[key]; years > cur {
		w.UnderminedAlliances[key] = years
	}
}

func (w *WorldState) EnemiesOf(nationID string) []string {
	var res []string
	for _, p := range w.Wars {
		if p[0] == nationID && w.Nations[p[1]] != nil && w.Nations[p[1]].Alive {
			res = append(res, p[1])
		} else if p[1] == nationID && w.Nations[p[0]] != nil && w.Nations[p[0]].Alive {
			res = append(res, p[0])
		}
	}
	return res
}

func (w *WorldState) AlliesOf(nationID string) []string {
	var res []string
	for _, p := range w.Alliances {
		if p[0] == nationID && w.Nations[p[1]] != nil && w.Nations[p[1]].Alive {
			res = append(res, p[1])
		} else if p[1] == nationID && w.Nations[p[0]] != nil && w.Nations[p[0]].Alive {
			res = append(res, p[0])
		}
	}
	return res
}

func (w *WorldState) TradePartnersOf(nationID string) []string {
	var res []string
	for _, p := range w.TradePacts {
		if p[0] == nationID && w.Nations[p[1]] != nil && w.Nations[p[1]].Alive {
			res = append(res, p[1])
		} else if p[1] == nationID && w.Nations[p[0]] != nil && w.Nations[p[0]].Alive {
			res = append(res, p[0])
		}
	}
	return res
}

// SyncCaptiveMaps rebuilds MilitaryPrisoners, CivilianCaptives, and CapturedPriests from every nation's Captives cohorts.
func (w *WorldState) SyncCaptiveMaps() {
	milMap := make(map[string]map[string]int)
	civMap := make(map[string]map[string]float64)
	priestMap := make(map[string]map[string]int)
	for _, holderID := range w.OrderedNationIDs() {
		holder := w.Nations[holderID]
		if holder == nil || len(holder.Captives) == 0 {
			continue
		}
		// Prune empty cohorts in place
		kept := holder.Captives[:0]
		for _, c := range holder.Captives {
			if c.OriginID == "" || c.OriginID == holderID {
				continue
			}
			if c.Kind == "military" && c.Count > 0 {
				kept = append(kept, c)
				if milMap[holderID] == nil {
					milMap[holderID] = make(map[string]int)
				}
				milMap[holderID][c.OriginID] += c.Count
			} else if c.Kind == "priest" && c.Count > 0 {
				kept = append(kept, c)
				if priestMap[holderID] == nil {
					priestMap[holderID] = make(map[string]int)
				}
				priestMap[holderID][c.OriginID] += c.Count
			} else if c.Kind == "civilian" && c.AmountK > 0.01 {
				c.AmountK = RoundTo(c.AmountK, 3)
				kept = append(kept, c)
				if civMap[holderID] == nil {
					civMap[holderID] = make(map[string]float64)
				}
				civMap[holderID][c.OriginID] = RoundTo(civMap[holderID][c.OriginID]+c.AmountK, 3)
			}
		}
		holder.Captives = kept
	}
	w.MilitaryPrisoners = milMap
	w.CivilianCaptives = civMap
	w.CapturedPriests = priestMap
}

func (n *Nation) appendCaptiveCohort(cohort CaptiveCohort) {
	for i := range n.Captives {
		c := &n.Captives[i]
		if c.OriginID == cohort.OriginID && c.Kind == cohort.Kind && c.Status == cohort.Status &&
			c.YearsHeld == cohort.YearsHeld && c.ForeignRestiveYears == cohort.ForeignRestiveYears {
			if cohort.Kind == "military" || cohort.Kind == "priest" {
				c.Count += cohort.Count
			} else {
				c.AmountK = RoundTo(c.AmountK+cohort.AmountK, 3)
			}
			return
		}
	}
	n.Captives = append(n.Captives, cohort)
}

func (w *WorldState) GetMilitaryPrisoners(holderID, originID string) int {
	if inner, ok := w.MilitaryPrisoners[holderID]; ok {
		return inner[originID]
	}
	return 0
}

func (w *WorldState) GetCivilianCaptives(holderID, originID string) float64 {
	if inner, ok := w.CivilianCaptives[holderID]; ok {
		return inner[originID]
	}
	return 0.0
}

func (w *WorldState) GetCapturedPriests(holderID, originID string) int {
	if inner, ok := w.CapturedPriests[holderID]; ok {
		return inner[originID]
	}
	return 0
}

// TotalCapturedPriestsOf returns the total number of originID's priests currently held captive by all other realms.
func (w *WorldState) TotalCapturedPriestsOf(originID string) int {
	total := 0
	for holderID, inner := range w.CapturedPriests {
		if holderID != originID {
			total += inner[originID]
		}
	}
	return total
}

// CapturePriests records high-value priests captured during a temple raid (held for premium ransom).
func (w *WorldState) CapturePriests(holderID, originID string, count int) {
	if count <= 0 || holderID == originID {
		return
	}
	holder := w.Nations[holderID]
	if holder == nil {
		return
	}
	holder.appendCaptiveCohort(CaptiveCohort{
		OriginID:  originID,
		Kind:      "priest",
		Status:    "prisoner",
		Count:     count,
		YearsHeld: 0,
	})
	w.SyncCaptiveMaps()
}

// ReleaseCapturedPriests releases up to count (or all if count < 0) captured priests held by holderID back to originID,
// restoring priesthood satisfaction and civic morale in their homeland.
func (w *WorldState) ReleaseCapturedPriests(holderID, originID string, count int) int {
	holder := w.Nations[holderID]
	if holder == nil {
		return 0
	}
	held := w.GetCapturedPriests(holderID, originID)
	if held <= 0 {
		return 0
	}
	want := held
	if count >= 0 {
		want = Clamp(count, 0, held)
	}
	if want <= 0 {
		return 0
	}
	rem := want
	released := 0
	for i := range holder.Captives {
		if rem <= 0 {
			break
		}
		c := &holder.Captives[i]
		if c.OriginID != originID || c.Kind != "priest" || c.Count <= 0 {
			continue
		}
		take := min(c.Count, rem)
		c.Count -= take
		rem -= take
		released += take
	}
	w.SyncCaptiveMaps()
	if released > 0 {
		if origin := w.Nations[originID]; origin != nil && origin.Alive {
			origin.Religion.PriesthoodSatisfaction = Clamp(origin.Religion.PriesthoodSatisfaction+math.Min(18.0, float64(released)*1.4), 0.0, 100.0)
			origin.Stability = Clamp(origin.Stability+math.Min(4.0, float64(released)*0.25), 0.0, 100.0)
		}
	}
	return released
}

// AddMilitaryPrisoners records captured enemy soldiers as held prisoners (paying upkeep).
func (w *WorldState) AddMilitaryPrisoners(holderID, originID string, count int) {
	if count <= 0 || holderID == originID {
		return
	}
	holder := w.Nations[holderID]
	if holder == nil {
		return
	}
	holder.appendCaptiveCohort(CaptiveCohort{
		OriginID:  originID,
		Kind:      "military",
		Status:    "prisoner",
		Count:     count,
		YearsHeld: 0,
	})
	w.SyncCaptiveMaps()
}

// AddCivilianCaptives records raided civilians already present in holder.Slaves (backwards-compatible helper).
func (w *WorldState) AddCivilianCaptives(holderID, originID string, amountK float64) {
	if amountK <= 0.01 || holderID == originID {
		return
	}
	holder := w.Nations[holderID]
	if holder == nil {
		return
	}
	holder.appendCaptiveCohort(CaptiveCohort{
		OriginID:            originID,
		Kind:                "civilian",
		Status:              "slave",
		AmountK:             RoundTo(amountK, 3),
		YearsHeld:           0,
		ForeignRestiveYears: ForeignSlaveRestYears,
	})
	w.SyncCaptiveMaps()
}

// CaptureMilitary processes soldiers captured in battle according to holder's CaptivePolicy
// ("enslave" -> adds to holder.Slaves with foreign restiveness; "hold_prisoners" -> held for upkeep).
// Returns true if the captives were immediately enslaved.
func (w *WorldState) CaptureMilitary(holderID, originID string, count int) bool {
	if count <= 0 || holderID == originID {
		return false
	}
	holder := w.Nations[holderID]
	if holder == nil {
		return false
	}
	if holder.Policy.CaptivePolicy == "enslave" {
		holder.Slaves += float64(count) / 1000.0
		holder.appendCaptiveCohort(CaptiveCohort{
			OriginID:            originID,
			Kind:                "military",
			Status:              "slave",
			Count:               count,
			YearsHeld:           0,
			ForeignRestiveYears: ForeignSlaveRestYears,
		})
		// Immediate restiveness shock when newly captured enemy soldiers are put in chains
		milK := float64(count) / 1000.0
		shock := math.Min(12.0, (milK/math.Max(20.0, holder.Slaves))*120.0+milK*1.1)
		holder.SlaveUnrest = Clamp(holder.SlaveUnrest+shock, 0.0, 100.0)
		w.SyncCaptiveMaps()
		return true
	}
	holder.appendCaptiveCohort(CaptiveCohort{
		OriginID:  originID,
		Kind:      "military",
		Status:    "prisoner",
		Count:     count,
		YearsHeld: 0,
	})
	w.SyncCaptiveMaps()
	return false
}

// CaptureCivilians processes civilians captured in raids/conquests according to holder's CaptivePolicy.
// Caller must already have subtracted amountK from origin's population.
// Returns true if the captives were immediately enslaved.
func (w *WorldState) CaptureCivilians(holderID, originID string, amountK float64) bool {
	if amountK <= 0.01 || holderID == originID {
		return false
	}
	holder := w.Nations[holderID]
	if holder == nil {
		return false
	}
	amt := RoundTo(amountK, 3)
	if holder.Policy.CaptivePolicy == "enslave" {
		holder.Slaves += amt
		holder.appendCaptiveCohort(CaptiveCohort{
			OriginID:            originID,
			Kind:                "civilian",
			Status:              "slave",
			AmountK:             amt,
			YearsHeld:           0,
			ForeignRestiveYears: ForeignSlaveRestYears,
		})
		shock := math.Min(8.0, (amt/math.Max(20.0, holder.Slaves))*70.0+amt*0.45)
		holder.SlaveUnrest = Clamp(holder.SlaveUnrest+shock, 0.0, 100.0)
		w.SyncCaptiveMaps()
		return true
	}
	holder.appendCaptiveCohort(CaptiveCohort{
		OriginID:  originID,
		Kind:      "civilian",
		Status:    "prisoner",
		AmountK:   amt,
		YearsHeld: 0,
	})
	w.SyncCaptiveMaps()
	return false
}

// ReleaseMilitaryPrisonersDetailed releases up to count (or all if count < 0) military captives of originID
// held by holderID (either as prisoners or enslaved). Only up to origin's SustainableTroops rejoin StandingTroops;
// any excess returning soldiers demobilize directly into origin's civilian population.
func (w *WorldState) ReleaseMilitaryPrisonersDetailed(holderID, originID string, count int) (total int, toArmy int, toCivilians int) {
	holder := w.Nations[holderID]
	if holder == nil {
		return 0, 0, 0
	}
	held := w.GetMilitaryPrisoners(holderID, originID)
	if held <= 0 {
		return 0, 0, 0
	}
	want := held
	if count >= 0 {
		want = Clamp(count, 0, held)
	}
	if want <= 0 {
		return 0, 0, 0
	}

	remaining := want
	fromPrisoners := 0
	fromSlaves := 0

	// Take from "prisoner" cohorts first, then "slave" cohorts
	for _, status := range []string{"prisoner", "slave"} {
		for i := range holder.Captives {
			if remaining <= 0 {
				break
			}
			c := &holder.Captives[i]
			if c.OriginID != originID || c.Kind != "military" || c.Status != status || c.Count <= 0 {
				continue
			}
			take := min(c.Count, remaining)
			if status == "slave" {
				// Ensure holder.Slaves actually has enough headcount to release (guarding against float epsilon)
				maxFromSlaves := int(math.Floor(math.Max(0.0, holder.Slaves)*1000.0 + 1e-6))
				actualTake := min(take, maxFromSlaves)
				c.Count -= take // remove full tracked cohort share even if slaves were depleted
				holder.Slaves = math.Max(0.0, holder.Slaves-float64(actualTake)/1000.0)
				fromSlaves += actualTake
			} else {
				c.Count -= take
				fromPrisoners += take
			}
			remaining -= take
		}
	}
	w.SyncCaptiveMaps()

	total = fromPrisoners + fromSlaves
	if total <= 0 {
		return 0, 0, 0
	}

	if origin := w.Nations[originID]; origin != nil && origin.Alive {
		sust := origin.SustainableTroops(w)
		room := max(0, sust-origin.StandingTroops)
		toArmy = min(total, room)
		toCivilians = total - toArmy
		if toArmy > 0 {
			origin.StandingTroops += toArmy
			origin.AddTroopsToCohorts(toArmy, origin.ServiceTerm, 1)
		}
		if toCivilians > 0 {
			origin.ReturnSoldiersToCivilians(toCivilians)
		}
	}
	return total, toArmy, toCivilians
}

// ReleaseMilitaryPrisoners releases up to count (or all if count < 0) military prisoners held by holderID back to originID.
func (w *WorldState) ReleaseMilitaryPrisoners(holderID, originID string, count int) int {
	total, _, _ := w.ReleaseMilitaryPrisonersDetailed(holderID, originID, count)
	return total
}

// ReleaseCivilianCaptives releases up to amountK (or all if amountK < 0) civilian captives held by holderID back to originID.
func (w *WorldState) ReleaseCivilianCaptives(holderID, originID string, amountK float64) float64 {
	holder := w.Nations[holderID]
	if holder == nil {
		return 0.0
	}
	held := w.GetCivilianCaptives(holderID, originID)
	if held <= 0.01 {
		return 0.0
	}
	want := held
	if amountK >= 0.0 {
		want = Clamp(amountK, 0.0, held)
	}
	if want <= 0.01 {
		return 0.0
	}

	remaining := want
	actual := 0.0
	for _, status := range []string{"prisoner", "slave"} {
		for i := range holder.Captives {
			if remaining <= 0.001 {
				break
			}
			c := &holder.Captives[i]
			if c.OriginID != originID || c.Kind != "civilian" || c.Status != status || c.AmountK <= 0.001 {
				continue
			}
			take := math.Min(c.AmountK, remaining)
			c.AmountK = RoundTo(math.Max(0.0, c.AmountK-take), 3)
			if status == "slave" {
				fromSlaves := math.Min(take, math.Max(0.0, holder.Slaves))
				holder.Slaves = math.Max(0.0, holder.Slaves-fromSlaves)
				actual += fromSlaves
			} else {
				actual += take
			}
			remaining -= take
		}
	}
	w.SyncCaptiveMaps()

	if origin := w.Nations[originID]; origin != nil && origin.Alive && actual > 0.0 {
		origin.Smallholders += actual
	}
	return RoundTo(actual, 2)
}

// EnslaveHeldPrisoners converts all currently held prisoners of nationID into foreign slaves,
// ending prisoner upkeep immediately but swelling nation.Slaves and sparking foreign slave restiveness.
func (w *WorldState) EnslaveHeldPrisoners(nationID string) (int, float64) {
	nation := w.Nations[nationID]
	if nation == nil {
		return 0, 0.0
	}
	mil := 0
	civK := 0.0
	for i := range nation.Captives {
		c := &nation.Captives[i]
		if c.Status != "prisoner" {
			continue
		}
		if c.Kind == "military" && c.Count > 0 {
			mil += c.Count
			nation.Slaves += float64(c.Count) / 1000.0
			c.Status = "slave"
			c.YearsHeld = 0
			c.ForeignRestiveYears = ForeignSlaveRestYears
		} else if c.Kind == "civilian" && c.AmountK > 0.01 {
			civK += c.AmountK
			nation.Slaves += c.AmountK
			c.Status = "slave"
			c.YearsHeld = 0
			c.ForeignRestiveYears = ForeignSlaveRestYears
		}
	}
	totalAddedK := float64(mil)/1000.0 + civK
	if totalAddedK > 0 {
		shock := math.Min(18.0, (totalAddedK/math.Max(20.0, nation.Slaves))*110.0+(float64(mil)/1000.0)*1.2+civK*0.45)
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest+shock, 0.0, 100.0)
	}
	w.SyncCaptiveMaps()
	return mil, RoundTo(civK, 2)
}

// FreeEligiblePrisoners frees and resettles prisoners held for >= MinPrisonerFreeYears (2 years)
// into nationID's civilian population. Newly freed foreign captives introduce civilian unhappiness.
func (w *WorldState) FreeEligiblePrisoners(nationID string) (int, float64, float64) {
	nation := w.Nations[nationID]
	if nation == nil {
		return 0, 0.0, 0.0
	}
	mil := 0
	civK := 0.0
	freedByOrigin := make(map[string]float64)
	kept := nation.Captives[:0]
	for _, c := range nation.Captives {
		if c.Status == "prisoner" && c.YearsHeld >= MinPrisonerFreeYears {
			if c.Kind == "military" && c.Count > 0 {
				mil += c.Count
				freedByOrigin[c.OriginID] += float64(c.Count) / 1000.0
				continue
			}
			if c.Kind == "civilian" && c.AmountK > 0.01 {
				civK += c.AmountK
				freedByOrigin[c.OriginID] += c.AmountK
				continue
			}
		}
		kept = append(kept, c)
	}
	nation.Captives = kept
	freedK := float64(mil)/1000.0 + civK
	if freedK <= 0.001 {
		return 0, 0.0, 0.0
	}
	nation.Smallholders += freedK * 0.55
	nation.UrbanFree += freedK * 0.45
	for _, origID := range w.OrderedNationIDs() {
		if amt := freedByOrigin[origID]; amt > 0.01 {
			if orig := w.Nations[origID]; orig != nil {
				nation.Religion.BlendForeignPopulation(orig.Religion.StateReligionID, amt, nation.TotalPopulation())
			}
		}
	}
	// Unhappiness from integrating newly freed foreign captives (scales smoothly with share of populace)
	share := freedK / math.Max(15.0, nation.FreePopulation())
	stabHit := RoundTo(Clamp(0.2+share*55.0, 0.2, 12.0), 1)
	nation.Stability = Clamp(nation.Stability-stabHit, 0.0, 100.0)
	nation.AssimilationUnrest = Clamp(nation.AssimilationUnrest+stabHit*1.25, 0.0, 25.0)
	w.SyncCaptiveMaps()
	return mil, RoundTo(civK, 2), stabHit
}

// ManumitEligibleForeignSlaves frees up to fraction (0..1) of foreign slaves held >= MinSlaveManumitYears (3 years)
// into nationID's civilian population. Requires SlaveryPolicy == "restrict_manumit".
func (w *WorldState) ManumitEligibleForeignSlaves(nationID string, fraction float64) (float64, float64) {
	nation := w.Nations[nationID]
	if nation == nil || nation.Policy.SlaveryPolicy != "restrict_manumit" || fraction <= 0 {
		return 0.0, 0.0
	}
	fraction = Clamp(fraction, 0.0, 1.0)
	freedK := 0.0
	freedByOrigin := make(map[string]float64)
	kept := nation.Captives[:0]
	for _, c := range nation.Captives {
		if c.Status == "slave" && c.YearsHeld >= MinSlaveManumitYears {
			if c.Kind == "military" && c.Count > 0 {
				freeCnt := int(math.Round(float64(c.Count) * fraction))
				if fraction >= 0.999 || freeCnt >= c.Count {
					freeCnt = c.Count
				}
				if freeCnt > 0 {
					amtK := math.Min(float64(freeCnt)/1000.0, math.Max(0.0, nation.Slaves))
					nation.Slaves = math.Max(0.0, nation.Slaves-amtK)
					freedK += amtK
					freedByOrigin[c.OriginID] += amtK
					c.Count -= freeCnt
				}
				if c.Count > 0 {
					kept = append(kept, c)
				}
				continue
			}
			if c.Kind == "civilian" && c.AmountK > 0.01 {
				freeAmt := RoundTo(c.AmountK*fraction, 3)
				if fraction >= 0.999 || freeAmt >= c.AmountK-0.01 {
					freeAmt = c.AmountK
				}
				if freeAmt > 0.005 {
					amtK := math.Min(freeAmt, math.Max(0.0, nation.Slaves))
					nation.Slaves = math.Max(0.0, nation.Slaves-amtK)
					freedK += amtK
					freedByOrigin[c.OriginID] += amtK
					c.AmountK = RoundTo(math.Max(0.0, c.AmountK-freeAmt), 3)
				}
				if c.AmountK > 0.01 {
					kept = append(kept, c)
				}
				continue
			}
		}
		kept = append(kept, c)
	}
	nation.Captives = kept
	if freedK <= 0.005 {
		w.SyncCaptiveMaps()
		return 0.0, 0.0
	}
	nation.Smallholders += freedK * 0.45
	nation.UrbanFree += freedK * 0.55
	for _, origID := range w.OrderedNationIDs() {
		if amt := freedByOrigin[origID]; amt > 0.01 {
			if orig := w.Nations[origID]; orig != nil {
				nation.Religion.BlendForeignPopulation(orig.Religion.StateReligionID, amt, nation.TotalPopulation())
			}
		}
	}
	share := freedK / math.Max(15.0, nation.FreePopulation())
	stabHit := RoundTo(Clamp(0.2+share*48.0, 0.2, 10.0), 1)
	nation.Stability = Clamp(nation.Stability-stabHit, 0.0, 100.0)
	nation.AssimilationUnrest = Clamp(nation.AssimilationUnrest+stabHit*1.1, 0.0, 25.0)
	w.SyncCaptiveMaps()
	return RoundTo(freedK, 2), stabHit
}

// ReturnedPrisoners summarizes prisoners returned on both sides of a treaty.
type ReturnedPrisoners struct {
	MilToA     int
	MilToAArm  int
	MilToACiv  int
	MilToB     int
	MilToBArm  int
	MilToBCiv  int
	CivToA     float64
	CivToB     float64
	PriestsToA int
	PriestsToB int
}

// ReturnAllPrisonersBetween returns all military, civilian, and priest captives held on both sides between aID and bID.
func (w *WorldState) ReturnAllPrisonersBetween(aID, bID string) ReturnedPrisoners {
	milA, armA, civAFromMil := w.ReleaseMilitaryPrisonersDetailed(bID, aID, -1)
	milB, armB, civBFromMil := w.ReleaseMilitaryPrisonersDetailed(aID, bID, -1)
	return ReturnedPrisoners{
		MilToA:     milA,
		MilToAArm:  armA,
		MilToACiv:  civAFromMil,
		MilToB:     milB,
		MilToBArm:  armB,
		MilToBCiv:  civBFromMil,
		CivToA:     w.ReleaseCivilianCaptives(bID, aID, -1),
		CivToB:     w.ReleaseCivilianCaptives(aID, bID, -1),
		PriestsToA: w.ReleaseCapturedPriests(bID, aID, -1),
		PriestsToB: w.ReleaseCapturedPriests(aID, bID, -1),
	}
}

// SetRelation sets symmetric diplomatic relations clamped to [-100, 100].
func (w *WorldState) SetRelation(a, b string, val int) int {
	v := Clamp(val, -100, 100)
	if w.Relations[a] == nil {
		w.Relations[a] = make(map[string]int)
	}
	if w.Relations[b] == nil {
		w.Relations[b] = make(map[string]int)
	}
	w.Relations[a][b] = v
	w.Relations[b][a] = v
	return v
}

// AdjustRelation shifts symmetric diplomatic relations by delta, clamped to [-100, 100].
func (w *WorldState) AdjustRelation(a, b string, delta int) int {
	return w.SetRelation(a, b, w.Relations[a][b]+delta)
}

// ReconcileCampaignForces ensures active campaigns never involve dead/non-warring realms,
// never commit more total troops or ships than a realm actually possesses (e.g. after plagues,
// uprisings, storms, desertion, sabotage, or simultaneous battles), and never leave any
// ruler_location orphaned pointing to a removed campaign.
func (w *WorldState) ReconcileCampaignForces() {
	defer w.trimReturningArmies()
	// 1. Remove campaigns whose realms are dead or no longer at war.
	kept := make([]*Campaign, 0, len(w.Campaigns))
	for _, c := range w.Campaigns {
		atk := w.Nations[c.AttackerID]
		dfn := w.Nations[c.DefenderID]
		if atk == nil || dfn == nil || !atk.Alive || !dfn.Alive || !w.AtWar(atk.ID, dfn.ID) {
			w.rulerComesHome(c)
			continue
		}
		kept = append(kept, c)
	}
	w.Campaigns = kept

	// 2. Cap combined committed troops, cavalry, chariots, and fleet per attacker to actual nation strengths.
	for nid, atk := range w.AllNations() {
		atk.FastCavalry = max(0, atk.FastCavalry)
		atk.Chariots = max(0, atk.Chariots)
		var camps []*Campaign
		totalTroops := 0
		totalFleet := 0
		totalCav := 0
		totalChariots := 0
		for _, c := range w.Campaigns {
			if c.AttackerID == nid {
				c.CavalryCommitted = max(0, c.CavalryCommitted)
				c.ChariotsCommitted = max(0, c.ChariotsCommitted)
				camps = append(camps, c)
				totalTroops += c.TroopsCommitted
				totalFleet += c.FleetCommitted
				totalCav += c.CavalryCommitted
				totalChariots += c.ChariotsCommitted
			}
		}
		if len(camps) == 0 {
			continue
		}

		if totalTroops > atk.StandingTroops {
			remaining := max(0, atk.StandingTroops)
			for i, c := range camps {
				if remaining <= 0 || totalTroops <= 0 {
					c.TroopsCommitted = 0
					continue
				}
				if i == len(camps)-1 {
					c.TroopsCommitted = min(c.TroopsCommitted, remaining)
				} else {
					scaled := int(float64(c.TroopsCommitted) * float64(atk.StandingTroops) / float64(totalTroops))
					c.TroopsCommitted = min(scaled, remaining)
				}
				remaining -= c.TroopsCommitted
			}
		}

		if totalFleet > atk.Fleet {
			remaining := max(0, atk.Fleet)
			for i, c := range camps {
				if remaining <= 0 || totalFleet <= 0 {
					c.FleetCommitted = 0
					continue
				}
				if i == len(camps)-1 {
					c.FleetCommitted = min(c.FleetCommitted, remaining)
				} else {
					scaled := int(float64(c.FleetCommitted) * float64(atk.Fleet) / float64(totalFleet))
					c.FleetCommitted = min(scaled, remaining)
				}
				remaining -= c.FleetCommitted
			}
		}

		if totalCav > atk.FastCavalry {
			remaining := max(0, atk.FastCavalry)
			for i, c := range camps {
				if remaining <= 0 || totalCav <= 0 {
					c.CavalryCommitted = 0
					continue
				}
				if i == len(camps)-1 {
					c.CavalryCommitted = min(c.CavalryCommitted, remaining)
				} else {
					scaled := int(float64(c.CavalryCommitted) * float64(atk.FastCavalry) / float64(totalCav))
					c.CavalryCommitted = min(scaled, remaining)
				}
				remaining -= c.CavalryCommitted
			}
		}

		if totalChariots > atk.Chariots {
			remaining := max(0, atk.Chariots)
			for i, c := range camps {
				if remaining <= 0 || totalChariots <= 0 {
					c.ChariotsCommitted = 0
					continue
				}
				if i == len(camps)-1 {
					c.ChariotsCommitted = min(c.ChariotsCommitted, remaining)
				} else {
					scaled := int(float64(c.ChariotsCommitted) * float64(atk.Chariots) / float64(totalChariots))
					c.ChariotsCommitted = min(scaled, remaining)
				}
				remaining -= c.ChariotsCommitted
			}
		}
	}

	// 3. Dissolve campaigns that fell below minimum viable strength (< 500 troops).
	kept = w.Campaigns[:0]
	for _, c := range w.Campaigns {
		if c.TroopsCommitted < 500 {
			w.rulerComesHome(c)
			continue
		}
		kept = append(kept, c)
	}
	w.Campaigns = kept

	// 4. Safety check: never leave any nation's RulerLocation pointing at a nonexistent campaign.
	for nid, n := range w.AllNations() {
		if n.RulerLocation == "capital" || n.RulerLocation == "returning" {
			continue
		}
		found := false
		for _, c := range w.Campaigns {
			if c.ID == n.RulerLocation && c.AttackerID == nid {
				found = true
				break
			}
		}
		if !found {
			n.RulerLocation = "capital"
		}
	}
}

// CleanupCollapsedNation removes all diplomatic ties, wars, truces, tributes, and campaigns
// referencing a realm that has collapsed, and resets any affected ruler locations.
// DissolveNation ends a realm as a power: it is marked dead, everyone it held captive goes free,
// and its wars, pacts, tributes and truces are cleared.
func (w *WorldState) DissolveNation(nid string) {
	nation := w.Nations[nid]
	if nation == nil {
		return
	}
	nation.Alive = false
	heldFrom := func(inner map[string]int) []string {
		ids := make([]string, 0, len(inner))
		for oid := range inner {
			ids = append(ids, oid)
		}
		slices.Sort(ids)
		return ids
	}
	if inner, ok := w.MilitaryPrisoners[nid]; ok {
		for _, oid := range heldFrom(inner) {
			w.ReleaseMilitaryPrisoners(nid, oid, -1)
		}
	}
	if inner, ok := w.CivilianCaptives[nid]; ok {
		ids := make([]string, 0, len(inner))
		for oid := range inner {
			ids = append(ids, oid)
		}
		slices.Sort(ids)
		for _, oid := range ids {
			w.ReleaseCivilianCaptives(nid, oid, -1)
		}
	}
	if inner, ok := w.CapturedPriests[nid]; ok {
		for _, oid := range heldFrom(inner) {
			w.ReleaseCapturedPriests(nid, oid, -1)
		}
	}
	w.CleanupCollapsedNation(nid)
}

func (w *WorldState) CleanupCollapsedNation(nid string) {
	containsNID := func(p NationPair) bool { return p[0] == nid || p[1] == nid }
	w.Wars = slices.DeleteFunc(w.Wars, containsNID)
	w.TradePacts = slices.DeleteFunc(w.TradePacts, containsNID)
	w.Alliances = slices.DeleteFunc(w.Alliances, containsNID)

	for tribID, info := range w.Tributes {
		if tribID == nid || info.Overlord == nid {
			delete(w.Tributes, tribID)
		}
	}
	for _, otherID := range w.OrderedNationIDs() {
		if otherID == nid {
			continue
		}
		key := w.TruceKey(nid, otherID)
		delete(w.Truces, key)
		delete(w.UnderminedAlliances, key)
	}
	w.ReconcileCampaignForces()
}
