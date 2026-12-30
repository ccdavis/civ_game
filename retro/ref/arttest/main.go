// Command arttest prints the words the Go game's art package gives for the capital cities and for
// finished battles, for the retro port's art.cpp (CityWords, ResultWords) to match line for line.
//
// Run it from the top of the module:
//
//	go run ./retro/ref/arttest
//
// Every line is "<kind> <label>: <words>". There are three parts, in this order:
//
//	city <player> <nation>: ...   a new world for each player (seed 42, 50 years), every capital in it
//	citycase <label>: ...         a new world, one realm's fields set by hand (see cityIn), its capital
//	battle <label>: ...           a new world and a battle result made by hand; "no picture" when
//	                              art.OfResult reports there is none
package main

import (
	"fmt"

	"kalyria/internal/art"
	"kalyria/internal/game"
)

var order = []string{"thalassos", "orestia", "kratos", "ardasha", "qart_melqart", "veldria", "solyma"}
var doctrines = []string{"athenian", "spartan", "roman", "carthaginian", "persian", "macedonian", "frontier"}
var tactics = []string{"phalanx_push", "shield_wall", "skirmish_harass", "flank_cavalry", "feigned_retreat", "irregular_ambush", "orderly_withdraw", "chariot_shock"}

func world(player string) *game.WorldState {
	w, err := game.CreateNewWorld(player, "", 42, 50)
	if err != nil {
		panic(err)
	}
	return w
}

// cityIn is everything art.OfCity reads that changes the words, set by hand.
type cityIn struct {
	works, peak float64 // Greer.Capital, Greer.Peak
	repairFund  float64
	stance      string   // Policy.CapitalStance
	lastSurplus float64  // Greer.LastSurplus
	actions     []string // the world's TurnActionsUsed
	walls       float64  // Fortifications
	temples     float64  // Religion.TempleNetwork
	great       int      // Religion.GreatTemples
	fleet       int      // Fleet (no campaigns are under way, so all of it is at home)
	soil        float64  // Greer.SoilFertility
	forests     float64  // Greer.Forests
	land        string   // Policy.LandPolicy
	stability   float64
	rites       bool // Religion.RitesHeldThisYear
}

var base = cityIn{works: 50, peak: 50, stance: "maintain", walls: 50, temples: 50, fleet: 20, soil: 60, forests: 60, land: "balanced", stability: 60}

// city prints the capital of nation in a new world of player's, with the fields of in applied.
func city(label, player, nation string, in cityIn) {
	w := world(player)
	n := w.Nations[nation]
	n.Greer.Capital, n.Greer.Peak = in.works, in.peak
	n.RepairFund = in.repairFund
	n.Policy.CapitalStance = in.stance
	n.Greer.LastSurplus = in.lastSurplus
	w.TurnActionsUsed = in.actions
	n.Fortifications = in.walls
	n.Religion.TempleNetwork = in.temples
	n.Religion.GreatTemples = in.great
	n.Fleet = in.fleet
	n.Greer.SoilFertility = in.soil
	n.Greer.Forests = in.forests
	n.Policy.LandPolicy = in.land
	n.Stability = in.stability
	n.Religion.RitesHeldThisYear = in.rites
	fmt.Printf("citycase %s: %s\n", label, art.OfCity(w, n).Words())
}

func cities() {
	for _, p := range order {
		w := world(p)
		for _, id := range order {
			fmt.Printf("city %s %s: %s\n", p, id, art.OfCity(w, w.Nations[id]).Words())
		}
	}
}

