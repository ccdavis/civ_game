package game

import (
	"fmt"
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
		say(2, "They can meet our %s with %s. That is far too few to send.", FormatComma(troops), facingText)
	case ratio < 1.0:
		say(1, "They can meet our %s with %s. We would be outnumbered.", FormatComma(troops), facingText)
	case ratio >= 1.6:
		if militia > 0 {
			say(0, "We would outnumber them comfortably, even counting their militia.")
		} else {
			say(0, "We would outnumber them comfortably, even counting every soldier they have.")
		}
	default:
		say(0, "The numbers are close: our %s against %s.", FormatComma(troops), facingText)
	}

	// The sea.
	if GoesBySea(route, objective) && t.Fleet > 0 {
		switch {
		case fleet == 0:
			say(2, "They have %d warships and we would send none. Expect to lose men at sea before a single one lands.", t.Fleet)
		case float64(fleet) < float64(t.Fleet)*0.6:
			say(1, "They have %d warships to our %d. We will lose transports on the way.", t.Fleet, fleet)
		case float64(fleet) > float64(t.Fleet)*1.4:
			say(0, "Our fleet is the stronger; the crossing should be safe.")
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
		say(1, "The %s suits their way of fighting better than ours.", ground)
	} else if edge >= 0.12 {
		say(0, "The %s suits our way of fighting.", ground)
	}
	if (objective == "conquer_border" || objective == "besiege_capital") && t.Fortifications >= 70 {
		say(1, "Their walls are strong.")
	}
	if (objective == "conquer_border" || objective == "besiege_capital") && t.Provinces <= 1 {
		say(0, "They hold nothing but %s. Take it and their realm is finished.", t.Capital)
	}

	// Friends inside the walls.
	if objective == "conquer_border" || objective == "besiege_capital" {
		if _, faith := FaithFollowing(t, p); FifthColumnChance(p, t) > 0 {
			say(0, "About %.0f in every hundred of their people follow %s. Some may help us from inside, though it cannot be counted on.", t.Religion.FaithShares[faith]*100, FaithWords(faith))
		}
	}

	// What it means for peace and friends.
	switch {
	case world.IsAllied(p.ID, targetID):
		say(2, "They are our sworn allies. Attacking them would disgrace us.")
	case world.TruceYears(p.ID, targetID) > 0:
		yrs := world.TruceYears(p.ID, targetID)
		say(2, "We swore a truce with them that has %d %s to run.", yrs, Pluralize(yrs, "year", "years"))
	case !world.AtWar(p.ID, targetID):
		if world.HasTradePact(p.ID, targetID) {
			say(0, "This means war with %s and the end of our trade with them.", t.ShortName)
		} else {
			say(0, "This means war with %s.", t.ShortName)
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
		say(1, "Our last %d attacks on them failed.", failed)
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
		say(2, "That leaves %s to guard the homeland while others are at war with us.", leftText)
	case left < 1000:
		say(1, "That leaves %s at home.", leftText)
	}

	// Time.
	if route.Distance >= 2 {
		lines = append(lines, fmt.Sprintf("%s is a year's march away. The army will spend this year on the road and fight next year at the earliest, and the march home takes a year as well.", t.ShortName))
	}
	if GoesBySea(route, objective) && (objective == "conquer_border" || objective == "besiege_capital") {
		lines = append(lines, "The fighting takes as long as it would on land, most likely two years. The army and its ships stay there until it is done, and are home by the spring after.")
	}
	if objective == "besiege_capital" {
		if campCare(p) <= 0.7 {
			lines = append(lines, "Sieges breed sickness, but our physicians and orderly camps will keep down the worst of it.")
		} else {
			lines = append(lines, "Sieges breed sickness. We will lose some men to it, and could lose a great many, the more so the longer it lasts.")
		}
	}
	if rulerLeads {
		lines = append(lines, fmt.Sprintf("While you are away %s will govern as they see fit.", p.Deputy.Titled()))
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
