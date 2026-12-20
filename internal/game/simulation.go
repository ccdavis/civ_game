package game

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// YearSummary captures everything that happened during one simulated year.
type YearSummary struct {
	Year                int
	ClimateAnnouncement string
	DeputyReport        []string
	PlayerNotes         []string
	BattleNotes         []string
	WorldNews           []string
	BattleResults       []BattleResult
}

// SimulateOptions configures interactive callbacks for SimulateYear.
type SimulateOptions struct {
	VisitPrompt      func(ev BattleEvent, camp *Campaign) bool
	TacticChooser    TacticChooserFn
	PostVisitStay    func(camp *Campaign) bool
	DeputyAlreadyRan bool
	BattleAnnounce   func(ev BattleEvent, camp *Campaign)
	PreBattleBrief   PreBattleBriefFn
	TransitPrompt    TransitPromptFn
}

// ---------------------------------------------------------------------------
// Player Capital Actions
// ---------------------------------------------------------------------------

func RecruitTroops(nation *Nation, amount int) (bool, string) {
	doc := Doctrines[nation.DoctrineID]
	maxPool := nation.MaxLevyPool(doc)
	if amount <= 0 {
		return false, "Amount must be positive."
	}
	if nation.StandingTroops+amount > maxPool {
		return false, fmt.Sprintf("Cannot exceed manpower/mercenary ceiling of %s soldiers.", FormatComma(maxPool))
	}
	costCoin := (float64(amount) / 1000.0) * (30.0 + doc.MercenaryReliance*22.0)
	costGrain := (float64(amount) / 1000.0) * 6.0
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s (have %.0f).", costCoin, nation.CurrencyName, nation.Treasury)
	}
	if nation.GrainStores < costGrain {
		return false, fmt.Sprintf("Need %.1fk grain to equip and ration recruits.", costGrain)
	}
	nation.Treasury -= costCoin
	nation.GrainStores -= costGrain
	nation.StandingTroops += amount
	nation.ArmyTraining = Clamp(nation.ArmyTraining-(float64(amount)/float64(max(1, nation.StandingTroops)))*8.0, 25.0, 100.0)
	return true, fmt.Sprintf("Raised %s troops for %.0f %s and %.1fk grain.", FormatComma(amount), costCoin, nation.CurrencyName, costGrain)
}

func DisbandTroops(nation *Nation, world *WorldState, amount int) (bool, string) {
	deployed := 0
	for _, c := range world.Campaigns {
		if c.AttackerID == nation.ID {
			deployed += c.TroopsCommitted
		}
	}
	if amount <= 0 || nation.StandingTroops-amount < deployed {
		return false, fmt.Sprintf("Must keep at least %s troops (accounting for deployed campaigns).", FormatComma(deployed))
	}
	nation.StandingTroops -= amount
	return true, fmt.Sprintf("Disbanded %s soldiers back to their farms and workshops, easing annual upkeep.", FormatComma(amount))
}

func BuyGrain(nation *Nation, world *WorldState, amountK float64) (bool, string) {
	partners := world.TradePartnersOf(nation.ID)
	if !nation.IsCoastal && len(partners) == 0 {
		return false, "No coastal ports or trade pacts available to import grain."
	}
	if amountK <= 0 {
		return false, "Grain amount must be positive."
	}
	room := math.Max(0.0, nation.GranaryCapacity()-nation.GrainStores)
	if room < 1.0 {
		return false, fmt.Sprintf("Granaries are already full (%.0f/%.0fk).", nation.GrainStores, nation.GranaryCapacity())
	}
	buyAmt := math.Min(amountK, room)
	basePrice := 1.6
	if len(partners) >= 2 {
		basePrice = 1.4
	}
	pricePerK := basePrice / math.Max(0.55, nation.CoinPurity)
	cost := RoundTo(buyAmt*pricePerK, 1)
	if nation.Treasury < cost {
		return false, fmt.Sprintf(
			"Need %.0f %s to buy %.0fk grain (at %.2f/k; have %.0f).",
			cost, nation.CurrencyName, buyAmt, pricePerK, nation.Treasury,
		)
	}
	nation.Treasury -= cost
	nation.GrainStores += buyAmt
	return true, fmt.Sprintf(
		"Imported %.0fk grain for %.0f %s (granaries now %.0f/%.0fk).",
		buyAmt, cost, nation.CurrencyName, nation.GrainStores, nation.GranaryCapacity(),
	)
}

func InvestInAgriculture(nation *Nation, world *WorldState) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "ag_invest") {
		return false, "You have already funded a farmland & irrigation project this year."
	}
	if nation.Greer.SoilFertility >= 110.0 && nation.Smallholders >= nation.UrbanFree {
		return false, "Your farmlands are already richly cultivated and well-staffed."
	}
	costCoin := 50.0
	timberCost := 2.0
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s for irrigation, plows, and land reclamation.", costCoin, nation.CurrencyName)
	}
	if nation.Greer.Forests < 14.0+timberCost {
		return false, "Your forests are too depleted to supply timber for sluices, terraces, and farmsteads."
	}

	nation.Treasury -= costCoin
	nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-timberCost)
	nation.Greer.SoilFertility = Clamp(nation.Greer.SoilFertility+6.0, 15.0, 120.0)
	nation.Greer.VirginLand = Clamp(nation.Greer.VirginLand+3.0, 0.0, 100.0)
	nation.Greer.Capital = Clamp(nation.Greer.Capital+1.0, 12.0, 160.0)

	resettledMsg := ""
	if nation.UrbanFree > nation.Smallholders {
		settled := math.Min(4.0, (nation.UrbanFree-nation.Smallholders)*0.18)
		if settled >= 0.5 {
			nation.UrbanFree -= settled
			nation.Smallholders += settled
			resettledMsg = fmt.Sprintf(", and settled %.1fk urban families onto new smallholding plots", settled)
		}
	}

	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "ag_invest")
	}
	return true, fmt.Sprintf(
		"Built terraces & irrigation ditches (-%.0f %s, -%.1f forests): soil fertility rose to %.0f/120%s.",
		costCoin, nation.CurrencyName, timberCost, nation.Greer.SoilFertility, resettledMsg,
	)
}

