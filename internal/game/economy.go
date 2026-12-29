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
	MaintPopStrain       float64
	DepletionOverheadPct float64
}

// GrainBalance details annual grain supply, demand, and net balance.
type GrainBalance struct {
	Harvest          float64
	TradeInflow      float64 // TradePactsGrain + Fisheries (negative if net grain exporter exceeds fisheries)
	TradePactsGrain  float64 // positive = importing grain from partners, negative = exporting surplus grain for coin
	TradePactsCoin   float64 // positive = coin earned from exporting grain, negative = coin paid for imported grain
	Fisheries        float64
	PopNeed          float64
	ArmyNeed         float64
	PrisonerNeed     float64
	TotalNeed        float64
	WarDisruptionPct float64
	Net              float64
}

// PairTradeFlow describes one bilateral trade pact's annual flows from one partner's point of view.
type PairTradeFlow struct {
	PartnerID   string   `json:"partner_id"`
	PartnerName string   `json:"partner_name"`
	GrainFlow   float64  `json:"grain_flow"`  // >0 = importing grain from partner; <0 = exporting grain to partner
	GrainPrice  float64  `json:"grain_price"` // coin per 1k grain exchanged
	GrainCoin   float64  `json:"grain_coin"`  // >0 = coin earned selling grain; <0 = coin paid buying grain
	MerchCoin   float64  `json:"merch_coin"`  // baseline coin from general merchandise, crafts, timber, ore
	NetCoin     float64  `json:"net_coin"`    // MerchCoin + GrainCoin
	LostCoin    float64  `json:"lost_coin"`   // trade coin lost to naval blockade
	Resources   []string `json:"resources,omitempty"`
}

// NationTradeFlow aggregates all active trade-pact flows for one nation.
type NationTradeFlow struct {
	NetGrain  float64
	GrainCoin float64
	MerchCoin float64
	TotalCoin float64
	LostCoin  float64
	Pairs     map[string]PairTradeFlow
}

