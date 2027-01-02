package game

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

// The public works (Greer.Capital): roads, canals, granaries, walls and offices, and what it takes
// to keep them up. This file holds what the player can do about them and what the steward says of
// them. The yearly reckoning itself is in RunAnnualEconomy.

const (
	thinMargin        = 0.07 // below this share of upkeep to spare, a realm is overextended
	comfortableMargin = 0.12 // above it, a realm in decline recovers
	safeMargin        = 0.20 // above it, a bad harvest can be borne

	repairCoinPerPoint   = 15.0
	repairTimberPerPoint = 0.15
	repairMin            = 4.0  // points of upkeep: the least worth hiring for
	repairMaxShare       = 0.20 // of the whole upkeep: the most that can be done in a year
	scarceForests        = 20.0 // below this, timber for repairs is bought abroad, at a price
)

var workNetworkOrder = []string{"roads", "canals", "aqueducts", "harbors"}

// AqueductCoverage returns the ratio of a realm's aqueduct & sewer network to urban demand (0..1.5).
func AqueductCoverage(n *Nation) float64 {
	g := n.Greer
	g.SyncWorks(n.ID)
	rawNeed := n.UrbanFree * 0.034
	// Above ~1.8M townsfolk (large multi-province empires), aqueduct need scales with diminishing marginal
	// burden so empires do not hit an impossible demand above the overall public works ceiling.
	if rawNeed > 60.0 {
		rawNeed = 60.0 + math.Min(25.0, (rawNeed-60.0)*0.30)
	}
	need := math.Max(10.0, rawNeed)
	return Clamp(g.Aqueducts/need, 0.0, 1.5)
}

// applyWorksChange applies an annual capital delta across the four public works networks according to focus.
// Positive changes concentrate 70% into a focused network (10% each into the rest); negative changes
// (retrenchment) spare the focused priority network, drawing proportionally from the other three first.
func applyWorksChange(g *GreerState, nationID, focus string, change float64) float64 {
	g.SyncWorks(nationID)
	if change == 0 {
		return 0
	}
	before := g.Capital
	focused := focus != "" && focus != "balanced" && g.workPtr(focus) != nil

	if change > 0 {
		add := math.Min(change, math.Max(0.0, 160.0-g.Capital))
		if add <= 0 {
			return 0
		}
		for _, k := range workNetworkOrder {
			share := 0.25
			if focused {
				if k == focus {
					share = 0.70
				} else {
					share = 0.10
				}
			}
			p := g.workPtr(k)
			*p = RoundTo(*p+add*share, 2)
		}
		g.Capital = Clamp(RoundTo(12.0+g.Roads+g.Canals+g.Aqueducts+g.Harbors, 2), 12.0, 160.0)
		g.Peak = math.Max(g.Peak, g.Capital)
		return RoundTo(g.Capital-before, 2)
	}

	drop := math.Min(-change, math.Max(0.0, g.Capital-12.0))
	if drop <= 0 {
		return 0
	}
	if focused {
		otherSum := 0.0
		for _, k := range workNetworkOrder {
			if k != focus {
				otherSum += *g.workPtr(k)
			}
		}
		if otherSum >= drop && otherSum > 0 {
			for _, k := range workNetworkOrder {
				if k != focus {
					op := g.workPtr(k)
					*op = math.Max(0.0, *op-drop*(*op/otherSum))
				}
			}
		} else {
			for _, k := range workNetworkOrder {
				if k != focus {
					*g.workPtr(k) = 0
				}
			}
			rem := drop - otherSum
			if rem > 0 {
				fp := g.workPtr(focus)
				*fp = math.Max(0.0, *fp-rem)
			}
		}
	} else {
		sum := g.Roads + g.Canals + g.Aqueducts + g.Harbors
		if sum > 0 {
			for _, k := range workNetworkOrder {
				op := g.workPtr(k)
				*op = math.Max(0.0, *op-drop*(*op/sum))
			}
		}
	}
	for _, k := range workNetworkOrder {
		op := g.workPtr(k)
		*op = RoundTo(math.Max(0.0, *op), 2)
	}
	g.Capital = Clamp(RoundTo(12.0+g.Roads+g.Canals+g.Aqueducts+g.Harbors, 2), 12.0, 160.0)
	return RoundTo(g.Capital-before, 2)
}

