package game

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// TacticMeta describes a tactical battle option.
type TacticMeta struct {
	ID   string
	Name string
	Desc string
	Hint string
}

// TacticOrder defines the canonical display order of battle tactics.
var TacticOrder = []string{
	"phalanx_push",
	"flank_cavalry",
	"skirmish_harass",
	"shield_wall",
	"feigned_retreat",
	"orderly_withdraw",
}

// CombatTactics lists the five active (non-withdrawal) combat tactics.
var CombatTactics = []string{
	"phalanx_push",
	"flank_cavalry",
	"skirmish_harass",
	"shield_wall",
	"feigned_retreat",
}

// Tactics maps tactic IDs to their display metadata.
var Tactics = map[string]TacticMeta{
	"phalanx_push": {
		ID:   "phalanx_push",
		Name: "Advance Heavy Line",
		Desc: "Drive forward in close order with heavy spearmen; formidable for Spartan, Roman, and Macedonian lines.",
		Hint: "Strong vs Skirmish | Weak vs Flanking & Feigned Retreat",
	},
	"flank_cavalry": {
		ID:   "flank_cavalry",
		Name: "Flanking Envelopment",
		Desc: "Turn the enemy wings with horsemen and swift detachments; ruinous on open plains.",
		Hint: "Strong vs Heavy Line & Skirmish | Weak vs Defensive Anchor",
	},
	"skirmish_harass": {
		ID:   "skirmish_harass",
		Name: "Skirmish & Missile Volley",
		Desc: "Gall the enemy ranks with arrows, javelins, and sling-stones to loosen their formation.",
		Hint: "Strong vs Defensive Anchor | Weak vs Heavy Line & Flanking",
	},
	"shield_wall": {
		ID:   "shield_wall",
		Name: "Defensive Anchor & Entrench",
		Desc: "Lock shields and hold fast to cut losses (-25%); commanding in defiles, hills, and river fords.",
		Hint: "Strong vs Flanking, Heavy Line & Ambush | Weak vs Skirmish",
	},
	"feigned_retreat": {
		ID:   "feigned_retreat",
		Name: "Feigned Retreat & Ambush",
		Desc: "Give ground in seeming flight to draw the foe into a trap; decisive for well-drilled troops (>=62), perilous when morale wavers.",
		Hint: "Strong vs Heavy Line & Flanking | Weak vs Defensive Anchor",
	},
	"orderly_withdraw": {
		ID:   "orderly_withdraw",
		Name: "Orderly Withdrawal",
		Desc: "Break off battle in good order to preserve the host for another season.",
		Hint: "Cedes the field immediately with light casualties",
	},
	"irregular_ambush": {
		ID:   "irregular_ambush",
		Name: "Local Ambush & Swarm",
		Desc: "Waylay enemy columns from woods, hollow lanes, and rooftops without risking a close-order line.",
		Hint: "Strong vs Heavy Line & Flanking | Weak vs Skirmish, Shield Wall & Feigned Retreat",
	},
	"chariot_shock": {
		ID:   "chariot_shock",
		Name: "War-Chariot Shock Charge",
		Desc: "Hurl scythed or noble war-chariots across level ground to shatter dense enemy formations; ruinous on dry plains, crippled by mud, hills, or missile screens.",
		Hint: "Shatters Heavy Line Cohesion on Plains | Countered by Skirmishers, Hills & Mud",
	},
}

// MilitiaTacticOrder defines the tactics available to a militia-dominated force (no skilled formations/entrenching).
var MilitiaTacticOrder = []string{
	"skirmish_harass",
	"irregular_ambush",
	"orderly_withdraw",
}

// MilitiaCombatTactics lists the active (non-withdrawal) tactics available to a militia-dominated force.
var MilitiaCombatTactics = []string{
	"skirmish_harass",
	"irregular_ambush",
}

type tacticPair struct {
	mine  string
	enemy string
}

// TacticMatchups encodes the rock-paper-scissors combat modifiers.
var TacticMatchups = map[tacticPair]float64{
	{"phalanx_push", "skirmish_harass"}:     0.14,
	{"phalanx_push", "feigned_retreat"}:     -0.18,
	{"phalanx_push", "flank_cavalry"}:       -0.12,
	{"phalanx_push", "irregular_ambush"}:    -0.06,
	{"flank_cavalry", "phalanx_push"}:       0.16,
	{"flank_cavalry", "skirmish_harass"}:    0.15,
	{"flank_cavalry", "shield_wall"}:        -0.14,
	{"flank_cavalry", "irregular_ambush"}:   -0.04,
	{"skirmish_harass", "shield_wall"}:      0.12,
	{"skirmish_harass", "phalanx_push"}:     -0.10,
	{"skirmish_harass", "flank_cavalry"}:    -0.14,
	{"skirmish_harass", "irregular_ambush"}: 0.12,
	{"shield_wall", "flank_cavalry"}:        0.16,
	{"shield_wall", "phalanx_push"}:         0.08,
	{"shield_wall", "feigned_retreat"}:      0.14,
	{"shield_wall", "irregular_ambush"}:     0.10,
	{"feigned_retreat", "phalanx_push"}:     0.22,
	{"feigned_retreat", "flank_cavalry"}:    0.12,
	{"feigned_retreat", "shield_wall"}:      -0.16,
	{"feigned_retreat", "irregular_ambush"}: 0.14,
	{"irregular_ambush", "phalanx_push"}:    0.10,
	{"irregular_ambush", "flank_cavalry"}:   0.06,
	{"irregular_ambush", "skirmish_harass"}: -0.10,
	{"irregular_ambush", "shield_wall"}:     -0.08,
	{"irregular_ambush", "feigned_retreat"}: -0.12,
	{"chariot_shock", "phalanx_push"}:       0.24,
	{"phalanx_push", "chariot_shock"}:       -0.20,
	{"chariot_shock", "flank_cavalry"}:      0.08,
	{"flank_cavalry", "chariot_shock"}:      -0.06,
	{"chariot_shock", "skirmish_harass"}:    -0.22,
	{"skirmish_harass", "chariot_shock"}:    0.20,
	{"chariot_shock", "irregular_ambush"}:   -0.18,
	{"irregular_ambush", "chariot_shock"}:   0.16,
	{"chariot_shock", "feigned_retreat"}:    -0.12,
	{"feigned_retreat", "chariot_shock"}:    0.12,
	{"chariot_shock", "shield_wall"}:        -0.06,
	{"shield_wall", "chariot_shock"}:        0.06,
}

// BattleSideState holds live state for one army during a multi-round battle.
type BattleSideState struct {
	NationID             string
	Name                 string
	DoctrineID           string
	Troops               int
	InitialTroops        int
	RegularTroops        int
	MilitiaTroops        int
	Sick                 int // laid up this round, and not counted in Troops
	MilitiaTraining      float64
	MilitiaEffectiveness float64
	FastCavalry          int
	Chariots             int
	Fleet                int
	Morale               float64
	Cohesion             float64
	Fatigue              float64
	SkirmishRounds       int
	Training             float64
	CommanderSkill       int
	CommanderTrait       string
	CommanderName        string
	RulerCommanding      bool
	Fortifications       float64
	Supply               float64
	Terrain              string
	Weather              string
	IsDefender           bool // the defending side, or in a meeting engagement the second army
}

func isMuddyWeather(weather string) bool {
	switch weather {
	case "Heavy Floods", "Tempestuous Seas", "Stormy", "Bountiful Rains":
		return true
	default:
		return false
	}
}

func isHotWeather(weather string) bool {
	switch weather {
	case "Severe Drought", "Dry Spell", "Drought":
		return true
	default:
		return false
	}
}

func muddyWeatherPhrase(weather string) string {
	switch weather {
	case "Heavy Floods":
		return "in heavy floods"
	case "Tempestuous Seas":
		return "in tempestuous squalls"
	case "Bountiful Rains":
		return "in heavy rain"
	default:
		return "in stormy weather"
	}
}

func hotWeatherPhrase(weather string) string {
	switch weather {
	case "Severe Drought":
		return "Under severe drought"
	case "Dry Spell":
		return "Under this dry spell"
	default:
		return "Under drought heat"
	}
}

func effectiveCohesion(side BattleSideState) float64 {
	if side.Cohesion <= 0 {
		return 100.0
	}
	return Clamp(side.Cohesion, 10.0, 100.0)
}

// CanUseChariotShock reports whether this side can launch a war-chariot shock charge on this ground.
func CanUseChariotShock(side BattleSideState) bool {
	return !side.IsMilitiaForce() && side.Chariots >= 5 && side.Terrain != "pass" && side.Terrain != "siege"
}

// IsMilitiaForce reports whether this side is composed predominantly of irregular home-defense militia
// (which cannot execute disciplined formations like phalanx_push, shield_wall, flank_cavalry, or feigned_retreat).
func (b BattleSideState) IsMilitiaForce() bool {
	return b.MilitiaTroops > 0 && b.MilitiaTroops > b.RegularTroops
}

// AllowedTacticsForSide returns the legal tactic IDs for a side (restricting militia forces to irregular tactics,
// and unlocking chariot_shock when a regular army brings at least 5 war-chariots onto open ground).
func AllowedTacticsForSide(side BattleSideState) []string {
	if side.IsMilitiaForce() {
		return MilitiaTacticOrder
	}
	if CanUseChariotShock(side) {
		return []string{
			"phalanx_push",
			"flank_cavalry",
			"skirmish_harass",
			"shield_wall",
			"feigned_retreat",
			"chariot_shock",
			"orderly_withdraw",
		}
	}
	return TacticOrder
}

// AllowedCombatTacticsForSide returns the legal active combat tactic IDs for a side.
func AllowedCombatTacticsForSide(side BattleSideState) []string {
	if side.IsMilitiaForce() {
		return MilitiaCombatTactics
	}
	if CanUseChariotShock(side) {
		return []string{
			"phalanx_push",
			"flank_cavalry",
			"skirmish_harass",
			"shield_wall",
			"feigned_retreat",
			"chariot_shock",
		}
	}
	return CombatTactics
}

// BattleRoundReport records one round of tactical combat.
type BattleRoundReport struct {
	RoundNum                  int
	AttackerTactic            string
	DefenderTactic            string
	AttackerCasualties        int
	DefenderCasualties        int
	AttackerMorale            float64
	DefenderMorale            float64
	CommanderControlledPlayer bool
	Narrative                 string
	AttackerCaptured          int
	DefenderCaptured          int

	// The round as a count of heads. Ready is who stood in the ranks when it began. Lost is everyone
	// gone from them by its end, whether fallen, captured, surrendered or scattered in a rout.
	AttackerReady, DefenderReady         int
	AttackerLost, DefenderLost           int
	AttackerMoraleWas, DefenderMoraleWas float64
	Edge                                 string // who had the better of it: "attacker", "defender" or ""
}

// BattleResult summarizes the full outcome of a battle.
type BattleResult struct {
	AttackerID              string
	DefenderID              string
	Terrain                 string
	WinnerSide              string // "attacker", "defender", "draw"
	AttackerLosses          int
	DefenderLosses          int
	DefenderMilitiaInitial  int
	DefenderMilitiaLosses   int
	DefenderMilitiaCaptured int
	AttackerCavalryLosses   int
	DefenderCavalryLosses   int
	AttackerChariotLosses   int
	DefenderChariotLosses   int
	AttackerFleetLosses     int
	DefenderFleetLosses     int
	Weather                 string
	RoundsFought            int
	PlayerVisitedLate       bool
	RoundReports            []BattleRoundReport
	Summary                 string
	NavalReport             string
	ModifiersSummary        string
	OverwhelmingVictory     bool
	AttackerCaptured        int
	DefenderCaptured        int
	IsMeetingEngagement     bool
	AttackerVeteranBonus    float64
	DefenderVeteranBonus    float64
	AttackerInitial         int // as the battle began, militia included
	DefenderInitial         int
	AttackerSick            int // missed the first round
	DefenderSick            int
}

// TacticChooserFn selects a tactic for the player during a tactical battle round.
type TacticChooserFn func(me, enemy BattleSideState, terrain string, roundNum int, prevReports []BattleRoundReport) string

// PreBattleBriefFn displays battle modifiers and naval clash report before Round 1 tactics.
type PreBattleBriefFn func(modifiersSummary, navalReport string)

// CallDefensiveAllies honors defensive alliances when war is declared on defenderID.
func CallDefensiveAllies(world *WorldState, attackerID, defenderID string) []string {
	var notes []string
	attacker := world.Nations[attackerID]
	defender := world.Nations[defenderID]

	for _, allyID := range world.AlliesOf(defenderID) {
		if allyID == attackerID {
			continue
		}
		ally := world.Nations[allyID]
		if !ally.Alive || world.AtWar(allyID, attackerID) {
			continue
		}

		strain := world.AllianceStrain(allyID, defenderID)
		allyRel := world.Relations[allyID][defenderID]
		if strain > 0 || allyRel < 10 || ally.Stability < 36.0 {
			world.RemoveAlliance(allyID, defenderID)
			delete(world.UnderminedAlliances, world.TruceKey(allyID, defenderID))
			world.AdjustRelation(allyID, defenderID, -20)
			notes = append(notes, fmt.Sprintf(
				"ALLIANCE UNDERMINED! Amid domestic unrest and distrust toward %s, %s refused to join the war against %s and dissolved the alliance!",
				defender.ShortName, ally.ShortName, attacker.ShortName,
			))
			continue
		}

		if world.IsAllied(allyID, attackerID) || ally.Greer.CollapseStage >= 4 || ally.StandingTroops < 1200 {
			world.RemoveAlliance(allyID, defenderID)
			world.AdjustRelation(allyID, defenderID, -25)
			notes = append(notes, fmt.Sprintf(
				"ALLIANCE BROKEN! %s declined to aid %s against %s.",
				ally.ShortName, defender.ShortName, attacker.ShortName,
			))
			continue
		}

		world.RemoveTradePact(allyID, attackerID)
		for _, tid := range []string{allyID, attackerID} {
			if info, ok := world.Tributes[tid]; ok && (info.Overlord == allyID || info.Overlord == attackerID) {
				delete(world.Tributes, tid)
			}
		}
		delete(world.Truces, world.TruceKey(allyID, attackerID))
		world.Wars = append(world.Wars, MakePair(allyID, attackerID))
		world.SetRelation(allyID, attackerID, min(-40, world.Relations[allyID][attackerID]-50))
		unrestNote := ""
		if ally.Stability < 52.0 {
			ally.Stability = Clamp(ally.Stability-5.0, 5.0, 100.0)
			unrestNote = " (reluctant citizens protested entering a foreign war, -5 Stability)"
		}
		notes = append(notes, fmt.Sprintf(
			"ALLIANCE HONORED! %s joined the war to defend its ally %s against %s!%s",
			ally.Name, defender.ShortName, attacker.ShortName, unrestNote,
		))
	}
	return notes
}

// DeputySpring has the player's deputy govern this year for an absent ruler and returns their letter.
// It runs once a year however often it is asked for, including after a save is loaded.
func DeputySpring(world *WorldState) []string {
	if world.DeputyYear != world.Year {
		rng := NewRNG(world.RNGSeed + int64(world.Year)*7919)
		world.DeputyLetter = RunDeputyCapitalTurn(world.Nations[world.PlayerID], world, rng)
		world.DeputyYear = world.Year
	}
	return slices.Clone(world.DeputyLetter)
}

// ActionRNG gives the dice for one of the player's council actions. They depend on the year and on
// what has been done in it, so the terminal and the browser throw alike.
func ActionRNG(world *WorldState, kind string) *RNG {
	p := world.Nations[world.PlayerID]
	mult := map[string]int64{"diplomacy": 31, "covert": 43, "religion": 53, "exchange": 59}[kind]
	used := map[string]int64{"diplomacy": 13, "covert": 19, "religion": 17, "exchange": 23}[kind]
	purse := p.Treasury
	if kind == "religion" {
		purse = p.Religion.TempleWealth
	}
	return NewRNG(world.RNGSeed + int64(world.Year)*mult + int64(purse) + int64(len(world.TurnActionsUsed))*used)
}

// MilitiaThreat returns the gravest invasion under way against a realm that its militia may be
// called out for ("besiege_capital" or "conquer_border"), or "" if there is none.
func MilitiaThreat(world *WorldState, nationID string) string {
	threat := ""
	for _, c := range world.Campaigns {
		if c.DefenderID != nationID || !isMilitiaEligibleObjective(c.Objective) {
			continue
		}
		if c.Objective == "besiege_capital" {
			return c.Objective
		}
		threat = c.Objective
	}
	return threat
}

// RunDeputyCapitalTurn runs domestic policy via the realm's Deputy when the ruler is away.
func RunDeputyCapitalTurn(nation *Nation, world *WorldState, rng *RNG) []string {
	dep := nation.Deputy
	p := &nation.Policy
	g := nation.Greer
	actions := []string{
		fmt.Sprintf(
			"DISPATCH FROM %s: While you remained in the field, %s (%s, Skill %d/10) governed in your stead:",
			strings.ToUpper(nation.Capital), dep.Titled(), dep.Personality, dep.Competence,
		),
	}

	switch dep.Personality {
	case "Cautious Steward":
		if g.LastSurplus < 2.0 || g.CollapseStage >= 2 {
			p.CapitalStance = "retrench"
			if p.WorksFocus == "aqueducts" && nation.UrbanFree >= 350.0 && AqueductCoverage(nation) < 0.95 {
				p.WorksFocus = "roads"
			}
			actions = append(actions, "  - Ordered prudent retrenchment to safeguard the treasury and arrest the decay of public works.")
		} else {
			p.CapitalStance = "maintain"
			actions = append(actions, "  - Kept existing roads, granaries, and magistracies in repair without costly new works.")
		}
		if g.SoilFertility < 62.0 && nation.GrainStores > 50.0 {
			p.LandPolicy = "fallow_restoration"
			actions = append(actions, "  - Enforced fallow rotation across overworked estates.")
		}
		p.TaxLevel = "moderate"
		p.CoinPolicy = "sound_coin"

	case "Ambitious Oligarch":
		p.LandPolicy = "favor_estates"
		p.SlaveryPolicy = "expand_slavery"
		if nation.Treasury > 90.0 {
			p.CapitalStance = "expand"
		} else {
			p.CapitalStance = "maintain"
		}
		if nation.Treasury < 150.0 {
			p.TaxLevel = "heavy"
		} else {
			p.TaxLevel = "moderate"
		}
		actions = append(actions, "  - Favored senatorial latifundia estates and laid heavier dues upon smallholders to enrich the grandees.")
		if p.CapitalStance == "expand" {
			actions = append(actions, "  - Commissioned grand monuments in the capital, adding to the state's yearly upkeep.")
		}

	case "Populist Reformer":
		p.LandPolicy = "favor_smallholders"
		if nation.Treasury > 120.0 {
			p.TaxLevel = "low"
		} else {
			p.TaxLevel = "moderate"
		}
		p.SlaveryPolicy = "restrict_manumit"
		p.CoinPolicy = "sound_coin"
		actions = append(actions, "  - Granted debt relief to freeholding farmers, curbed bondage in favor of manumission, and lightened taxes to popular acclaim.")

	case "Warhawk":
		p.TaxLevel = "heavy"
		p.TechPatronage = "none"
		p.CapitalStance = "maintain"
		doc := Doctrines[nation.DoctrineID]
		headroom := max(0, nation.MaxLevyPool(doc)-nation.StandingTroops)
		if nation.Treasury > 80.0 && headroom >= 500 {
			addTroops := min(1500, (headroom/500)*500)
			for addTroops >= 500 {
				costCoin, costGrain := nation.QuoteRecruitCost(addTroops, nation.ServiceTerm)
				if nation.Treasury >= costCoin+40.0 && nation.GrainStores >= costGrain+15.0 {
					if okR, _ := RecruitTroops(nation, addTroops); okR {
						actions = append(actions, fmt.Sprintf("  - Levied %s fresh soldiers from the citizenry and raised war taxes to press the campaign.", FormatComma(addTroops)))
						break
					}
				}
				addTroops -= 500
			}
			if len(actions) == 1 {
				actions = append(actions, "  - Imposed war taxes and diverted funds from the academies to military readiness.")
			}
		} else {
			actions = append(actions, "  - Tightened war taxes and drilled the home garrisons.")
		}

	case "Scholarly Patron":
		if nation.Treasury > 100.0 {
			p.TechPatronage = "generous"
		} else {
			p.TechPatronage = "modest"
		}
		p.CapitalStance = "maintain"
		p.TaxLevel = "moderate"
		actions = append(actions, fmt.Sprintf("  - Endowed academies and workshops (%s patronage) devoted to %s.", p.TechPatronage, nation.Tech.Focus))

	default: // Corrupt Favorite
		skimmed := math.Min(nation.Treasury*0.18, 45.0)
		nation.Treasury = math.Max(0.0, nation.Treasury-skimmed)
		nation.Stability = Clamp(nation.Stability-3.0, 0.0, 100.0)
		p.TaxLevel = "heavy"
		if nation.Treasury < 60.0 {
			p.CoinPolicy = "mild_debase"
			actions = append(actions, "  - Secretly debased the coinage while enriching court favorites!")
		} else {
			actions = append(actions, fmt.Sprintf("  - Diverted ~%.0f %s in 'magistrates' dues' and raised the tax assessments.", skimmed, nation.CurrencyName))
		}
	}

	if dep.Competence >= 8 {
		nation.Stability = Clamp(nation.Stability+1.5, 0.0, 100.0)
		actions = append(actions, fmt.Sprintf("  - %s's steady hand kept the council calm (+1.5 stability).", dep.Name))
	} else if dep.Competence <= 4 && rng.Float64() < 0.5 {
		nation.Stability = Clamp(nation.Stability-2.5, 0.0, 100.0)
		actions = append(actions, fmt.Sprintf("  - Rumors of %s's fumbling administration unsettled citizens (-2.5 stability).", dep.Name))
	}

	return actions
}

