package game

import (
	"fmt"
	"math"
)

// Religion as a weapon between realms.
//
// A realm can send missionaries abroad to spread its own state faith (the "spread_faith"
// operation), and can strike at another realm's temples and priests ("strike_temples").
//
//   - Where a state leans little on its priesthood, an attack on its temples does nothing worth
//     the cost, so it is not offered. But such a state is open ground for missionaries, and a
//     zealous foreign faith that takes root there breeds strife.
//   - Where throne and temple are close, missionaries make slow and dangerous progress, but the
//     state can be shaken by burning its shrines and carrying off its priests, and by whatever
//     foreign faith does get in.
//   - A realm whose people follow an attacker's faith in numbers is easier for that attacker to
//     conquer: co-religionists inside may open a gate, fire a barracks or breach a wall. This is
//     never certain, depends on how zealous the faith is, and at most roughly cancels what the
//     walls give the defender. It is always followed by reprisals against that faith.

// strifeOutbreakShare is the following a zealous foreign faith needs before it comes to open
// fighting in the streets. No realm starts with so large a foreign following.
const strifeOutbreakShare = 0.20

// FaithWords names a faith as it reads in a sentence ("the Eternal Flame", "Ba'al-Melqart").
func FaithWords(faithID string) string {
	name := Religions[faithID].ShortName
	if name == "Eternal Flame" || name == "Solar Canon" {
		return "the " + name
	}
	return name
}

// maxMissionShare is as far as preaching alone can carry a foreign faith.
const maxMissionShare = 0.45

// spreadFaith converts part of target's people to actor's state faith. It returns the share
// gained (0..1) and the faith's short name.
func spreadFaith(actor, target *Nation, rng *RNG) (float64, string) {
	faith := actor.Religion.StateReligionID
	spec := Religions[faith]
	sway := target.Religion.PriesthoodInfluence / 100.0
	delta := (0.025 + 0.035*spec.ConversionPower) * (1.0 - 0.55*sway) * rng.Uniform(0.8, 1.2)
	if Religions[target.Religion.StateReligionID].Intolerant {
		delta *= 0.75
	}
	// The first converts come easily; each further one is harder won.
	have := target.Religion.FaithShares[faith]
	delta *= math.Max(0.0, 1.0-have/maxMissionShare)
	room := math.Max(0.0, maxMissionShare-have)
	gained := target.Religion.ConvertToward(faith, math.Min(delta, room))

	// The target's priests take alarm in proportion to their standing; the streets grow a little tenser.
	target.Religion.PriesthoodSatisfaction = Clamp(target.Religion.PriesthoodSatisfaction-(2.0+6.0*sway), 0.0, 100.0)
	target.Stability = Clamp(target.Stability-1.0, 0.0, 100.0)
	return gained, FaithWords(faith)
}

// strikeTemples burns shrines, loots offerings and carries priests off to the actor's realm.
// How hard it shakes the target depends on how much its state leans on its temples.
func strikeTemples(world *WorldState, actor, target *Nation, rng *RNG) (priests int, loot float64) {
	r := &target.Religion
	sway := r.PriesthoodInfluence / 100.0
	r.TempleNetwork = Clamp(r.TempleNetwork-rng.Uniform(6.0, 12.0), 5.0, 100.0)
	loot = RoundTo(math.Min(60.0, r.TempleWealth*0.25), 1)
	r.TempleWealth -= loot
	actor.Treasury += loot
	priests = rng.Range(2, 5)
	world.CapturePriests(actor.ID, target.ID, priests)
	r.PriesthoodSatisfaction = Clamp(r.PriesthoodSatisfaction-(6.0+float64(priests)), 0.0, 100.0)
	r.PriesthoodInfluence = Clamp(r.PriesthoodInfluence-2.0, 5.0, 100.0)
	target.Stability = Clamp(target.Stability-(3.0+7.0*sway), 0.0, 100.0)
	return priests, loot
}

// FaithFollowing returns what share (0..1) of host's people follow other's state faith, when that
// faith is not the host's own. A sister branch of the host's faith counts for less: its
// followers have less quarrel with the state.
func FaithFollowing(host, other *Nation) (share float64, faithID string) {
	faithID = other.Religion.StateReligionID
	if faithID == host.Religion.StateReligionID {
		return 0, faithID
	}
	share = host.Religion.FaithShares[faithID]
	if ReligionsShareParent(faithID, host.Religion.StateReligionID) {
		share *= 0.4
	}
	return share, faithID
}

