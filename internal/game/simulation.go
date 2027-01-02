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

// MilitiaPromptFn asks the player how many emergency home-defense militia to raise (0 = decline)
// when an invading army threatens a border province or the capital.
type MilitiaPromptFn func(ev BattleEvent, camp *Campaign, cap MilitiaCapability) int

// SimulateOptions configures interactive callbacks for SimulateYear.
type SimulateOptions struct {
	VisitPrompt      func(ev BattleEvent, camp *Campaign) bool
	TacticChooser    TacticChooserFn
	PostVisitStay    func(camp *Campaign) bool
	DeputyAlreadyRan bool
	BattleAnnounce   func(ev BattleEvent, camp *Campaign)
	// BattleStart is called once for every battle the player has a side in, before anything
	// else is said or asked about it.
	BattleStart func(ev BattleEvent)
	// BattleEnd is called when a battle the player has a side in is over.
	BattleEnd      func(result BattleResult)
	PreBattleBrief PreBattleBriefFn
	TransitPrompt  TransitPromptFn
	MilitiaPrompt  MilitiaPromptFn
	// EnvoyPrompt puts a foreign realm's proposal (peace, trade, alliance, ransom) to the player.
	EnvoyPrompt EnvoyPromptFn
}

// ---------------------------------------------------------------------------
// Player Capital Actions
// ---------------------------------------------------------------------------

func RecruitTroops(nation *Nation, amount int) (bool, string) {
	doc := Doctrines[nation.DoctrineID]
	maxPool := nation.MaxLevyPool(doc)
	if amount <= 0 {
		return false, "The number of recruits must be greater than zero."
	}
	if amount > maxPool-nation.StandingTroops {
		return false, fmt.Sprintf("Cannot exceed our levy and mercenary ceiling of %s soldiers.", FormatComma(maxPool))
	}
	term := nation.ServiceTerm
	if term != "short_term" && term != "career" {
		term = DefaultServiceTerm(nation.DoctrineID)
		nation.ServiceTerm = term
	}
	costCoin, costGrain := nation.QuoteRecruitCost(amount, term)
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s (have %.0f).", costCoin, nation.CurrencyName, nation.Treasury)
	}
	if nation.GrainStores < costGrain {
		return false, fmt.Sprintf("Need %.1fk grain to equip and ration recruits.", costGrain)
	}
	okPop, popMsg := nation.DrawCiviliansForTroops(amount)
	if !okPop {
		return false, popMsg
	}
	nation.Treasury -= costCoin
	nation.GrainStores -= costGrain
	nation.StandingTroops += amount
	nation.AddTroopsToCohorts(amount, term, 0)
	if term == "short_term" {
		nation.ShortTermRaisedThisYear += amount
	}
	nation.ArmyTraining = Clamp(nation.ArmyTraining-(float64(amount)/float64(max(1, nation.StandingTroops)))*8.0, 25.0, 100.0)
	termLbl := "4-year short-term"
	if term == "career" {
		termLbl = "25-year career"
	}
	return true, fmt.Sprintf("Levied %s %s soldiers from the free citizenry (-%.1fk civilians) at a cost of %.0f %s and %.1fk grain.",
		FormatComma(amount), termLbl, float64(amount)/1000.0, costCoin, nation.CurrencyName, costGrain)
}

func DisbandTroops(nation *Nation, world *WorldState, amount int) (bool, string) {
	deployed := 0
	for _, c := range world.Campaigns {
		if c.AttackerID == nation.ID {
			deployed += c.TroopsCommitted
		}
	}
	deployed += world.TroopsOnRoadHome(nation.ID)
	if amount <= 0 || nation.StandingTroops-amount < deployed {
		return false, fmt.Sprintf("Must retain at least %s soldiers to cover forces now on campaign.", FormatComma(deployed))
	}
	nation.ReconcileTroopCohorts()
	nation.RemoveTroopsForDisband(amount)
	nation.StandingTroops -= amount
	nation.ReturnSoldiersToCivilians(amount)
	return true, fmt.Sprintf("Disbanded %s soldiers to their homes (+%.1fk farmers and townsfolk), easing yearly upkeep.",
		FormatComma(amount), float64(amount)/1000.0)
}

func SetServiceTerm(nation *Nation, world *WorldState, term string) (bool, string) {
	if term != "short_term" && term != "career" {
		return false, "Invalid service term (must be 'short_term' or 'career')."
	}
	if nation.ServiceTerm == term {
		return false, "Your realm already recruits under that service term."
	}
	if world != nil && slices.Contains(world.TurnActionsUsed, "service_term") {
		return false, "You have already changed your military service edict this year."
	}
	nation.ServiceTerm = term
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "service_term")
	}
	if term == "career" {
		return true, "Enacted 25-year Career Service: recruits cost more to equip and maintain year-round, yet harden into seasoned veterans."
	}
	return true, "Enacted 4-year Short-Term Service: citizen levies muster cheaply in modest numbers and return to their farms after four years."
}

// RaiseMilitia mobilizes an emergency 1-year home-defense militia from free civilians when defending
// against a border conquest ("conquer_border") or capital siege ("besiege_capital").
func RaiseMilitia(nation *Nation, world *WorldState, objective string, amount int) (bool, string) {
	_ = world
	if !isMilitiaEligibleObjective(objective) {
		return false, "Home militia can only be raised to defend against a province conquest or capital attack."
	}
	if nation.MilitiaRaisedThisYear {
		return false, "Home militia has already been called out this year (surviving militiamen stand down at year's end)."
	}
	cap := nation.EstimateMilitiaCapability(objective)
	if cap.MaxTroops < 200 {
		return false, "Insufficient free local population to raise a viable home-defense militia."
	}
	if amount <= 0 || amount > cap.MaxTroops {
		return false, fmt.Sprintf("Can raise between 200 and %s militia (%s).", FormatComma(cap.MaxTroops), cap.Summary)
	}
	if amount < 200 {
		return false, "Minimum militia call-up is 200 citizens."
	}
	okPop, popMsg := nation.DrawCiviliansForTroops(amount)
	if !okPop {
		return false, popMsg
	}
	rationGrain := math.Min(nation.GrainStores, RoundTo((float64(amount)/1000.0)*1.2, 1))
	nation.GrainStores = math.Max(0.0, nation.GrainStores-rationGrain)
	nation.MilitiaTroops = amount
	nation.MilitiaInitialThisYear = amount
	nation.MilitiaRaisedThisYear = true
	return true, fmt.Sprintf(
		"MILITIA CALLED OUT! %s raised %s home-defense militia (-%.1fk civilians, Train %.0f, Eff %.0f%%; active for this year only).",
		nation.ShortName, FormatComma(amount), float64(amount)/1000.0, cap.Training, cap.Effectiveness*100,
	)
}

// StandDownMilitia returns surviving emergency militia back to civilian life at year's end.
func StandDownMilitia(nation *Nation) (int, string) {
	returned := nation.MilitiaTroops
	wasRaised := nation.MilitiaRaisedThisYear || nation.MilitiaInitialThisYear > 0
	if returned > 0 {
		nation.ReturnSoldiersToCivilians(returned)
	}
	nation.MilitiaTroops = 0
	nation.MilitiaInitialThisYear = 0
	nation.MilitiaRaisedThisYear = false
	if returned > 0 {
		return returned, fmt.Sprintf(
			"Home militia stood down at year's end: %s surviving citizens returned to their farms and workshops.",
			FormatComma(returned),
		)
	}
	if wasRaised {
		return 0, "The emergency militia called out this year perished to the last man in defense of the homeland."
	}
	return 0, ""
}