func HoldCivicFestival(nation *Nation, world *WorldState) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "festival") {
		return false, "You have already held public festivals & debt relief this year."
	}
	costCoin := 55.0
	costGrain := 12.0
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s for public festivals and relief.", costCoin, nation.CurrencyName)
	}
	if nation.GrainStores < costGrain {
		return false, fmt.Sprintf("Need %.0fk grain for civic distributions (have %.0fk).", costGrain, nation.GrainStores)
	}
	nation.Treasury -= costCoin
	nation.GrainStores -= costGrain
	nation.Stability = Clamp(nation.Stability+8.0, 0.0, 100.0)
	nation.SlaveUnrest = Clamp(nation.SlaveUnrest-4.0, 0.0, 100.0)
	nation.Prestige = Clamp(nation.Prestige+1.5, 0.0, 100.0)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "festival")
	}
	return true, fmt.Sprintf(
		"Sponsored civic games & grain distributions (-%.0f %s, -%.0fk grain): Stability rose to %.0f, Slave Unrest eased to %.0f.",
		costCoin, nation.CurrencyName, costGrain, nation.Stability, nation.SlaveUnrest,
	)
}

func BuildWarships(nation *Nation, count int) (bool, string) {
	if !nation.IsCoastal {
		return false, "Landlocked realms cannot construct a war fleet."
	}
	if count <= 0 {
		return false, "Ship count must be positive."
	}
	costCoin := float64(count) * 16.0
	timberCost := float64(count) * 0.55
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s to build %d %s.", costCoin, nation.CurrencyName, count, Pluralize(count, "warship", "warships"))
	}
	if nation.Greer.Forests < 16.0+timberCost {
		return false, "Your forests are too depleted to fell enough ship timber!"
	}
	nation.Treasury -= costCoin
	nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-timberCost)
	nation.Fleet += count
	return true, fmt.Sprintf("Launched %d %s (-%.0f %s, -%.1f forests).", count, Pluralize(count, "trireme/warship", "triremes/warships"), costCoin, nation.CurrencyName, timberCost)
}

func StrengthenFortifications(nation *Nation, world *WorldState) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "fortify") {
		return false, "Your engineers have already completed a fortification project this year."
	}
	if nation.Fortifications >= 95.0 {
		return false, "Your walls and border forts are already formidable."
	}
	costCoin := 45.0
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s.", costCoin, nation.CurrencyName)
	}
	nation.Treasury -= costCoin
	nation.Fortifications = Clamp(nation.Fortifications+10.0, 10.0, 100.0)
	nation.Greer.Capital = Clamp(nation.Greer.Capital+1.5, 12.0, 160.0)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "fortify")
	}
	return true, fmt.Sprintf("Fortifications reinforced to %.0f/100 (adds slight ongoing maintenance).", nation.Fortifications)
}

func DrillArmy(nation *Nation, world *WorldState) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "drill") {
		return false, "Your army has already completed seasonal maneuvers this year."
	}
	if nation.StandingTroops <= 0 {
		return false, "You have no standing troops to drill."
	}
	costCoin := 35.0
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s for maneuvers and drill.", costCoin, nation.CurrencyName)
	}
	doc := Doctrines[nation.DoctrineID]
	capTrain := math.Min(98.0, doc.TrainingBase+14.0)
	if nation.ArmyTraining >= capTrain {
		return false, fmt.Sprintf("Army training is already near doctrinal peak (%.0f).", capTrain)
	}
	nation.Treasury -= costCoin
	deployed := 0
	if world != nil {
		for _, c := range world.Campaigns {
			if c.AttackerID == nation.ID {
				deployed += c.TroopsCommitted
			}
		}
	}
	homeFrac := Clamp(float64(max(0, nation.StandingTroops-deployed))/float64(max(1, nation.StandingTroops)), 0.0, 1.0)
	gain := 6.5 * (0.40 + 0.60*homeFrac)
	nation.ArmyTraining = Clamp(nation.ArmyTraining+gain, 20.0, capTrain)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "drill")
	}
	if deployed > 0 {
		return true, fmt.Sprintf("Drilled home garrisons (%s deployed on campaign, +%.1f gain)! Army training rose to %.0f/100.", FormatComma(deployed), gain, nation.ArmyTraining)
	}
	return true, fmt.Sprintf("Conducted seasonal maneuvers! Army training rose to %.0f/100.", nation.ArmyTraining)
}

func StartMilitaryReform(nation *Nation, targetDoctrineID string) (bool, string) {
	doc, ok := Doctrines[targetDoctrineID]
	if !ok {
		return false, "Unknown military doctrine."
	}
	if targetDoctrineID == nation.DoctrineID {
		return false, "Your army already follows that doctrine."
	}
	if nation.ReformTargetID != nil {
		return false, fmt.Sprintf("Already reforming toward %s (%d yrs left).", Doctrines[*nation.ReformTargetID].Name, nation.ReformYearsLeft)
	}
	upfront := doc.ReformCostCoin * 0.25
	if nation.Treasury < upfront {
		return false, fmt.Sprintf("Need %.0f %s upfront to begin reforms (total %.0f over %d years).",
			upfront, nation.CurrencyName, doc.ReformCostCoin, doc.ReformYears)
	}
	nation.Treasury -= upfront
	nation.ReformTargetID = new(targetDoctrineID)
	nation.ReformYearsLeft = doc.ReformYears
	nation.Stability = Clamp(nation.Stability-4.0, 0.0, 100.0)
	return true, fmt.Sprintf(
		"Initiated sweeping military reform toward %s (%d years, %.0f total coin). Old officers grumble (-4 stability).",
		doc.Name, doc.ReformYears, doc.ReformCostCoin,
	)
}

// OfficerCandidate represents an appointable deputy or general.
type OfficerCandidate struct {
	Name       string
	RoleTrait  string // personality for deputy, trait for general
	Competence int
}

var DeputyCandidatePool = []OfficerCandidate{
	{Name: "Diodoros", RoleTrait: "Cautious Steward", Competence: 8},
	{Name: "Praxiteles", RoleTrait: "Scholarly Patron", Competence: 7},
	{Name: "Kriton", RoleTrait: "Populist Reformer", Competence: 7},
	{Name: "Kleon", RoleTrait: "Warhawk", Competence: 7},
	{Name: "Megakles", RoleTrait: "Ambitious Oligarch", Competence: 6},
	{Name: "Sostratos", RoleTrait: "Cautious Steward", Competence: 6},
}