var subordinateCommanders = map[string][]string{
	"thalassos":    {"Strategos Klearchos", "Navarch Phormion", "Strategos Nikias"},
	"orestia":      {"Legate Quintus", "Tribune Cassius", "Legate Aurelius"},
	"kratos":       {"Harmost Pausanias", "Polemarch Lysander", "Harmost Archidamus"},
	"ardasha":      {"Satrap Datis", "Commander Hydarnes", "Satrap Tissaphernes"},
	"qart_melqart": {"Boetharch Hasdrubal", "Admiral Maharbal", "Boetharch Gisgo"},
	"veldria":      {"War-Chief Cael", "Hearth-Lord Torin", "War-Chief Corvus"},
	"solyma":       {"Captain Amenem", "Templar-Guard Seti", "Captain Horus"},
}

// PickCampaignCommander assigns the realm's primary General if free, or a distinct subordinate officer
// when the primary General is already leading another active campaign.
func PickCampaignCommander(world *WorldState, nation *Nation) string {
	used := make(map[string]bool)
	for _, c := range world.Campaigns {
		if c.AttackerID == nation.ID && c.GeneralName != "" {
			used[c.GeneralName] = true
		}
	}
	if !used[nation.General.Name] {
		return nation.General.Name
	}
	for _, cand := range subordinateCommanders[nation.ID] {
		if !used[cand] {
			return cand
		}
	}
	return fmt.Sprintf("Field Legate of %s", nation.Capital)
}

func doctrineTacticFit(docID, tactic string) float64 {
	doc := Doctrines[docID]
	switch tactic {
	case "phalanx_push":
		return doc.HeavyInfantry
	case "flank_cavalry":
		return doc.Cavalry*0.75 + doc.LightInfantry*0.25
	case "skirmish_harass":
		return doc.LightInfantry*0.80 + doc.Cavalry*0.20
	case "shield_wall":
		return doc.HeavyInfantry*0.65 + 0.45
	case "feigned_retreat":
		return (doc.Cavalry + doc.LightInfantry) * 0.52
	case "irregular_ambush":
		return doc.LightInfantry*0.85 + 0.10
	case "chariot_shock":
		return doc.Cavalry*0.70 + 0.35
	default:
		return 0.85
	}
}

func bestKeyByScore(order []string, scores map[string]float64) string {
	best := order[0]
	bestVal := scores[best]
	for _, k := range order[1:] {
		if scores[k] > bestVal {
			best = k
			bestVal = scores[k]
		}
	}
	return best
}

func scoreGeneralTactics(me, enemy BattleSideState, terrain string, prevReports []BattleRoundReport) map[string]float64 {
	doc := Doctrines[me.DoctrineID]
	enemyDoc := Doctrines[enemy.DoctrineID]

	allowed := AllowedCombatTacticsForSide(me)
	weights := make(map[string]float64, len(allowed))
	for _, t := range allowed {
		weights[t] = math.Pow(doctrineTacticFit(me.DoctrineID, t), 3.0)
	}

	if me.IsMilitiaForce() {
		switch terrain {
		case "hills", "pass", "river", "siege":
			weights["irregular_ambush"] *= 1.35
			weights["skirmish_harass"] *= 1.15
		case "plain", "coastal":
			weights["skirmish_harass"] *= 1.35
		}
		if enemyDoc.HeavyInfantry >= 1.20 {
			weights["irregular_ambush"] *= 1.25
		}
		if enemy.Fortifications >= 45.0 {
			weights["skirmish_harass"] *= 1.30
		}
		if len(prevReports) > 0 && me.CommanderSkill >= 7 {
			last := prevReports[len(prevReports)-1]
			enemyPrev := last.AttackerTactic
			for _, t := range allowed {
				edge := TacticMatchups[tacticPair{t, enemyPrev}]
				if edge > 0.0 {
					weights[t] *= 1.0 + edge*2.0
				} else if edge < 0.0 {
					weights[t] *= math.Max(0.65, 1.0+edge*1.5)
				}
			}
		}
		return weights
	}

	weights["feigned_retreat"] *= 0.65 + (float64(me.CommanderSkill) / 20.0)
	if (me.Training < 62.0 || me.Morale < 48.0) && me.CommanderTrait != "Reckless" {
		weights["feigned_retreat"] *= 0.20
	}

	switch terrain {
	case "pass", "river", "siege":
		weights["shield_wall"] *= 1.45
		weights["flank_cavalry"] *= 0.45
	case "plain":
		weights["flank_cavalry"] *= 1.30
	case "hills":
		weights["skirmish_harass"] *= 1.35
		weights["shield_wall"] *= 1.20
	}

	if me.Fortifications >= 45.0 {
		weights["shield_wall"] *= 1.0 + (me.Fortifications / 220.0)
	}
	if float64(me.Troops) < float64(enemy.Troops)*0.90 {
		weights["shield_wall"] *= 1.30
		weights["phalanx_push"] *= 0.85
	} else if me.Fortifications == 0.0 && float64(me.Troops) >= float64(enemy.Troops)*1.35 {
		// On offense with clear numerical superiority, press the attack rather than turtling
		weights["phalanx_push"] *= 1.40
		if doc.Cavalry >= 1.05 {
			weights["flank_cavalry"] *= 1.45
		}
		weights["shield_wall"] *= 0.68
	}

	skillScale := math.Max(0.0, float64(me.CommanderSkill-5)/5.0)
	if skillScale > 0.0 {
		if enemyDoc.Cavalry >= 1.25 {
			weights["shield_wall"] *= 1.0 + 0.50*skillScale
			weights["phalanx_push"] *= 1.0 - 0.25*skillScale
		}
		if enemyDoc.HeavyInfantry >= 1.25 && doc.Cavalry >= 1.05 {
			weights["flank_cavalry"] *= 1.0 + 0.35*skillScale
		}
		if enemy.Fortifications >= 55.0 && doc.LightInfantry >= 1.05 {
			weights["skirmish_harass"] *= 1.0 + 0.35*skillScale
		}
	}

	if len(prevReports) > 0 && me.CommanderSkill >= 7 {
		last := prevReports[len(prevReports)-1]
		enemyPrev := last.DefenderTactic
		if me.IsDefender {
			enemyPrev = last.AttackerTactic
		}
		for _, t := range allowed {
			edge := TacticMatchups[tacticPair{t, enemyPrev}]
			if edge > 0.0 {
				weights[t] *= 1.0 + edge*2.0
			} else if edge < 0.0 {
				weights[t] *= math.Max(0.65, 1.0+edge*1.5)
			}
		}
	}

	// Mounted wings, weather, cohesion, fatigue, and missile depletion
	cavRatio := float64(me.FastCavalry) / float64(max(800, me.Troops))
	if me.FastCavalry > 0 {
		weights["flank_cavalry"] *= 1.0 + Clamp(cavRatio*0.35, 0.0, 0.25)
		weights["skirmish_harass"] *= 1.0 + Clamp(cavRatio*0.20, 0.0, 0.15)
	}
	if _, hasCh := weights["chariot_shock"]; hasCh {
		chScale := Clamp(float64(me.Chariots)*35.0/float64(max(800, me.Troops)), 0.45, 1.35)
		weights["chariot_shock"] *= 0.85 + chScale*0.45
		if terrain == "plain" && !isMuddyWeather(me.Weather) {
			if len(prevReports) == 0 {
				weights["chariot_shock"] *= 1.65
			} else {
				weights["chariot_shock"] *= 1.20
			}
			if enemyDoc.HeavyInfantry >= 1.10 {
				weights["chariot_shock"] *= 1.35
			}
		}
		if isMuddyWeather(me.Weather) {
			weights["chariot_shock"] *= 0.12
		}
		if terrain == "hills" {
			weights["chariot_shock"] *= 0.20
		} else if terrain == "river" {
			weights["chariot_shock"] *= 0.35
		}
		if enemyDoc.LightInfantry >= 1.20 {
			weights["chariot_shock"] *= 0.45
		}
		if enemy.DoctrineID == "roman" && enemy.Training >= 72.0 {
			weights["chariot_shock"] *= 0.40
		}
	}
	myCoh := effectiveCohesion(me)
	enemyCoh := effectiveCohesion(enemy)
	if myCoh < 62.0 {
		weights["shield_wall"] *= 1.35
		weights["phalanx_push"] *= 0.78
	}
	if enemyCoh < 65.0 {
		weights["flank_cavalry"] *= 1.35
	}
	if isHotWeather(me.Weather) && me.Fatigue > 25.0 {
		weights["phalanx_push"] *= 0.80
		weights["shield_wall"] *= 1.15
	}
	if me.SkirmishRounds >= 2 {
		weights["skirmish_harass"] *= 0.70
	}

	switch me.CommanderTrait {
	case "Aggressive":
		weights["phalanx_push"] *= 1.35
		weights["flank_cavalry"] *= 1.30
		weights["shield_wall"] *= 0.70
	case "Cautious":
		weights["shield_wall"] *= 1.50
		weights["skirmish_harass"] *= 1.25
		weights["feigned_retreat"] *= 0.45
	case "Tactician":
		weights["feigned_retreat"] *= 1.35
		weights["flank_cavalry"] *= 1.20
		weights["skirmish_harass"] *= 1.15
	case "Siegecraft":
		weights["shield_wall"] *= 1.35
		weights["phalanx_push"] *= 1.20
		if terrain == "siege" || me.Fortifications >= 50.0 {
			weights["shield_wall"] *= 1.15
		}
	case "Inspirational":
		weights["phalanx_push"] *= 1.30
		weights["shield_wall"] *= 1.15
	case "Reckless":
		weights["phalanx_push"] *= 1.45
		weights["feigned_retreat"] *= 1.30
		weights["shield_wall"] *= 0.45
	}

	return weights
}

// ChooseGeneralTactic selects a battle tactic based on doctrine fit, trait, terrain, enemy, and state.
func ChooseGeneralTactic(me, enemy BattleSideState, terrain string, roundNum int, rng *RNG, prevReports []BattleRoundReport) string {
	hopelessOdds := me.Troops > 0 &&
		float64(enemy.Troops) >= float64(me.Troops)*4.0 &&
		me.CommanderTrait != "Reckless" &&
		!((terrain == "siege" || terrain == "pass") && me.Fortifications >= 60.0)
	if roundNum == 1 && hopelessOdds {
		withdrawChance := 0.25
		if me.CommanderTrait == "Cautious" {
			withdrawChance = 0.65
		} else if me.CommanderSkill >= 7 {
			withdrawChance = 0.45
		}
		if rng.Float64() < withdrawChance {
			return "orderly_withdraw"
		}
	}

	if roundNum >= 2 && (me.Morale < 28.0 || float64(me.Troops) < float64(me.InitialTroops)*0.42) {
		if me.CommanderTrait != "Reckless" && (me.CommanderTrait == "Cautious" || rng.Float64() < 0.55) {
			return "orderly_withdraw"
		}
	}

	allowed := AllowedCombatTacticsForSide(me)
	weights := scoreGeneralTactics(me, enemy, terrain, prevReports)
	if me.CommanderSkill >= 8 && rng.Float64() < 0.65 {
		return bestKeyByScore(allowed, weights)
	}

	probs := make([]float64, len(allowed))
	for i, c := range allowed {
		probs[i] = math.Max(0.05, weights[c])
	}
	return rng.WeightedPick(allowed, probs)
}

