package game

import (
	"fmt"
	"slices"
	"strings"
)

// What computer-run realms do with their envoys and agents.
//
// They have the same tools as the player, at the same prices and odds: gifts, trade pacts,
// alliances, ransom of captives, and the six covert operations. How they use them depends on
// their character:
//
//   - Guile (the Cunning trait) decides how readily a realm plots. A cunning realm that means to
//     attack a neighbour first spends a year or two preparing in secret: it turns the neighbour's
//     allies against it, or weakens its walls, fleet, army or public order. A plain-dealing realm
//     simply declares war. In wartime the cunning keep their agents busy; the blunt seldom do.
//   - Friendliness decides how readily a realm gives gifts: to buy off a stronger neighbour it
//     fears, to warm a realm it wants as a partner, or to keep a friend.
//   - Industriousness decides how keenly it seeks trade pacts.
//   - The most cunning also meddle in peacetime, stirring trouble in whichever rival is strongest.
//
// Anything a realm proposes to the player arrives as an EnvoyProposal, with its wording written
// here, so that the terminal and the browser put exactly the same question.

// EnvoyProposal is something a realm's envoys ask of the player.
type EnvoyProposal struct {
	Kind   string // peace, trade, alliance, ransom
	FromID string
	Title  string
	Text   string
	Accept string // what accepting is called
	Refuse string // what refusing is called
}

// EnvoyPromptFn asks the player to accept or refuse a proposal. A nil function accepts.
type EnvoyPromptFn func(EnvoyProposal) bool

// envoyTrace, when set (by tests), is told of every errand a computer-run realm undertakes.
var envoyTrace func(kind, actorID, targetID string)

func trace(kind, actorID, targetID string) {
	if envoyTrace != nil {
		envoyTrace(kind, actorID, targetID)
	}
}

func askEnvoy(prompt EnvoyPromptFn, p EnvoyProposal) bool {
	trace("propose:"+p.Kind, p.FromID, "")
	if prompt == nil {
		return true
	}
	return prompt(p)
}

// WarDesign is a realm's settled intention to attack a neighbour once it has prepared.
type WarDesign struct {
	TargetID string `json:"target_id"`
	Since    int    `json:"since"`
	ReadyIn  int    `json:"ready_in"` // years of preparation before it declares
}

const (
	giftCost     = 40.0
	envoyReserve = 70.0 // coin a realm keeps back before paying for envoys or agents
)

// defaultGuile is each realm's Cunning, used for new worlds and for saves made before the trait existed.
var defaultGuile = map[string]int{
	"thalassos":    7, // merchant republic: subtle, well informed
	"orestia":      5, // pragmatic
	"kratos":       3, // soldiers, not schemers
	"ardasha":      8, // imperial gold and intrigue
	"qart_melqart": 9, // plutocrats who would rather buy a victory than fight for one
	"veldria":      2, // plain-dealing clans
	"solyma":       4, // priests who persuade rather than plot
}

// SendGift delivers a diplomatic gift from one realm to another and returns the gain in goodwill
// and the new relation. The rules are the same for every realm.
func SendGift(world *WorldState, from, to *Nation) (gain, newRel int) {
	from.Treasury -= giftCost
	to.Treasury += giftCost * 0.8
	if world.AtWar(from.ID, to.ID) {
		gain = 4 + to.Friendliness/4
	} else {
		gain = 14 + to.Friendliness/2
	}
	return gain, world.AdjustRelation(from.ID, to.ID, gain)
}

func (n *Nation) envoyMayAsk(key string, year int) bool {
	return year >= n.EnvoyMemory[key]
}

func (n *Nation) envoyRemember(key string, untilYear int) {
	if n.EnvoyMemory == nil {
		n.EnvoyMemory = make(map[string]int)
	}
	n.EnvoyMemory[key] = untilYear
}

func canSpend(n *Nation, cost float64) bool {
	return n.Treasury >= cost+envoyReserve
}

