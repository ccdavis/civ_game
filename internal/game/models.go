package game

import (
	"iter"
	"math"
	"slices"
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
	Name       string  `json:"name"`
	Competence int     `json:"competence"` // 1..10
	Loyalty    float64 `json:"loyalty"`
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

	Capital float64 `json:"capital"` // 10..160
	Waste   float64 `json:"waste"`   // Cumulative abandoned/decayed capital

	LastProduction  float64 `json:"last_production"`
	LastMaintenance float64 `json:"last_maintenance"`
	LastSurplus     float64 `json:"last_surplus"`
	CrisisType      string  `json:"crisis_type"`    // none, maintenance, depletion
	CollapseStage   int     `json:"collapse_stage"` // 0..5
	CrisisStreak    int     `json:"crisis_streak"`
}

// PolicyState tracks a realm's domestic policy levers.
type PolicyState struct {
	TaxLevel      string `json:"tax_level"`      // low, moderate, heavy, punitive
	LandPolicy    string `json:"land_policy"`    // favor_smallholders, balanced, favor_estates, fallow_restoration
	CapitalStance string `json:"capital_stance"` // expand, maintain, retrench
	TechPatronage string `json:"tech_patronage"` // none, modest, generous
	SlaveryPolicy string `json:"slavery_policy"` // expand_slavery, status_quo, restrict_manumit
	CoinPolicy    string `json:"coin_policy"`    // sound_coin, mild_debase, heavy_debase
}

// Campaign represents an active military expedition.
type Campaign struct {
	ID              string  `json:"id"`
	AttackerID      string  `json:"attacker_id"`
	DefenderID      string  `json:"defender_id"`
	Objective       string  `json:"objective"` // raid, conquer_border, besiege_capital, naval_raid
	TroopsCommitted int     `json:"troops_committed"`
	FleetCommitted  int     `json:"fleet_committed"`
	DistanceYears   int     `json:"distance_years"` // 1 = adjacent border, 2 = distant/overseas
	Terrain         string  `json:"terrain"`        // plain, hills, pass, river, coastal, siege
	GeneralName     string  `json:"general_name"`
	RulerPresent    bool    `json:"ruler_present"`
	TurnsActive     int     `json:"turns_active"`
	Progress        float64 `json:"progress"`
	SupplyLevel     float64 `json:"supply_level"`
	ReturningHome   bool    `json:"returning_home"`
	SurpriseAttack  bool    `json:"surprise_attack"`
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
}