// ShouldAIRaiseMilitia decides how many emergency militia an AI defender calls up against a major invasion.
func ShouldAIRaiseMilitia(world *WorldState, dfn *Nation, camp *Campaign, ev BattleEvent) int {
	_ = world
	if dfn == nil || !dfn.Alive || dfn.MilitiaRaisedThisYear || !isMilitiaEligibleObjective(camp.Objective) {
		return 0
	}
	cap := dfn.EstimateMilitiaCapability(camp.Objective)
	if cap.MaxTroops < 400 {
		return 0
	}
	// Raise militia if defending the capital against a serious force or outnumbered on a border conquest
	threatenedCapital := camp.Objective == "besiege_capital" && float64(ev.AttackerTroops) >= float64(max(1, ev.DefenderTroops))*0.70
	outnumberedBorder := camp.Objective == "conquer_border" && float64(ev.AttackerTroops) >= float64(max(1, ev.DefenderTroops))*0.95
	if !threatenedCapital && !outnumberedBorder {
		return 0
	}
	// Size the call-up to the gap (scaled up for frontier/capital defense, modest for weak militias)
	gap := max(600, int(float64(ev.AttackerTroops)*1.35)-ev.DefenderTroops)
	if camp.Objective == "besiege_capital" {
		gap = max(gap, int(float64(cap.MaxTroops)*0.85))
	}
	want := min(cap.MaxTroops, max(400, gap))
	// Non-frontier realms with poor militia effectiveness hold back a bit on routine border fights
	if dfn.DoctrineID != "frontier" && camp.Objective == "conquer_border" && ev.DefenderTroops >= 1500 {
		want = min(want, int(float64(cap.MaxTroops)*0.75))
	}
	if want < 400 {
		return 0
	}
	return want
}

func EnslavePrisonersAction(world *WorldState, nationID string) (bool, string) {
	nation := world.Nations[nationID]
	if nation == nil {
		return false, "Nation not found."
	}
	heldMil, heldCiv := nation.HeldPrisonerCounts()
	if heldMil == 0 && heldCiv <= 0.01 {
		return false, "You hold no prisoners in camps to convert into slaves."
	}
	mil, civK := world.EnslaveHeldPrisoners(nationID)
	var parts []string
	if mil > 0 {
		parts = append(parts, fmt.Sprintf("%s captured soldiers", FormatComma(mil)))
	}
	if civK > 0.01 {
		parts = append(parts, fmt.Sprintf("%.1fk captured civilians", civK))
	}
	return true, fmt.Sprintf(
		"Converted %s into foreign slaves (prisoner camp upkeep ended; Slaves now %s [%.0f%%], Slave Unrest %.0f; restive for %d years, must serve %d years before manumission).",
		strings.Join(parts, " and "), FormatPopK(nation.Slaves), nation.SlaveRatio()*100, nation.SlaveUnrest, ForeignSlaveRestYears, MinSlaveManumitYears,
	)
}

func FreeEligiblePrisonersAction(world *WorldState, nationID string) (bool, string) {
	nation := world.Nations[nationID]
	if nation == nil {
		return false, "Nation not found."
	}
	eligMil, eligCiv := nation.EligiblePrisonerCounts()
	if eligMil == 0 && eligCiv <= 0.01 {
		heldMil, heldCiv := nation.HeldPrisonerCounts()
		if heldMil > 0 || heldCiv > 0.01 {
			return false, fmt.Sprintf("None of your held prisoners have completed the required %d years of detention; captives cannot be immediately admitted to the citizenry.", MinPrisonerFreeYears)
		}
		return false, "You hold no prisoners to free."
	}
	mil, civK, stabHit := world.FreeEligiblePrisoners(nationID)
	freedK := RoundTo(float64(mil)/1000.0+civK, 2)
	return true, fmt.Sprintf(
		"Freed and resettled %.2fk long-held prisoners among the citizenry (+%.2fk farmers and townsfolk; assimilation friction -%.1f Stability, now %.0f).",
		freedK, freedK, stabHit, nation.Stability,
	)
}

func ManumitForeignSlavesAction(world *WorldState, nationID string) (bool, string) {
	nation := world.Nations[nationID]
	if nation == nil {
		return false, "Nation not found."
	}
	if nation.Policy.SlaveryPolicy != "restrict_manumit" {
		return false, "Change Slavery Policy to 'Restrict & Manumit' first before freeing foreign slaves into citizens."
	}
	totalF, _, eligF := nation.ForeignSlaveCounts()
	if eligF <= 0.01 {
		if totalF > 0.01 {
			return false, fmt.Sprintf("None of your %.1fk foreign slaves have served the required %d years in bondage; captives cannot be immediately admitted to the citizenry.", totalF, MinSlaveManumitYears)
		}
		return false, "You have no foreign slaves eligible for manumission."
	}
	freedK, stabHit := world.ManumitEligibleForeignSlaves(nationID, 1.0)
	return true, fmt.Sprintf(
		"Manumitted %.2fk long-held foreign slaves into free citizens (Slaves now %s; assimilation friction -%.1f Stability, now %.0f).",
		freedK, FormatPopK(nation.Slaves), stabHit, nation.Stability,
	)
}

// GrainPrice is what a thousand measures of imported grain cost a realm: less with two trade partners
// or more, less with strong harbors and market halls, and more when its coin is debased.
func GrainPrice(nation *Nation, world *WorldState) float64 {
	g := nation.Greer
	g.SyncWorks(nation.ID)
	basePrice := 1.6
	if len(world.TradePartnersOf(nation.ID)) >= 2 {
		basePrice = 1.4
	}
	harborDisc := 1.0 - math.Min(0.15, g.Harbors*0.005)
	sev, _ := NavalBlockadeSeverity(nation, world)
	return ((basePrice * harborDisc) / math.Max(0.55, nation.CoinPurity)) * (1.0 + sev*1.10)
}

func BuyGrain(nation *Nation, world *WorldState, amountK float64) (bool, string) {
	partners := world.TradePartnersOf(nation.ID)
	if !nation.IsCoastal && len(partners) == 0 {
		return false, "No coastal ports or trade pacts available to import grain."
	}
	if !(amountK > 0) { // also refuses NaN, which the terminal would read from "nan"
		return false, "Grain amount must be positive."
	}
	isPlayer := world != nil && nation.ID == world.PlayerID
	sev, blockaderID := NavalBlockadeSeverity(nation, world)
	tightIslandBlockade := nation.IsIsland && sev >= 0.55
	if tightIslandBlockade {
		bName := "enemy warships"
		if world != nil && world.Nations[blockaderID] != nil {
			bName = world.Nations[blockaderID].ShortName + "'s warships"
		}
		if amountK > 25.0 {
			return false, fmt.Sprintf(
				"Under tight naval blockade by %s (%.0f%%), blockade-runners can slip at most 25k grain past the patrols at once.",
				bName, sev*100,
			)
		}
		if isPlayer && slices.Contains(world.TurnActionsUsed, "blockade_grain") {
			return false, fmt.Sprintf(
				"Blockade-runners have already slipped one grain cargo past %s this year; no second convoy can get through.",
				bName,
			)
		}
	}
	room := math.Max(0.0, nation.GranaryCapacity()-nation.GrainStores)
	if room < 1.0 {
		return false, fmt.Sprintf("Granaries are already full (%.0f/%.0fk).", nation.GrainStores, nation.GranaryCapacity())
	}
	buyAmt := math.Min(amountK, room)
	pricePerK := GrainPrice(nation, world)
	cost := RoundTo(buyAmt*pricePerK, 1)
	if nation.Treasury < cost {
		return false, fmt.Sprintf(
			"Need %.0f %s to buy %.0fk grain (at %.2f/k; have %.0f).",
			cost, nation.CurrencyName, buyAmt, pricePerK, nation.Treasury,
		)
	}
	nation.Treasury -= cost
	nation.GrainStores += buyAmt
	if tightIslandBlockade && isPlayer {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "blockade_grain")
	}
	return true, fmt.Sprintf(
		"Imported %.0fk grain for %.0f %s (granaries now %.0f/%.0fk).",
		buyAmt, cost, nation.CurrencyName, nation.GrainStores, nation.GranaryCapacity(),
	)
}

// grainMarketDepth returns the annual volume (in k grain) a realm's accessible markets can absorb
// before grain prices slump sharply.
func grainMarketDepth(nation *Nation, world *WorldState) float64 {
	if nation == nil {
		return 45.0
	}
	g := nation.Greer
	g.SyncWorks(nation.ID)
	partners := 0
	if world != nil {
		partners = len(world.TradePartnersOf(nation.ID))
	}
	return 45.0 + float64(partners)*25.0 + g.Harbors*1.5 + g.Roads*0.8
}