func titleFirst(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// AdviseBattleTactic returns (recommendedTacticID, adviceText) from the player's general.
func AdviseBattleTactic(me, enemy BattleSideState, terrain string, roundNum int, prevReports []BattleRoundReport) (string, string) {
	doc := Doctrines[me.DoctrineID]
	enemyDoc := Doctrines[enemy.DoctrineID]
	myDocLbl := titleFirst(me.DoctrineID)
	enemyDocLbl := titleFirst(enemy.DoctrineID)

	terrainPhrases := map[string]string{
		"plain":   "on open plains",
		"pass":    "in a narrow pass",
		"river":   "at a river crossing",
		"hills":   "in broken hills",
		"coastal": "on coastal ground",
		"siege":   "in a siege",
	}
	terPhrase, ok := terrainPhrases[terrain]
	if !ok {
		terPhrase = fmt.Sprintf("on %s ground", terrain)
	}

	hopelessOdds := me.Troops > 0 &&
		float64(enemy.Troops) >= float64(me.Troops)*3.5 &&
		me.CommanderTrait != "Reckless" &&
		!((terrain == "siege" || terrain == "pass") && me.Fortifications >= 65.0)
	shouldWithdraw := hopelessOdds || (roundNum >= 2 &&
		(me.Morale < 28.0 || float64(me.Troops) < float64(me.InitialTroops)*0.42) &&
		me.CommanderTrait != "Reckless")

	rec := "orderly_withdraw"
	if !shouldWithdraw {
		weights := scoreGeneralTactics(me, enemy, terrain, prevReports)
		rec = bestKeyByScore(AllowedCombatTacticsForSide(me), weights)
	}

	myTer := doc.TerrainBonuses[terrain]
	enemyTer := enemyDoc.TerrainBonuses[terrain]

	deficiency := ""
	switch {
	case doc.Cavalry <= 0.85 && (terrain == "plain" || enemyDoc.Cavalry >= 1.25):
		deficiency = fmt.Sprintf("our %s doctrine lacks strong cavalry", myDocLbl)
	case doc.HeavyInfantry <= 0.95 && (enemyDoc.HeavyInfantry >= 1.25 || terrain == "pass" || terrain == "river"):
		deficiency = fmt.Sprintf("our %s infantry is lighter in a head-on clash", myDocLbl)
	case doc.Siege <= 0.85 && terrain == "siege":
		deficiency = fmt.Sprintf("our %s tradition is weak in siegecraft", myDocLbl)
	case doc.LightInfantry <= 0.85 && (terrain == "hills" || enemy.Fortifications >= 55.0):
		deficiency = fmt.Sprintf("our %s host is short on skirmishers", myDocLbl)
	}

	var s1 string
	switch {
	case enemyTer-myTer >= 0.10:
		if me.CommanderSkill >= 6 && deficiency != "" {
			s1 = fmt.Sprintf("%s's %s doctrine excels %s (%+.0f%% vs our %+.0f%%), while %s.",
				enemy.Name, enemyDocLbl, terPhrase, enemyTer*100, myTer*100, deficiency)
		} else {
			s1 = fmt.Sprintf("%s's %s doctrine has the edge %s (%+.0f%% vs our %+.0f%%).",
				enemy.Name, enemyDocLbl, terPhrase, enemyTer*100, myTer*100)
		}
	case myTer <= -0.05:
		suffix := "."
		if deficiency != "" {
			suffix = fmt.Sprintf(", where %s.", deficiency)
		}
		s1 = fmt.Sprintf("Our %s formations struggle %s (%+.0f%%)%s", myDocLbl, terPhrase, myTer*100, suffix)
	case myTer-enemyTer >= 0.10:
		s1 = fmt.Sprintf("Fighting %s favors our %s doctrine (%+.0f%% vs their %+.0f%%).",
			terPhrase, myDocLbl, myTer*100, enemyTer*100)
	case enemyDoc.Cavalry >= 1.25 && doc.Cavalry <= 0.85 && deficiency != "":
		s1 = fmt.Sprintf("%s's %s cavalry threatens our wings, where %s.", enemy.Name, enemyDocLbl, deficiency)
	case enemyDoc.HeavyInfantry >= 1.25 && doc.HeavyInfantry <= 0.95:
		s1 = fmt.Sprintf("%s's %s heavy line outmatches ours in a direct clash.", enemy.Name, enemyDocLbl)
	case deficiency != "":
		s1 = fmt.Sprintf("Keep in mind %s against %s's %s host.", deficiency, enemy.Name, enemyDocLbl)
	default:
		s1 = fmt.Sprintf("Our %s host meets %s's %s army %s.", myDocLbl, enemy.Name, enemyDocLbl, terPhrase)
	}

	recName := Tactics[rec].Name
	if rec == "orderly_withdraw" {
		var s2 string
		if hopelessOdds {
			s2 = fmt.Sprintf(
				"We are hopelessly outnumbered (%s vs %s) and court destruction in a pitched battle; I advise %s to preserve the army for another season.",
				FormatComma(me.Troops), FormatComma(enemy.Troops), recName,
			)
		} else {
			s2 = fmt.Sprintf(
				"With %s troops remaining and morale at %.0f, I advise %s to preserve the army for another season.",
				FormatComma(me.Troops), me.Morale, recName,
			)
		}
		return rec, s1 + " " + s2
	}

	enemyPrev := ""
	if len(prevReports) > 0 {
		last := prevReports[len(prevReports)-1]
		if me.IsDefender {
			enemyPrev = last.AttackerTactic
		} else {
			enemyPrev = last.DefenderTactic
		}
	}

	var contextBits []string
	if float64(me.Troops) < float64(enemy.Troops)*0.88 {
		contextBits = append(contextBits, fmt.Sprintf("we are outnumbered (%s vs %s)", FormatComma(me.Troops), FormatComma(enemy.Troops)))
	} else if float64(me.Troops) > float64(enemy.Troops)*1.18 {
		contextBits = append(contextBits, fmt.Sprintf("we outnumber them (%s vs %s)", FormatComma(me.Troops), FormatComma(enemy.Troops)))
	}

	if me.Fortifications >= 45.0 && rec == "shield_wall" {
		contextBits = append(contextBits, fmt.Sprintf("our fortifications (%.0f) bolster the line", me.Fortifications))
	} else if enemy.Fortifications >= 55.0 && rec == "skirmish_harass" {
		contextBits = append(contextBits, fmt.Sprintf("their fortifications (%.0f) anchor their defense", enemy.Fortifications))
	}

	if me.Training-enemy.Training >= 12.0 {
		contextBits = append(contextBits, fmt.Sprintf("we hold a training edge (%.0f vs %.0f)", me.Training, enemy.Training))
	} else if enemy.Training-me.Training >= 12.0 {
		contextBits = append(contextBits, fmt.Sprintf("they hold a training edge (%.0f vs %.0f)", enemy.Training, me.Training))
	}

	if len(contextBits) < 2 {
		if effectiveCohesion(enemy) < 65.0 && rec == "flank_cavalry" {
			contextBits = append(contextBits, fmt.Sprintf("their ranks are disordered (cohesion %.0f)", effectiveCohesion(enemy)))
		} else if effectiveCohesion(me) < 62.0 {
			contextBits = append(contextBits, fmt.Sprintf("our formation is shaken (cohesion %.0f)", effectiveCohesion(me)))
		} else if me.Fatigue >= 40.0 {
			contextBits = append(contextBits, fmt.Sprintf("our soldiers are growing weary (fatigue %.0f)", me.Fatigue))
		} else if me.Morale < 48.0 {
			contextBits = append(contextBits, fmt.Sprintf("our morale is shaken (%.0f)", me.Morale))
		} else if enemy.Morale < 45.0 {
			contextBits = append(contextBits, fmt.Sprintf("their morale is wavering (%.0f)", enemy.Morale))
		}
	}
	if len(contextBits) > 2 {
		contextBits = contextBits[:2]
	}

	var purpose string
	switch rec {
	case "shield_wall":
		if effectiveCohesion(me) < 62.0 {
			purpose = "to steady our disordered ranks (+8 cohesion) and cut casualties by 25%"
		} else if enemyPrev != "" && TacticMatchups[tacticPair{"shield_wall", enemyPrev}] > 0 && me.CommanderSkill >= 7 {
			purpose = fmt.Sprintf("to counter their %s and cut losses by 25%%", strings.ToLower(Tactics[enemyPrev].Name))
		} else if enemyDoc.Cavalry >= 1.25 && me.CommanderSkill >= 6 {
			purpose = "to blunt their flanking cavalry and cut casualties by 25%"
		} else {
			purpose = "to anchor the line and cut losses by 25%"
		}
	case "phalanx_push":
		if enemyDoc.LightInfantry >= 1.20 && me.CommanderSkill >= 6 {
			purpose = "to smash through their skirmishers with heavy infantry shock"
		} else {
			purpose = "to press our heavy-infantry shock advantage"
		}
	case "flank_cavalry":
		if effectiveCohesion(enemy) < 65.0 {
			purpose = "to ride down their disordered ranks before they can dress the line"
		} else if enemyDoc.HeavyInfantry >= 1.25 && me.CommanderSkill >= 6 {
			purpose = "to turn their heavy infantry wings"
		} else {
			purpose = "to envelop their flanks with our cavalry"
		}
	case "skirmish_harass":
		if enemy.Fortifications >= 55.0 || enemyPrev == "shield_wall" {
			purpose = "to wear down their entrenched line from range"
		} else {
			purpose = "to disorder their ranks with missile volleys"
		}
	case "chariot_shock":
		purpose = "to hurl our war-chariots across the plain and shatter their dense formation"
	case "irregular_ambush":
		purpose = "to turn our militia's knowledge of the local country against their columns without hazarding close-order formations"
	default:
		purpose = "to draw their advancing ranks into a prepared ambush"
	}

	weatherNote := ""
	if me.Chariots >= 5 && isMuddyWeather(me.Weather) {
		weatherNote = fmt.Sprintf(" Beware launching war-chariots %s—the wheels will mire in the mud.", muddyWeatherPhrase(me.Weather))
	} else if isHotWeather(me.Weather) && doc.HeavyInfantry >= 1.15 {
		weatherNote = fmt.Sprintf(" %s, heavy armored lines will tire quickly.", hotWeatherPhrase(me.Weather))
	}

	var s2 string
	if len(contextBits) > 0 {
		s2 = fmt.Sprintf("Since %s, I advise %s %s.%s", strings.Join(contextBits, " and "), recName, purpose, weatherNote)
	} else {
		s2 = fmt.Sprintf("I advise %s %s.%s", recName, purpose, weatherNote)
	}
	return rec, s1 + " " + s2
}

// ResolveBattle resolves a multi-round classical battle.
func ResolveBattle(
	world *WorldState,
	event BattleEvent,
	rng *RNG,
	playerVisits bool,
	tacticChooser TacticChooserFn,
	preBattleBrief PreBattleBriefFn,
) BattleResult {
	atkN := world.Nations[event.AttackerID]
	defN := world.Nations[event.DefenderID]
	atkDoc := Doctrines[atkN.DoctrineID]
	defDoc := Doctrines[defN.DoctrineID]

	atkVetBonus := atkN.VeteranCombatBonus()
	defVetBonus := defN.VeteranCombatBonus()

	initMorale := func(n *Nation, docID string, rulerHere bool, vetBonus float64) float64 {
		doc := Doctrines[docID]
		m := 62.0 + (n.ArmyTraining-60.0)*0.35 + (n.Stability-60.0)*0.20 + vetBonus*25.0
		if rulerHere {
			m += 7.0
		}
		if doc.MercenaryReliance >= 0.35 {
			if n.CoinPurity < 0.78 {
				m -= (0.78 - n.CoinPurity) * 45.0
			}
			if n.Treasury < 30.0 {
				m -= 12.0
			}
		}
		return Clamp(m, 35.0, 98.0)
	}

	atkRuler := event.PlayerSide == "attacker" && event.PlayerAlreadyPresent
	defRuler := (event.PlayerSide == "defender" && event.PlayerAlreadyPresent) || (event.IsMeetingEngagement && event.DefenderRulerPresent)

	atkCmdName := atkN.General.Name
	atkCmdSkill := atkN.General.Competence
	for _, c := range world.Campaigns {
		if c.ID == event.CampaignID && c.GeneralName != "" && c.GeneralName != atkN.General.Name {
			atkCmdName = c.GeneralName
			atkCmdSkill = max(4, atkN.General.Competence-2)
			break
		}
	}

	defCmdName := defN.General.Name
	defCmdSkill := defN.General.Competence
	if event.IsMeetingEngagement && event.DefenderGeneralName != "" && event.DefenderGeneralName != defN.General.Name {
		defCmdName = event.DefenderGeneralName
		defCmdSkill = max(4, defN.General.Competence-2)
	}
	defForts := defN.Fortifications
	if event.IsMeetingEngagement {
		defForts = 0.0
	}

	defReg := max(0, event.DefenderTroops)
	defMil := max(0, event.DefenderMilitiaTroops)
	defTotal := defReg + defMil
	milCap := defN.EstimateMilitiaCapability("conquer_border")
	if event.Terrain == "siege" {
		milCap = defN.EstimateMilitiaCapability("besiege_capital")
	}

	atkRelMorale := ReligiousBattleMoraleBonus(atkN, defN)
	defRelMorale := ReligiousBattleMoraleBonus(defN, atkN)
	atkGenLoyaltyMorale := 0.0
	if !atkRuler && atkCmdName == atkN.General.Name {
		if atkN.General.Loyalty >= 82.0 {
			atkGenLoyaltyMorale = 3.0
		} else if atkN.General.Loyalty < 38.0 {
			atkGenLoyaltyMorale = -4.0
		}
	}
	defGenLoyaltyMorale := 0.0
	if !defRuler && defCmdName == defN.General.Name {
		if defN.General.Loyalty >= 82.0 {
			defGenLoyaltyMorale = 3.0
		} else if defN.General.Loyalty < 38.0 {
			defGenLoyaltyMorale = -4.0
		}
	}
	atkMorale := Clamp(initMorale(atkN, atkN.DoctrineID, atkRuler, atkVetBonus)+atkRelMorale+atkGenLoyaltyMorale, 30.0, 98.0)
	defMorale := Clamp(initMorale(defN, defN.DoctrineID, defRuler, defVetBonus)+defRelMorale+defGenLoyaltyMorale, 30.0, 98.0)
	if defMil > 0 {
		// Home-defense militia always enter battle with higher morale than the invading army
		atkMorale = math.Min(atkMorale, 93.0)
		defMorale = Clamp(math.Max(defMorale+12.0, atkMorale+8.0), 78.0, 99.0)
	}
	defDisplayTrain := defN.ArmyTraining
	if defTotal > 0 && defMil > 0 {
		defDisplayTrain = RoundTo((float64(defReg)*defN.ArmyTraining+float64(defMil)*milCap.Training)/float64(defTotal), 1)
	}

	weather := event.Weather
	if weather == "" {
		weather = "Normal"
	}

	atkSupply := event.AttackerSupply
	if atkSupply <= 0 {
		atkSupply = 100.0
	}
	defSupply := event.DefenderSupply
	if defSupply <= 0 {
		defSupply = 100.0
	}

	atkInitialCav := max(0, event.AttackerCavalry)
	defInitialCav := max(0, event.DefenderCavalry)
	atkInitialCh := max(0, event.AttackerChariots)
	defInitialCh := max(0, event.DefenderChariots)

	atk := BattleSideState{
		NationID:        atkN.ID,
		Name:            atkN.ShortName,
		DoctrineID:      atkN.DoctrineID,
		Troops:          max(0, event.AttackerTroops),
		InitialTroops:   max(0, event.AttackerTroops),
		RegularTroops:   max(0, event.AttackerTroops),
		FastCavalry:     atkInitialCav,
		Chariots:        atkInitialCh,
		Fleet:           event.AttackerFleet,
		Morale:          atkMorale,
		Cohesion:        100.0,
		Fatigue:         0.0,
		Training:        atkN.ArmyTraining,
		CommanderSkill:  atkCmdSkill,
		CommanderTrait:  atkN.General.Trait,
		CommanderName:   atkCmdName,
		RulerCommanding: atkRuler,
		Fortifications:  0.0,
		Supply:          atkSupply,
		Terrain:         event.Terrain,
		Weather:         weather,
	}
	dfn := BattleSideState{
		NationID:             defN.ID,
		Name:                 defN.ShortName,
		DoctrineID:           defN.DoctrineID,
		Troops:               defTotal,
		InitialTroops:        defTotal,
		RegularTroops:        defReg,
		MilitiaTroops:        defMil,
		MilitiaTraining:      milCap.Training,
		MilitiaEffectiveness: milCap.Effectiveness,
		FastCavalry:          defInitialCav,
		Chariots:             defInitialCh,
		Fleet:                event.DefenderFleet,
		Morale:               defMorale,
		Cohesion:             100.0,
		Fatigue:              0.0,
		Training:             defDisplayTrain,
		CommanderSkill:       defCmdSkill,
		CommanderTrait:       defN.General.Trait,
		CommanderName:        defCmdName,
		RulerCommanding:      defRuler,
		Fortifications:       defForts,
		Supply:               defSupply,
		Terrain:              event.Terrain,
		Weather:              weather,
		IsDefender:           true,
	}

	// Active surprise attack shock (blunted by defender fast cavalry outriders and watchtowers)
	surpriseNote := ""
	surpriseRound1Tag := ""
	if event.IsSurpriseAttack && !event.IsMeetingEngagement {
		moralePen := 10.0
		cohPen := 18.0
		screenMsg := ""
		if dfn.FastCavalry >= 250 {
			cut := Clamp(float64(dfn.FastCavalry)/800.0, 0.40, 0.85)
			moralePen *= 1.0 - cut
			cohPen *= 1.0 - cut
			screenMsg = fmt.Sprintf(" (%s outriders blunted the ambush by %.0f%%)", FormatComma(dfn.FastCavalry), cut*100)
		}
		if dfn.Fortifications >= 70.0 {
			moralePen *= 0.75
			cohPen *= 0.75
			if screenMsg == "" {
				screenMsg = " (watchtowers blunted the shock)"
			} else {
				screenMsg = strings.TrimSuffix(screenMsg, ")") + "; watchtowers aided)"
			}
		}
		dfn.Morale = Clamp(dfn.Morale-moralePen, 20.0, 99.0)
		dfn.Cohesion = Clamp(dfn.Cohesion-cohPen, 25.0, 100.0)
		surpriseNote = fmt.Sprintf(" | Surprise Attack: %s Morale -%.0f, Cohesion -%.0f%s", dfn.Name, moralePen, cohPen, screenMsg)
		if dfn.FastCavalry >= 250 {
			surpriseRound1Tag = fmt.Sprintf(" %s's fast outriders sounded the alarm early, blunting the surprise assault.", dfn.Name)
		} else {
			surpriseRound1Tag = fmt.Sprintf(" Caught off guard by the sudden attack, %s's ranks scrambled into line in disorder!", dfn.Name)
		}
	}

	// Coastal / naval prelude (only on coastal/amphibious engagements — fleets cannot fight on inland hills/plains/passes/rivers)
	atkFleetLoss := 0
	defFleetLoss := 0
	navalEdgeAtk := 0.0
	navalReport := ""
	if event.Terrain == "coastal" && (atk.Fleet > 0 || dfn.Fleet > 0) {
		atkSea := float64(atk.Fleet) * atkDoc.Naval * rng.Uniform(0.85, 1.15)
		defSea := float64(dfn.Fleet) * defDoc.Naval * rng.Uniform(0.85, 1.15)
		if atkSea > defSea*1.15 {
			ratioSea := atkSea / math.Max(1.0, defSea)
			navalEdgeAtk = math.Min(0.24, 0.12+math.Min(0.12, (ratioSea-1.15)*0.06))
			defLossFrac := math.Min(0.55, 0.22+(ratioSea-1.15)*0.08)
			if dfn.Fleet > 0 {
				defFleetLoss = min(dfn.Fleet, max(1, int(math.Round(float64(dfn.Fleet)*defLossFrac))))
				atkFleetLoss = min(atk.Fleet, int(math.Round((defSea/math.Max(1.0, atkSea))*float64(min(atk.Fleet, dfn.Fleet))*0.28)))
			}
			navalReport = fmt.Sprintf(
				"NAVAL CLASH: %s's fleet (%d %s) swept %s's squadron (%d %s) [ships lost: %s -%d, %s -%d], securing +%.0f%% coastal/supply combat edge!",
				atk.Name, atk.Fleet, Pluralize(atk.Fleet, "ship", "ships"),
				dfn.Name, dfn.Fleet, Pluralize(dfn.Fleet, "ship", "ships"),
				atk.Name, atkFleetLoss, dfn.Name, defFleetLoss, navalEdgeAtk*100,
			)
		} else if defSea > atkSea*1.15 {
			ratioSea := defSea / math.Max(1.0, atkSea)
			navalEdgeAtk = -math.Min(0.24, 0.12+math.Min(0.12, (ratioSea-1.15)*0.06))
			atk.Supply = math.Max(15.0, atk.Supply-20.0)
			atkLossFrac := math.Min(0.55, 0.22+(ratioSea-1.15)*0.08)
			if atk.Fleet > 0 {
				atkFleetLoss = min(atk.Fleet, max(1, int(math.Round(float64(atk.Fleet)*atkLossFrac))))
				defFleetLoss = min(dfn.Fleet, int(math.Round((atkSea/math.Max(1.0, defSea))*float64(min(atk.Fleet, dfn.Fleet))*0.28)))
			}
			landingNote := ""
			if event.Terrain == "coastal" && ratioSea >= 1.35 && atk.Troops > 0 {
				sinkRate := math.Min(0.12, 0.04+(ratioSea-1.35)*0.03)
				sunkTroops := min(atk.Troops, max(50, int(float64(atk.Troops)*sinkRate)))
				atk.Troops = max(0, atk.Troops-sunkTroops)
				atk.Morale = Clamp(atk.Morale-6.0, 0.0, 100.0)
				landingNote = fmt.Sprintf(" and sank transports carrying %s troops before landing", FormatComma(sunkTroops))
			}
			navalReport = fmt.Sprintf(
				"NAVAL CLASH: %s's fleet (%d %s) outfought %s's squadron (%d %s) [ships lost: %s -%d, %s -%d], giving %s +%.0f%% combat edge%s!",
				dfn.Name, dfn.Fleet, Pluralize(dfn.Fleet, "ship", "ships"),
				atk.Name, atk.Fleet, Pluralize(atk.Fleet, "ship", "ships"),
				dfn.Name, defFleetLoss, atk.Name, atkFleetLoss, dfn.Name, math.Abs(navalEdgeAtk)*100, landingNote,
			)
		} else {
			minFleet := max(atk.Fleet, dfn.Fleet)
			if atk.Fleet > 0 && dfn.Fleet > 0 {
				minFleet = min(atk.Fleet, dfn.Fleet)
			}
			if atk.Fleet > 0 {
				atkFleetLoss = min(atk.Fleet, max(1, int(math.Round(float64(minFleet)*0.15))))
			}
			if dfn.Fleet > 0 {
				defFleetLoss = min(dfn.Fleet, max(1, int(math.Round(float64(minFleet)*0.15))))
			}
			navalReport = fmt.Sprintf(
				"NAVAL CLASH: %s (%d %s) and %s (%d %s) fought an indecisive sea skirmish [ships lost: %s -%d, %s -%d].",
				atk.Name, atk.Fleet, Pluralize(atk.Fleet, "ship", "ships"),
				dfn.Name, dfn.Fleet, Pluralize(dfn.Fleet, "ship", "ships"),
				atk.Name, atkFleetLoss, dfn.Name, defFleetLoss,
			)
		}
		atk.Fleet = max(0, atk.Fleet-atkFleetLoss)
		dfn.Fleet = max(0, dfn.Fleet-defFleetLoss)
	}

	if atk.Supply < 72.0 {
		atk.Morale = Clamp(atk.Morale-(72.0-atk.Supply)*0.22, 20.0, 98.0)
	}
	if dfn.Supply < 72.0 {
		dfn.Morale = Clamp(dfn.Morale-(72.0-dfn.Supply)*0.22, 20.0, 99.0)
	}

	fortBonus := 0.0
	if !event.IsMeetingEngagement {
		fortBonus = defN.Fortifications / 500.0
		if event.Terrain == "siege" {
			fortBonus = math.Max(0.0, (defN.Fortifications/200.0)-(atkDoc.Siege-1.0)*0.25)
		}
		fortProvs := world.ProvinceCountsByKind(defN.ID)["fortress"]
		fortBonus += math.Min(0.045, float64(fortProvs)*0.015)
	}
	fortBonus *= 1.0 - event.WallsBetrayed // a fifth column inside the walls (see faithwar.go)
	atkTrainMult := 0.65 + atk.Training/160.0
	defRegEffMult := (0.65 + defN.ArmyTraining/160.0) * (1.0 + defVetBonus)
	defMilEffMult := (0.65 + dfn.MilitiaTraining/160.0) * dfn.MilitiaEffectiveness
	defTrainMult := 0.65 + dfn.Training/160.0
	defCombinedSkillMult := defRegEffMult
	if defTotal > 0 && defMil > 0 {
		defCombinedSkillMult = (float64(defReg)*defRegEffMult + float64(defMil)*defMilEffMult) / float64(defTotal)
	}
	var modifiersSummary string
	if event.IsMeetingEngagement {
		modifiersSummary = fmt.Sprintf(
			"Battle Factors -> Meeting Engagement (neutral ground) | Training: %s %.0f (x%.2f) vs %s %.0f (x%.2f)",
			atk.Name, atk.Training, atkTrainMult, dfn.Name, dfn.Training, defTrainMult,
		)
	} else {
		fortPct := math.Round(fortBonus * 100)
		if fortPct == 0 {
			fortPct = 0
		}
		modifiersSummary = fmt.Sprintf(
			"Battle Factors -> Training: %s %.0f (x%.2f) vs %s %.0f (x%.2f) | %s Forts %.0f (%+.0f%% def)",
			atk.Name, atk.Training, atkTrainMult, dfn.Name, dfn.Training, defTrainMult, dfn.Name, defN.Fortifications, fortPct,
		)
	}
	if defMil > 0 {
		modifiersSummary += fmt.Sprintf(" | Militia: %s (Train %.0f, Eff %.0f%%, High Morale %.0f vs %.0f)",
			FormatComma(defMil), dfn.MilitiaTraining, dfn.MilitiaEffectiveness*100, dfn.Morale, atk.Morale)
	}
	if atkVetBonus >= 0.01 || (defVetBonus >= 0.01 && defReg > 0) {
		modifiersSummary += fmt.Sprintf(" | Veterans: %s +%.0f%% vs %s +%.0f%%", atk.Name, atkVetBonus*100, dfn.Name, defVetBonus*100)
	}
	if math.Abs(atkRelMorale) >= 2.0 || math.Abs(defRelMorale) >= 2.0 {
		modifiersSummary += fmt.Sprintf(" | Faith Morale: %s %+.0f vs %s %+.0f", atk.Name, atkRelMorale, dfn.Name, defRelMorale)
	}
	if event.Terrain == "coastal" && (event.AttackerFleet > 0 || event.DefenderFleet > 0) {
		modifiersSummary += fmt.Sprintf(" | Fleet: %d %s vs %d %s",
			event.AttackerFleet, Pluralize(event.AttackerFleet, "ship", "ships"),
			event.DefenderFleet, Pluralize(event.DefenderFleet, "ship", "ships"))
	}
	if atk.Supply < 80.0 || dfn.Supply < 80.0 {
		modifiersSummary += fmt.Sprintf(" | Supply: %s %.0f%% vs %s %.0f%%", atk.Name, atk.Supply, dfn.Name, dfn.Supply)
	}
	if atk.FastCavalry > 0 || dfn.FastCavalry > 0 {
		modifiersSummary += fmt.Sprintf(" | Fast Cavalry: %s %s vs %s %s", atk.Name, FormatComma(atk.FastCavalry), dfn.Name, FormatComma(dfn.FastCavalry))
	}
	if atk.Chariots > 0 || dfn.Chariots > 0 {
		modifiersSummary += fmt.Sprintf(" | War Chariots: %s %d vs %s %d", atk.Name, atk.Chariots, dfn.Name, dfn.Chariots)
	}
	if weather != "Normal" {
		modifiersSummary += fmt.Sprintf(" | Weather: %s", weather)
	}
	if surpriseNote != "" {
		modifiersSummary += surpriseNote
	}

	willPlayerCommand := event.IsPlayerInvolved &&
		tacticChooser != nil &&
		(event.PlayerAlreadyPresent || playerVisits) &&
		dfn.Troops > 0 && atk.Troops > 0
	if willPlayerCommand && preBattleBrief != nil {
		preBattleBrief(modifiersSummary, navalReport)
	}

	var reports []BattleRoundReport
	maxRounds := 4
	winnerSide := "draw"
	overwhelmingVictory := false
	atkTotalCaptured := 0
	defTotalCaptured := 0
	visitedLate := event.IsPlayerInvolved && !event.PlayerAlreadyPresent && playerVisits

	captureRate := func(meSide, foeSide BattleSideState, myPre, foePre int) float64 {
		moraleGap := math.Max(0.0, foeSide.Morale-meSide.Morale)
		lowMorale := math.Max(0.0, 55.0-meSide.Morale)
		trainGap := math.Max(0.0, foeSide.Training-meSide.Training)
		lowTrain := math.Max(0.0, 65.0-meSide.Training)
		outnum := math.Max(0.0, (float64(foePre)/float64(max(1, myPre)))-1.25)
		return Clamp(
			0.04+moraleGap*0.0045+lowMorale*0.0045+trainGap*0.0040+lowTrain*0.0030+outnum*0.09,
			0.04, 0.55,
		)
	}

	syncSideSplit := func(s *BattleSideState) {
		if s.MilitiaTroops <= 0 {
			s.RegularTroops = s.Troops
			return
		}
		if s.Troops <= 0 {
			s.RegularTroops = 0
			s.MilitiaTroops = 0
			return
		}
		if s.RegularTroops <= 0 {
			s.MilitiaTroops = s.Troops
			return
		}
		tot := s.RegularTroops + s.MilitiaTroops
		if tot <= 0 {
			s.RegularTroops = s.Troops
			s.MilitiaTroops = 0
			return
		}
		// Keep RegularTroops + MilitiaTroops == Troops in sync as casualties accrue
		newMil := Clamp(int(math.Round(float64(s.Troops)*float64(s.MilitiaTroops)/float64(tot))), 0, s.Troops)
		s.MilitiaTroops = newMil
		s.RegularTroops = s.Troops - newMil
	}

	// The sick stand out of the first round. They are regular soldiers; militia called out this year
	// come fresh from home.
	layUp := func(s *BattleSideState, sick int) {
		syncSideSplit(s)
		sick = max(0, min(sick, s.RegularTroops, s.Troops-1))
		s.Sick = sick
		s.Troops -= sick
		s.RegularTroops -= sick
	}
	recoverSick := func() {
		for _, s := range []*BattleSideState{&atk, &dfn} {
			s.Troops += s.Sick
			s.RegularTroops += s.Sick
			s.Sick = 0
		}
	}

	if dfn.Troops <= 0 {
		wallAttrition := 0
		if defN.Fortifications >= 25.0 && atk.Troops > 0 {
			div := 1400.0
			if event.Terrain == "siege" {
				div = 600.0
			}
			wallAttrition = min(atk.Troops, int(float64(atk.Troops)*(defN.Fortifications/div)))
			atk.Troops = max(0, atk.Troops-wallAttrition)
		}
		if atk.Troops > 0 {
			winnerSide = "attacker"
			overwhelmingVictory = true
		} else {
			winnerSide = "draw"
		}
		wallMsg := ""
		if wallAttrition > 0 {
			wallMsg = fmt.Sprintf(" Local watchmen behind fortifications (%.0f) inflicted %s casualties before yielding.", defN.Fortifications, FormatComma(wallAttrition))
		}
		reports = append(reports, BattleRoundReport{
			RoundNum:                  1,
			AttackerTactic:            "phalanx_push",
			DefenderTactic:            "shield_wall",
			AttackerCasualties:        wallAttrition,
			DefenderCasualties:        0,
			AttackerMorale:            RoundTo(atk.Morale, 1),
			DefenderMorale:            0.0,
			CommanderControlledPlayer: false,
			Narrative:                 fmt.Sprintf("%s had no standing troops left to keep the field; %s advanced almost unopposed.%s", dfn.Name, atk.Name, wallMsg),
		})
	} else if atk.Troops <= 0 {
		winnerSide = "defender"
		reports = append(reports, BattleRoundReport{
			RoundNum:                  1,
			AttackerTactic:            "orderly_withdraw",
			DefenderTactic:            "shield_wall",
			AttackerCasualties:        0,
			DefenderCasualties:        0,
			AttackerMorale:            0.0,
			DefenderMorale:            RoundTo(dfn.Morale, 1),
			CommanderControlledPlayer: false,
			Narrative:                 fmt.Sprintf("%s's landing force was shattered at sea before reaching the shore!", atk.Name),
		})
	} else {
		brokeEarly := false
		for rnd := 1; rnd <= maxRounds; rnd++ {
			if rnd == 1 {
				layUp(&atk, event.AttackerSick)
				layUp(&dfn, event.DefenderSick)
			}
			sickTag := ""
			for _, s := range []*BattleSideState{&atk, &dfn} {
				if s.Sick > 0 {
					sickTag += fmt.Sprintf(" %s of %s's soldiers lay sick in camp.", FormatComma(s.Sick), s.Name)
				}
			}
			playerCommandsThisRound := false
			if event.IsPlayerInvolved && tacticChooser != nil {
				if event.PlayerAlreadyPresent || (visitedLate && rnd >= 2) {
					playerCommandsThisRound = true
				}
			}

			if visitedLate && rnd == 2 {
				if event.PlayerSide == "attacker" {
					atk.RulerCommanding = true
					atk.Morale = Clamp(atk.Morale+5.0, 0.0, 100.0)
				} else if event.PlayerSide == "defender" {
					dfn.RulerCommanding = true
					dfn.Morale = Clamp(dfn.Morale+5.0, 0.0, 100.0)
				}
			}

			atkWas, dfnWas := atk, dfn
			count := func(r *BattleRoundReport) { // before the sick return to the ranks
				r.AttackerReady, r.DefenderReady = atkWas.Troops, dfnWas.Troops
				r.AttackerLost, r.DefenderLost = atkWas.Troops-atk.Troops, dfnWas.Troops-dfn.Troops
				r.AttackerMoraleWas, r.DefenderMoraleWas = RoundTo(atkWas.Morale, 1), RoundTo(dfnWas.Morale, 1)
			}

			var atkTac, defTac string
			if playerCommandsThisRound && event.PlayerSide == "attacker" {
				atkTac = tacticChooser(atk, dfn, event.Terrain, rnd, reports)
			} else {
				atkTac = ChooseGeneralTactic(atk, dfn, event.Terrain, rnd, rng, reports)
			}
			if !slices.Contains(AllowedTacticsForSide(atk), atkTac) {
				atkTac = AllowedCombatTacticsForSide(atk)[0]
			}
			if playerCommandsThisRound && event.PlayerSide == "defender" {
				defTac = tacticChooser(dfn, atk, event.Terrain, rnd, reports)
			} else {
				defTac = ChooseGeneralTactic(dfn, atk, event.Terrain, rnd, rng, reports)
			}
			if !slices.Contains(AllowedTacticsForSide(dfn), defTac) {
				defTac = AllowedCombatTacticsForSide(dfn)[0]
			}

			// Handle withdrawal (fast cavalry screens own withdrawal or harries fleeing foe)
			if atkTac == "orderly_withdraw" || defTac == "orderly_withdraw" {
				var atkCas, defCas int
				var narr string
				withdrawRate := func(withdrawer, pursuer BattleSideState) (float64, string) {
					rate := rng.Uniform(0.04, 0.08)
					if withdrawer.FastCavalry > pursuer.FastCavalry+100 {
						cut := Clamp(float64(withdrawer.FastCavalry-pursuer.FastCavalry)/1000.0*0.35, 0.08, 0.35)
						rate *= 1.0 - cut
						return rate, fmt.Sprintf(" %s's fast horsemen screened the retreat.", withdrawer.Name)
					}
					if pursuer.FastCavalry > withdrawer.FastCavalry+100 {
						boost := Clamp(float64(pursuer.FastCavalry-withdrawer.FastCavalry)/1000.0*0.45, 0.10, 0.45)
						rate *= 1.0 + boost
						return rate, fmt.Sprintf(" %s's fast horsemen harried the withdrawing columns!", pursuer.Name)
					}
					return rate, ""
				}
				if atkTac == "orderly_withdraw" && defTac != "orderly_withdraw" {
					wRate, cavTxt := withdrawRate(atk, dfn)
					atkCas = min(atk.Troops, int(float64(atk.Troops)*wRate))
					defCas = min(dfn.Troops, max(0, int(float64(min(dfn.Troops, atk.Troops))*rng.Uniform(0.01, 0.03))))
					atk.Troops = max(0, atk.Troops-atkCas)
					dfn.Troops = max(0, dfn.Troops-defCas)
					if atk.FastCavalry > 0 {
						atk.FastCavalry = max(0, atk.FastCavalry-min(atk.FastCavalry, int(math.Round(float64(atk.FastCavalry)*wRate*0.8))))
					}
					winnerSide = "defender"
					overwhelmingVictory = float64(dfn.Troops) >= float64(max(1, atk.InitialTroops))*3.0
					narr = fmt.Sprintf("Round %d: %s executed an orderly withdrawal from the field, ceding victory to %s.%s", rnd, atk.Name, dfn.Name, cavTxt)
				} else if defTac == "orderly_withdraw" && atkTac != "orderly_withdraw" {
					wRate, cavTxt := withdrawRate(dfn, atk)
					defCas = min(dfn.Troops, int(float64(dfn.Troops)*wRate))
					atkCas = min(atk.Troops, max(0, int(float64(min(atk.Troops, dfn.Troops))*rng.Uniform(0.01, 0.03))))
					atk.Troops = max(0, atk.Troops-atkCas)
					dfn.Troops = max(0, dfn.Troops-defCas)
					if dfn.FastCavalry > 0 {
						dfn.FastCavalry = max(0, dfn.FastCavalry-min(dfn.FastCavalry, int(math.Round(float64(dfn.FastCavalry)*wRate*0.8))))
					}
					winnerSide = "attacker"
					overwhelmingVictory = float64(atk.Troops) >= float64(max(1, dfn.InitialTroops))*3.0
					narr = fmt.Sprintf("Round %d: %s withdrew in good order, leaving %s masters of the field.%s", rnd, dfn.Name, atk.Name, cavTxt)
				} else {
					atkCas = min(atk.Troops, int(float64(atk.Troops)*0.02))
					defCas = min(dfn.Troops, int(float64(dfn.Troops)*0.02))
					atk.Troops = max(0, atk.Troops-atkCas)
					dfn.Troops = max(0, dfn.Troops-defCas)
					winnerSide = "draw"
					narr = fmt.Sprintf("Round %d: Both armies broke off contact simultaneously after an indecisive standoff.", rnd)
				}
				reports = append(reports, BattleRoundReport{
					RoundNum:                  rnd,
					AttackerTactic:            atkTac,
					DefenderTactic:            defTac,
					AttackerCasualties:        atkCas,
					DefenderCasualties:        defCas,
					AttackerMorale:            RoundTo(atk.Morale, 1),
					DefenderMorale:            RoundTo(dfn.Morale, 1),
					CommanderControlledPlayer: playerCommandsThisRound,
					Narrative:                 narr,
				})
				count(&reports[len(reports)-1])
				if winnerSide != "draw" {
					reports[len(reports)-1].Edge = winnerSide
				}
				recoverSick()
				brokeEarly = true
				break
			}

			atkTerrain := atkDoc.TerrainBonuses[event.Terrain]
			defTerrain := defDoc.TerrainBonuses[event.Terrain]
			defHomeEdge := 0.0
			if !event.IsMeetingEngagement {
				homeEdges := map[string]float64{"siege": 0.22, "pass": 0.16, "river": 0.12, "hills": 0.10}
				baseHome, ok := homeEdges[event.Terrain]
				if !ok {
					baseHome = 0.03
				}
				defHomeEdge = baseHome + fortBonus
			}

			atkMatch := TacticMatchups[tacticPair{atkTac, defTac}]
			defMatch := TacticMatchups[tacticPair{defTac, atkTac}]

			// Veteran Roman maniples open lanes against charging war-chariots
			atkRomanLanes := atkTac == "chariot_shock" && dfn.DoctrineID == "roman" && dfn.Training >= 72.0 && !dfn.IsMilitiaForce()
			defRomanLanes := defTac == "chariot_shock" && atk.DoctrineID == "roman" && atk.Training >= 72.0 && !atk.IsMilitiaForce()
			if atkRomanLanes {
				atkMatch -= 0.14
				defMatch += 0.10
			}
			if defRomanLanes {
				defMatch -= 0.14
				atkMatch += 0.10
			}

			atkCmd := float64(atk.CommanderSkill-5) * 0.025
			if atk.RulerCommanding {
				atkCmd += 0.06
			}
			defCmd := float64(dfn.CommanderSkill-5) * 0.025
			if dfn.RulerCommanding {
				defCmd += 0.06
			}

			frontageExp := 0.88
			if event.Terrain == "pass" || event.Terrain == "siege" {
				frontageExp = 0.78
			}

			atkSupplyMult := 1.0
			if atk.Supply < 72.0 {
				atkSupplyMult = math.Max(0.45, 1.0-(72.0-atk.Supply)*(0.0035+float64(rnd-1)*0.0010))
			}
			defSupplyMult := 1.0
			if dfn.Supply < 72.0 {
				defSupplyMult = math.Max(0.45, 1.0-(72.0-dfn.Supply)*(0.0035+float64(rnd-1)*0.0010))
			}

			// Mounted wings, weather, cohesion, fatigue, and missile depletion modifiers
			muddy := isMuddyWeather(weather)
			hot := isHotWeather(weather)

			if atkTac == "skirmish_harass" {
				atk.SkirmishRounds++
			}
			if defTac == "skirmish_harass" {
				dfn.SkirmishRounds++
			}

			sideDynamicMult := func(mine, foe BattleSideState, myTac string) (mult float64, chScale float64) {
				mult = 1.0
				cavRatio := float64(mine.FastCavalry) / float64(max(800, mine.Troops))
				switch myTac {
				case "flank_cavalry":
					mult *= 1.0 + Clamp(cavRatio*0.22, 0.0, 0.20)
					if muddy {
						mult *= 0.90
					}
					if foe.Cohesion < 65.0 {
						mult *= 1.0 + Clamp((65.0-foe.Cohesion)*0.004, 0.0, 0.16)
					}
				case "skirmish_harass":
					mult *= 1.0 + Clamp(cavRatio*0.14, 0.0, 0.14)
					if muddy {
						mult *= 0.92
					}
					if mine.SkirmishRounds >= 3 {
						mult *= math.Max(0.52, 1.0-float64(mine.SkirmishRounds-2)*0.12)
					}
				case "feigned_retreat":
					if mine.FastCavalry > 0 {
						mult *= 1.0 + Clamp(cavRatio*0.40, 0.0, 0.10)
					}
				case "phalanx_push", "shield_wall":
					if mine.Cohesion < 65.0 {
						mult *= 1.0 - Clamp((65.0-mine.Cohesion)*0.0045, 0.0, 0.18)
					}
				case "chariot_shock":
					chScale = Clamp(float64(mine.Chariots)*35.0/float64(max(800, mine.Troops)), 0.45, 1.35)
					chTer := 0.0
					switch event.Terrain {
					case "plain":
						chTer = 0.22
					case "hills":
						chTer = -0.35
					case "river":
						chTer = -0.22
					}
					mult *= chScale * (1.0 + chTer)
					if muddy {
						mult *= 0.38
					}
				}
				if mine.Fatigue > 30.0 {
					mult *= 1.0 - Clamp((mine.Fatigue-30.0)*0.003, 0.0, 0.18)
				}
				return mult, chScale
			}

			atkDynMult, atkChScale := sideDynamicMult(atk, dfn, atkTac)
			defDynMult, defChScale := sideDynamicMult(dfn, atk, defTac)

			atkPower := math.Pow(float64(max(1, atk.Troops)), frontageExp) *
				doctrineTacticFit(atk.DoctrineID, atkTac) *
				atkTrainMult *
				(1.0 + atkVetBonus) *
				(0.75 + atk.Morale/240.0) *
				(1.0 + atkTerrain + atkMatch + atkCmd + navalEdgeAtk) *
				atkSupplyMult *
				atkDynMult *
				rng.Uniform(0.88, 1.14)
			defPower := math.Pow(float64(max(1, dfn.Troops)), frontageExp) *
				doctrineTacticFit(dfn.DoctrineID, defTac) *
				defCombinedSkillMult *
				(0.75 + dfn.Morale/240.0) *
				(1.0 + defTerrain + defMatch + defCmd + defHomeEdge - navalEdgeAtk) *
				defSupplyMult *
				defDynMult *
				rng.Uniform(0.88, 1.14)

			if atkTac == "feigned_retreat" && (atk.Morale < 48.0 || atk.Training < 62.0) && rng.Float64() < 0.35 {
				atkPower *= 0.65
			}
			if defTac == "feigned_retreat" && (dfn.Morale < 48.0 || dfn.Training < 62.0) && rng.Float64() < 0.35 {
				defPower *= 0.65
			}

			ratio := atkPower / math.Max(1.0, defPower)
			outmatched := math.Max(ratio, 1.0/math.Max(0.01, ratio))

			atkLossRate := Clamp(0.11/math.Max(0.12, ratio), 0.004, 0.62)
			defLossRate := Clamp(0.11*math.Min(8.0, ratio), 0.004, 0.62)
			swMult := 0.75
			if outmatched >= 3.0 {
				swMult = 0.85
			}
			if atkTac == "shield_wall" {
				atkLossRate *= swMult
			}
			if defTac == "shield_wall" {
				defLossRate *= swMult
			}

			defLethalityCap := 0.30
			if (event.Terrain == "siege" || event.Terrain == "pass") && defN.Fortifications >= 40.0 {
				defLethalityCap = 0.38
			}
			maxAtkInflict := max(1, int(float64(atk.Troops)*0.30))
			maxDefInflict := max(1, int(float64(dfn.Troops)*defLethalityCap))

			atkPreTroops := atk.Troops
			defPreTroops := dfn.Troops

			atkCas := min(atk.Troops, min(maxDefInflict, max(1, int(float64(atk.Troops)*atkLossRate))))
			defCas := min(dfn.Troops, min(maxAtkInflict, max(1, int(float64(dfn.Troops)*defLossRate))))
			atk.Troops = max(0, atk.Troops-atkCas)
			dfn.Troops = max(0, dfn.Troops-defCas)
			syncSideSplit(&atk)
			syncSideSplit(&dfn)

			// Mounted attrition (cavalry and wrecked war-chariots)
			applyMountedRoundLosses := func(s *BattleSideState, myTac, foeTac string, lossRate float64, romanLanes bool) {
				if s.FastCavalry > 0 {
					cavMult := 0.90
					if myTac == "flank_cavalry" {
						cavMult = 1.15
					} else if myTac == "shield_wall" {
						cavMult = 0.70
					}
					cavLost := min(s.FastCavalry, int(math.Round(float64(s.FastCavalry)*lossRate*cavMult)))
					s.FastCavalry = max(0, s.FastCavalry-cavLost)
				}
				if s.Chariots > 0 {
					if myTac == "chariot_shock" {
						wreckRate := rng.Uniform(0.20, 0.35)
						if foeTac == "skirmish_harass" || muddy || romanLanes {
							wreckRate = math.Min(0.48, wreckRate*1.25)
						}
						chLost := min(s.Chariots, max(1, int(math.Round(float64(s.Chariots)*wreckRate))))
						s.Chariots = max(0, s.Chariots-chLost)
					} else {
						chLost := min(s.Chariots, int(math.Round(float64(s.Chariots)*lossRate*0.45)))
						s.Chariots = max(0, s.Chariots-chLost)
					}
				}
			}
			applyMountedRoundLosses(&atk, atkTac, defTac, atkLossRate, atkRomanLanes)
			applyMountedRoundLosses(&dfn, defTac, atkTac, defLossRate, defRomanLanes)

			// Cohesion & Fatigue tactical arc (apply own fatigue/rally first, then enemy shocks symmetrically)
			var tacticFlavorNotes []string
			applyOwnFatigueAndCohesion := func(mine *BattleSideState, myTac string, myLossRate float64) {
				fatGain := 8.0
				switch myTac {
				case "phalanx_push":
					fatGain = 14.0
					if hot {
						fatGain *= 1.35
					}
				case "flank_cavalry":
					fatGain = 13.0
				case "chariot_shock":
					fatGain = 15.0
				case "shield_wall":
					fatGain = 3.0
				}
				if mine.Supply < 60.0 {
					fatGain *= 1.35
				}
				mine.Fatigue = RoundTo(Clamp(mine.Fatigue+fatGain, 0.0, 100.0), 1)

				cohDelta := -myLossRate * 24.0
				if myTac == "shield_wall" {
					cohDelta += 8.0
				}
				mine.Cohesion = RoundTo(Clamp(mine.Cohesion+cohDelta, 10.0, 100.0), 1)
			}
			applyEnemyCohesionShock := func(mine, foe *BattleSideState, myTac, foeTac string, myChScale float64, romanLanes bool) {
				foeCohLoss := 0.0
				switch myTac {
				case "chariot_shock":
					if muddy {
						tacticFlavorNotes = append(tacticFlavorNotes, fmt.Sprintf("%s's chariot wheels mired in the mud!", mine.Name))
					} else if romanLanes {
						foeCohLoss = rng.Uniform(3.0, 6.0)
						tacticFlavorNotes = append(tacticFlavorNotes, fmt.Sprintf("%s's disciplined maniples opened lanes to let the chariots pass!", foe.Name))
					} else if foeTac == "skirmish_harass" {
						foeCohLoss = rng.Uniform(3.0, 6.0)
						tacticFlavorNotes = append(tacticFlavorNotes, fmt.Sprintf("%s's missile screens shot down %s's chariot teams before impact!", foe.Name, mine.Name))
					} else if event.Terrain == "plain" || event.Terrain == "coastal" {
						foeCohLoss = rng.Uniform(14.0, 24.0) * Clamp(0.85+myChScale*0.25, 0.95, 1.20)
						tacticFlavorNotes = append(tacticFlavorNotes, fmt.Sprintf("%s's war-chariots tore into %s's formation, shattering its cohesion!", mine.Name, foe.Name))
					} else {
						foeCohLoss = rng.Uniform(5.0, 9.0)
					}
				case "skirmish_harass":
					if foeTac == "phalanx_push" || foeTac == "shield_wall" {
						foeCohLoss = rng.Uniform(10.0, 13.0)
					} else {
						foeCohLoss = rng.Uniform(7.0, 11.0)
					}
				}
				if foeCohLoss > 0 {
					foe.Cohesion = RoundTo(Clamp(foe.Cohesion-foeCohLoss, 10.0, 100.0), 1)
				}
			}
			applyOwnFatigueAndCohesion(&atk, atkTac, atkLossRate)
			applyOwnFatigueAndCohesion(&dfn, defTac, defLossRate)
			applyEnemyCohesionShock(&atk, &dfn, atkTac, defTac, atkChScale, atkRomanLanes)
			applyEnemyCohesionShock(&dfn, &atk, defTac, atkTac, defChScale, defRomanLanes)
			if atk.SkirmishRounds >= 3 && atkTac == "skirmish_harass" {
				tacticFlavorNotes = append(tacticFlavorNotes, fmt.Sprintf("%s's skirmishers ran low on arrows and javelins.", atk.Name))
			}
			if dfn.SkirmishRounds >= 3 && defTac == "skirmish_harass" {
				tacticFlavorNotes = append(tacticFlavorNotes, fmt.Sprintf("%s's skirmishers ran low on arrows and javelins.", dfn.Name))
			}
			if rnd == 1 && surpriseRound1Tag != "" {
				tacticFlavorNotes = append(tacticFlavorNotes, strings.TrimSpace(surpriseRound1Tag))
			}
			if hot && (atkTac == "phalanx_push" || defTac == "phalanx_push") && (atk.Fatigue >= 35.0 || dfn.Fatigue >= 35.0) {
				tacticFlavorNotes = append(tacticFlavorNotes, fmt.Sprintf("Scorching %s heat weighed heavily upon the armored foot.", strings.ToLower(weather)))
			}

			var atkMoraleDelta, defMoraleDelta float64
			if ratio >= 1.0 {
				atkMoraleDelta = math.Min(2.5, ratio-1.0)*14.0 - atkLossRate*52.0
				defMoraleDelta = -math.Min(3.5, ratio-1.0)*15.0 - defLossRate*52.0
			} else {
				invRatio := 1.0 / math.Max(0.10, ratio)
				defMoraleDelta = math.Min(2.5, invRatio-1.0)*14.0 - defLossRate*52.0
				atkMoraleDelta = -math.Min(3.5, invRatio-1.0)*15.0 - atkLossRate*52.0
			}
			atk.Morale = Clamp(atk.Morale+atkMoraleDelta, 0.0, 100.0)
			dfn.Morale = Clamp(dfn.Morale+defMoraleDelta, 0.0, 100.0)

			atkCapRnd := min(atkCas, int(float64(atkCas)*captureRate(atk, dfn, atkPreTroops, defPreTroops)))
			defCapRnd := min(defCas, int(float64(defCas)*captureRate(dfn, atk, defPreTroops, atkPreTroops)))

			var surrenderNotes []string
			if atk.Troops > 0 && float64(dfn.Troops) > float64(atk.Troops)*1.30 && atk.Morale < 36.0 {
				surrFrac := Clamp(
					(36.0-atk.Morale)*0.012+math.Max(0.0, (float64(dfn.Troops)/float64(max(1, atk.Troops)))-1.30)*0.08+math.Max(0.0, 65.0-atk.Training)*0.004,
					0.05, 0.55,
				)
				surrendered := min(atk.Troops, max(1, int(float64(atk.Troops)*surrFrac)))
				atk.Troops = max(0, atk.Troops-surrendered)
				syncSideSplit(&atk)
				atkCapRnd += surrendered
				surrenderNotes = append(surrenderNotes, fmt.Sprintf("%s %s soldiers laid down their arms and surrendered!", FormatComma(surrendered), atk.Name))
			}
			if dfn.Troops > 0 && float64(atk.Troops) > float64(dfn.Troops)*1.30 && dfn.Morale < 36.0 {
				surrFrac := Clamp(
					(36.0-dfn.Morale)*0.012+math.Max(0.0, (float64(atk.Troops)/float64(max(1, dfn.Troops)))-1.30)*0.08+math.Max(0.0, 65.0-dfn.Training)*0.004,
					0.05, 0.55,
				)
				surrendered := min(dfn.Troops, max(1, int(float64(dfn.Troops)*surrFrac)))
				dfn.Troops = max(0, dfn.Troops-surrendered)
				syncSideSplit(&dfn)
				defCapRnd += surrendered
				surrenderNotes = append(surrenderNotes, fmt.Sprintf("%s %s soldiers laid down their arms and surrendered!", FormatComma(surrendered), dfn.Name))
			}

			atkTotalCaptured += atkCapRnd
			defTotalCaptured += defCapRnd

			atkLabel := Tactics[atkTac].Name
			defLabel := Tactics[defTac].Name
			edge := ""
			edgeText := "Shield clashed on shield in a brutal, swaying struggle."
			if ratio > 1.15 {
				edge = "attacker"
				edgeText = fmt.Sprintf("%s seized the initiative and drove %s back!", atk.Name, dfn.Name)
			} else if ratio < 0.85 {
				edge = "defender"
				edgeText = fmt.Sprintf("%s held the upper hand and bloodied %s's ranks!", dfn.Name, atk.Name)
			}

			lateTag := ""
			if visitedLate && rnd == 1 {
				lateTag = " [You were still riding to the field; your general directed Round 1.]"
			} else if visitedLate && rnd == 2 {
				lateTag = " [You rode onto the field and took command in person!]"
			}

			var capParts []string
			if atkCapRnd > 0 {
				capParts = append(capParts, fmt.Sprintf("%s from %s", FormatComma(atkCapRnd), atk.Name))
			}
			if defCapRnd > 0 {
				capParts = append(capParts, fmt.Sprintf("%s from %s", FormatComma(defCapRnd), dfn.Name))
			}
			capTag := ""
			if len(capParts) > 0 {
				capTag = fmt.Sprintf(" [Prisoners taken: %s]", strings.Join(capParts, ", "))
			}
			surrTag := ""
			if len(surrenderNotes) > 0 {
				surrTag = " " + strings.Join(surrenderNotes, " ")
			}
			flavorTag := ""
			if len(tacticFlavorNotes) > 0 {
				flavorTag = " " + strings.Join(tacticFlavorNotes, " ")
			}

			narr := fmt.Sprintf(
				"Round %d: %s used %s vs %s's %s. %s Losses: %s -%s, %s -%s.%s%s%s%s%s",
				rnd, atk.Name, atkLabel, dfn.Name, defLabel, edgeText,
				atk.Name, FormatComma(atkCas), dfn.Name, FormatComma(defCas),
				flavorTag, capTag, surrTag, sickTag, lateTag,
			)
			reports = append(reports, BattleRoundReport{
				RoundNum:                  rnd,
				AttackerTactic:            atkTac,
				DefenderTactic:            defTac,
				AttackerCasualties:        atkCas,
				DefenderCasualties:        defCas,
				AttackerMorale:            RoundTo(atk.Morale, 1),
				DefenderMorale:            RoundTo(dfn.Morale, 1),
				CommanderControlledPlayer: playerCommandsThisRound,
				Narrative:                 narr,
				AttackerCaptured:          atkCapRnd,
				DefenderCaptured:          defCapRnd,
				Edge:                      edge,
			})
			count(&reports[len(reports)-1])

			recoverSick() // back in the ranks for the next round, or caught up in the rout

			// Check for rout / break (fast cavalry accelerates pursuit and captures)
			if dfn.Troops <= 0 || dfn.Morale < 18.0 || float64(dfn.Troops) < float64(dfn.InitialTroops)*0.25 {
				winnerSide = "attacker"
				troopAdv := float64(atk.Troops) / float64(max(1, dfn.Troops))
				routSeverity := math.Max(outmatched, troopAdv*0.75)
				routFrac := Clamp(0.14+math.Max(0.0, routSeverity-2.0)*0.18, 0.14, 0.85)
				baseCap := 0.30
				if routSeverity >= 2.8 {
					baseCap = 0.55
				}
				routCapShare := Clamp(
					baseCap+math.Max(0.0, atk.Morale-dfn.Morale)*0.0025+math.Max(0.0, atk.Training-dfn.Training)*0.0025,
					0.25, 0.75,
				)
				pursuitNote := ""
				if atk.FastCavalry < 150 && atkDoc.Cavalry < 0.95 {
					routFrac *= 0.80
				} else if atk.FastCavalry > dfn.FastCavalry+100 {
					adv := Clamp(float64(atk.FastCavalry-dfn.FastCavalry)/1200.0, 0.0, 1.0)
					routFrac = Clamp(routFrac+adv*0.22, 0.14, 0.88)
					routCapShare = Clamp(routCapShare+adv*0.18, 0.25, 0.82)
					pursuitNote = fmt.Sprintf(" Fast horsemen of %s swept down the fleeing host in ruthless pursuit!", atk.Name)
				}
				routExtra := min(dfn.Troops, int(float64(dfn.Troops)*routFrac))
				dfn.Troops = max(0, dfn.Troops-routExtra)
				routCaptured := min(routExtra, int(float64(routExtra)*routCapShare))
				defTotalCaptured += routCaptured
				reports[len(reports)-1].DefenderCaptured += routCaptured
				reports[len(reports)-1].DefenderLost += routExtra
				if routSeverity >= 2.8 {
					overwhelmingVictory = true
					routCapTxt := ""
					if routCaptured > 0 {
						routCapTxt = fmt.Sprintf(" (%s taken prisoner in the rout)", FormatComma(routCaptured))
					}
					reports[len(reports)-1].Narrative += fmt.Sprintf(" Overwhelmed and encircled, %s's remnant was shattered%s!%s", dfn.Name, routCapTxt, pursuitNote)
				} else {
					capNote := ""
					if routCaptured > 0 {
						capNote = fmt.Sprintf(" (%s captured)", FormatComma(routCaptured))
					}
					reports[len(reports)-1].Narrative += fmt.Sprintf(" %s's line broke in rout%s!%s", dfn.Name, capNote, pursuitNote)
				}
				brokeEarly = true
				break
			}
			if atk.Troops <= 0 || atk.Morale < 18.0 || float64(atk.Troops) < float64(atk.InitialTroops)*0.25 {
				winnerSide = "defender"
				troopAdv := float64(dfn.Troops) / float64(max(1, atk.Troops))
				routSeverity := math.Max(outmatched, troopAdv*0.75)
				routFrac := Clamp(0.14+math.Max(0.0, routSeverity-2.0)*0.18, 0.14, 0.85)
				baseCap := 0.30
				if routSeverity >= 2.8 {
					baseCap = 0.55
				}
				routCapShare := Clamp(
					baseCap+math.Max(0.0, dfn.Morale-atk.Morale)*0.0025+math.Max(0.0, dfn.Training-atk.Training)*0.0025,
					0.25, 0.75,
				)
				pursuitNote := ""
				if dfn.FastCavalry < 150 && defDoc.Cavalry < 0.95 {
					routFrac *= 0.80
				} else if dfn.FastCavalry > atk.FastCavalry+100 {
					adv := Clamp(float64(dfn.FastCavalry-atk.FastCavalry)/1200.0, 0.0, 1.0)
					routFrac = Clamp(routFrac+adv*0.22, 0.14, 0.88)
					routCapShare = Clamp(routCapShare+adv*0.18, 0.25, 0.82)
					pursuitNote = fmt.Sprintf(" Fast horsemen of %s swept down the fleeing host in ruthless pursuit!", dfn.Name)
				}
				routExtra := min(atk.Troops, int(float64(atk.Troops)*routFrac))
				atk.Troops = max(0, atk.Troops-routExtra)
				routCaptured := min(routExtra, int(float64(routExtra)*routCapShare))
				atkTotalCaptured += routCaptured
				reports[len(reports)-1].AttackerCaptured += routCaptured
				reports[len(reports)-1].AttackerLost += routExtra
				if routSeverity >= 2.8 {
					overwhelmingVictory = true
					routCapTxt := ""
					if routCaptured > 0 {
						routCapTxt = fmt.Sprintf(" (%s taken prisoner in the rout)", FormatComma(routCaptured))
					}
					reports[len(reports)-1].Narrative += fmt.Sprintf(" Overwhelmed and encircled, %s's small host was shattered%s!%s", atk.Name, routCapTxt, pursuitNote)
				} else {
					capNote := ""
					if routCaptured > 0 {
						capNote = fmt.Sprintf(" (%s captured)", FormatComma(routCaptured))
					}
					reports[len(reports)-1].Narrative += fmt.Sprintf(" %s's line shattered in retreat%s!%s", atk.Name, capNote, pursuitNote)
				}
				brokeEarly = true
				break
			}
		}

		if !brokeEarly {
			atkScore := atk.Morale + (float64(atk.Troops)/float64(max(1, atk.InitialTroops)))*35.0
			defScore := dfn.Morale + (float64(dfn.Troops)/float64(max(1, dfn.InitialTroops)))*35.0
			if atkScore > defScore+6.0 {
				winnerSide = "attacker"
			} else if defScore > atkScore+6.0 {
				winnerSide = "defender"
			} else {
				winnerSide = "draw"
			}
		}
	}

	atkTotalLoss := max(0, atk.InitialTroops-atk.Troops)
	defTotalLoss := max(0, dfn.InitialTroops-dfn.Troops)
	atkTotalCaptured = min(atkTotalLoss, atkTotalCaptured)
	defTotalCaptured = min(defTotalLoss, defTotalCaptured)

	atkCapStr := ""
	if atkTotalCaptured > 0 {
		atkCapStr = fmt.Sprintf(", %s captured", FormatComma(atkTotalCaptured))
	}
	defCapStr := ""
	if defTotalCaptured > 0 {
		defCapStr = fmt.Sprintf(", %s captured", FormatComma(defTotalCaptured))
	}

	meetPrefix := ""
	if event.IsMeetingEngagement {
		meetPrefix = "MEETING ENGAGEMENT: "
	}
	terrainLoc := fmt.Sprintf("on %s ground", event.Terrain)
	if event.Terrain == "siege" {
		terrainLoc = "in the siege"
	}
	var summary string
	switch winnerSide {
	case "attacker":
		summary = fmt.Sprintf(
			"%sVICTORY FOR %s %s! (%s lost %s%s; %s lost %s%s).",
			meetPrefix, strings.ToUpper(atk.Name), terrainLoc, atk.Name, FormatComma(atkTotalLoss), atkCapStr, dfn.Name, FormatComma(defTotalLoss), defCapStr,
		)
	case "defender":
		summary = fmt.Sprintf(
			"%sVICTORY FOR %s %s! (%s lost %s%s; %s lost %s%s).",
			meetPrefix, strings.ToUpper(dfn.Name), terrainLoc, dfn.Name, FormatComma(defTotalLoss), defCapStr, atk.Name, FormatComma(atkTotalLoss), atkCapStr,
		)
	default:
		summary = fmt.Sprintf(
			"%sBLOODY STALEMATE between %s and %s! (%s lost %s%s; %s lost %s%s).",
			meetPrefix, atk.Name, dfn.Name, atk.Name, FormatComma(atkTotalLoss), atkCapStr, dfn.Name, FormatComma(defTotalLoss), defCapStr,
		)
	}

	// Split defender casualties & captures between regulars and militia (unarmored militia bleed ~1.15x faster)
	defMilLoss := 0
	defMilCap := 0
	if defMil > 0 && defTotalLoss > 0 {
		if defReg <= 0 {
			defMilLoss = min(defMil, defTotalLoss)
			defMilCap = min(defMilLoss, defTotalCaptured)
		} else {
			milWeight := float64(defMil) * 1.15
			regWeight := float64(defReg)
			milShare := milWeight / math.Max(1.0, milWeight+regWeight)
			defMilLoss = int(math.Round(float64(defTotalLoss) * milShare))
			defMilLoss = Clamp(defMilLoss, max(0, defTotalLoss-defReg), min(defMil, defTotalLoss))
			if defTotalCaptured > 0 {
				defRegLoss := defTotalLoss - defMilLoss
				defMilCap = int(math.Round(float64(defTotalCaptured) * float64(defMilLoss) / float64(max(1, defTotalLoss))))
				defMilCap = Clamp(defMilCap, max(0, defTotalCaptured-defRegLoss), min(defMilLoss, defTotalCaptured))
			}
		}
	}

	atkCavLoss := max(0, atkInitialCav-atk.FastCavalry)
	defCavLoss := max(0, defInitialCav-dfn.FastCavalry)
	atkChLoss := max(0, atkInitialCh-atk.Chariots)
	defChLoss := max(0, defInitialCh-dfn.Chariots)

	return BattleResult{
		AttackerID:              atk.NationID,
		DefenderID:              dfn.NationID,
		Terrain:                 event.Terrain,
		WinnerSide:              winnerSide,
		AttackerLosses:          atkTotalLoss,
		DefenderLosses:          defTotalLoss,
		DefenderMilitiaInitial:  defMil,
		DefenderMilitiaLosses:   defMilLoss,
		DefenderMilitiaCaptured: defMilCap,
		AttackerCavalryLosses:   atkCavLoss,
		DefenderCavalryLosses:   defCavLoss,
		AttackerChariotLosses:   atkChLoss,
		DefenderChariotLosses:   defChLoss,
		AttackerFleetLosses:     atkFleetLoss,
		DefenderFleetLosses:     defFleetLoss,
		Weather:                 weather,
		RoundsFought:            len(reports),
		PlayerVisitedLate:       visitedLate,
		RoundReports:            reports,
		Summary:                 summary,
		NavalReport:             navalReport,
		ModifiersSummary:        modifiersSummary,
		OverwhelmingVictory:     overwhelmingVictory,
		AttackerCaptured:        atkTotalCaptured,
		DefenderCaptured:        defTotalCaptured,
		IsMeetingEngagement:     event.IsMeetingEngagement,
		AttackerVeteranBonus:    atkVetBonus,
		DefenderVeteranBonus:    defVetBonus,
		AttackerInitial:         atk.InitialTroops,
		DefenderInitial:         dfn.InitialTroops,
		AttackerSick:            event.AttackerSick,
		DefenderSick:            event.DefenderSick,
	}
}

func liberateVictorsCaptives(world *WorldState, victor, defeated *Nation) string {
	freedMil, toArm, toCiv := world.ReleaseMilitaryPrisonersDetailed(defeated.ID, victor.ID, -1)
	freedCiv := world.ReleaseCivilianCaptives(defeated.ID, victor.ID, -1)
	freedPriests := world.ReleaseCapturedPriests(defeated.ID, victor.ID, -1)
	var parts []string
	if freedMil > 0 {
		if toCiv > 0 {
			parts = append(parts, fmt.Sprintf("%s captured soldiers (%s to ranks, %s demobilized as civilians)",
				FormatComma(freedMil), FormatComma(toArm), FormatComma(toCiv)))
		} else {
			parts = append(parts, fmt.Sprintf("%s captured soldiers", FormatComma(freedMil)))
		}
	}
	if freedCiv > 0.0 {
		parts = append(parts, fmt.Sprintf("%.1fk raided civilians", freedCiv))
	}
	if freedPriests > 0 {
		parts = append(parts, fmt.Sprintf("%d captured %s", freedPriests, Pluralize(freedPriests, "priest", "priests")))
	}
	if len(parts) == 0 {
		return ""
	}
	msg := fmt.Sprintf("CAPTIVES LIBERATED! %s returned home from %s to %s!",
		strings.Join(parts, " and "), defeated.ShortName, victor.ShortName)
	world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, msg))
	return msg
}

