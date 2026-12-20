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
		Desc: "Heavy infantry shock; excels for Spartan, Roman, and Macedonian lines.",
		Hint: "Strong vs Skirmish | Weak vs Flanking & Feigned Retreat",
	},
	"flank_cavalry": {
		ID:   "flank_cavalry",
		Name: "Flanking Envelopment",
		Desc: "Turn enemy wings with cavalry/fast detachments; devastating on plains.",
		Hint: "Strong vs Heavy Line & Skirmish | Weak vs Defensive Anchor",
	},
	"skirmish_harass": {
		ID:   "skirmish_harass",
		Name: "Skirmish & Missile Volley",
		Desc: "Harass enemy lines with arrows, javelins, and slings to erode cohesion.",
		Hint: "Strong vs Defensive Anchor | Weak vs Heavy Line & Flanking",
	},
	"shield_wall": {
		ID:   "shield_wall",
		Name: "Defensive Anchor & Entrench",
		Desc: "Hold ground and cut losses (-25%); lethal in passes, hills, and rivers.",
		Hint: "Strong vs Flanking, Heavy Line & Ambush | Weak vs Skirmish",
	},
	"feigned_retreat": {
		ID:   "feigned_retreat",
		Name: "Feigned Retreat & Ambush",
		Desc: "Lure foes into a trap; huge payoff if well-trained (>=62), risky if low morale.",
		Hint: "Strong vs Heavy Line & Flanking | Weak vs Defensive Anchor",
	},
	"orderly_withdraw": {
		ID:   "orderly_withdraw",
		Name: "Orderly Withdrawal",
		Desc: "Disengage cleanly to preserve the army for another season.",
		Hint: "Cedes the field immediately with light casualties",
	},
}

type tacticPair struct {
	mine  string
	enemy string
}

// TacticMatchups encodes the rock-paper-scissors combat modifiers.
var TacticMatchups = map[tacticPair]float64{
	{"phalanx_push", "skirmish_harass"}:  0.14,
	{"phalanx_push", "feigned_retreat"}:  -0.18,
	{"phalanx_push", "flank_cavalry"}:    -0.12,
	{"flank_cavalry", "phalanx_push"}:    0.16,
	{"flank_cavalry", "skirmish_harass"}: 0.15,
	{"flank_cavalry", "shield_wall"}:     -0.14,
	{"skirmish_harass", "shield_wall"}:   0.12,
	{"skirmish_harass", "phalanx_push"}:  -0.10,
	{"skirmish_harass", "flank_cavalry"}: -0.14,
	{"shield_wall", "flank_cavalry"}:     0.16,
	{"shield_wall", "phalanx_push"}:      0.08,
	{"shield_wall", "feigned_retreat"}:   0.14,
	{"feigned_retreat", "phalanx_push"}:  0.22,
	{"feigned_retreat", "flank_cavalry"}: 0.12,
	{"feigned_retreat", "shield_wall"}:   -0.16,
}

// BattleSideState holds live state for one army during a multi-round battle.
type BattleSideState struct {
	NationID        string
	Name            string
	DoctrineID      string
	Troops          int
	InitialTroops   int
	Fleet           int
	Morale          float64
	Training        float64
	CommanderSkill  int
	CommanderTrait  string
	CommanderName   string
	RulerCommanding bool
	Fortifications  float64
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
}