// baseGrainSellPrice returns the pre-saturation price per 1k grain sold on the open market,
// strictly below GrainPrice to prevent buy-then-sell arbitrage.
func baseGrainSellPrice(nation *Nation, world *WorldState) float64 {
	g := nation.Greer
	g.SyncWorks(nation.ID)
	partners := 0
	var avgFill float64
	fillCount := 0
	if world != nil {
		pList := world.TradePartnersOf(nation.ID)
		partners = len(pList)
		for _, pid := range pList {
			if o := world.Nations[pid]; o != nil && o.Alive {
				avgFill += Clamp(o.GrainStores/math.Max(1.0, o.GranaryCapacity()), 0.0, 1.0)
				fillCount++
			}
		}
		if fillCount == 0 {
			for _, nb := range OrderedNeighbors(nation.ID) {
				if o := world.Nations[nb]; o != nil && o.Alive && !world.AtWar(nation.ID, nb) {
					avgFill += Clamp(o.GrainStores/math.Max(1.0, o.GranaryCapacity()), 0.0, 1.0)
					fillCount++
				}
			}
		}
	}
	base := 0.78 + math.Min(0.24, float64(partners)*0.08) + math.Min(0.10, g.Harbors*0.004+g.Roads*0.002)
	if fillCount > 0 {
		meanFill := avgFill / float64(fillCount)
		// Hungry neighbors lift export prices; glutted neighbors soften them
		base *= Clamp(1.0+(0.55-meanFill)*0.22, 0.88, 1.14)
	}
	sev := 0.0
	if world != nil {
		sev, _ = NavalBlockadeSeverity(nation, world)
	}
	price := base * (0.70 + 0.30*nation.CoinPurity) * (1.0 - sev*0.65)
	if world != nil {
		buyP := GrainPrice(nation, world)
		if price > buyP*0.85 {
			price = buyP * 0.85
		}
	}
	return math.Max(0.20, price)
}

// QuoteGrainSale calculates the exact coin proceeds for selling amountK grain along a smooth,
// path-independent downward-sloping demand curve (so splitting sales yields no extra coin).
func QuoteGrainSale(nation *Nation, world *WorldState, amountK float64) (sellAmt, proceeds, avgPrice, endFactor float64) {
	if nation == nil || !(amountK > 0) || math.IsInf(amountK, 0) || nation.GrainStores < 1.0 {
		return 0, 0, 0, 1.0
	}
	sellAmt = math.Min(amountK, nation.GrainStores)
	depth := math.Max(10.0, grainMarketDepth(nation, world))
	base := baseGrainSellPrice(nation, world)

	q0 := math.Max(0.0, nation.GrainSoldThisYear)
	q1 := q0 + sellAmt
	qFloor := 3.0 * depth // marginal factor hits 0.25 floor here

	integral := 0.0
	if q0 < qFloor {
		hi := math.Min(q1, qFloor)
		integral += depth * math.Log((depth+hi)/(depth+q0))
	}
	if q1 > qFloor {
		lo := math.Max(q0, qFloor)
		integral += 0.25 * (q1 - lo)
	}
	proceeds = RoundTo(base*integral, 1)
	avgPrice = RoundTo(proceeds/sellAmt, 2)
	endFactor = math.Max(0.25, 1.0/(1.0+q1/depth))
	return sellAmt, proceeds, avgPrice, endFactor
}

// GrainMarketNote describes whether heavy sales this year have depressed open-market grain prices.
func GrainMarketNote(nation *Nation, world *WorldState) string {
	if nation == nil || nation.GrainSoldThisYear <= 0 {
		return ""
	}
	depth := math.Max(10.0, grainMarketDepth(nation, world))
	factor := math.Max(0.25, 1.0/(1.0+nation.GrainSoldThisYear/depth))
	switch {
	case factor < 0.45:
		return fmt.Sprintf("After unloading %.0fk grain this year, the market is glutted and prices are steeply depressed.", nation.GrainSoldThisYear)
	case factor < 0.72:
		return fmt.Sprintf("Having sold %.0fk grain this year, heavy supply has softened market prices.", nation.GrainSoldThisYear)
	default:
		return fmt.Sprintf("You have sold %.0fk grain so far this year; market prices remain steady.", nation.GrainSoldThisYear)
	}
}

// SellGrain unloads excess grain from the granaries onto the market for coin, depressing prices as volume mounts.
func SellGrain(nation *Nation, world *WorldState, amountK float64) (bool, string) {
	partners := 0
	if world != nil {
		partners = len(world.TradePartnersOf(nation.ID))
	}
	if !nation.IsCoastal && partners == 0 {
		return false, "No coastal ports or trade pacts available to export grain."
	}
	if !(amountK > 0) || math.IsInf(amountK, 0) {
		return false, "Grain amount must be positive."
	}
	if world != nil {
		sev, blockaderID := NavalBlockadeSeverity(nation, world)
		if nation.IsIsland && sev >= 0.55 {
			bName := "enemy warships"
			if world.Nations[blockaderID] != nil {
				bName = world.Nations[blockaderID].ShortName + "'s warships"
			}
			return false, fmt.Sprintf("Under tight naval blockade by %s (%.0f%%), grain transports cannot put to sea to sell surplus cargoes.", bName, sev*100)
		}
	}
	if nation.GrainStores < 1.0 {
		return false, "Your granaries hold no grain to sell."
	}
	sellAmt, proceeds, avgPrice, endFactor := QuoteGrainSale(nation, world, amountK)
	if sellAmt < 1.0 {
		return false, "Your granaries hold too little grain to ship."
	}
	nation.GrainStores = math.Max(0.0, nation.GrainStores-sellAmt)
	nation.Treasury += proceeds
	nation.GrainSoldThisYear += sellAmt

	glutNote := ""
	if endFactor < 0.48 {
		glutNote = " Heavy grain shipments have glutted the market and steeply depressed prices for the rest of the year."
	} else if endFactor < 0.72 {
		glutNote = " Such volume has softened grain prices on the market for the rest of the year."
	}
	return true, fmt.Sprintf(
		"Sold %.0fk grain on the market for %.0f %s (avg %.2f/k; granaries now %.0f/%.0fk).%s",
		sellAmt, proceeds, nation.CurrencyName, avgPrice, nation.GrainStores, nation.GranaryCapacity(), glutNote,
	)
}

// BuildGranaries constructs dedicated public storehouses apart from other public works to expand grain capacity.
func BuildGranaries(nation *Nation, world *WorldState) (bool, string) {
	isPlayer := world != nil && nation.ID == world.PlayerID
	if isPlayer && slices.Contains(world.TurnActionsUsed, "build_granaries") {
		return false, "Your builders have already raised new public granaries this year."
	}
	if nation.Granaries >= MaxDedicatedGranaries {
		return false, fmt.Sprintf("Your realm's public granaries have reached their fullest extent (%d storehouse complexes).", MaxDedicatedGranaries)
	}
	coinCost := GranaryBuildCoin
	timberCost := GranaryBuildTimber
	importedTimber := false
	if nation.Greer.Forests < 14.0+timberCost {
		_, _, hasTimberPartner, _ := TradeEndowmentBonuses(nation, world)
		importedTimber = true
		if hasTimberPartner {
			coinCost += 10.0
		} else {
			coinCost += 25.0
		}
		timberCost = 0
	}
	if nation.Treasury < coinCost {
		return false, fmt.Sprintf("Building public granaries requires %.0f %s (treasury holds %.0f).", coinCost, nation.CurrencyName, nation.Treasury)
	}
	nation.Treasury -= coinCost
	if timberCost > 0 {
		nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-timberCost)
	}
	nation.Granaries++
	if isPlayer {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "build_granaries")
	}
	costDesc := fmt.Sprintf("-%.0f %s, -%.1f timber", coinCost, nation.CurrencyName, timberCost)
	if importedTimber {
		costDesc = fmt.Sprintf("-%.0f %s, timber imported", coinCost, nation.CurrencyName)
	}
	return true, fmt.Sprintf(
		"Built new public granaries (%s): storage capacity rose by +%.0fk to %.0fk (modest yearly upkeep).",
		costDesc, GranaryStoragePerComplex, nation.GranaryCapacity(),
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
	importedTimber := false
	if nation.Greer.Forests < 14.0+timberCost {
		_, _, hasTimberPartner, _ := TradeEndowmentBonuses(nation, world)
		importedTimber = true
		if hasTimberPartner {
			costCoin += 12.0
		} else {
			costCoin += 30.0
		}
		timberCost = 0
	}
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s for irrigation, plows, and land reclamation.", costCoin, nation.CurrencyName)
	}

	nation.Treasury -= costCoin
	if timberCost > 0 {
		nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-timberCost)
	}
	nation.Greer.SoilFertility = Clamp(nation.Greer.SoilFertility+6.0, 15.0, 120.0)
	nation.Greer.VirginLand = Clamp(nation.Greer.VirginLand+3.0, 0.0, 100.0)
	nation.Greer.SyncWorks(nation.ID)
	nation.Greer.AdjustWork("canals", 1.0)

	resettledMsg := ""
	if nation.UrbanFree > nation.Smallholders {
		settled := math.Min(40.0, (nation.UrbanFree-nation.Smallholders)*0.18)
		if settled >= 0.5 {
			nation.UrbanFree -= settled
			nation.Smallholders += settled
			resettledMsg = fmt.Sprintf(", resettling %.1fk urban families upon new smallholdings", settled)
		}
	}

	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "ag_invest")
	}
	timberDesc := fmt.Sprintf("-%.1f forests", timberCost)
	if importedTimber {
		timberDesc = "timber imported"
	}
	return true, fmt.Sprintf(
		"Cut irrigation channels and terraced hillside plots (-%.0f %s, %s): soil fertility rose to %.0f/120%s.",
		costCoin, nation.CurrencyName, timberDesc, nation.Greer.SoilFertility, resettledMsg,
	)
}