// WorkCommissionQuote describes the current cost and effect of commissioning one major public work.
type WorkCommissionQuote struct {
	Kind           string
	Label          string
	EffectNote     string
	CoinCost       float64
	TimberCost     float64
	OreCost        float64
	ImportedTimber bool
	ImportedOre    bool
	Gain           float64
	PrestigeGain   float64
	SoilGain       float64
	CostText       string
}

// QuoteCommissionPublicWork calculates the coin, timber, and ore required to commission a major work.
// When domestic forests or mines are thin, materials are bought abroad for extra coin (cheaper with a trade partner).
func QuoteCommissionPublicWork(nation *Nation, world *WorldState, kind string) (WorkCommissionQuote, bool) {
	q := WorkCommissionQuote{Kind: kind}
	switch kind {
	case "roads":
		q.CoinCost, q.TimberCost, q.Gain, q.PrestigeGain = 55.0, 1.5, 4.5, 0.5
		q.Label = "paved roads, stone bridges, and post-stations"
		q.EffectNote = "rural and mining dues will flow more freely and armies will muster faster along the highways"
	case "canals":
		q.CoinCost, q.TimberCost, q.Gain, q.SoilGain, q.PrestigeGain = 55.0, 2.0, 4.5, 2.5, 0.5
		q.Label = "irrigation canals, sluices, and flood-dikes"
		q.EffectNote = "the fields will yield richer harvests and endure drought and high water far better"
	case "harbors":
		q.CoinCost, q.TimberCost, q.Gain, q.PrestigeGain = 60.0, 2.0, 4.5, 0.5
		if nation.IsCoastal {
			q.Label = "harbors, public granaries, and market halls"
			q.EffectNote = "granary room is enlarged, sea-borne grain grows cheaper, and harbor commerce thrives"
		} else {
			q.Label = "public granaries and market halls"
			q.EffectNote = "granary room is enlarged, imported grain grows cheaper, and town markets thrive"
		}
	case "aqueducts":
		q.CoinCost, q.TimberCost, q.OreCost, q.Gain, q.PrestigeGain = 95.0, 2.5, 1.5, 5.0, 1.2
		q.Label = "aqueducts, cisterns, and urban sewers"
		q.EffectNote = "clean water will guard the townsfolk against pestilence, though the arches and pipes demand heavy upkeep"
	default:
		return q, false
	}

	_, _, hasTimberPartner, hasOrePartner := TradeEndowmentBonuses(nation, world)
	var extraParts []string
	if nation.Greer.Forests < 14.0+q.TimberCost {
		q.ImportedTimber = true
		if hasTimberPartner {
			q.CoinCost += math.Round(q.TimberCost * 7.0)
			extraParts = append(extraParts, "timber imported via trade pact")
		} else {
			q.CoinCost += math.Round(q.TimberCost * 18.0)
			extraParts = append(extraParts, "timber bought abroad")
		}
		q.TimberCost = 0
	}
	if q.OreCost > 0 && nation.Greer.MineReserves < 5.0 {
		q.ImportedOre = true
		if hasOrePartner {
			q.CoinCost += 12.0
			extraParts = append(extraParts, "stone and lead imported via trade pact")
		} else {
			q.CoinCost += 25.0
			extraParts = append(extraParts, "stone and lead bought abroad")
		}
		q.OreCost = 0
	}

	var parts []string
	parts = append(parts, fmt.Sprintf("%.0f coin", q.CoinCost))
	if q.TimberCost > 0 {
		parts = append(parts, fmt.Sprintf("%.1f timber", q.TimberCost))
	}
	if q.OreCost > 0 {
		parts = append(parts, fmt.Sprintf("%.1f ore", q.OreCost))
	}
	q.CostText = strings.Join(parts, ", ")
	if len(extraParts) > 0 {
		q.CostText += " (" + strings.Join(extraParts, "; ") + ")"
	}
	return q, true
}

