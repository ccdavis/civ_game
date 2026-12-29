package game

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// PatronageCosts maps technology patronage levels to annual coin expenditure.
var PatronageCosts = map[string]float64{
	"none":     0.0,
	"modest":   16.0,
	"generous": 38.0,
}

// GreerBreakdown details Production (P) and Maintenance (Mp) drivers.
type GreerBreakdown struct {
	Production           float64
	Maintenance          float64
	Surplus              float64
	OutAgrarian          float64
	OutCraft             float64
	OutCapital           float64
	OutTrade             float64
	StabMult             float64
	MaintBase            float64
	MaintComplexity      float64
	MaintMilitary        float64
	DepletionOverheadPct float64
}

// GrainBalance details annual grain supply, demand, and net balance.
type GrainBalance struct {
	Harvest          float64
	TradeInflow      float64
	TradePactsGrain  float64
	Fisheries        float64
	PopNeed          float64
	ArmyNeed         float64
	PrisonerNeed     float64
	TotalNeed        float64
	WarDisruptionPct float64
	Net              float64
}

func computeWarDisruption(nation *Nation, world *WorldState) (float64, int) {
	doc := Doctrines[nation.DoctrineID]
	activeWars := len(world.EnemiesOf(nation.ID))
	activeCampaigns := 0
	deployedTroops := 0
	forageHarass := 0.0
	for _, c := range world.Campaigns {
		if c.AttackerID == nation.ID || c.DefenderID == nation.ID {
			activeCampaigns++
		}
		if c.AttackerID == nation.ID {
			deployedTroops += c.TroopsCommitted
		}
		if c.DefenderID == nation.ID && c.MarchYearsLeft == 0 &&
			(c.SupplyMode == "forage" || (c.SupplyLevel > 0 && c.SupplyLevel < 55.0)) {
			forageHarass += 0.035
		}
	}
	militiaHarvestHit := 0.0
	if deployedTroops > 0 && doc.StandingRatio < 0.6 {
		militiaHarvestHit = math.Min(
			0.16,
			(float64(deployedTroops)/math.Max(1.0, nation.Smallholders*1000.0))*(1.0-doc.StandingRatio)*0.45,
		)
	}
	emergencyMilitiaHit := 0.0
	if nation.MilitiaInitialThisYear > 0 {
		totalFreeBefore := nation.FreePopulation() + float64(nation.MilitiaInitialThisYear)/1000.0
		emergencyMilitiaHit = math.Min(0.22, (float64(nation.MilitiaInitialThisYear)/math.Max(1.0, totalFreeBefore*1000.0))*0.65)
	}
	capDisrupt := 0.28
	if emergencyMilitiaHit > 0 {
		capDisrupt = 0.38
	}
	warDisruption := math.Min(capDisrupt, float64(activeWars)*0.045+float64(activeCampaigns)*0.03+militiaHarvestHit+emergencyMilitiaHit+forageHarass)
	return warDisruption, deployedTroops
}

// TradeEndowmentBonuses computes complementary resource bonuses from active trade partners.
// Iterates NationOrder for strict determinism.
func TradeEndowmentBonuses(nation *Nation, world *WorldState) (extraGrain, extraCoin float64, hasTimberPartner, hasOrePartner bool) {
	if world == nil || nation == nil {
		return 0, 0, false, false
	}
	for _, pid := range NationOrder {
		if pid == nation.ID || !world.HasTradePact(nation.ID, pid) {
			continue
		}
		partner := world.Nations[pid]
		if partner == nil || !partner.Alive {
			continue
		}
		if partner.Greer.SoilFertility >= 82.0 {
			if nation.IsCoastal && partner.IsCoastal {
				extraGrain += 7.0
			} else {
				extraGrain += 4.5
			}
		}
		if partner.Greer.Forests >= 80.0 {
			hasTimberPartner = true
			extraCoin += 4.0
		}
		if partner.Greer.MineReserves >= 80.0 {
			hasOrePartner = true
			extraCoin += 8.0
		}
	}
	return extraGrain, extraCoin, hasTimberPartner, hasOrePartner
}

func effectiveWeather(weatherMult, canals float64) float64 {
	if weatherMult < 0.98 {
		return weatherMult + (0.98-weatherMult)*math.Min(0.45, canals*0.016)
	}
	return weatherMult
}

func computeTradePactGrain(nation *Nation, world *WorldState, g GreerState) float64 {
	if world == nil || nation == nil {
		return 0
	}
	severity, _ := NavalBlockadeSeverity(nation, world)
	roadBonus := math.Min(0.26, g.Roads*0.009)
	perPartnerBase := 7.0
	if nation.IsCoastal {
		perPartnerBase = 15.0
	}
	totalGrain := 0.0
	for _, pid := range NationOrder {
		if pid == nation.ID || !world.HasTradePact(nation.ID, pid) {
			continue
		}
		partner := world.Nations[pid]
		if partner == nil || !partner.Alive {
			continue
		}
		amt := perPartnerBase
		if !nation.IsIsland && !partner.IsIsland {
			amt *= 1.0 + roadBonus*0.6
		}
		extra := 0.0
		if partner.Greer.SoilFertility >= 82.0 {
			if nation.IsCoastal && partner.IsCoastal {
				extra = 7.0
			} else {
				extra = 4.5
			}
		}
		partnerGrain := amt + extra
		if severity > 0 {
			if nation.IsIsland || partner.IsIsland {
				partnerGrain *= 1.0 - severity
			} else {
				partnerGrain *= 1.0 - severity*0.25
			}
		}
		totalGrain += partnerGrain
	}
	return totalGrain * nation.CoinPurity
}

func computeTradeCoinDetailed(nation *Nation, world *WorldState, g GreerState) (tradeCoin, lostTradeCoin float64) {
	if world == nil || nation == nil {
		return 0, 0
	}
	severity, _ := NavalBlockadeSeverity(nation, world)
	roadBonus := math.Min(0.26, g.Roads*0.009)
	harborBonus := math.Min(0.24, g.Harbors*0.008)
	perCoinBase := 22.0 + nation.UrbanFree*0.30
	for _, pid := range NationOrder {
		if pid == nation.ID || !world.HasTradePact(nation.ID, pid) {
			continue
		}
		partner := world.Nations[pid]
		if partner == nil || !partner.Alive {
			continue
		}
		amt := perCoinBase
		if !nation.IsIsland && !partner.IsIsland {
			amt *= 1.0 + roadBonus*0.6
		}
		extra := 0.0
		if partner.Greer.Forests >= 80.0 {
			extra += 4.0
		}
		if partner.Greer.MineReserves >= 80.0 {
			extra += 8.0
		}
		full := (amt + extra) * nation.CoinPurity * (1.0 + harborBonus)
		mult := 1.0
		if severity > 0 {
			if nation.IsIsland || partner.IsIsland {
				mult = 1.0 - severity
			} else if nation.IsCoastal {
				mult = 1.0 - severity*0.40
			}
		}
		tradeCoin += full * mult
		lostTradeCoin += full * (1.0 - mult)
	}
	if nation.IsCoastal {
		if portCount := world.ProvinceCountsByKind(nation.ID)["port"]; portCount > 0 {
			fullPort := float64(portCount) * 3.0 * nation.CoinPurity * (1.0 + harborBonus)
			mult := 1.0
			if severity > 0 {
				if nation.IsIsland {
					mult = 1.0 - severity
				} else {
					mult = 1.0 - severity*0.40
				}
			}
			tradeCoin += fullPort * mult
			lostTradeCoin += fullPort * (1.0 - mult)
		}
	}
	return tradeCoin, lostTradeCoin
}

