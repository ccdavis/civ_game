package game

import (
	"fmt"
	"math"
	"strings"
)

// Counsel is what the general thinks of a plan of campaign before the army is sent. It is worked
// out here, once, so that the terminal and the browser give the player the same advice.
type Counsel struct {
	Level   int    `json:"level"`   // 0 confident, 1 has doubts, 2 advises against it
	Verdict string `json:"verdict"` // "Gen. X is confident." and so on
	Text    string `json:"text"`    // the reasons, as sentences
}

var terrainNames = map[string]string{
	"plain": "open plain", "pass": "mountain passes", "hills": "hill country", "river": "river crossings",
	"coastal": "coast", "siege": "city walls", "sea": "open sea",
}

// CampaignCounsel weighs a plan to send troops and fleet against targetID with the given objective,
// crossing transitID if the way leads through another realm.
func CampaignCounsel(world *WorldState, targetID, objective, transitID string, troops, fleet int, rulerLeads bool) Counsel {
	p := world.Nations[world.PlayerID]
	t := world.Nations[targetID]
	if p == nil || t == nil {
		return Counsel{}
	}
	worst := 0
	var lines []string
	say := func(level int, format string, args ...any) {
		worst = max(worst, level)
		lines = append(lines, fmt.Sprintf(format, args...))
	}
	route := world.CampaignRoute(p.ID, targetID, objective, transitID)

	// Numbers, counting the militia they will call out to defend their own land.
	militia := 0
	if objective == "conquer_border" || objective == "besiege_capital" {
		militia = t.EstimateMilitiaCapability(objective).MaxTroops
	}
	facingText := fmt.Sprintf("about %s soldiers", FormatComma(t.StandingTroops))
	if militia > 0 {
		facingText += fmt.Sprintf(" and as many as %s militia", FormatComma(militia))
	}
	ratio := float64(troops) / float64(max(1, t.StandingTroops+militia))
	switch {
	case ratio < 0.6:
		say(2, "They can meet our %s with %s; to march with so small a force invites disaster.", FormatComma(troops), facingText)
	case ratio < 1.0:
		say(1, "They can meet our %s with %s, leaving us outnumbered in the field.", FormatComma(troops), facingText)
	case ratio >= 1.6:
		if militia > 0 {
			say(0, "Our host would outnumber theirs with room to spare, even should they call out their militia.")
		} else {
			say(0, "Our host would outnumber every soldier they can put into the field.")
		}
	default:
		say(0, "Our strengths are closely matched: %s against %s.", FormatComma(troops), facingText)
	}

	// The sea.
	if GoesBySea(route, objective) && t.Fleet > 0 {
		switch {
		case fleet == 0:
			say(2, "They command %d warships while we send no escort; our transports risk being rammed at sea before a single man sets foot ashore.", t.Fleet)
		case float64(fleet) < float64(t.Fleet)*0.6:
			say(1, "They muster %d warships against our %d; we must expect losses among our transports at sea.", t.Fleet, fleet)
		case float64(fleet) > float64(t.Fleet)*1.4:
			say(0, "Our fleet commands the crossing; the voyage should go unmolested.")
		}
	}

	// Drill, ground and walls.
	if gap := p.ArmyTraining - t.ArmyTraining; gap <= -10 {
		say(1, "Their soldiers are better drilled than ours.")
	} else if gap >= 10 {
		say(0, "Our soldiers are better drilled than theirs.")
	}
	ground := terrainNames[route.Terrain]
	if ground == "" {
		ground = "ground"
	}
	edge := Doctrines[p.DoctrineID].TerrainBonuses[route.Terrain] - Doctrines[t.DoctrineID].TerrainBonuses[route.Terrain]
	if edge <= -0.12 {
		say(1, "Fighting in the %s favors their manner of war over ours.", ground)
	} else if edge >= 0.12 {
		say(0, "Fighting in the %s favors our manner of war.", ground)
	}
	if (objective == "conquer_border" || objective == "besiege_capital") && t.Fortifications >= 70 {
		say(1, "Their fortifications are formidable.")
	}
	if (objective == "conquer_border" || objective == "besiege_capital") && t.Provinces <= 1 {
		say(0, "They hold nothing now save %s; take the city and their dominion is ended.", t.Capital)
	}

	// Friends inside the walls.
	if objective == "conquer_border" || objective == "besiege_capital" {
		if _, faith := FaithFollowing(t, p); FifthColumnChance(p, t) > 0 {
			say(0, "Roughly %.0f in every hundred of their people follow %s; coreligionists within the walls may aid our assault, though no general should count upon it.", t.Religion.FaithShares[faith]*100, FaithWords(faith))
		}
	}

	// What it means for peace and friends.
	switch {
	case world.IsAllied(p.ID, targetID):
		say(2, "They are bound to us by sworn alliance; turning our spears upon them would blacken our name.")
	case world.TruceYears(p.ID, targetID) > 0:
		yrs := world.TruceYears(p.ID, targetID)
		say(2, "A sworn truce with them still has %d %s to run.", yrs, Pluralize(yrs, "year", "years"))
	case !world.AtWar(p.ID, targetID):
		if world.HasTradePact(p.ID, targetID) {
			say(0, "Marching means open war with %s and the rupture of our trade pact.", t.ShortName)
		} else {
			say(0, "Marching means open war with %s.", t.ShortName)
		}
		var friends []string
		for _, a := range world.AlliesOf(targetID) {
			if a != p.ID && world.AllianceStrain(targetID, a) == 0 {
				friends = append(friends, world.Nations[a].ShortName)
			}
		}
		if len(friends) == 1 {
			say(1, "%s is sworn to defend them.", friends[0])
		} else if len(friends) > 1 {
			say(1, "%s are sworn to defend them.", strings.Join(friends[:len(friends)-1], ", ")+" and "+friends[len(friends)-1])
		}
	}
	if failed := p.FailedAttacksOn(targetID); failed >= 2 {
		say(1, "Our last %d expeditions against them ended in repulse.", failed)
	}

	// What is left behind.
	left := world.HomeTroops(p.ID) - troops
	threatened := false
	for _, c := range world.Campaigns {
		if c.DefenderID == p.ID {
			threatened = true
		}
	}
	for _, e := range world.EnemiesOf(p.ID) {
		if e != targetID {
			threatened = true
		}
	}
	leftText := "no one"
	if left > 0 {
		leftText = fmt.Sprintf("only %s soldiers", FormatComma(left))
	}
	switch {
	case left < 1500 && threatened:
		say(2, "That leaves %s to guard the homeland while other foes remain under arms against us.", leftText)
	case left < 1000:
		say(1, "That leaves %s to guard the homeland.", leftText)
	}

	// Logistics & supply lines.
	needGrain := (float64(troops) / 1000.0) * 2.5
	if p.GrainStores < needGrain {
		say(1, "Our home granaries hold too little grain to sustain a full depot wagon train for %s soldiers; the host may run short unless it forages enemy fields.", FormatComma(troops))
	}
	g := p.Greer
	g.SyncWorks(p.ID)
	roadRelief := math.Min(18.0, g.Roads*0.60+float64(p.Tech.Civic)*2.2)
	bySea := GoesBySea(route, objective)
	if !bySea && ((troops >= 8000 && roadRelief < 10.0) || (route.Terrain == "pass" && troops >= 6000) || (route.Distance >= 2 && roadRelief < 12.0)) {
		say(1, "Keeping %s soldiers supplied over such roads and ground will strain our baggage trains; stronger paved roads or living off the countryside may be needed.", FormatComma(troops))
	}
	if bySea {
		mySea := float64(fleet) * Doctrines[p.DoctrineID].Naval
		foeHomeFleet := world.FleetAtHome(t.ID)
		foeSea := float64(foeHomeFleet) * Doctrines[t.DoctrineID].Naval
		if foeHomeFleet >= 6 && foeSea > mySea*1.10 {
			say(1, "%s's warships outmatch our escort and could harass our supply transports at sea, starving the army ashore.", t.ShortName)
		}
	}

	// Time.
	if route.Distance >= 2 {
		lines = append(lines, fmt.Sprintf("%s lies a full year's march away: the host will spend this year on the road, join battle no sooner than next spring, and require another year to march home.", t.ShortName))
	}
	if GoesBySea(route, objective) && (objective == "conquer_border" || objective == "besiege_capital") {
		lines = append(lines, "Campaigns over the water take as long to decide as those by land, commonly two seasons; the army and its fleet remain abroad until the work is done, returning by the following spring.")
	}
	if objective == "besiege_capital" {
		if campCare(p) <= 0.7 {
			lines = append(lines, "Long sieges breed camp fever, though our physicians and well-ordered lines should ward off the worst of it.")
		} else {
			lines = append(lines, "Long sieges breed pestilence in the lines; disease will thin our ranks, and a protracted investment may cost us dearly.")
		}
	}
	if rulerLeads {
		lines = append(lines, fmt.Sprintf("In your absence, %s will govern the capital according to their own judgment.", p.Deputy.Titled()))
	}

	verdict := []string{"is confident", "has doubts", "advises against it"}[worst]
	return Counsel{
		Level:   worst,
		Verdict: fmt.Sprintf("Gen. %s %s.", p.General.Name, verdict),
		Text:    strings.Join(lines, " "),
	}
}

// MarchWords says how far away a realm is in the terms the game uses for marching time.
func MarchWords(route RouteInfo) string {
	if route.Distance >= 2 {
		return "a year's march"
	}
	if route.NeedsSea {
		return "a season's sail"
	}
	return "a season's march"
}