var GeneralCandidatePool = []OfficerCandidate{
	{Name: "Thrasyboulos", RoleTrait: "Tactician", Competence: 8},
	{Name: "Brasidas", RoleTrait: "Aggressive", Competence: 8},
	{Name: "Fabius Kalyros", RoleTrait: "Cautious", Competence: 8},
	{Name: "Demetrios", RoleTrait: "Siegecraft", Competence: 7},
	{Name: "Xanthippos", RoleTrait: "Inspirational", Competence: 7},
	{Name: "Gylippos", RoleTrait: "Tactician", Competence: 7},
}

func AppointNewDeputy(nation *Nation, idx int) (bool, string) {
	if idx < 0 || idx >= len(DeputyCandidatePool) {
		return false, "Invalid candidate."
	}
	cost := 30.0
	if nation.Treasury < cost {
		return false, fmt.Sprintf("Need %.0f %s for transition and patronage.", cost, nation.CurrencyName)
	}
	cand := DeputyCandidatePool[idx]
	nation.Treasury -= cost
	nation.Deputy = Deputy{
		Name:        cand.Name,
		Title:       nation.Deputy.Title,
		Competence:  cand.Competence,
		Personality: cand.RoleTrait,
		Loyalty:     75.0,
	}
	return true, fmt.Sprintf("Appointed %s %s (%s, Skill %d/10).", nation.Deputy.Title, cand.Name, cand.RoleTrait, cand.Competence)
}

func AppointNewGeneral(nation *Nation, idx int) (bool, string) {
	if idx < 0 || idx >= len(GeneralCandidatePool) {
		return false, "Invalid candidate."
	}
	cost := 35.0
	if nation.Treasury < cost {
		return false, fmt.Sprintf("Need %.0f %s to commission a new commander.", cost, nation.CurrencyName)
	}
	cand := GeneralCandidatePool[idx]
	nation.Treasury -= cost
	nation.General = General{
		Name:       cand.Name,
		Competence: cand.Competence,
		Trait:      cand.RoleTrait,
		Loyalty:    75.0,
	}
	return true, fmt.Sprintf("Commissioned General %s (%s, Skill %d/10).", cand.Name, cand.RoleTrait, cand.Competence)
}

// ---------------------------------------------------------------------------
// Diplomacy & Prisoner Exchange
// ---------------------------------------------------------------------------

// PeaceEvaluation summarizes peace willingness factors, required indemnity, and victor demands.
type PeaceEvaluation struct {
	Score             float64
	WhiteScore        float64
	MilitaryFactor    float64
	ExhaustionFactor  float64
	PrestigeFactor    float64
	RelationFactor    float64
	IndemnityBonus    float64
	RequiredIndemnity float64
	DemandIndemnity   float64
	DemandTribute     float64
	Reasons           []string
}

func EvaluatePeaceWillingness(world *WorldState, playerID, targetID string, indemnity float64) PeaceEvaluation {
	player := world.Nations[playerID]
	target := world.Nations[targetID]
	rel := world.Relations[playerID][targetID]

	militaryFactor := float64(player.StandingTroops-target.StandingTroops) / 350.0
	lowGrainBonus := 0.0
	if target.GrainStores < 25.0 {
		lowGrainBonus = 10.0
	}
	exhaustionFactor := float64(target.Greer.CollapseStage)*10.0 + (65.0-target.Stability)*0.7 + lowGrainBonus
	prestigeFactor := (player.Prestige - target.Prestige) * 0.25
	relationFactor := float64(rel) * 0.25
	indemnityBonus := indemnity * 0.22

	whiteScore := militaryFactor + exhaustionFactor + prestigeFactor + relationFactor
	totalScore := whiteScore + indemnityBonus

	var reasons []string
	if militaryFactor < -3.0 {
		reasons = append(reasons, fmt.Sprintf("stronger enemy army (%s vs %s)", FormatComma(target.StandingTroops), FormatComma(player.StandingTroops)))
	}
	if relationFactor < -4.0 {
		reasons = append(reasons, fmt.Sprintf("bitter wartime relations (%+d)", rel))
	}
	if exhaustionFactor < -2.0 {
		reasons = append(reasons, fmt.Sprintf("high enemy stability (%.0f) and low war exhaustion", target.Stability))
	}
	if prestigeFactor < -4.0 {
		reasons = append(reasons, "higher enemy prestige")
	}

	requiredIndemnity := 0.0
	if whiteScore < 0.0 {
		requiredIndemnity = math.Min(400.0, math.Round(math.Max(60.0, (-whiteScore+3.0)*5.0)))
	}

	demandIndemnity := 0.0
	demandTribute := 0.0
	if whiteScore >= 12.0 {
		demandIndemnity = math.Round(math.Min(target.Treasury*0.50, math.Max(45.0, whiteScore*2.2)))
		if whiteScore >= 30.0 {
			demandTribute = math.Round(math.Max(20.0, 15.0+float64(target.Provinces)*5.0))
		}
	}

	return PeaceEvaluation{
		Score:             RoundTo(totalScore, 1),
		WhiteScore:        RoundTo(whiteScore, 1),
		MilitaryFactor:    RoundTo(militaryFactor, 1),
		ExhaustionFactor:  RoundTo(exhaustionFactor, 1),
		PrestigeFactor:    RoundTo(prestigeFactor, 1),
		RelationFactor:    RoundTo(relationFactor, 1),
		IndemnityBonus:    RoundTo(indemnityBonus, 1),
		RequiredIndemnity: requiredIndemnity,
		DemandIndemnity:   demandIndemnity,
		DemandTribute:     demandTribute,
		Reasons:           reasons,
	}
}

// PrisonerExchangeModeMeta describes one prisoner exchange proposal mode.
type PrisonerExchangeModeMeta struct {
	ID   string
	Name string
	Desc string
}

var PrisonerExchangeOrder = []string{
	"equal_military",
	"equal_civilian",
	"all_military",
	"all_civilian",
	"all_both",
	"ransom_to_them",
}