// EnvoyTradeReport gives plain-English trade intelligence on one foreign realm for the player.
type EnvoyTradeReport struct {
	Active         bool     `json:"active"`
	GrainFlow      float64  `json:"grain_flow"` // >0 we import from them, <0 we export to them
	MerchCoin      float64  `json:"merch_coin"`
	GrainCoin      float64  `json:"grain_coin"`
	NetCoin        float64  `json:"net_coin"`
	GrainPrice     float64  `json:"grain_price"`
	Resources      []string `json:"resources,omitempty"`
	GrainSituation string   `json:"grain_situation"`
	Summary        string   `json:"summary"`
	ShortTag       string   `json:"short_tag"`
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
			(float64(deployedTroops)/math.Max(1.0, nation.Smallholders*100.0))*(1.0-doc.StandingRatio)*0.45,
		)
	}
	emergencyMilitiaHit := 0.0
	if nation.MilitiaInitialThisYear > 0 {
		totalFreeBefore := nation.FreePopulation() + float64(nation.MilitiaInitialThisYear)/1000.0
		emergencyMilitiaHit = math.Min(0.22, (float64(nation.MilitiaInitialThisYear)/math.Max(1.0, totalFreeBefore*100.0))*0.65)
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

type domesticGrainPos struct {
	Harvest          float64
	Fisheries        float64
	PopNeed          float64
	ArmyNeed         float64
	PrisonerNeed     float64
	TotalNeed        float64
	WarDisruptionPct float64
	DomesticNet      float64
	BlockadeSev      float64
}

func computeDomesticGrain(nation *Nation, world *WorldState, weatherMult, warDisruption float64) domesticGrainPos {
	g := nation.Greer
	g.SyncWorks(nation.ID)
	p := nation.Policy
	t := nation.Tech
	doc := Doctrines[nation.DoctrineID]

	if warDisruption < 0 {
		if world != nil {
			warDisruption, _ = computeWarDisruption(nation, world)
		} else {
			warDisruption = 0
		}
	}

	fallowMult := 1.0
	if p.LandPolicy == "fallow_restoration" {
		fallowMult = 0.85
	} else if p.LandPolicy == "urban_crafts" {
		fallowMult = 0.94
	}
	estateYieldMult := 1.0 + nation.EstateShare*0.10
	canalYield := 1.0 + math.Min(0.16, g.Canals*0.0055)
	effWeather := effectiveWeather(weatherMult, g.Canals)

	// Finite arable land per province: excess rural hands beyond 270k/province till marginal plots
	ruralWorkers := nation.Smallholders + nation.Slaves
	arableCap := math.Max(270.0, float64(max(1, nation.Provinces))*270.0)
	crowdMult := 1.0
	if ruralWorkers > arableCap {
		effWorkers := arableCap + math.Pow(ruralWorkers-arableCap, 0.65)*math.Pow(10.0, 0.35)
		crowdMult = effWorkers / ruralWorkers
	}

	soilMult := 0.42 + 0.58*(g.SoilFertility/80.0)
	grainHarvest := (nation.Smallholders*0.143 + nation.Slaves*(0.122+0.030*nation.EstateShare)) *
		soilMult *
		(1.0 + float64(t.Agronomy)*0.055) *
		canalYield *
		effWeather *
		fallowMult *
		estateYieldMult *
		(1.0 - warDisruption*0.8) *
		crowdMult

	blockadeSev := 0.0
	coastalFisheries := 0.0
	campGrain := 0.0
	if world != nil {
		blockadeSev, _ = NavalBlockadeSeverity(nation, world)
		if nation.IsCoastal {
			portCount := world.ProvinceCountsByKind(nation.ID)["port"]
			coastalFisheries = (6.0 + float64(portCount)*1.8) * (1.0 - blockadeSev*0.85)
		}
		campGrain, _ = campaignFieldUpkeep(nation.ID, world)
	} else if nation.IsCoastal {
		coastalFisheries = 6.0
	}

	_, mountedGrain, _ := MountedUpkeep(nation)
	armyGrain := (float64(nation.StandingTroops)/1000.0)*doc.UpkeepGrainPerK + campGrain + mountedGrain
	popGrainNeed := nation.Smallholders*0.098 + nation.UrbanFree*0.115 + nation.Slaves*0.090
	_, prisonerGrain := nation.PrisonerUpkeep()
	totalNeed := popGrainNeed + armyGrain + prisonerGrain

	return domesticGrainPos{
		Harvest:          grainHarvest,
		Fisheries:        coastalFisheries,
		PopNeed:          popGrainNeed,
		ArmyNeed:         armyGrain,
		PrisonerNeed:     prisonerGrain,
		TotalNeed:        totalNeed,
		WarDisruptionPct: warDisruption * 80.0,
		DomesticNet:      grainHarvest + coastalFisheries - totalNeed,
		BlockadeSev:      blockadeSev,
	}
}

func partnerResources(partner *Nation) []string {
	var res []string
	if partner.Greer.Forests >= 80.0 {
		res = append(res, "timber")
	}
	if partner.Greer.MineReserves >= 80.0 {
		res = append(res, "ore")
	}
	if partner.ID == "ardasha" || partner.ID == "qart_melqart" || partner.ID == "solyma" {
		res = append(res, "horses")
	}
	return res
}

func pairMerchCoin(n, partner *Nation, g GreerState, severity float64) (merchCoin, lostCoin float64) {
	roadBonus := math.Min(0.26, g.Roads*0.009)
	harborBonus := math.Min(0.24, g.Harbors*0.008)
	amt := 22.0 + n.UrbanFree*0.030
	if !n.IsIsland && !partner.IsIsland {
		amt *= 1.0 + roadBonus*0.6
	}
	extra := 0.0
	if partner.Greer.Forests >= 80.0 {
		extra += 4.0
	}
	if partner.Greer.MineReserves >= 80.0 {
		extra += 8.0
	}
	full := (amt + extra) * n.CoinPurity * (1.0 + harborBonus)
	mult := 1.0
	if severity > 0 {
		if n.IsIsland || partner.IsIsland {
			mult = 1.0 - severity
		} else if n.IsCoastal {
			mult = 1.0 - severity*0.40
		}
	}
	return full * mult, full * (1.0 - mult)
}

// ComputeWorldTradeFlows calculates bilateral grain-for-coin and merchandise flows across all active
// trade pacts in the world, balancing relative grain surpluses and granary levels between partners.
func ComputeWorldTradeFlows(world *WorldState, weatherOverrides map[string]float64) map[string]NationTradeFlow {
	flows := make(map[string]NationTradeFlow, len(NationOrder))
	if world == nil {
		return flows
	}

	type nationPos struct {
		dom          domesticGrainPos
		g            GreerState
		fill         float64
		abundance    float64
		exportSupply float64
		needPull     float64
		maxImportCap float64
	}
	pos := make(map[string]nationPos, len(NationOrder))

	for _, id := range NationOrder {
		n := world.Nations[id]
		if n == nil || !n.Alive {
			continue
		}
		wm := 1.0
		if weatherOverrides != nil {
			if ov, ok := weatherOverrides[id]; ok && ov > 0 {
				wm = ov
			}
		}
		g := n.Greer
		g.SyncWorks(id)
		dom := computeDomesticGrain(n, world, wm, -1.0)
		capK := math.Max(40.0, n.GranaryCapacity())
		fill := Clamp(n.GrainStores/capK, 0.0, 1.15)
		abundance := dom.DomesticNet + (fill-0.50)*90.0

		// Exportable grain: only what the realm can spare without threatening hunger at home
		exportSupply := math.Max(0.0, dom.DomesticNet*0.48+math.Max(0.0, fill-0.35)*55.0)
		safeExport := math.Max(0.0, n.GrainStores+dom.DomesticNet-25.0)
		exportSupply = math.Min(exportSupply, safeExport)

		// Import demand: strong when domestic deficit or low granaries; zero if already overflowing
		room := math.Max(0.0, capK-n.GrainStores)
		needPull := 0.0
		maxImportCap := 0.0
		if !(fill >= 0.92 && dom.DomesticNet >= 10.0) {
			needPull = math.Max(0.0, -dom.DomesticNet*0.85) + math.Max(0.0, 0.58-fill)*28.0
			totalRoomCap := math.Max(0.0, -dom.DomesticNet*1.05) + math.Max(0.0, 0.75-fill)*capK*0.18 + 8.0
			maxImportCap = math.Min(math.Max(0.0, room+math.Max(0.0, -dom.DomesticNet)), totalRoomCap)
		}

		pos[id] = nationPos{
			dom:          dom,
			g:            g,
			fill:         fill,
			abundance:    abundance,
			exportSupply: exportSupply,
			needPull:     needPull,
			maxImportCap: maxImportCap,
		}
		flows[id] = NationTradeFlow{Pairs: make(map[string]PairTradeFlow)}
	}

	// Deterministic list of active living trade pact pairs
	type provGrain struct {
		expID, impID string
		want         float64
		unitPrice    float64
		lostGrainVal float64
	}
	var activePairs []NationPair
	for i, a := range NationOrder {
		if _, ok := pos[a]; !ok {
			continue
		}
		for _, b := range NationOrder[i+1:] {
			if _, ok := pos[b]; !ok {
				continue
			}
			if world.HasTradePact(a, b) {
				activePairs = append(activePairs, MakePair(a, b))
			}
		}
	}

	// First pass: baseline merchandise coin and provisional bilateral grain shipments
	provisional := make([]provGrain, 0, len(activePairs))
	for _, pair := range activePairs {
		a, b := pair[0], pair[1]
		na, nb := world.Nations[a], world.Nations[b]
		pa, pb := pos[a], pos[b]

		mcA, lcA := pairMerchCoin(na, nb, pa.g, pa.dom.BlockadeSev)
		mcB, lcB := pairMerchCoin(nb, na, pb.g, pb.dom.BlockadeSev)

		fa := flows[a]
		fa.Pairs[b] = PairTradeFlow{
			PartnerID:   b,
			PartnerName: nb.ShortName,
			MerchCoin:   mcA,
			NetCoin:     mcA,
			LostCoin:    lcA,
			Resources:   partnerResources(nb),
		}
		fa.MerchCoin += mcA
		fa.LostCoin += lcA
		flows[a] = fa

		fb := flows[b]
		fb.Pairs[a] = PairTradeFlow{
			PartnerID:   a,
			PartnerName: na.ShortName,
			MerchCoin:   mcB,
			NetCoin:     mcB,
			LostCoin:    lcB,
			Resources:   partnerResources(na),
		}
		fb.MerchCoin += mcB
		fb.LostCoin += lcB
		flows[b] = fb

		// Determine grain direction from relative surplus & granary fullness
		expID, impID := a, b
		if pb.abundance > pa.abundance {
			expID, impID = b, a
		}
		pExp, pImp := pos[expID], pos[impID]
		nExp, nImp := world.Nations[expID], world.Nations[impID]
		diff := pExp.abundance - pImp.abundance
		if diff <= 6.0 || pExp.exportSupply <= 0.5 || pImp.maxImportCap <= 0.5 {
			continue
		}

		pricePull := math.Max(0.0, (diff-30.0)*0.12) * Clamp((0.88-pImp.fill)/0.45, 0.0, 1.0)
		pairDemand := math.Min(pImp.maxImportCap, pImp.needPull+pricePull)
		if pairDemand <= 0.5 {
			continue
		}

		// Route transport capacity (harbors carry sea grain, roads carry overland grain)
		var baseCap float64
		if nExp.IsCoastal && nImp.IsCoastal {
			baseCap = 24.0 * (1.0 + math.Min(0.28, (pExp.g.Harbors+pImp.g.Harbors)*0.006))
			if !nExp.IsIsland && !nImp.IsIsland {
				baseCap *= 1.0 + math.Min(0.16, (pExp.g.Roads+pImp.g.Roads)*0.004)
			}
		} else {
			baseCap = 18.0 * (1.0 + math.Min(0.32, (pExp.g.Roads+pImp.g.Roads)*0.008))
		}
		if nExp.Greer.SoilFertility >= 82.0 {
			baseCap *= 1.12
		}

		unblockedWant := math.Min(baseCap, math.Min(pExp.exportSupply, math.Min(pairDemand, diff*0.32)))
		blockMult := 1.0
		maxSev := math.Max(pExp.dom.BlockadeSev, pImp.dom.BlockadeSev)
		if maxSev > 0 {
			if nExp.IsIsland || nImp.IsIsland {
				blockMult = 1.0 - maxSev
			} else {
				blockMult = 1.0 - maxSev*0.30
			}
		}
		want := unblockedWant * blockMult
		if want <= 0.5 {
			continue
		}

		// Bilateral grain price driven by relative scarcity & coin soundness
		scarcity := Clamp(1.0+(0.45-pImp.fill)*0.55-(pExp.fill-0.55)*0.40, 0.55, 1.55)
		if pImp.dom.DomesticNet < 0 {
			scarcity += math.Min(0.25, -pImp.dom.DomesticNet*0.008)
		}
		unitPrice := RoundTo(1.00*scarcity*(0.75+0.25*math.Min(nExp.CoinPurity, nImp.CoinPurity)), 2)

		// Importer can pay from bilateral merchandise earnings + up to 25% of treasury
		impMerch := flows[impID].Pairs[expID].MerchCoin
		maxPay := impMerch + math.Max(0.0, nImp.Treasury*0.25)
		if unitPrice > 0 && want*unitPrice > maxPay {
			want = maxPay / unitPrice
		}
		if want <= 0.5 {
			continue
		}

		lostGrainVal := math.Max(0.0, unblockedWant-want) * unitPrice
		provisional = append(provisional, provGrain{
			expID:        expID,
			impID:        impID,
			want:         want,
			unitPrice:    unitPrice,
			lostGrainVal: lostGrainVal,
		})
	}

	// Second pass: proportionally scale so no exporter ships more than exportSupply and no importer overflows
	sumOut := make(map[string]float64)
	sumIn := make(map[string]float64)
	for _, pg := range provisional {
		sumOut[pg.expID] += pg.want
		sumIn[pg.impID] += pg.want
	}

	for _, pg := range provisional {
		scale := 1.0
		if totOut := sumOut[pg.expID]; totOut > pos[pg.expID].exportSupply && totOut > 0 {
			scale = math.Min(scale, pos[pg.expID].exportSupply/totOut)
		}
		if totIn := sumIn[pg.impID]; totIn > pos[pg.impID].maxImportCap && totIn > 0 {
			scale = math.Min(scale, pos[pg.impID].maxImportCap/totIn)
		}
		moved := RoundTo(pg.want*scale, 1)
		if moved < 0.5 {
			continue
		}
		coinXfer := RoundTo(moved*pg.unitPrice, 1)

		fExp := flows[pg.expID]
		pe := fExp.Pairs[pg.impID]
		pe.GrainFlow = -moved
		pe.GrainPrice = pg.unitPrice
		pe.GrainCoin = coinXfer
		pe.NetCoin = pe.MerchCoin + coinXfer
		fExp.Pairs[pg.impID] = pe
		fExp.NetGrain -= moved
		fExp.GrainCoin += coinXfer
		flows[pg.expID] = fExp

		fImp := flows[pg.impID]
		pi := fImp.Pairs[pg.expID]
		pi.GrainFlow = moved
		pi.GrainPrice = pg.unitPrice
		pi.GrainCoin = -coinXfer
		pi.NetCoin = pi.MerchCoin - coinXfer
		if pos[pg.impID].dom.BlockadeSev > 0 && pg.lostGrainVal > 0 {
			pi.LostCoin += pg.lostGrainVal
			fImp.LostCoin += pg.lostGrainVal
		}
		fImp.Pairs[pg.expID] = pi
		fImp.NetGrain += moved
		fImp.GrainCoin -= coinXfer
		flows[pg.impID] = fImp
	}

	// Third pass: add coastal port commerce and finalize TotalCoin
	for id, f := range flows {
		n := world.Nations[id]
		p := pos[id]
		if n.IsCoastal {
			if portCount := world.ProvinceCountsByKind(id)["port"]; portCount > 0 {
				harborBonus := math.Min(0.24, p.g.Harbors*0.008)
				fullPort := float64(portCount) * 3.0 * n.CoinPurity * (1.0 + harborBonus)
				mult := 1.0
				if p.dom.BlockadeSev > 0 {
					if n.IsIsland {
						mult = 1.0 - p.dom.BlockadeSev
					} else {
						mult = 1.0 - p.dom.BlockadeSev*0.40
					}
				}
				f.MerchCoin += fullPort * mult
				f.LostCoin += fullPort * (1.0 - mult)
			}
		}
		f.TotalCoin = f.MerchCoin + f.GrainCoin
		flows[id] = f
	}
	return flows
}

// PrepareAnnualTrade settles bilateral trade flows once for all nations before SimulateYear's economy pass.
func (w *WorldState) PrepareAnnualTrade(weatherMap map[string]float64) {
	if w == nil {
		return
	}
	w.annualTrade = ComputeWorldTradeFlows(w, weatherMap)
}

// ClearAnnualTrade clears the per-year trade settlement cache after SimulateYear's economy pass.
func (w *WorldState) ClearAnnualTrade() {
	if w == nil {
		return
	}
	w.annualTrade = nil
}

func nationTradeFlow(nation *Nation, world *WorldState, weatherMult float64) NationTradeFlow {
	if world == nil || nation == nil {
		return NationTradeFlow{}
	}
	if world.annualTrade != nil {
		if f, ok := world.annualTrade[nation.ID]; ok {
			return f
		}
	}
	var overrides map[string]float64
	if weatherMult > 0 && math.Abs(weatherMult-1.0) > 0.001 {
		overrides = map[string]float64{nation.ID: weatherMult}
	}
	return ComputeWorldTradeFlows(world, overrides)[nation.ID]
}

// EvaluateTradeWith gives an envoy's assessment of active or prospective trade between nationID and partnerID.
func EvaluateTradeWith(world *WorldState, nationID, partnerID string) EnvoyTradeReport {
	if world == nil {
		return EnvoyTradeReport{}
	}
	me := world.Nations[nationID]
	them := world.Nations[partnerID]
	if me == nil || them == nil || !me.Alive || !them.Alive {
		return EnvoyTradeReport{}
	}

	active := world.HasTradePact(nationID, partnerID)
	var flow PairTradeFlow
	if active {
		flow = ComputeWorldTradeFlows(world, nil)[nationID].Pairs[partnerID]
	} else {
		// Preview with a shallow copy adding this pact
		sim := *world
		sim.annualTrade = nil
		sim.TradePacts = append(slices.Clone(world.TradePacts), MakePair(nationID, partnerID))
		flow = ComputeWorldTradeFlows(&sim, nil)[nationID].Pairs[partnerID]
	}

	domThem := computeDomesticGrain(them, world, 1.0, -1.0)
	themFill := Clamp(them.GrainStores/math.Max(1.0, them.GranaryCapacity()), 0.0, 1.15)
	var grainSit string
	switch {
	case domThem.DomesticNet < -5.0 && themFill < 0.35:
		grainSit = "their granaries are running low and their fields fall short of feeding their people"
	case domThem.DomesticNet < -2.0:
		grainSit = "their fields fall short of their needs and they look abroad for grain"
	case themFill < 0.35:
		grainSit = "their granaries stand low and they are eager buyers of grain"
	case themFill >= 0.85 && domThem.DomesticNet >= 25.0:
		grainSit = "their granaries are full and their harvests yield a heavy surplus"
	case domThem.DomesticNet >= 40.0:
		grainSit = "their fields yield a large grain surplus"
	case domThem.DomesticNet >= 10.0:
		grainSit = "their harvests comfortably feed their realm"
	default:
		grainSit = "their grain supply is closely balanced"
	}

	resClause := ""
	if len(flow.Resources) > 0 {
		resClause = " Their merchants also supply " + strings.Join(flow.Resources, " and ") + "."
	}

	var summary, shortTag string
	if active {
		switch {
		case flow.GrainFlow <= -2.0:
			shortTag = fmt.Sprintf("buying %.0fk of our grain", -flow.GrainFlow)
			summary = fmt.Sprintf(
				"Our merchants ship roughly %.0fk of our surplus grain to %s each year for %.0f %s (about %.0f %s/yr in all with general commerce).%s",
				-flow.GrainFlow, them.ShortName, flow.GrainCoin, me.CurrencyName, flow.NetCoin, me.CurrencyName, resClause,
			)
		case flow.GrainFlow >= 2.0:
			shortTag = fmt.Sprintf("selling us %.0fk grain", flow.GrainFlow)
			if flow.NetCoin >= 0 {
				summary = fmt.Sprintf(
					"Merchants bring roughly %.0fk grain from %s into our granaries each year; paying %.0f %s for those cargoes leaves about +%.0f %s/yr in net trade coin.%s",
					flow.GrainFlow, them.ShortName, -flow.GrainCoin, me.CurrencyName, flow.NetCoin, me.CurrencyName, resClause,
				)
			} else {
				summary = fmt.Sprintf(
					"Merchants bring roughly %.0fk grain from %s into our granaries each year, costing about %.0f %s/yr net after general commerce.%s",
					flow.GrainFlow, them.ShortName, -flow.NetCoin, me.CurrencyName, resClause,
				)
			}
		default:
			shortTag = "goods & coin"
			summary = fmt.Sprintf(
				"With %s, little grain changes hands; merchants exchange crafts and wares for roughly %.0f %s/yr.%s",
				grainSit, flow.NetCoin, me.CurrencyName, resClause,
			)
		}
	} else {
		switch {
		case flow.GrainFlow <= -2.0:
			shortTag = fmt.Sprintf("would buy %.0fk of our grain", -flow.GrainFlow)
			summary = fmt.Sprintf(
				"Envoys report %s: a trade pact would unload roughly %.0fk of our surplus grain there each year for coin (about %.0f %s/yr total).%s",
				grainSit, -flow.GrainFlow, flow.NetCoin, me.CurrencyName, resClause,
			)
		case flow.GrainFlow >= 2.0:
			shortTag = fmt.Sprintf("would send us %.0fk grain", flow.GrainFlow)
			if flow.NetCoin >= 0 {
				summary = fmt.Sprintf(
					"Envoys report %s: a trade pact would draw roughly %.0fk grain into our granaries each year, yielding about +%.0f %s/yr net after paying for the grain.%s",
					grainSit, flow.GrainFlow, flow.NetCoin, me.CurrencyName, resClause,
				)
			} else {
				summary = fmt.Sprintf(
					"Envoys report %s: a trade pact would draw roughly %.0fk grain into our granaries each year, at a net coin outflow of about %.0f %s/yr.%s",
					grainSit, flow.GrainFlow, -flow.NetCoin, me.CurrencyName, resClause,
				)
			}
		default:
			shortTag = "goods & coin only"
			summary = fmt.Sprintf(
				"Envoys report %s: little grain would move between us, though general trade would bring roughly %.0f %s/yr.%s",
				grainSit, flow.NetCoin, me.CurrencyName, resClause,
			)
		}
	}

	return EnvoyTradeReport{
		Active:         active,
		GrainFlow:      RoundTo(flow.GrainFlow, 1),
		MerchCoin:      RoundTo(flow.MerchCoin, 1),
		GrainCoin:      RoundTo(flow.GrainCoin, 1),
		NetCoin:        RoundTo(flow.NetCoin, 1),
		GrainPrice:     flow.GrainPrice,
		Resources:      flow.Resources,
		GrainSituation: grainSit,
		Summary:        summary,
		ShortTag:       shortTag,
	}
}

func computeTradePactGrain(nation *Nation, world *WorldState, g GreerState) float64 {
	_ = g
	return nationTradeFlow(nation, world, 1.0).NetGrain
}

func computeTradeCoinDetailed(nation *Nation, world *WorldState, g GreerState) (tradeCoin, lostTradeCoin float64) {
	_ = g
	f := nationTradeFlow(nation, world, 1.0)
	return f.TotalCoin, f.LostCoin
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

	farmLabor := nation.Smallholders*0.095 + nation.Slaves*(0.078+0.030*nation.EstateShare)
	urbanLabor := nation.UrbanFree * (0.115 + 0.018*float64(t.Mechanics))
	if nation.Policy.LandPolicy == "urban_crafts" {
		urbanLabor *= 1.08
	}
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
	granaryMaint := float64(max(0, nation.Granaries)) * GranaryUpkeepGreer
	baseCapMaint := nonAqCapital*0.70 + g.Aqueducts*0.96 + granaryMaint
	complexityDrag := math.Pow(math.Max(0.0, g.Capital-64.0), 1.24) * 0.25
	// Growing population above 400k/province puts rising wear on roads, cisterns, and public works
	popOver := math.Max(0.0, nation.TotalPopulation()-float64(max(1, nation.Provinces))*400.0)
	popWorksStrain := popOver * (0.0045 + g.Capital*0.00008)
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

	maintenance := math.Max(0.0, (baseCapMaint+complexityDrag+popWorksStrain+milMaint)*maintMult-nation.RepairFund)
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
		MaintPopStrain:       RoundTo(popWorksStrain*maintMult, 1),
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
	dom := computeDomesticGrain(nation, world, weatherMult, warDisruption)
	tf := nationTradeFlow(nation, world, weatherMult)
	tradeGrainInflow := tf.NetGrain
	totalTradeInflow := tradeGrainInflow + dom.Fisheries
	net := dom.Harvest + totalTradeInflow - dom.TotalNeed

	return GrainBalance{
		Harvest:          RoundTo(dom.Harvest, 1),
		TradeInflow:      RoundTo(totalTradeInflow, 1),
		TradePactsGrain:  RoundTo(tradeGrainInflow, 1),
		TradePactsCoin:   RoundTo(tf.GrainCoin, 1),
		Fisheries:        RoundTo(dom.Fisheries, 1),
		PopNeed:          RoundTo(dom.PopNeed, 1),
		ArmyNeed:         RoundTo(dom.ArmyNeed, 1),
		PrisonerNeed:     RoundTo(dom.PrisonerNeed, 1),
		TotalNeed:        RoundTo(dom.TotalNeed, 1),
		WarDisruptionPct: RoundTo(dom.WarDisruptionPct, 1),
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

	urbanCraftMult := 1.0
	if p.LandPolicy == "urban_crafts" {
		urbanCraftMult = 1.12
	}
	ruralCoin := nation.Smallholders * 0.065 * (0.25 + 0.75*nation.Monetization) * (1.0 + roadBonus)
	urbanCoin := nation.UrbanFree * (0.175 + 0.022*float64(t.Mechanics)) * (0.45 + 0.55*nation.Monetization) * indMult * (1.0 + harborBonus) * urbanCraftMult
	estateCoin := nation.Slaves * nation.EstateShare * 0.115 * (0.35 + 0.65*nation.Monetization)
	mineCoin := (g.MineReserves/75.0)*42.0*(0.5+0.5*nation.Monetization)*(1.0+roadBonus) +
		float64(world.ProvinceCountsByKind(nation.ID)["mining"])*3.5
	tradeCoin := 0.0
	tributeIn, tributeOut := 0.0, 0.0
	if world != nil {
		// Use stable baseline merchandise coin (not standing-army-sensitive grain export windfalls)
		tradeCoin = nationTradeFlow(nation, world, 1.0).MerchCoin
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
	capitalCoin := (nonAqCapital*0.44+g.Aqueducts*0.68)*capStanceMult + float64(max(0, nation.Granaries))*GranaryUpkeepCoin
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
	// Exporting surplus grain via trade pacts is optional; when calculating levy capacity, count fisheries and any net imports.
	availGrain := gb.Harvest + math.Max(gb.Fisheries, gb.TradeInflow) - gb.PopNeed - gb.PrisonerNeed - mountedGrain + grainBuf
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
	// Coastal and trading realms can spend surplus coin to buy sea/caravan grain for their people and garrisons.
	if (n.IsCoastal || len(world.TradePartnersOf(n.ID)) > 0) && availCoin > 0 {
		gPrice := math.Max(1.0, GrainPrice(n, world))
		effectiveCoin := availCoin + availGrain*gPrice
		if effectiveCoin > 0 && (doc.UpkeepCoinPerK+doc.UpkeepGrainPerK*gPrice) > 0 {
			combinedCap := int((effectiveCoin / (doc.UpkeepCoinPerK + doc.UpkeepGrainPerK*gPrice)) * 1000.0)
			if combinedCap > grainCap {
				grainCap = combinedCap
			}
		}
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
	popPressure := (nation.TotalPopulation() / math.Max(1.0, float64(nation.Provinces)*420.0)) * 1.45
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
	case "urban_crafts":
		soilDrain *= 0.94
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

	urbanCraftMult := 1.0
	if p.LandPolicy == "urban_crafts" {
		urbanCraftMult = 1.12
	}
	ruralCoin := nation.Smallholders * 0.065 * (0.25 + 0.75*nation.Monetization) * (1.0 + roadBonus)
	urbanCoin := nation.UrbanFree * (0.175 + 0.022*float64(t.Mechanics)) * (0.45 + 0.55*nation.Monetization) * indMult * (1.0 + harborBonus) * urbanCraftMult
	estateCoin := nation.Slaves * nation.EstateShare * 0.115 * (0.35 + 0.65*nation.Monetization)
	mineCoin := (g.MineReserves/75.0)*42.0*(0.5+0.5*nation.Monetization)*(1.0+roadBonus) +
		float64(world.ProvinceCountsByKind(nation.ID)["mining"])*3.5
	tradeFlow := nationTradeFlow(nation, world, weatherMult)
	tradeCoin, lostTradeCoin := tradeFlow.TotalCoin, tradeFlow.LostCoin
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
	capitalCoin := (nonAqCapital*0.44+g.Aqueducts*0.68)*capStanceMult + float64(max(0, nation.Granaries))*GranaryUpkeepCoin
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

	preOverflowNet := grainNet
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
		// Account for depressed prices if the ruler already unloaded heavy grain on the market this year
		satDepth := grainMarketDepth(nation, world)
		satMult := math.Max(0.30, 1.0/(1.0+nation.GrainSoldThisYear/math.Max(1.0, satDepth)))
		marketSale := exported * nation.Monetization * 1.10 * nation.CoinPurity * satMult
		nation.Treasury += marketSale
		coinNet += marketSale
		nation.GrainStores = capLimit
		if spoiled >= 12.0 && nation.ID == world.PlayerID {
			notes = append(notes, fmt.Sprintf(
				"Granary overflow: %.0fk surplus grain spoiled for want of storehouses and shipping (%.0fk sold abroad for %.0f %s). Build more granaries, sell excess on the market, or trade with grain-hungry realms.",
				spoiled, exported, marketSale, nation.CurrencyName,
			))
		}
	}
	nation.GrainSoldThisYear = 0.0

	nation.LastCoinNet = RoundTo(coinNet, 1)

	// Famine check
	famine := false
	famineDeathsK := 0.0
	if nation.GrainStores < 0 {
		famine = true
		shortfall := math.Abs(nation.GrainStores)
		nation.GrainStores = 0.0
		mortality := math.Min(0.11, 0.025+shortfall/math.Max(80.0, nation.TotalPopulation()*0.25))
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
	freeBirthRate := 0.031
	freeDeathRate := math.Max(0.014, 0.022-float64(t.Philosophy)*0.0012)
	if weatherMult >= 1.05 {
		freeBirthRate += 0.003
	}
	if activeWars > 0 {
		freeBirthRate -= 0.004
		freeDeathRate += 0.004
	}
	if g.CollapseStage >= 3 {
		freeBirthRate -= 0.004
		freeDeathRate += 0.004
	}
	// Sustained grain surpluses & full granaries encourage larger families and urban growth,
	// which over 10-20 years consume more grain and strain public works.
	abundanceBirthBoost := 0.0
	if !famine {
		fillRatio := Clamp(nation.GrainStores/math.Max(1.0, capLimit), 0.0, 1.0)
		surplusRatio := preOverflowNet / math.Max(20.0, grainEst.PopNeed)
		if surplusRatio > 0.06 || fillRatio > 0.55 {
			abundanceBirthBoost = Clamp(math.Max(0.0, surplusRatio-0.06)*0.028, 0.0, 0.012) +
				Clamp(math.Max(0.0, fillRatio-0.55)*0.015, 0.0, 0.006)
			abundanceDeathCut := Clamp(math.Max(0.0, surplusRatio-0.06)*0.005+math.Max(0.0, fillRatio-0.60)*0.003, 0.0, 0.0025)
			freeBirthRate += abundanceBirthBoost
			freeDeathRate = math.Max(0.012, freeDeathRate-abundanceDeathCut)
		}
		if abundanceBirthBoost >= 0.009 && nation.ID == world.PlayerID && world.Year%4 == 0 {
			notes = append(notes, "Abundant grain and full granaries encouraged larger families and growing towns, which will consume more grain and weigh harder upon our public works in years to come.")
		}
	}
	// Logistic density moderation: once a realm exceeds ~520k people per province, crowding gently slows
	// further natural increase rather than exploding exponentially into sudden carrying-capacity collapse.
	popPerProv := nation.TotalPopulation() / math.Max(1.0, float64(max(1, nation.Provinces)))
	if popPerProv > 520.0 {
		crowdDrag := Clamp((popPerProv-520.0)*0.000038, 0.0, 0.018)
		freeBirthRate = math.Max(0.016, freeBirthRate-crowdDrag)
	}
	if famine {
		freeBirthRate *= 0.50
	}
	smallBirthBonus := 0.0
	if p.LandPolicy == "favor_smallholders" {
		smallBirthBonus = 0.0025
	}
	slaveBirthRate := 0.020 + abundanceBirthBoost*0.25
	if popPerProv > 520.0 {
		slaveBirthRate = math.Max(0.014, slaveBirthRate-Clamp((popPerProv-520.0)*0.000015, 0.0, 0.006))
	}
	slaveDeathRate := 0.019
	if p.SlaveryPolicy == "expand_slavery" {
		slaveDeathRate += 0.004
	}
	if famine {
		slaveBirthRate *= 0.45
	}

	cov := AqueductCoverage(nation)
	urbanDeathAdj := 0.0025 - 0.0038*math.Min(1.1, cov)

	birthsSmall := nation.Smallholders * (freeBirthRate + smallBirthBonus)
	deathsSmall := nation.Smallholders * freeDeathRate
	birthsUrban := nation.UrbanFree * (freeBirthRate + 0.0015)
	deathsUrban := nation.UrbanFree * math.Max(0.010, freeDeathRate+urbanDeathAdj)
	birthsSlaves := nation.Slaves * slaveBirthRate
	deathsSlaves := nation.Slaves * slaveDeathRate

	if !famine {
		nation.Smallholders = math.Max(40.0, nation.Smallholders+birthsSmall-deathsSmall)
		nation.UrbanFree = math.Max(20.0, nation.UrbanFree+birthsUrban-deathsUrban)
		nation.Slaves = math.Max(0.0, nation.Slaves+birthsSlaves-deathsSlaves)
		// Cheap abundant grain, crowded rural lands, or active town charters draw surplus country folk into the cities
		ruralDensity := (nation.Smallholders + nation.Slaves) / math.Max(1.0, float64(max(1, nation.Provinces)))
		migRate := 0.0
		if abundanceBirthBoost >= 0.005 {
			migRate += abundanceBirthBoost * 0.65
		}
		if ruralDensity > 240.0 {
			migRate += math.Min(0.014, (ruralDensity-240.0)*0.00012)
		}
		if p.LandPolicy == "urban_crafts" {
			migRate += 0.022
		}
		if migRate > 0 && nation.Smallholders > 120.0 {
			// Healthy, well-watered towns attract rural migrants; pestilent unsewered slums repel them
			covFloor := 0.15
			if p.LandPolicy == "urban_crafts" {
				covFloor = 0.35
			}
			migRate *= Clamp(cov, covFloor, 1.15)
			migrated := math.Min(nation.Smallholders-120.0, nation.Smallholders*migRate)
			nation.Smallholders -= migrated
			nation.UrbanFree += migrated
		}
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
		disp := math.Min(nation.Smallholders*latifundiaFrac, math.Max(0.0, nation.Smallholders-80.0))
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
		displaced := math.Min(nation.Smallholders*dispFrac, math.Max(0.0, nation.Smallholders-80.0))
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
		foreignSlaveShare := restiveWeightK / math.Max(20.0, nation.Slaves)
		foreignPopShare := restiveWeightK / math.Max(100.0, nation.TotalPopulation())
		foreignRestivePressure = math.Min(36.0, foreignSlaveShare*110.0+foreignPopShare*240.0+restiveWeightK*1.25)
	}

	switch p.SlaveryPolicy {
	case "expand_slavery":
		nation.Slaves *= 1.028
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest+2.4+foreignRestivePressure*0.22, 0.0, 100.0)
	case "restrict_manumit":
		// Free gradual share of domestic (non-foreign-captive) slaves, plus eligible foreign slaves held >= 3 yrs
		domesticSlaves := math.Max(0.0, nation.Slaves-foreignSlavesK)
		if domesticSlaves > 20.0 {
			freedDom := math.Min(domesticSlaves-20.0, domesticSlaves*0.045)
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
		// Manumission eases domestic servile unrest, though newly enslaved war captives
		// (who cannot yet be freed) still keep unrest above a restiveness floor.
		if foreignRestivePressure > 0 {
			restiveFloor := math.Min(35.0, foreignRestivePressure*0.75)
			if nation.SlaveUnrest > restiveFloor {
				nation.SlaveUnrest = math.Max(restiveFloor, nation.SlaveUnrest-3.0+foreignRestivePressure*0.16)
			} else {
				nation.SlaveUnrest = math.Min(restiveFloor, nation.SlaveUnrest+foreignRestivePressure*0.22)
			}
		} else {
			nation.SlaveUnrest = nation.SlaveUnrest - 3.0
		}
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest, 0.0, 100.0)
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

	if restiveHeadcountK >= 1.5 && nation.SlaveUnrest >= 1.0 {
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
	craftMonet := 0.0
	if p.LandPolicy == "urban_crafts" {
		craftMonet = 0.04
	}
	targetMonet := Clamp(
		0.15+(nation.UrbanFree/math.Max(1.0, nation.TotalPopulation()))*0.65+float64(t.Civic)*0.05+float64(len(world.TradePartnersOf(nation.ID)))*0.04+math.Min(0.09, g.Roads*0.003)+craftMonet,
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
	if nation.UrbanFree > 400.0 && cov < 0.45 {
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
