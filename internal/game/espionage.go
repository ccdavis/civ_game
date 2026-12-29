package game

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// CovertOpSpec defines a covert sabotage or subversion operation.
type CovertOpSpec struct {
	ID          string
	Name        string
	Cost        float64
	BaseSuccess float64
	BaseDetect  float64
	Desc        string
}

// CovertOpOrder defines the canonical display order of covert operations.
var CovertOpOrder = []string{
	"sabotage_forts",
	"sabotage_fleet",
	"sabotage_barracks",
	"sabotage_infra",
	"foment_unrest",
	"undermine_alliance",
	"spread_faith",
	"strike_temples",
}

// CovertOps maps covert op IDs to their specification.
var CovertOps = map[string]CovertOpSpec{
	"sabotage_forts": {
		ID:          "sabotage_forts",
		Name:        "Sabotage Fortifications",
		Cost:        65.0,
		BaseSuccess: 0.62,
		BaseDetect:  0.28,
		Desc:        "Bribe gate-wardens and undermine curtain walls and towers (-10 to -18 Forts, -1.5 Capital).",
	},
	"sabotage_fleet": {
		ID:          "sabotage_fleet",
		Name:        "Burn Dockyards & Fleet",
		Cost:        85.0,
		BaseSuccess: 0.56,
		BaseDetect:  0.34,
		Desc:        "Set fire to harbor slipways and moored war-galleys (destroys 15-28% of fleet, -2.0 Forests).",
	},
	"sabotage_barracks": {
		ID:          "sabotage_barracks",
		Name:        "Sabotage Barracks & Stores",
		Cost:        75.0,
		BaseSuccess: 0.58,
		BaseDetect:  0.32,
		Desc:        "Spoil camp provisions, foul wells, and suborn desertion (-6 to -11 Train, -4 to -9% Troops, -10 to -22k Grain).",
	},
	"sabotage_infra": {
		ID:          "sabotage_infra",
		Name:        "Sabotage Civic Infrastructure",
		Cost:        90.0,
		BaseSuccess: 0.55,
		BaseDetect:  0.35,
		Desc:        "Breach irrigation canals, fire public granaries, and break causeways (-3.5 to -6.5 Capital, -4 to -7 Stability).",
	},
	"foment_unrest": {
		ID:          "foment_unrest",
		Name:        "Foment Domestic Unrest",
		Cost:        60.0,
		BaseSuccess: 0.66,
		BaseDetect:  0.26,
		Desc:        "Suborn rival factions, street orators, and restive bondmen (-7 to -12 Stability, +8 to +15 Slave Unrest).",
	},
	"undermine_alliance": {
		ID:          "undermine_alliance",
		Name:        "Undermine Foreign Alliance / Ties",
		Cost:        80.0,
		BaseSuccess: 0.64,
		BaseDetect:  0.30,
		Desc:        "Circulate forged dispatches and stir faction clamor against a rival's ally or trading partner.",
	},
	"spread_faith": {
		ID:          "spread_faith",
		Name:        "Send Missionaries of Our Faith",
		Cost:        55.0,
		BaseSuccess: 0.70,
		BaseDetect:  0.10,
		Desc:        "Dispatch preachers to win converts to our state faith; difficult where throne and temple stand close, though a zealous minority breeds discord and may aid our armies.",
	},
	"strike_temples": {
		ID:          "strike_temples",
		Name:        "Burn Temples & Seize Priests",
		Cost:        80.0,
		BaseSuccess: 0.55,
		BaseDetect:  0.36,
		Desc:        "Send night-raiders to burn shrines, seize votive offerings, and carry off priests; potent against a temple-led state, vain where priests hold little sway.",
	},
}

// templeSwayNeeded is the priesthood influence below which a state does not lean on its temples
// enough for an attack on them to shake it.
const templeSwayNeeded = 40.0