var PrisonerExchangeModes = map[string]PrisonerExchangeModeMeta{
	"equal_military": {
		ID:   "equal_military",
		Name: "Equal-Number Military Exchange",
		Desc: "Swap an equal number of captured soldiers 1-for-1 (fair even during war).",
	},
	"equal_civilian": {
		ID:   "equal_civilian",
		Name: "Equal-Number Civilian Exchange",
		Desc: "Swap an equal number of raided civilian captives 1-for-1.",
	},
	"all_military": {
		ID:   "all_military",
		Name: "All-for-All Military Exchange",
		Desc: "Both sides return every captured soldier they hold.",
	},
	"all_civilian": {
		ID:   "all_civilian",
		Name: "All-for-All Civilian Exchange",
		Desc: "Both sides return every raided civilian captive they hold.",
	},
	"all_both": {
		ID:   "all_both",
		Name: "All-for-All Exchange (Military & Civilian)",
		Desc: "Both sides release all captured soldiers AND all raided civilians together.",
	},
	"ransom_to_them": {
		ID:   "ransom_to_them",
		Name: "Ransom Captives for Coin",
		Desc: "Sell back enemy soldiers and raided civilians you hold in exchange for silver/gold ransom.",
	},
}

// PrisonerExchangeEval summarizes whether an exchange is possible and accepted.
type PrisonerExchangeEval struct {
	Possible    bool
	Accepted    bool
	MilToPlayer int
	MilToTarget int
	CivToPlayer float64
	CivToTarget float64
	RansomCoin  float64
	Reason      string
}

func EvaluatePrisonerExchange(world *WorldState, playerID, targetID, mode string) PrisonerExchangeEval {
	target := world.Nations[targetID]
	pHoldsMil := world.GetMilitaryPrisoners(playerID, targetID)
	tHoldsMil := world.GetMilitaryPrisoners(targetID, playerID)
	pHoldsCiv := world.GetCivilianCaptives(playerID, targetID)
	tHoldsCiv := world.GetCivilianCaptives(targetID, playerID)

	if mode == "ransom_to_them" {
		if pHoldsMil == 0 && pHoldsCiv <= 0.01 {
			return PrisonerExchangeEval{
				Possible: false,
				Accepted: false,
				Reason:   "you hold no captives of theirs to ransom",
			}
		}
		fullValue := float64(pHoldsMil)*0.08 + pHoldsCiv*12.0
		affordable := target.Treasury * 0.70
		if affordable < 10.0 || fullValue < 1.0 {
			return PrisonerExchangeEval{
				Possible: false,
				Accepted: false,
				Reason:   "their treasury is too empty to pay a ransom",
			}
		}
		frac := math.Min(1.0, affordable/fullValue)
		milRel := int(math.Round(float64(pHoldsMil) * frac))
		if pHoldsMil > 0 && milRel == 0 {
			milRel = min(pHoldsMil, max(1, int(affordable/0.08)))
		}
		civRel := RoundTo(pHoldsCiv*frac, 2)
		ransomCoin := RoundTo(math.Min(fullValue, affordable), 1)
		if ransomCoin < 1.0 {
			return PrisonerExchangeEval{
				Possible: false,
				Accepted: false,
				Reason:   "captive ransom value is negligible",
			}
		}
		// Target readily ransoms captives at peace, or during war if low on troops or many captives held
		rel := world.Relations[playerID][targetID]
		accepted := !world.AtWar(playerID, targetID) || target.StandingTroops < 5000 || pHoldsMil >= 500 || rel >= -70
		reason := "willing to pay coin to bring their people home"
		if !accepted {
			reason = "refuses to enrich an active wartime foe right now"
		}
		return PrisonerExchangeEval{
			Possible:    true,
			Accepted:    accepted,
			MilToTarget: milRel,
			CivToTarget: civRel,
			RansomCoin:  ransomCoin,
			Reason:      reason,
		}
	}

	var milToPlayer, milToTarget int
	var civToPlayer, civToTarget float64

	switch mode {
	case "equal_military":
		swap := min(pHoldsMil, tHoldsMil)
		milToPlayer = swap
		milToTarget = swap
	case "equal_civilian":
		swapC := RoundTo(math.Min(pHoldsCiv, tHoldsCiv), 2)
		civToPlayer = swapC
		civToTarget = swapC
	case "all_military":
		milToPlayer = tHoldsMil
		milToTarget = pHoldsMil
	case "all_civilian":
		civToPlayer = RoundTo(tHoldsCiv, 2)
		civToTarget = RoundTo(pHoldsCiv, 2)
	case "all_both":
		milToPlayer = tHoldsMil
		milToTarget = pHoldsMil
		civToPlayer = RoundTo(tHoldsCiv, 2)
		civToTarget = RoundTo(pHoldsCiv, 2)
	}

	if (milToPlayer+milToTarget) == 0 && (civToPlayer+civToTarget) <= 0.01 {
		return PrisonerExchangeEval{
			Possible: false,
			Accepted: false,
			Reason:   "no eligible prisoners held for this exchange type",
		}
	}

	rel := world.Relations[playerID][targetID]
	targetGain := float64(milToTarget)/500.0 + civToTarget
	targetGive := float64(milToPlayer)/500.0 + civToPlayer

	var accepted bool
	var reason string
	if mode == "equal_military" || mode == "equal_civilian" {
		accepted = true
		reason = "equal 1-for-1 exchange"
	} else if targetGive <= 0.001 || targetGain >= targetGive*0.85 {
		accepted = true
		reason = "favorable or balanced exchange"
	} else {
		gap := targetGive - targetGain
		score := float64(rel)*0.45 + float64(target.Friendliness-5)*3.0 - gap*18.0
		if target.StandingTroops < 3000 && milToTarget > 0 {
			score += 12.0
		}
		if target.Greer.CollapseStage >= 2 {
			score += 10.0
		}
		if world.AtWar(playerID, targetID) {
			score -= 12.0
		}
		accepted = score >= 0.0
		if accepted {
			reason = "diplomatic goodwill bridged the gap"
		} else {
			reason = "they hold far more of your captives than you hold of theirs"
		}
	}

	return PrisonerExchangeEval{
		Possible:    true,
		Accepted:    accepted,
		MilToPlayer: milToPlayer,
		MilToTarget: milToTarget,
		CivToPlayer: civToPlayer,
		CivToTarget: civToTarget,
		Reason:      reason,
	}
}