func computeTradeCoin(nation *Nation, world *WorldState, g GreerState) float64 {
	tc, _ := computeTradeCoinDetailed(nation, world, g)
	return tc
}

// EstimateGreerBreakdown returns a detailed breakdown of Greer Production (P) and Maintenance (Mp).
// Pass warDisruption < 0 to auto-compute from current wars/campaigns.
func EstimateGreerBreakdown(nation *Nation, world *WorldState, weatherMult float64, warDisruption float64) GreerBreakdown {
	g := nation.Greer
	g.SyncWorks(nation.ID)
	t := nation.Tech
	doc := Doctrines[nation.DoctrineID]
	if warDisruption < 0 {
		warDisruption, _ = computeWarDisruption(nation, world)
	}

	soilFactor := math.Pow(g.SoilFertility/85.0, 0.75)
	forestFactor := math.Pow(g.Forests/80.0, 0.45)
	mineFactor := 0.65 + 0.35*math.Pow(g.MineReserves/80.0, 0.6)

	farmLabor := nation.Smallholders*0.95 + nation.Slaves*(0.78+0.30*nation.EstateShare)
	urbanLabor := nation.UrbanFree * (1.15 + 0.18*float64(t.Mechanics))
	capProductivity := math.Pow(g.Capital, 0.70) * 1.45

	techMult := 1.0 + float64(t.Agronomy)*0.06 + float64(t.Mechanics)*0.055 + float64(t.Civic)*0.04
	tradePartners := float64(len(world.TradePartnersOf(nation.ID)))
	tradeBonus := tradePartners * (2.6 + nation.Monetization*3.0) * nation.CoinPurity
	provinceScale := 0.55 + float64(nation.Provinces)*0.12

	stabMult := 0.72 + 0.28*(nation.Stability/80.0)
	disruptMult := math.Max(0.55, 1.0-warDisruption)
	outMult := techMult * stabMult * disruptMult

	effWeather := effectiveWeather(weatherMult, g.Canals)
	indMult := 1.0 + float64(nation.Industriousness-6)*0.025
	rawAgrarian := (farmLabor * 0.31) * soilFactor * effWeather
	rawCraft := (urbanLabor * 0.34) * forestFactor * mineFactor * (0.85 + 0.28*nation.Monetization) * indMult
	rawCapital := capProductivity * provinceScale

	production := (rawAgrarian + rawCraft + rawCapital + tradeBonus) * outMult

	nonAqCapital := math.Max(0.0, g.Capital-g.Aqueducts)
	baseCapMaint := nonAqCapital*0.70 + g.Aqueducts*0.96
	complexityDrag := math.Pow(math.Max(0.0, g.Capital-64.0), 1.24) * 0.25
	_, _, mountedGreer := MountedUpkeep(nation)
	milMaint := (float64(nation.StandingTroops)/1000.0)*(0.40+doc.StandingRatio*0.55) +
		float64(nation.Fleet)*0.11 +
		nation.Fortifications*0.08 +
		mountedGreer
	_, _, hasTimberPartner, hasOrePartner := TradeEndowmentBonuses(nation, world)
	forestScarcity := math.Max(0.0, (55.0-g.Forests)*0.004)
	if hasTimberPartner {
		forestScarcity *= 0.5
	}
	mineScarcity := math.Max(0.0, (45.0-g.MineReserves)*0.003)
	if hasOrePartner {
		mineScarcity *= 0.5
	}
	depletionOverhead := 1.0 + forestScarcity + mineScarcity
	maintEfficiency := math.Max(0.80, 1.0-float64(t.Civic)*0.03-float64(t.Mechanics)*0.02)
	maintMult := depletionOverhead * maintEfficiency

	maintenance := math.Max(0.0, (baseCapMaint+complexityDrag+milMaint)*maintMult-nation.RepairFund)
	return GreerBreakdown{
		Production:           RoundTo(production, 2),
		Maintenance:          RoundTo(maintenance, 2),
		Surplus:              RoundTo(production-maintenance, 2),
		OutAgrarian:          RoundTo(rawAgrarian*outMult, 1),
		OutCraft:             RoundTo(rawCraft*outMult, 1),
		OutCapital:           RoundTo(rawCapital*outMult, 1),
		OutTrade:             RoundTo(tradeBonus*outMult, 1),
		StabMult:             RoundTo(stabMult, 2),
		MaintBase:            RoundTo(baseCapMaint*maintMult, 1),
		MaintComplexity:      RoundTo(complexityDrag*maintMult, 1),
		MaintMilitary:        RoundTo(milMaint*maintMult, 1),
		DepletionOverheadPct: RoundTo((depletionOverhead-1.0)*100.0, 1),
	}
}

// CalculateProductionAndMaintenance computes Greer's Production (P) and Maintenance Requirements (Mp).
func CalculateProductionAndMaintenance(nation *Nation, world *WorldState, weatherMult, warDisruption float64) (float64, float64) {
	bd := EstimateGreerBreakdown(nation, world, weatherMult, warDisruption)
	return bd.Production, bd.Maintenance
}

// EstimateGrainBalance computes a transparent breakdown of annual grain supply, demand, and net balance.
// Pass warDisruption < 0 to auto-compute from current wars/campaigns.
func EstimateGrainBalance(nation *Nation, world *WorldState, weatherMult float64, warDisruption float64) GrainBalance {
	g := nation.Greer
	g.SyncWorks(nation.ID)
	p := nation.Policy
	t := nation.Tech
	doc := Doctrines[nation.DoctrineID]

	calcDisruption, _ := computeWarDisruption(nation, world)
	if warDisruption < 0 {
		warDisruption = calcDisruption
	}

	fallowMult := 1.0
	if p.LandPolicy == "fallow_restoration" {
		fallowMult = 0.88
	}
	estateYieldMult := 1.0 + nation.EstateShare*0.16
	canalYield := 1.0 + math.Min(0.22, g.Canals*0.008)
	effWeather := effectiveWeather(weatherMult, g.Canals)
	grainHarvest := (nation.Smallholders*1.65 + nation.Slaves*(1.45+0.45*nation.EstateShare)) *
		(g.SoilFertility / 82.0) *
		(1.0 + float64(t.Agronomy)*0.085) *
		canalYield *
		effWeather *
		fallowMult *
		estateYieldMult *
		(1.0 - warDisruption*0.8)

	blockadeSev, _ := NavalBlockadeSeverity(nation, world)
	tradeGrainInflow := computeTradePactGrain(nation, world, g)
	coastalFisheries := 0.0
	if nation.IsCoastal {
		portCount := world.ProvinceCountsByKind(nation.ID)["port"]
		coastalFisheries = (6.0 + float64(portCount)*1.8) * (1.0 - blockadeSev*0.85)
	}
	totalTradeInflow := tradeGrainInflow + coastalFisheries

	campGrain, _ := campaignFieldUpkeep(nation.ID, world)
	_, mountedGrain, _ := MountedUpkeep(nation)
	armyGrain := (float64(nation.StandingTroops)/1000.0)*doc.UpkeepGrainPerK + campGrain + mountedGrain
	popGrainNeed := nation.TotalPopulation() * 0.88
	_, prisonerGrain := nation.PrisonerUpkeep()
	totalNeed := popGrainNeed + armyGrain + prisonerGrain
	net := grainHarvest + totalTradeInflow - totalNeed

	return GrainBalance{
		Harvest:          RoundTo(grainHarvest, 1),
		TradeInflow:      RoundTo(totalTradeInflow, 1),
		TradePactsGrain:  RoundTo(tradeGrainInflow, 1),
		Fisheries:        RoundTo(coastalFisheries, 1),
		PopNeed:          RoundTo(popGrainNeed, 1),
		ArmyNeed:         RoundTo(armyGrain, 1),
		PrisonerNeed:     RoundTo(prisonerGrain, 1),
		TotalNeed:        RoundTo(totalNeed, 1),
		WarDisruptionPct: RoundTo(warDisruption*80.0, 1),
		Net:              RoundTo(net, 1),
	}
}

