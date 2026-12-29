package game

import (
	"fmt"
	"math"
)

// Sickness in armies.
//
// The figures follow what is known of classical armies. Rosenstein puts ordinary deaths from disease
// in the legions of the Republic at some two or three in a hundred a year: fewer than in later ages,
// for many of the diseases that ravaged those had yet to appear. The great killer was the siege, where an
// army lay for months in its own filth. Before Potidaea in 430 BC, 1,050 of 4,000 Athenians died in
// forty days, and sickness destroyed the Carthaginian army outside Syracuse in 396 BC.

//
// Many more fall sick than die. Now and then enough are laid up when a battle comes to be missed: they
// sit out its first round, neither fighting nor falling, and are back in the ranks for the second.

// campRisk is what a year in the field costs an army in health.
type campRisk struct {
	low, high float64 // share lost in an ordinary year
	outbreak  float64 // chance of an epidemic in the camp
	laidUp    float64 // chance that a number are too sick to fight when battle comes
}

// An epidemic in camp kills between these shares of the army.
const outbreakLow, outbreakHigh = 0.10, 0.28

func riskFor(c *Campaign) campRisk {
	switch {
	case c.MarchYearsLeft > 0:
		return campRisk{0.010, 0.025, 0.03, 0} // on the road, never long in one camp
	case c.Objective == "besiege_capital":
		// Worse the longer the siege drags on.
		return campRisk{0.020, 0.050, math.Min(0.24, 0.12+0.06*float64(c.TurnsActive)), 0.30}
	case c.Objective == "conquer_border":
		return campRisk{0.015, 0.035, 0.05, 0.18}
	}
	return campRisk{0.005, 0.015, 0.02, 0.10} // raiders are soon home
}

// campCare is how far medicine and orderly camps lower the risk: 1 is no help at all.
func campCare(n *Nation) float64 {
	care := 1.0 - 0.08*float64(min(5, n.Tech.Philosophy))
	if n.DoctrineID == "roman" { // the entrenched camp, with its latrines and clean water
		care *= 0.8
	}
	return care
}

// campaignSickness takes the year's toll of disease from every army in the field, before the
// season's battles are fought. It returns what the player should hear of their own armies, and news of
// epidemics in other camps.
func (w *WorldState) campaignSickness() (player, news []string) {
	// Its own dice, so that the health of armies does not disturb the rest of the year's fortunes.
	rng := NewRNG(w.RNGSeed + int64(w.Year)*6151 + 77)
	w.unfitAtHome = map[string]float64{}
	for _, c := range w.Campaigns {
		c.SickThisYear, c.unfit = 0, 0
		atk, dfn := w.Nations[c.AttackerID], w.Nations[c.DefenderID]
		if atk == nil || dfn == nil || !atk.Alive || c.TroopsCommitted <= 0 {
			continue
		}
		risk, care := riskFor(c), campCare(atk)
		hungerMult := 1.0
		if c.SupplyLevel > 0 && c.SupplyLevel < 68.0 {
			hungerMult = 1.0 + (68.0-c.SupplyLevel)*0.015
		}
		if c.SupplyMode == "forage" {
			hungerMult *= 1.15
		}
		share := rng.Uniform(risk.low, risk.high) * hungerMult
		epidemic := rng.Float64() < math.Min(0.85, risk.outbreak*care*hungerMult)
		if epidemic {
			share += rng.Uniform(outbreakLow, outbreakHigh)
		}
		laidUp := 0.0
		switch {
		case epidemic:
			laidUp = rng.Uniform(0.15, 0.35)
		case rng.Float64() < risk.laidUp*care:
			laidUp = rng.Uniform(0.05, 0.18)
		}
		before := c.TroopsCommitted
		dead := int(float64(before) * share * care)
		c.unfit = int(float64(before-dead) * laidUp * care)
		if dead <= 0 {
			continue
		}
		c.TroopsCommitted -= dead
		c.DeadOfSickness += dead
		atk.loseToDisease(dead)
		atk.BattleDeathsThisYearK += float64(dead) / 1000.0

		where := "in the field against " + dfn.ShortName
		if c.MarchYearsLeft > 0 {
			where = "on the march to " + dfn.ShortName
		} else if c.Objective == "besiege_capital" {
			where = "before the walls of " + dfn.Capital
		}
		if epidemic {
			c.SickThisYear = dead
			line := fmt.Sprintf("SICKNESS IN THE CAMP! Camp fever and flux swept %s's host %s, carrying off %s of its %s soldiers.",
				atk.ShortName, where, FormatComma(dead), FormatComma(before))
			if atk.ID == w.PlayerID {
				player = append(player, line)
				w.Chronicle = append(w.Chronicle, fmt.Sprintf("Year %d: %s", w.Year, line))
			} else {
				news = append(news, line)
			}
		} else if atk.ID == w.PlayerID {
			player = append(player, fmt.Sprintf("Camp sickness carried off %s of our soldiers %s.", FormatComma(dead), where))
		}
	}
	// The defenders can be sick too, above all when they are shut up behind their walls.
	for _, id := range NationOrder {
		chance := 0.0
		for _, c := range w.Campaigns {
			if c.DefenderID == id && c.MarchYearsLeft == 0 {
				chance = max(chance, 0.08)
				if c.Objective == "besiege_capital" {
					chance = 0.20
				}
			}
		}
		if n := w.Nations[id]; n != nil && chance > 0 {
			if care := campCare(n); rng.Float64() < chance*care {
				w.unfitAtHome[id] = rng.Uniform(0.04, 0.14) * care
			}
		}
	}
	return player, news
}