func PrisonerExchangeAction(world *WorldState, targetID, mode string, rng *RNG) (bool, string) {
	_ = rng
	player := world.Nations[world.PlayerID]
	target := world.Nations[targetID]
	if target == nil || !target.Alive {
		if target != nil {
			return false, fmt.Sprintf("%s is no longer active.", target.ShortName)
		}
		return false, "Target not found."
	}
	meta, ok := PrisonerExchangeModes[mode]
	if !ok {
		return false, "Unknown prisoner exchange mode."
	}

	exchKey := "exchange:" + targetID
	if slices.Contains(world.TurnActionsUsed, exchKey) {
		return false, fmt.Sprintf("You have already negotiated a prisoner exchange with %s this year.", target.ShortName)
	}

	info := EvaluatePrisonerExchange(world, player.ID, targetID, mode)
	if !info.Possible {
		return false, fmt.Sprintf("Cannot propose %s: %s.", meta.Name, info.Reason)
	}
	if !info.Accepted {
		return false, fmt.Sprintf(
			"%s declined the %s (%s). Consider an equal-number exchange or offering both military and civilian captives together.",
			target.ShortName, meta.Name, info.Reason,
		)
	}

	world.TurnActionsUsed = append(world.TurnActionsUsed, exchKey)

	if mode == "ransom_to_them" {
		paid := math.Min(target.Treasury, info.RansomCoin)
		target.Treasury -= paid
		player.Treasury += paid
		relMil := 0
		if info.MilToTarget > 0 {
			relMil = world.ReleaseMilitaryPrisoners(player.ID, targetID, info.MilToTarget)
		}
		relCiv := 0.0
		if info.CivToTarget > 0 {
			relCiv = world.ReleaseCivilianCaptives(player.ID, targetID, info.CivToTarget)
		}
		world.AdjustRelation(player.ID, targetID, 5)
		var relParts []string
		if relMil > 0 {
			relParts = append(relParts, fmt.Sprintf("%s soldiers", FormatComma(relMil)))
		}
		if relCiv > 0 {
			relParts = append(relParts, fmt.Sprintf("%.1fk civilians", relCiv))
		}
		summary := fmt.Sprintf(
			"CAPTIVES RANSOMED! %s paid %.0f %s to recover %s (relations +5).",
			target.ShortName, paid, player.CurrencyName, strings.Join(relParts, " and "),
		)
		world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, summary))
		return true, summary
	}

	allMil := mode == "all_military" || mode == "all_both"
	allCiv := mode == "all_civilian" || mode == "all_both"

	gotMil := 0
	if info.MilToPlayer > 0 {
		cnt := info.MilToPlayer
		if allMil {
			cnt = -1
		}
		gotMil = world.ReleaseMilitaryPrisoners(targetID, player.ID, cnt)
	}
	gaveMil := 0
	if info.MilToTarget > 0 {
		cnt := info.MilToTarget
		if allMil {
			cnt = -1
		}
		gaveMil = world.ReleaseMilitaryPrisoners(player.ID, targetID, cnt)
	}
	gotCiv := 0.0
	if info.CivToPlayer > 0 {
		amt := info.CivToPlayer
		if allCiv {
			amt = -1
		}
		gotCiv = world.ReleaseCivilianCaptives(targetID, player.ID, amt)
	}
	gaveCiv := 0.0
	if info.CivToTarget > 0 {
		amt := info.CivToTarget
		if allCiv {
			amt = -1
		}
		gaveCiv = world.ReleaseCivilianCaptives(player.ID, targetID, amt)
	}

	world.AdjustRelation(player.ID, targetID, 4)

	var gotParts, gaveParts []string
	if gotMil > 0 {
		gotParts = append(gotParts, fmt.Sprintf("%s soldiers", FormatComma(gotMil)))
	}
	if gotCiv > 0.0 {
		gotParts = append(gotParts, fmt.Sprintf("%.1fk civilians", gotCiv))
	}
	if gaveMil > 0 {
		gaveParts = append(gaveParts, fmt.Sprintf("%s soldiers", FormatComma(gaveMil)))
	}
	if gaveCiv > 0.0 {
		gaveParts = append(gaveParts, fmt.Sprintf("%.1fk civilians", gaveCiv))
	}

	gotStr := "none"
	if len(gotParts) > 0 {
		gotStr = strings.Join(gotParts, " and ")
	}
	gaveStr := "none"
	if len(gaveParts) > 0 {
		gaveStr = strings.Join(gaveParts, " and ")
	}
	summary := fmt.Sprintf(
		"PRISONER EXCHANGE COMPLETE with %s! %s recovered %s; %s recovered %s (relations +4).",
		target.ShortName, player.ShortName, gotStr, target.ShortName, gaveStr,
	)
	world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, summary))
	return true, summary
}

func concludePeace(world *WorldState, player, target *Nation) string {
	world.RemoveWar(player.ID, target.ID)
	world.SetTruce(player.ID, target.ID, 4)
	world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool {
		return MakePair(c.AttackerID, c.DefenderID) == MakePair(player.ID, target.ID)
	})
	if player.RulerLocation != "capital" {
		stillActive := false
		for _, c := range world.Campaigns {
			if c.ID == player.RulerLocation {
				stillActive = true
				break
			}
		}
		if !stillActive {
			player.RulerLocation = "capital"
		}
	}
	world.AdjustRelation(player.ID, target.ID, 15)

	returned := world.ReturnAllPrisonersBetween(player.ID, target.ID)
	var pParts, tParts []string
	if returned.MilToA > 0 {
		pParts = append(pParts, fmt.Sprintf("%s soldiers", FormatComma(returned.MilToA)))
	}
	if returned.CivToA > 0.0 {
		pParts = append(pParts, fmt.Sprintf("%.1fk civilians", returned.CivToA))
	}
	if returned.MilToB > 0 {
		tParts = append(tParts, fmt.Sprintf("%s soldiers", FormatComma(returned.MilToB)))
	}
	if returned.CivToB > 0.0 {
		tParts = append(tParts, fmt.Sprintf("%.1fk civilians", returned.CivToB))
	}
	if len(pParts) == 0 && len(tParts) == 0 {
		return ""
	}
	pStr := "none"
	if len(pParts) > 0 {
		pStr = strings.Join(pParts, " & ")
	}
	tStr := "none"
	if len(tParts) > 0 {
		tStr = strings.Join(tParts, " & ")
	}
	return fmt.Sprintf(" All prisoners returned on both sides (%s recovered %s; %s recovered %s).",
		player.ShortName, pStr, target.ShortName, tStr)
}