// attemptWords says what a plot was meant to do, for when the plotters are caught before doing it.
var attemptWords = map[string]string{
	"sabotage_forts":     "bring down the walls",
	"sabotage_fleet":     "burn the dockyards",
	"sabotage_barracks":  "poison the army's stores",
	"sabotage_infra":     "wreck the canals and granaries",
	"foment_unrest":      "stir up riots",
	"undermine_alliance": "turn its friends against it",
	"spread_faith":       "preach their faith",
	"strike_temples":     "burn the temples and seize priests",
}

// covertNote tells what the world learns of a covert operation by a computer-run realm.
// It returns "" when nobody notices anything.
func covertNote(world *WorldState, actor, target *Nation, res CovertResult, seized float64) string {
	onPlayer := target.ID == world.PlayerID
	where := target.ShortName
	if res.OpID == "spread_faith" {
		// Preachers are no secret: their faith names them, though not always who paid their passage.
		faith := FaithWords(actor.Religion.StateReligionID)
		switch {
		case res.Succeeded && res.Discovered:
			return fmt.Sprintf("MISSION: Preachers of %s, sent by %s, won converts in %s before they were expelled: %.0f in every hundred there now follow that faith.",
				faith, actor.ShortName, where, target.Religion.FaithShares[actor.Religion.StateReligionID]*100)
		case res.Succeeded:
			return fmt.Sprintf("MISSION: Preachers of %s won converts in %s: %.0f in every hundred there now follow that faith.",
				faith, where, target.Religion.FaithShares[actor.Religion.StateReligionID]*100)
		case res.Discovered:
			return fmt.Sprintf("MISSION: Preachers of %s, sent by %s, were arrested in %s and expelled before they could win a following.", faith, actor.ShortName, where)
		}
		return ""
	}
	switch {
	case res.Succeeded && res.Discovered:
		return fmt.Sprintf("SABOTAGE: Agents of %s were caught in %s, but too late: %s.", actor.ShortName, where, res.Effect)
	case res.Succeeded:
		return fmt.Sprintf("SABOTAGE: %s. No one knows who was behind it.", strings.ToUpper(res.Effect[:1])+res.Effect[1:])
	case res.Discovered:
		if onPlayer && seized >= 1 {
			return fmt.Sprintf("SABOTAGE: Agents of %s were caught in %s before they could %s. Their bribe money, %.0f in coin, was seized.",
				actor.ShortName, where, attemptWords[res.OpID], seized)
		}
		return fmt.Sprintf("SABOTAGE: Agents of %s were caught in %s before they could %s.", actor.ShortName, where, attemptWords[res.OpID])
	}
	return ""
}

// aiCovert has a computer-run realm mount one covert operation. It returns what the world learns
// of it (nothing, if it failed unseen), followed by whatever an exposed plot led to: a pact or
// alliance torn up, a war declared in retaliation, allies joining that war.
func aiCovert(world *WorldState, actor, target *Nation, opID, thirdID string, rng *RNG) ([]string, bool) {
	spec, ok := CovertOps[opID]
	if !ok || !canSpend(actor, spec.Cost) {
		return nil, false
	}
	before := target.Treasury
	res := RunCovertOperationBy(world, actor.ID, target.ID, opID, rng, thirdID)
	if !res.Attempted {
		return nil, false
	}
	trace("covert:"+opID, actor.ID, target.ID)
	var notes []string
	if note := covertNote(world, actor, target, res, target.Treasury-before); note != "" {
		notes = append(notes, note)
	}
	return append(notes, res.Fallout...), true
}