// battleFought sends the sick of both sides back to duty: they miss one battle's first round only.
func (w *WorldState) battleFought(c *Campaign) {
	c.unfit = 0
	delete(w.unfitAtHome, c.DefenderID)
}

// SickWords tells the player who on either side is too sick to fight the first round of a battle.
func (ev BattleEvent) SickWords() string {
	ours, theirs := ev.AttackerSick, ev.DefenderSick
	if ev.PlayerSide == "defender" {
		ours, theirs = theirs, ours
	}
	out := ""
	if ours > 0 {
		out += fmt.Sprintf(" %s of our soldiers are sick and unfit for the opening round.", FormatComma(ours))
	}
	if theirs > 0 {
		out += fmt.Sprintf(" %s of the enemy lie sick as well and will miss it.", FormatComma(theirs))
		if ours == 0 {
			out = fmt.Sprintf(" %s of the enemy lie sick and unfit for the opening round.", FormatComma(theirs))
		}
	}
	return out
}

// loseToDisease removes dead soldiers from a realm's strength, from every age of service alike.
func (n *Nation) loseToDisease(dead int) {
	dead = min(dead, n.StandingTroops)
	n.StandingTroops -= dead
	n.RemoveTroopsProportionally(dead)
}

// plagueInTheRanks makes the army share in a plague at home: soldiers die at the same rate as the
// people. Those in the field are not spared, for reinforcements and supplies bring the sickness with
// them, as they did from Athens to the camp at Potidaea. It returns how many died.
func (w *WorldState) plagueInTheRanks(n *Nation, share float64) int {
	dead := int(math.Round(float64(n.StandingTroops) * share))
	for _, c := range w.Campaigns {
		if c.AttackerID == n.ID {
			lost := int(math.Round(float64(c.TroopsCommitted) * share))
			c.TroopsCommitted -= lost
			c.DeadOfSickness += lost
		}
	}
	for i := range w.ReturningArmies {
		if r := &w.ReturningArmies[i]; r.NationID == n.ID {
			r.Troops -= int(math.Round(float64(r.Troops) * share))
		}
	}
	n.loseToDisease(dead)
	return dead
}