func endCampaignAndReturnRuler(world *WorldState, camp *Campaign, notes *[]string) {
	atk := world.Nations[camp.AttackerID]
	world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool { return c == camp })
	if atk != nil && atk.RulerLocation == camp.ID {
		if camp.DistanceYears <= 1 {
			atk.RulerLocation = "capital"
			*notes = append(*notes, fmt.Sprintf("The ruler of %s marched back to %s with the returning host.", atk.ShortName, atk.Capital))
		} else {
			atk.RulerLocation = "returning"
			*notes = append(*notes, fmt.Sprintf(
				"The distant campaign ended, but the long journey home means %s's ruler will not reach %s before next spring's council!",
				atk.ShortName, atk.Capital,
			))
		}
	}
}

// ApplyBattleAndCampaignOutcome applies casualties, prisoners/slaves, plunder, conquest, tribute, and campaign progress.
func ApplyBattleAndCampaignOutcome(world *WorldState, campaign *Campaign, result BattleResult, rng *RNG) []string {
	var notes []string
	atk := world.Nations[campaign.AttackerID]
	dfn := world.Nations[campaign.DefenderID]

	if result.AttackerCaptured > 0 {
		enslaved := world.CaptureMilitary(dfn.ID, atk.ID, result.AttackerCaptured)
		if dfn.ID == world.PlayerID {
			if enslaved {
				notes = append(notes, fmt.Sprintf("Enslaved %s captured %s soldiers (added %.2fk foreign slaves; Slave Unrest %.0f).",
					FormatComma(result.AttackerCaptured), atk.ShortName, float64(result.AttackerCaptured)/1000.0, dfn.SlaveUnrest))
			} else {
				notes = append(notes, fmt.Sprintf("Held %s captured %s soldiers in prisoner camps (annual guard & ration upkeep applies).",
					FormatComma(result.AttackerCaptured), atk.ShortName))
			}
		}
	}
	defMilCap := min(result.DefenderCaptured, result.DefenderMilitiaCaptured)
	defRegCap := max(0, result.DefenderCaptured-defMilCap)
	if defRegCap > 0 {
		enslaved := world.CaptureMilitary(atk.ID, dfn.ID, defRegCap)
		if atk.ID == world.PlayerID {
			if enslaved {
				notes = append(notes, fmt.Sprintf("Enslaved %s captured %s soldiers (added %.2fk foreign slaves; Slave Unrest %.0f).",
					FormatComma(defRegCap), dfn.ShortName, float64(defRegCap)/1000.0, atk.SlaveUnrest))
			} else {
				notes = append(notes, fmt.Sprintf("Held %s captured %s soldiers in prisoner camps (annual guard & ration upkeep applies).",
					FormatComma(defRegCap), dfn.ShortName))
			}
		}
	}
	if defMilCap > 0 {
		enslaved := world.CaptureCivilians(atk.ID, dfn.ID, float64(defMilCap)/1000.0)
		if atk.ID == world.PlayerID {
			if enslaved {
				notes = append(notes, fmt.Sprintf("Enslaved %s captured %s militiamen as civilian captives (added %.2fk foreign slaves; Slave Unrest %.0f).",
					FormatComma(defMilCap), dfn.ShortName, float64(defMilCap)/1000.0, atk.SlaveUnrest))
			} else {
				notes = append(notes, fmt.Sprintf("Held %s captured %s militiamen as civilian prisoners (annual upkeep applies).",
					FormatComma(defMilCap), dfn.ShortName))
			}
		}
	}

	atkPermFrac := 0.72
	if result.OverwhelmingVictory && result.WinnerSide == "defender" {
		atkPermFrac = 0.92
	}
	defPermFrac := 0.72
	if result.OverwhelmingVictory && result.WinnerSide == "attacker" {
		defPermFrac = 0.92
	}
	atkNonCap := max(0, result.AttackerLosses-result.AttackerCaptured)
	atkPermLoss := int(float64(atkNonCap) * atkPermFrac)
	atkRecovered := atkNonCap - atkPermLoss

	defRegLoss := max(0, result.DefenderLosses-result.DefenderMilitiaLosses)
	defRegNonCap := max(0, defRegLoss-defRegCap)
	defRegPermLoss := int(float64(defRegNonCap) * defPermFrac)
	defRegRecovered := defRegNonCap - defRegPermLoss

	defMilNonCap := max(0, result.DefenderMilitiaLosses-defMilCap)
	defMilPermLoss := int(float64(defMilNonCap) * defPermFrac)
	defMilRecovered := defMilNonCap - defMilPermLoss
	defRecovered := defRegRecovered + defMilRecovered

	atkTotalRemoved := min(atk.StandingTroops, atkPermLoss+result.AttackerCaptured)
	defRegTotalRemoved := min(dfn.StandingTroops, defRegPermLoss+defRegCap)
	defMilTotalRemoved := min(dfn.MilitiaTroops, defMilPermLoss+defMilCap)

	atk.StandingTroops = max(0, atk.StandingTroops-atkTotalRemoved)
	dfn.StandingTroops = max(0, dfn.StandingTroops-defRegTotalRemoved)
	dfn.MilitiaTroops = max(0, dfn.MilitiaTroops-defMilTotalRemoved)
	atk.RemoveTroopsProportionally(atkTotalRemoved)
	dfn.RemoveTroopsProportionally(defRegTotalRemoved)
	atk.BattleDeathsThisYearK = RoundTo(atk.BattleDeathsThisYearK+float64(atkPermLoss)/1000.0, 3)
	dfn.BattleDeathsThisYearK = RoundTo(dfn.BattleDeathsThisYearK+float64(defRegPermLoss+defMilPermLoss)/1000.0, 3)
	atk.LastDeathsK = RoundTo(atk.LastDeathsK+float64(atkPermLoss)/1000.0, 2)
	dfn.LastDeathsK = RoundTo(dfn.LastDeathsK+float64(defRegPermLoss+defMilPermLoss)/1000.0, 2)

	if result.DefenderMilitiaInitial > 0 && (dfn.ID == world.PlayerID || atk.ID == world.PlayerID) {
		notes = append(notes, fmt.Sprintf(
			"Home militia toll (%s): %s engaged, %s killed, %s captured, %s still under arms until year's end.",
			dfn.ShortName, FormatComma(result.DefenderMilitiaInitial), FormatComma(defMilPermLoss), FormatComma(defMilCap), FormatComma(dfn.MilitiaTroops),
		))
	}

	if atk.ID == world.PlayerID && atkRecovered >= 100 {
		notes = append(notes, fmt.Sprintf("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(atkRecovered), atk.ShortName))
	}
	if dfn.ID == world.PlayerID && defRecovered >= 100 {
		notes = append(notes, fmt.Sprintf("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(defRecovered), dfn.ShortName))
	}
	atk.Fleet = max(0, atk.Fleet-result.AttackerFleetLosses)
	dfn.Fleet = max(0, dfn.Fleet-result.DefenderFleetLosses)
	atk.FastCavalry = max(0, atk.FastCavalry-result.AttackerCavalryLosses)
	dfn.FastCavalry = max(0, dfn.FastCavalry-result.DefenderCavalryLosses)
	atk.Chariots = max(0, atk.Chariots-result.AttackerChariotLosses)
	dfn.Chariots = max(0, dfn.Chariots-result.DefenderChariotLosses)

	campaign.TroopsCommitted = min(atk.StandingTroops, max(0, campaign.TroopsCommitted-result.AttackerLosses))
	campaign.CavalryCommitted = min(atk.FastCavalry, max(0, campaign.CavalryCommitted-result.AttackerCavalryLosses))
	campaign.ChariotsCommitted = min(atk.Chariots, max(0, campaign.ChariotsCommitted-result.AttackerChariotLosses))
	campaign.FleetCommitted = min(atk.Fleet, max(0, campaign.FleetCommitted-result.AttackerFleetLosses))
	campaign.TurnsActive++
	campaign.SurpriseAttack = false

	if campaignBySea(campaign, atk, dfn) &&
		result.AttackerFleetLosses > result.DefenderFleetLosses &&
		campaign.FleetCommitted < ShipsNeeded(campaign.TroopsCommitted) {
		if campaign.SupplyLevel <= 0 {
			campaign.SupplyLevel = 100.0
		}
		campaign.SupplyLevel = RoundTo(math.Max(15.0, campaign.SupplyLevel-22.0), 1)
		if atk.ID == world.PlayerID {
			notes = append(notes, fmt.Sprintf(
				"Loss of warships disrupted our sea supply lines against %s (supply dropped to %.0f%%).",
				dfn.ShortName, campaign.SupplyLevel,
			))
		}
	}

	world.AdjustRelation(atk.ID, dfn.ID, -6)

	atkRulerPresent := campaign.RulerPresent && atk.RulerLocation == campaign.ID
	defRulerPresent := campaign.Objective == "besiege_capital" && dfn.RulerLocation == "capital"
	switch result.WinnerSide {
	case "attacker":
		atk.General.BattlesWon++
		dfn.General.BattlesLost++
		notes = append(notes, applyPostBattleGeneralPolitics(atk, dfn, atkRulerPresent, defRulerPresent, campaign.GeneralName, dfn.General.Name, result.OverwhelmingVictory, rng)...)
		atk.Prestige = Clamp(atk.Prestige+4.5, 0.0, 100.0)
		dfn.Prestige = Clamp(dfn.Prestige-4.0, 0.0, 100.0)
		dfn.Stability = Clamp(dfn.Stability-4.5, 0.0, 100.0)
		progressGain := 48.0
		if campaign.Objective == "raid" || campaign.Objective == "naval_raid" {
			progressGain = 55.0
		}
		if campaign.SupplyMode == "forage" && campaign.Objective != "raid" && campaign.Objective != "naval_raid" {
			progressGain = math.Max(25.0, progressGain-7.0)
		}
		if campaign.Objective == "besiege_capital" && dfn.GrainStores < 18.0 && !defenderHasSeaLifeline(world, campaign, atk, dfn) {
			progressGain += 12.0
			notes = append(notes, fmt.Sprintf("Hunger within the walls of %s hastened the siege!", dfn.Capital))
		}
		if result.OverwhelmingVictory {
			if dfn.StandingTroops+dfn.MilitiaTroops < 900 {
				if campaign.Objective == "conquer_border" {
					progressGain += 30.0
				} else if campaign.Objective == "besiege_capital" {
					if dfn.Fortifications < 55.0 || campaign.TurnsActive >= 2 {
						progressGain += 40.0
					} else {
						progressGain += 28.0
					}
				}
				notes = append(notes, fmt.Sprintf(
					"DECISIVE COLLAPSE: With %s's remaining defenders shattered or in flight, %s's host swept forward rapidly!",
					dfn.ShortName, atk.ShortName,
				))
			} else {
				progressGain += 16.0
			}
		}
		campaign.Progress += progressGain
	case "defender":
		dfn.General.BattlesWon++
		atk.General.BattlesLost++
		notes = append(notes, applyPostBattleGeneralPolitics(dfn, atk, defRulerPresent, atkRulerPresent, dfn.General.Name, campaign.GeneralName, result.OverwhelmingVictory, rng)...)
		dfn.Prestige = Clamp(dfn.Prestige+4.5, 0.0, 100.0)
		atk.Prestige = Clamp(atk.Prestige-4.0, 0.0, 100.0)
		atk.Stability = Clamp(atk.Stability-4.5, 0.0, 100.0)
		campaign.Progress -= 35.0
	default:
		campaign.Progress += 15.0
	}

	campaignEnded := false
	if result.WinnerSide == "defender" || campaign.TroopsCommitted < 900 {
		notes = append(notes, fmt.Sprintf("%s's host marching against %s was repulsed and withdrew!", atk.ShortName, dfn.ShortName))
		campaignEnded = true
	} else if (campaign.Objective == "raid" || campaign.Objective == "naval_raid") && result.WinnerSide == "attacker" {
		plunderCoin := math.Min(dfn.Treasury*0.25, rng.Uniform(35.0, 85.0))
		plunderGrain := math.Min(dfn.GrainStores*0.22, rng.Uniform(18.0, 42.0))
		captives := RoundTo(math.Min(rng.Uniform(1.8, 4.5), math.Max(0.0, dfn.Smallholders-50.0)), 3)
		dfn.Treasury = math.Max(0.0, dfn.Treasury-plunderCoin)
		atk.Treasury += plunderCoin
		dfn.GrainStores = math.Max(0.0, dfn.GrainStores-plunderGrain)
		atk.GrainStores += plunderGrain
		dfn.Smallholders -= captives
		enslaved := world.CaptureCivilians(atk.ID, dfn.ID, captives)
		raidCapLoss := math.Min(2.5, math.Max(0.0, dfn.Greer.Capital-12.0))
		dfn.Greer.Capital -= raidCapLoss
		dfn.Greer.SyncWorks(dfn.ID)
		dfn.Greer.Waste += raidCapLoss
		capDisp := "held as prisoners"
		if enslaved {
			capDisp = "enslaved"
		}
		notes = append(notes, fmt.Sprintf(
			"RAID SUCCEEDED! %s carried off %.0f %s, %.0fk grain, and %.1fk captives (%s) from %s.",
			atk.ShortName, plunderCoin, dfn.CurrencyName, plunderGrain, captives, capDisp, dfn.ShortName,
		))

		// Possible temple raid: plunder temple treasuries & capture high-value priests for ransom
		templeChance := 0.25 + (dfn.Religion.TempleNetwork/100.0)*0.30
		if atk.Religion.StateReligionID == dfn.Religion.StateReligionID {
			templeChance *= 0.35
		} else if ReligionsShareParent(atk.Religion.StateReligionID, dfn.Religion.StateReligionID) {
			templeChance *= 0.65
		} else if Religions[atk.Religion.StateReligionID].Intolerant {
			templeChance *= 1.25
		}
		if (dfn.Religion.TempleWealth >= 8.0 || dfn.Religion.TempleNetwork >= 15.0) && rng.Float64() < Clamp(templeChance, 0.10, 0.72) {
			templeLoot := RoundTo(math.Min(120.0, dfn.Religion.TempleWealth*rng.Uniform(0.22, 0.42)), 1)
			dfn.Religion.TempleWealth = math.Max(0.0, dfn.Religion.TempleWealth-templeLoot)
			atk.Treasury += templeLoot
			dfn.Religion.TempleNetwork = Clamp(dfn.Religion.TempleNetwork-rng.Uniform(2.0, 4.5), 5.0, 100.0)

			// Same-faith sacrilege angers the raider's own priesthood; rival-faith spoils please zealous priests
			sacrilegeNote := ""
			if atk.Religion.StateReligionID == dfn.Religion.StateReligionID {
				atk.Religion.PriesthoodSatisfaction = Clamp(atk.Religion.PriesthoodSatisfaction-6.0, 0.0, 100.0)
				sacrilegeNote = fmt.Sprintf(" (Sacrilege angered %s's own priests: -6 Satisfaction)", atk.ShortName)
			} else if Religions[atk.Religion.StateReligionID].UrgesConquest {
				share := RoundTo(templeLoot*0.25, 1)
				atk.Religion.TempleWealth += share
				atk.Religion.PriesthoodSatisfaction = Clamp(atk.Religion.PriesthoodSatisfaction+4.0, 0.0, 100.0)
			}

			priestsCaptured := 0
			if rng.Float64() < 0.68 {
				maxPriests := max(5, int(dfn.Religion.TempleNetwork/7.5))
				priestsCaptured = rng.Range(3, min(14, maxPriests))
				world.CapturePriests(atk.ID, dfn.ID, priestsCaptured)
			}
			satDrop := RoundTo(5.0+float64(priestsCaptured)*0.85, 1)
			dfn.Religion.PriesthoodSatisfaction = Clamp(dfn.Religion.PriesthoodSatisfaction-satDrop, 0.0, 100.0)
			dfn.Stability = Clamp(dfn.Stability-2.5, 0.0, 100.0)
			world.AdjustRelation(atk.ID, dfn.ID, -8)

			var templeMsg string
			lootDesc := fmt.Sprintf("%.0f %s", templeLoot, dfn.CurrencyName)
			if templeLoot < 1.0 {
				lootDesc = "sacred relics"
			}
			if priestsCaptured > 0 {
				templeMsg = fmt.Sprintf(
					"TEMPLE RAIDED! %s looted %s from sanctuaries of %s in %s and captured %d %s for high ransom (%s outraged: -%.0f Satisfaction)!%s",
					atk.ShortName, lootDesc, Religions[dfn.Religion.StateReligionID].ShortName, dfn.ShortName,
					priestsCaptured, Pluralize(priestsCaptured, "priest", "priests"), thePriesthood(dfn.Religion.PriesthoodName), satDrop, sacrilegeNote,
				)
			} else {
				templeMsg = fmt.Sprintf(
					"TEMPLE RAIDED! %s plundered %s from shrines of %s in %s (%s outraged: -%.0f Satisfaction)!%s",
					atk.ShortName, lootDesc, Religions[dfn.Religion.StateReligionID].ShortName, dfn.ShortName,
					thePriesthood(dfn.Religion.PriesthoodName), satDrop, sacrilegeNote,
				)
			}
			notes = append(notes, templeMsg)
			if atk.ID == world.PlayerID || dfn.ID == world.PlayerID {
				world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, templeMsg))
			}
		}
		campaignEnded = true
	} else if campaign.Objective == "conquer_border" && campaign.Progress >= 75.0 {
		if dfn.Provinces > 1 {
			// The map first: it is settled against the counts, which must still agree with it.
			conqueredProv, gotSpec := world.conquerProvinceSpec(campaign)
			provShare := 1.0 / float64(max(2, dfn.Provinces))
			dfn.Provinces--
			atk.Provinces++

			// Population shifts proportionally to the conquered province's share of the realm.
			// Outer provinces carry most rural labor (freeholders + domestic estate slaves/helots)
			// while the capital retains a larger share of urban folk.
			ruralShare := Clamp(provShare*0.85, 0.12, 0.48)
			if conqueredProv.Kind == "breadbasket" {
				ruralShare = math.Min(0.55, ruralShare*1.15)
			}
			urbanShare := provShare * 0.55
			if conqueredProv.Kind == "port" {
				urbanShare = math.Min(0.55, provShare*0.75)
			}

			// Freeholders & realistic war captives (~4%, capped at 12k; most peasants stay on their farms)
			shiftedFarmers := RoundTo(math.Min(dfn.Smallholders*ruralShare, math.Max(0.0, dfn.Smallholders-60.0)), 3)
			dfn.Smallholders -= shiftedFarmers
			capturedK := RoundTo(math.Min(12.0, shiftedFarmers*0.04), 3)
			annexedK := RoundTo(shiftedFarmers-capturedK, 3)
			atk.Smallholders += annexedK

			// Domestic slaves / estate laborers transfer with the annexed countryside (foreign captive cohorts remain tracked)
			foreignSlaves, _, _ := dfn.ForeignSlaveCounts()
			domesticSlaves := math.Max(0.0, dfn.Slaves-foreignSlaves)
			shiftedSlaves := RoundTo(domesticSlaves*ruralShare, 3)
			dfn.Slaves = math.Max(0.0, dfn.Slaves-shiftedSlaves)
			atk.Slaves += shiftedSlaves

			// Townsfolk & provincial public works transfer (conquest brings real maintenance burden!)
			shiftedUrban := RoundTo(math.Min(dfn.UrbanFree*urbanShare, math.Max(0.0, dfn.UrbanFree-30.0)), 3)
			dfn.UrbanFree -= shiftedUrban
			atk.UrbanFree += shiftedUrban
			atk.Religion.BlendForeignPopulation(dfn.Religion.StateReligionID, annexedK+shiftedUrban+shiftedSlaves, atk.TotalPopulation())

			worksPool := math.Max(0.0, dfn.Greer.Capital-12.0)
			lostWorks := RoundTo(worksPool*provShare*0.65, 2)
			dfn.Greer.Capital = Clamp(dfn.Greer.Capital-lostWorks, 12.0, 160.0)
			dfn.Greer.SyncWorks(dfn.ID)
			atk.Greer.Waste = RoundTo(atk.Greer.Waste+RoundTo(lostWorks*0.25, 2), 2)
			beforeAtkCap := atk.Greer.Capital
			gainedWorks := RoundTo(lostWorks*0.75, 2)
			atk.Greer.Capital = Clamp(atk.Greer.Capital+gainedWorks, 12.0, 160.0)
			atk.Greer.SyncWorks(atk.ID)
			atk.Greer.Peak = math.Max(atk.Greer.Peak, atk.Greer.Capital)
			actualGainedWorks := RoundTo(atk.Greer.Capital-beforeAtkCap, 1)

			enslavedProv := world.CaptureCivilians(atk.ID, dfn.ID, capturedK)
			provCapDisp := "held as prisoners"
			if enslavedProv {
				provCapDisp = "enslaved"
			}
			atk.AssimilationUnrest = Clamp(atk.AssimilationUnrest+2.5, 0.0, 25.0)
			atk.Prestige = Clamp(atk.Prestige+8.0, 0.0, 100.0)
			dfn.Stability = Clamp(dfn.Stability-8.0, 0.0, 100.0)

			// Provincial specialty resource & asset transfer
			var bountyNotes []string
			if annexedK >= 1.0 {
				bountyNotes = append(bountyNotes, fmt.Sprintf("+%s farmers", FormatPopK(annexedK)))
			}
			if shiftedUrban >= 1.0 {
				bountyNotes = append(bountyNotes, fmt.Sprintf("+%s townsfolk", FormatPopK(shiftedUrban)))
			}
			if shiftedSlaves >= 1.0 {
				bountyNotes = append(bountyNotes, fmt.Sprintf("+%s bondmen", FormatPopK(shiftedSlaves)))
			}
			if actualGainedWorks >= 0.5 {
				bountyNotes = append(bountyNotes, fmt.Sprintf("+%.1f provincial works", actualGainedWorks))
			}
			switch conqueredProv.Kind {
			case "mining":
				oreShift := RoundTo(math.Min(16.0, dfn.Greer.MineReserves*0.24), 1)
				dfn.Greer.MineReserves = Clamp(dfn.Greer.MineReserves-oreShift, 0.0, 120.0)
				atk.Greer.MineReserves = Clamp(atk.Greer.MineReserves+oreShift, 0.0, 120.0)
				if oreShift > 0 {
					bountyNotes = append(bountyNotes, fmt.Sprintf("+%.1f ore seams", oreShift))
				}
			case "timber":
				timShift := RoundTo(math.Min(18.0, math.Max(0.0, dfn.Greer.Forests-15.0)*0.25), 1)
				dfn.Greer.Forests = Clamp(dfn.Greer.Forests-timShift, 12.0, 120.0)
				atk.Greer.Forests = Clamp(atk.Greer.Forests+timShift, 12.0, 120.0)
				if timShift > 0 {
					bountyNotes = append(bountyNotes, fmt.Sprintf("+%.1f timberlands", timShift))
				}
			case "breadbasket":
				dfn.Greer.SoilFertility = Clamp(dfn.Greer.SoilFertility-3.5, 15.0, 120.0)
				atk.Greer.SoilFertility = Clamp(atk.Greer.SoilFertility+6.5, 15.0, 120.0)
				atk.Greer.VirginLand = Clamp(atk.Greer.VirginLand+10.0, 0.0, 100.0)
				bountyNotes = append(bountyNotes, "fertile river-valley fields")
			case "steppe":
				atk.Greer.VirginLand = Clamp(atk.Greer.VirginLand+8.0, 0.0, 100.0)
				atk.Greer.SoilFertility = Clamp(atk.Greer.SoilFertility+3.0, 15.0, 120.0)
				bountyNotes = append(bountyNotes, "open horse pastures")
			case "port":
				atk.Greer.AdjustWork("harbors", 1.5)
				capShips := 0
				if atk.IsCoastal && dfn.Fleet >= 4 {
					capShips = min(4, dfn.Fleet/5)
					dfn.Fleet -= capShips
					atk.Fleet += capShips
					world.ReconcileCampaignForces()
				}
				if capShips > 0 {
					bountyNotes = append(bountyNotes, fmt.Sprintf("harbor works and %d captured %s", capShips, Pluralize(capShips, "warship", "warships")))
				} else {
					bountyNotes = append(bountyNotes, "harbor works")
				}
			case "fortress":
				dfn.Fortifications = Clamp(dfn.Fortifications-6.0, 10.0, 100.0)
				atk.Fortifications = Clamp(atk.Fortifications+5.0, 10.0, 100.0)
				bountyNotes = append(bountyNotes, "mountain strongholds")
			default:
				atk.Greer.VirginLand = Clamp(atk.Greer.VirginLand+10.0, 0.0, 100.0)
				atk.Greer.SoilFertility = Clamp(atk.Greer.SoilFertility+4.0, 15.0, 120.0)
			}

			provLabel := "a border province"
			if gotSpec && conqueredProv.Name != "" {
				provLabel = fmt.Sprintf("%s (%s)", conqueredProv.Name, ProvinceKindLabel(conqueredProv.Kind))
			}
			bountySuffix := ""
			if len(bountyNotes) > 0 {
				bountySuffix = fmt.Sprintf(" Annexed %s.", strings.Join(bountyNotes, ", "))
			}
			notes = append(notes, fmt.Sprintf(
				"PROVINCE CONQUERED! %s annexed %s from %s (now %d vs %d provinces) and took %.1fk war captives (%s)!%s",
				atk.ShortName, provLabel, dfn.ShortName, atk.Provinces, dfn.Provinces, capturedK, provCapDisp, bountySuffix,
			))
			if urgeMsg := CheckConquestUrgeFulfilled(world, atk, dfn); urgeMsg != "" {
				notes = append(notes, urgeMsg)
			}
		} else {
			// The defender has nothing left but its capital province: taking that ends the realm.
			notes = append(notes, ConquerRealm(world, atk, dfn)...)
		}
		campaignEnded = true
	} else if campaign.Objective == "besiege_capital" && campaign.Progress >= 85.0 && dfn.Provinces <= 1 {
		// A capital with no provinces behind it cannot buy the besiegers off with tribute.
		notes = append(notes, ConquerRealm(world, atk, dfn)...)
		campaignEnded = true
	} else if campaign.Objective == "besiege_capital" && campaign.Progress >= 85.0 {
		plunder := math.Min(dfn.Treasury*0.40, 150.0)
		dfn.Treasury = math.Max(0.0, dfn.Treasury-plunder)
		atk.Treasury += plunder
		tributeAmt := RoundTo(math.Max(28.0, 20.0+float64(dfn.Provinces)*7.0), 1)
		world.Tributes[dfn.ID] = Tribute{Overlord: atk.ID, Amount: tributeAmt}
		siegeCapLoss := math.Min(6.0, math.Max(0.0, dfn.Greer.Capital-12.0))
		dfn.Greer.Capital -= siegeCapLoss
		dfn.Greer.SyncWorks(dfn.ID)
		dfn.Greer.Waste += siegeCapLoss
		dfn.Fortifications = math.Max(15.0, dfn.Fortifications-15.0)
		atk.Prestige = Clamp(atk.Prestige+12.0, 0.0, 100.0)
		notes = append(notes, fmt.Sprintf(
			"%s HUMBLED! %s took %.0f in spoils and imposed %.0f/yr tribute on %s!",
			strings.ToUpper(dfn.Capital), atk.ShortName, plunder, tributeAmt, dfn.ShortName,
		))
		if libMsg := liberateVictorsCaptives(world, atk, dfn); libMsg != "" {
			notes = append(notes, libMsg)
		}
		world.RemoveWar(atk.ID, dfn.ID)
		world.SetTruce(atk.ID, dfn.ID, 4)
		world.endCampaignsBetween(atk.ID, dfn.ID, campaign)
		campaignEnded = true
	} else {
		notes = append(notes, fmt.Sprintf(
			"The campaign in %s continues into the next season (progress %.0f%%, %s troops holding the field).",
			dfn.ShortName, campaign.Progress, FormatComma(campaign.TroopsCommitted),
		))
	}

	if campaignEnded {
		endCampaignAndReturnRuler(world, campaign, &notes)
	} else if campaign.RulerPresent && atk.RulerLocation == campaign.ID {
		notes = append(notes, fmt.Sprintf("With the campaign ongoing in %s, %s's ruler winters in the field camp!", dfn.ShortName, atk.ShortName))
	}

	world.ReconcileCampaignForces()
	return notes
}

// ConquerRealm ends dfn as a realm when its last province is taken: its remaining land, most of
// its people and its treasury pass to atk. If dfn is the player, the game is over.
func ConquerRealm(world *WorldState, atk, dfn *Nation) []string {
	spoils := RoundTo(dfn.Treasury*0.6, 1)
	atk.Treasury += spoils
	dfn.Treasury = 0
	atk.GrainStores = math.Min(atk.GranaryCapacity(), atk.GrainStores+dfn.GrainStores*0.5)
	dfn.GrainStores = 0

	farmers := RoundTo(dfn.Smallholders*0.6, 3)
	townsfolk := RoundTo(dfn.UrbanFree*0.5, 3)
	// Captives from other lands go home when the realm falls (see DissolveNation); the conqueror
	// takes its share of the rest.
	foreign, _, _ := dfn.ForeignSlaveCounts()
	slaves := RoundTo(math.Max(0.0, dfn.Slaves-foreign)*0.5, 3)
	atk.Smallholders += farmers
	atk.UrbanFree += townsfolk
	atk.Slaves += slaves
	atk.Religion.BlendForeignPopulation(dfn.Religion.StateReligionID, farmers+townsfolk+slaves, atk.TotalPopulation())

	// Annex surviving public works of the fallen capital (with war ruin)
	worksPool := math.Max(0.0, dfn.Greer.Capital-12.0)
	if worksPool > 0 {
		gainedWorks := RoundTo(worksPool*0.50, 2)
		atk.Greer.Capital = Clamp(atk.Greer.Capital+gainedWorks, 12.0, 160.0)
		atk.Greer.SyncWorks(atk.ID)
		atk.Greer.Peak = math.Max(atk.Greer.Peak, atk.Greer.Capital)
		atk.Greer.Waste = RoundTo(atk.Greer.Waste+RoundTo(worksPool*0.25, 2), 2)
	}

	world.NormalizeProvinces()
	for _, p := range KalyriaProvinces {
		if world.ProvinceOwners[p.ID] == dfn.ID {
			world.ProvinceOwners[p.ID] = atk.ID
		}
	}
	atk.Provinces += max(1, dfn.Provinces)
	dfn.Provinces = 0
	dfn.ConqueredBy = atk.ID

	atk.AssimilationUnrest = Clamp(atk.AssimilationUnrest+5.0, 0.0, 25.0)
	atk.Prestige = Clamp(atk.Prestige+15.0, 0.0, 100.0)

	msg := fmt.Sprintf(
		"REALM CONQUERED! %s has fallen: %s took %s, its last stronghold, and annexed what remained of its lands and people.",
		dfn.Name, atk.ShortName, dfn.Capital,
	)
	notes := []string{msg}
	if urgeMsg := CheckConquestUrgeFulfilled(world, atk, dfn); urgeMsg != "" {
		notes = append(notes, urgeMsg)
	}
	world.DissolveNation(dfn.ID)
	world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, msg))
	if dfn.ID == world.PlayerID {
		world.GameOver = true
	}
	return notes
}