// pickCovertOp chooses the operation that best serves an attack on target, or a war already
// being fought against it. It returns the operation and, for undermining, the friend to detach.
func pickCovertOp(world *WorldState, actor, target *Nation, rng *RNG) (opID, thirdID string) {
	// 1. An enemy with friends is isolated first.
	var ally string
	allyTroops := -1
	for _, tie := range EligibleThirdParties(world, actor.ID, target.ID) {
		if tie.TieLabel != "ALLY" || world.AllianceStrain(target.ID, tie.NationID) > 0 {
			continue
		}
		if t := world.Nations[tie.NationID].StandingTroops; t > allyTroops {
			ally, allyTroops = tie.NationID, t
		}
	}
	if ally != "" {
		return "undermine_alliance", ally
	}

	route := GetRouteInfo(actor.ID, target.ID)
	byWater := route.Route == "sea" || route.Terrain == "coastal" || route.NeedsSea
	var options []string
	if byWater && target.IsCoastal && target.Fleet > 0 && float64(target.Fleet) >= float64(actor.Fleet)*0.8 {
		options = append(options, "sabotage_fleet", "sabotage_fleet")
	}
	if target.Fortifications >= 55.0 {
		options = append(options, "sabotage_forts", "sabotage_forts")
	}
	if float64(target.StandingTroops) >= float64(actor.StandingTroops)*0.8 || target.ArmyTraining > actor.ArmyTraining+5 {
		options = append(options, "sabotage_barracks", "sabotage_barracks")
	}
	if target.Stability <= 62.0 {
		options = append(options, "foment_unrest", "foment_unrest")
	}
	// A state that leans on its temples can be shaken through them.
	if ok, _ := CovertOpAvailable(world, actor.ID, target.ID, "strike_temples"); ok && target.Religion.PriesthoodInfluence >= 60.0 {
		options = append(options, "strike_temples", "strike_temples")
	}
	// A zealous faith sends preachers ahead of its armies, the more readily where they will be heard.
	if ok, _ := CovertOpAvailable(world, actor.ID, target.ID, "spread_faith"); ok && Religions[actor.Religion.StateReligionID].Zeal >= 0.5 {
		options = append(options, "spread_faith")
		if target.Religion.PriesthoodInfluence < 45.0 {
			options = append(options, "spread_faith")
		}
	}
	options = append(options, "foment_unrest", "sabotage_infra")
	return rng.Pick(options), ""
}

// greatestThreat returns the neighbour a realm has most reason to fear, if any: clearly stronger,
// warlike, and no friend.
func greatestThreat(world *WorldState, nation *Nation, neighbors []string) *Nation {
	var worst *Nation
	for _, nb := range neighbors {
		s := world.Nations[nb]
		if world.IsAllied(nation.ID, nb) || world.AtWar(nation.ID, nb) || s.Warlikeness < 6 {
			continue
		}
		if float64(s.StandingTroops) < float64(nation.StandingTroops)*1.4 || world.Relations[nation.ID][nb] > 5 {
			continue
		}
		if worst == nil || s.StandingTroops > worst.StandingTroops {
			worst = s
		}
	}
	return worst
}