// CommissionPublicWork lets the ruler fund a major public works construction project once per year.
func CommissionPublicWork(nation *Nation, world *WorldState, kind string) (bool, string) {
	isPlayer := world != nil && nation.ID == world.PlayerID
	if isPlayer && slices.Contains(world.TurnActionsUsed, "commission_work") {
		return false, "Your master builders have already undertaken a major public work this year."
	}
	nation.Greer.SyncWorks(nation.ID)

	q, ok := QuoteCommissionPublicWork(nation, world, kind)
	if !ok {
		return false, "Unknown public work (choose roads, canals, aqueducts, or harbors)."
	}

	atCap := nation.Greer.Capital >= 160.0
	if atCap {
		if ptr := nation.Greer.workPtr(kind); ptr != nil && *ptr >= 90.0 {
			return false, fmt.Sprintf("Your %s have already reached their fullest extent.", q.Label)
		}
	}

	if nation.Treasury < q.CoinCost {
		return false, fmt.Sprintf("Commissioning %s requires %.0f %s (treasury holds %.0f).", q.Label, q.CoinCost, nation.CurrencyName, nation.Treasury)
	}

	nation.Treasury -= q.CoinCost
	if q.TimberCost > 0 {
		nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-q.TimberCost)
	}
	if q.OreCost > 0 {
		nation.Greer.MineReserves = Clamp(nation.Greer.MineReserves-q.OreCost, 0.0, 120.0)
	}
	if q.SoilGain > 0 {
		nation.Greer.SoilFertility = Clamp(nation.Greer.SoilFertility+q.SoilGain, 15.0, 120.0)
	}
	var added float64
	repurposed := false
	if atCap {
		// At the overall public works ceiling, repurpose lesser works from the other networks into this priority.
		g := &nation.Greer
		otherSum := 0.0
		for _, k := range workNetworkOrder {
			if k != kind {
				otherSum += *g.workPtr(k)
			}
		}
		shift := math.Min(q.Gain, otherSum)
		if shift <= 0.1 {
			return false, "Your realm's public works have already reached the utmost extent the land can bear."
		}
		for _, k := range workNetworkOrder {
			if k != kind {
				op := g.workPtr(k)
				*op = RoundTo(math.Max(0.0, *op-shift*(*op/otherSum)), 2)
			}
		}
		fp := g.workPtr(kind)
		*fp = RoundTo(*fp+shift, 2)
		g.Capital = Clamp(RoundTo(12.0+g.Roads+g.Canals+g.Aqueducts+g.Harbors, 2), 12.0, 160.0)
		added = RoundTo(shift, 2)
		repurposed = true
	} else {
		added = nation.Greer.AdjustWork(kind, q.Gain)
	}
	nation.Prestige = Clamp(nation.Prestige+q.PrestigeGain, 0.0, 100.0)
	if isPlayer {
		world.TurnActionsUsed = append(world.TurnActionsUsed, "commission_work")
	}

	costSummary := fmt.Sprintf("-%.0f %s", q.CoinCost, nation.CurrencyName)
	if q.TimberCost > 0 {
		costSummary += fmt.Sprintf(", -%.1f timber", q.TimberCost)
	} else if q.ImportedTimber {
		costSummary += ", timber imported"
	}
	if q.OreCost > 0 {
		costSummary += fmt.Sprintf(", -%.1f ore", q.OreCost)
	} else if q.ImportedOre {
		costSummary += ", ore imported"
	}
	if repurposed {
		return true, fmt.Sprintf("Rebuilt and redirected lesser works into %s (%s; +%.1f network): %s.", q.Label, costSummary, added, q.EffectNote)
	}
	return true, fmt.Sprintf("Commissioned %s (%s; +%.1f works): %s.", q.Label, costSummary, added, q.EffectNote)
}

// worksChange is how much a realm's works grow (or shrink) in a year when upkeep is covered.
func worksChange(g GreerState, stance string, surplus, maint float64) float64 {
	switch {
	case stance == "retrench":
		return -math.Min(math.Max(1.8, g.Capital*0.045), math.Max(0, g.Capital-12.0))
	case stance == "expand" && surplus > 3.0:
		return math.Min(4.2, surplus*0.28)
	case stance == "maintain" && surplus > maint*comfortableMargin:
		// Nothing new is built, but what has fallen into ruin is mended as means allow.
		return math.Min(g.Waste, math.Min(0.8, surplus*0.06))
	}
	return 0
}