// CovertOpAvailable reports whether actorID can mount opID against targetID at all, and if not, why.
// It is the one statement of these rules, used by the terminal, the browser and the computer-run realms.
func CovertOpAvailable(world *WorldState, actorID, targetID, opID string) (bool, string) {
	actor, target := world.Nations[actorID], world.Nations[targetID]
	if actor == nil || target == nil || !target.Alive {
		return false, "no such realm"
	}
	switch opID {
	case "sabotage_forts":
		if target.Fortifications <= 12.0 {
			return false, "their walls are already in ruins"
		}
	case "sabotage_fleet":
		if !target.IsCoastal || target.Fleet <= 0 {
			return false, "they have no fleet"
		}
	case "sabotage_barracks":
		if target.StandingTroops <= 0 {
			return false, "they have no army"
		}
	case "sabotage_infra":
		if target.Greer.Capital <= 14.0 {
			return false, "they have little left to wreck"
		}
	case "undermine_alliance":
		if len(EligibleThirdParties(world, actorID, targetID)) == 0 {
			return false, "they have no allies or friends to turn"
		}
	case "spread_faith":
		mine := actor.Religion.StateReligionID
		if target.Religion.StateReligionID == mine {
			return false, "they already hold to our faith"
		}
		if target.Religion.FaithShares[mine] >= maxMissionShare {
			return false, "our faith has spread there as far as preaching can take it"
		}
	case "strike_temples":
		if target.Religion.PriesthoodInfluence < templeSwayNeeded {
			return false, "their priests hold too little sway over the state for this to shake it"
		}
		if target.Religion.TempleNetwork <= 10.0 {
			return false, "they have few temples left"
		}
	}
	return true, ""
}

// ThirdPartyTie describes a target realm's foreign tie eligible for subversion.
type ThirdPartyTie struct {
	NationID string
	TieLabel string // "ALLY", "TRADE", "FRIENDLY"
}

// EligibleThirdParties returns third nations sharing an alliance, trade pact, or warm ties with target.
func EligibleThirdParties(world *WorldState, playerID, targetID string) []ThirdPartyTie {
	var res []ThirdPartyTie
	for nid := range world.AliveNations() {
		if nid == playerID || nid == targetID {
			continue
		}
		if world.AtWar(targetID, nid) {
			continue
		}
		switch {
		case world.IsAllied(targetID, nid):
			res = append(res, ThirdPartyTie{NationID: nid, TieLabel: "ALLY"})
		case world.HasTradePact(targetID, nid):
			res = append(res, ThirdPartyTie{NationID: nid, TieLabel: "TRADE"})
		case world.Relations[targetID][nid] >= 10:
			res = append(res, ThirdPartyTie{NationID: nid, TieLabel: "FRIENDLY"})
		}
	}
	return res
}

// CovertOdds holds transparent success chance, exposure risk, and modifier explanations.
type CovertOdds struct {
	OpID            string
	Name            string
	Cost            float64
	AtWar           bool
	SuccessChance   float64
	DetectOnSuccess float64
	DetectOnFail    float64
	Factors         []string
}