func cityCases() {
	// Every realm's public works: none, each in turn standing, all fallen, some standing and some fallen.
	for _, id := range order {
		for _, works := range []float64{0, 19.9, 20, 32, 44, 56, 68, 79.9, 80} {
			c := base
			c.works, c.peak = works, 0
			city(fmt.Sprintf("works %s %v", id, works), "thalassos", id, c)
		}
		c := base
		c.works, c.peak = 0, 100
		city(fmt.Sprintf("works %s fallen", id), "thalassos", id, c)
		c.works, c.peak = 44, 68
		city(fmt.Sprintf("works %s 44 of 68", id), "thalassos", id, c)
		c.works, c.peak = 10, 20
		city(fmt.Sprintf("works %s 10 of 20", id), "thalassos", id, c)
	}

	// Building.
	c := base
	c.repairFund = 0.5
	city("building repair fund", "orestia", "kratos", c)
	c = base
	c.stance, c.lastSurplus = "expand", 3
	city("building expand surplus 3", "orestia", "kratos", c)
	c.lastSurplus = 3.5
	city("building expand surplus 3.5", "orestia", "kratos", c)
	c.stance = "retrench"
	city("building retrench surplus 3.5", "orestia", "kratos", c)
	for _, action := range []string{"temple_project", "commission_work", "festival", "drill"} {
		c = base
		c.actions = []string{"survey", action}
		city("action "+action+" mine", "orestia", "orestia", c)
		city("action "+action+" not mine", "orestia", "kratos", c)
		c.stability = 20
		city("action "+action+" mine, unrest", "orestia", "orestia", c)
		city("action "+action+" not mine, unrest", "orestia", "kratos", c)
	}

	// Temples.
	for i, temples := range []float64{0, 24.9, 25, 69.9, 70, 100} {
		c = base
		c.temples = temples
		city(fmt.Sprintf("temples %v", temples), "ardasha", order[i%len(order)], c)
	}
	for _, id := range order {
		for _, great := range []int{-1, 0, 1, 2, 3, 5} {
			c = base
			c.great = great
			c.rites = great == 2
			city(fmt.Sprintf("great temples %s %d", id, great), "ardasha", id, c)
		}
	}

	// Walls, ships, land and order.
	for i, walls := range []float64{0, 11.9, 12, 39.9, 40, 69.9, 70, 100} {
		c = base
		c.walls = walls
		city(fmt.Sprintf("walls %v", walls), "qart_melqart", order[i%len(order)], c)
	}
	for i, fleet := range []int{0, 1, 12, 13, 24, 25, 36, 37, 48, 49, 60, 500} {
		c = base
		c.fleet = fleet
		city(fmt.Sprintf("fleet %d", fleet), "veldria", order[i%len(order)], c)
	}
	for i, soil := range []float64{0, 49.9, 50, 100} {
		c = base
		c.soil = soil
		city(fmt.Sprintf("soil %v", soil), "solyma", order[i%len(order)], c)
		c.land = "fallow_restoration"
		city(fmt.Sprintf("soil %v fallow", soil), "solyma", order[i%len(order)], c)
	}
	for i, forests := range []float64{0, 29.9, 30, 100} {
		c = base
		c.forests = forests
		city(fmt.Sprintf("forests %v", forests), "solyma", order[(i+4)%len(order)], c)
	}
	for i, stability := range []float64{0, 29.9, 30, 100} {
		c = base
		c.stability = stability
		city(fmt.Sprintf("stability %v", stability), "kratos", order[(i+2)%len(order)], c)
	}

	// Everything at once, at its least and at its most.
	for _, id := range order {
		c = cityIn{stance: "retrench", land: "urban_crafts"}
		city("least "+id, id, id, c)
		c = cityIn{works: 100, peak: 100, repairFund: 10, stance: "expand", lastSurplus: 9, actions: []string{"festival", "temple_project", "commission_work"},
			walls: 100, temples: 100, great: 3, fleet: 80, soil: 100, forests: 100, land: "fallow_restoration", stability: 100, rites: true}
		city("most "+id, id, id, c)
	}
}

func round(attackerTactic, defenderTactic string, attackerCasualties, defenderCasualties int) game.BattleRoundReport {
	return game.BattleRoundReport{RoundNum: 1, AttackerTactic: attackerTactic, DefenderTactic: defenderTactic, AttackerCasualties: attackerCasualties, DefenderCasualties: defenderCasualties}
}