// wearResources takes from the forests and mines what a year of the realm's life uses up.
func wearResources(nation *Nation, world *WorldState, activeWars int) {
	g := &nation.Greer
	p := nation.Policy
	forestDrain := g.Capital*0.020 + float64(nation.Fleet)*0.016 + math.Min(1.20, nation.UrbanFree*0.0011)
	mineDrain := 0.45 + nation.Monetization*0.95
	forestRegen := 2.0 + float64(world.ProvinceCountsByKind(nation.ID)["timber"])*0.60
	if p.CapitalStance == "expand" {
		forestDrain += 1.5
		mineDrain += 0.6
	}
	if p.CapitalStance == "retrench" {
		forestRegen += 0.8
	}
	if p.LandPolicy == "fallow_restoration" {
		forestRegen += 0.4
	}
	if activeWars > 0 {
		mineDrain += 0.3
	}
	g.Forests = Clamp(g.Forests+forestRegen-forestDrain, 12.0, 120.0)
	g.MineReserves = Clamp(g.MineReserves-mineDrain, 0.0, 120.0)
}

// quoteRepairs says what hiring masons for the year would cost and how much upkeep they would cover:
// enough to be safe against a bad harvest, within what can be done in a year.
func quoteRepairs(nation *Nation, world *WorldState) (points, coin, timber float64) {
	bd := EstimateGreerBreakdown(nation, world, 1.0, -1.0)
	points = Clamp(bd.Maintenance*safeMargin-bd.Surplus, repairMin, math.Max(repairMin, bd.Maintenance*repairMaxShare))
	coin, timber = points*repairCoinPerPoint, points*repairTimberPerPoint
	_, _, hasTimberPartner, _ := TradeEndowmentBonuses(nation, world)
	if nation.Greer.Forests < scarceForests {
		if hasTimberPartner {
			timber = 0
		} else {
			coin, timber = coin*1.5, 0
		}
	}
	return points, math.Round(coin), timber
}

func fundRepairs(nation *Nation, world *WorldState) (bool, string) {
	points, coin, timber := quoteRepairs(nation, world)
	if nation.Treasury < coin {
		return false, fmt.Sprintf("Hiring repair gangs requires %.0f %s (treasury holds %.0f).", coin, nation.CurrencyName, math.Floor(nation.Treasury))
	}
	nation.Treasury -= coin
	nation.Greer.Forests -= timber
	nation.RepairFund += points
	return true, fmt.Sprintf("Masons and timber-wrights have been hired for the year (-%.0f %s).", coin, nation.CurrencyName)
}

// PayForRepairs has the treasury bear part of the year's upkeep. It buys a year, not a cure.
func PayForRepairs(nation *Nation, world *WorldState) (bool, string) {
	if slices.Contains(world.TurnActionsUsed, "repairs") {
		return false, "You have already paid for repairs this year."
	}
	ok, msg := fundRepairs(nation, world)
	if !ok {
		return false, msg
	}
	world.TurnActionsUsed = append(world.TurnActionsUsed, "repairs")
	if margin(nation, world) < 0 {
		return true, msg + " Their labor will slow the decay, though it cannot halt it altogether."
	}
	return true, msg + " Barring misfortune, the year's upkeep is now provided for."
}

// margin is what a realm has to spare after upkeep, as a share of that upkeep, in an ordinary year.
func margin(nation *Nation, world *WorldState) float64 {
	bd := EstimateGreerBreakdown(nation, world, 1.0, -1.0)
	return bd.Surplus / math.Max(1.0, bd.Maintenance)
}

// projectMargins foresees the margin in each of the coming years under a stance, all else unchanged.
func projectMargins(nation *Nation, world *WorldState, stance string, years int) []float64 {
	n := *nation
	n.Policy.CapitalStance = stance
	wars := len(world.EnemiesOf(n.ID))
	out := make([]float64, 0, years)
	for range years {
		bd := EstimateGreerBreakdown(&n, world, 1.0, -1.0)
		if bd.Surplus >= 0 || stance == "retrench" {
			applyWorksChange(&n.Greer, n.ID, n.Policy.WorksFocus, worksChange(n.Greer, stance, bd.Surplus, bd.Maintenance))
		}
		wearResources(&n, world, wars)
		n.RepairFund = 0 // hired for this year only
		out = append(out, margin(&n, world))
	}
	return out
}