func HoldCivicFestival(nation *Nation, world *WorldState) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "festival") {
		return false, "You have already held public festivals and debt relief this year."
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
		"Held public games and grain distributions (-%.0f %s, -%.0fk grain): Stability rose to %.0f and Slave Unrest eased to %.0f.",
		costCoin, nation.CurrencyName, costGrain, nation.Stability, nation.SlaveUnrest,
	)
}

func BuildWarships(nation *Nation, count int, world ...*WorldState) (bool, string) {
	if !nation.IsCoastal {
		return false, "Landlocked realms cannot construct a war fleet."
	}
	if count <= 0 {
		return false, "Ship count must be positive."
	}
	var w *WorldState
	if len(world) > 0 {
		w = world[0]
	}
	_, _, hasTimberPartner, _ := TradeEndowmentBonuses(nation, w)
	costCoin := float64(count) * 16.0
	timberCost := float64(count) * 0.55
	minForests := 16.0
	if hasTimberPartner {
		timberCost *= 0.75
		minForests = 13.0
	}
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.0f %s to build %d %s.", costCoin, nation.CurrencyName, count, Pluralize(count, "warship", "warships"))
	}
	if nation.Greer.Forests < minForests+timberCost {
		return false, "Your forests are too depleted to fell enough ship timber!"
	}
	nation.Treasury -= costCoin
	nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-timberCost)
	nation.Fleet += count
	return true, fmt.Sprintf("Laid down and launched %d %s (-%.0f %s, -%.1f forests).", count, Pluralize(count, "warship", "warships"), costCoin, nation.CurrencyName, timberCost)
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
	nation.Greer.SyncWorks(nation.ID)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "fortify")
	}
	return true, fmt.Sprintf("Reinforced city walls and frontier forts to %.0f/100 (adding modest ongoing upkeep).", nation.Fortifications)
}

func DrillArmy(nation *Nation, world *WorldState) (bool, string) {
	if world != nil && slices.Contains(world.TurnActionsUsed, "drill") {
		return false, "Your army has already completed seasonal maneuvers this year."
	}
	if nation.StandingTroops <= 0 {
		return false, "You have no standing troops to drill."
	}
	if nation.Treasury < drillCost {
		return false, fmt.Sprintf("Need %.0f %s for maneuvers and drill.", drillCost, nation.CurrencyName)
	}
	capTrain := drillCeiling(nation)
	if nation.ArmyTraining >= capTrain {
		return false, fmt.Sprintf("Army training is already near doctrinal peak (%.0f).", capTrain)
	}
	gain, deployed := applyDrill(nation, world)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "drill")
	}
	if deployed > 0 {
		return true, fmt.Sprintf("Put the home garrisons through field maneuvers (%s deployed on campaign, +%.1f gain); army training rose to %.0f/100.", FormatComma(deployed), gain, nation.ArmyTraining)
	}
	return true, fmt.Sprintf("Held seasonal field maneuvers; army training rose to %.0f/100.", nation.ArmyTraining)
}

