package game

import (
	"fmt"
	"math"
)

// What a realm learns from attacks that fail.
//
// A realm does not know how good a neighbour's army is until it has fought it, so its first
// attacks are made on hope. After three failed attacks in a row against the same foe it holds
// back: it sends no army against that foe until its own soldiers are nearly as well drilled and
// clearly more numerous than the foe's home army. Each further failure makes it more cautious.
//
// While it holds back it decides afresh each year, with some chance in it: march again if it
// believes (not always rightly) that it can now win, sue for peace, or wait and keep drilling.

// ChastenedAfter is how many attacks in a row must fail against one foe before a realm holds back.
const ChastenedAfter = 3

// FailedAttacksOn returns how many attacks in a row this realm has lost against foeID.
func (n *Nation) FailedAttacksOn(foeID string) int {
	return n.FailedAttacks[foeID]
}

// RecordAttackOutcome updates what the attacker has learned about the defender. It returns a line
// for the chronicle when a computer-run realm reaches the point of holding back, or "".
func RecordAttackOutcome(world *WorldState, attackerID, defenderID string, attackerWon, attackerLost bool) string {
	atk, dfn := world.Nations[attackerID], world.Nations[defenderID]
	if atk == nil || dfn == nil {
		return ""
	}
	switch {
	case attackerWon:
		delete(atk.FailedAttacks, defenderID)
	case attackerLost:
		if atk.FailedAttacks == nil {
			atk.FailedAttacks = make(map[string]int)
		}
		atk.FailedAttacks[defenderID]++
		if atk.FailedAttacks[defenderID] == ChastenedAfter && atk.Alive && dfn.Alive && attackerID != world.PlayerID {
			return fmt.Sprintf(
				"%s has now failed three times running against %s; chastened by defeat, its commanders will mount no fresh expedition until their soldiers are better drilled and stronger in number.",
				atk.ShortName, dfn.ShortName,
			)
		}
	}
	return ""
}

// HomeTroops returns the soldiers a realm has at home: not committed to campaigns abroad and not
// on the road back from a distant one.
func (w *WorldState) HomeTroops(nationID string) int {
	n := w.Nations[nationID]
	if n == nil {
		return 0
	}
	away := 0
	for _, c := range w.Campaigns {
		if c.AttackerID == nationID {
			away += c.TroopsCommitted
		}
	}
	return max(0, n.StandingTroops-away-w.TroopsOnRoadHome(nationID))
}

// ReadyToAttack reports whether a computer-run realm should send commit soldiers against foe.
// Until it has failed ChastenedAfter times in a row it attacks freely.
func ReadyToAttack(world *WorldState, atk, foe *Nation, commit int) bool {
	streak := atk.FailedAttacksOn(foe.ID)
	if streak < ChastenedAfter {
		return true
	}
	further := float64(streak - ChastenedAfter)
	allowedDrillGap := math.Max(0.0, 10.0-3.0*further)
	if foe.ArmyTraining-atk.ArmyTraining > allowedDrillGap {
		return false
	}
	needed := float64(world.HomeTroops(foe.ID)) * (1.2 + 0.2*further)
	return float64(commit) >= needed
}

// BelievesReadyToAttack is ReadyToAttack as the realm's own commanders judge it. They misjudge
// the foe's drill by up to eight points and its numbers by up to a fifth either way, so a beaten
// realm sometimes marches again too soon and sometimes waits longer than it need.
func BelievesReadyToAttack(world *WorldState, atk, foe *Nation, commit int, rng *RNG) bool {
	streak := atk.FailedAttacksOn(foe.ID)
	if streak < ChastenedAfter {
		return true
	}
	further := float64(streak - ChastenedAfter)
	believedDrill := foe.ArmyTraining + rng.Uniform(-8.0, 8.0)
	if believedDrill-atk.ArmyTraining > math.Max(0.0, 10.0-3.0*further) {
		return false
	}
	believedHome := float64(world.HomeTroops(foe.ID)) * rng.Uniform(0.8, 1.2)
	return float64(commit) >= believedHome*(1.2+0.2*further)
}

// peaceChance is the yearly chance that a beaten realm, not believing it can win, asks for peace
// rather than waiting another year. Each further failure, and trouble at home, makes it likelier.
func peaceChance(nation *Nation, failed int) float64 {
	chance := 0.30 + 0.10*float64(failed-ChastenedAfter)
	if nation.Stability < 42.0 || nation.GrainStores < 20.0 || nation.StandingTroops < 2500 || nation.Greer.CollapseStage >= 3 {
		chance += 0.20
	}
	if nation.Warlikeness >= 8 {
		chance -= 0.10 // proud realms hold out longer
	}
	return Clamp(chance, 0.10, 0.75)
}

// IsChastened reports whether the realm is holding back from any living foe.
func (n *Nation) IsChastened(world *WorldState) bool {
	for foeID, streak := range n.FailedAttacks {
		if streak >= ChastenedAfter {
			if foe := world.Nations[foeID]; foe != nil && foe.Alive {
				return true
			}
		}
	}
	return false
}

// drillCost is what one season of manoeuvres costs.
const drillCost = 35.0

// DrillCeiling is the best training a realm's doctrine can reach by drill.
func DrillCeiling(nation *Nation) float64 {
	return math.Min(98.0, Doctrines[nation.DoctrineID].TrainingBase+14.0)
}

func drillCeiling(nation *Nation) float64 {
	return DrillCeiling(nation)
}

// applyDrill pays for and applies one season of drill, returning the gain and the troops away on campaign.
func applyDrill(nation *Nation, world *WorldState) (gain float64, deployed int) {
	nation.Treasury -= drillCost
	home := nation.StandingTroops
	if world != nil {
		home = world.HomeTroops(nation.ID)
	}
	deployed = max(0, nation.StandingTroops-home)
	homeFrac := Clamp(float64(home)/float64(max(1, nation.StandingTroops)), 0.0, 1.0)
	gain = 6.5 * (0.40 + 0.60*homeFrac)
	nation.ArmyTraining = Clamp(nation.ArmyTraining+gain, 20.0, drillCeiling(nation))
	return gain, deployed
}

// runAIDrill has a computer-run realm drill its army when it can afford to. In peace it keeps its
// soldiers up to its doctrine's ordinary standard; at war, or after being beaten, it drills as
// far as the doctrine allows.
func runAIDrill(nation *Nation, world *WorldState) {
	if nation.StandingTroops <= 0 || nation.Treasury < drillCost+50.0 {
		return
	}
	target := Doctrines[nation.DoctrineID].TrainingBase
	if len(world.EnemiesOf(nation.ID)) > 0 || nation.IsChastened(world) {
		target = drillCeiling(nation)
	}
	if nation.ArmyTraining < target {
		applyDrill(nation, world)
	}
}