// WorksHelp is one thing that would ease the upkeep.
type WorksHelp struct {
	Text string `json:"text"`
	Size string `json:"size"` // a great deal, a fair amount, a little
	gain float64
}

// WorksNetworkItem summarizes one of the four public works networks in plain language.
type WorksNetworkItem struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Extent         float64 `json:"extent"`
	Note           string  `json:"note"`
	CommissionCost string  `json:"commission_cost,omitempty"`
}

// WorksReport is the steward's account of the public works, in words. Both interfaces show it.
type WorksReport struct {
	Tone       string             `json:"tone"` // good, warn or bad
	State      string             `json:"state"`
	Weighs     string             `json:"weighs"`
	Highlight  string             `json:"highlight,omitempty"` // single noteworthy observation for top-line reports
	Breakdown  string             `json:"breakdown,omitempty"`
	Networks   []WorksNetworkItem `json:"networks,omitempty"`
	Help       []WorksHelp        `json:"help,omitempty"` // most useful first
	Stances    map[string]string  `json:"stances"`        // what to expect of each policy
	RepairCoin float64            `json:"repair_coin"`
	RepairNote string             `json:"repair_note"`
}

func networkExtentWord(v float64) string {
	switch {
	case v >= 24:
		return "vast"
	case v >= 16:
		return "extensive"
	case v >= 10:
		return "sound"
	case v >= 5:
		return "modest"
	default:
		return "scant"
	}
}

