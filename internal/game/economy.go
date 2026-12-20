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
	TotalNeed        float64
	WarDisruptionPct float64
	Net              float64
}

func computeWarDisruption(nation *Nation, world *WorldState) (float64, int) {
	doc := Doctrines[nation.DoctrineID]
	activeWars := len(world.EnemiesOf(nation.ID))
	activeCampaigns := 0
	deployedTroops := 0
	for _, c := range world.Campaigns {
		if c.AttackerID == nation.ID || c.DefenderID == nation.ID {
			activeCampaigns++
		}
		if c.AttackerID == nation.ID {
			deployedTroops += c.TroopsCommitted
		}
	}
	militiaHarvestHit := 0.0
	if deployedTroops > 0 && doc.StandingRatio < 0.6 {
		militiaHarvestHit = math.Min(
			0.16,
			(float64(deployedTroops)/math.Max(1.0, nation.Smallholders*1000.0))*(1.0-doc.StandingRatio)*0.45,
		)
	}
	warDisruption := math.Min(0.28, float64(activeWars)*0.045+float64(activeCampaigns)*0.03+militiaHarvestHit)
	return warDisruption, deployedTroops
}

// EstimateGreerBreakdown returns a detailed breakdown of Greer Production (P) and Maintenance (Mp).
// Pass warDisruption < 0 to auto-compute from current wars/campaigns.
func EstimateGreerBreakdown(nation *Nation, world *WorldState, weatherMult float64, warDisruption float64) GreerBreakdown {
	g := nation.Greer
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

	rawAgrarian := (farmLabor * 0.31) * soilFactor * weatherMult
	rawCraft := (urbanLabor * 0.34) * forestFactor * mineFactor * (0.85 + 0.28*nation.Monetization)
	rawCapital := capProductivity * provinceScale

	production := (rawAgrarian + rawCraft + rawCapital + tradeBonus) * outMult

	baseCapMaint := g.Capital * 0.74
	complexityDrag := math.Pow(math.Max(0.0, g.Capital-64.0), 1.24) * 0.25
	milMaint := (float64(nation.StandingTroops)/1000.0)*(0.40+doc.StandingRatio*0.55) +
		float64(nation.Fleet)*0.11 +
		nation.Fortifications*0.08
	depletionOverhead := 1.0 + math.Max(0.0, (55.0-g.Forests)*0.004) + math.Max(0.0, (45.0-g.MineReserves)*0.003)
	maintEfficiency := math.Max(0.80, 1.0-float64(t.Civic)*0.03-float64(t.Mechanics)*0.02)
	maintMult := depletionOverhead * maintEfficiency

	maintenance := (baseCapMaint + complexityDrag + milMaint) * maintMult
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
	p := nation.Policy
	t := nation.Tech
	doc := Doctrines[nation.DoctrineID]

	calcDisruption, deployedTroops := computeWarDisruption(nation, world)
	if warDisruption < 0 {
		warDisruption = calcDisruption
	}

	fallowMult := 1.0
	if p.LandPolicy == "fallow_restoration" {
		fallowMult = 0.88
	}
	estateYieldMult := 1.0 + nation.EstateShare*0.16
	grainHarvest := (nation.Smallholders*1.65 + nation.Slaves*(1.45+0.45*nation.EstateShare)) *
		(g.SoilFertility / 82.0) *
		(1.0 + float64(t.Agronomy)*0.085) *
		weatherMult *
		fallowMult *
		estateYieldMult *
		(1.0 - warDisruption*0.8)

	tradePartners := float64(len(world.TradePartnersOf(nation.ID)))
	perPartner := 7.0
	if nation.IsCoastal {
		perPartner = 15.0
	}
	tradeGrainInflow := tradePartners * perPartner * nation.CoinPurity
	coastalFisheries := 0.0
	if nation.IsCoastal {
		coastalFisheries = 10.0
	}
	totalTradeInflow := tradeGrainInflow + coastalFisheries

	armyGrain := (float64(nation.StandingTroops)/1000.0)*doc.UpkeepGrainPerK + (float64(deployedTroops)/1000.0)*1.2
	popGrainNeed := nation.TotalPopulation() * 0.88
	totalNeed := popGrainNeed + armyGrain
	net := grainHarvest + totalTradeInflow - totalNeed

	return GrainBalance{
		Harvest:          RoundTo(grainHarvest, 1),
		TradeInflow:      RoundTo(totalTradeInflow, 1),
		TradePactsGrain:  RoundTo(tradeGrainInflow, 1),
		Fisheries:        RoundTo(coastalFisheries, 1),
		PopNeed:          RoundTo(popGrainNeed, 1),
		ArmyNeed:         RoundTo(armyGrain, 1),
		TotalNeed:        RoundTo(totalNeed, 1),
		WarDisruptionPct: RoundTo(warDisruption*80.0, 1),
		Net:              RoundTo(net, 1),
	}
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
	soilRegen := 1.85 + float64(t.Agronomy)*0.38 + (g.VirginLand/100.0)*1.15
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

	expandForestDrain := 0.0
	if p.CapitalStance == "expand" {
		expandForestDrain = 1.6
	}
	forestDrain := g.Capital*0.022 + float64(nation.Fleet)*0.018 + expandForestDrain + nation.UrbanFree*0.018
	forestRegen := 2.0
	if p.CapitalStance == "retrench" {
		forestRegen += 0.8
	}
	if p.LandPolicy == "fallow_restoration" {
		forestRegen += 0.4
	}
	g.Forests = Clamp(g.Forests+forestRegen-forestDrain, 12.0, 120.0)

	mineDrain := 0.45 + nation.Monetization*0.95
	if p.CapitalStance == "expand" {
		mineDrain += 0.6
	}
	if activeWars > 0 {
		mineDrain += 0.3
	}
	g.MineReserves = Clamp(g.MineReserves-mineDrain, 0.0, 120.0)

	// 2. GREER PRODUCTION vs MAINTENANCE & CATABOLIC COLLAPSE LOOP
	prod, maint := CalculateProductionAndMaintenance(nation, world, weatherMult, warDisruption)
	surplus := prod - maint
	g.LastProduction = prod
	g.LastMaintenance = maint
	g.LastSurplus = RoundTo(surplus, 2)

	avgEco := 0.45*g.SoilFertility + 0.30*g.Forests + 0.25*g.MineReserves

	if surplus >= 0 {
		g.CrisisStreak = 0
		g.CrisisType = "none"
		if surplus < maint*0.07 {
			g.CollapseStage = max(0, min(g.CollapseStage, 1))
			if g.CollapseStage == 0 {
				g.CollapseStage = 1
			}
		} else if g.CollapseStage > 0 && surplus > maint*0.12 {
			g.CollapseStage--
		}

		switch {
		case p.CapitalStance == "expand" && surplus > 3.0:
			gain := math.Min(4.2, surplus*0.28)
			g.Capital = Clamp(g.Capital+gain, 12.0, 160.0)
			nation.Prestige = Clamp(nation.Prestige+0.8, 0.0, 100.0)
		case p.CapitalStance == "retrench":
			shed := math.Max(1.8, g.Capital*0.045)
			g.Capital = Clamp(g.Capital-shed, 12.0, 160.0)
			g.Waste += shed * 0.5
			nation.Prestige = Clamp(nation.Prestige-0.9, 0.0, 100.0)
			notes = append(notes, fmt.Sprintf("Voluntary retrenchment trims %.1f societal capital, easing future maintenance.", shed))
		default:
			g.Capital = Clamp(g.Capital+math.Min(0.8, surplus*0.06), 12.0, 160.0)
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
				decay *= 0.75
			}
			g.Capital = Clamp(g.Capital-decay, 12.0, 160.0)
			g.Waste += decay
			nation.Stability = Clamp(nation.Stability-3.5, 0.0, 100.0)
			nation.Fortifications = Clamp(nation.Fortifications-2.0, 10.0, 100.0)
			notes = append(notes, fmt.Sprintf(
				"MAINTENANCE CRISIS: Output (%.1f) fell below maintenance (%.1f). %.1f capital decayed into ruin/waste (roads, canals, estates neglected).",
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
				stepLoss *= 0.80
				stabHit = 3.5
			}
			g.Capital = Clamp(g.Capital-stepLoss, 12.0, 160.0)
			g.Waste += stepLoss
			nation.Stability = Clamp(nation.Stability-stabHit, 0.0, 100.0)
			nation.Fortifications = Clamp(nation.Fortifications-3.5, 10.0, 100.0)
			nation.Prestige = Clamp(nation.Prestige-2.5, 0.0, 100.0)
			infraOwner := "your infrastructure"
			if nation.ID != world.PlayerID {
				infraOwner = nation.ShortName + "'s infrastructure"
			}
			notes = append(notes, fmt.Sprintf(
				"SEVERE DECLINE (Stage %d): Depleted resources cannot sustain %s (Output %.1f < Maint %.1f). %.1f infrastructure fell into ruin!",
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

	ruralCoin := nation.Smallholders * 0.65 * (0.25 + 0.75*nation.Monetization)
	urbanCoin := nation.UrbanFree * (1.75 + 0.22*float64(t.Mechanics)) * (0.45 + 0.55*nation.Monetization)
	estateCoin := nation.Slaves * nation.EstateShare * 1.15 * (0.35 + 0.65*nation.Monetization)
	mineCoin := (g.MineReserves / 75.0) * 42.0 * (0.5 + 0.5*nation.Monetization)
	tradeCoin := float64(len(world.TradePartnersOf(nation.ID))) * (22.0 + nation.UrbanFree*0.30) * nation.CoinPurity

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
			tributeIn += info.Amount
		} else if tribID == nation.ID {
			tributeOut += info.Amount
		}
	}

	grossCoin := domesticGrossCoin + tributeIn

	// Coinage policy
	debaseBonus := 0.0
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
		notes = append(notes, fmt.Sprintf("Heavy debasement flooded markets with base coin (+%.0f, purity %.0f%%), angering merchants.", debaseBonus, nation.CoinPurity*100))
	default:
		if nation.CoinPurity < 0.98 {
			recoinCost := 18.0
			if nation.Treasury > recoinCost*2 {
				nation.Treasury -= recoinCost
				nation.CoinPurity = Clamp(nation.CoinPurity+0.03, 0.40, 1.00)
			}
		}
	}

	// Expenditures
	armyCoin := (float64(nation.StandingTroops)/1000.0)*doc.UpkeepCoinPerK + (float64(deployedTroops)/1000.0)*4.5
	fleetCoin := float64(nation.Fleet) * 0.70
	capStanceMult := 1.0
	if p.CapitalStance == "expand" {
		capStanceMult = 1.25
	} else if p.CapitalStance == "retrench" {
		capStanceMult = 0.72
	}
	capitalCoin := g.Capital * 0.48 * capStanceMult
	patronageCoin, ok := PatronageCosts[p.TechPatronage]
	if !ok {
		patronageCoin = 16.0
	}

	reformCoin := 0.0
	if nation.ReformTargetID != nil && nation.ReformYearsLeft > 0 {
		targetDoc := Doctrines[*nation.ReformTargetID]
		reformCoin = targetDoc.ReformCostCoin / float64(max(1, targetDoc.ReformYears))
	}

	totalExpenses := armyCoin + fleetCoin + capitalCoin + patronageCoin + reformCoin + tributeOut
	coinNet := grossCoin + debaseBonus - totalExpenses
	nation.Treasury += coinNet

	// Emergency grain import using this year's coin
	if grainNet < 0 && (nation.GrainStores+grainNet) < 15.0 {
		partners := world.TradePartnersOf(nation.ID)
		if (len(partners) > 0 || nation.IsCoastal) && nation.Treasury > 15.0 {
			needed := math.Min(75.0, math.Abs(grainNet)+15.0-math.Max(0.0, nation.GrainStores))
			importPrice := 1.8 / math.Max(0.55, nation.CoinPurity)
			canBuy := math.Min(needed, (nation.Treasury*0.70)/importPrice)
			if canBuy > 2.0 {
				cost := canBuy * importPrice
				nation.Treasury -= cost
				coinNet -= cost
				grainNet += canBuy
				notes = append(notes, fmt.Sprintf(
					"Merchants imported %.0fk grain by sea/road for %.0f %s to stave off hunger.",
					canBuy, cost, nation.CurrencyName,
				))
			}
		}
	}

	nation.GrainStores += grainNet
	nation.LastGrainNet = RoundTo(grainNet, 1)

	// Excess grain above granary capacity spoils or sells at market
	capLimit := nation.GranaryCapacity()
	if nation.GrainStores > capLimit {
		overflow := nation.GrainStores - capLimit
		marketSale := overflow * nation.Monetization * 1.15 * nation.CoinPurity
		nation.Treasury += marketSale
		coinNet += marketSale
		nation.GrainStores = capLimit
	}

	nation.LastCoinNet = RoundTo(coinNet, 1)

	// Famine check
	famine := false
	if nation.GrainStores < 0 {
		famine = true
		shortfall := math.Abs(nation.GrainStores)
		nation.GrainStores = 0.0
		mortality := math.Min(0.11, 0.025+shortfall/math.Max(80.0, nation.TotalPopulation()*2.5))
		nation.Smallholders *= 1.0 - mortality*0.95
		nation.UrbanFree *= 1.0 - mortality*1.15
		nation.Slaves *= 1.0 - mortality*1.10
		nation.Stability = Clamp(nation.Stability-(6.0+mortality*65.0), 0.0, 100.0)
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest+7.5, 0.0, 100.0)
		notes = append(notes, fmt.Sprintf(
			"FAMINE! Granaries emptied; roughly %.1f%% of the populace perished or fled, sparking unrest. (Tip: check Food & Grain Breakdown in Domestic Policy / Ledger — buy grain, sign Trade Pacts, invest in farmlands, or cut army rations.)",
			mortality*100,
		))
	}

	// Treasury insolvency & mercenary mutiny risk
	if nation.Treasury < 0 {
		short := math.Abs(nation.Treasury)
		nation.Treasury = 0.0
		nation.Stability = Clamp(nation.Stability-4.5, 0.0, 100.0)
		nation.ArmyTraining = Clamp(nation.ArmyTraining-4.0, 20.0, 100.0)
		if doc.MercenaryReliance >= 0.4 && nation.StandingTroops > 0 {
			deserted := min(nation.StandingTroops, max(100, int(float64(nation.StandingTroops)*0.14)))
			nation.StandingTroops = max(0, nation.StandingTroops-deserted)
			notes = append(notes, fmt.Sprintf(
				"TREASURY EMPTY! Unpaid mercenaries deserted (%s lost) and plundered border towns!",
				FormatComma(deserted),
			))
		} else {
			notes = append(notes, fmt.Sprintf(
				"TREASURY DEFICIT (%.0f %s unpaid): Officials went unpaid and readiness slipped.",
				short, nation.CurrencyName,
			))
		}
	}

	// 5. SOCIAL DYNAMICS: SMALLHOLDERS vs ESTATES, SLAVERY & MONETIZATION
	if !famine {
		growth := 0.011
		if weatherMult >= 1.05 {
			growth += 0.005
		}
		if activeWars > 0 {
			growth -= 0.008
		}
		smallMult := 0.9
		if p.LandPolicy == "favor_smallholders" {
			smallMult = 1.1
		}
		nation.Smallholders *= 1.0 + growth*smallMult
		nation.UrbanFree *= 1.0 + growth*1.15
		nation.Slaves *= 1.0 + growth*0.55
	}

	estateShift := 0.0
	if p.LandPolicy == "favor_estates" {
		estateShift += 0.018
	} else if p.LandPolicy == "favor_smallholders" {
		estateShift -= 0.016
		nation.Stability = Clamp(nation.Stability+0.6, 0.0, 100.0)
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
		displaced := nation.Smallholders * dispFrac
		nation.Smallholders = math.Max(8.0, nation.Smallholders-displaced)
		nation.UrbanFree += displaced * 0.85
		nation.Stability = Clamp(nation.Stability-stabDrop, 0.0, 100.0)
	} else if p.TaxLevel == "low" {
		nation.Stability = Clamp(nation.Stability+1.5, 0.0, 100.0)
	}
	nation.EstateShare = Clamp(nation.EstateShare+estateShift, 0.08, 0.78)

	// Slavery policy
	switch p.SlaveryPolicy {
	case "expand_slavery":
		nation.Slaves *= 1.028
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest+2.4, 0.0, 100.0)
	case "restrict_manumit":
		freed := nation.Slaves * 0.045
		nation.Slaves = math.Max(2.0, nation.Slaves-freed)
		nation.UrbanFree += freed * 0.55
		nation.Smallholders += freed * 0.45
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest-3.0, 0.0, 100.0)
		if nation.EstateShare > 0.45 {
			nation.Stability = Clamp(nation.Stability-1.2, 0.0, 100.0)
		}
	default:
		garrisonBonus := 0.0
		if float64(deployedTroops) > float64(nation.StandingTroops)*0.6 {
			garrisonBonus = 8.0
		}
		targetUnrest := nation.SlaveRatio()*58.0 + garrisonBonus
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest+(targetUnrest-nation.SlaveUnrest)*0.14, 0.0, 100.0)
	}

	// Gradual monetization drift
	targetMonet := Clamp(
		0.15+(nation.UrbanFree/math.Max(1.0, nation.TotalPopulation()))*0.65+float64(t.Civic)*0.05+float64(len(world.TradePartnersOf(nation.ID)))*0.04,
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
		gainPts := (basePts + urbanBonus) * slaveDrag * collapseDrag * noise

		lvlPtr, progPtr := techFieldPointers(t, t.Focus)
		if lvlPtr != nil && *lvlPtr < 5 {
			curLvl := *lvlPtr
			newProg := *progPtr + gainPts
			if p.TechPatronage == "generous" && nation.SlaveRatio() > 0.30 && nation.EstateShare > 0.40 {
				if rng.Float64() < 0.38 {
					nation.Stability = Clamp(nation.Stability-2.8, 0.0, 100.0)
					nation.SlaveUnrest = Clamp(nation.SlaveUnrest+3.2, 0.0, 100.0)
					notes = append(notes, "Slave-economy friction: Estate magnates and displaced laborers protested your patronage of labor-saving workshops.")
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
				notes = append(notes, fmt.Sprintf("BREAKTHROUGH! Scholars & craftsmen perfected %s (%s Lv.%d).", discovery, focusTitle, curLvl+1))
				if (t.Focus == "agronomy" || t.Focus == "mechanics") && nation.SlaveRatio() > 0.32 {
					nation.SlaveUnrest = Clamp(nation.SlaveUnrest+5.0, 0.0, 100.0)
					nation.Stability = Clamp(nation.Stability-2.5, 0.0, 100.0)
					notes = append(notes, "  -> Yet in a heavily enslaved economy, the new methods took hold slowly and stirred unrest among bound laborers and anxious landlords.")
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
			notes = append(notes, fmt.Sprintf("MILITARY REFORM COMPLETE! %s now fight under the %s doctrine.", forcesOwner, newDoc.Name))
		}
	}

	// Gentle stability drift toward baseline
	lowTaxBonus := 0.0
	if p.TaxLevel == "low" {
		lowTaxBonus = 6.0
	}
	baseStab := 68.0 - nation.SlaveUnrest*0.25 - float64(g.CollapseStage)*4.5 + lowTaxBonus
	nation.Stability = Clamp(nation.Stability+(baseStab-nation.Stability)*0.10, 5.0, 100.0)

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