// reformUpfront is the share of a military reform's price paid when it begins.
const reformUpfront = 0.25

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
	upfront := doc.ReformCostCoin * reformUpfront
	if nation.Treasury < upfront {
		return false, fmt.Sprintf("Need %.0f %s upfront to begin reforms (total %.0f over %d years).",
			upfront, nation.CurrencyName, doc.ReformCostCoin, doc.ReformYears)
	}
	nation.Treasury -= upfront
	nation.ReformTargetID = new(targetDoctrineID)
	nation.ReformYearsLeft = doc.ReformYears
	nation.Stability = Clamp(nation.Stability-4.0, 0.0, 100.0)
	return true, fmt.Sprintf(
		"Began a sweeping reorganization of the army toward %s (%d years, %.0f total coin); veteran officers grumble at the new drill (-4 Stability).",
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
	return true, fmt.Sprintf("Appointed %s (%s, Skill %d/10).", nation.Deputy.Titled(), cand.RoleTrait, cand.Competence)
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
	grumbleNote := ""
	if nation.General.BattlesWon >= 3 && nation.General.Loyalty < 55.0 {
		nation.Stability = Clamp(nation.Stability-3.5, 0.0, 100.0)
		grumbleNote = fmt.Sprintf(" Veteran soldiers grumbled at the dismissal of their victorious commander Gen. %s (-3.5 Stability).", nation.General.Name)
	}
	nation.Treasury -= cost
	nation.General = General{
		Name:       cand.Name,
		Competence: cand.Competence,
		Trait:      cand.RoleTrait,
		Loyalty:    75.0,
	}
	return true, fmt.Sprintf("Commissioned General %s (%s, Skill %d/10).%s", cand.Name, cand.RoleTrait, cand.Competence, grumbleNote)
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
	// A realm whose attacks on the player keep failing is readier to give the war up.
	lessonBonus := 0.0
	if failed := target.FailedAttacksOn(playerID); failed >= ChastenedAfter {
		lessonBonus = float64(min(failed, 6)) * 4.0
	}
	exhaustionFactor := float64(target.Greer.CollapseStage)*10.0 + (65.0-target.Stability)*0.7 + lowGrainBonus + lessonBonus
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

const (
	SoldierRansomCoin  = 0.08 // coin per captured soldier (80 per 1,000)
	CivilianRansomCoin = 12.0 // coin per 1,000 raided civilians (0.012 per person)
	PriestRansomCoin   = 6.5  // premium coin per captured priest (~80x a soldier's rate!)
)

var PrisonerExchangeOrder = []string{
	"equal_military",
	"equal_civilian",
	"all_military",
	"all_civilian",
	"all_both",
	"ransom_to_them",
	"ransom_priests_from_them",
}

var PrisonerExchangeModes = map[string]PrisonerExchangeModeMeta{
	"equal_military": {
		ID:   "equal_military",
		Name: "Equal-Number Military Exchange",
		Desc: "Exchange captured soldiers man for man, a custom honored even while war continues.",
	},
	"equal_civilian": {
		ID:   "equal_civilian",
		Name: "Equal-Number Civilian Exchange",
		Desc: "Exchange an equal number of captive townsfolk and villagers from each side.",
	},
	"all_military": {
		ID:   "all_military",
		Name: "All-for-All Military Exchange",
		Desc: "Both realms release every captured soldier they hold.",
	},
	"all_civilian": {
		ID:   "all_civilian",
		Name: "All-for-All Civilian Exchange",
		Desc: "Both realms release every captive civilian taken in border raids.",
	},
	"all_both": {
		ID:   "all_both",
		Name: "All-for-All Exchange (Soldiers, Civilians & Priests)",
		Desc: "Both realms restore all captured soldiers, raided civilians, and temple priests together.",
	},
	"ransom_to_them": {
		ID:   "ransom_to_them",
		Name: "Ransom Captives for Coin",
		Desc: "Release their captive soldiers, civilians, and priests upon payment of ransom.",
	},
	"ransom_priests_from_them": {
		ID:   "ransom_priests_from_them",
		Name: "Pay Ransom to Recover Your Captured Priests",
		Desc: "Redeem your captive temple priests with silver and appease the priesthood at home.",
	},
}

// PrisonerExchangeEval summarizes whether an exchange is possible and accepted.
type PrisonerExchangeEval struct {
	Possible        bool
	Accepted        bool
	MilToPlayer     int
	MilToTarget     int
	CivToPlayer     float64
	CivToTarget     float64
	PriestsToPlayer int
	PriestsToTarget int
	RansomCoin      float64 // coin received by player (ransom_to_them)
	PlayerPaysCoin  float64 // coin paid by player (ransom_priests_from_them)
	Reason          string
}

func EvaluatePrisonerExchange(world *WorldState, playerID, targetID, mode string) PrisonerExchangeEval {
	player := world.Nations[playerID]
	target := world.Nations[targetID]
	pHoldsMil := world.GetMilitaryPrisoners(playerID, targetID)
	tHoldsMil := world.GetMilitaryPrisoners(targetID, playerID)
	pHoldsCiv := world.GetCivilianCaptives(playerID, targetID)
	tHoldsCiv := world.GetCivilianCaptives(targetID, playerID)
	pHoldsPriests := world.GetCapturedPriests(playerID, targetID)
	tHoldsPriests := world.GetCapturedPriests(targetID, playerID)

	if mode == "ransom_priests_from_them" {
		if tHoldsPriests <= 0 {
			return PrisonerExchangeEval{
				Possible: false,
				Accepted: false,
				Reason:   "they hold none of your temple priests",
			}
		}
		rate := PriestRansomCoin
		if world.AtWar(playerID, targetID) {
			rate = 7.5
		}
		fullCost := RoundTo(float64(tHoldsPriests)*rate, 1)
		if player.Treasury < rate {
			return PrisonerExchangeEval{
				Possible: false,
				Accepted: false,
				Reason:   fmt.Sprintf("need at least %.1f %s to ransom a priest", rate, player.CurrencyName),
			}
		}
		canBuy := min(tHoldsPriests, int(math.Floor(player.Treasury/rate)))
		cost := RoundTo(math.Min(fullCost, float64(canBuy)*rate), 1)
		return PrisonerExchangeEval{
			Possible:        true,
			Accepted:        true,
			PriestsToPlayer: canBuy,
			PlayerPaysCoin:  cost,
			Reason:          "eager to collect a rich ransom for temple priests",
		}
	}

	if mode == "ransom_to_them" {
		if pHoldsMil == 0 && pHoldsCiv <= 0.01 && pHoldsPriests == 0 {
			return PrisonerExchangeEval{
				Possible: false,
				Accepted: false,
				Reason:   "you hold no captives of theirs to ransom",
			}
		}
		fullValue := float64(pHoldsMil)*SoldierRansomCoin + pHoldsCiv*CivilianRansomCoin + float64(pHoldsPriests)*PriestRansomCoin
		affordable := target.Treasury * 0.70
		if pHoldsPriests > 0 {
			// Temples help chip in from TempleWealth to ransom their own priests!
			affordable += target.Religion.TempleWealth * 0.60
		}
		if affordable < 6.0 || fullValue < 1.0 {
			return PrisonerExchangeEval{
				Possible: false,
				Accepted: false,
				Reason:   "their treasury and temples cannot afford a ransom",
			}
		}
		frac := math.Min(1.0, affordable/fullValue)
		milRel := int(math.Round(float64(pHoldsMil) * frac))
		if pHoldsMil > 0 && milRel == 0 && pHoldsPriests == 0 {
			milRel = min(pHoldsMil, max(1, int(affordable/SoldierRansomCoin)))
		}
		civRel := RoundTo(pHoldsCiv*frac, 2)
		priestRel := int(math.Round(float64(pHoldsPriests) * frac))
		if pHoldsPriests > 0 && priestRel == 0 && affordable >= PriestRansomCoin {
			priestRel = min(pHoldsPriests, max(1, int(affordable/PriestRansomCoin)))
		}
		ransomCoin := RoundTo(math.Min(fullValue, affordable), 1)
		if ransomCoin < 1.0 {
			return PrisonerExchangeEval{
				Possible: false,
				Accepted: false,
				Reason:   "captive ransom value is negligible",
			}
		}
		// Target readily ransoms captives at peace, whenever priests are held, or during war if pressed
		rel := world.Relations[playerID][targetID]
		accepted := !world.AtWar(playerID, targetID) || pHoldsPriests > 0 || target.StandingTroops < 5000 || pHoldsMil >= 500 || rel >= -70
		reason := "willing to pay coin to bring their people home"
		if pHoldsPriests > 0 {
			reason = "temples and rulers will pay a high ransom to recover captured priests"
		}
		if !accepted {
			reason = "refuses to enrich an active wartime foe right now"
		}
		return PrisonerExchangeEval{
			Possible:        true,
			Accepted:        accepted,
			MilToTarget:     milRel,
			CivToTarget:     civRel,
			PriestsToTarget: priestRel,
			RansomCoin:      ransomCoin,
			Reason:          reason,
		}
	}

	var milToPlayer, milToTarget, priestsToPlayer, priestsToTarget int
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
		priestsToPlayer = tHoldsPriests
		priestsToTarget = pHoldsPriests
	}

	if (milToPlayer+milToTarget+priestsToPlayer+priestsToTarget) == 0 && (civToPlayer+civToTarget) <= 0.01 {
		return PrisonerExchangeEval{
			Possible: false,
			Accepted: false,
			Reason:   "no eligible prisoners held for this exchange type",
		}
	}

	rel := world.Relations[playerID][targetID]
	targetGain := float64(milToTarget)/500.0 + civToTarget + float64(priestsToTarget)*0.35
	targetGive := float64(milToPlayer)/500.0 + civToPlayer + float64(priestsToPlayer)*0.35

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
		if priestsToTarget > 0 {
			score += float64(priestsToTarget) * 2.5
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
		Possible:        true,
		Accepted:        accepted,
		MilToPlayer:     milToPlayer,
		MilToTarget:     milToTarget,
		CivToPlayer:     civToPlayer,
		CivToTarget:     civToTarget,
		PriestsToPlayer: priestsToPlayer,
		PriestsToTarget: priestsToTarget,
		Reason:          reason,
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

	if mode == "ransom_priests_from_them" {
		paid := math.Min(player.Treasury, info.PlayerPaysCoin)
		player.Treasury -= paid
		target.Treasury += paid
		relPriests := world.ReleaseCapturedPriests(targetID, player.ID, info.PriestsToPlayer)
		world.AdjustRelation(player.ID, targetID, 4)
		summary := fmt.Sprintf(
			"PRIESTS RANSOMED HOME! Paid %.0f %s to %s to recover %d %s (%s rejoiced; Priesthood Satisfaction now %.0f, relations +4).",
			paid, player.CurrencyName, target.ShortName, relPriests, Pluralize(relPriests, "priest", "priests"),
			thePriesthood(player.Religion.PriesthoodName), player.Religion.PriesthoodSatisfaction,
		)
		world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, summary))
		return true, summary
	}

	if mode == "ransom_to_them" {
		// Target pays from Treasury first, with its temples contributing TempleWealth for captured priests
		paidFromTreasury := math.Min(target.Treasury, info.RansomCoin)
		remNeed := math.Max(0.0, info.RansomCoin-paidFromTreasury)
		paidFromTemples := 0.0
		if remNeed > 0.01 && info.PriestsToTarget > 0 {
			paidFromTemples = math.Min(target.Religion.TempleWealth, remNeed)
			target.Religion.TempleWealth -= paidFromTemples
		}
		target.Treasury -= paidFromTreasury
		paid := RoundTo(paidFromTreasury+paidFromTemples, 1)
		player.Treasury += paid

		relMil, relArm, relCivFromMil := 0, 0, 0
		if info.MilToTarget > 0 {
			relMil, relArm, relCivFromMil = world.ReleaseMilitaryPrisonersDetailed(player.ID, targetID, info.MilToTarget)
		}
		relCiv := 0.0
		if info.CivToTarget > 0 {
			relCiv = world.ReleaseCivilianCaptives(player.ID, targetID, info.CivToTarget)
		}
		relPriests := 0
		if info.PriestsToTarget > 0 {
			relPriests = world.ReleaseCapturedPriests(player.ID, targetID, info.PriestsToTarget)
		}
		world.AdjustRelation(player.ID, targetID, 5)
		var relParts []string
		if relMil > 0 {
			if relCivFromMil > 0 {
				relParts = append(relParts, fmt.Sprintf("%s soldiers (%s to ranks, %s demobilized as civilians)",
					FormatComma(relMil), FormatComma(relArm), FormatComma(relCivFromMil)))
			} else {
				relParts = append(relParts, fmt.Sprintf("%s soldiers", FormatComma(relMil)))
			}
		}
		if relCiv > 0 {
			relParts = append(relParts, fmt.Sprintf("%.1fk civilians", relCiv))
		}
		if relPriests > 0 {
			relParts = append(relParts, fmt.Sprintf("%d %s", relPriests, Pluralize(relPriests, "priest", "priests")))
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

	gotMil, gotArm, gotCivFromMil := 0, 0, 0
	if info.MilToPlayer > 0 {
		cnt := info.MilToPlayer
		if allMil {
			cnt = -1
		}
		gotMil, gotArm, gotCivFromMil = world.ReleaseMilitaryPrisonersDetailed(targetID, player.ID, cnt)
	}
	gaveMil, gaveArm, gaveCivFromMil := 0, 0, 0
	if info.MilToTarget > 0 {
		cnt := info.MilToTarget
		if allMil {
			cnt = -1
		}
		gaveMil, gaveArm, gaveCivFromMil = world.ReleaseMilitaryPrisonersDetailed(player.ID, targetID, cnt)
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
	gotPriests := 0
	if info.PriestsToPlayer > 0 {
		gotPriests = world.ReleaseCapturedPriests(targetID, player.ID, -1)
	}
	gavePriests := 0
	if info.PriestsToTarget > 0 {
		gavePriests = world.ReleaseCapturedPriests(player.ID, targetID, -1)
	}

	world.AdjustRelation(player.ID, targetID, 4)

	formatMilReturn := func(total, toArm, toCiv int) string {
		if toCiv > 0 {
			return fmt.Sprintf("%s soldiers (%s to ranks, %s demobilized as civilians)", FormatComma(total), FormatComma(toArm), FormatComma(toCiv))
		}
		return fmt.Sprintf("%s soldiers", FormatComma(total))
	}

	var gotParts, gaveParts []string
	if gotMil > 0 {
		gotParts = append(gotParts, formatMilReturn(gotMil, gotArm, gotCivFromMil))
	}
	if gotCiv > 0.0 {
		gotParts = append(gotParts, fmt.Sprintf("%.1fk civilians", gotCiv))
	}
	if gotPriests > 0 {
		gotParts = append(gotParts, fmt.Sprintf("%d %s", gotPriests, Pluralize(gotPriests, "priest", "priests")))
	}
	if gaveMil > 0 {
		gaveParts = append(gaveParts, formatMilReturn(gaveMil, gaveArm, gaveCivFromMil))
	}
	if gaveCiv > 0.0 {
		gaveParts = append(gaveParts, fmt.Sprintf("%.1fk civilians", gaveCiv))
	}
	if gavePriests > 0 {
		gaveParts = append(gaveParts, fmt.Sprintf("%d %s", gavePriests, Pluralize(gavePriests, "priest", "priests")))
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
	world.endCampaignsBetween(player.ID, target.ID, nil)
	world.AdjustRelation(player.ID, target.ID, 15)

	returned := world.ReturnAllPrisonersBetween(player.ID, target.ID)
	var pParts, tParts []string
	if returned.MilToA > 0 {
		if returned.MilToACiv > 0 {
			pParts = append(pParts, fmt.Sprintf("%s soldiers (%s to ranks, %s as civilians)",
				FormatComma(returned.MilToA), FormatComma(returned.MilToAArm), FormatComma(returned.MilToACiv)))
		} else {
			pParts = append(pParts, fmt.Sprintf("%s soldiers", FormatComma(returned.MilToA)))
		}
	}
	if returned.CivToA > 0.0 {
		pParts = append(pParts, fmt.Sprintf("%.1fk civilians", returned.CivToA))
	}
	if returned.PriestsToA > 0 {
		pParts = append(pParts, fmt.Sprintf("%d %s", returned.PriestsToA, Pluralize(returned.PriestsToA, "priest", "priests")))
	}
	if returned.MilToB > 0 {
		if returned.MilToBCiv > 0 {
			tParts = append(tParts, fmt.Sprintf("%s soldiers (%s to ranks, %s as civilians)",
				FormatComma(returned.MilToB), FormatComma(returned.MilToBArm), FormatComma(returned.MilToBCiv)))
		} else {
			tParts = append(tParts, fmt.Sprintf("%s soldiers", FormatComma(returned.MilToB)))
		}
	}
	if returned.CivToB > 0.0 {
		tParts = append(tParts, fmt.Sprintf("%.1fk civilians", returned.CivToB))
	}
	if returned.PriestsToB > 0 {
		tParts = append(tParts, fmt.Sprintf("%d %s", returned.PriestsToB, Pluralize(returned.PriestsToB, "priest", "priests")))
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
		world.TurnActionsUsed = append(world.TurnActionsUsed, giftKey)
		gain, newRel := SendGift(world, player, target) // the same rule every realm's gifts follow
		if world.AtWar(player.ID, targetID) {
			return true, fmt.Sprintf(
				"Wartime appeasement gifts delivered to %s (relations +%d, now %+d). Gifts alone only slowly soften open war; peace rests upon strength of arms, enemy exhaustion, or a War Indemnity.",
				target.Capital, gain, newRel,
			)
		}
		return true, fmt.Sprintf("Envoys bore rich gifts to %s (relations +%d, now %+d).", target.Capital, gain, newRel)

	case "trade":
		if world.AtWar(player.ID, targetID) {
			return false, "Cannot sign a trade pact while at war."
		}
		if world.HasTradePact(player.ID, targetID) {
			return false, "A trade pact is already active."
		}
		prestigeShift := int(math.Round((player.Prestige - 60.0) * 0.16))
		threshold := 12 - target.Friendliness - prestigeShift
		if target.ID == "kratos" {
			threshold += 10
		}
		// One chance a year to win over a doubtful realm; asking again needs better relations.
		if rel >= threshold || firstAsking(world, "trade:"+targetID) && rng.Float64() < float64(rel-threshold+25)/50.0 {
			world.TradePacts = append(world.TradePacts, MakePair(player.ID, targetID))
			world.AdjustRelation(player.ID, targetID, 10)
			tr := EvaluateTradeWith(world, player.ID, targetID)
			return true, fmt.Sprintf("%s agreed to a Trade Pact! %s", target.Name, tr.Summary)
		}
		return false, fmt.Sprintf("%s declined our commercial overture (relations: %+d; consider sending gifts first).", target.ShortName, rel)

	case "cancel_trade":
		if !world.HasTradePact(player.ID, targetID) {
			return false, "No trade pact is currently in force with them."
		}
		world.RemoveTradePact(player.ID, targetID)
		newRel := world.AdjustRelation(player.ID, targetID, -12)
		return true, fmt.Sprintf("Ended our Trade Pact with %s (relations cooled to %+d); bilateral grain and merchant convoys cease.", target.Name, newRel)

	case "alliance":
		if world.AtWar(player.ID, targetID) {
			return false, "Cannot ally while at war."
		}
		if world.IsAllied(player.ID, targetID) {
			return false, "Already allied."
		}
		prestigeShift := int(math.Round((player.Prestige - 60.0) * 0.16))
		reqRel := 35 - prestigeShift
		if rel+prestigeShift >= 35 {
			world.Alliances = append(world.Alliances, MakePair(player.ID, targetID))
			world.AdjustRelation(player.ID, targetID, 12)
			world.Chronicle = append(world.Chronicle, fmt.Sprintf(
				"Year %d: ALLIANCE FORGED! %s and %s swore a defensive alliance.",
				world.Year, player.ShortName, target.ShortName,
			))
			return true, fmt.Sprintf("DEFENSIVE ALLIANCE FORGED with %s! Sworn mutual defense will give pause to common rivals and bring their spears to your aid if attacked.", target.Name)
		}
		return false, fmt.Sprintf("%s does not yet trust us enough for a sworn alliance (need relations >= %d, current %+d).", target.ShortName, reqRel, rel)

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
		accepted := score >= 0.0 || (score >= -8.0 && firstAsking(world, "peace:"+targetID) && rng.Float64() < (score+10.0)/25.0)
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
		accepted := info.WhiteScore >= 18.0 || firstAsking(world, "peace_demand:"+targetID) && rng.Float64() < (info.WhiteScore-8.0)/14.0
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

// firstAsking reports whether a request that may be granted by chance is being made for the first
// time this year, and notes that it has been.
func firstAsking(world *WorldState, request string) bool {
	if slices.Contains(world.TurnActionsUsed, request) {
		return false
	}
	world.TurnActionsUsed = append(world.TurnActionsUsed, request)
	return true
}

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
	campaignsAtStart := slices.Clone(world.Campaigns)
	for _, n := range world.AllNations() {
		n.BattleDeathsThisYearK = 0.0
		n.Greer.LastCapital = n.Greer.Capital
		n.Greer.Peak = math.Max(n.Greer.Peak, n.Greer.Capital)
	}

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
	diploNotes := RunAIDiplomacyAndCampaigns(world, rng, opts.TransitPrompt, opts.EnvoyPrompt)
	for _, note := range diploNotes {
		mentionsPlayer := strings.Contains(note, player.Name) || strings.Contains(note, player.ShortName)
		if mentionsPlayer && containsAny(note,
			"WAR DECLARED", "SURPRISE ATTACK", "ALLIANCE HONORED", "ALLIANCE BROKEN", "ALLIANCE UNDERMINED",
			"PASSAGE GRANTED", "PASSAGE DENIED", "PASSAGE BLOCKED", "PASSAGE FORCED", "secured passage", "dispatched", "sued for peace",
			"ENVOYS:", "SABOTAGE:", "MISSION:", "over the plot",
		) {
			summary.PlayerNotes = append(summary.PlayerNotes, note)
			if containsAny(note,
				"WAR DECLARED", "SURPRISE ATTACK", "ALLIANCE HONORED", "ALLIANCE BROKEN", "ALLIANCE UNDERMINED", "PASSAGE FORCED", "sued for peace",
				"SABOTAGE:", "MISSION:", "swore a defensive alliance", "signed a trade pact", "ceased paying tribute",
			) {
				world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, note))
			}
		} else {
			summary.WorldNews = append(summary.WorldNews, note)
		}
	}

	// 3b. Roll regional weather before the campaigning season so battles and harvests share the same sky.
	// Uses its own deterministic dice (like campaignSickness) so weather stays repeatable without disturbing diplomacy/events.
	type rolledWeather struct {
		name string
		mult float64
		note string
	}
	weatherRNG := NewRNG(world.RNGSeed + int64(world.Year)*9973 + 31)
	yearWeather := make(map[string]rolledWeather, len(world.Nations))
	for nid, nation := range world.AliveNations() {
		wName, wMult, wNote := RollRegionalWeather(nation, world, weatherRNG)
		yearWeather[nid] = rolledWeather{name: wName, mult: wMult, note: wNote}
	}

	// 4. Resolve Battles for all active campaigns (including Meeting Engagements when opposing armies cross paths)
	// Order of the year: armies sent at the spring council have already left. Every battle of the
	// season is then fought with whoever is where they were when the season began. An army whose
	// campaign ends this year spends the rest of it marching home and defends nothing until next year.
	supNotes, supNews := world.updateCampaignSupplies(rng)
	summary.PlayerNotes = append(summary.PlayerNotes, supNotes...)
	summary.WorldNews = append(summary.WorldNews, supNews...)
	sick, sickNews := world.campaignSickness()
	summary.PlayerNotes = append(summary.PlayerNotes, sick...)
	summary.WorldNews = append(summary.WorldNews, sickNews...)
	world.BeginCampaignSeason()
	battlePairs := BuildBattleEventsWithInterceptions(world, rng)
	rulerBusyThisSeason := player.RulerLocation != "capital"
	for _, pair := range battlePairs {
		camp := pair.Campaign
		counterCamp := pair.CounterCampaign
		ev := pair.Event
		if !slices.Contains(world.Campaigns, camp) || !world.AtWar(camp.AttackerID, camp.DefenderID) {
			continue
		}
		if counterCamp != nil && (!slices.Contains(world.Campaigns, counterCamp) || !world.AtWar(counterCamp.AttackerID, counterCamp.DefenderID)) {
			continue
		}
		// Refresh live troop/militia/fleet counts in case an earlier battle this season already caused losses
		RefreshBattleEventForces(world, camp, counterCamp, &ev)
		if rw, ok := yearWeather[camp.DefenderID]; ok && rw.name != "" {
			ev.Weather = rw.name
		} else if ev.Weather == "" {
			ev.Weather = "Normal"
		}
		if opts.BattleStart != nil && ev.IsPlayerInvolved {
			opts.BattleStart(ev)
		}
		if opts.BattleAnnounce != nil && ev.IsPlayerInvolved && (ev.PlayerSide == "defender" || ev.IsSurpriseAttack || ev.IsMeetingEngagement) {
			opts.BattleAnnounce(ev, camp)
		}

		// Emergency 1-year home-defense militia call-up before province conquest or capital siege battles
		if counterCamp == nil && isMilitiaEligibleObjective(camp.Objective) {
			dfn := world.Nations[camp.DefenderID]
			if dfn != nil && dfn.Alive && !dfn.MilitiaRaisedThisYear {
				if ev.PlayerSide == "defender" {
					if opts.MilitiaPrompt != nil {
						cap := dfn.EstimateMilitiaCapability(camp.Objective)
						if cap.MaxTroops >= 200 {
							req := opts.MilitiaPrompt(ev, camp, cap)
							if req > 0 {
								if okM, msgM := RaiseMilitia(dfn, world, camp.Objective, min(req, cap.MaxTroops)); okM {
									summary.BattleNotes = append(summary.BattleNotes, msgM)
									RefreshDefenderMilitiaOnEvent(world, camp, &ev)
								}
							}
						}
					}
				} else {
					if aiReq := ShouldAIRaiseMilitia(world, dfn, camp, ev); aiReq > 0 {
						if okM, msgM := RaiseMilitia(dfn, world, camp.Objective, aiReq); okM {
							RefreshDefenderMilitiaOnEvent(world, camp, &ev)
							if ev.IsPlayerInvolved {
								summary.BattleNotes = append(summary.BattleNotes, msgM)
							}
						}
					}
				}
			} else if dfn != nil && dfn.MilitiaTroops > 0 {
				RefreshDefenderMilitiaOnEvent(world, camp, &ev)
			}
		}

		playerCamp := camp
		if counterCamp != nil && ev.PlayerSide == "defender" {
			playerCamp = counterCamp
		}

		playerVisits := false
		canVisit := ev.IsPlayerInvolved &&
			!ev.PlayerAlreadyPresent &&
			ev.Complicated &&
			player.RulerLocation == "capital" &&
			!rulerBusyThisSeason &&
			opts.VisitPrompt != nil
		if canVisit {
			playerVisits = opts.VisitPrompt(ev, playerCamp)
		}
		if ev.IsPlayerInvolved && (ev.PlayerAlreadyPresent || playerVisits) {
			rulerBusyThisSeason = true
		}

		// Followers of the attacker's faith inside the defender's realm may act for the attacker
		// when it comes to take land or the capital (see faithwar.go).
		if counterCamp == nil && (camp.Objective == "conquer_border" || camp.Objective == "besiege_capital") {
			regulars := ev.DefenderTroops
			factor, note := fifthColumn(world, world.Nations[camp.AttackerID], world.Nations[camp.DefenderID], &regulars, rng)
			if note != "" {
				world.NoteHomeLosses(camp.DefenderID, ev.DefenderTroops-regulars, 0)
				ev.DefenderTroops = regulars
				ev.WallsBetrayed = 1.0 - factor
				ev.FifthColumn = note
				if ev.IsPlayerInvolved {
					summary.BattleNotes = append(summary.BattleNotes, note)
					world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, note))
					if opts.BattleAnnounce != nil {
						opts.BattleAnnounce(ev, camp)
					}
				} else {
					summary.WorldNews = append(summary.WorldNews, note)
				}
			}
		}

		var tc TacticChooserFn
		var pbb PreBattleBriefFn
		if ev.IsPlayerInvolved {
			tc = opts.TacticChooser
			pbb = opts.PreBattleBrief
		}
		result := ResolveBattle(world, ev, rng, playerVisits, tc, pbb)
		summary.BattleResults = append(summary.BattleResults, result)
		if opts.BattleEnd != nil && ev.IsPlayerInvolved {
			opts.BattleEnd(result)
		}
		if counterCamp != nil { // a meeting on the road: the garrisons at home had no part in it
			camp.unfit, counterCamp.unfit = 0, 0
		} else {
			world.battleFought(camp)
		}

		// What each side learns from the result (see lessons.go). When two marching armies met,
		// both were attacking, so the loser of the meeting counts it as a failed attack.
		attackerWon, attackerLost := result.WinnerSide == "attacker", result.WinnerSide == "defender"
		var lesson string
		if counterCamp != nil {
			lesson = RecordAttackOutcome(world, camp.AttackerID, counterCamp.AttackerID, attackerWon, attackerLost)
			if other := RecordAttackOutcome(world, counterCamp.AttackerID, camp.AttackerID, attackerLost, attackerWon); other != "" {
				lesson = other
			}
		} else {
			lesson = RecordAttackOutcome(world, camp.AttackerID, camp.DefenderID, attackerWon, attackerLost)
		}

		var outcomeNotes []string
		if counterCamp != nil {
			outcomeNotes = ApplyMeetingEngagementOutcome(world, camp, counterCamp, result, rng)
		} else {
			defender := world.Nations[camp.DefenderID]
			standingBefore := defender.StandingTroops
			outcomeNotes = ApplyBattleAndCampaignOutcome(world, camp, result, rng)
			world.NoteHomeLosses(defender.ID, standingBefore-defender.StandingTroops, result.DefenderFleetLosses)
			world.NoteHomeMountedLosses(defender.ID, result.DefenderCavalryLosses, result.DefenderChariotLosses)
		}
		if lesson != "" {
			outcomeNotes = append(outcomeNotes, lesson)
			if !ev.IsPlayerInvolved {
				summary.WorldNews = append(summary.WorldNews, lesson)
			}
		}
		if ev.IsPlayerInvolved {
			summary.BattleNotes = append(summary.BattleNotes, outcomeNotes...)
			world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, result.Summary))
			for _, note := range outcomeNotes {
				if containsAny(note, "PROVINCE CONQUERED", "HUMBLED", "RAID SUCCEEDED", "GENERAL FALLEN") {
					world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, note))
				}
			}
		} else {
			summary.WorldNews = append(summary.WorldNews, result.Summary)
			// What the battle decided, when it changed the map or ended a realm.
			for _, note := range outcomeNotes {
				if containsAny(note, "REALM CONQUERED", "PROVINCE CONQUERED", "HUMBLED", "bowed before", "GENERAL FALLEN") {
					summary.WorldNews = append(summary.WorldNews, note)
				}
			}
		}

		visitedOwnCampaign := playerVisits && (ev.PlayerSide == "attacker" || counterCamp != nil) && playerCamp.DistanceYears >= 2
		if visitedOwnCampaign {
			if slices.Contains(world.Campaigns, playerCamp) && opts.PostVisitStay != nil && opts.PostVisitStay(playerCamp) {
				playerCamp.RulerPresent = true
				player.RulerLocation = playerCamp.ID
				summary.PlayerNotes = append(summary.PlayerNotes, fmt.Sprintf(
					"You chose to remain in the field camp with campaign %s; %s will govern %s next spring.",
					playerCamp.ID, player.Deputy.Titled(), player.Capital,
				))
			} else {
				player.RulerLocation = "returning"
				summary.PlayerNotes = append(summary.PlayerNotes, fmt.Sprintf(
					"Having ridden to the distant front in %s, you remain upon the homeward road as next spring's council convenes.",
					world.Nations[playerCamp.DefenderID].ShortName,
				))
			}
		}
	}

	world.EndCampaignSeason()

	if wasReturningAtStart && player.RulerLocation == "returning" {
		player.RulerLocation = "capital"
		summary.PlayerNotes = append(summary.PlayerNotes, fmt.Sprintf(
			"You completed the journey home and re-entered %s in time for the spring council.",
			player.Capital,
		))
	}

	// 5. Economy, Greer collapse, weather, and random events for all nations
	weatherMults := make(map[string]float64, len(yearWeather))
	for nid, rw := range yearWeather {
		weatherMults[nid] = rw.mult
	}
	world.PrepareAnnualTrade(weatherMults)
	defer world.ClearAnnualTrade()
	for nid, nation := range world.AliveNations() {
		rw, hasWeather := yearWeather[nid]
		wName, wMult, wNote := rw.name, rw.mult, rw.note
		if !hasWeather {
			wName, wMult, wNote = RollRegionalWeather(nation, world, rng)
		}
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
				if containsAny(nLine, "SEVERE DECLINE", "MAINTENANCE CRISIS", "PLAGUE", "FAMINE", "UPRISING", "EARTHQUAKE", "GREAT FLOOD", "CROP BLIGHT", "BREAKTHROUGH", "REFORM COMPLETE", "RELIGIOUS DISCORD", "RELIGIOUS STRIFE", "RELIGIOUS REVIVAL", "FOREIGN FAITH", "NAVAL BLOCKADE", "MILITARY MUTINY", "PALACE COUP", "VETERAN LAND CRISIS", "GENERAL FALLEN") {
					world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, nLine))
				}
			}
		} else {
			for _, nLine := range allNotes {
				if strings.Contains(nLine, "NAVAL BLOCKADE") && strings.Contains(nLine, player.ShortName) {
					summary.PlayerNotes = append(summary.PlayerNotes, nLine)
					continue
				}
				if containsAny(nLine, "SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "EARTHQUAKE", "RELIGIOUS DISCORD", "RELIGIOUS STRIFE", "NAVAL BLOCKADE", "MILITARY MUTINY", "PALACE COUP") {
					summary.WorldNews = append(summary.WorldNews, fmt.Sprintf("[%s] %s", nation.ShortName, nLine))
				}
			}
		}

		if nation.TotalPopulation() < 120.0 || nation.Provinces <= 0 {
			world.DissolveNation(nid)
			msg := fmt.Sprintf("%s has fractured into unruled villages and passed from the roll of great powers!", nation.Name)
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

	// 7. Armies on the road: those marching out draw nearer, those whose campaigns ended this
	// year turn for home, and those marching home arrive (see marches.go).
	summary.PlayerNotes = append(summary.PlayerNotes, world.advanceMarches(campaignsAtStart)...)

	// A reign without end must not make a save without end.
	if extra := len(world.Chronicle) - maxChronicle; extra > 0 {
		world.Chronicle = slices.Delete(world.Chronicle, 0, extra)
	}

	world.Year++
	if !world.EndlessMode && world.Year > world.MaxYears {
		world.GameOver = true
	}
	return summary
}