// ReportOnWorks has the steward say how the works stand, what weighs on them and what would help.
func ReportOnWorks(world *WorldState, nation *Nation) WorksReport {
	// Judged without any repairs paid for, which last only the year.
	lasting := *nation
	lasting.RepairFund = 0
	lasting.Greer.SyncWorks(lasting.ID)
	n := &lasting
	bd := EstimateGreerBreakdown(n, world, 1.0, -1.0)
	m := bd.Surplus / math.Max(1.0, bd.Maintenance)
	r := WorksReport{Tone: "good", Stances: map[string]string{}}

	cov := AqueductCoverage(n)
	aqHealth := "dangerously wanting for our townsfolk; squalor invites pestilence"
	if n.UrbanFree <= 350.0 {
		switch {
		case cov >= 1.0:
			aqHealth = "ample for our towns, warding off fever"
		case cov >= 0.45:
			aqHealth = "sufficient for our small towns"
		default:
			aqHealth = "wells and cisterns suffice while our towns remain small"
		}
	} else {
		switch {
		case cov >= 1.0:
			aqHealth = "ample for our townsfolk, warding off urban pestilence"
		case cov >= 0.70:
			aqHealth = "adequate for the townsfolk, though growing wards will soon need more"
		case cov >= 0.45:
			aqHealth = "thin for our townsfolk; crowded quarters risk fever"
		}
	}
	canalNote := fmt.Sprintf("%s; enriches harvests and cushions drought", networkExtentWord(n.Greer.Canals))
	if n.Greer.Canals >= 14.0 {
		canalNote = fmt.Sprintf("%s; enriches harvests, cushions drought, and holds river floods", networkExtentWord(n.Greer.Canals))
	}
	harborName := "Harbors, granaries and markets"
	harborNote := fmt.Sprintf("%s; enlarges granaries, trims sea-grain cost, and lifts trade", networkExtentWord(n.Greer.Harbors))
	if !n.IsCoastal {
		harborName = "Public granaries and markets"
		harborNote = fmt.Sprintf("%s; enlarges granaries, eases import cost, and lifts town trade", networkExtentWord(n.Greer.Harbors))
	}
	aqNote := fmt.Sprintf("%s (%.0f%% of urban need); %s", networkExtentWord(n.Greer.Aqueducts), cov*100, aqHealth)
	if n.UrbanFree <= 350.0 {
		aqNote = fmt.Sprintf("%s; %s", networkExtentWord(n.Greer.Aqueducts), aqHealth)
	}
	qRoads, _ := QuoteCommissionPublicWork(n, world, "roads")
	qCanals, _ := QuoteCommissionPublicWork(n, world, "canals")
	qAqueducts, _ := QuoteCommissionPublicWork(n, world, "aqueducts")
	qHarbors, _ := QuoteCommissionPublicWork(n, world, "harbors")
	r.Networks = []WorksNetworkItem{
		{
			ID:             "roads",
			Name:           "Paved roads and bridges",
			Extent:         RoundTo(n.Greer.Roads, 1),
			Note:           fmt.Sprintf("%s; speeds rural taxes, coinage, and overland traffic", networkExtentWord(n.Greer.Roads)),
			CommissionCost: qRoads.CostText,
		},
		{
			ID:             "canals",
			Name:           "Irrigation canals and dikes",
			Extent:         RoundTo(n.Greer.Canals, 1),
			Note:           canalNote,
			CommissionCost: qCanals.CostText,
		},
		{
			ID:             "aqueducts",
			Name:           "Aqueducts, cisterns and sewers",
			Extent:         RoundTo(n.Greer.Aqueducts, 1),
			Note:           aqNote,
			CommissionCost: qAqueducts.CostText,
		},
		{
			ID:             "harbors",
			Name:           harborName,
			Extent:         RoundTo(n.Greer.Harbors, 1),
			Note:           harborNote,
			CommissionCost: qHarbors.CostText,
		},
	}
	r.Breakdown = fmt.Sprintf(
		"Our roads are %s, our irrigation canals %s, our aqueducts and sewers %s (%s), and our %s %s.",
		networkExtentWord(n.Greer.Roads),
		networkExtentWord(n.Greer.Canals),
		networkExtentWord(n.Greer.Aqueducts),
		aqHealth,
		strings.ToLower(harborName),
		networkExtentWord(n.Greer.Harbors),
	)

	// One-line highlight: only mention what a human steward would actually flag to the ruler.
	gb := EstimateGrainBalance(n, world, 1.0, -1.0)
	switch {
	case n.UrbanFree > 350.0 && cov < 0.55:
		r.Highlight = "Crowded quarters are outgrowing our aqueducts and sewers; squalor invites pestilence."
	case n.GrainStores >= n.GranaryCapacity()*0.90 && gb.Net >= 15.0:
		r.Highlight = "Public granaries are nearly full; sell excess grain, trade with grain-hungry realms, rest the fields, or charter towns and workshops to move labor out of farming."
	case n.Greer.Canals >= 14.0 && world != nil && world.ClimatePhase == "Arid Drift":
		r.Highlight = "Our irrigation canals and dikes are cushioning the dry years."
	case n.Greer.Aqueducts >= 14.0 && m < safeMargin:
		r.Highlight = "Our aqueducts guard the city against pestilence, though they claim a heavy share of upkeep."
	case n.Policy.WorksFocus != "" && n.Policy.WorksFocus != "balanced":
		focusNames := map[string]string{
			"roads":     "paved roads and bridges",
			"canals":    "irrigation canals and dikes",
			"aqueducts": "aqueducts and sewers",
			"harbors":   strings.ToLower(harborName),
		}
		if fn, ok := focusNames[n.Policy.WorksFocus]; ok {
			r.Highlight = fmt.Sprintf("Public works are directed chiefly toward %s.", fn)
		}
	}

	// How they stand and which way they are going.
	size := "modest"
	switch {
	case n.Greer.Capital >= 85:
		size = "vast"
	case n.Greer.Capital >= 65:
		size = "extensive"
	case n.Greer.Capital >= 45:
		size = "moderate"
	}
	r.State = fmt.Sprintf("Our public works are %s", size)
	if was := n.Greer.LastCapital; was > 0 {
		switch change := n.Greer.Capital - was; {
		case change <= -4:
			r.State += ", having suffered heavy decay last year"
		case change <= -0.5:
			r.State += ", having lost ground last year"
		case change >= 0.5:
			r.State += ", having grown over the past year"
		default:
			r.State += ", standing much as they did a year ago"
		}
	}
	switch {
	case m < 0:
		r.Tone = "bad"
		r.State += ". Their upkeep now consumes more than the realm produces, leaving neglected works to crumble into ruin."
	case m < safeMargin:
		r.Tone = "warn"
		r.State += ". Revenues barely suffice to maintain them; a single lean harvest would leave repairs undone."
	case m < 0.40:
		r.State += ". Their upkeep is met with a comfortable margin to spare."
	default:
		r.State += ". Their upkeep is easily borne by the realm."
	}

	if nation.RepairFund > 0 {
		r.State += " Emergency repairs have been funded for this year only."
	}

	// What weighs on them.
	part := func(x float64) string {
		switch share := x / math.Max(1.0, bd.Maintenance); {
		case share >= 0.4:
			return "nearly half"
		case share >= 0.28:
			return "about a third"
		case share >= 0.18:
			return "about a fifth"
		case share >= 0.08:
			return "about a tenth"
		}
		return "very little"
	}
	r.Weighs = fmt.Sprintf("The greater part of our upkeep goes to roads, canals, and public halls; the army, fleet, and walls claim %s of the whole.", part(bd.MaintMilitary))
	if n.Greer.Aqueducts >= 14.0 || (n.Greer.Capital > 12.0 && n.Greer.Aqueducts*0.96 >= (n.Greer.Capital-n.Greer.Aqueducts)*0.70*0.32) {
		r.Weighs += " Our aqueducts and sewers claim a heavy share of upkeep, though they guard the city against pestilence."
	}
	if bd.MaintComplexity >= bd.Maintenance*0.06 {
		r.Weighs += " So wide has the fabric of the state grown that its administration has become a burden in itself."
	}
	if bd.MaintPopStrain >= bd.Maintenance*0.04 {
		r.Weighs += " A swelling population wears heavily upon our roads, waterworks, and civic halls."
	}
	if bd.DepletionOverheadPct >= 4 {
		scarce := "ore"
		if n.Greer.Forests < 55 {
			scarce = "timber"
		}
		r.Weighs += fmt.Sprintf(" Scarcity of %s makes every repair dearer.", scarce)
	}

	if m < safeMargin { // with plenty to spare there is nothing to advise
		r.Help = worksHelp(world, n, bd)
	}
	r.stanceHints(world, n, m, bd.Surplus)

	points, coin, _ := quoteRepairs(n, world)
	r.RepairCoin = coin
	switch {
	case m >= safeMargin:
		r.RepairNote = "Unnecessary while ordinary output covers upkeep."
	case bd.Surplus >= 0:
		r.RepairNote = "Provides a safeguard against a poor harvest for this year only."
	case bd.Surplus+points >= 0:
		r.RepairNote = "Covers this year's deficit from the treasury, though next year's burden remains."
	default:
		r.RepairNote = "Offsets part of this year's deficit, slowing the decay."
	}
	return r
}