// EstimateCovertOdds computes transparent success and exposure odds for a covert operation.
func EstimateCovertOdds(world *WorldState, playerID, targetID, opID string) CovertOdds {
	op := CovertOps[opID]
	player := world.Nations[playerID]
	target := world.Nations[targetID]
	atWar := world.AtWar(playerID, targetID)

	success := op.BaseSuccess
	detect := op.BaseDetect
	var factors []string

	if atWar {
		success -= 0.18
		detect += 0.14
		factors = append(factors, "wartime security (-18% succ, +14% risk)")
	} else if world.HasTradePact(playerID, targetID) {
		success += 0.07
		detect -= 0.04
		factors = append(factors, "trade merchant cover (+7% succ)")
	}

	if target.Stability < 50.0 {
		success += 0.10
		detect -= 0.05
		factors = append(factors, "low target stability (+10% succ)")
	} else if target.Stability >= 78.0 {
		success -= 0.07
		detect += 0.06
		factors = append(factors, "high target stability (-7% succ)")
	}

	if target.Greer.CollapseStage >= 2 {
		success += 0.08
		detect -= 0.04
		factors = append(factors, "weakened institutions (+8% succ)")
	}

	if target.Friendliness <= 3 && target.Monetization < 0.25 {
		success -= 0.08
		detect += 0.07
		factors = append(factors, "closed/xenophobic realm (-8% succ)")
	} else if target.Monetization >= 0.55 {
		success += 0.05
		factors = append(factors, "commercial bribery (+5% succ)")
	}

	if player.Tech.Civic > 0 {
		success += float64(player.Tech.Civic) * 0.04
		detect -= float64(player.Tech.Civic) * 0.025
		factors = append(factors, fmt.Sprintf("Civic Lv.%d (+%d%% succ)", player.Tech.Civic, player.Tech.Civic*4))
	}

	sway := target.Religion.PriesthoodInfluence / 100.0
	switch opID {
	case "spread_faith":
		// Preaching is easy where the temples are weak and tolerant, hard and dangerous where
		// throne and temple are one.
		success -= 0.35 * sway
		detect += 0.50 * sway
		if Religions[target.Religion.StateReligionID].Intolerant {
			success -= 0.12
			detect += 0.15
			factors = append(factors, "their faith tolerates no other (-12% succ, +15% risk)")
		}
		succPen := math.Round(35 * sway)
		riskAdd := math.Round(50 * sway)
		if succPen >= 1 && riskAdd >= 1 {
			factors = append(factors, fmt.Sprintf("their priesthood's sway (-%.0f%% succ, +%.0f%% risk)", succPen, riskAdd))
		} else if riskAdd >= 1 {
			factors = append(factors, fmt.Sprintf("their priesthood's sway (+%.0f%% risk)", riskAdd))
		}
	case "strike_temples":
		detect += 0.10 * sway
		factors = append(factors, "temples are watched")
	}

	success = RoundTo(Clamp(success, 0.15, 0.88), 2)
	detectOnSuccess := RoundTo(Clamp(detect, 0.12, 0.78), 2)
	detectOnFail := RoundTo(Clamp(detectOnSuccess+0.16, 0.20, 0.88), 2)

	return CovertOdds{
		OpID:            opID,
		Name:            op.Name,
		Cost:            op.Cost,
		AtWar:           atWar,
		SuccessChance:   success,
		DetectOnSuccess: detectOnSuccess,
		DetectOnFail:    detectOnFail,
		Factors:         factors,
	}
}

// CovertResult reports what a covert operation did, for whoever needs to tell of it.
type CovertResult struct {
	Attempted  bool   // false if the operation could not be mounted at all (Message says why)
	Succeeded  bool   // the operation did its damage
	Discovered bool   // the target learned who was behind it
	Message    string // the full account in the actor's own voice ("Your agents ...")
	Effect     string // what happened to the target, told from outside; empty if it failed
	// Fallout is what an exposed plot led to, told from outside: an alliance or trade pact torn
	// up, a war declared in retaliation, allies joining it.
	Fallout []string
	OpID    string
	Cost    float64
}

// RunCovertOperation executes a covert sabotage or subversion operation by the player against targetID.
func RunCovertOperation(world *WorldState, targetID, opID string, rng *RNG, thirdPartyID string) (bool, string) {
	res := RunCovertOperationBy(world, world.PlayerID, targetID, opID, rng, thirdPartyID)
	return res.Succeeded, res.Message
}

// RunCovertOperationBy executes a covert operation by any realm against targetID. The rules,
// costs, odds and consequences are the same whoever acts; only the player's own operations are
// limited to one per target per year through the turn's action list.
func RunCovertOperationBy(world *WorldState, actorID, targetID, opID string, rng *RNG, thirdPartyID string) CovertResult {
	ok, discovered, attempted, msg, effect, cost, fallout := runCovertOperation(world, actorID, targetID, opID, rng, thirdPartyID)
	return CovertResult{Attempted: attempted, Succeeded: ok, Discovered: discovered, Message: msg, Effect: effect, Fallout: fallout, OpID: opID, Cost: cost}
}