// ---------------------------------------------------------------------------
// Save / Load JSON using Go 1.27's encoding/json/v2 & encoding/json/jsontext
// ---------------------------------------------------------------------------

// maxChronicle is the most lines the chronicle keeps, many times what a reign of fifty years writes.
const maxChronicle = 2000

// EncodeWorld turns a world into deterministic, indented JSON using Go 1.27's encoding/json/v2.
func EncodeWorld(world *WorldState) ([]byte, error) {
	return json.Marshal(world, json.Deterministic(true), jsontext.WithIndent("  "))
}

// SaveWorld writes a world to a JSON file.
func SaveWorld(world *WorldState, path string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	// Written beside the old save and then moved over it, so that a failure cannot destroy it.
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name()) // does nothing once the file has been moved
	data, err := EncodeWorld(world)
	if err == nil {
		_, err = f.Write(data)
	}
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err := os.Chmod(f.Name(), 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

// LoadWorld reads a world from a JSON file (including legacy Python saves).
func LoadWorld(path string) (*WorldState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return DecodeWorld(data)
}

// DecodeWorld turns saved JSON back into a world, ready to play.
func DecodeWorld(data []byte) (*WorldState, error) {
	var world WorldState
	if err := json.Unmarshal(data, &world); err != nil {
		return nil, err
	}
	if world.PlayerID == "" || len(world.Nations) == 0 {
		return nil, fmt.Errorf("invalid save file: missing player_id or nations")
	}
	world.Normalize()
	if world.Nations[world.PlayerID] == nil {
		return nil, fmt.Errorf("invalid save file: unknown player_id %q", world.PlayerID)
	}
	world.shortenOldMarches()
	return &world, nil
}