// runAIEnvoys carries out one realm's envoy work for the year: at most two or three errands,
// most pressing first. It returns lines for the year's news.
func runAIEnvoys(world *WorldState, nation *Nation, neighbors []string, rng *RNG, prompt EnvoyPromptFn) []string {
	var notes []string
	player := world.Nations[world.PlayerID]
	year := world.Year
	errands := 2
	if nation.Guile >= 7 || nation.Friendliness >= 7 {
		errands = 3
	}
	done := func() bool { return errands <= 0 }
	isNeighbor := func(id string) bool { return slices.Contains(neighbors, id) }
	enemies := world.EnemiesOf(nation.ID)

	// 1. Bring captives home from the player: pay ransom for soldiers, civilians and priests.
	if player != nil && player.Alive && nation.envoyMayAsk("ransom", year) && rng.Float64() < 0.45 {
		if ev := EvaluatePrisonerExchange(world, player.ID, nation.ID, "ransom_to_them"); ev.Possible && ev.Accepted && ev.RansomCoin >= 8 &&
			!slices.Contains(world.TurnActionsUsed, "exchange:"+nation.ID) {
			var parts []string
			if ev.MilToTarget > 0 {
				parts = append(parts, fmt.Sprintf("%s soldiers", FormatComma(ev.MilToTarget)))
			}
			if ev.CivToTarget >= 0.05 {
				parts = append(parts, fmt.Sprintf("%.1fk civilians", ev.CivToTarget))
			}
			if ev.PriestsToTarget > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", ev.PriestsToTarget, Pluralize(ev.PriestsToTarget, "priest", "priests")))
			}
			errands--
			accepted := askEnvoy(prompt, EnvoyProposal{
				Kind: "ransom", FromID: nation.ID,
				Title:  "An offer of ransom",
				Text:   fmt.Sprintf("Envoys from %s offer %.0f %s for the return of their people held by us: %s.", nation.Name, ev.RansomCoin, player.CurrencyName, strings.Join(parts, ", ")),
				Accept: "Take the ransom and release them",
				Refuse: "Keep the captives",
			})
			if accepted {
				if ok, _ := PrisonerExchangeAction(world, nation.ID, "ransom_to_them", rng); ok {
					notes = append(notes, fmt.Sprintf("ENVOYS: %s paid %s %.0f %s in ransom for the return of its captives.", nation.ShortName, player.ShortName, ev.RansomCoin, player.CurrencyName))
				}
				nation.envoyRemember("ransom", year+1)
			} else {
				nation.envoyRemember("ransom", year+3)
				notes = append(notes, fmt.Sprintf("ENVOYS: %s offered a ransom for its captives, which %s refused.", nation.ShortName, player.ShortName))
			}
		}
	}

	// 2. Preparing an attack in secret, unless the victim has since become a sworn ally.
	if d := nation.Design; d != nil && world.IsAllied(nation.ID, d.TargetID) {
		nation.Design = nil
	}
	if d := nation.Design; d != nil && !done() {
		if target := world.Nations[d.TargetID]; target != nil && target.Alive && !world.AtWar(nation.ID, target.ID) {
			op, third := pickCovertOp(world, nation, target, rng)
			if told, did := aiCovert(world, nation, target, op, third, rng); did {
				errands--
				notes = append(notes, told...)
			}
			// Secure a flank: buy off one cool neighbour who is not the intended victim.
			if !done() && nation.Friendliness >= 4 && canSpend(nation, giftCost) {
				for _, nb := range neighbors {
					if nb == target.ID || world.AtWar(nation.ID, nb) || world.IsAllied(nation.ID, nb) {
						continue
					}
					if rel := world.Relations[nation.ID][nb]; rel < 0 && rel > -45 && rng.Float64() < 0.5 {
						notes = append(notes, giftNote(world, nation, world.Nations[nb]))
						errands--
						break
					}
				}
			}
		}
	}

	// 3. Agents in wartime.
	if len(enemies) > 0 && !done() && rng.Float64() < float64(nation.Guile)*0.07 {
		var foe *Nation
		for _, e := range enemies {
			if n := world.Nations[e]; n.Alive && (foe == nil || n.StandingTroops > foe.StandingTroops) {
				foe = n
			}
		}
		if foe != nil {
			op, third := pickCovertOp(world, nation, foe, rng)
			if told, did := aiCovert(world, nation, foe, op, third, rng); did {
				errands--
				notes = append(notes, told...)
			}
		}
	}

	// 4. Fear: buy off a stronger, warlike neighbour, and look for a protector.
	if threat := greatestThreat(world, nation, neighbors); threat != nil && !done() {
		if canSpend(nation, giftCost) && rng.Float64() < 0.20+float64(nation.Friendliness)*0.05 {
			notes = append(notes, giftNote(world, nation, threat))
			errands--
		}
		if !done() && player != nil && player.Alive && player.ID != threat.ID && isNeighbor(player.ID) &&
			!world.IsAllied(nation.ID, player.ID) && !world.AtWar(nation.ID, player.ID) &&
			world.Relations[nation.ID][player.ID] >= 30 && nation.envoyMayAsk("alliance", year) && rng.Float64() < 0.5 {
			errands--
			notes = append(notes, proposeAllianceToPlayer(world, nation, player, prompt,
				fmt.Sprintf(" They look with dread upon %s, whose host far outnumbers their own.", threat.ShortName))...)
		}
	}

	// 5. Trade: the industrious seek partners, and warm a prospect with gifts when it is nearly ready.
	if !done() && nation.Industriousness >= 6 && len(world.TradePartnersOf(nation.ID)) < 3 && len(enemies) == 0 {
		if player != nil && player.Alive && isNeighbor(player.ID) && !world.HasTradePact(nation.ID, player.ID) && !world.AtWar(nation.ID, player.ID) &&
			nation.envoyMayAsk("trade", year) {
			rel := world.Relations[nation.ID][player.ID]
			switch {
			case rel >= 8 && rng.Float64() < 0.12+float64(nation.Industriousness)*0.03:
				errands--
				notes = append(notes, proposeTradeToPlayer(world, nation, player, prompt)...)
			case rel >= -7 && rel < 8 && nation.Friendliness >= 5 && canSpend(nation, giftCost) && rng.Float64() < 0.25:
				notes = append(notes, giftNote(world, nation, player))
				errands--
			}
		}
	}

	// 6. Friendship: a friendly realm that feels safe with us offers the player an alliance.
	if !done() && nation.Friendliness >= 7 && player != nil && player.Alive && isNeighbor(player.ID) &&
		!world.IsAllied(nation.ID, player.ID) && !world.AtWar(nation.ID, player.ID) && len(world.AlliesOf(nation.ID)) < 2 &&
		world.Relations[nation.ID][player.ID] >= 40 && nation.envoyMayAsk("alliance", year) && rng.Float64() < 0.25 {
		errands--
		notes = append(notes, proposeAllianceToPlayer(world, nation, player, prompt, "")...)
	}

	// 7. Keeping friends: gifts to an ally or trading partner whose warmth is fading.
	if !done() && nation.Friendliness >= 7 && nation.Treasury > 220.0 && rng.Float64() < 0.18 {
		for _, nb := range neighbors {
			if (world.IsAllied(nation.ID, nb) || world.HasTradePact(nation.ID, nb)) && world.Relations[nation.ID][nb] < 45 {
				notes = append(notes, giftNote(world, nation, world.Nations[nb]))
				errands--
				break
			}
		}
	}

	// 8. Meddling: the most cunning stir trouble in the strongest rival even in peacetime.
	if !done() && nation.Guile >= 8 && nation.Design == nil && len(enemies) == 0 && nation.Treasury > 200.0 && rng.Float64() < 0.12 {
		var rival *Nation
		for _, nb := range neighbors {
			n := world.Nations[nb]
			if world.IsAllied(nation.ID, nb) || world.Relations[nation.ID][nb] > -10 {
				continue
			}
			if rival == nil || n.StandingTroops > rival.StandingTroops {
				rival = n
			}
		}
		if rival != nil {
			op, third := "foment_unrest", ""
			if ties := EligibleThirdParties(world, nation.ID, rival.ID); len(ties) > 0 && rng.Float64() < 0.5 {
				op, third = "undermine_alliance", ties[0].NationID
			}
			if told, did := aiCovert(world, nation, rival, op, third, rng); did {
				notes = append(notes, told...)
			}
		}
	}

	// 9. Mission: where the priests are strong and the faith travels well, they send preachers
	// abroad year after year: to the intended victim first, otherwise wherever they will be heard.
	if faith := Religions[nation.Religion.StateReligionID]; !done() && nation.Religion.PriesthoodInfluence >= 55.0 && faith.ConversionPower >= 0.7 {
		chance := 0.04 + nation.Religion.PriesthoodInfluence/800.0
		if faith.UrgesConquest {
			chance += 0.04
		}
		if rng.Float64() < chance {
			var field *Nation
			best := -1.0
			for _, nb := range neighbors {
				n := world.Nations[nb]
				if world.IsAllied(nation.ID, nb) {
					continue
				}
				if ok, _ := CovertOpAvailable(world, nation.ID, nb, "spread_faith"); !ok {
					continue
				}
				openness := 1.0 - n.Religion.PriesthoodInfluence/100.0
				if world.Relations[nation.ID][nb] < 0 {
					openness += 0.3
				}
				if nation.Design != nil && nation.Design.TargetID == nb {
					openness += 1.0
				}
				if openness > best {
					best, field = openness, n
				}
			}
			if field != nil {
				if told, did := aiCovert(world, nation, field, "spread_faith", "", rng); did {
					notes = append(notes, told...)
				}
			}
		}
	}

	return notes
}