// Nation represents one of the seven civilizations of Kalyria.
type Nation struct {
	NationIdentity
	NationTraits

	// Population in thousands
	Smallholders float64 `json:"smallholders"`
	UrbanFree    float64 `json:"urban_free"`
	Slaves       float64 `json:"slaves"`
	EstateShare  float64 `json:"estate_share"` // 0.05..0.75

	// Economy
	Monetization float64 `json:"monetization"` // 0.10..0.85
	Treasury     float64 `json:"treasury"`
	CoinPurity   float64 `json:"coin_purity"` // 0.40..1.00
	GrainStores  float64 `json:"grain_stores"`
	Provinces    int     `json:"provinces"`

	// Military
	DoctrineID      string  `json:"doctrine_id"`
	StandingTroops  int     `json:"standing_troops"`
	Fleet           int     `json:"fleet"`
	ArmyTraining    float64 `json:"army_training"`  // 20..100
	Fortifications  float64 `json:"fortifications"` // 10..100
	General         General `json:"general"`
	Deputy          Deputy  `json:"deputy"`
	ReformTargetID  *string `json:"reform_target_id"`
	ReformYearsLeft int     `json:"reform_years_left"`

	// Social & political
	Stability   float64 `json:"stability"`
	SlaveUnrest float64 `json:"slave_unrest"`
	Prestige    float64 `json:"prestige"`

	// Sub-states
	Greer  GreerState  `json:"greer"`
	Tech   TechState   `json:"tech"`
	Policy PolicyState `json:"policy"`

	// Ruler whereabouts: "capital", "returning", or campaign.ID
	RulerLocation string `json:"ruler_location"`
	Alive         bool   `json:"alive"`

	// Last year summary deltas
	LastCoinNet    float64 `json:"last_coin_net"`
	LastGrainNet   float64 `json:"last_grain_net"`
	LastWeather    string  `json:"last_weather"`
	PlagueCooldown int     `json:"plague_cooldown"`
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

func (n *Nation) GranaryCapacity() float64 {
	return math.Max(40.0, n.Greer.Capital*3.0+float64(n.Tech.Civic)*25.0+float64(n.Provinces)*18.0)
}

func (n *Nation) MaxLevyPool(doc MilitaryDoctrine) int {
	citizenBase := n.Smallholders*120.0 + n.UrbanFree*75.0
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

// BattleEvent represents an impending confrontation between two realms.
type BattleEvent struct {
	CampaignID           string
	AttackerID           string
	DefenderID           string
	Terrain              string
	AttackerTroops       int
	DefenderTroops       int
	AttackerFleet        int
	DefenderFleet        int
	IsPlayerInvolved     bool
	PlayerSide           string // "attacker", "defender", or ""
	PlayerAlreadyPresent bool
	Complicated          bool
	Description          string
	IsSurpriseAttack     bool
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
	TurnActionsUsed     []string                      `json:"turn_actions_used"`
	Campaigns           []*Campaign                   `json:"campaigns"`
	Chronicle           []string                      `json:"chronicle"`
	RNGSeed             int64                         `json:"rng_seed"`
	NextCampaignNum     int                           `json:"next_campaign_num"`
	GameOver            bool                          `json:"game_over"`
	EndlessMode         bool                          `json:"endless_mode"`
}

// Normalize ensures all maps and slices are non-nil after loading legacy JSON saves.
func (w *WorldState) Normalize() {
	if w.Nations == nil {
		w.Nations = make(map[string]*Nation)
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
	for _, n := range w.Nations {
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
	}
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

func (w *WorldState) AddMilitaryPrisoners(holderID, originID string, count int) {
	if count <= 0 || holderID == originID {
		return
	}
	inner, ok := w.MilitaryPrisoners[holderID]
	if !ok {
		inner = make(map[string]int)
		w.MilitaryPrisoners[holderID] = inner
	}
	inner[originID] += count
}

func (w *WorldState) AddCivilianCaptives(holderID, originID string, amountK float64) {
	if amountK <= 0.0 || holderID == originID {
		return
	}
	inner, ok := w.CivilianCaptives[holderID]
	if !ok {
		inner = make(map[string]float64)
		w.CivilianCaptives[holderID] = inner
	}
	inner[originID] = RoundTo(inner[originID]+amountK, 3)
}

// ReleaseMilitaryPrisoners releases up to count (or all if count < 0) military prisoners held by holderID back to originID.
func (w *WorldState) ReleaseMilitaryPrisoners(holderID, originID string, count int) int {
	held := w.GetMilitaryPrisoners(holderID, originID)
	if held <= 0 {
		return 0
	}
	toRelease := held
	if count >= 0 {
		toRelease = Clamp(count, 0, held)
	}
	if toRelease <= 0 {
		return 0
	}
	rem := held - toRelease
	if rem > 0 {
		w.MilitaryPrisoners[holderID][originID] = rem
	} else {
		delete(w.MilitaryPrisoners[holderID], originID)
		if len(w.MilitaryPrisoners[holderID]) == 0 {
			delete(w.MilitaryPrisoners, holderID)
		}
	}
	if origin := w.Nations[originID]; origin != nil && origin.Alive {
		origin.StandingTroops += toRelease
	}
	return toRelease
}

// ReleaseCivilianCaptives releases up to amountK (or all if amountK < 0) civilian captives held by holderID back to originID.
func (w *WorldState) ReleaseCivilianCaptives(holderID, originID string, amountK float64) float64 {
	held := w.GetCivilianCaptives(holderID, originID)
	if held <= 0.0 {
		return 0.0
	}
	toRelease := held
	if amountK >= 0.0 {
		toRelease = Clamp(amountK, 0.0, held)
	}
	if toRelease <= 0.0 {
		return 0.0
	}
	rem := RoundTo(math.Max(0.0, held-toRelease), 3)
	if rem > 0.01 {
		w.CivilianCaptives[holderID][originID] = rem
	} else {
		delete(w.CivilianCaptives[holderID], originID)
		if len(w.CivilianCaptives[holderID]) == 0 {
			delete(w.CivilianCaptives, holderID)
		}
	}
	holder := w.Nations[holderID]
	origin := w.Nations[originID]
	actual := toRelease
	if holder != nil {
		actual = math.Min(toRelease, math.Max(0.0, holder.Slaves))
		holder.Slaves = math.Max(0.0, holder.Slaves-actual)
	}
	if origin != nil && origin.Alive && actual > 0.0 {
		origin.Smallholders += actual
	}
	return RoundTo(actual, 2)
}

// ReturnedPrisoners summarizes prisoners returned on both sides of a treaty.
type ReturnedPrisoners struct {
	MilToA int
	MilToB int
	CivToA float64
	CivToB float64
}

// ReturnAllPrisonersBetween returns all military and civilian prisoners held on both sides between aID and bID.
func (w *WorldState) ReturnAllPrisonersBetween(aID, bID string) ReturnedPrisoners {
	return ReturnedPrisoners{
		MilToA: w.ReleaseMilitaryPrisoners(bID, aID, -1),
		MilToB: w.ReleaseMilitaryPrisoners(aID, bID, -1),
		CivToA: w.ReleaseCivilianCaptives(bID, aID, -1),
		CivToB: w.ReleaseCivilianCaptives(aID, bID, -1),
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
	// 1. Remove campaigns whose realms are dead or no longer at war.
	kept := make([]*Campaign, 0, len(w.Campaigns))
	for _, c := range w.Campaigns {
		atk := w.Nations[c.AttackerID]
		dfn := w.Nations[c.DefenderID]
		if atk == nil || dfn == nil || !atk.Alive || !dfn.Alive || !w.AtWar(atk.ID, dfn.ID) {
			if atk != nil && atk.RulerLocation == c.ID {
				atk.RulerLocation = "capital"
			}
			continue
		}
		kept = append(kept, c)
	}
	w.Campaigns = kept

	// 2. Cap combined committed troops and fleet per attacker to actual StandingTroops and Fleet.
	for nid, atk := range w.AllNations() {
		var camps []*Campaign
		totalTroops := 0
		totalFleet := 0
		for _, c := range w.Campaigns {
			if c.AttackerID == nid {
				camps = append(camps, c)
				totalTroops += c.TroopsCommitted
				totalFleet += c.FleetCommitted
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
	}

	// 3. Dissolve campaigns that fell below minimum viable strength (< 500 troops).
	kept = w.Campaigns[:0]
	for _, c := range w.Campaigns {
		if c.TroopsCommitted < 500 {
			if atk := w.Nations[c.AttackerID]; atk != nil && atk.RulerLocation == c.ID {
				if c.DistanceYears <= 1 || c.ReturningHome {
					atk.RulerLocation = "capital"
				} else {
					atk.RulerLocation = "returning"
				}
			}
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
