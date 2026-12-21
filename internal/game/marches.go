package game

import (
	"fmt"
	"slices"
)

// How long armies take to get anywhere.
//
// A neighbouring realm is a season's march away: an army sent in spring fights there that year
// and, when its campaign ends, is home by the next spring.
//
// A distant realm (DistanceYears 2 or more) is a year's march away each way. An army sent there
// spends its first year on the road and fights no battle until the year after. When its campaign
// ends it spends a further full year marching home, during which it can neither defend the
// homeland nor be sent anywhere else.

// ReturningArmy is a force on the road home from a distant campaign.
type ReturningArmy struct {
	NationID  string `json:"nation_id"`
	From      string `json:"from"` // the realm it is marching home from
	Troops    int    `json:"troops"`
	Fleet     int    `json:"fleet"`
	YearsLeft int    `json:"years_left"`
}

// TroopsOnRoadHome returns the soldiers a realm has marching home from distant campaigns.
func (w *WorldState) TroopsOnRoadHome(nationID string) int {
	total := 0
	for _, r := range w.ReturningArmies {
		if r.NationID == nationID {
			total += r.Troops
		}
	}
	return total
}

// FleetOnRoadHome returns the warships a realm has sailing home from distant campaigns.
func (w *WorldState) FleetOnRoadHome(nationID string) int {
	total := 0
	for _, r := range w.ReturningArmies {
		if r.NationID == nationID {
			total += r.Fleet
		}
	}
	return total
}

// trimReturningArmies keeps the armies on the road home within what the realm actually has:
// battle losses and year-end discharges shrink the whole army, including those still marching.
func (w *WorldState) trimReturningArmies() {
	if len(w.ReturningArmies) == 0 {
		return
	}
	campaignTroops := map[string]int{}
	campaignFleet := map[string]int{}
	for _, c := range w.Campaigns {
		campaignTroops[c.AttackerID] += c.TroopsCommitted
		campaignFleet[c.AttackerID] += c.FleetCommitted
	}
	roomTroops := map[string]int{}
	roomFleet := map[string]int{}
	for id, n := range w.Nations {
		roomTroops[id] = max(0, n.StandingTroops-campaignTroops[id])
		roomFleet[id] = max(0, n.Fleet-campaignFleet[id])
	}
	kept := w.ReturningArmies[:0]
	for _, r := range w.ReturningArmies {
		r.Troops = min(r.Troops, roomTroops[r.NationID])
		r.Fleet = min(r.Fleet, roomFleet[r.NationID])
		roomTroops[r.NationID] -= r.Troops
		roomFleet[r.NationID] -= r.Fleet
		if r.Troops > 0 || r.Fleet > 0 {
			kept = append(kept, r)
		}
	}
	w.ReturningArmies = kept
}

// sendHome starts a campaign's army on its way home. An army that has been away a year or more
// on a distant campaign takes a full year to return; any other is simply home by next spring.
// It is safe to call more than once for the same campaign.
func (w *WorldState) sendHome(c *Campaign) {
	if c == nil || c.sentHome {
		return
	}
	c.sentHome = true
	atk := w.Nations[c.AttackerID]
	if atk == nil || !atk.Alive || c.DistanceYears < 2 || c.YearsAway < 1 || c.TroopsCommitted <= 0 {
		return
	}
	w.ReturningArmies = append(w.ReturningArmies, ReturningArmy{
		NationID:  c.AttackerID,
		From:      c.DefenderID,
		Troops:    c.TroopsCommitted,
		Fleet:     c.FleetCommitted,
		YearsLeft: 1,
	})
	w.trimReturningArmies()
}

// RecallCampaign ends a campaign on its owner's orders and starts its army home.
func (w *WorldState) RecallCampaign(c *Campaign) {
	// The campaign comes off the books first, so that its soldiers are not counted twice
	// (once in the field, once on the road) when the returning army is checked against the realm's strength.
	w.Campaigns = slices.DeleteFunc(w.Campaigns, func(x *Campaign) bool { return x == c })
	w.sendHome(c)
}

// FallVerdict says how a fallen realm met its end, in the words both the terminal and the browser
// use on the closing page. year is the last year played.
func FallVerdict(world *WorldState, n *Nation, year int) string {
	if by := world.Nations[n.ConqueredBy]; by != nil {
		return fmt.Sprintf("%s was conquered by %s. %s fell in year %d, and with it the last land that answered to you. Its cities stand, but they are ruled from %s now.",
			n.Name, by.Name, n.Capital, year, by.Capital)
	}
	return fmt.Sprintf("%s has fallen into history. Its people scattered to their villages, and no one now rules in its name.", n.Name)
}

// IsDistant reports whether the campaign's target is a year's march away.
func (c *Campaign) IsDistant() bool {
	return c.DistanceYears >= 2
}

// advanceMarches closes the year for every army on the road. startOfYear is the list of campaigns
// as it stood when the year began, used to find those that ended during it. It returns lines for
// the player's year-end report.
func (w *WorldState) advanceMarches(startOfYear []*Campaign) []string {
	var notes []string
	player := w.Nations[w.PlayerID]
	name := func(id string) string {
		if n := w.Nations[id]; n != nil {
			return n.ShortName
		}
		return id
	}

	// 1. Armies already marching home get a year nearer; those that arrive are home for spring.
	kept := w.ReturningArmies[:0]
	for _, r := range w.ReturningArmies {
		r.YearsLeft--
		owner := w.Nations[r.NationID]
		if r.YearsLeft > 0 && owner != nil && owner.Alive {
			kept = append(kept, r)
			continue
		}
		if r.NationID == w.PlayerID && r.Troops > 0 {
			notes = append(notes, fmt.Sprintf("Our army of %s has come home from %s after a year on the road.", FormatComma(r.Troops), name(r.From)))
		}
	}
	w.ReturningArmies = kept

	// 2. Campaigns that ended this year: their armies turn for home.
	for _, c := range startOfYear {
		if slices.Contains(w.Campaigns, c) || c.sentHome {
			continue
		}
		before := len(w.ReturningArmies)
		w.sendHome(c)
		if len(w.ReturningArmies) > before && c.AttackerID == w.PlayerID {
			marching := w.ReturningArmies[len(w.ReturningArmies)-1].Troops
			notes = append(notes, fmt.Sprintf(
				"Our army of %s has left %s and begun the long march home. It will be on the road all of next year.",
				FormatComma(marching), name(c.DefenderID)))
		}
	}

	w.trimReturningArmies()

	// 3. Armies still marching out get a year nearer to their target.
	for _, c := range w.Campaigns {
		c.YearsAway++
		if c.MarchYearsLeft <= 0 {
			continue
		}
		c.MarchYearsLeft--
		c.SurpriseAttack = false // an army a year on the road is no surprise to anyone
		when := "this coming year"
		if c.MarchYearsLeft > 0 {
			when = "the year after next"
		}
		switch {
		case player != nil && c.AttackerID == w.PlayerID:
			notes = append(notes, fmt.Sprintf(
				"Our army of %s spent the year on the march toward %s. It will arrive and fight %s.",
				FormatComma(c.TroopsCommitted), name(c.DefenderID), when))
		case player != nil && c.DefenderID == w.PlayerID:
			notes = append(notes, fmt.Sprintf(
				"An army of %s from %s is on the march toward us. It will arrive %s.",
				FormatComma(c.TroopsCommitted), name(c.AttackerID), when))
		}
	}
	return notes
}
