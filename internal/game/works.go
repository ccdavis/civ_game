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
		return false, fmt.Sprintf("Need %.0f %s to pay for repairs (have %.0f).", coin, nation.CurrencyName, nation.Treasury)
	}
	nation.Treasury -= coin
	nation.Greer.Forests -= timber
	nation.RepairFund += points
	return true, fmt.Sprintf("Masons and carpenters are hired for the year (-%.0f %s).", coin, nation.CurrencyName)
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
		return true, msg + " It will slow the decay, but not stop it."
	}
	return true, msg + " Unless the year goes badly, upkeep will be covered."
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
			r.State += ", and much was lost last year"
		case change <= -0.5:
			r.State += ", and some were lost last year"
		case change >= 0.5:
			r.State += ", and they grew last year"
		default:
			r.State += ", and they held steady last year"
		}
	}
	switch {
	case m < 0:
		r.Tone = "bad"
		r.State += ". Their upkeep takes more than the realm produces, and what is not repaired falls into ruin."
	case m < safeMargin:
		r.Tone = "warn"
		r.State += ". We can only just keep them up. One bad harvest would leave repairs undone."
	case m < 0.40:
		r.State += ". Their upkeep is covered, with a fair margin to spare."
	default:
		r.State += ". Their upkeep is easily covered."
	}

	if nation.RepairFund > 0 {
		r.State += " Repairs are paid for, this year only."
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
	r.Weighs = fmt.Sprintf("Most of the upkeep goes to the roads and buildings themselves. The army, ships and walls take %s of it.", part(bd.MaintMilitary))
	if bd.MaintComplexity >= bd.Maintenance*0.06 {
		r.Weighs += " There are now so many that managing them is a burden in itself."
	}
	if bd.DepletionOverheadPct >= 4 {
		scarce := "ore"
		if n.Greer.Forests < 55 {
			scarce = "timber"
		}
		r.Weighs += fmt.Sprintf(" Scarce %s makes every repair dearer.", scarce)
	}

	if m < safeMargin { // with plenty to spare there is nothing to advise
		r.Help = worksHelp(world, n, bd)
	}
	r.stanceHints(world, n, m, bd.Surplus)

	points, coin, _ := quoteRepairs(n, world)
	r.RepairCoin = coin
	switch {
	case m >= safeMargin:
		r.RepairNote = "Not needed: upkeep is covered."
	case bd.Surplus >= 0:
		r.RepairNote = "Guards against a bad harvest, this year only."
	case bd.Surplus+points >= 0:
		r.RepairNote = "Would cover this year's shortfall, but not next year's."
	default:
		r.RepairNote = "Would cover part of this year's shortfall."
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
		add("Letting some works go. It eases upkeep more every year it is kept up.", false, func(c *Nation) {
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
			addGain("Another trade pact.", outMult)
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
		addGain(fmt.Sprintf("Peace with %s. War disrupts the fields and workshops.", strings.Join(names, " or ")), gain)
	}
	if n.Stability < 60 {
		add("Calmer people. A festival or lower taxes would have them working again.", false, func(c *Nation) { c.Stability += 8 })
	}
	if n.Greer.SoilFertility < 75 {
		add("Better soil. Improve the farmland or rest the fields.", true, func(c *Nation) { c.Greer.SoilFertility += 8 })
	}
	if n.Greer.Forests < 55 {
		add("More forest, for timber. Building nothing new and resting the fields let it grow back.", true, func(c *Nation) { c.Greer.Forests += 8 })
	}
	if n.Tech.Civic < 5 && n.Tech.Focus != "civic" {
		add("Learning in civics and finance, which makes everything cheaper to run.", true, func(c *Nation) { c.Tech.Civic++ })
	}
	if n.StandingTroops >= 2000 {
		add("A smaller army, by a thousand soldiers.", false, func(c *Nation) { c.StandingTroops -= 1000 })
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
		r.Stances["expand"] = "There is nothing to spare to build with."
	case ahead < thinMargin:
		r.Stances["expand"] = "We could not carry it for long."
	case ahead < 0.30:
		r.Stances["expand"] = "We could carry a little more, but only a little."
	default:
		r.Stances["expand"] = "We can well afford it for some years."
	}

	switch ahead := last(projectMargins(n, world, "maintain", years)); {
	case now < 0:
		r.Stances["maintain"] = "They will go on crumbling."
	case ahead < 0:
		r.Stances["maintain"] = "Upkeep will outrun us within a few years."
	case ahead < safeMargin:
		r.Stances["maintain"] = "We can just manage it, in ordinary years."
	default:
		r.Stances["maintain"] = "We can keep this up."
	}

	hint := "It would help, but not soon make us safe."
	for i, m := range projectMargins(n, world, "retrench", years) {
		if m >= safeMargin {
			hint = fmt.Sprintf("Upkeep would be safely covered in about %d %s.", i+1, Pluralize(i+1, "year", "years"))
			break
		}
	}
	if now >= safeMargin {
		hint = "There is no need of it now."
	}
	r.Stances["retrench"] = hint
}