// FifthColumnChance is the chance that followers of the attacker's faith inside the defender's
// realm act for the attacker in a battle for the defender's land.
func FifthColumnChance(attacker, defender *Nation) float64 {
	share, faith := FaithFollowing(defender, attacker)
	if share < 0.08 {
		return 0
	}
	return Clamp(share*2.0*Religions[faith].Zeal, 0.0, 0.55)
}

// fifthColumn decides whether co-religionists inside the defender's realm help the attacker in
// this battle, applies what they do and the reprisals that follow, and returns the factor by
// which the defender's wall bonus is multiplied for the battle, with an account of what happened
// ("" if nothing did). The factor ranges from about 0.4 down to -0.2: at worst the walls are
// slightly worse than no walls at all.
func fifthColumn(world *WorldState, attacker, defender *Nation, defRegulars *int, rng *RNG) (wallFactor float64, note string) {
	chance := FifthColumnChance(attacker, defender)
	if chance <= 0 || rng.Float64() >= chance {
		return 1.0, ""
	}
	faith := Religions[attacker.Religion.StateReligionID]
	who := fmt.Sprintf("Followers of %s inside %s", FaithWords(faith.ID), defender.ShortName)
	wallFactor = 1.0

	act := rng.Range(1, 3)
	if act == 2 && (defRegulars == nil || *defRegulars <= 0) {
		act = 1 // no soldiers in barracks to burn out: they go for the gate instead
	}
	switch act {
	case 1: // a gate opened
		wallFactor = 1.0 - rng.Uniform(0.6, 1.2)
		note = fmt.Sprintf("FIFTH COLUMN! %s threw open a postern gate to %s's host, rendering the outer walls all but useless.", who, attacker.ShortName)
	case 2: // the barracks fired
		lost := 0
		if defRegulars != nil && *defRegulars > 0 {
			lost = min(*defRegulars, max(100, int(float64(*defRegulars)*rng.Uniform(0.04, 0.08))))
			*defRegulars -= lost
			defender.StandingTroops = max(0, defender.StandingTroops-lost)
			defender.RemoveTroopsProportionally(lost)
		}
		defender.ArmyTraining = Clamp(defender.ArmyTraining-2.0, 20.0, 100.0)
		wallFactor = 0.7
		note = fmt.Sprintf("FIFTH COLUMN! %s set fire to the barracks on the eve of battle, costing %s soldiers in the flames and tumult.", who, FormatComma(lost))
	default: // the walls breached from within
		dmg := rng.Uniform(8.0, 15.0)
		defender.Fortifications = Clamp(defender.Fortifications-dmg, 10.0, 100.0)
		wallFactor = 0.7
		note = fmt.Sprintf("FIFTH COLUMN! %s sapped a curtain wall from within so that it collapsed as %s's host advanced.", who, attacker.ShortName)
	}

	// Reprisals: the state turns on that faith, whatever the battle's outcome.
	r := &defender.Religion
	share := r.FaithShares[faith.ID]
	driven := share * rng.Uniform(0.15, 0.30)
	r.FaithShares[faith.ID] = share - driven
	r.FaithShares[r.StateReligionID] += driven
	r.NormalizeShares()
	defender.Stability = Clamp(defender.Stability-rng.Uniform(2.0, 4.0), 0.0, 100.0)
	defender.AssimilationUnrest = Clamp(defender.AssimilationUnrest+1.5, 0.0, 25.0)
	note += fmt.Sprintf(" Fierce reprisals followed in %s, where many of that faith were driven into exile or forced to recant amid bloody tumult.", defender.Capital)
	return wallFactor, note
}

// religiousStrife is the yearly unrest caused by zealous foreign faiths among a realm's people.
// It bites whether or not the state itself cares about religion: the zeal is the minority's.
// It returns the stability lost and, when the trouble is serious, the faith chiefly responsible.
func religiousStrife(nation *Nation) (loss float64, worstFaith string) {
	r := &nation.Religion
	stateParent := Religions[r.StateReligionID].ParentID
	worst := 0.0
	for _, faithID := range ReligionOrder { // in a fixed order, so that the sum is always the same
		share := r.FaithShares[faithID]
		spec := Religions[faithID]
		if faithID == r.StateReligionID || spec.ParentID == stateParent || share <= 0.10 {
			continue
		}
		part := (share - 0.10) * spec.Zeal * 10.0
		loss += part
		if part > worst && share >= strifeOutbreakShare && spec.Zeal >= 0.5 {
			worst, worstFaith = part, faithID
		}
	}
	return math.Min(3.5, loss), worstFaith
}
