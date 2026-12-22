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
func wearResources(nation *Nation, activeWars int) {
	g := &nation.Greer
	p := nation.Policy
	forestDrain := g.Capital*0.022 + float64(nation.Fleet)*0.018 + nation.UrbanFree*0.018
	mineDrain := 0.45 + nation.Monetization*0.95
	forestRegen := 2.0
	if p.CapitalStance == "expand" {
		forestDrain += 1.6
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
	if nation.Greer.Forests < scarceForests {
		coin, timber = coin*1.5, 0
	}
	return points, math.Round(coin), timber
}

func fundRepairs(nation *Nation, world *WorldState) (bool, string) {
	points, coin, timber := quoteRepairs(nation, world)
	if nation.Treasury < coin {
		return false, fmt.Sprintf("Hiring repair gangs requires %.0f %s (treasury holds %.0f).", coin, nation.CurrencyName, nation.Treasury)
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
			n.Greer.Capital += worksChange(n.Greer, stance, bd.Surplus, bd.Maintenance)
		}
		wearResources(&n, wars)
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

// WorksReport is the steward's account of the public works, in words. Both interfaces show it.
type WorksReport struct {
	Tone       string            `json:"tone"` // good, warn or bad
	State      string            `json:"state"`
	Weighs     string            `json:"weighs"`
	Help       []WorksHelp       `json:"help,omitempty"` // most useful first
	Stances    map[string]string `json:"stances"`        // what to expect of each policy
	RepairCoin float64           `json:"repair_coin"`
	RepairNote string            `json:"repair_note"`
}

// ReportOnWorks has the steward say how the works stand, what weighs on them and what would help.
func ReportOnWorks(world *WorldState, nation *Nation) WorksReport {
	// Judged without any repairs paid for, which last only the year.
	lasting := *nation
	lasting.RepairFund = 0
	n := &lasting
	bd := EstimateGreerBreakdown(n, world, 1.0, -1.0)
	m := bd.Surplus / math.Max(1.0, bd.Maintenance)
	r := WorksReport{Tone: "good", Stances: map[string]string{}}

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
	if bd.MaintComplexity >= bd.Maintenance*0.06 {
		r.Weighs += " So wide has the fabric of the state grown that its administration has become a burden in itself."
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
				c.Greer.Capital += worksChange(c.Greer, "retrench", 0, 1)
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