// worksHelp works out what each remedy open to the realm would be worth, and keeps the best three.
func worksHelp(world *WorldState, n *Nation, now GreerBreakdown) []WorksHelp {
	var all []WorksHelp
	// slow remedies count for half, so that those which act at once come before them.
	add := func(text string, slow bool, change func(n *Nation)) {
		c := *n
		change(&c)
		gain := EstimateGreerBreakdown(&c, world, 1.0, -1.0).Surplus - now.Surplus
		all = append(all, WorksHelp{Text: text, gain: rankGain(gain, slow), Size: sizeWord(gain / math.Max(1.0, now.Maintenance))})
	}
	addGain := func(text string, gain float64) {
		all = append(all, WorksHelp{Text: text, gain: gain, Size: sizeWord(gain / math.Max(1.0, now.Maintenance))})
	}

	if n.Policy.CapitalStance != "retrench" {
		add("Letting some works go. Abandoning lesser roads and buildings steadily lightens our yearly burden.", false, func(c *Nation) {
			for range 2 {
				applyWorksChange(&c.Greer, c.ID, c.Policy.WorksFocus, worksChange(c.Greer, "retrench", 0, 1))
			}
		})
	}
	outMult := now.OutTrade // what our present pacts bring, for judging one more
	if partners := len(world.TradePartnersOf(n.ID)); partners > 0 {
		outMult /= float64(partners)
	} else {
		outMult = (2.6 + n.Monetization*3.0) * n.CoinPurity * 0.9
	}
	for _, id := range OrderedNeighbors(n.ID) {
		if o := world.Nations[id]; o != nil && o.Alive && !world.AtWar(n.ID, id) && !world.HasTradePact(n.ID, id) {
			addGain("Concluding another trade pact with a neighboring power.", outMult)
			break
		}
	}
	if enemies := world.EnemiesOf(n.ID); len(enemies) > 0 {
		disruption, _ := computeWarDisruption(n, world)
		without := math.Max(0.0, disruption-0.045)
		gain := EstimateGreerBreakdown(n, world, 1.0, without).Surplus - now.Surplus
		names := make([]string, len(enemies))
		for i, e := range enemies {
			names[i] = world.Nations[e].ShortName
		}
		addGain(fmt.Sprintf("Making peace with %s. War disrupts field and workshop alike.", strings.Join(names, " or ")), gain)
	}
	if n.Stability < 60 {
		add("Restoring civic quiet. Lower taxes or a public festival would steady labor across town and countryside.", false, func(c *Nation) { c.Stability += 8 })
	}
	if n.Greer.SoilFertility < 75 {
		add("Restoring tired soil. Irrigation works or fallow rotation will replenish the fields.", true, func(c *Nation) { c.Greer.SoilFertility += 8 })
	}
	if n.Greer.Forests < 55 {
		add("Replenishing the woodlands for timber. Pausing new construction and resting the land let the forests recover.", true, func(c *Nation) { c.Greer.Forests += 8 })
	}
	if n.Tech.Civic < 5 && n.Tech.Focus != "civic" {
		add("Advancing civic and fiscal scholarship, which renders public administration thriftier.", true, func(c *Nation) { c.Tech.Civic++ })
	}
	if n.StandingTroops >= 2000 {
		add("Keeping a smaller army by disbanding a thousand soldiers.", false, func(c *Nation) { c.StandingTroops -= 1000 })
	}

	all = slices.DeleteFunc(all, func(h WorksHelp) bool { return h.Size == "" })
	slices.SortStableFunc(all, func(a, b WorksHelp) int { return cmp.Compare(b.gain, a.gain) })
	return all[:min(3, len(all))]
}