// ApplyMeetingEngagementOutcome applies the outcome when two opposing armies cross paths in the field.
// The defeated army's campaign is repulsed while the victor retains initiative on the route.
func ApplyMeetingEngagementOutcome(world *WorldState, campA, campB *Campaign, result BattleResult, rng *RNG) []string {
	var notes []string
	atk := world.Nations[campA.AttackerID]
	dfn := world.Nations[campB.AttackerID]

	if result.AttackerCaptured > 0 {
		enslaved := world.CaptureMilitary(dfn.ID, atk.ID, result.AttackerCaptured)
		if dfn.ID == world.PlayerID {
			if enslaved {
				notes = append(notes, fmt.Sprintf("Enslaved %s captured %s soldiers (added %.2fk foreign slaves; Slave Unrest %.0f).",
					FormatComma(result.AttackerCaptured), atk.ShortName, float64(result.AttackerCaptured)/1000.0, dfn.SlaveUnrest))
			} else {
				notes = append(notes, fmt.Sprintf("Held %s captured %s soldiers in prisoner camps (annual guard & ration upkeep applies).",
					FormatComma(result.AttackerCaptured), atk.ShortName))
			}
		}
	}
	if result.DefenderCaptured > 0 {
		enslaved := world.CaptureMilitary(atk.ID, dfn.ID, result.DefenderCaptured)
		if atk.ID == world.PlayerID {
			if enslaved {
				notes = append(notes, fmt.Sprintf("Enslaved %s captured %s soldiers (added %.2fk foreign slaves; Slave Unrest %.0f).",
					FormatComma(result.DefenderCaptured), dfn.ShortName, float64(result.DefenderCaptured)/1000.0, atk.SlaveUnrest))
			} else {
				notes = append(notes, fmt.Sprintf("Held %s captured %s soldiers in prisoner camps (annual guard & ration upkeep applies).",
					FormatComma(result.DefenderCaptured), dfn.ShortName))
			}
		}
	}

	atkPermFrac := 0.72
	if result.OverwhelmingVictory && result.WinnerSide == "defender" {
		atkPermFrac = 0.92
	}
	defPermFrac := 0.72
	if result.OverwhelmingVictory && result.WinnerSide == "attacker" {
		defPermFrac = 0.92
	}
	atkNonCap := max(0, result.AttackerLosses-result.AttackerCaptured)
	defNonCap := max(0, result.DefenderLosses-result.DefenderCaptured)
	atkPermLoss := int(float64(atkNonCap) * atkPermFrac)
	defPermLoss := int(float64(defNonCap) * defPermFrac)
	atkRecovered := atkNonCap - atkPermLoss
	defRecovered := defNonCap - defPermLoss

	atkRem := min(atk.StandingTroops, atkPermLoss+result.AttackerCaptured)
	defRem := min(dfn.StandingTroops, defPermLoss+result.DefenderCaptured)
	atk.StandingTroops = max(0, atk.StandingTroops-atkRem)
	dfn.StandingTroops = max(0, dfn.StandingTroops-defRem)
	atk.RemoveTroopsProportionally(atkRem)
	dfn.RemoveTroopsProportionally(defRem)
	atk.BattleDeathsThisYearK = RoundTo(atk.BattleDeathsThisYearK+float64(atkPermLoss)/1000.0, 3)
	dfn.BattleDeathsThisYearK = RoundTo(dfn.BattleDeathsThisYearK+float64(defPermLoss)/1000.0, 3)
	atk.LastDeathsK = RoundTo(atk.LastDeathsK+float64(atkPermLoss)/1000.0, 2)
	dfn.LastDeathsK = RoundTo(dfn.LastDeathsK+float64(defPermLoss)/1000.0, 2)

	if atk.ID == world.PlayerID && atkRecovered >= 100 {
		notes = append(notes, fmt.Sprintf("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(atkRecovered), atk.ShortName))
	}
	if dfn.ID == world.PlayerID && defRecovered >= 100 {
		notes = append(notes, fmt.Sprintf("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(defRecovered), dfn.ShortName))
	}

	atk.Fleet = max(0, atk.Fleet-result.AttackerFleetLosses)
	dfn.Fleet = max(0, dfn.Fleet-result.DefenderFleetLosses)
	atk.FastCavalry = max(0, atk.FastCavalry-result.AttackerCavalryLosses)
	dfn.FastCavalry = max(0, dfn.FastCavalry-result.DefenderCavalryLosses)
	atk.Chariots = max(0, atk.Chariots-result.AttackerChariotLosses)
	dfn.Chariots = max(0, dfn.Chariots-result.DefenderChariotLosses)

	campA.TroopsCommitted = min(atk.StandingTroops, max(0, campA.TroopsCommitted-result.AttackerLosses))
	campA.CavalryCommitted = min(atk.FastCavalry, max(0, campA.CavalryCommitted-result.AttackerCavalryLosses))
	campA.ChariotsCommitted = min(atk.Chariots, max(0, campA.ChariotsCommitted-result.AttackerChariotLosses))
	campA.FleetCommitted = min(atk.Fleet, max(0, campA.FleetCommitted-result.AttackerFleetLosses))
	campA.TurnsActive++
	campA.SurpriseAttack = false

	campB.TroopsCommitted = min(dfn.StandingTroops, max(0, campB.TroopsCommitted-result.DefenderLosses))
	campB.CavalryCommitted = min(dfn.FastCavalry, max(0, campB.CavalryCommitted-result.DefenderCavalryLosses))
	campB.ChariotsCommitted = min(dfn.Chariots, max(0, campB.ChariotsCommitted-result.DefenderChariotLosses))
	campB.FleetCommitted = min(dfn.Fleet, max(0, campB.FleetCommitted-result.DefenderFleetLosses))
	campB.TurnsActive++
	campB.SurpriseAttack = false

	world.AdjustRelation(atk.ID, dfn.ID, -6)

	atkRulerPresent := campA.RulerPresent && atk.RulerLocation == campA.ID
	defRulerPresent := campB.RulerPresent && dfn.RulerLocation == campB.ID
	var aEnded, bEnded bool
	switch result.WinnerSide {
	case "attacker":
		atk.General.BattlesWon++
		dfn.General.BattlesLost++
		notes = append(notes, applyPostBattleGeneralPolitics(atk, dfn, atkRulerPresent, defRulerPresent, campA.GeneralName, campB.GeneralName, result.OverwhelmingVictory, rng)...)
		atk.Prestige = Clamp(atk.Prestige+5.0, 0.0, 100.0)
		dfn.Prestige = Clamp(dfn.Prestige-4.5, 0.0, 100.0)
		dfn.Stability = Clamp(dfn.Stability-4.5, 0.0, 100.0)
		gain := 30.0
		if result.OverwhelmingVictory {
			gain = 45.0
		}
		campA.Progress = Clamp(campA.Progress+gain, 0.0, 95.0)
		bEnded = true
		if campA.TroopsCommitted < 900 {
			aEnded = true
			notes = append(notes, fmt.Sprintf(
				"FIELD INTERCEPTION: %s drove back %s's advancing army on the %s road, though heavy losses forced %s to withdraw as well.",
				atk.ShortName, dfn.ShortName, result.Terrain, atk.ShortName,
			))
		} else {
			notes = append(notes, fmt.Sprintf(
				"FIELD INTERCEPTION: %s shattered %s's counter-march on the %s road! %s's offensive was repulsed while %s holds the field (%s troops, progress %.0f%%).",
				atk.ShortName, dfn.ShortName, result.Terrain, dfn.ShortName, atk.ShortName, FormatComma(campA.TroopsCommitted), campA.Progress,
			))
		}
	case "defender":
		dfn.General.BattlesWon++
		atk.General.BattlesLost++
		notes = append(notes, applyPostBattleGeneralPolitics(dfn, atk, defRulerPresent, atkRulerPresent, campB.GeneralName, campA.GeneralName, result.OverwhelmingVictory, rng)...)
		dfn.Prestige = Clamp(dfn.Prestige+5.0, 0.0, 100.0)
		atk.Prestige = Clamp(atk.Prestige-4.5, 0.0, 100.0)
		atk.Stability = Clamp(atk.Stability-4.5, 0.0, 100.0)
		gain := 30.0
		if result.OverwhelmingVictory {
			gain = 45.0
		}
		campB.Progress = Clamp(campB.Progress+gain, 0.0, 95.0)
		aEnded = true
		if campB.TroopsCommitted < 900 {
			bEnded = true
			notes = append(notes, fmt.Sprintf(
				"FIELD INTERCEPTION: %s drove back %s's advancing army on the %s road, though heavy losses forced %s to withdraw as well.",
				dfn.ShortName, atk.ShortName, result.Terrain, dfn.ShortName,
			))
		} else {
			notes = append(notes, fmt.Sprintf(
				"FIELD INTERCEPTION: %s shattered %s's advance on the %s road! %s's offensive was repulsed while %s holds the field (%s troops, progress %.0f%%).",
				dfn.ShortName, atk.ShortName, result.Terrain, atk.ShortName, dfn.ShortName, FormatComma(campB.TroopsCommitted), campB.Progress,
			))
		}
	default:
		campA.Progress = Clamp(campA.Progress+5.0, 0.0, 95.0)
		campB.Progress = Clamp(campB.Progress+5.0, 0.0, 95.0)
		if campA.TroopsCommitted < 900 {
			aEnded = true
		}
		if campB.TroopsCommitted < 900 {
			bEnded = true
		}
		notes = append(notes, fmt.Sprintf(
			"FIELD INTERCEPTION STALEMATE: %s and %s clashed head-on along the %s corridor, stalling both offensives for the season.",
			atk.ShortName, dfn.ShortName, result.Terrain,
		))
	}

	if aEnded {
		endCampaignAndReturnRuler(world, campA, &notes)
	} else if campA.RulerPresent && atk.RulerLocation == campA.ID {
		notes = append(notes, fmt.Sprintf("With the campaign ongoing in %s, %s's ruler winters in the field camp!", world.Nations[campA.DefenderID].ShortName, atk.ShortName))
	}
	if bEnded {
		endCampaignAndReturnRuler(world, campB, &notes)
	} else if campB.RulerPresent && dfn.RulerLocation == campB.ID {
		notes = append(notes, fmt.Sprintf("With the campaign ongoing in %s, %s's ruler winters in the field camp!", world.Nations[campB.DefenderID].ShortName, dfn.ShortName))
	}

	world.ReconcileCampaignForces()
	return notes
}

// CampaignBattlePair pairs a live Campaign pointer (and optional CounterCampaign for meeting engagements) with its BattleEvent.
type CampaignBattlePair struct {
	Campaign        *Campaign
	CounterCampaign *Campaign
	Event           BattleEvent
}

func campaignPathNodes(c *Campaign) []string {
	if len(c.TransitPath) >= 2 {
		return c.TransitPath
	}
	if IsDirectNeighbor(c.AttackerID, c.DefenderID) {
		return []string{c.AttackerID, c.DefenderID}
	}
	r := GetRouteInfo(c.AttackerID, c.DefenderID)
	if len(r.Path) >= 2 {
		return r.Path
	}
	return []string{c.AttackerID, c.DefenderID}
}

// CampaignInterceptionChance returns the probability (0..0.95) and shared terrain when two opposing
// campaigns cross paths along the same route corridor.
func CampaignInterceptionChance(world *WorldState, c1, c2 *Campaign) (float64, string) {
	if c1 == c2 || c1.AttackerID == c2.AttackerID {
		return 0.0, ""
	}
	if !world.AtWar(c1.AttackerID, c2.AttackerID) {
		return 0.0, ""
	}

	// An army walking to a province next door shares no road with one bound for its homeland.
	if c1.Frontier != c2.Frontier {
		return 0.0, ""
	}

	directMutual := c1.AttackerID == c2.DefenderID && c1.DefenderID == c2.AttackerID
	sharedTerrain := ""
	if directMutual {
		sharedTerrain = c1.Terrain
		if sharedTerrain == "siege" || sharedTerrain == "" {
			sharedTerrain = GetRouteInfo(c1.AttackerID, c1.DefenderID).Terrain
		}
	} else {
		// Check if two hostile campaigns traverse the same route edge in opposite directions
		p1 := campaignPathNodes(c1)
		p2 := campaignPathNodes(c2)
		for i := 0; i < len(p1)-1 && sharedTerrain == ""; i++ {
			u1, v1 := p1[i], p1[i+1]
			for j := 0; j < len(p2)-1; j++ {
				if p2[j] == v1 && p2[j+1] == u1 {
					sharedTerrain = Geography[u1][v1].Terrain
					break
				}
			}
		}
		if sharedTerrain == "" {
			return 0.0, ""
		}
	}

	// If one army is already besieging the other's capital and the besieged nation marches out against them,
	// they almost always meet in the field rather than walking past each other!
	if directMutual && ((c1.Objective == "besiege_capital" && c1.Progress >= 35.0) || (c2.Objective == "besiege_capital" && c2.Progress >= 35.0)) {
		return 0.95, sharedTerrain
	}

	var chance float64
	switch sharedTerrain {
	case "pass", "river":
		chance = 0.85
	case "hills", "plain":
		chance = 0.72
	case "coastal":
		chance = 0.48
	default:
		chance = 0.65
	}

	bothMajor := (c1.Objective == "conquer_border" || c1.Objective == "besiege_capital") &&
		(c2.Objective == "conquer_border" || c2.Objective == "besiege_capital")
	if bothMajor {
		chance += 0.10
	}
	if c1.Objective == "raid" || c1.Objective == "naval_raid" || c2.Objective == "raid" || c2.Objective == "naval_raid" {
		chance -= 0.12
	}
	// One coastal/naval raid vs an overland march slips past more easily
	if (c1.Objective == "naval_raid") != (c2.Objective == "naval_raid") {
		chance -= 0.18
	}
	if !directMutual {
		chance -= 0.15
	}
	if sharedTerrain == "plain" || sharedTerrain == "hills" || sharedTerrain == "river" || sharedTerrain == "pass" {
		maxRoads := 0.0
		for _, nid := range []string{c1.AttackerID, c1.DefenderID, c2.AttackerID, c2.DefenderID} {
			if n := world.Nations[nid]; n != nil {
				g := n.Greer
				g.SyncWorks(n.ID)
				if g.Roads > maxRoads {
					maxRoads = g.Roads
				}
			}
		}
		if maxRoads >= 15.0 {
			chance += math.Min(0.08, maxRoads*0.0025)
		}
	}
	// Fast cavalry scouting on major invasions vs. swift cavalry raiders slipping past heavy foot
	majorInv := c1.Objective == "conquer_border" || c1.Objective == "besiege_capital" ||
		c2.Objective == "conquer_border" || c2.Objective == "besiege_capital"
	if majorInv {
		bestCav := max(c1.CavalryCommitted, c2.CavalryCommitted)
		if bestCav > 0 {
			chance += Clamp(float64(bestCav)/1200.0*0.08, 0.0, 0.08)
		}
	}
	if (c1.Objective == "raid" && c1.CavalryCommitted >= 300 && c1.CavalryCommitted > c2.CavalryCommitted) ||
		(c2.Objective == "raid" && c2.CavalryCommitted >= 300 && c2.CavalryCommitted > c1.CavalryCommitted) {
		chance -= 0.08
	}
	return Clamp(chance, 0.15, 0.95), sharedTerrain
}

func isMilitiaEligibleObjective(objective string) bool {
	return objective == "conquer_border" || objective == "besiege_capital"
}

// RefreshBattleEventForces refreshes live troop, militia, and fleet counts on a BattleEvent
// immediately before resolution so earlier battles in the same year are accurately reflected.
func RefreshBattleEventForces(world *WorldState, camp, counterCamp *Campaign, ev *BattleEvent) {
	if ev == nil || camp == nil {
		return
	}
	prevWeather := ev.Weather
	if counterCamp != nil {
		updated := buildMeetingEngagementPair(world, camp, counterCamp, ev.Terrain).Event
		updated.Weather = prevWeather
		*ev = updated
		return
	}
	updated := buildSingleCampaignBattlePair(world, camp).Event
	updated.Weather = prevWeather
	*ev = updated
}

// RefreshDefenderMilitiaOnEvent updates a single-campaign BattleEvent to include any active defender militia.
func RefreshDefenderMilitiaOnEvent(world *WorldState, camp *Campaign, ev *BattleEvent) {
	if ev == nil || camp == nil || ev.IsMeetingEngagement || !isMilitiaEligibleObjective(camp.Objective) {
		return
	}
	atk := world.Nations[camp.AttackerID]
	dfn := world.Nations[camp.DefenderID]
	if atk == nil || dfn == nil {
		return
	}
	ev.DefenderMilitiaTroops = max(0, dfn.MilitiaTroops)
	defTotal := ev.DefenderTroops + ev.DefenderMilitiaTroops
	if ev.PlayerSide == "defender" {
		ev.PlayerAlreadyPresent = camp.Objective == "besiege_capital" && dfn.RulerLocation == "capital" && defTotal > 0
	}
	totalMen := ev.AttackerTroops + defTotal
	ev.Complicated = defTotal > 0 && (totalMen >= 4000 ||
		camp.Terrain == "pass" || camp.Terrain == "river" || camp.Terrain == "siege" || camp.Terrain == "coastal" ||
		camp.Objective == "conquer_border" || camp.Objective == "besiege_capital" ||
		camp.SurpriseAttack)

	prefix := ""
	if camp.SurpriseAttack {
		prefix = "[SURPRISE ATTACK!] "
	}
	fleetTxt := ""
	if ev.AttackerFleet > 0 || ev.DefenderFleet > 0 {
		fleetTxt = fmt.Sprintf(" | Ships: %d vs %d", ev.AttackerFleet, ev.DefenderFleet)
	}
	defForceTxt := fmt.Sprintf("%s troops", FormatComma(ev.DefenderTroops))
	defTrainShow := dfn.ArmyTraining
	if ev.DefenderMilitiaTroops > 0 {
		defForceTxt = fmt.Sprintf("%s regulars + %s militia", FormatComma(ev.DefenderTroops), FormatComma(ev.DefenderMilitiaTroops))
		mCap := dfn.EstimateMilitiaCapability(camp.Objective)
		if defTotal > 0 {
			defTrainShow = RoundTo((float64(ev.DefenderTroops)*dfn.ArmyTraining+float64(ev.DefenderMilitiaTroops)*mCap.Training)/float64(defTotal), 1)
		}
	}
	ev.Description = fmt.Sprintf(
		"%s%s (%s troops, Train %.0f, Gen. %s) clashes with %s (%s, Train %.0f, Forts %.0f, Gen. %s) on %s terrain [%s]%s.",
		prefix, atk.Name, FormatComma(ev.AttackerTroops), atk.ArmyTraining, camp.GeneralName,
		dfn.Name, defForceTxt, defTrainShow, dfn.Fortifications, dfn.General.Name,
		ev.Terrain, FormatObjective(camp.Objective), fleetTxt,
	)
}

func buildSingleCampaignBattlePair(world *WorldState, camp *Campaign) CampaignBattlePair {
	atk := world.Nations[camp.AttackerID]
	dfn := world.Nations[camp.DefenderID]

	// Only soldiers actually at home defend it: not those on campaign, and not those on the road
	// back from a campaign that ended earlier this year.
	dfnTroops := world.GarrisonAtHome(dfn.ID)
	dfnMilitia := 0
	if isMilitiaEligibleObjective(camp.Objective) {
		dfnMilitia = max(0, dfn.MilitiaTroops)
	}
	isNavalContext := camp.Terrain == "coastal" || camp.Objective == "naval_raid"
	atkFleet := 0
	dfnFleet := 0
	if isNavalContext {
		atkFleet = camp.FleetCommitted
		if dfn.IsCoastal {
			dfnFleet = world.FleetAtHome(dfn.ID)
		}
	}

	isPlayer := world.PlayerID == atk.ID || world.PlayerID == dfn.ID
	playerSide := ""
	if world.PlayerID == atk.ID {
		playerSide = "attacker"
	} else if world.PlayerID == dfn.ID {
		playerSide = "defender"
	}

	terrain := camp.Terrain
	if camp.Objective == "besiege_capital" && camp.Progress >= 35.0 {
		terrain = "siege"
	}

	atkSupply := camp.SupplyLevel
	if atkSupply <= 0 {
		atkSupply = 100.0
	}
	defSupply := 100.0
	if camp.Objective == "besiege_capital" && camp.Progress >= 35.0 && dfn.GrainStores < 25.0 {
		if defenderHasSeaLifeline(world, camp, atk, dfn) {
			defSupply = 82.0
		} else {
			defSupply = RoundTo(Clamp(38.0+dfn.GrainStores*1.5, 35.0, 72.0), 1)
		}
	}

	ev := BattleEvent{
		CampaignID:            camp.ID,
		AttackerID:            atk.ID,
		DefenderID:            dfn.ID,
		Terrain:               terrain,
		AttackerTroops:        camp.TroopsCommitted,
		DefenderTroops:        dfnTroops,
		AttackerCavalry:       camp.CavalryCommitted,
		DefenderCavalry:       world.CavalryAtHome(dfn.ID),
		AttackerChariots:      camp.ChariotsCommitted,
		DefenderChariots:      world.ChariotsAtHome(dfn.ID),
		AttackerSick:          min(camp.unfit, camp.TroopsCommitted),
		DefenderSick:          int(float64(dfnTroops) * world.unfitAtHome[dfn.ID]),
		AttackerSupply:        atkSupply,
		DefenderSupply:        defSupply,
		DefenderMilitiaTroops: dfnMilitia,
		AttackerFleet:         atkFleet,
		DefenderFleet:         dfnFleet,
		IsPlayerInvolved:      isPlayer,
		PlayerSide:            playerSide,
		IsSurpriseAttack:      camp.SurpriseAttack,
	}
	RefreshDefenderMilitiaOnEvent(world, camp, &ev)
	if !isMilitiaEligibleObjective(camp.Objective) {
		// Ensure non-militia objectives (raids) still compute flags & description cleanly
		if playerSide == "attacker" {
			ev.PlayerAlreadyPresent = camp.RulerPresent && atk.RulerLocation == camp.ID
		}
		totalMen := camp.TroopsCommitted + dfnTroops
		ev.Complicated = dfnTroops > 0 && (totalMen >= 4000 ||
			camp.Terrain == "pass" || camp.Terrain == "river" || camp.Terrain == "siege" || camp.Terrain == "coastal" ||
			camp.SurpriseAttack)
		prefix := ""
		if camp.SurpriseAttack {
			prefix = "[SURPRISE ATTACK!] "
		}
		fleetTxt := ""
		if camp.FleetCommitted > 0 || dfnFleet > 0 {
			fleetTxt = fmt.Sprintf(" | Ships: %d vs %d", camp.FleetCommitted, dfnFleet)
		}
		ev.Description = fmt.Sprintf(
			"%s%s (%s troops, Train %.0f, Gen. %s) clashes with %s (%s troops, Train %.0f, Forts %.0f, Gen. %s) on %s terrain [%s]%s.",
			prefix, atk.Name, FormatComma(camp.TroopsCommitted), atk.ArmyTraining, camp.GeneralName,
			dfn.Name, FormatComma(dfnTroops), dfn.ArmyTraining, dfn.Fortifications, dfn.General.Name,
			terrain, FormatObjective(camp.Objective), fleetTxt,
		)
	} else if playerSide == "attacker" {
		ev.PlayerAlreadyPresent = camp.RulerPresent && atk.RulerLocation == camp.ID
	}
	return CampaignBattlePair{Campaign: camp, Event: ev}
}

func buildMeetingEngagementPair(world *WorldState, c1, c2 *Campaign, sharedTerrain string) CampaignBattlePair {
	atk := world.Nations[c1.AttackerID]
	dfn := world.Nations[c2.AttackerID]

	isPlayer := world.PlayerID == atk.ID || world.PlayerID == dfn.ID
	playerSide := ""
	playerAlreadyPresent := false
	if world.PlayerID == atk.ID {
		playerSide = "attacker"
		playerAlreadyPresent = c1.RulerPresent && atk.RulerLocation == c1.ID
	} else if world.PlayerID == dfn.ID {
		playerSide = "defender"
		playerAlreadyPresent = c2.RulerPresent && dfn.RulerLocation == c2.ID
	}

	atkFleet := 0
	defFleet := 0
	if sharedTerrain == "coastal" {
		atkFleet = c1.FleetCommitted
		defFleet = c2.FleetCommitted
	}
	fleetTxt := ""
	if atkFleet > 0 || defFleet > 0 {
		fleetTxt = fmt.Sprintf(" | Ships: %d vs %d", atkFleet, defFleet)
	}
	desc := fmt.Sprintf(
		"MEETING ENGAGEMENT! Advancing armies of %s (%s troops, Train %.0f, Gen. %s) and %s (%s troops, Train %.0f, Gen. %s) crossed paths on %s ground!%s",
		atk.Name, FormatComma(c1.TroopsCommitted), atk.ArmyTraining, c1.GeneralName,
		dfn.Name, FormatComma(c2.TroopsCommitted), dfn.ArmyTraining, c2.GeneralName,
		sharedTerrain, fleetTxt,
	)

	c1Supply := c1.SupplyLevel
	if c1Supply <= 0 {
		c1Supply = 100.0
	}
	c2Supply := c2.SupplyLevel
	if c2Supply <= 0 {
		c2Supply = 100.0
	}

	ev := BattleEvent{
		CampaignID:           c1.ID,
		DefenderCampaignID:   c2.ID,
		AttackerID:           atk.ID,
		DefenderID:           dfn.ID,
		Terrain:              sharedTerrain,
		AttackerTroops:       c1.TroopsCommitted,
		DefenderTroops:       c2.TroopsCommitted,
		AttackerCavalry:      c1.CavalryCommitted,
		DefenderCavalry:      c2.CavalryCommitted,
		AttackerChariots:     c1.ChariotsCommitted,
		DefenderChariots:     c2.ChariotsCommitted,
		AttackerSick:         min(c1.unfit, c1.TroopsCommitted),
		DefenderSick:         min(c2.unfit, c2.TroopsCommitted),
		AttackerSupply:       c1Supply,
		DefenderSupply:       c2Supply,
		AttackerFleet:        atkFleet,
		DefenderFleet:        defFleet,
		IsPlayerInvolved:     isPlayer,
		PlayerSide:           playerSide,
		PlayerAlreadyPresent: playerAlreadyPresent,
		Complicated:          true,
		Description:          desc,
		IsSurpriseAttack:     c1.SurpriseAttack || c2.SurpriseAttack,
		IsMeetingEngagement:  true,
		DefenderGeneralName:  c2.GeneralName,
		DefenderRulerPresent: c2.RulerPresent && dfn.RulerLocation == c2.ID,
	}
	return CampaignBattlePair{Campaign: c1, CounterCampaign: c2, Event: ev}
}

// BuildBattleEvents builds single-campaign battle events for all active campaigns (without interception pairing).
func BuildBattleEvents(world *WorldState) []CampaignBattlePair {
	world.ReconcileCampaignForces()
	var events []CampaignBattlePair
	snapshot := slices.Clone(world.Campaigns)
	for _, camp := range snapshot {
		atk := world.Nations[camp.AttackerID]
		dfn := world.Nations[camp.DefenderID]
		if !atk.Alive || !dfn.Alive || !world.AtWar(atk.ID, dfn.ID) {
			world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool { return c == camp })
			world.rulerComesHome(camp)
			continue
		}
		if camp.MarchYearsLeft > 0 {
			continue // still on the road: no battle this year
		}
		events = append(events, buildSingleCampaignBattlePair(world, camp))
	}
	return events
}

// BuildBattleEventsWithInterceptions checks for opposing campaigns crossing paths on shared routes,
// pairing them into head-on Meeting Engagements so armies don't blindly walk past each other.
func BuildBattleEventsWithInterceptions(world *WorldState, rng *RNG) []CampaignBattlePair {
	world.ReconcileCampaignForces()
	var events []CampaignBattlePair
	snapshot := slices.Clone(world.Campaigns)

	valid := make([]*Campaign, 0, len(snapshot))
	for _, camp := range snapshot {
		atk := world.Nations[camp.AttackerID]
		dfn := world.Nations[camp.DefenderID]
		if !atk.Alive || !dfn.Alive || !world.AtWar(atk.ID, dfn.ID) {
			world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool { return c == camp })
			world.rulerComesHome(camp)
			continue
		}
		if camp.MarchYearsLeft > 0 {
			continue // still on the road: no battle this year
		}
		valid = append(valid, camp)
	}

	paired := make(map[string]bool, len(valid))
	for i, c1 := range valid {
		if paired[c1.ID] {
			continue
		}
		var bestMatch *Campaign
		bestChance := 0.0
		bestTerrain := ""
		for j := i + 1; j < len(valid); j++ {
			c2 := valid[j]
			if paired[c2.ID] {
				continue
			}
			chance, terrain := CampaignInterceptionChance(world, c1, c2)
			if chance > bestChance {
				bestChance = chance
				bestMatch = c2
				bestTerrain = terrain
			}
		}
		if bestMatch != nil && rng != nil && rng.Float64() < bestChance {
			paired[c1.ID] = true
			paired[bestMatch.ID] = true
			events = append(events, buildMeetingEngagementPair(world, c1, bestMatch, bestTerrain))
			continue
		}
		events = append(events, buildSingleCampaignBattlePair(world, c1))
	}
	return events
}

// EvaluateTransitPermission evaluates whether AI realm transitID grants military passage.
func EvaluateTransitPermission(world *WorldState, attackerID, targetID, transitID string) (bool, string) {
	transit := world.Nations[transitID]
	attacker := world.Nations[attackerID]
	target := world.Nations[targetID]

	if !transit.Alive {
		return true, fmt.Sprintf("%s's abandoned borderlands lie unguarded", transit.ShortName)
	}
	if world.AtWar(transitID, attackerID) {
		return false, fmt.Sprintf("at war with %s", attacker.ShortName)
	}
	if world.IsAllied(transitID, targetID) {
		return false, fmt.Sprintf("allied with %s", target.ShortName)
	}
	if world.IsAllied(transitID, attackerID) {
		return true, fmt.Sprintf("honored alliance with %s", attacker.ShortName)
	}
	if world.AtWar(transitID, targetID) {
		return true, fmt.Sprintf("shares common enemy %s", target.ShortName)
	}

	relAtk := world.Relations[transitID][attackerID]
	relTgt := world.Relations[transitID][targetID]
	score := float64(relAtk) - float64(relTgt)*0.65 + float64(transit.Friendliness-5)*2.0 + (attacker.Prestige-60.0)*0.15
	if world.HasTradePact(transitID, attackerID) {
		score += 12.0
	}
	if world.HasTradePact(transitID, targetID) {
		score -= 14.0
	}
	if float64(attacker.StandingTroops) > float64(transit.StandingTroops)*1.6 && transit.Warlikeness <= 5 {
		score += 8.0
	}

	if score >= 12.0 {
		return true, fmt.Sprintf("warm ties with %s (Rel %+d)", attacker.ShortName, relAtk)
	}

	var reasons []string
	if relAtk < 10 {
		reasons = append(reasons, fmt.Sprintf("cool relations with %s (%+d)", attacker.ShortName, relAtk))
	}
	if relTgt >= 10 || world.HasTradePact(transitID, targetID) {
		reasons = append(reasons, fmt.Sprintf("friendly/trade ties with %s (%+d)", target.ShortName, relTgt))
	}
	if len(reasons) == 0 {
		reasons = append(reasons, fmt.Sprintf("reluctant to let foreign armies cross (Rel %+d)", relAtk))
	}
	return false, strings.Join(reasons, "; ")
}

func ensureWarState(world *WorldState, attackerID, defenderID string) (bool, string, []string) {
	attacker := world.Nations[attackerID]
	defender := world.Nations[defenderID]
	if world.AtWar(attackerID, defenderID) {
		return true, "", nil
	}
	if truceLeft := world.TruceYears(attackerID, defenderID); truceLeft > 0 {
		return false, fmt.Sprintf("Cannot attack %s: a Peace Truce holds for %d more year(s).", defender.ShortName, truceLeft), nil
	}
	world.RemoveTradePact(attackerID, defenderID)
	if world.IsAllied(attackerID, defenderID) {
		world.RemoveAlliance(attackerID, defenderID)
		attacker.Prestige = Clamp(attacker.Prestige-10.0, 0.0, 100.0)
	}
	for _, tid := range []string{attackerID, defenderID} {
		if info, ok := world.Tributes[tid]; ok && (info.Overlord == attackerID || info.Overlord == defenderID) {
			delete(world.Tributes, tid)
		}
	}
	world.Wars = append(world.Wars, MakePair(attackerID, defenderID))
	world.SetRelation(attackerID, defenderID, min(-40, world.Relations[attackerID][defenderID]-60))
	allyMsgs := CallDefensiveAllies(world, attackerID, defenderID)
	for _, am := range allyMsgs {
		world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, am))
	}
	return true, "", allyMsgs
}