// patronageCost is what a realm pays its scholars this year: nothing when they have no field of study
// set, or have learned all there is in it, since the coin would buy no progress.
func patronageCost(nation *Nation) float64 {
	t := nation.Tech
	if level, _ := techFieldPointers(&t, t.Focus); level == nil || *level >= 5 {
		return 0
	}
	if cost, ok := PatronageCosts[nation.Policy.TechPatronage]; ok {
		return cost
	}
	return PatronageCosts["modest"]
}

// reformInstalment is the yearly cost of a military reform under way: what is left of its price after
// the quarter paid at the start, spread over its years.
func reformInstalment(nation *Nation) float64 {
	if nation.ReformTargetID == nil || nation.ReformYearsLeft <= 0 {
		return 0
	}
	doc := Doctrines[*nation.ReformTargetID]
	return doc.ReformCostCoin * (1 - reformUpfront) / float64(max(1, doc.ReformYears))
}

// settleTribute returns what a tributary pays this year: the sum agreed, or all it has if that is
// less. The payer and its overlord balance their books one after the other, and whichever comes
// first settles the figure for both, so that no coin is made or lost on the way.
func (w *WorldState) settleTribute(tribID string, due, means float64) float64 {
	if w.tributePaid == nil || w.tributeYear != w.Year {
		w.tributePaid, w.tributeYear = make(map[string]float64), w.Year
	}
	if paid, ok := w.tributePaid[tribID]; ok {
		return paid
	}
	paid := math.Min(due, math.Max(0.0, means))
	w.tributePaid[tribID] = paid
	return paid
}

// EstimateArmyCoinBudget estimates annual coin available for army upkeep at >= moderate tax baseline.
func EstimateArmyCoinBudget(nation *Nation, world *WorldState) float64 {
	g := nation.Greer
	g.SyncWorks(nation.ID)
	p := nation.Policy
	t := nation.Tech

	taxRates := map[string]float64{"low": 0.72, "moderate": 1.00, "heavy": 1.28, "punitive": 1.52}
	taxMult, ok := taxRates[p.TaxLevel]
	if !ok {
		taxMult = 1.0
	}
	effTax := math.Max(1.0, taxMult)

	roadBonus := math.Min(0.26, g.Roads*0.009)
	harborBonus := math.Min(0.24, g.Harbors*0.008)
	indMult := 1.0 + float64(nation.Industriousness-6)*0.025

	ruralCoin := nation.Smallholders * 0.65 * (0.25 + 0.75*nation.Monetization) * (1.0 + roadBonus)
	urbanCoin := nation.UrbanFree * (1.75 + 0.22*float64(t.Mechanics)) * (0.45 + 0.55*nation.Monetization) * indMult * (1.0 + harborBonus)
	estateCoin := nation.Slaves * nation.EstateShare * 1.15 * (0.35 + 0.65*nation.Monetization)
	mineCoin := (g.MineReserves/75.0)*42.0*(0.5+0.5*nation.Monetization)*(1.0+roadBonus) +
		float64(world.ProvinceCountsByKind(nation.ID)["mining"])*3.5
	tradeCoin := 0.0
	tributeIn, tributeOut := 0.0, 0.0
	if world != nil {
		tradeCoin = computeTradeCoin(nation, world, g)
		for _, tribID := range NationOrder {
			info, ok := world.Tributes[tribID]
			if !ok {
				continue
			}
			if info.Overlord == nation.ID && world.Nations[tribID] != nil && world.Nations[tribID].Alive && !world.AtWar(tribID, nation.ID) {
				tributeIn += info.Amount
			} else if tribID == nation.ID && world.Nations[info.Overlord] != nil && world.Nations[info.Overlord].Alive && !world.AtWar(tribID, info.Overlord) {
				tributeOut += info.Amount
			}
		}
	}
	grossCoin := (ruralCoin+urbanCoin+estateCoin+mineCoin)*effTax*(0.85+0.15*nation.CoinPurity) + tradeCoin + tributeIn

	fleetCoin := float64(nation.Fleet) * 0.70
	capStanceMult := 1.0
	if p.CapitalStance == "expand" {
		capStanceMult = 1.25
	} else if p.CapitalStance == "retrench" {
		capStanceMult = 0.72
	}
	nonAqCapital := math.Max(0.0, g.Capital-g.Aqueducts)
	capitalCoin := (nonAqCapital*0.44 + g.Aqueducts*0.68) * capStanceMult
	patronageCoin := patronageCost(nation)
	reformCoin := reformInstalment(nation)
	prisonerCoin, _ := nation.PrisonerUpkeep()
	_, campCoin := campaignFieldUpkeep(nation.ID, world)
	mountedCoin, _, _ := MountedUpkeep(nation)
	return grossCoin - (fleetCoin + capitalCoin + patronageCoin + reformCoin + prisonerCoin + tributeOut + campCoin + mountedCoin)
}

// SustainableTroops returns the maximum standing army size the nation can sustain given manpower, grain, and coin.
func (n *Nation) SustainableTroops(world *WorldState) int {
	doc := Doctrines[n.DoctrineID]
	maxPool := n.MaxLevyPool(doc)
	if world == nil {
		return maxPool
	}
	gb := EstimateGrainBalance(n, world, 1.0, 0.0)
	_, mountedGrain, _ := MountedUpkeep(n)
	grainBuf := math.Min(15.0, n.GrainStores*0.05)
	availGrain := gb.Harvest + gb.TradeInflow - gb.PopNeed - gb.PrisonerNeed - mountedGrain + grainBuf
	grainCap := 0
	if availGrain > 0 && doc.UpkeepGrainPerK > 0 {
		grainCap = int((availGrain / doc.UpkeepGrainPerK) * 1000.0)
	}
	coinBuf := math.Min(25.0, n.Treasury*0.05)
	availCoin := EstimateArmyCoinBudget(n, world) + coinBuf
	coinCap := 0
	if availCoin > 0 && doc.UpkeepCoinPerK > 0 {
		coinCap = int((availCoin / doc.UpkeepCoinPerK) * 1000.0)
	}
	return max(0, min(maxPool, min(grainCap, coinCap)))
}

