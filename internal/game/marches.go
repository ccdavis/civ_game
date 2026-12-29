package game

import (
	"fmt"
	"slices"
)

// How long armies take to get anywhere.
//
// A neighbouring realm is a season's march away, and a realm across the water a season's sail: an
// army sent in spring fights there that year and, when its campaign ends, is home by the next
// spring. The same goes for a province the enemy holds on our own border, or one that used to be
// ours, however far away the enemy's homeland is (see FrontierRoute).
//
// A distant realm (DistanceYears 2 or more) is one that can only be reached by marching overland
// across a third realm. It is a year's march away each way. An army sent there
// spends its first year on the road and fights no battle until the year after. When its campaign
// ends it spends a further full year marching home, during which it can neither defend the
// homeland nor be sent anywhere else.

// SoldiersPerShip is how many soldiers one ship can carry over the sea with their arms and food. A
// "ship" in the game stands for a warship and its share of the transports. Antiquity gives a wide
// range: Caesar took two legions to Britain in about 80 transports, some 125 men to a ship, while
// the Athenian fleet for Sicily, crowded with rowers, carried about 40 hoplites to a trireme.
const SoldiersPerShip = 100

// aiMinSeaForce is the smallest army a computer realm thinks worth sending across the sea.
const aiMinSeaForce = 2000

// ShipsNeeded is how many ships it takes to carry an army of troops across the sea.
func ShipsNeeded(troops int) int {
	return (troops + SoldiersPerShip - 1) / SoldiersPerShip
}

// GoesBySea reports whether an army on this route with this objective must be carried in ships.
func GoesBySea(route RouteInfo, objective string) bool {
	return route.NeedsSea || route.Route == "sea" || objective == "naval_raid"
}

// canCarryInvasion reports whether ships are enough for a computer realm to invade by sea.
func canCarryInvasion(ships int) bool {
	return ships*SoldiersPerShip >= aiMinSeaForce
}

// loadShips fits a computer realm's army to the ships it has for a sea crossing: it sends no more
// soldiers than they can carry, and enough ships for them (more, if it has them, to fight with).
func loadShips(troops, ships int) (carried, sent int) {
	carried = min(troops, ships*SoldiersPerShip)
	return carried, min(ships, max(ShipsNeeded(carried), int(float64(ships)*0.6)))
}

// canLand is how many of troops a realm could bring to bear on another's land: all of them by land,
// or as many as ships will carry when the way is by sea.
func (w *WorldState) canLand(srcID, dstID string, troops, ships int) int {
	if GoesBySea(w.CampaignRoute(srcID, dstID, "conquer_border", ""), "conquer_border") {
		return min(troops, ships*SoldiersPerShip)
	}
	return troops
}

// FrontierRoute reports whether dstID holds a province that srcID's army can simply walk to: one
// on the same landmass that borders srcID's land, or that srcID lost and wants back. It returns the
// province and the way there. When the two homelands already share a land border there is nothing
// to add, and ok is false.
func (w *WorldState) FrontierRoute(srcID, dstID string) (route RouteInfo, province string, ok bool) {
	p, ok := w.frontierProvince(srcID, dstID)
	if !ok {
		return RouteInfo{}, "", false
	}
	return RouteInfo{Distance: 1, Terrain: homeTerrain[p.InitialOwner], Route: "land"}, p.Name, true
}

func (w *WorldState) frontierProvince(srcID, dstID string) (found ProvinceSpec, ok bool) {
	dst := w.Nations[dstID]
	if home, direct := Geography[srcID][dstID]; dst == nil || srcID == dstID || (direct && home.Route == "land") {
		return ProvinceSpec{}, false
	}
	onLandmass := map[string]bool{}
	for _, p := range KalyriaProvinces {
		if w.ProvinceOwners[p.ID] == srcID {
			onLandmass[p.landmass()] = true
		}
	}
	best := -1
	for _, p := range KalyriaProvinces {
		if w.ProvinceOwners[p.ID] != dstID || !onLandmass[p.landmass()] {
			continue
		}
		if p.IsCapital && p.InitialOwner == dstID && dst.Provinces > 1 {
			continue // a realm's own capital falls last
		}
		score := -1
		if w.bordersByLand(p, srcID) {
			score = 1
		}
		if p.InitialOwner == srcID {
			score += 3
		}
		if score > best {
			best, found = score, p
		}
	}
	return found, best >= 0
}

// AimsAtFrontier reports whether an objective is met by taking or plundering borderland, so that an
// army can go to the nearest enemy-held province instead of the enemy's homeland.
func AimsAtFrontier(objective string) bool {
	return objective == "raid" || objective == "conquer_border"
}

// coastRaidRoute is the way of every raid from the water: straight there and back in our own ships,
// crossing no one's land.
var coastRaidRoute = RouteInfo{Distance: 1, Terrain: "coastal", Route: "sea", NeedsSea: true}

// CampaignRoute is the way an army from srcID would go to pursue objective against dstID. transitID
// names the realm to cross when the way leads through another; "" takes the usual road.
func (w *WorldState) CampaignRoute(srcID, dstID, objective, transitID string) RouteInfo {
	if objective == "naval_raid" {
		return coastRaidRoute
	}
	if AimsAtFrontier(objective) {
		if route, _, ok := w.FrontierRoute(srcID, dstID); ok {
			return route
		}
	}
	if transitID != "" {
		for _, r := range FindTransitRoutes(srcID, dstID, true) {
			if slices.Contains(r.TransitIDs, transitID) {
				return r
			}
		}
	}
	return GetRouteInfo(srcID, dstID)
}

