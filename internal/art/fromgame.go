package art

import (
	"math"
	"slices"

	"kalyria/internal/game"
)

// OfCity shows a realm's capital as it stands now.
func OfCity(w *game.WorldState, n *game.Nation) City {
	mine := n.ID == w.PlayerID
	did := func(what string) bool { return mine && slices.Contains(w.TurnActionsUsed, what) }
	return City{
		Nation: n.ID, Name: n.Capital,
		Works: n.Greer.Capital, Peak: math.Max(n.Greer.Peak, n.Greer.Capital),
		Building: n.RepairFund > 0 || n.Policy.CapitalStance == "expand" && n.Greer.LastSurplus > 3 || did("temple_project") || did("commission_work"),
		Walls:    n.Fortifications, Temples: n.Religion.TempleNetwork, GreatTemples: n.Religion.GreatTemples,
		Ships: w.FleetAtHome(n.ID), People: n.TotalPopulation(), Soil: n.Greer.SoilFertility, Forests: n.Greer.Forests,
		Fallow: n.Policy.LandPolicy == "fallow_restoration", Order: n.Stability,
		Festival: did("festival"), Rites: n.Religion.RitesHeldThisYear,
		Grain: n.GrainStores / math.Max(1, n.GranaryCapacity()),
	}
}

// OfMuster shows a realm's army on parade.
func OfMuster(w *game.WorldState, n *game.Nation) Muster {
	return Muster{Nation: n.ID, Doctrine: n.DoctrineID, Troops: w.HomeTroops(n.ID), Training: n.ArmyTraining, Walls: n.Fortifications}
}

// OfCamp shows the camp of a campaign.
func OfCamp(w *game.WorldState, c *game.Campaign) Camp {
	n := w.Nations[c.AttackerID]
	return Camp{Nation: n.ID, Doctrine: n.DoctrineID, Home: c.DefenderID, Ruler: n.RulerLocation == c.ID, Sick: c.SickThisYear > 0}
}

// OfMarch shows a foreign army crossing the player's land.
func OfMarch(w *game.WorldState, nation string) March {
	n := w.Nations[nation]
	return March{Artist: w.PlayerID, Nation: n.ID, Name: n.ShortName, Doctrine: n.DoctrineID, Home: w.PlayerID}
}

// OfEnvoys shows an embassy before the player's throne.
func OfEnvoys(w *game.WorldState, nation string) Envoys {
	n := w.Nations[nation]
	return Envoys{Artist: w.PlayerID, Doctrine: w.Nations[w.PlayerID].DoctrineID, Nation: n.ID, Name: n.ShortName}
}

// OfScholars shows the realm's scholars at their present study.
func OfScholars(n *game.Nation) Scholars { return Scholars{Nation: n.ID, Focus: n.Tech.Focus} }

// OfRound shows a battle as one round left it. me and foe are the two hosts as they now stand; with no
// round yet fought they are drawn up and waiting. weAttack says which column of the report is ours.
func OfRound(w *game.WorldState, me, foe game.BattleSideState, terrain string, last *game.BattleRoundReport, weAttack, meeting bool) Battle {
	b := Battle{Artist: w.PlayerID, Home: foe.NationID, Terrain: terrain, Ours: side(w, me), Theirs: side(w, foe)}
	if !weAttack && !meeting {
		b.Home = me.NationID
	}
	if terrain == "coastal" {
		b.Landing = "theirs"
		if weAttack {
			b.Landing = "ours"
		}
	}
	if last == nil {
		return b
	}
	ours, theirs := last.AttackerCasualties, last.DefenderCasualties
	b.Ours.Tactic, b.Theirs.Tactic = last.AttackerTactic, last.DefenderTactic
	if !weAttack {
		ours, theirs = theirs, ours
		b.Ours.Tactic, b.Theirs.Tactic = b.Theirs.Tactic, b.Ours.Tactic
	}
	b.Ours.Fallen, b.Theirs.Fallen = ours, theirs
	b.Edge = lean(ours, me.Troops, theirs, foe.Troops)
	return b
}

func side(w *game.WorldState, s game.BattleSideState) Side {
	return Side{Nation: s.NationID, Name: s.Name, Doctrine: s.DoctrineID, Troops: s.Troops, Militia: s.IsMilitiaForce(), Walls: s.Fortifications, Ruler: s.RulerCommanding && s.NationID == w.PlayerID}
}

// lean turns the losses of a round into how far one side has pushed the other.
func lean(ours, ourTroops, theirs, theirTroops int) float64 {
	a := float64(ours) / math.Max(1, float64(ours+ourTroops))
	b := float64(theirs) / math.Max(1, float64(theirs+theirTroops))
	return math.Max(-1, math.Min(1, (b-a)*6))
}

// OfResult shows how a finished battle of the player's ended: its last round.
func OfResult(w *game.WorldState, r game.BattleResult) (Battle, bool) {
	if len(r.RoundReports) == 0 {
		return Battle{}, false
	}
	weAttack := r.AttackerID == w.PlayerID
	atk, dfn := w.Nations[r.AttackerID], w.Nations[r.DefenderID]
	if atk == nil || dfn == nil {
		return Battle{}, false
	}
	state := func(n *game.Nation, militia, start int, walls float64) game.BattleSideState {
		return game.BattleSideState{NationID: n.ID, Name: n.ShortName, DoctrineID: n.DoctrineID, Troops: start, RegularTroops: max(0, start-militia), MilitiaTroops: militia, Fortifications: walls}
	}
	walls := 0.0
	if r.Terrain == "siege" {
		walls = math.Max(20, dfn.Fortifications)
	}
	a, d := state(atk, 0, max(0, r.AttackerInitial-r.AttackerLosses), 0), state(dfn, r.DefenderMilitiaInitial-r.DefenderMilitiaLosses, max(0, r.DefenderInitial-r.DefenderLosses), walls)
	last := r.RoundReports[len(r.RoundReports)-1]
	if weAttack {
		return OfRound(w, a, d, r.Terrain, &last, true, r.IsMeetingEngagement), true
	}
	return OfRound(w, d, a, r.Terrain, &last, false, r.IsMeetingEngagement), true
}

// OfThreat shows the two armies drawn up before a battle the ruler may join, or call the militia for.
func OfThreat(w *game.WorldState, ev game.BattleEvent) Battle {
	atk, dfn := w.Nations[ev.AttackerID], w.Nations[ev.DefenderID]
	state := func(n *game.Nation, troops, militia int, walls float64) game.BattleSideState {
		return game.BattleSideState{NationID: n.ID, Name: n.ShortName, DoctrineID: n.DoctrineID, Troops: troops + militia, RegularTroops: troops, MilitiaTroops: militia, Fortifications: walls}
	}
	a, d := state(atk, ev.AttackerTroops, 0, 0), state(dfn, ev.DefenderTroops, ev.DefenderMilitiaTroops, dfn.Fortifications)
	if ev.PlayerSide == "attacker" {
		return OfRound(w, a, d, ev.Terrain, nil, true, ev.IsMeetingEngagement)
	}
	return OfRound(w, d, a, ev.Terrain, nil, false, ev.IsMeetingEngagement)
}