func giftNote(world *WorldState, from, to *Nation) string {
	SendGift(world, from, to)
	trace("gift", from.ID, to.ID)
	if to.ID == world.PlayerID {
		return fmt.Sprintf("ENVOYS: Envoys from %s brought gifts worth %.0f %s to %s, warming goodwill between our courts.",
			from.ShortName, giftCost*0.8, to.CurrencyName, to.ShortName)
	}
	return fmt.Sprintf("%s sent envoys with gifts to %s.", from.ShortName, to.ShortName)
}

func proposeTradeToPlayer(world *WorldState, nation, player *Nation, prompt EnvoyPromptFn) []string {
	accepted := askEnvoy(prompt, EnvoyProposal{
		Kind: "trade", FromID: nation.ID,
		Title:  "A proposal of trade",
		Text:   fmt.Sprintf("Envoys from %s propose a pact of trade. Merchants would pass freely between our ports and markets, bringing coin and grain to both realms each year so long as peace holds between us.", nation.Name),
		Accept: "Sign the trade pact",
		Refuse: "Decline",
	})
	if accepted {
		world.TradePacts = append(world.TradePacts, MakePair(nation.ID, player.ID))
		world.AdjustRelation(nation.ID, player.ID, 10)
		nation.envoyRemember("trade", world.Year+1)
		return []string{fmt.Sprintf("ENVOYS: %s and %s signed a trade pact at %s's proposal.", nation.ShortName, player.ShortName, nation.ShortName)}
	}
	world.AdjustRelation(nation.ID, player.ID, -4)
	nation.envoyRemember("trade", world.Year+4)
	return []string{fmt.Sprintf("ENVOYS: %s proposed a trade pact, which %s declined.", nation.ShortName, player.ShortName)}
}

func proposeAllianceToPlayer(world *WorldState, nation, player *Nation, prompt EnvoyPromptFn, why string) []string {
	accepted := askEnvoy(prompt, EnvoyProposal{
		Kind: "alliance", FromID: nation.ID,
		Title:  "A proposal of alliance",
		Text:   fmt.Sprintf("Envoys from %s propose a defensive alliance.%s Each realm would swear to take up arms should the other be attacked, keeping sworn peace with one another.", nation.Name, why),
		Accept: "Swear the alliance",
		Refuse: "Decline",
	})
	if accepted {
		world.Alliances = append(world.Alliances, MakePair(nation.ID, player.ID))
		world.AdjustRelation(nation.ID, player.ID, 12)
		nation.envoyRemember("alliance", world.Year+1)
		return []string{fmt.Sprintf("ENVOYS: %s and %s swore a defensive alliance at %s's proposal.", nation.ShortName, player.ShortName, nation.ShortName)}
	}
	world.AdjustRelation(nation.ID, player.ID, -6)
	nation.envoyRemember("alliance", world.Year+5)
	return []string{fmt.Sprintf("ENVOYS: %s proposed an alliance, which %s declined.", nation.ShortName, player.ShortName)}
}