// RunAnnualEconomy executes one year of Greer resource/capital flows, agriculture, coin, society, and tech.
func RunAnnualEconomy(nation *Nation, world *WorldState, rng *RNG, weatherMult float64, weatherName string) []string {
	var notes []string
	if !nation.Alive {
		return notes
	}
	if weatherName == "" {
		weatherName = "Normal"
	}

	nation.LastWeather = weatherName
	g := &nation.Greer
	g.SyncWorks(nation.ID)
	p := &nation.Policy
	t := &nation.Tech
	doc := Doctrines[nation.DoctrineID]

	activeWars := len(world.EnemiesOf(nation.ID))
	warDisruption, deployedTroops := computeWarDisruption(nation, world)

	// 1. ECOLOGICAL DEPLETION & REGENERATION
	estateErosion := nation.EstateShare * 2.4
	popPressure := (nation.TotalPopulation() / math.Max(1.0, float64(nation.Provinces)*42.0)) * 1.45
	punitiveDrain := 0.0
	if p.TaxLevel == "punitive" {
		punitiveDrain = 0.6
	}
	soilDrain := estateErosion + popPressure + punitiveDrain
	soilRegen := 1.85 + float64(t.Agronomy)*0.38 + (g.VirginLand/100.0)*1.15 +
		float64(world.ProvinceCountsByKind(nation.ID)["breadbasket"])*0.25
	switch p.LandPolicy {
	case "fallow_restoration":
		soilRegen += 2.2
		soilDrain *= 0.72
	case "favor_smallholders":
		soilRegen += 0.6
		soilDrain *= 0.90
	case "favor_estates":
		soilDrain *= 1.18
	}
	g.SoilFertility = Clamp(g.SoilFertility+soilRegen-soilDrain, 15.0, 120.0)

	if soilDrain > soilRegen*0.85 && g.VirginLand > 0 {
		g.VirginLand = Clamp(g.VirginLand-(soilDrain-soilRegen*0.7)*0.55, 0.0, 100.0)
	}

	wearResources(nation, world, activeWars)

	// 2. GREER PRODUCTION vs MAINTENANCE & CATABOLIC COLLAPSE LOOP
	prod, maint := CalculateProductionAndMaintenance(nation, world, weatherMult, warDisruption)
	surplus := prod - maint
	nation.RepairFund = 0 // spent
	g.LastProduction = prod
	g.LastMaintenance = maint
	g.LastSurplus = RoundTo(surplus, 2)

	avgEco := 0.45*g.SoilFertility + 0.30*g.Forests + 0.25*g.MineReserves

	if surplus >= 0 {
		g.CrisisStreak = 0
		g.CrisisType = "none"
		if surplus < maint*thinMargin {
			g.CollapseStage = max(0, min(g.CollapseStage, 1))
			if g.CollapseStage == 0 {
				g.CollapseStage = 1
			}
		} else if g.CollapseStage > 0 && surplus > maint*comfortableMargin {
			g.CollapseStage--
		}

		change := worksChange(*g, p.CapitalStance, surplus, maint)
		actual := applyWorksChange(g, nation.ID, p.WorksFocus, change)
		switch {
		case p.CapitalStance == "expand" && actual > 0:
			nation.Prestige = Clamp(nation.Prestige+0.8, 0.0, 100.0)
		case p.CapitalStance == "retrench":
			g.Waste += math.Max(0.0, -actual) * 0.5
			nation.Prestige = Clamp(nation.Prestige-0.9, 0.0, 100.0)
			notes = append(notes, "As ordered, some of the public works were let go, easing the burden of upkeep.")
		default:
			g.Waste = math.Max(0.0, g.Waste-math.Max(0.0, actual)) // ruins mended
		}
	} else {
		deficit := math.Abs(surplus)
		g.CrisisStreak++
		isDepletion := avgEco < 56.0 || g.CrisisStreak >= 2

		if !isDepletion {
			g.CrisisType = "maintenance"
			g.CollapseStage = max(g.CollapseStage, 2)
			decay := math.Min(g.Capital*0.10, math.Max(2.2, deficit*0.55))
			if p.CapitalStance == "retrench" {
				decay = math.Max(decay*0.75, -worksChange(*g, "retrench", surplus, maint)) // never less than was meant to go
				applyWorksChange(g, nation.ID, p.WorksFocus, -decay)
			} else {
				g.Capital = Clamp(g.Capital-decay, 12.0, 160.0)
				g.SyncWorks(nation.ID)
			}
			g.Waste += decay
			nation.Stability = Clamp(nation.Stability-3.5, 0.0, 100.0)
			nation.Fortifications = Clamp(nation.Fortifications-2.0, 10.0, 100.0)
			notes = append(notes, fmt.Sprintf(
				"MAINTENANCE CRISIS: Output (%.1f) fell short of maintenance (%.1f); %.1f of roads, canals, and public works decayed into ruin.",
				prod, maint, decay,
			))
		} else {
			g.CrisisType = "depletion"
			if g.CollapseStage < 3 {
				g.CollapseStage = 3
			} else if g.CrisisStreak >= 3 && g.CollapseStage < 5 {
				g.CollapseStage++
			}

			stepLoss := math.Min(g.Capital*0.15, math.Max(3.5, deficit*0.78))
			stabHit := 6.5
			if p.CapitalStance == "retrench" {
				stepLoss = math.Max(stepLoss*0.80, -worksChange(*g, "retrench", surplus, maint))
				stabHit = 3.5
				applyWorksChange(g, nation.ID, p.WorksFocus, -stepLoss)
			} else {
				g.Capital = Clamp(g.Capital-stepLoss, 12.0, 160.0)
				g.SyncWorks(nation.ID)
			}
			g.Waste += stepLoss
			nation.Stability = Clamp(nation.Stability-stabHit, 0.0, 100.0)
			nation.Fortifications = Clamp(nation.Fortifications-3.5, 10.0, 100.0)
			nation.Prestige = Clamp(nation.Prestige-2.5, 0.0, 100.0)
			infraOwner := "your infrastructure"
			if nation.ID != world.PlayerID {
				infraOwner = nation.ShortName + "'s infrastructure"
			}
			notes = append(notes, fmt.Sprintf(
				"SEVERE DECLINE (Stage %d): Depleted lands can no longer sustain %s (Output %.1f < Maint %.1f); %.1f of infrastructure fell into ruin!",
				g.CollapseStage, infraOwner, prod, maint, stepLoss,
			))
		}
	}

	// 3. AGRICULTURE & GRAIN BALANCE
	grainEst := EstimateGrainBalance(nation, world, weatherMult, warDisruption)
	grainNet := grainEst.Harvest + grainEst.TradeInflow - grainEst.TotalNeed

	// 4. MONETIZED TREASURY, TAXES, COIN DEBASEMENT & UPKEEP
	taxRates := map[string]float64{"low": 0.72, "moderate": 1.00, "heavy": 1.28, "punitive": 1.52}
	taxMult, ok := taxRates[p.TaxLevel]
	if !ok {
		taxMult = 1.0
	}

	roadBonus := math.Min(0.26, g.Roads*0.009)
	harborBonus := math.Min(0.24, g.Harbors*0.008)
	indMult := 1.0 + float64(nation.Industriousness-6)*0.025

	ruralCoin := nation.Smallholders * 0.65 * (0.25 + 0.75*nation.Monetization) * (1.0 + roadBonus)
	urbanCoin := nation.UrbanFree * (1.75 + 0.22*float64(t.Mechanics)) * (0.45 + 0.55*nation.Monetization) * indMult * (1.0 + harborBonus)
	estateCoin := nation.Slaves * nation.EstateShare * 1.15 * (0.35 + 0.65*nation.Monetization)
	mineCoin := (g.MineReserves/75.0)*42.0*(0.5+0.5*nation.Monetization)*(1.0+roadBonus) +
		float64(world.ProvinceCountsByKind(nation.ID)["mining"])*3.5
	tradeCoin, lostTradeCoin := computeTradeCoinDetailed(nation, world, *g)
	blockadeSev, blockaderID := NavalBlockadeSeverity(nation, world)
	if blockadeSev > 0 && blockaderID != "" {
		if blockader := world.Nations[blockaderID]; blockader != nil && blockader.Alive {
			prizeCoin := RoundTo(lostTradeCoin*0.30, 1)
			if prizeCoin >= 3.0 {
				blockader.Treasury += prizeCoin
			}
			if blockadeSev >= 0.15 {
				if prizeCoin >= 3.0 {
					notes = append(notes, fmt.Sprintf(
						"NAVAL BLOCKADE: Warships of %s harassed %s's ports and sea lanes (%.0f%% blockade), cutting maritime trade and seizing %.0f %s in merchant prizes.",
						blockader.ShortName, nation.ShortName, blockadeSev*100, prizeCoin, blockader.CurrencyName,
					))
				} else {
					notes = append(notes, fmt.Sprintf(
						"NAVAL BLOCKADE: Warships of %s harassed %s's ports and sea lanes (%.0f%% blockade), choking maritime trade and fisheries.",
						blockader.ShortName, nation.ShortName, blockadeSev*100,
					))
				}
			}
		}
	}

	domesticGrossCoin := (ruralCoin+urbanCoin+estateCoin+mineCoin)*taxMult*(0.85+0.15*nation.CoinPurity) + tradeCoin

	// Tribute flows (iterate sorted keys for determinism)
	tributeIn := 0.0
	tributeOut := 0.0
	tribIDs := make([]string, 0, len(world.Tributes))
	for tid := range world.Tributes {
		tribIDs = append(tribIDs, tid)
	}
	slices.Sort(tribIDs)
	for _, tribID := range tribIDs {
		info := world.Tributes[tribID]
		overlordID := info.Overlord
		if world.Nations[tribID] == nil || !world.Nations[tribID].Alive ||
			world.Nations[overlordID] == nil || !world.Nations[overlordID].Alive ||
			world.AtWar(tribID, overlordID) {
			delete(world.Tributes, tribID)
			continue
		}
		if overlordID == nation.ID {
			tributeIn += world.settleTribute(tribID, info.Amount, world.Nations[tribID].Treasury)
		} else if tribID == nation.ID {
			tributeOut += world.settleTribute(tribID, info.Amount, nation.Treasury+domesticGrossCoin)
		}
	}

	grossCoin := domesticGrossCoin + tributeIn

	// Coinage policy
	debaseBonus, recoinCoin := 0.0, 0.0
	switch p.CoinPolicy {
	case "mild_debase":
		debaseBonus = math.Max(0.0, domesticGrossCoin) * 0.18
		nation.CoinPurity = Clamp(nation.CoinPurity-0.04, 0.40, 1.00)
		nation.Stability = Clamp(nation.Stability-1.2, 0.0, 100.0)
		notes = append(notes, fmt.Sprintf("Mild coin debasement raised %.0f %s (purity now %.0f%%).", debaseBonus, nation.CurrencyName, nation.CoinPurity*100))
	case "heavy_debase":
		debaseBonus = math.Max(0.0, domesticGrossCoin) * 0.36
		nation.CoinPurity = Clamp(nation.CoinPurity-0.09, 0.40, 1.00)
		nation.Stability = Clamp(nation.Stability-3.5, 0.0, 100.0)
		notes = append(notes, fmt.Sprintf("Heavy coin debasement flooded the markets with base metal (+%.0f, purity %.0f%%), provoking anger among merchants.", debaseBonus, nation.CoinPurity*100))
	default:
		if nation.CoinPurity < 0.98 {
			recoinCost := 18.0
			if nation.Treasury > recoinCost*2 {
				recoinCoin = recoinCost
				nation.CoinPurity = Clamp(nation.CoinPurity+0.03, 0.40, 1.00)
			}
		}
	}

	// Expenditures
	_, campCoin := campaignFieldUpkeep(nation.ID, world)
	mountedCoin, _, _ := MountedUpkeep(nation)
	armyCoin := (float64(nation.StandingTroops)/1000.0)*doc.UpkeepCoinPerK + campCoin + mountedCoin
	fleetCoin := float64(nation.Fleet) * 0.70
	capStanceMult := 1.0
	if p.CapitalStance == "expand" {
		capStanceMult = 1.25
	} else if p.CapitalStance == "retrench" {
		capStanceMult = 0.72
	}
	nonAqCapital := math.Max(0.0, g.Capital-g.Aqueducts)
	capitalCoin := (nonAqCapital*0.44 + g.Aqueducts*0.68) * capStanceMult
	patronageCoin := patronageCost(nation)

	reformCoin := reformInstalment(nation)

	prisonerCoin, prisonerGrain := nation.PrisonerUpkeep()
	if prisonerCoin >= 2.0 || prisonerGrain >= 0.5 {
		heldMil, heldCiv := nation.HeldPrisonerCounts()
		if heldMil > 0 || heldCiv > 0.01 {
			notes = append(notes, fmt.Sprintf(
				"Prisoner camp upkeep: guarding and feeding %s soldiers and %.1fk civilians cost %.0f %s and %.1fk grain.",
				FormatComma(heldMil), heldCiv, prisonerCoin, nation.CurrencyName, prisonerGrain,
			))
		}
	}

	totalExpenses := armyCoin + fleetCoin + capitalCoin + patronageCoin + reformCoin + prisonerCoin + tributeOut + recoinCoin
	coinNet := grossCoin + debaseBonus - totalExpenses
	nation.Treasury += coinNet

	// Emergency grain import using this year's coin
	if grainNet < 0 && (nation.GrainStores+grainNet) < 15.0 {
		partners := world.TradePartnersOf(nation.ID)
		if (len(partners) > 0 || nation.IsCoastal) && nation.Treasury > 15.0 {
			needed := math.Min(75.0, math.Abs(grainNet)+15.0-math.Max(0.0, nation.GrainStores))
			if nation.IsIsland && blockadeSev >= 0.55 {
				needed = math.Min(needed, 25.0)
			}
			importPrice := (1.8 / math.Max(0.55, nation.CoinPurity)) * (1.0 + blockadeSev*1.10)
			canBuy := math.Min(needed, (nation.Treasury*0.70)/importPrice)
			if canBuy > 2.0 {
				cost := canBuy * importPrice
				nation.Treasury -= cost
				coinNet -= cost
				grainNet += canBuy
				notes = append(notes, fmt.Sprintf(
					"Merchants imported %.0fk grain by sea and caravan for %.0f %s to stave off hunger.",
					canBuy, cost, nation.CurrencyName,
				))
			}
		}
	}

	nation.GrainStores += grainNet
	nation.LastGrainNet = RoundTo(grainNet, 1)

	// Excess grain above granary capacity spoils unless trade shipping and harbors carry it to market
	capLimit := nation.GranaryCapacity()
	if nation.GrainStores > capLimit {
		overflow := nation.GrainStores - capLimit
		partners := float64(len(world.TradePartnersOf(nation.ID)))
		exportShare := Clamp(0.12+partners*0.18+(g.Harbors*0.010+g.Roads*0.005), 0.12, 0.78)
		if len(world.EnemiesOf(nation.ID)) > 0 && partners == 0 {
			exportShare *= 0.5
		}
		exported := overflow * exportShare
		spoiled := overflow - exported
		marketSale := exported * nation.Monetization * 1.10 * nation.CoinPurity
		nation.Treasury += marketSale
		coinNet += marketSale
		nation.GrainStores = capLimit
		if spoiled >= 12.0 && nation.ID == world.PlayerID {
			notes = append(notes, fmt.Sprintf(
				"Granary overflow: %.0fk surplus grain spoiled for want of storehouses and shipping (%.0fk sold abroad for %.0f %s).",
				spoiled, exported, marketSale, nation.CurrencyName,
			))
		}
	}

	nation.LastCoinNet = RoundTo(coinNet, 1)

	// Famine check
	famine := false
	famineDeathsK := 0.0
	if nation.GrainStores < 0 {
		famine = true
		shortfall := math.Abs(nation.GrainStores)
		nation.GrainStores = 0.0
		mortality := math.Min(0.11, 0.025+shortfall/math.Max(80.0, nation.TotalPopulation()*2.5))
		lostSmall := nation.Smallholders * (mortality * 0.95)
		lostUrban := nation.UrbanFree * (mortality * 1.15)
		lostSlaves := nation.Slaves * (mortality * 1.10)
		nation.Smallholders -= lostSmall
		nation.UrbanFree -= lostUrban
		nation.Slaves -= lostSlaves
		famineDeathsK = lostSmall + lostUrban + lostSlaves
		nation.ScaleCaptives("", 1.0-mortality)
		world.SyncCaptiveMaps()
		nation.Stability = Clamp(nation.Stability-(6.0+mortality*65.0), 0.0, 100.0)
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest+7.5, 0.0, 100.0)
		notes = append(notes, fmt.Sprintf(
			"FAMINE! With the granaries empty, roughly %.1f%% of the people perished or fled, kindling bitter unrest. (Consult the Food & Grain ledger: import grain, seek Trade Pacts, improve farmlands, or reduce military rations.)",
			mortality*100,
		))
	}

	// Treasury insolvency & mercenary mutiny risk
	insolvent := false
	if nation.Treasury < 0 {
		insolvent = true
		short := math.Abs(nation.Treasury)
		nation.Treasury = 0.0
		nation.Stability = Clamp(nation.Stability-4.5, 0.0, 100.0)
		nation.ArmyTraining = Clamp(nation.ArmyTraining-4.0, 20.0, 100.0)
		if doc.MercenaryReliance >= 0.4 && nation.StandingTroops > 0 {
			deserted := min(nation.StandingTroops, max(100, int(float64(nation.StandingTroops)*0.14)))
			nation.StandingTroops = max(0, nation.StandingTroops-deserted)
			nation.RemoveTroopsProportionally(deserted)
			notes = append(notes, fmt.Sprintf(
				"TREASURY EMPTY! Unpaid mercenaries deserted the standards (%s lost) and pillaged the border towns!",
				FormatComma(deserted),
			))
		} else {
			notes = append(notes, fmt.Sprintf(
				"TREASURY DEFICIT (%.0f %s unpaid): Magistrates and garrisons went unpaid, sapping civic order and readiness.",
				short, nation.CurrencyName,
			))
		}
	}

	// Horses perish or go unshod during famine or treasury insolvency
	if (famine || insolvent) && (nation.FastCavalry > 0 || nation.Chariots > 0) {
		lostCav := 0
		if nation.FastCavalry > 0 {
			lostCav = min(nation.FastCavalry, max(1, int(math.Round(float64(nation.FastCavalry)*0.12))))
			nation.FastCavalry -= lostCav
		}
		lostCh := 0
		if nation.Chariots > 0 {
			lostCh = min(nation.Chariots, max(1, int(math.Round(float64(nation.Chariots)*0.15))))
			nation.Chariots -= lostCh
		}
		world.ReconcileCampaignForces()
		var horseParts []string
		if lostCav > 0 {
			horseParts = append(horseParts, fmt.Sprintf("%s fast horsemen", FormatComma(lostCav)))
		}
		if lostCh > 0 {
			horseParts = append(horseParts, fmt.Sprintf("%d %s", lostCh, Pluralize(lostCh, "war-chariot", "war-chariots")))
		}
		if len(horseParts) > 0 {
			cause := "empty coffers"
			if famine {
				cause = "want of fodder"
			}
			notes = append(notes, fmt.Sprintf(
				"STABLES THINNED: Through %s, mounts perished or went unshod (%s lost).",
				cause, strings.Join(horseParts, " and "),
			))
		}
	}

	// 5. BASIC DEMOGRAPHICS (BIRTHS & DEATHS), SOCIAL DYNAMICS, SLAVERY & MONETIZATION
	freeBirthRate := 0.033
	freeDeathRate := math.Max(0.012, 0.022-float64(t.Philosophy)*0.0015)
	if weatherMult >= 1.05 {
		freeBirthRate += 0.004
	}
	if activeWars > 0 {
		freeBirthRate -= 0.004
		freeDeathRate += 0.004
	}
	if g.CollapseStage >= 3 {
		freeBirthRate -= 0.004
		freeDeathRate += 0.004
	}
	if famine {
		freeBirthRate *= 0.50
	}
	smallBirthBonus := 0.0
	if p.LandPolicy == "favor_smallholders" {
		smallBirthBonus = 0.003
	}
	slaveBirthRate := 0.021
	slaveDeathRate := 0.019
	if p.SlaveryPolicy == "expand_slavery" {
		slaveDeathRate += 0.004
	}
	if famine {
		slaveBirthRate *= 0.45
	}

	cov := AqueductCoverage(nation)
	urbanDeathAdj := 0.0025 - 0.0045*math.Min(1.1, cov)

	birthsSmall := nation.Smallholders * (freeBirthRate + smallBirthBonus)
	deathsSmall := nation.Smallholders * freeDeathRate
	birthsUrban := nation.UrbanFree * (freeBirthRate + 0.002)
	deathsUrban := nation.UrbanFree * math.Max(0.008, freeDeathRate+urbanDeathAdj)
	birthsSlaves := nation.Slaves * slaveBirthRate
	deathsSlaves := nation.Slaves * slaveDeathRate

	if !famine {
		nation.Smallholders = math.Max(4.0, nation.Smallholders+birthsSmall-deathsSmall)
		nation.UrbanFree = math.Max(2.0, nation.UrbanFree+birthsUrban-deathsUrban)
		nation.Slaves = math.Max(0.0, nation.Slaves+birthsSlaves-deathsSlaves)
	}
	totalBirthsK, totalDeathsK := 0.0, famineDeathsK // in a famine, its toll is the whole count
	if !famine {
		totalBirthsK = birthsSmall + birthsUrban + birthsSlaves
		totalDeathsK += deathsSmall + deathsUrban + deathsSlaves
	}

	estateShift := 0.0
	if p.LandPolicy == "favor_estates" {
		estateShift += 0.018
	} else if p.LandPolicy == "favor_smallholders" {
		estateShift -= 0.016
		nation.Stability = Clamp(nation.Stability+0.6, 0.0, 100.0)
	}
	if nation.SlaveRatio() > 0.35 {
		// Flooding the countryside with massive slave labor crowds out free smallholders
		estateShift += 0.012
	}
	// Latifundia encroachment: great slave-worked estates gradually displace smallholders into towns
	latifundiaFrac := 0.0
	if p.LandPolicy == "favor_estates" {
		latifundiaFrac += 0.012
	}
	if nation.SlaveRatio() > 0.35 {
		latifundiaFrac += 0.008
	}
	if latifundiaFrac > 0 {
		disp := math.Min(nation.Smallholders*latifundiaFrac, math.Max(0.0, nation.Smallholders-8.0))
		nation.Smallholders -= disp
		nation.UrbanFree += disp * 0.92
	}
	if p.TaxLevel == "heavy" || p.TaxLevel == "punitive" {
		if p.TaxLevel == "heavy" {
			estateShift += 0.012
		} else {
			estateShift += 0.024
		}
		dispFrac := 0.032
		stabDrop := 4.5
		if p.TaxLevel == "heavy" {
			dispFrac = 0.018
			stabDrop = 1.8
		}
		displaced := math.Min(nation.Smallholders*dispFrac, math.Max(0.0, nation.Smallholders-8.0))
		nation.Smallholders -= displaced
		nation.UrbanFree += displaced * 0.85
		nation.Stability = Clamp(nation.Stability-stabDrop, 0.0, 100.0)
	} else if p.TaxLevel == "low" {
		nation.Stability = Clamp(nation.Stability+1.5, 0.0, 100.0)
	}
	nation.EstateShare = Clamp(nation.EstateShare+estateShift, 0.08, 0.78)

	// Slavery policy & foreign slave restiveness
	foreignSlavesK, restiveHeadcountK, _ := nation.ForeignSlaveCounts()
	restiveWeightK := nation.ForeignSlaveRestiveWeight()
	foreignRestivePressure := 0.0
	if restiveWeightK > 0.05 {
		foreignSlaveShare := restiveWeightK / math.Max(1.0, nation.Slaves)
		foreignPopShare := restiveWeightK / math.Max(1.0, nation.TotalPopulation())
		foreignRestivePressure = math.Min(36.0, foreignSlaveShare*26.0+foreignPopShare*58.0)
	}

	switch p.SlaveryPolicy {
	case "expand_slavery":
		nation.Slaves *= 1.028
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest+2.4+foreignRestivePressure*0.22, 0.0, 100.0)
	case "restrict_manumit":
		// Free gradual share of domestic (non-foreign-captive) slaves, plus eligible foreign slaves held >= 3 yrs
		domesticSlaves := math.Max(0.0, nation.Slaves-foreignSlavesK)
		if domesticSlaves > 2.0 {
			freedDom := math.Min(domesticSlaves-2.0, domesticSlaves*0.045)
			nation.Slaves = math.Max(0.0, nation.Slaves-freedDom)
			nation.UrbanFree += freedDom * 0.55
			nation.Smallholders += freedDom * 0.45
		}
		freedForeignK, stabHit := world.ManumitEligibleForeignSlaves(nation.ID, 0.30)
		if freedForeignK > 0.05 {
			notes = append(notes, fmt.Sprintf(
				"Manumission admitted %.1fk long-held foreign bondmen into the citizenry (assimilation friction -%.1f Stability).",
				freedForeignK, stabHit,
			))
		}
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest-3.0+foreignRestivePressure*0.16, 0.0, 100.0)
		if nation.EstateShare > 0.45 {
			nation.Stability = Clamp(nation.Stability-1.2, 0.0, 100.0)
		}
	default:
		garrisonBonus := 0.0
		if float64(deployedTroops) > float64(nation.StandingTroops)*0.6 {
			garrisonBonus = 8.0
		}
		targetUnrest := nation.SlaveRatio()*58.0 + garrisonBonus + foreignRestivePressure
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest+(targetUnrest-nation.SlaveUnrest)*0.16+foreignRestivePressure*0.10, 0.0, 100.0)
	}

	if restiveHeadcountK >= 1.5 {
		notes = append(notes, fmt.Sprintf(
			"Foreign slave restiveness: %.1fk newly enslaved captives of war are stirring servile unrest (Slave Unrest now %.0f/100).",
			restiveHeadcountK, nation.SlaveUnrest,
		))
	}

	// Age captive cohorts (years held & remaining foreign restiveness)
	for i := range nation.Captives {
		nation.Captives[i].YearsHeld++
		if nation.Captives[i].Status == "slave" && nation.Captives[i].ForeignRestiveYears > 0 {
			nation.Captives[i].ForeignRestiveYears--
		}
	}
	world.SyncCaptiveMaps()

	// Gradual monetization drift
	targetMonet := Clamp(
		0.15+(nation.UrbanFree/math.Max(1.0, nation.TotalPopulation()))*0.65+float64(t.Civic)*0.05+float64(len(world.TradePartnersOf(nation.ID)))*0.04+math.Min(0.09, g.Roads*0.003),
		0.12,
		0.82,
	)
	if g.CollapseStage >= 3 {
		targetMonet *= 0.75
	}
	nation.Monetization = Clamp(nation.Monetization+(targetMonet-nation.Monetization)*0.08, 0.10, 0.85)

	// 6. SLOW TECHNOLOGY & INVENTION (With Slave-Economy Friction)
	if t.Focus != "none" && t.Focus != "" {
		basePtsMap := map[string]float64{"none": 1.2, "modest": 6.5, "generous": 12.5}
		basePts, ok := basePtsMap[p.TechPatronage]
		if !ok {
			basePts = 6.5
		}
		urbanBonus := (nation.UrbanFree/math.Max(1.0, nation.TotalPopulation()))*5.0 + float64(t.Philosophy)*1.5
		slaveDrag := 1.0 - Clamp((nation.SlaveRatio()-0.15)*0.95, 0.0, 0.52)
		collapseDrag := 1.0
		if g.CollapseStage >= 3 {
			collapseDrag = 0.60
		}
		noise := rng.Uniform(0.82, 1.18)
		relTechMult, relFrictionNote := ReligiousTechModifier(nation, t.Focus)
		gainPts := (basePts + urbanBonus) * slaveDrag * collapseDrag * relTechMult * noise
		if relFrictionNote != "" && nation.ID == world.PlayerID && rng.Float64() < 0.45 {
			notes = append(notes, relFrictionNote)
		}

		lvlPtr, progPtr := techFieldPointers(t, t.Focus)
		if lvlPtr != nil && *lvlPtr < 5 {
			curLvl := *lvlPtr
			newProg := *progPtr + gainPts
			if p.TechPatronage == "generous" && nation.SlaveRatio() > 0.30 && nation.EstateShare > 0.40 {
				if rng.Float64() < 0.38 {
					nation.Stability = Clamp(nation.Stability-2.8, 0.0, 100.0)
					nation.SlaveUnrest = Clamp(nation.SlaveUnrest+3.2, 0.0, 100.0)
					notes = append(notes, "Slave-economy friction: Great landowners and displaced laborers protested your patronage of labor-saving workshops.")
				}
			}
			if newProg >= 100.0 {
				*lvlPtr = curLvl + 1
				*progPtr = newProg - 100.0
				nation.Prestige = Clamp(nation.Prestige+4.0, 0.0, 100.0)
				techNames := map[string][5]string{
					"agronomy":   {"Heavy Iron Plows", "Three-Field Fallow", "Terraced Irrigation", "Selective Seed-Breeding", "Water-Lift Canals"},
					"mechanics":  {"Torsion Siege-Arms", "Water-Driven Mills", "Harbor Cranes & Winches", "Bellows Steel-Forging", "Precision Gearing"},
					"civic":      {"Standardized Weights", "Provincial Land Surveys", "Public Grain Banking", "Imperial Post Roads", "Chartered Guild Audits"},
					"philosophy": {"Hippocratic Clinics", "Celestial Navigation", "Aqueduct Sanitation", "Botanical Treatises", "Natural Academies"},
				}
				discovery := techNames[t.Focus][min(curLvl, 4)]
				focusTitle := strings.ToUpper(t.Focus[:1]) + t.Focus[1:]
				notes = append(notes, fmt.Sprintf("BREAKTHROUGH! Scholars and master craftsmen perfected %s (%s Lv.%d).", discovery, focusTitle, curLvl+1))
				if (t.Focus == "agronomy" || t.Focus == "mechanics") && nation.SlaveRatio() > 0.32 {
					nation.SlaveUnrest = Clamp(nation.SlaveUnrest+5.0, 0.0, 100.0)
					nation.Stability = Clamp(nation.Stability-2.5, 0.0, 100.0)
					notes = append(notes, "  -> Where slave labor is cheap and abundant, however, the new methods spread slowly and stirred disquiet on the great estates.")
				}
			} else {
				*progPtr = RoundTo(newProg, 1)
			}
		}
	}

	// 7. MILITARY REFORM PROGRESS
	if nation.ReformTargetID != nil && nation.ReformYearsLeft > 0 {
		nation.ReformYearsLeft--
		nation.ArmyTraining = Clamp(nation.ArmyTraining-1.5, 25.0, 100.0)
		if nation.ReformYearsLeft <= 0 {
			newDoc := Doctrines[*nation.ReformTargetID]
			nation.DoctrineID = newDoc.ID
			nation.ReformTargetID = nil
			nation.ArmyTraining = Clamp((nation.ArmyTraining+newDoc.TrainingBase)/2.0+4.0, 35.0, 100.0)
			nation.Prestige = Clamp(nation.Prestige+5.0, 0.0, 100.0)
			forcesOwner := "Your forces"
			if nation.ID != world.PlayerID {
				forcesOwner = nation.ShortName + "'s forces"
			}
			notes = append(notes, fmt.Sprintf("MILITARY REFORM COMPLETE! %s now take the field under the %s tradition.", forcesOwner, newDoc.Name))
		}
	}

	// 7b. TEMPLES, PRIESTHOOD & RELIGIOUS DYNAMICS
	relNotes := RunAnnualReligion(nation, world, rng, weatherName, weatherMult)
	notes = append(notes, relNotes...)

	// 8. SOLDIER TIME OF SERVICE, NATURAL MILITARY ATTRITION & MUSTERING OUT
	nation.ShortTermRaisedThisYear = 0
	nation.LastShortTermMustered = 0
	nation.LastCareerRetired = 0
	nation.ReconcileTroopCohorts()

	shortTermOut := 0
	careerOut := 0
	milDeaths := 0
	if len(nation.TroopCohorts) > 0 {
		surviving := nation.TroopCohorts[:0]
		remainingTroops := 0
		for _, c := range nation.TroopCohorts {
			if c.Count <= 0 {
				continue
			}
			c.YearsServed++
			mortRate := 0.015
			if c.YearsServed >= 18 {
				mortRate = 0.04
			} else if c.YearsServed >= 10 {
				mortRate = 0.025
			}
			died := min(c.Count, int(math.Round(float64(c.Count)*mortRate)))
			c.Count -= died
			milDeaths += died
			if c.Count <= 0 {
				continue
			}
			if c.Term == "short_term" && c.YearsServed >= ShortTermServiceYears {
				shortTermOut += c.Count
				continue
			}
			if c.Term == "career" && c.YearsServed >= CareerServiceYears {
				careerOut += c.Count
				continue
			}
			remainingTroops += c.Count
			surviving = append(surviving, c)
		}
		nation.TroopCohorts = surviving
		nation.StandingTroops = remainingTroops
		if totalOut := shortTermOut + careerOut; totalOut > 0 {
			nation.ReturnSoldiersToCivilians(totalOut)
		}
		nation.LastShortTermMustered = shortTermOut
		nation.LastCareerRetired = careerOut
		totalDeathsK += float64(milDeaths) / 1000.0

		var musterParts []string
		if shortTermOut > 0 {
			musterParts = append(musterParts, fmt.Sprintf("%s short-term soldiers (4-yr service)", FormatComma(shortTermOut)))
		}
		if careerOut > 0 {
			musterParts = append(musterParts, fmt.Sprintf("%s career veterans (25-yr retirement)", FormatComma(careerOut)))
		}
		if len(musterParts) > 0 {
			notes = append(notes, fmt.Sprintf(
				"End-of-year mustering: %s mustered out to civilian life.",
				strings.Join(musterParts, " and "),
			))
		}
		if careerOut >= 120 {
			notes = append(notes, handleCareerVeteranRetirement(nation, careerOut)...)
		}
	}

	// Stand down any emergency home-defense militia at year's end (1-year duration; must be re-raised next year if needed)
	if _, milMsg := StandDownMilitia(nation); milMsg != "" {
		notes = append(notes, milMsg)
	}

	nation.LastBirthsK = RoundTo(totalBirthsK, 2)
	nation.LastDeathsK = RoundTo(totalDeathsK+nation.BattleDeathsThisYearK, 2)
	nation.BattleDeathsThisYearK = 0.0

	// Gentle stability drift toward baseline (including decaying assimilation unrest from freed captives)
	lowTaxBonus := 0.0
	if p.TaxLevel == "low" {
		lowTaxBonus = 6.0
	}
	aqStab := 2.5 * math.Min(1.0, cov)
	if nation.UrbanFree > 40.0 && cov < 0.45 {
		aqStab -= 2.5
	}
	baseStab := 68.0 - nation.SlaveUnrest*0.25 - nation.AssimilationUnrest*0.75 - float64(g.CollapseStage)*4.5 + lowTaxBonus + aqStab
	nation.Stability = Clamp(nation.Stability+(baseStab-nation.Stability)*0.10, 5.0, 100.0)
	if nation.AssimilationUnrest > 0.2 {
		nation.AssimilationUnrest = RoundTo(nation.AssimilationUnrest*0.65, 2)
	} else {
		nation.AssimilationUnrest = 0.0
	}

	notes = append(notes, RunAnnualPolitics(nation, world, rng)...)
	return notes
}

func techFieldPointers(t *TechState, focus string) (*int, *float64) {
	switch focus {
	case "agronomy":
		return &t.Agronomy, &t.AgronomyProgress
	case "mechanics":
		return &t.Mechanics, &t.MechanicsProgress
	case "civic":
		return &t.Civic, &t.CivicProgress
	case "philosophy":
		return &t.Philosophy, &t.PhilosophyProgress
	default:
		return nil, nil
	}
}