// BattleResult summarizes the full outcome of a battle.
type BattleResult struct {
	AttackerID          string
	DefenderID          string
	Terrain             string
	WinnerSide          string // "attacker", "defender", "draw"
	AttackerLosses      int
	DefenderLosses      int
	AttackerFleetLosses int
	DefenderFleetLosses int
	RoundsFought        int
	PlayerVisitedLate   bool
	RoundReports        []BattleRoundReport
	Summary             string
	NavalReport         string
	ModifiersSummary    string
	OverwhelmingVictory bool
	AttackerCaptured    int
	DefenderCaptured    int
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

// RunDeputyCapitalTurn runs domestic policy via the realm's Deputy when the ruler is away.
func RunDeputyCapitalTurn(nation *Nation, world *WorldState, rng *RNG) []string {
	dep := nation.Deputy
	p := &nation.Policy
	g := nation.Greer
	actions := []string{
		fmt.Sprintf(
			"DISPATCH FROM %s: While you remained in the field, %s %s (%s, Skill %d/10) governed in your stead:",
			strings.ToUpper(nation.Capital), dep.Title, dep.Name, dep.Personality, dep.Competence,
		),
	}

	switch dep.Personality {
	case "Cautious Steward":
		if g.LastSurplus < 2.0 || g.CollapseStage >= 2 {
			p.CapitalStance = "retrench"
			actions = append(actions, "  - Ordered prudent retrenchment to protect the treasury and halt infrastructure decay.")
		} else {
			p.CapitalStance = "maintain"
			actions = append(actions, "  - Maintained existing roads, granaries, and civic offices without risky expansion.")
		}
		if g.SoilFertility < 62.0 && nation.GrainStores > 50.0 {
			p.LandPolicy = "fallow_restoration"
			actions = append(actions, "  - Enforced fallow soil restoration across overworked estates.")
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
		actions = append(actions, "  - Favored noble latifundia estates and raised levies on smallholders to fill aristocratic coffers.")
		if p.CapitalStance == "expand" {
			actions = append(actions, "  - Commissioned grand monuments in the capital, increasing maintenance burdens.")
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
		actions = append(actions, "  - Distributed debt relief to free smallholders and eased taxes, winning popular cheers.")

	case "Warhawk":
		p.TaxLevel = "heavy"
		p.TechPatronage = "none"
		p.CapitalStance = "maintain"
		doc := Doctrines[nation.DoctrineID]
		headroom := max(0, nation.MaxLevyPool(doc)-nation.StandingTroops)
		if nation.Treasury > 80.0 && headroom >= 500 {
			affordable := int((nation.Treasury-40.0)/32.0) * 500
			addTroops := min(1500, min(affordable, (headroom/500)*500))
			if addTroops >= 500 {
				nation.Treasury -= (float64(addTroops) / 1000.0) * 32.0
				nation.StandingTroops += addTroops
				actions = append(actions, fmt.Sprintf("  - Levied %s fresh soldiers and raised war taxes to press the conflict.", FormatComma(addTroops)))
			} else {
				actions = append(actions, "  - Imposed war taxes and diverted funds from scholars to military readiness.")
			}
		} else {
			actions = append(actions, "  - Tightened war taxes and drilled home garrisons.")
		}

	case "Scholarly Patron":
		if nation.Treasury > 100.0 {
			p.TechPatronage = "generous"
		} else {
			p.TechPatronage = "modest"
		}
		p.CapitalStance = "maintain"
		p.TaxLevel = "moderate"
		actions = append(actions, fmt.Sprintf("  - Funded academies and workshops (%s patronage) focused on %s.", p.TechPatronage, nation.Tech.Focus))

	default: // Corrupt Favorite
		skimmed := math.Min(nation.Treasury*0.18, 45.0)
		nation.Treasury = math.Max(0.0, nation.Treasury-skimmed)
		nation.Stability = Clamp(nation.Stability-3.0, 0.0, 100.0)
		p.TaxLevel = "heavy"
		if nation.Treasury < 60.0 {
			p.CoinPolicy = "mild_debase"
			actions = append(actions, "  - Quietly debased the coinage while enriching palace cronies!")
		} else {
			actions = append(actions, fmt.Sprintf("  - Siphoned ~%.0f %s in 'administrative fees' and raised taxes.", skimmed, nation.CurrencyName))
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

	weights := make(map[string]float64, len(CombatTactics))
	for _, t := range CombatTactics {
		weights[t] = math.Pow(doctrineTacticFit(me.DoctrineID, t), 3.0)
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
		if me.Fortifications > 0.0 && enemy.Fortifications == 0.0 {
			enemyPrev = last.AttackerTactic
		}
		for _, t := range CombatTactics {
			edge := TacticMatchups[tacticPair{t, enemyPrev}]
			if edge > 0.0 {
				weights[t] *= 1.0 + edge*2.0
			} else if edge < 0.0 {
				weights[t] *= math.Max(0.65, 1.0+edge*1.5)
			}
		}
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

	weights := scoreGeneralTactics(me, enemy, terrain, prevReports)
	if me.CommanderSkill >= 8 && rng.Float64() < 0.65 {
		return bestKeyByScore(CombatTactics, weights)
	}

	probs := make([]float64, len(CombatTactics))
	for i, c := range CombatTactics {
		probs[i] = math.Max(0.05, weights[c])
	}
	return rng.WeightedPick(CombatTactics, probs)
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
		rec = bestKeyByScore(CombatTactics, weights)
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
			s1 = fmt.Sprintf("%s's %s doctrine excels %s (%+.0f%% vs our %+.0f%%), and %s.",
				enemy.Name, enemyDocLbl, terPhrase, enemyTer*100, myTer*100, deficiency)
		} else {
			s1 = fmt.Sprintf("%s's %s doctrine has the edge %s (%+.0f%% vs our %+.0f%%).",
				enemy.Name, enemyDocLbl, terPhrase, enemyTer*100, myTer*100)
		}
	case myTer <= -0.05:
		suffix := "."
		if deficiency != "" {
			suffix = fmt.Sprintf(", and %s.", deficiency)
		}
		s1 = fmt.Sprintf("Our %s formations struggle %s (%+.0f%%)%s", myDocLbl, terPhrase, myTer*100, suffix)
	case myTer-enemyTer >= 0.10:
		s1 = fmt.Sprintf("Fighting %s favors our %s doctrine (%+.0f%% vs their %+.0f%%).",
			terPhrase, myDocLbl, myTer*100, enemyTer*100)
	case enemyDoc.Cavalry >= 1.25 && doc.Cavalry <= 0.85 && deficiency != "":
		s1 = fmt.Sprintf("%s's %s cavalry threatens our wings, where %s.", enemy.Name, enemyDocLbl, deficiency)
	case enemyDoc.HeavyInfantry >= 1.25 && doc.HeavyInfantry <= 0.95:
		s1 = fmt.Sprintf("%s's %s heavy line outmatches ours in a frontal brawl.", enemy.Name, enemyDocLbl)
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
				"We are hopelessly outnumbered (%s vs %s) and risk near-total annihilation in a pitched clash—I advise %s to save the army for another season.",
				FormatComma(me.Troops), FormatComma(enemy.Troops), recName,
			)
		} else {
			s2 = fmt.Sprintf(
				"With %s troops remaining and morale at %.0f, I advise %s to save the army for another season.",
				FormatComma(me.Troops), me.Morale, recName,
			)
		}
		return rec, s1 + " " + s2
	}

	enemyPrev := ""
	if len(prevReports) > 0 {
		last := prevReports[len(prevReports)-1]
		if me.Fortifications > 0.0 && enemy.Fortifications == 0.0 {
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
		if me.Morale < 48.0 {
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
		if enemyPrev != "" && TacticMatchups[tacticPair{"shield_wall", enemyPrev}] > 0 && me.CommanderSkill >= 7 {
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
		if enemyDoc.HeavyInfantry >= 1.25 && me.CommanderSkill >= 6 {
			purpose = "to turn their heavy infantry wings"
		} else {
			purpose = "to envelop their flanks with our cavalry"
		}
	case "skirmish_harass":
		if enemy.Fortifications >= 55.0 || enemyPrev == "shield_wall" {
			purpose = "to wear down their entrenched line from range"
		} else {
			purpose = "to erode their cohesion with missile volleys"
		}
	default:
		purpose = "to lure their aggressive ranks into a disciplined ambush"
	}

	var s2 string
	if len(contextBits) > 0 {
		s2 = fmt.Sprintf("Since %s, I advise %s %s.", strings.Join(contextBits, " and "), recName, purpose)
	} else {
		s2 = fmt.Sprintf("I advise %s %s.", recName, purpose)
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

	initMorale := func(n *Nation, docID string, rulerHere bool) float64 {
		doc := Doctrines[docID]
		m := 62.0 + (n.ArmyTraining-60.0)*0.35 + (n.Stability-60.0)*0.20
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
	defRuler := event.PlayerSide == "defender" && event.PlayerAlreadyPresent

	atkCmdName := atkN.General.Name
	atkCmdSkill := atkN.General.Competence
	for _, c := range world.Campaigns {
		if c.ID == event.CampaignID && c.GeneralName != "" && c.GeneralName != atkN.General.Name {
			atkCmdName = c.GeneralName
			atkCmdSkill = max(4, atkN.General.Competence-2)
			break
		}
	}

	atk := BattleSideState{
		NationID:        atkN.ID,
		Name:            atkN.ShortName,
		DoctrineID:      atkN.DoctrineID,
		Troops:          max(0, event.AttackerTroops),
		InitialTroops:   max(0, event.AttackerTroops),
		Fleet:           event.AttackerFleet,
		Morale:          initMorale(atkN, atkN.DoctrineID, atkRuler),
		Training:        atkN.ArmyTraining,
		CommanderSkill:  atkCmdSkill,
		CommanderTrait:  atkN.General.Trait,
		CommanderName:   atkCmdName,
		RulerCommanding: atkRuler,
		Fortifications:  0.0,
	}
	dfn := BattleSideState{
		NationID:        defN.ID,
		Name:            defN.ShortName,
		DoctrineID:      defN.DoctrineID,
		Troops:          max(0, event.DefenderTroops),
		InitialTroops:   max(0, event.DefenderTroops),
		Fleet:           event.DefenderFleet,
		Morale:          initMorale(defN, defN.DoctrineID, defRuler),
		Training:        defN.ArmyTraining,
		CommanderSkill:  defN.General.Competence,
		CommanderTrait:  defN.General.Trait,
		CommanderName:   defN.General.Name,
		RulerCommanding: defRuler,
		Fortifications:  defN.Fortifications,
	}

	// Coastal / naval prelude
	atkFleetLoss := 0
	defFleetLoss := 0
	navalEdgeAtk := 0.0
	navalReport := ""
	if atk.Fleet > 0 || dfn.Fleet > 0 {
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

	fortBonus := defN.Fortifications / 500.0
	if event.Terrain == "siege" {
		fortBonus = math.Max(0.0, (defN.Fortifications/200.0)-(atkDoc.Siege-1.0)*0.25)
	}
	atkTrainMult := 0.65 + atk.Training/160.0
	defTrainMult := 0.65 + dfn.Training/160.0
	modifiersSummary := fmt.Sprintf(
		"Battle Factors -> Training: %s %.0f (x%.2f) vs %s %.0f (x%.2f) | %s Forts %.0f (+%.0f%% def)",
		atk.Name, atk.Training, atkTrainMult, dfn.Name, dfn.Training, defTrainMult, dfn.Name, defN.Fortifications, fortBonus*100,
	)
	if event.AttackerFleet > 0 || event.DefenderFleet > 0 {
		modifiersSummary += fmt.Sprintf(" | Fleet: %d %s vs %d %s",
			event.AttackerFleet, Pluralize(event.AttackerFleet, "ship", "ships"),
			event.DefenderFleet, Pluralize(event.DefenderFleet, "ship", "ships"))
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
			Narrative:                 fmt.Sprintf("%s had no standing troops left to take the field! %s advanced virtually unopposed.%s", dfn.Name, atk.Name, wallMsg),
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

			var atkTac, defTac string
			if playerCommandsThisRound && event.PlayerSide == "attacker" {
				atkTac = tacticChooser(atk, dfn, event.Terrain, rnd, reports)
			} else {
				atkTac = ChooseGeneralTactic(atk, dfn, event.Terrain, rnd, rng, reports)
			}
			if playerCommandsThisRound && event.PlayerSide == "defender" {
				defTac = tacticChooser(dfn, atk, event.Terrain, rnd, reports)
			} else {
				defTac = ChooseGeneralTactic(dfn, atk, event.Terrain, rnd, rng, reports)
			}

			// Handle withdrawal
			if atkTac == "orderly_withdraw" || defTac == "orderly_withdraw" {
				var atkCas, defCas int
				var narr string
				if atkTac == "orderly_withdraw" && defTac != "orderly_withdraw" {
					atkCas = min(atk.Troops, int(float64(atk.Troops)*rng.Uniform(0.04, 0.08)))
					defCas = min(dfn.Troops, max(0, int(float64(min(dfn.Troops, atk.Troops))*rng.Uniform(0.01, 0.03))))
					atk.Troops = max(0, atk.Troops-atkCas)
					dfn.Troops = max(0, dfn.Troops-defCas)
					winnerSide = "defender"
					overwhelmingVictory = float64(dfn.Troops) >= float64(max(1, atk.InitialTroops))*3.0
					narr = fmt.Sprintf("Round %d: %s executed an orderly withdrawal from the field, ceding victory to %s.", rnd, atk.Name, dfn.Name)
				} else if defTac == "orderly_withdraw" && atkTac != "orderly_withdraw" {
					defCas = min(dfn.Troops, int(float64(dfn.Troops)*rng.Uniform(0.04, 0.08)))
					atkCas = min(atk.Troops, max(0, int(float64(min(atk.Troops, dfn.Troops))*rng.Uniform(0.01, 0.03))))
					atk.Troops = max(0, atk.Troops-atkCas)
					dfn.Troops = max(0, dfn.Troops-defCas)
					winnerSide = "attacker"
					overwhelmingVictory = float64(atk.Troops) >= float64(max(1, dfn.InitialTroops))*3.0
					narr = fmt.Sprintf("Round %d: %s withdrew in good order, leaving %s masters of the field.", rnd, dfn.Name, atk.Name)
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
				brokeEarly = true
				break
			}

			atkTerrain := atkDoc.TerrainBonuses[event.Terrain]
			defTerrain := defDoc.TerrainBonuses[event.Terrain]
			homeEdges := map[string]float64{"siege": 0.22, "pass": 0.16, "river": 0.12, "hills": 0.10}
			baseHome, ok := homeEdges[event.Terrain]
			if !ok {
				baseHome = 0.03
			}
			defHomeEdge := baseHome + fortBonus

			atkMatch := TacticMatchups[tacticPair{atkTac, defTac}]
			defMatch := TacticMatchups[tacticPair{defTac, atkTac}]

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

			atkPower := math.Pow(float64(max(1, atk.Troops)), frontageExp) *
				doctrineTacticFit(atk.DoctrineID, atkTac) *
				atkTrainMult *
				(0.75 + atk.Morale/240.0) *
				(1.0 + atkTerrain + atkMatch + atkCmd + navalEdgeAtk) *
				rng.Uniform(0.88, 1.14)
			defPower := math.Pow(float64(max(1, dfn.Troops)), frontageExp) *
				doctrineTacticFit(dfn.DoctrineID, defTac) *
				defTrainMult *
				(0.75 + dfn.Morale/240.0) *
				(1.0 + defTerrain + defMatch + defCmd + defHomeEdge - navalEdgeAtk) *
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
				defCapRnd += surrendered
				surrenderNotes = append(surrenderNotes, fmt.Sprintf("%s %s soldiers laid down their arms and surrendered!", FormatComma(surrendered), dfn.Name))
			}

			atkTotalCaptured += atkCapRnd
			defTotalCaptured += defCapRnd

			atkLabel := Tactics[atkTac].Name
			defLabel := Tactics[defTac].Name
			edgeText := "Shield clashed on shield in a brutal, swaying struggle."
			if ratio > 1.15 {
				edgeText = fmt.Sprintf("%s seized the initiative and drove %s back!", atk.Name, dfn.Name)
			} else if ratio < 0.85 {
				edgeText = fmt.Sprintf("%s held the upper hand and bloodied %s's ranks!", dfn.Name, atk.Name)
			}

			lateTag := ""
			if visitedLate && rnd == 1 {
				lateTag = " [You were still riding to the field; your general directed Round 1.]"
			} else if visitedLate && rnd == 2 {
				lateTag = " [You galloped onto the field and assumed direct command!]"
			}

			var capParts []string
			if atkCapRnd > 0 {
				capParts = append(capParts, fmt.Sprintf("%s %s", atk.Name, FormatComma(atkCapRnd)))
			}
			if defCapRnd > 0 {
				capParts = append(capParts, fmt.Sprintf("%s %s", dfn.Name, FormatComma(defCapRnd)))
			}
			capTag := ""
			if len(capParts) > 0 {
				capTag = fmt.Sprintf(" [Captured: %s]", strings.Join(capParts, ", "))
			}
			surrTag := ""
			if len(surrenderNotes) > 0 {
				surrTag = " " + strings.Join(surrenderNotes, " ")
			}

			narr := fmt.Sprintf(
				"Round %d: %s used %s vs %s's %s. %s Losses: %s -%s, %s -%s.%s%s%s",
				rnd, atk.Name, atkLabel, dfn.Name, defLabel, edgeText,
				atk.Name, FormatComma(atkCas), dfn.Name, FormatComma(defCas),
				capTag, surrTag, lateTag,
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
			})

			// Check for rout / break
			if dfn.Troops <= 0 || dfn.Morale < 18.0 || float64(dfn.Troops) < float64(dfn.InitialTroops)*0.25 {
				winnerSide = "attacker"
				troopAdv := float64(atk.Troops) / float64(max(1, dfn.Troops))
				routSeverity := math.Max(outmatched, troopAdv*0.75)
				routFrac := Clamp(0.14+math.Max(0.0, routSeverity-2.0)*0.18, 0.14, 0.85)
				routExtra := min(dfn.Troops, int(float64(dfn.Troops)*routFrac))
				dfn.Troops = max(0, dfn.Troops-routExtra)
				baseCap := 0.30
				if routSeverity >= 2.8 {
					baseCap = 0.55
				}
				routCapShare := Clamp(
					baseCap+math.Max(0.0, atk.Morale-dfn.Morale)*0.0025+math.Max(0.0, atk.Training-dfn.Training)*0.0025,
					0.25, 0.75,
				)
				routCaptured := min(routExtra, int(float64(routExtra)*routCapShare))
				defTotalCaptured += routCaptured
				reports[len(reports)-1].DefenderCaptured += routCaptured
				if routSeverity >= 2.8 {
					overwhelmingVictory = true
					routCapTxt := ""
					if routCaptured > 0 {
						routCapTxt = fmt.Sprintf(" (%s taken prisoner in the rout)", FormatComma(routCaptured))
					}
					reports[len(reports)-1].Narrative += fmt.Sprintf(" Overwhelmed and encircled, %s's remnant was shattered%s!", dfn.Name, routCapTxt)
				} else {
					capNote := ""
					if routCaptured > 0 {
						capNote = fmt.Sprintf(" (%s captured)", FormatComma(routCaptured))
					}
					reports[len(reports)-1].Narrative += fmt.Sprintf(" %s's line broke in rout%s!", dfn.Name, capNote)
				}
				brokeEarly = true
				break
			}
			if atk.Troops <= 0 || atk.Morale < 18.0 || float64(atk.Troops) < float64(atk.InitialTroops)*0.25 {
				winnerSide = "defender"
				troopAdv := float64(dfn.Troops) / float64(max(1, atk.Troops))
				routSeverity := math.Max(outmatched, troopAdv*0.75)
				routFrac := Clamp(0.14+math.Max(0.0, routSeverity-2.0)*0.18, 0.14, 0.85)
				routExtra := min(atk.Troops, int(float64(atk.Troops)*routFrac))
				atk.Troops = max(0, atk.Troops-routExtra)
				baseCap := 0.30
				if routSeverity >= 2.8 {
					baseCap = 0.55
				}
				routCapShare := Clamp(
					baseCap+math.Max(0.0, dfn.Morale-atk.Morale)*0.0025+math.Max(0.0, dfn.Training-atk.Training)*0.0025,
					0.25, 0.75,
				)
				routCaptured := min(routExtra, int(float64(routExtra)*routCapShare))
				atkTotalCaptured += routCaptured
				reports[len(reports)-1].AttackerCaptured += routCaptured
				if routSeverity >= 2.8 {
					overwhelmingVictory = true
					routCapTxt := ""
					if routCaptured > 0 {
						routCapTxt = fmt.Sprintf(" (%s taken prisoner in the rout)", FormatComma(routCaptured))
					}
					reports[len(reports)-1].Narrative += fmt.Sprintf(" Overwhelmed and encircled, %s's small host was shattered%s!", atk.Name, routCapTxt)
				} else {
					capNote := ""
					if routCaptured > 0 {
						capNote = fmt.Sprintf(" (%s captured)", FormatComma(routCaptured))
					}
					reports[len(reports)-1].Narrative += fmt.Sprintf(" %s's line shattered in retreat%s!", atk.Name, capNote)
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

	var summary string
	switch winnerSide {
	case "attacker":
		summary = fmt.Sprintf(
			"VICTORY FOR %s on %s ground! (%s lost %s%s; %s lost %s%s).",
			strings.ToUpper(atk.Name), event.Terrain, atk.Name, FormatComma(atkTotalLoss), atkCapStr, dfn.Name, FormatComma(defTotalLoss), defCapStr,
		)
	case "defender":
		summary = fmt.Sprintf(
			"VICTORY FOR %s on %s ground! (%s lost %s%s; %s lost %s%s).",
			strings.ToUpper(dfn.Name), event.Terrain, dfn.Name, FormatComma(defTotalLoss), defCapStr, atk.Name, FormatComma(atkTotalLoss), atkCapStr,
		)
	default:
		summary = fmt.Sprintf(
			"BLOODY STALEMATE between %s and %s! (%s lost %s%s; %s lost %s%s).",
			atk.Name, dfn.Name, atk.Name, FormatComma(atkTotalLoss), atkCapStr, dfn.Name, FormatComma(defTotalLoss), defCapStr,
		)
	}

	return BattleResult{
		AttackerID:          atk.NationID,
		DefenderID:          dfn.NationID,
		Terrain:             event.Terrain,
		WinnerSide:          winnerSide,
		AttackerLosses:      atkTotalLoss,
		DefenderLosses:      defTotalLoss,
		AttackerFleetLosses: atkFleetLoss,
		DefenderFleetLosses: defFleetLoss,
		RoundsFought:        len(reports),
		PlayerVisitedLate:   visitedLate,
		RoundReports:        reports,
		Summary:             summary,
		NavalReport:         navalReport,
		ModifiersSummary:    modifiersSummary,
		OverwhelmingVictory: overwhelmingVictory,
		AttackerCaptured:    atkTotalCaptured,
		DefenderCaptured:    defTotalCaptured,
	}
}

func liberateVictorsCaptives(world *WorldState, victor, defeated *Nation) string {
	freedMil := world.ReleaseMilitaryPrisoners(defeated.ID, victor.ID, -1)
	freedCiv := world.ReleaseCivilianCaptives(defeated.ID, victor.ID, -1)
	var parts []string
	if freedMil > 0 {
		parts = append(parts, fmt.Sprintf("%s captured soldiers", FormatComma(freedMil)))
	}
	if freedCiv > 0.0 {
		parts = append(parts, fmt.Sprintf("%.1fk raided civilians", freedCiv))
	}
	if len(parts) == 0 {
		return ""
	}
	msg := fmt.Sprintf("CAPTIVES LIBERATED! %s returned home from %s to %s!",
		strings.Join(parts, " and "), defeated.ShortName, victor.ShortName)
	world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, msg))
	return msg
}

// ApplyBattleAndCampaignOutcome applies casualties, prisoners, plunder, conquest, tribute, and campaign progress.
func ApplyBattleAndCampaignOutcome(world *WorldState, campaign *Campaign, result BattleResult, rng *RNG) []string {
	var notes []string
	atk := world.Nations[campaign.AttackerID]
	dfn := world.Nations[campaign.DefenderID]

	if result.AttackerCaptured > 0 {
		world.AddMilitaryPrisoners(dfn.ID, atk.ID, result.AttackerCaptured)
	}
	if result.DefenderCaptured > 0 {
		world.AddMilitaryPrisoners(atk.ID, dfn.ID, result.DefenderCaptured)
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
	atk.StandingTroops = max(0, atk.StandingTroops-atkPermLoss-result.AttackerCaptured)
	dfn.StandingTroops = max(0, dfn.StandingTroops-defPermLoss-result.DefenderCaptured)
	if atk.ID == world.PlayerID && atkRecovered >= 100 {
		notes = append(notes, fmt.Sprintf("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(atkRecovered), atk.ShortName))
	}
	if dfn.ID == world.PlayerID && defRecovered >= 100 {
		notes = append(notes, fmt.Sprintf("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(defRecovered), dfn.ShortName))
	}
	atk.Smallholders = math.Max(6.0, atk.Smallholders-float64(atkNonCap)/1800.0)
	dfn.Smallholders = math.Max(6.0, dfn.Smallholders-float64(defNonCap)/1800.0)
	atk.Fleet = max(0, atk.Fleet-result.AttackerFleetLosses)
	dfn.Fleet = max(0, dfn.Fleet-result.DefenderFleetLosses)

	campaign.TroopsCommitted = min(atk.StandingTroops, max(0, campaign.TroopsCommitted-result.AttackerLosses))
	campaign.FleetCommitted = min(atk.Fleet, max(0, campaign.FleetCommitted-result.AttackerFleetLosses))
	campaign.TurnsActive++
	campaign.SurpriseAttack = false

	world.AdjustRelation(atk.ID, dfn.ID, -6)

	switch result.WinnerSide {
	case "attacker":
		atk.General.BattlesWon++
		dfn.General.BattlesLost++
		atk.Prestige = Clamp(atk.Prestige+4.5, 0.0, 100.0)
		dfn.Prestige = Clamp(dfn.Prestige-4.0, 0.0, 100.0)
		dfn.Stability = Clamp(dfn.Stability-4.5, 0.0, 100.0)
		progressGain := 48.0
		if campaign.Objective == "raid" || campaign.Objective == "naval_raid" {
			progressGain = 55.0
		}
		if result.OverwhelmingVictory {
			if dfn.StandingTroops < 900 {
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
		dfn.Prestige = Clamp(dfn.Prestige+4.5, 0.0, 100.0)
		atk.Prestige = Clamp(atk.Prestige-4.0, 0.0, 100.0)
		atk.Stability = Clamp(atk.Stability-4.5, 0.0, 100.0)
		campaign.Progress -= 35.0
	default:
		campaign.Progress += 15.0
	}

	campaignEnded := false
	if result.WinnerSide == "defender" || campaign.TroopsCommitted < 900 {
		notes = append(notes, fmt.Sprintf("%s's campaign against %s was repulsed and withdrew!", atk.ShortName, dfn.ShortName))
		campaignEnded = true
	} else if (campaign.Objective == "raid" || campaign.Objective == "naval_raid") && result.WinnerSide == "attacker" {
		plunderCoin := math.Min(dfn.Treasury*0.25, rng.Uniform(35.0, 85.0))
		plunderGrain := math.Min(dfn.GrainStores*0.22, rng.Uniform(18.0, 42.0))
		captives := math.Min(rng.Uniform(1.8, 4.5), math.Max(0.0, dfn.Smallholders-5.0))
		dfn.Treasury = math.Max(0.0, dfn.Treasury-plunderCoin)
		atk.Treasury += plunderCoin
		dfn.GrainStores = math.Max(0.0, dfn.GrainStores-plunderGrain)
		atk.GrainStores += plunderGrain
		dfn.Smallholders -= captives
		atk.Slaves += captives
		world.AddCivilianCaptives(atk.ID, dfn.ID, captives)
		raidCapLoss := math.Min(2.5, math.Max(0.0, dfn.Greer.Capital-12.0))
		dfn.Greer.Capital -= raidCapLoss
		dfn.Greer.Waste += raidCapLoss
		notes = append(notes, fmt.Sprintf(
			"RAID SUCCEEDED! %s carried off %.0f %s, %.0fk grain, and %.1fk captives from %s.",
			atk.ShortName, plunderCoin, atk.CurrencyName, plunderGrain, captives, dfn.ShortName,
		))
		campaignEnded = true
	} else if campaign.Objective == "conquer_border" && campaign.Progress >= 75.0 {
		if dfn.Provinces > 1 {
			dfn.Provinces--
			atk.Provinces++
			shiftedFarmers := dfn.Smallholders * 0.16
			dfn.Smallholders = math.Max(6.0, dfn.Smallholders-shiftedFarmers)
			atk.Smallholders += shiftedFarmers * 0.65
			atk.Slaves += shiftedFarmers * 0.35
			atk.Greer.VirginLand = Clamp(atk.Greer.VirginLand+10.0, 0.0, 100.0)
			atk.Greer.SoilFertility = Clamp(atk.Greer.SoilFertility+4.0, 15.0, 120.0)
			atk.Prestige = Clamp(atk.Prestige+8.0, 0.0, 100.0)
			dfn.Stability = Clamp(dfn.Stability-8.0, 0.0, 100.0)
			notes = append(notes, fmt.Sprintf(
				"PROVINCE CONQUERED! %s annexed a border province from %s (now %d vs %d provinces)!",
				atk.ShortName, dfn.ShortName, atk.Provinces, dfn.Provinces,
			))
		} else {
			tributeAmt := RoundTo(math.Max(25.0, dfn.Treasury*0.15+22.0), 1)
			world.Tributes[dfn.ID] = Tribute{Overlord: atk.ID, Amount: tributeAmt}
			notes = append(notes, fmt.Sprintf("%s bowed before %s, agreeing to pay %.0f annual tribute!", dfn.ShortName, atk.ShortName, tributeAmt))
			if libMsg := liberateVictorsCaptives(world, atk, dfn); libMsg != "" {
				notes = append(notes, libMsg)
			}
			world.RemoveWar(atk.ID, dfn.ID)
			world.SetTruce(atk.ID, dfn.ID, 4)
			world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool {
				if c != campaign && MakePair(c.AttackerID, c.DefenderID) == MakePair(atk.ID, dfn.ID) {
					if owner := world.Nations[c.AttackerID]; owner != nil && owner.RulerLocation == c.ID {
						owner.RulerLocation = "capital"
					}
					return true
				}
				return false
			})
		}
		campaignEnded = true
	} else if campaign.Objective == "besiege_capital" && campaign.Progress >= 85.0 {
		plunder := math.Min(dfn.Treasury*0.40, 150.0)
		dfn.Treasury = math.Max(0.0, dfn.Treasury-plunder)
		atk.Treasury += plunder
		tributeAmt := RoundTo(math.Max(28.0, 20.0+float64(dfn.Provinces)*7.0), 1)
		world.Tributes[dfn.ID] = Tribute{Overlord: atk.ID, Amount: tributeAmt}
		siegeCapLoss := math.Min(6.0, math.Max(0.0, dfn.Greer.Capital-12.0))
		dfn.Greer.Capital -= siegeCapLoss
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
		world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool {
			if c != campaign && MakePair(c.AttackerID, c.DefenderID) == MakePair(atk.ID, dfn.ID) {
				if owner := world.Nations[c.AttackerID]; owner != nil && owner.RulerLocation == c.ID {
					owner.RulerLocation = "capital"
				}
				return true
			}
			return false
		})
		campaignEnded = true
	} else {
		notes = append(notes, fmt.Sprintf(
			"The campaign in %s continues into the next season (progress %.0f%%, %s troops holding the field).",
			dfn.ShortName, campaign.Progress, FormatComma(campaign.TroopsCommitted),
		))
	}

	if campaignEnded {
		world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool { return c == campaign })
		if atk.RulerLocation == campaign.ID {
			if campaign.DistanceYears <= 1 || campaign.ReturningHome {
				atk.RulerLocation = "capital"
				notes = append(notes, fmt.Sprintf("The ruler of %s marched back to %s with the returning host.", atk.ShortName, atk.Capital))
			} else {
				atk.RulerLocation = "returning"
				notes = append(notes, fmt.Sprintf(
					"The distant campaign ended, but the long journey home means %s's ruler will not reach %s before next spring's council!",
					atk.ShortName, atk.Capital,
				))
			}
		}
	} else if campaign.RulerPresent && atk.RulerLocation == campaign.ID {
		notes = append(notes, fmt.Sprintf("With the campaign ongoing in %s, %s's ruler winters in the field camp!", dfn.ShortName, atk.ShortName))
	}

	world.ReconcileCampaignForces()
	return notes
}

// CampaignBattlePair pairs a live Campaign pointer with its BattleEvent.
type CampaignBattlePair struct {
	Campaign *Campaign
	Event    BattleEvent
}

// BuildBattleEvents builds battle events for all active campaigns this year.
func BuildBattleEvents(world *WorldState) []CampaignBattlePair {
	world.ReconcileCampaignForces()
	var events []CampaignBattlePair
	snapshot := slices.Clone(world.Campaigns)
	for _, camp := range snapshot {
		atk := world.Nations[camp.AttackerID]
		dfn := world.Nations[camp.DefenderID]
		if !atk.Alive || !dfn.Alive || !world.AtWar(atk.ID, dfn.ID) {
			world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool { return c == camp })
			if atk.RulerLocation == camp.ID {
				atk.RulerLocation = "capital"
			}
			continue
		}

		dfnDeployedElsewhere := 0
		dfnFleetDeployed := 0
		for _, c := range world.Campaigns {
			if c.AttackerID == dfn.ID {
				dfnDeployedElsewhere += c.TroopsCommitted
				dfnFleetDeployed += c.FleetCommitted
			}
		}
		dfnTroops := max(0, dfn.StandingTroops-dfnDeployedElsewhere)
		isNavalContext := camp.Terrain == "coastal" || camp.Objective == "naval_raid" || camp.FleetCommitted > 0
		dfnFleet := 0
		if isNavalContext && dfn.IsCoastal {
			dfnFleet = max(0, dfn.Fleet-dfnFleetDeployed)
		}

		isPlayer := world.PlayerID == atk.ID || world.PlayerID == dfn.ID
		playerSide := ""
		if world.PlayerID == atk.ID {
			playerSide = "attacker"
		} else if world.PlayerID == dfn.ID {
			playerSide = "defender"
		}

		playerAlreadyPresent := false
		if playerSide == "attacker" {
			playerAlreadyPresent = camp.RulerPresent && atk.RulerLocation == camp.ID
		} else if playerSide == "defender" {
			playerAlreadyPresent = camp.Objective == "besiege_capital" && dfn.RulerLocation == "capital" && dfnTroops > 0
		}

		totalMen := camp.TroopsCommitted + dfnTroops
		complicated := dfnTroops > 0 && (totalMen >= 4000 ||
			camp.Terrain == "pass" || camp.Terrain == "river" || camp.Terrain == "siege" || camp.Terrain == "coastal" ||
			camp.Objective == "conquer_border" || camp.Objective == "besiege_capital" ||
			camp.SurpriseAttack)

		terrain := camp.Terrain
		if camp.Objective == "besiege_capital" && camp.Progress >= 35.0 {
			terrain = "siege"
		}

		prefix := ""
		if camp.SurpriseAttack {
			prefix = "[SURPRISE ATTACK!] "
		}
		fleetTxt := ""
		if camp.FleetCommitted > 0 || dfnFleet > 0 {
			fleetTxt = fmt.Sprintf(" | Ships: %d vs %d", camp.FleetCommitted, dfnFleet)
		}
		desc := fmt.Sprintf(
			"%s%s (%s troops, Train %.0f, Gen. %s) clashes with %s (%s troops, Train %.0f, Forts %.0f, Gen. %s) on %s terrain [%s]%s.",
			prefix, atk.Name, FormatComma(camp.TroopsCommitted), atk.ArmyTraining, camp.GeneralName,
			dfn.Name, FormatComma(dfnTroops), dfn.ArmyTraining, dfn.Fortifications, dfn.General.Name,
			terrain, FormatObjective(camp.Objective), fleetTxt,
		)

		ev := BattleEvent{
			CampaignID:           camp.ID,
			AttackerID:           atk.ID,
			DefenderID:           dfn.ID,
			Terrain:              terrain,
			AttackerTroops:       camp.TroopsCommitted,
			DefenderTroops:       dfnTroops,
			AttackerFleet:        camp.FleetCommitted,
			DefenderFleet:        dfnFleet,
			IsPlayerInvolved:     isPlayer,
			PlayerSide:           playerSide,
			PlayerAlreadyPresent: playerAlreadyPresent,
			Complicated:          complicated,
			Description:          desc,
			IsSurpriseAttack:     camp.SurpriseAttack,
		}
		events = append(events, CampaignBattlePair{Campaign: camp, Event: ev})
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
	score := float64(relAtk) - float64(relTgt)*0.65 + float64(transit.Friendliness-5)*2.0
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

	if IsDirectNeighbor(player.ID, targetID) {
		route = GetRouteInfo(player.ID, targetID)
		if route.Route == "sea" && fleet < 8 {
			return false, fmt.Sprintf("An overseas campaign against %s requires at least 8 warships to transport troops!", target.ShortName)
		}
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
				return false, fmt.Sprintf("%s does not lie on a route to %s.", world.Nations[transitID].ShortName, target.ShortName)
			}
		} else {
			var feasible []RouteInfo
			for _, r := range allRoutes {
				if !r.NeedsSea || fleet >= 8 {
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

		if selectedRoute.NeedsSea && fleet < 8 {
			names := make([]string, len(selectedRoute.TransitIDs))
			for i, m := range selectedRoute.TransitIDs {
				names[i] = world.Nations[m].ShortName
			}
			return false, fmt.Sprintf(
				"Reaching %s via %s includes a sea crossing and requires at least 8 warships!",
				target.ShortName, strings.Join(names, ", "),
			)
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
			if route.Route == "sea" && fleet < 8 {
				return false, fmt.Sprintf("Forcing passage against %s across the sea requires at least 8 warships!", blocker.ShortName)
			}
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

	terrain := route.Terrain
	if objective == "naval_raid" && target.IsCoastal {
		terrain = "coastal"
	}
	cmdName := PickCampaignCommander(world, player)
	camp := &Campaign{
		ID:              fmt.Sprintf("C%d", world.NextCampaignNum),
		AttackerID:      player.ID,
		DefenderID:      actualTargetID,
		Objective:       objective,
		TroopsCommitted: troops,
		FleetCommitted:  fleet,
		DistanceYears:   route.Distance,
		Terrain:         terrain,
		GeneralName:     cmdName,
		RulerPresent:    rulerGoesWithArmy,
		SupplyLevel:     100.0,
	}
	world.NextCampaignNum++
	world.Campaigns = append(world.Campaigns, camp)

	homeTroops := max(0, avail-troops)
	homeShips := max(0, availFleet-fleet)
	allySuffix := ""
	if len(allyMsgs) > 0 {
		allySuffix = " " + strings.Join(allyMsgs, " ")
	}
	garrisonNote := fmt.Sprintf(" (Leaving %s troops and %d %s to guard home.)", FormatComma(homeTroops), homeShips, Pluralize(homeShips, "ship", "ships"))

	if rulerGoesWithArmy {
		player.RulerLocation = camp.ID
		return true, fmt.Sprintf(
			"You take personal command of %s troops marching on %s (%s).%s%s If the campaign stretches into next year, %s %s will govern %s!%s",
			FormatComma(troops), target.ShortName, FormatObjective(objective), transitNote, garrisonNote,
			player.Deputy.Title, player.Deputy.Name, player.Capital, allySuffix,
		)
	}
	return true, fmt.Sprintf(
		"%s departs with %s troops toward %s (%s).%s%s You remain in %s.%s",
		cmdName, FormatComma(troops), target.ShortName, FormatObjective(objective),
		transitNote, garrisonNote, player.Capital, allySuffix,
	)
}