// LaunchPlayerCampaign creates a player military campaign, negotiating third-party transit if needed.
func LaunchPlayerCampaign(
	world *WorldState,
	targetID, objective string,
	troops, fleet int,
	rulerGoesWithArmy bool,
	transitID string,
	forcePassage bool,
) (bool, string) {
	if !slices.Contains([]string{"raid", "conquer_border", "besiege_capital", "naval_raid"}, objective) {
		return false, "Invalid campaign objective (must be raid, conquer_border, besiege_capital, or naval_raid)."
	}
	player := world.Nations[world.PlayerID]
	target := world.Nations[targetID]
	if target == nil || !target.Alive {
		if target != nil {
			return false, fmt.Sprintf("%s is no longer an active power.", target.ShortName)
		}
		return false, "Target realm not found."
	}

	if rulerGoesWithArmy && player.RulerLocation != "capital" {
		return false, fmt.Sprintf("You are already committed to field operations (%s) and cannot march with a second army!", player.RulerLocation)
	}

	alreadyCommitted := 0
	alreadyFleet := 0
	for _, c := range world.Campaigns {
		if c.AttackerID == player.ID {
			alreadyCommitted += c.TroopsCommitted
			alreadyFleet += c.FleetCommitted
		}
	}
	alreadyCommitted += world.TroopsOnRoadHome(player.ID)
	alreadyFleet += world.FleetOnRoadHome(player.ID)
	avail := max(0, player.StandingTroops-alreadyCommitted)
	if troops < 1000 || troops > avail {
		return false, fmt.Sprintf("Invalid troop commitment (available standing/levied troops: %s).", FormatComma(avail))
	}
	availFleet := max(0, player.Fleet-alreadyFleet)
	if fleet < 0 || fleet > availFleet {
		return false, fmt.Sprintf("Invalid fleet commitment (available ships: %d).", availFleet)
	}

	actualTargetID := targetID
	transitNote := ""
	forcedBlockerName := ""
	var grantedMids []*Nation
	var route RouteInfo

	frontier, frontierName, byFrontier := world.FrontierRoute(player.ID, targetID)
	byFrontier = byFrontier && AimsAtFrontier(objective)
	if objective == "naval_raid" {
		if !player.IsCoastal || !target.IsCoastal {
			return false, fmt.Sprintf("A raid from the sea requires a coast at both ends; %s cannot mount one against %s.", player.ShortName, target.ShortName)
		}
		route = coastRaidRoute
	} else if byFrontier {
		route = frontier
		transitNote = fmt.Sprintf(" The host marches overland upon %s, now held by the enemy.", frontierName)
	} else if IsDirectNeighbor(player.ID, targetID) {
		route = GetRouteInfo(player.ID, targetID)
	} else {
		allRoutes := FindTransitRoutes(player.ID, targetID, true)
		if len(allRoutes) == 0 {
			return false, fmt.Sprintf("No overland or sea route exists to reach %s.", target.ShortName)
		}

		var selectedRoute *RouteInfo
		if transitID != "" {
			for i := range allRoutes {
				if slices.Contains(allRoutes[i].TransitIDs, transitID) {
					selectedRoute = &allRoutes[i]
					break
				}
			}
			if selectedRoute == nil {
				mid := world.Nations[transitID]
				if mid == nil {
					return false, "There is no such realm to march through."
				}
				return false, fmt.Sprintf("%s does not lie on a route to %s.", mid.ShortName, target.ShortName)
			}
		} else {
			var feasible []RouteInfo
			for _, r := range allRoutes {
				if !r.NeedsSea || fleet >= ShipsNeeded(troops) {
					feasible = append(feasible, r)
				}
			}
			if len(feasible) == 0 {
				feasible = allRoutes
			}
			for i := range feasible {
				allOK := true
				for _, m := range feasible[i].TransitIDs {
					if allowed, _ := EvaluateTransitPermission(world, player.ID, targetID, m); !allowed {
						allOK = false
						break
					}
				}
				if allOK {
					selectedRoute = &feasible[i]
					break
				}
			}
			if selectedRoute == nil {
				selectedRoute = &feasible[0]
			}
		}

		blockedMid := ""
		blockedReason := ""
		for _, mID := range selectedRoute.TransitIDs {
			allowed, reason := EvaluateTransitPermission(world, player.ID, targetID, mID)
			if !allowed {
				blockedMid = mID
				blockedReason = reason
				break
			}
		}

		if blockedMid != "" {
			blocker := world.Nations[blockedMid]
			if !forcePassage {
				return false, fmt.Sprintf(
					"TRANSIT DENIED by %s (%s)! Try another route, improve relations, or force passage through %s.",
					blocker.ShortName, blockedReason, blocker.ShortName,
				)
			}
			if !IsDirectNeighbor(player.ID, blockedMid) {
				return false, fmt.Sprintf("Cannot force passage directly into %s.", blocker.ShortName)
			}
			actualTargetID = blockedMid
			target = blocker
			route = GetRouteInfo(player.ID, blockedMid)
			if objective == "besiege_capital" {
				objective = "conquer_border"
			}
			transitNote = fmt.Sprintf(
				" PASSAGE FORCED! Defying %s's refusal (%s), your army crossed their border and sparked war!",
				blocker.ShortName, blockedReason,
			)
			forcedBlockerName = blocker.ShortName
		} else {
			route = *selectedRoute
			var midNames []string
			for _, m := range selectedRoute.TransitIDs {
				if world.Nations[m].Alive {
					grantedMids = append(grantedMids, world.Nations[m])
					midNames = append(midNames, world.Nations[m].ShortName)
				}
			}
			if len(midNames) > 0 {
				transitNote = fmt.Sprintf(" (Granted military passage through %s.)", strings.Join(midNames, ", "))
			}
		}
	}

	if need := ShipsNeeded(troops); GoesBySea(route, objective) && fleet < need {
		return false, fmt.Sprintf(
			"Carrying %s soldiers across the sea to %s takes %d ships, at %d soldiers to a ship. You are sending %d.",
			FormatComma(troops), target.ShortName, need, SoldiersPerShip, fleet,
		)
	}

	okWar, warErr, allyMsgs := ensureWarState(world, player.ID, actualTargetID)
	if !okWar {
		return false, warErr
	}

	if forcedBlockerName != "" {
		world.Chronicle = append(world.Chronicle, fmt.Sprintf(
			"Year %d: %s forced military passage into %s, sparking war!",
			world.Year, player.ShortName, forcedBlockerName,
		))
	}
	for _, m := range grantedMids {
		if !world.IsAllied(player.ID, m.ID) {
			world.AdjustRelation(player.ID, m.ID, 3)
		}
		if m.ID != targetID && !world.AtWar(m.ID, targetID) {
			world.AdjustRelation(m.ID, targetID, -8)
		}
	}

	pathNodes := slices.Clone(route.Path)
	if len(pathNodes) < 2 {
		pathNodes = []string{player.ID, actualTargetID}
	}
	cmdName := PickCampaignCommander(world, player)
	cavCommit, chCommit := attachMountedToCampaign(world, player, objective, troops, avail)
	camp := &Campaign{
		ID:                fmt.Sprintf("C%d", world.NextCampaignNum),
		AttackerID:        player.ID,
		DefenderID:        actualTargetID,
		Objective:         objective,
		TroopsCommitted:   troops,
		CavalryCommitted:  cavCommit,
		ChariotsCommitted: chCommit,
		FleetCommitted:    fleet,
		DistanceYears:     route.Distance,
		MarchYearsLeft:    max(0, route.Distance-1),
		Terrain:           route.Terrain,
		Frontier:          byFrontier,
		GeneralName:       cmdName,
		RulerPresent:      rulerGoesWithArmy,
		SupplyLevel:       100.0,
		SupplyMode:        "depot",
		TransitPath:       pathNodes,
	}
	world.NextCampaignNum++
	world.Campaigns = append(world.Campaigns, camp)

	homeTroops := max(0, avail-troops)
	homeShips := max(0, availFleet-fleet)
	allySuffix := ""
	if len(allyMsgs) > 0 {
		allySuffix = " " + strings.Join(allyMsgs, " ")
	}
	var mountedParts []string
	if cavCommit > 0 {
		mountedParts = append(mountedParts, fmt.Sprintf("%s fast horsemen", FormatComma(cavCommit)))
	}
	if chCommit > 0 {
		mountedParts = append(mountedParts, fmt.Sprintf("%d %s", chCommit, Pluralize(chCommit, "war-chariot", "war-chariots")))
	}
	mountedNote := ""
	if len(mountedParts) > 0 {
		mountedNote = " with " + strings.Join(mountedParts, " and ")
	}
	garrisonNote := fmt.Sprintf(" (Leaving %s troops and %d %s to guard home.)", FormatComma(homeTroops), homeShips, Pluralize(homeShips, "ship", "ships"))
	if camp.MarchYearsLeft > 0 {
		garrisonNote += fmt.Sprintf(" %s is a year's march away: the host will spend this year upon the road, join battle no sooner than next spring, and require another full year for the march home.", target.ShortName)
	}

	if rulerGoesWithArmy {
		player.RulerLocation = camp.ID
		return true, fmt.Sprintf(
			"You take personal command of %s troops%s marching on %s (%s).%s%s If the campaign stretches into next year, %s will govern %s!%s",
			FormatComma(troops), mountedNote, target.ShortName, FormatObjective(objective), transitNote, garrisonNote,
			player.Deputy.Titled(), player.Capital, allySuffix,
		)
	}
	return true, fmt.Sprintf(
		"%s departs with %s troops%s toward %s (%s).%s%s You remain in %s.%s",
		cmdName, FormatComma(troops), mountedNote, target.ShortName, FormatObjective(objective),
		transitNote, garrisonNote, player.Capital, allySuffix,
	)
}