func rankGain(gain float64, slow bool) float64 {
	if slow {
		return gain / 2
	}
	return gain
}

func sizeWord(share float64) string {
	switch {
	case share >= 0.075:
		return "a great deal"
	case share >= 0.03:
		return "a fair amount"
	case share >= 0.006:
		return "a little"
	}
	return ""
}

// stanceHints says what to expect of each policy on public works, looking a few years ahead.
func (r *WorksReport) stanceHints(world *WorldState, n *Nation, now, surplus float64) {
	const years = 4
	last := func(ms []float64) float64 { return ms[len(ms)-1] }

	switch ahead := last(projectMargins(n, world, "expand", years)); {
	case surplus <= 3.0:
		r.Stances["expand"] = "The realm has no surplus with which to build."
	case ahead < thinMargin:
		r.Stances["expand"] = "New works would soon outrun our means to maintain them."
	case ahead < 0.30:
		r.Stances["expand"] = "The realm can bear modest new construction, though little more."
	default:
		r.Stances["expand"] = "Our surplus can sustain new construction for years to come."
	}

	switch ahead := last(projectMargins(n, world, "maintain", years)); {
	case now < 0:
		r.Stances["maintain"] = "Existing works will continue to fall into decay."
	case ahead < 0:
		r.Stances["maintain"] = "Upkeep will outstrip our output within a few years."
	case ahead < safeMargin:
		r.Stances["maintain"] = "Adequate in fair years, though vulnerable to a poor harvest."
	default:
		r.Stances["maintain"] = "Well within the realm's means to sustain."
	}

	hint := "Retrenchment would lighten the burden, though not enough on its own to restore safety soon."
	for i, m := range projectMargins(n, world, "retrench", years) {
		if m >= safeMargin {
			hint = fmt.Sprintf("Upkeep would return to a safe margin in roughly %d %s.", i+1, Pluralize(i+1, "year", "years"))
			break
		}
	}
	if now >= safeMargin {
		hint = "Unnecessary while upkeep is well covered."
	}
	r.Stances["retrench"] = hint
}