// result makes a battle result: who fought where, how many each side began with and lost in all, how
// many of the defenders were militia, and the rounds.
func result(attacker, defender, terrain string, attackerInitial, attackerLosses, defenderInitial, defenderLosses, militiaInitial, militiaLosses int, rounds ...game.BattleRoundReport) game.BattleResult {
	winner := "attacker"
	if attackerLosses > defenderLosses {
		winner = "defender"
	}
	return game.BattleResult{AttackerID: attacker, DefenderID: defender, Terrain: terrain, WinnerSide: winner,
		AttackerInitial: attackerInitial, AttackerLosses: attackerLosses, DefenderInitial: defenderInitial, DefenderLosses: defenderLosses,
		DefenderMilitiaInitial: militiaInitial, DefenderMilitiaLosses: militiaLosses, RoundsFought: len(rounds), RoundReports: rounds}
}

func battle(label string, w *game.WorldState, r game.BattleResult) {
	if pic, ok := art.OfResult(w, r); ok {
		fmt.Printf("battle %s: %s\n", label, pic.Words())
	} else {
		fmt.Printf("battle %s: no picture\n", label)
	}
}

func battles() {
	// Every pair of tactics, with the player attacking and then defending.
	for _, player := range []string{"thalassos", "orestia"} {
		w := world(player)
		for _, at := range tactics {
			for _, dt := range tactics {
				battle(fmt.Sprintf("pair %s %s %s", player, at, dt), w, result("thalassos", "orestia", "plain", 5000, 500, 5000, 500, 0, 0, round(at, dt, 100, 100)))
			}
		}
	}

	// Every doctrine at every tactic, in a battle the player has no part in: the defender is "ours".
	w := world("solyma")
	for _, d := range doctrines {
		w.Nations["ardasha"].DoctrineID, w.Nations["veldria"].DoctrineID = d, d
		for _, t := range tactics {
			battle(fmt.Sprintf("doctrine %s %s", d, t), w, result("ardasha", "veldria", "hills", 4000, 300, 3000, 400, 0, 0, round(t, t, 0, 0)))
		}
	}

	// Each realm's manner, and each kind of ground.
	terrains := []string{"plain", "hills", "pass", "river", "coastal", "siege", "swamp"}
	for i, p := range order {
		foe := order[(i+1)%len(order)]
		battle(fmt.Sprintf("ground %s %s attacking", p, terrains[i]), world(p), result(p, foe, terrains[i], 6000, 600, 5000, 900, 0, 0,
			round("skirmish_harass", "shield_wall", 300, 300), round("phalanx_push", "orderly_withdraw", 300, 600)))
		battle(fmt.Sprintf("ground %s %s defending", p, terrains[i]), world(p), result(foe, p, terrains[i], 6000, 600, 5000, 900, 0, 0,
			round("skirmish_harass", "shield_wall", 300, 300), round("flank_cavalry", "feigned_retreat", 300, 600)))
	}

	// Militia among the defenders: most of them, half of them, few of them, and more lost than came.
	for _, player := range []string{"kratos", "qart_melqart", "veldria"} {
		w = world(player)
		for _, t := range []string{"irregular_ambush", "skirmish_harass", "shield_wall"} {
			battle(fmt.Sprintf("militia %s most %s", player, t), w, result("kratos", "qart_melqart", "siege", 5000, 400, 3000, 300, 2500, 200, round("phalanx_push", t, 50, 60)))
			battle(fmt.Sprintf("militia %s half %s", player, t), w, result("kratos", "qart_melqart", "siege", 5000, 400, 3000, 1000, 1500, 500, round("phalanx_push", t, 50, 60)))
			battle(fmt.Sprintf("militia %s few %s", player, t), w, result("kratos", "qart_melqart", "siege", 5000, 400, 3000, 300, 400, 100, round("phalanx_push", t, 50, 60)))
			battle(fmt.Sprintf("militia %s overlost %s", player, t), w, result("kratos", "qart_melqart", "siege", 5000, 400, 3000, 300, 100, 400, round("phalanx_push", t, 50, 60)))
			battle(fmt.Sprintf("militia %s all %s", player, t), w, result("kratos", "qart_melqart", "siege", 5000, 400, 3000, 300, 3000, 300, round("phalanx_push", t, 50, 60)))
		}
	}

	// The dead of the last round, and which way the line leans.
	for _, player := range []string{"veldria", "solyma"} {
		w = world(player)
		type c struct {
			label                                               string
			attackerInitial, attackerLosses, attackerCasualties int
			defenderInitial, defenderLosses, defenderCasualties int
		}
		for _, x := range []c{
			{"none dead", 1000, 0, 0, 1000, 0, 0},
			{"attackers dead", 1000, 100, 100, 1000, 0, 0},
			{"defenders dead", 1000, 0, 0, 1000, 100, 100},
			{"both dead", 1000, 100, 100, 1000, 100, 100},
			{"attackers pressing", 1000, 10, 10, 1000, 500, 500},
			{"defenders pressing", 1000, 500, 500, 1000, 10, 10},
			{"lean 0.1 against 0.15", 1000, 100, 100, 1000, 150, 150},
			{"lean 0.15 against 0.1", 1000, 150, 150, 1000, 100, 100},
			{"lean 0 against 0.05", 1000, 0, 0, 1000, 50, 50},
			{"lean 0.05 against 0", 1000, 50, 50, 1000, 0, 0},
			{"lean 0.2 against 0.25", 1000, 200, 200, 1000, 250, 250},
			{"lean 0.25 against 0.2", 1000, 250, 250, 1000, 200, 200},
			{"attackers gone", 1000, 1000, 400, 1000, 300, 100},
			{"defenders gone", 1000, 300, 100, 1000, 1000, 400},
			{"both gone", 1000, 1000, 400, 1000, 1000, 400},
			{"more lost than came", 1000, 1200, 400, 1000, 1300, 400},
			{"no one came", 0, 0, 0, 0, 0, 0},
		} {
			battle(fmt.Sprintf("dead %s %s", player, x.label), w, result("veldria", "solyma", "river", x.attackerInitial, x.attackerLosses, x.defenderInitial, x.defenderLosses, 0, 0,
				round("shield_wall", "phalanx_push", 7, 7), round("phalanx_push", "shield_wall", x.attackerCasualties, x.defenderCasualties)))
		}
	}

	// Odd cases: no picture, a tactic the pictures do not know, an army that has not yet chosen one,
	// and a meeting engagement.
	w = world("ardasha")
	battle("no rounds", w, result("ardasha", "solyma", "plain", 1000, 100, 1000, 100, 0, 0))
	battle("no attacker", w, result("nobody", "ardasha", "plain", 1000, 100, 1000, 100, 0, 0, round("phalanx_push", "shield_wall", 10, 10)))
	battle("no defender", w, result("ardasha", "", "plain", 1000, 100, 1000, 100, 0, 0, round("phalanx_push", "shield_wall", 10, 10)))
	battle("unknown tactic ours", w, result("ardasha", "solyma", "plain", 1000, 100, 1000, 100, 0, 0, round("wedge", "shield_wall", 10, 10)))
	battle("unknown tactic theirs", w, result("ardasha", "solyma", "plain", 1000, 100, 1000, 100, 0, 0, round("shield_wall", "wedge", 10, 10)))
	battle("no tactic ours", w, result("ardasha", "solyma", "plain", 1000, 1000, 1000, 100, 0, 0, round("", "shield_wall", 10, 10)))
	battle("no tactic theirs", w, result("ardasha", "solyma", "plain", 1000, 100, 1000, 1000, 0, 0, round("chariot_shock", "", 10, 0)))
	battle("no tactic either", w, result("solyma", "ardasha", "pass", 1000, 100, 1000, 100, 800, 0, round("", "", 0, 10)))
	r := result("ardasha", "solyma", "plain", 1000, 100, 1000, 100, 0, 0, round("flank_cavalry", "chariot_shock", 10, 10))
	r.IsMeetingEngagement = true
	battle("meeting engagement attacking", w, r)
	r = result("solyma", "ardasha", "plain", 1000, 100, 1000, 100, 0, 0, round("flank_cavalry", "chariot_shock", 10, 10))
	r.IsMeetingEngagement = true
	battle("meeting engagement defending", w, r)
}

func main() {
	cities()
	cityCases()
	battles()
}