func DiplomacyAction(world *WorldState, targetID, action string, rng *RNG) (bool, string) {
	player := world.Nations[world.PlayerID]
	target := world.Nations[targetID]
	if target == nil || !target.Alive {
		if target != nil {
			return false, fmt.Sprintf("%s is no longer active.", target.ShortName)
		}
		return false, "Target not found."
	}

	rel := world.Relations[player.ID][targetID]

	switch action {
	case "gift":
		giftKey := "gift:" + targetID
		if slices.Contains(world.TurnActionsUsed, giftKey) {
			return false, fmt.Sprintf("You have already sent diplomatic envoys with gifts to %s this year.", target.ShortName)
		}
		cost := 40.0
		if player.Treasury < cost {
			return false, fmt.Sprintf("Need %.0f %s for diplomatic gifts.", cost, player.CurrencyName)
		}
		player.Treasury -= cost
		target.Treasury += cost * 0.8
		world.TurnActionsUsed = append(world.TurnActionsUsed, giftKey)
		if world.AtWar(player.ID, targetID) {
			gain := 4 + (target.Friendliness / 4)
			newRel := world.AdjustRelation(player.ID, targetID, gain)
			return true, fmt.Sprintf(
				"Wartime appeasement gifts delivered to %s (relations +%d, now %+d). While war rages, gifts only slowly thaw hostility—peace also depends on army balance, enemy exhaustion, or a War Indemnity.",
				target.Capital, gain, newRel,
			)
		}
		gain := 14 + (target.Friendliness / 2)
		newRel := world.AdjustRelation(player.ID, targetID, gain)
		return true, fmt.Sprintf("Envoys delivered lavish gifts to %s (relations +%d, now %+d).", target.Capital, gain, newRel)

	case "trade":
		if world.AtWar(player.ID, targetID) {
			return false, "Cannot sign a trade pact while at war."
		}
		if world.HasTradePact(player.ID, targetID) {
			return false, "A trade pact is already active."
		}
		threshold := 12 - target.Friendliness
		if target.ID == "kratos" {
			threshold += 10
		}
		if rel >= threshold || rng.Float64() < float64(rel-threshold+25)/50.0 {
			world.TradePacts = append(world.TradePacts, MakePair(player.ID, targetID))
			world.AdjustRelation(player.ID, targetID, 10)
			return true, fmt.Sprintf("%s agreed to a Trade Pact! Merchants now ply routes between your realms (bringing coin & grain).", target.Name)
		}
		return false, fmt.Sprintf("%s declined our trade overture (relations: %+d; try sending gifts first).", target.ShortName, rel)

	case "alliance":
		if world.AtWar(player.ID, targetID) {
			return false, "Cannot ally while at war."
		}
		if world.IsAllied(player.ID, targetID) {
			return false, "Already allied."
		}
		if rel >= 35 {
			world.Alliances = append(world.Alliances, MakePair(player.ID, targetID))
			world.AdjustRelation(player.ID, targetID, 12)
			return true, fmt.Sprintf("DEFENSIVE ALLIANCE FORGED with %s! They will deter rivals and join your defense if attacked.", target.Name)
		}
		return false, fmt.Sprintf("%s does not trust us enough for an alliance (need relations >= 35, current %+d).", target.ShortName, rel)

	case "declare_war":
		if world.AtWar(player.ID, targetID) {
			return false, "Already at war!"
		}
		if truceLeft := world.TruceYears(player.ID, targetID); truceLeft > 0 {
			return false, fmt.Sprintf("Cannot declare war on %s: a Peace Truce holds for %d more year(s).", target.ShortName, truceLeft)
		}
		world.RemoveTradePact(player.ID, targetID)
		if world.IsAllied(player.ID, targetID) {
			world.RemoveAlliance(player.ID, targetID)
			player.Prestige = Clamp(player.Prestige-10.0, 0.0, 100.0)
		}
		for _, tid := range []string{player.ID, targetID} {
			if info, ok := world.Tributes[tid]; ok && (info.Overlord == player.ID || info.Overlord == targetID) {
				delete(world.Tributes, tid)
			}
		}
		world.Wars = append(world.Wars, MakePair(player.ID, targetID))
		newRel := world.SetRelation(player.ID, targetID, min(-40, rel-60))
		world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s declared war on %s.", world.Year, player.Name, target.Name))
		allyMsgs := CallDefensiveAllies(world, player.ID, targetID)
		for _, am := range allyMsgs {
			world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, am))
		}
		allySuffix := ""
		if len(allyMsgs) > 0 {
			allySuffix = " " + strings.Join(allyMsgs, " ")
		}
		return true, fmt.Sprintf("War declared upon %s (relations plunged to %+d)! You may now launch campaigns from the Military menu.%s",
			target.Name, newRel, allySuffix)

	case "peace":
		if !world.AtWar(player.ID, targetID) {
			return false, "You are not at war with them."
		}
		info := EvaluatePeaceWillingness(world, player.ID, targetID, 0.0)
		score := info.Score
		accepted := score >= 0.0 || (score >= -8.0 && rng.Float64() < (score+10.0)/25.0)
		if accepted {
			prisonerNote := concludePeace(world, player, target)
			world.Chronicle = append(world.Chronicle, fmt.Sprintf(
				"Year %d: Peace concluded between %s and %s (4-yr truce).%s",
				world.Year, player.ShortName, target.ShortName, prisonerNote,
			))
			return true, fmt.Sprintf("PEACE TREATY signed with %s (4-year truce)! Armies stand down.%s", target.Name, prisonerNote)
		}
		reasonStr := "they believe they can still win more"
		if len(info.Reasons) > 0 {
			reasonStr = strings.Join(info.Reasons, "; ")
		}
		indemnityHint := ""
		if info.RequiredIndemnity > 0 {
			indemnityHint = fmt.Sprintf(" Offering a War Indemnity of %.0f %s would secure peace.", info.RequiredIndemnity, player.CurrencyName)
		}
		return false, fmt.Sprintf("%s rejected white peace (peace score %+.1f, need >= 0): %s.%s",
			target.ShortName, score, reasonStr, indemnityHint)

	case "peace_indemnity":
		if !world.AtWar(player.ID, targetID) {
			return false, "You are not at war with them."
		}
		info := EvaluatePeaceWillingness(world, player.ID, targetID, 0.0)
		cost := math.Max(60.0, info.RequiredIndemnity)
		if player.Treasury < cost {
			return false, fmt.Sprintf("%s demands %.0f %s in war indemnity to lay down arms (you have %.0f).",
				target.ShortName, cost, player.CurrencyName, player.Treasury)
		}
		player.Treasury -= cost
		target.Treasury += cost
		prisonerNote := concludePeace(world, player, target)
		world.Chronicle = append(world.Chronicle, fmt.Sprintf(
			"Year %d: %s paid %.0f %s war indemnity for peace with %s (4-yr truce).%s",
			world.Year, player.ShortName, cost, player.CurrencyName, target.ShortName, prisonerNote,
		))
		return true, fmt.Sprintf("PEACE BOUGHT WITH INDEMNITY! Paid %.0f %s to %s (4-year truce); armies stand down.%s",
			cost, player.CurrencyName, target.Name, prisonerNote)

	case "peace_demand":
		if !world.AtWar(player.ID, targetID) {
			return false, "You are not at war with them."
		}
		info := EvaluatePeaceWillingness(world, player.ID, targetID, 0.0)
		if info.WhiteScore < 12.0 {
			return false, fmt.Sprintf("%s is not beaten enough to accept victor's terms (peace score %+.1f, need >= +12.0).", target.ShortName, info.WhiteScore)
		}
		accepted := info.WhiteScore >= 18.0 || rng.Float64() < (info.WhiteScore-8.0)/14.0
		if !accepted {
			return false, fmt.Sprintf("%s defied your peace demands (peace score %+.1f); press another campaign or settle for white peace.", target.ShortName, info.WhiteScore)
		}
		paid := math.Min(target.Treasury, info.DemandIndemnity)
		target.Treasury -= paid
		player.Treasury += paid
		player.Prestige = Clamp(player.Prestige+6.0, 0.0, 100.0)
		var termParts []string
		if paid > 0 {
			termParts = append(termParts, fmt.Sprintf("%.0f %s war indemnity", paid, player.CurrencyName))
		}
		if info.DemandTribute > 0 {
			world.Tributes[target.ID] = Tribute{Overlord: player.ID, Amount: info.DemandTribute}
			termParts = append(termParts, fmt.Sprintf("%.0f/yr tribute", info.DemandTribute))
		}
		termStr := "submission"
		if len(termParts) > 0 {
			termStr = strings.Join(termParts, " and ")
		}
		prisonerNote := concludePeace(world, player, target)
		world.Chronicle = append(world.Chronicle, fmt.Sprintf(
			"Year %d: %s forced peace terms upon %s (%s; 4-yr truce).%s",
			world.Year, player.ShortName, target.ShortName, termStr, prisonerNote,
		))
		return true, fmt.Sprintf("VICTOR'S PEACE IMPOSED! %s yielded %s (4-year truce); armies stand down.%s",
			target.Name, termStr, prisonerNote)

	default:
		return false, "Unknown diplomatic action."
	}
}