func runCovertOperation(world *WorldState, actorID, targetID, opID string, rng *RNG, thirdPartyID string) (succeededOut, discoveredOut, attempted bool, message, effect string, costOut float64, fallout []string) {
	fail := func(msg string) (bool, bool, bool, string, string, float64, []string) {
		return false, false, false, msg, "", 0, nil
	}
	if _, ok := CovertOps[opID]; !ok {
		return fail("Unknown covert operation.")
	}
	player := world.Nations[actorID] // the realm that acts; named for the commonest case
	if player == nil {
		return fail("Unknown realm.")
	}
	actorIsPlayer := actorID == world.PlayerID
	if targetID == player.ID {
		return fail("Cannot conduct covert operations against your own realm.")
	}
	target := world.Nations[targetID]
	if target == nil || !target.Alive {
		if target != nil {
			return fail(fmt.Sprintf("%s is no longer active.", target.ShortName))
		}
		return fail("Target realm not found.")
	}

	actionKey := "covert:" + targetID
	if actorIsPlayer && slices.Contains(world.TurnActionsUsed, actionKey) {
		return fail(fmt.Sprintf("Your agents have already run a covert operation against %s this year.", target.ShortName))
	}

	switch opID {
	case "sabotage_forts":
		if target.Fortifications <= 12.0 {
			return fail(fmt.Sprintf("%s's fortifications are already minimal (%.0f).", target.ShortName, target.Fortifications))
		}
	case "sabotage_fleet":
		if !target.IsCoastal || target.Fleet <= 0 {
			return fail(fmt.Sprintf("%s has no warships or naval dockyards to sabotage.", target.ShortName))
		}
	case "sabotage_barracks":
		if target.StandingTroops <= 0 {
			return fail(fmt.Sprintf("%s has no standing army barracks to sabotage.", target.ShortName))
		}
	case "sabotage_infra":
		if target.Greer.Capital <= 14.0 {
			return fail(fmt.Sprintf("%s has little civic infrastructure left to sabotage.", target.ShortName))
		}
	case "spread_faith", "strike_temples":
		if ok, why := CovertOpAvailable(world, actorID, targetID, opID); !ok {
			return fail(fmt.Sprintf("Cannot do this in %s: %s.", target.ShortName, why))
		}
	case "undermine_alliance":
		valid := false
		for _, tp := range EligibleThirdParties(world, player.ID, targetID) {
			if tp.NationID == thirdPartyID {
				valid = true
				break
			}
		}
		if thirdPartyID == "" || !valid {
			return fail(fmt.Sprintf("%s has no eligible foreign alliance or warm partnership with that realm to undermine.", target.ShortName))
		}
	}

	odds := EstimateCovertOdds(world, player.ID, targetID, opID)
	cost := odds.Cost
	if player.Treasury < cost {
		return fail(fmt.Sprintf("Need %.0f %s to fund %s (have %.0f).", cost, player.CurrencyName, odds.Name, player.Treasury))
	}

	player.Treasury -= cost
	if actorIsPlayer {
		world.TurnActionsUsed = append(world.TurnActionsUsed, actionKey)
	}

	succeeded := rng.Float64() < odds.SuccessChance
	detectProb := odds.DetectOnFail
	if succeeded {
		detectProb = odds.DetectOnSuccess
	}
	discovered := rng.Float64() < detectProb
	atWar := odds.AtWar

	var parts []string

	if succeeded {
		switch opID {
		case "sabotage_forts":
			dmg := rng.Uniform(10.0, 18.0)
			oldF := target.Fortifications
			target.Fortifications = Clamp(target.Fortifications-dmg, 10.0, 100.0)
			actual := oldF - target.Fortifications
			capLoss := math.Min(1.5, math.Max(0.0, target.Greer.Capital-12.0))
			target.Greer.Capital -= capLoss
			target.Greer.SyncWorks(target.ID)
			target.Greer.Waste += capLoss
			parts = append(parts, fmt.Sprintf(
				"SABOTAGE SUCCEEDED! Paid sappers and bribed watchmen crippled %s's walls (-%.0f Forts, now %.0f).",
				target.ShortName, actual, target.Fortifications,
			))
			effect = fmt.Sprintf("saboteurs brought down stretches of %s's walls", target.ShortName)

		case "sabotage_fleet":
			lost := min(target.Fleet, min(14, max(2, int(math.Round(float64(target.Fleet)*rng.Uniform(0.15, 0.28))))))
			target.Fleet = max(0, target.Fleet-lost)
			target.Greer.Forests = math.Max(12.0, target.Greer.Forests-2.0)
			world.ReconcileCampaignForces()
			parts = append(parts, fmt.Sprintf(
				"DOCKYARD FIRE SUCCEEDED! Arsonists burned %d of %s's %s at anchor (%d %s left) and scorched timber yards.",
				lost, target.ShortName, Pluralize(lost, "warship", "warships"), target.Fleet, Pluralize(target.Fleet, "ship", "ships"),
			))
			effect = fmt.Sprintf("fire in the dockyards destroyed %d of %s's %s", lost, target.ShortName, Pluralize(lost, "warship", "warships"))

		case "sabotage_barracks":
			trainLoss := rng.Uniform(6.0, 11.0)
			target.ArmyTraining = Clamp(target.ArmyTraining-trainLoss, 20.0, 100.0)
			troopLoss := min(target.StandingTroops, max(150, int(float64(target.StandingTroops)*rng.Uniform(0.04, 0.09))))
			target.StandingTroops = max(0, target.StandingTroops-troopLoss)
			target.RemoveTroopsProportionally(troopLoss)
			target.ReturnSoldiersToCivilians(troopLoss / 2) // bribed deserters scatter home or abroad
			grainLoss := math.Min(target.GrainStores, rng.Uniform(10.0, 22.0))
			target.GrainStores = math.Max(0.0, target.GrainStores-grainLoss)
			world.ReconcileCampaignForces()
			parts = append(parts, fmt.Sprintf(
				"BARRACKS SABOTAGE SUCCEEDED! Tainted stores and bribed deserters cost %s %s soldiers, -%.0f Training (now %.0f), and -%.0fk grain!",
				target.ShortName, FormatComma(troopLoss), trainLoss, target.ArmyTraining, grainLoss,
			))
			effect = fmt.Sprintf("poisoned stores and bribed deserters cost %s's army %s soldiers and much of its drill", target.ShortName, FormatComma(troopLoss))

		case "sabotage_infra":
			capDmg := math.Min(math.Max(0.0, target.Greer.Capital-12.0), rng.Uniform(3.5, 6.5))
			target.Greer.Capital -= capDmg
			target.Greer.SyncWorks(target.ID)
			target.Greer.Waste += capDmg
			stabDmg := rng.Uniform(4.0, 7.0)
			target.Stability = Clamp(target.Stability-stabDmg, 0.0, 100.0)
			parts = append(parts, fmt.Sprintf(
				"INFRASTRUCTURE SABOTAGE SUCCEEDED! Breached canals and fired granaries laid waste %.1f of %s's public works and shook public order (-%.0f).",
				capDmg, target.ShortName, stabDmg,
			))
			effect = fmt.Sprintf("breached canals and burned granaries did great damage to %s's public works", target.ShortName)

		case "foment_unrest":
			stabDmg := rng.Uniform(7.0, 12.0)
			target.Stability = Clamp(target.Stability-stabDmg, 0.0, 100.0)
			slaveMsg := ""
			if target.Slaves >= 50.0 {
				unrestAdd := rng.Uniform(8.0, 15.0)
				target.SlaveUnrest = Clamp(target.SlaveUnrest+unrestAdd, 0.0, 100.0)
				slaveMsg = fmt.Sprintf(" and inflamed servile unrest (+%.0f, now %.0f)", unrestAdd, target.SlaveUnrest)
			}
			parts = append(parts, fmt.Sprintf(
				"SUBVERSION SUCCEEDED! Suborned factions and street agitators convulsed %s (-%.0f Stability, now %.0f)%s.",
				target.ShortName, stabDmg, target.Stability, slaveMsg,
			))
			effect = fmt.Sprintf("paid agitators stirred riots and faction strife in %s", target.ShortName)

		case "spread_faith":
			gained, name := spreadFaith(player, target, rng)
			parts = append(parts, fmt.Sprintf(
				"MISSION SUCCEEDED! Our preachers won converts in %s: %.0f in every hundred there now follow %s.",
				target.ShortName, target.Religion.FaithShares[player.Religion.StateReligionID]*100, name,
			))
			effect = fmt.Sprintf("preachers of %s won many converts in %s (about %.0f in every hundred more)", name, target.ShortName, gained*100)

		case "strike_temples":
			priests, loot := strikeTemples(world, player, target, rng)
			parts = append(parts, fmt.Sprintf(
				"TEMPLES STRUCK! Raiders put shrines in %s to the torch, carrying off %d %s and %.0f in votive treasure; their priesthood is in uproar.",
				target.ShortName, priests, Pluralize(priests, "priest", "priests"), loot,
			))
			effect = fmt.Sprintf("raiders in the night burned shrines in %s and carried off %d %s", target.ShortName, priests, Pluralize(priests, "priest", "priests"))

		case "undermine_alliance":
			third := world.Nations[thirdPartyID]
			relDrop := rng.Range(25, 40)
			newTRel := world.AdjustRelation(targetID, thirdPartyID, -relDrop)

			target.Stability = Clamp(target.Stability-rng.Uniform(4.0, 7.0), 0.0, 100.0)
			third.Stability = Clamp(third.Stability-rng.Uniform(2.0, 4.0), 0.0, 100.0)
			world.SetAllianceStrain(targetID, thirdPartyID, 3)

			if world.IsAllied(targetID, thirdPartyID) {
				if newTRel < 12 || (target.Stability < 50.0 && rng.Float64() < 0.65) {
					world.RemoveAlliance(targetID, thirdPartyID)
					parts = append(parts, fmt.Sprintf(
						"ALLIANCE SHATTERED! Forged dispatches and paid orators turned %s and %s against one another (mutual Rel %+d), shattering their Defensive Alliance!",
						target.ShortName, third.ShortName, newTRel,
					))
					effect = fmt.Sprintf("forged letters and paid orators broke the alliance between %s and %s", target.ShortName, third.ShortName)
					world.Chronicle = append(world.Chronicle, fmt.Sprintf(
						"Year %d: Amid faction unrest and mutual suspicion, the alliance between %s and %s collapsed!",
						world.Year, target.ShortName, third.ShortName,
					))
				} else {
					parts = append(parts, fmt.Sprintf(
						"ALLIANCE UNDERMINED! Suspicion and faction clamor now divide %s and %s (mutual Rel %+d); for the next 3 years they are likely to refuse aid if either is attacked!",
						target.ShortName, third.ShortName, newTRel,
					))
					effect = fmt.Sprintf("forged letters and paid orators turned %s and its ally %s against each other; for some years neither is likely to come to the other's aid", target.ShortName, third.ShortName)
				}
			} else if world.HasTradePact(targetID, thirdPartyID) && newTRel < 0 {
				world.RemoveTradePact(targetID, thirdPartyID)
				parts = append(parts, fmt.Sprintf(
					"DISCORD SOWN! Paid agitators poisoned ties between %s and %s (mutual Rel %+d), breaking their Trade Pact and blocking any alliance!",
					target.ShortName, third.ShortName, newTRel,
				))
				effect = fmt.Sprintf("forged letters and paid orators set %s and %s at odds and ended their trade pact", target.ShortName, third.ShortName)
			} else {
				parts = append(parts, fmt.Sprintf(
					"DISCORD SOWN! Forged rumors chilled ties between %s and %s (mutual Rel %+d) and stirred domestic opposition against cooperation.",
					target.ShortName, third.ShortName, newTRel,
				))
				effect = fmt.Sprintf("forged letters and paid orators set %s and %s against each other", target.ShortName, third.ShortName)
			}
		}
	} else {
		parts = append(parts, fmt.Sprintf("COVERT OPERATION FAILED! Your agents could not carry out %s in %s.", odds.Name, target.ShortName))
	}

	if discovered {
		if !atWar {
			relPen := 34
			presPen := 6.5
			if succeeded {
				relPen = 24
				presPen = 4.0
			}
			newRel := world.AdjustRelation(player.ID, targetID, -relPen)
			player.Prestige = Clamp(player.Prestige-presPen, 0.0, 100.0)

			blowbackNotes := []string{
				fmt.Sprintf("EXPOSED! %s's watchmen traced the plot to %s (Rel -%d to %+d, Prestige -%.0f).",
					target.ShortName, player.Capital, relPen, newRel, presPen),
			}
			if world.IsAllied(player.ID, targetID) {
				world.RemoveAlliance(player.ID, targetID)
				blowbackNotes = append(blowbackNotes, fmt.Sprintf("%s tore up its Alliance with you in outrage!", target.ShortName))
				fallout = append(fallout, fmt.Sprintf("%s tore up its alliance with %s over the plot.", target.ShortName, player.ShortName))
			} else if world.HasTradePact(player.ID, targetID) && (!succeeded || newRel < 0) {
				world.RemoveTradePact(player.ID, targetID)
				blowbackNotes = append(blowbackNotes, fmt.Sprintf("%s cancelled its Trade Pact with you!", target.ShortName))
				fallout = append(fallout, fmt.Sprintf("%s cancelled its trade pact with %s over the plot.", target.ShortName, player.ShortName))
			}

			if !succeeded {
				seized := RoundTo(cost*0.40, 1)
				target.Treasury += seized
				player.Stability = Clamp(player.Stability-4.0, 0.0, 100.0)
				blowbackNotes = append(blowbackNotes, fmt.Sprintf(
					"BLOW-BACK: Captured agents confessed under questioning; %s seized %.0f of your bribe silver and scandal shook your council (-4 Stability)!",
					target.ShortName, seized,
				))
				if opID == "undermine_alliance" && thirdPartyID != "" {
					third := world.Nations[thirdPartyID]
					t3Rel := world.AdjustRelation(player.ID, thirdPartyID, -18)
					blowbackNotes = append(blowbackNotes, fmt.Sprintf("%s also learned of your plot (Rel -18, now %+d)!", third.ShortName, t3Rel))
				}

				// A wronged computer-run realm may answer with war. The player decides that for himself.
				if targetID != world.PlayerID && target.Warlikeness >= 7 && newRel <= -55 && world.TruceYears(player.ID, targetID) == 0 && rng.Float64() < 0.35 {
					world.RemoveTradePact(player.ID, targetID)
					for _, tid := range []string{player.ID, targetID} {
						if info, ok := world.Tributes[tid]; ok && (info.Overlord == player.ID || info.Overlord == targetID) {
							delete(world.Tributes, tid)
						}
					}
					world.Wars = append(world.Wars, MakePair(player.ID, targetID))
					world.SetRelation(player.ID, targetID, min(-60, newRel))
					blowbackNotes = append(blowbackNotes, fmt.Sprintf("RETALIATION! Enraged by your sabotage, %s DECLARED WAR on you!", target.Name))
					world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: Exposed sabotage provoked %s to declare war on %s!", world.Year, target.Name, player.Name))
					allyNotes := CallDefensiveAllies(world, targetID, player.ID)
					for _, an := range allyNotes {
						world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s", world.Year, an))
					}
					blowbackNotes = append(blowbackNotes, allyNotes...)
					fallout = append(fallout, fmt.Sprintf("WAR DECLARED! Enraged by the plot, %s declared war on %s!", target.Name, player.Name))
					fallout = append(fallout, allyNotes...)
				}
			} else {
				world.Chronicle = append(world.Chronicle, fmt.Sprintf("Year %d: %s's agents were exposed sabotaging %s!", world.Year, player.ShortName, target.ShortName))
			}
			parts = append(parts, blowbackNotes...)
		} else {
			presPen := 5.0
			if succeeded {
				presPen = 3.0
			}
			player.Prestige = Clamp(player.Prestige-presPen, 0.0, 100.0)
			world.AdjustRelation(player.ID, targetID, -10)
			if !succeeded {
				seized := RoundTo(cost*0.35, 1)
				target.Treasury += seized
				player.Stability = Clamp(player.Stability-3.0, 0.0, 100.0)
				parts = append(parts, fmt.Sprintf(
					"CAPTURED & BLOW-BACK! Wartime guards caught your agents, seized %.0f of your bribe coin, and paraded captives (-%.0f Prestige, -3 Stability).",
					seized, presPen,
				))
			} else {
				parts = append(parts, fmt.Sprintf(
					"EXPOSED! Enemy sentries identified %s's hand behind the strike (-%.0f Prestige).",
					player.ShortName, presPen,
				))
			}
		}
	} else {
		if succeeded {
			parts = append(parts, "Your agents withdrew undetected, leaving no trail back to your council.")
		} else {
			parts = append(parts, "Your agents broke off the attempt quietly and slipped past the watch unrecognized.")
		}
	}

	return succeeded, discovered, true, strings.Join(parts, " "), effect, cost, fallout
}