// rulerComesHome sends home the ruler who was with a campaign that has ended: with the army on its
// year's march back from a distant land, otherwise straight to the capital.
func (w *WorldState) rulerComesHome(c *Campaign) {
	n := w.Nations[c.AttackerID]
	if n == nil || n.RulerLocation != c.ID {
		return
	}
	n.RulerLocation = "capital"
	if c.IsDistant() && c.YearsAway >= 1 {
		n.RulerLocation = "returning"
	}
}

// endCampaignsBetween calls off every campaign two realms have against each other, except keep, and
// starts their armies home. The campaigns come off the books first, so that the soldiers are not
// counted both in the field and on the road.
func (w *WorldState) endCampaignsBetween(a, b string, keep *Campaign) {
	var ended []*Campaign
	w.Campaigns = slices.DeleteFunc(w.Campaigns, func(c *Campaign) bool {
		if c == keep || MakePair(c.AttackerID, c.DefenderID) != MakePair(a, b) {
			return false
		}
		ended = append(ended, c)
		return true
	})
	for _, c := range ended {
		w.sendHome(c)
		w.rulerComesHome(c)
	}
}

// currentRules numbers the rules a save was made under; see WorldState.RulesVersion.
const currentRules = 1

// shortenOldMarches corrects saves made when every long voyage, and every march to a province held
// by an overseas enemy, took a year each way: armies on those roads arrive or are home at once.
// It runs once per save, so that the marches of the present rules are never cut short.
func (w *WorldState) shortenOldMarches() {
	if w.RulesVersion >= currentRules {
		return
	}
	w.RulesVersion = currentRules
	for _, c := range w.Campaigns {
		if c.DistanceYears < 2 {
			continue
		}
		transitID := ""
		if len(c.TransitPath) > 2 {
			transitID = c.TransitPath[1]
		}
		if w.CampaignRoute(c.AttackerID, c.DefenderID, c.Objective, transitID).Distance < 2 {
			c.DistanceYears, c.MarchYearsLeft = 1, 0
		}
	}
	w.ReturningArmies = slices.DeleteFunc(w.ReturningArmies, func(r ReturningArmy) bool {
		return w.CampaignRoute(r.NationID, r.From, "raid", "").Distance < 2
	})
}

// ReturningArmy is a force on the road home from a distant campaign.
type ReturningArmy struct {
	NationID  string `json:"nation_id"`
	From      string `json:"from"` // the realm it is marching home from
	Troops    int    `json:"troops"`
	Cavalry   int    `json:"cavalry,omitempty"`
	Chariots  int    `json:"chariots,omitempty"`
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

// CavalryOnRoadHome returns the fast horsemen a realm has riding home from distant campaigns.
func (w *WorldState) CavalryOnRoadHome(nationID string) int {
	total := 0
	for _, r := range w.ReturningArmies {
		if r.NationID == nationID {
			total += r.Cavalry
		}
	}
	return total
}

// ChariotsOnRoadHome returns the war-chariots a realm has returning from distant campaigns.
func (w *WorldState) ChariotsOnRoadHome(nationID string) int {
	total := 0
	for _, r := range w.ReturningArmies {
		if r.NationID == nationID {
			total += r.Chariots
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
	campaignCav := map[string]int{}
	campaignChariots := map[string]int{}
	for _, c := range w.Campaigns {
		campaignTroops[c.AttackerID] += c.TroopsCommitted
		campaignFleet[c.AttackerID] += c.FleetCommitted
		campaignCav[c.AttackerID] += c.CavalryCommitted
		campaignChariots[c.AttackerID] += c.ChariotsCommitted
	}
	roomTroops := map[string]int{}
	roomFleet := map[string]int{}
	roomCav := map[string]int{}
	roomChariots := map[string]int{}
	for id, n := range w.Nations {
		roomTroops[id] = max(0, n.StandingTroops-campaignTroops[id])
		roomFleet[id] = max(0, n.Fleet-campaignFleet[id])
		roomCav[id] = max(0, n.FastCavalry-campaignCav[id])
		roomChariots[id] = max(0, n.Chariots-campaignChariots[id])
	}
	kept := w.ReturningArmies[:0]
	for _, r := range w.ReturningArmies {
		r.Troops = min(max(0, r.Troops), roomTroops[r.NationID])
		r.Fleet = min(max(0, r.Fleet), roomFleet[r.NationID])
		r.Cavalry = min(max(0, r.Cavalry), roomCav[r.NationID])
		r.Chariots = min(max(0, r.Chariots), roomChariots[r.NationID])
		roomTroops[r.NationID] -= r.Troops
		roomFleet[r.NationID] -= r.Fleet
		roomCav[r.NationID] -= r.Cavalry
		roomChariots[r.NationID] -= r.Chariots
		if r.Troops > 0 || r.Fleet > 0 || r.Cavalry > 0 || r.Chariots > 0 {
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
		Cavalry:   c.CavalryCommitted,
		Chariots:  c.ChariotsCommitted,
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
		return fmt.Sprintf("%s was conquered by %s. With the fall of %s in Year %d, the last province answering to your rule was lost; its cities endure, though they take their law now from %s.",
			n.Name, by.Name, n.Capital, year, by.Capital)
	}
	return fmt.Sprintf("%s has passed out of history, its magistracies dissolved and its surviving folk scattered among unruled villages.", n.Name)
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
				"Our army of %s has left %s and begun the long march home; it will remain on the road throughout the coming year.",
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
				"Our army of %s spent the year on the march toward %s; it will reach the field %s.",
				FormatComma(c.TroopsCommitted), name(c.DefenderID), when))
		case player != nil && c.DefenderID == w.PlayerID:
			notes = append(notes, fmt.Sprintf(
				"An army of %s from %s is on the march toward us; it will reach our borders %s.",
				FormatComma(c.TroopsCommitted), name(c.AttackerID), when))
		}
	}
	return notes
}