// ---------------------------------------------------------------------------
// Full Annual Turn Simulation
// ---------------------------------------------------------------------------

func containsAny(s string, keywords ...string) bool {
	for _, k := range keywords {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

// SimulateYear advances the entire world by 1 year.
func SimulateYear(world *WorldState, opts SimulateOptions) YearSummary {
	rng := NewRNG(world.RNGSeed + int64(world.Year)*7919)
	summary := YearSummary{Year: world.Year}
	player := world.Nations[world.PlayerID]
	wasReturningAtStart := player.RulerLocation == "returning"

	// 1. Deputy turn if ruler is away
	if player.RulerLocation != "capital" && !opts.DeputyAlreadyRan {
		summary.DeputyReport = RunDeputyCapitalTurn(player, world, rng)
	}

	// 2. Climate cycle
	if climateMsg := AdvanceClimate(world, rng); climateMsg != "" {
		summary.ClimateAnnouncement = climateMsg
		world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, climateMsg))
	}

	// 3. AI policies & diplomacy/campaigns
	for nid, nation := range world.AliveNations() {
		if nid != world.PlayerID {
			summary.WorldNews = append(summary.WorldNews, RunAIDomesticPolicy(nation, world, rng)...)
		}
	}
	diploNotes := RunAIDiplomacyAndCampaigns(world, rng, opts.TransitPrompt)
	for _, note := range diploNotes {
		mentionsPlayer := strings.Contains(note, player.Name) || strings.Contains(note, player.ShortName)
		if mentionsPlayer && containsAny(note,
			"WAR DECLARED", "SURPRISE ATTACK", "ALLIANCE HONORED", "ALLIANCE BROKEN", "ALLIANCE UNDERMINED",
			"PASSAGE GRANTED", "PASSAGE DENIED", "PASSAGE BLOCKED", "PASSAGE FORCED", "dispatched",
		) {
			summary.PlayerNotes = append(summary.PlayerNotes, note)
			if containsAny(note,
				"WAR DECLARED", "SURPRISE ATTACK", "ALLIANCE HONORED", "ALLIANCE BROKEN", "ALLIANCE UNDERMINED", "PASSAGE FORCED",
			) {
				world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, note))
			}
		} else {
			summary.WorldNews = append(summary.WorldNews, note)
		}
	}

	// 4. Resolve Battles for all active campaigns
	battlePairs := BuildBattleEvents(world)
	rulerBusyThisSeason := player.RulerLocation != "capital"
	for _, pair := range battlePairs {
		camp := pair.Campaign
		ev := pair.Event
		if !slices.Contains(world.Campaigns, camp) || !world.AtWar(camp.AttackerID, camp.DefenderID) {
			continue
		}
		if opts.BattleAnnounce != nil && ev.IsPlayerInvolved && (ev.PlayerSide == "defender" || ev.IsSurpriseAttack) {
			opts.BattleAnnounce(ev, camp)
		}

		playerVisits := false
		canVisit := ev.IsPlayerInvolved &&
			!ev.PlayerAlreadyPresent &&
			ev.Complicated &&
			player.RulerLocation == "capital" &&
			!rulerBusyThisSeason &&
			opts.VisitPrompt != nil
		if canVisit {
			playerVisits = opts.VisitPrompt(ev, camp)
		}
		if ev.IsPlayerInvolved && (ev.PlayerAlreadyPresent || playerVisits) {
			rulerBusyThisSeason = true
		}

		var tc TacticChooserFn
		var pbb PreBattleBriefFn
		if ev.IsPlayerInvolved {
			tc = opts.TacticChooser
			pbb = opts.PreBattleBrief
		}
		result := ResolveBattle(world, ev, rng, playerVisits, tc, pbb)
		summary.BattleResults = append(summary.BattleResults, result)

		outcomeNotes := ApplyBattleAndCampaignOutcome(world, camp, result, rng)
		if ev.IsPlayerInvolved {
			summary.BattleNotes = append(summary.BattleNotes, outcomeNotes...)
			world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, result.Summary))
		} else {
			summary.WorldNews = append(summary.WorldNews, result.Summary)
		}

		if playerVisits && ev.PlayerSide == "attacker" && camp.DistanceYears >= 2 {
			if slices.Contains(world.Campaigns, camp) && opts.PostVisitStay != nil && opts.PostVisitStay(camp) {
				camp.RulerPresent = true
				player.RulerLocation = camp.ID
				summary.PlayerNotes = append(summary.PlayerNotes, fmt.Sprintf(
					"You chose to remain in the field camp with campaign %s; %s %s will govern %s next spring.",
					camp.ID, player.Deputy.Title, player.Deputy.Name, player.Capital,
				))
			} else {
				player.RulerLocation = "returning"
				summary.PlayerNotes = append(summary.PlayerNotes, fmt.Sprintf(
					"Having ridden out to the distant front in %s, you will still be on the return road when next year's council convenes!",
					world.Nations[camp.DefenderID].ShortName,
				))
			}
		}
	}

	if wasReturningAtStart && player.RulerLocation == "returning" {
		player.RulerLocation = "capital"
		summary.PlayerNotes = append(summary.PlayerNotes, fmt.Sprintf(
			"You completed the journey home and re-entered %s in time for next spring's council.",
			player.Capital,
		))
	}

	// 5. Economy, Greer collapse, weather, and random events for all nations
	for nid, nation := range world.AliveNations() {
		wName, wMult, wNote := RollRegionalWeather(nation, world, rng)
		econNotes := RunAnnualEconomy(nation, world, rng, wMult, wName)
		evtNotes := RollRandomEvents(nation, world, rng)

		var allNotes []string
		if wNote != "" {
			allNotes = append(allNotes, wNote)
		}
		allNotes = append(allNotes, econNotes...)
		allNotes = append(allNotes, evtNotes...)

		if nid == world.PlayerID {
			summary.PlayerNotes = append(summary.PlayerNotes, allNotes...)
			for _, nLine := range allNotes {
				if containsAny(nLine, "SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "BREAKTHROUGH", "REFORM COMPLETE") {
					world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, nLine))
				}
			}
		} else {
			for _, nLine := range allNotes {
				if containsAny(nLine, "SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "EARTHQUAKE") {
					summary.WorldNews = append(summary.WorldNews, fmt.Sprintf("[%s] %s", nation.ShortName, nLine))
				}
			}
		}

		if nation.TotalPopulation() < 12.0 || nation.Provinces <= 0 {
			nation.Alive = false
			if inner, ok := world.MilitaryPrisoners[nid]; ok {
				origIDs := make([]string, 0, len(inner))
				for oid := range inner {
					origIDs = append(origIDs, oid)
				}
				slices.Sort(origIDs)
				for _, oid := range origIDs {
					world.ReleaseMilitaryPrisoners(nid, oid, -1)
				}
			}
			if inner, ok := world.CivilianCaptives[nid]; ok {
				origIDs := make([]string, 0, len(inner))
				for oid := range inner {
					origIDs = append(origIDs, oid)
				}
				slices.Sort(origIDs)
				for _, oid := range origIDs {
					world.ReleaseCivilianCaptives(nid, oid, -1)
				}
			}
			world.CleanupCollapsedNation(nid)
			msg := fmt.Sprintf("%s has fractured into scattered villages and vanished as a great power!", nation.Name)
			world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, msg))
			if nid == world.PlayerID {
				world.GameOver = true
				summary.PlayerNotes = append(summary.PlayerNotes, msg)
			} else {
				summary.WorldNews = append(summary.WorldNews, msg)
			}
		}
	}

	// 6. Reconcile remaining campaign forces after economy/events, tick truces & alliance strain, clear turn actions
	world.ReconcileCampaignForces()
	for tkey := range world.Truces {
		world.Truces[tkey]--
		if world.Truces[tkey] <= 0 {
			delete(world.Truces, tkey)
		}
	}
	for akey := range world.UnderminedAlliances {
		world.UnderminedAlliances[akey]--
		if world.UnderminedAlliances[akey] <= 0 {
			delete(world.UnderminedAlliances, akey)
		}
	}
	world.TurnActionsUsed = world.TurnActionsUsed[:0]

	world.Year++
	if !world.EndlessMode && world.Year > world.MaxYears {
		world.GameOver = true
	}
	return summary
}

// ---------------------------------------------------------------------------
// Save / Load JSON using Go 1.27's encoding/json/v2 & encoding/json/jsontext
// ---------------------------------------------------------------------------

// SaveWorld serializes WorldState to deterministic, indented JSON using Go 1.27's encoding/json/v2.
func SaveWorld(world *WorldState, path string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	err = json.MarshalWrite(f, world, json.Deterministic(true), jsontext.WithIndent("  "))
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	return path, nil
}

// LoadWorld deserializes a WorldState JSON file (including legacy Python saves) using encoding/json/v2.
func LoadWorld(path string) (*WorldState, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var world WorldState
	if err := json.UnmarshalRead(f, &world); err != nil {
		return nil, err
	}
	if world.PlayerID == "" || len(world.Nations) == 0 {
		return nil, fmt.Errorf("invalid save file: missing player_id or nations")
	}
	if _, ok := world.Nations[world.PlayerID]; !ok {
		return nil, fmt.Errorf("invalid save file: unknown player_id %q", world.PlayerID)
	}
	world.Normalize()
	return &world, nil
}
