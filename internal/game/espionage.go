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
}

// CovertOps maps covert op IDs to their specification.
var CovertOps = map[string]CovertOpSpec{
	"sabotage_forts": {
		ID:          "sabotage_forts",
		Name:        "Sabotage Fortifications",
		Cost:        65.0,
		BaseSuccess: 0.62,
		BaseDetect:  0.28,
		Desc:        "Bribe gatekeepers & undermine walls/towers (-10 to -18 Forts, -1.5 Capital).",
	},
	"sabotage_fleet": {
		ID:          "sabotage_fleet",
		Name:        "Burn Dockyards & Fleet",
		Cost:        85.0,
		BaseSuccess: 0.56,
		BaseDetect:  0.34,
		Desc:        "Torch harbor slipways & warships (destroys 15-28% of fleet, -2.0 Forests).",
	},
	"sabotage_barracks": {
		ID:          "sabotage_barracks",
		Name:        "Sabotage Barracks & Stores",
		Cost:        75.0,
		BaseSuccess: 0.58,
		BaseDetect:  0.32,
		Desc:        "Ruin camp rations, taint wells & spur desertion (-6 to -11 Train, -4 to -9% Troops, -10 to -22k Grain).",
	},
	"sabotage_infra": {
		ID:          "sabotage_infra",
		Name:        "Sabotage Civic Infrastructure",
		Cost:        90.0,
		BaseSuccess: 0.55,
		BaseDetect:  0.35,
		Desc:        "Breach canals, burn granaries & smash roads (-3.5 to -6.5 Capital into Waste, -4 to -7 Stability).",
	},
	"foment_unrest": {
		ID:          "foment_unrest",
		Name:        "Foment Domestic Unrest",
		Cost:        60.0,
		BaseSuccess: 0.66,
		BaseDetect:  0.26,
		Desc:        "Fund rival factions, agitators & restive laborers (-7 to -12 Stability, +8 to +15 Slave Unrest).",
	},
	"undermine_alliance": {
		ID:          "undermine_alliance",
		Name:        "Undermine Foreign Alliance / Ties",
		Cost:        80.0,
		BaseSuccess: 0.64,
		BaseDetect:  0.30,
		Desc:        "Plant forged letters & stir public opposition against a rival's ally/partner (strains or shatters alliances).",
	},
}

// ThirdPartyTie describes a target realm's foreign tie eligible for subversion.
type ThirdPartyTie struct {
	NationID string
	TieLabel string // "ALLY", "TRADE", "FRIENDLY"
}

// EligibleThirdParties returns third nations sharing an alliance, trade pact, or warm ties with target.
func EligibleThirdParties(world *WorldState, playerID, targetID string) []ThirdPartyTie {
	var res []ThirdPartyTie
	for nid, n := range world.AliveNations() {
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
		_ = n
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

// RunCovertOperation executes a covert sabotage or subversion operation against targetID.
func RunCovertOperation(world *WorldState, targetID, opID string, rng *RNG, thirdPartyID string) (bool, string) {
	if _, ok := CovertOps[opID]; !ok {
		return false, "Unknown covert operation."
	}
	player := world.Nations[world.PlayerID]
	if targetID == player.ID {
		return false, "Cannot conduct covert operations against your own realm."
	}
	target := world.Nations[targetID]
	if target == nil || !target.Alive {
		if target != nil {
			return false, fmt.Sprintf("%s is no longer active.", target.ShortName)
		}
		return false, "Target realm not found."
	}

	actionKey := "covert:" + targetID
	if slices.Contains(world.TurnActionsUsed, actionKey) {
		return false, fmt.Sprintf("Your agents have already run a covert operation against %s this year.", target.ShortName)
	}

	switch opID {
	case "sabotage_forts":
		if target.Fortifications <= 12.0 {
			return false, fmt.Sprintf("%s's fortifications are already minimal (%.0f).", target.ShortName, target.Fortifications)
		}
	case "sabotage_fleet":
		if !target.IsCoastal || target.Fleet <= 0 {
			return false, fmt.Sprintf("%s has no warships or naval dockyards to sabotage.", target.ShortName)
		}
	case "sabotage_barracks":
		if target.StandingTroops <= 0 {
			return false, fmt.Sprintf("%s has no standing army barracks to sabotage.", target.ShortName)
		}
	case "sabotage_infra":
		if target.Greer.Capital <= 14.0 {
			return false, fmt.Sprintf("%s has little civic infrastructure left to sabotage.", target.ShortName)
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
			return false, fmt.Sprintf("%s has no eligible foreign alliance or warm partnership with that realm to undermine.", target.ShortName)
		}
	}

	odds := EstimateCovertOdds(world, player.ID, targetID, opID)
	cost := odds.Cost
	if player.Treasury < cost {
		return false, fmt.Sprintf("Need %.0f %s to fund %s (have %.0f).", cost, player.CurrencyName, odds.Name, player.Treasury)
	}

	player.Treasury -= cost
	world.TurnActionsUsed = append(world.TurnActionsUsed, actionKey)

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
			target.Greer.Waste += capLoss
			parts = append(parts, fmt.Sprintf(
				"SABOTAGE SUCCEEDED! Paid sappers and bribed watchmen crippled %s's walls (-%.0f Forts, now %.0f).",
				target.ShortName, actual, target.Fortifications,
			))

		case "sabotage_fleet":
			lost := min(target.Fleet, min(14, max(2, int(math.Round(float64(target.Fleet)*rng.Uniform(0.15, 0.28))))))
			target.Fleet = max(0, target.Fleet-lost)
			target.Greer.Forests = math.Max(12.0, target.Greer.Forests-2.0)
			world.ReconcileCampaignForces()
			parts = append(parts, fmt.Sprintf(
				"DOCKYARD FIRE SUCCEEDED! Arsonists burned %d of %s's %s at anchor (%d %s left) and scorched timber yards.",
				lost, target.ShortName, Pluralize(lost, "warship", "warships"), target.Fleet, Pluralize(target.Fleet, "ship", "ships"),
			))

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

		case "sabotage_infra":
			capDmg := math.Min(math.Max(0.0, target.Greer.Capital-12.0), rng.Uniform(3.5, 6.5))
			target.Greer.Capital -= capDmg
			target.Greer.Waste += capDmg
			stabDmg := rng.Uniform(4.0, 7.0)
			target.Stability = Clamp(target.Stability-stabDmg, 5.0, 100.0)
			parts = append(parts, fmt.Sprintf(
				"INFRASTRUCTURE SABOTAGE SUCCEEDED! Breached canals and torched granaries ruined %.1f of %s's capital into waste and shook stability (-%.0f).",
				capDmg, target.ShortName, stabDmg,
			))

		case "foment_unrest":
			stabDmg := rng.Uniform(7.0, 12.0)
			target.Stability = Clamp(target.Stability-stabDmg, 5.0, 100.0)
			slaveMsg := ""
			if target.Slaves >= 5.0 {
				unrestAdd := rng.Uniform(8.0, 15.0)
				target.SlaveUnrest = Clamp(target.SlaveUnrest+unrestAdd, 0.0, 100.0)
				slaveMsg = fmt.Sprintf(" and inflamed servile unrest (+%.0f, now %.0f)", unrestAdd, target.SlaveUnrest)
			}
			parts = append(parts, fmt.Sprintf(
				"SUBVERSION SUCCEEDED! Funded factions and agitators shook %s (-%.0f Stability, now %.0f)%s.",
				target.ShortName, stabDmg, target.Stability, slaveMsg,
			))

		case "undermine_alliance":
			third := world.Nations[thirdPartyID]
			relDrop := rng.Range(25, 40)
			newTRel := world.AdjustRelation(targetID, thirdPartyID, -relDrop)

			target.Stability = Clamp(target.Stability-rng.Uniform(4.0, 7.0), 5.0, 100.0)
			third.Stability = Clamp(third.Stability-rng.Uniform(2.0, 4.0), 5.0, 100.0)
			world.SetAllianceStrain(targetID, thirdPartyID, 3)

			if world.IsAllied(targetID, thirdPartyID) {
				if newTRel < 12 || (target.Stability < 50.0 && rng.Float64() < 0.65) {
					world.RemoveAlliance(targetID, thirdPartyID)
					parts = append(parts, fmt.Sprintf(
						"ALLIANCE SHATTERED! Forged dispatches and paid orators turned %s and %s against each other (mutual Rel %+d)—their Defensive Alliance collapsed!",
						target.ShortName, third.ShortName, newTRel,
					))
					world.Chronicle = append(world.Chronicle, fmt.Sprintf(
						"Year %d: Amid faction unrest and mutual suspicion, the alliance between %s and %s collapsed!",
						world.Year, target.ShortName, third.ShortName,
					))
				} else {
					parts = append(parts, fmt.Sprintf(
						"ALLIANCE UNDERMINED! Anti-war unrest and suspicion now divide %s and %s (mutual Rel %+d). For the next 3 years, they are likely to refuse to aid each other if attacked!",
						target.ShortName, third.ShortName, newTRel,
					))
				}
			} else if world.HasTradePact(targetID, thirdPartyID) && newTRel < 0 {
				world.RemoveTradePact(targetID, thirdPartyID)
				parts = append(parts, fmt.Sprintf(
					"DISCORD SOWN! Paid agitators poisoned ties between %s and %s (mutual Rel %+d), breaking their Trade Pact and blocking any alliance!",
					target.ShortName, third.ShortName, newTRel,
				))
			} else {
				parts = append(parts, fmt.Sprintf(
					"DISCORD SOWN! Forged rumors chilled ties between %s and %s (mutual Rel %+d) and stirred domestic opposition against cooperation.",
					target.ShortName, third.ShortName, newTRel,
				))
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
			} else if world.HasTradePact(player.ID, targetID) && (!succeeded || newRel < 0) {
				world.RemoveTradePact(player.ID, targetID)
				blowbackNotes = append(blowbackNotes, fmt.Sprintf("%s cancelled its Trade Pact with you!", target.ShortName))
			}

			if !succeeded {
				seized := RoundTo(cost*0.40, 1)
				target.Treasury += seized
				player.Stability = Clamp(player.Stability-4.0, 5.0, 100.0)
				blowbackNotes = append(blowbackNotes, fmt.Sprintf(
					"BLOW-BACK: Captured agents confessed—%s seized %.0f of your bribe coin and domestic scandal shook your council (-4 Stability)!",
					target.ShortName, seized,
				))
				if opID == "undermine_alliance" && thirdPartyID != "" {
					third := world.Nations[thirdPartyID]
					t3Rel := world.AdjustRelation(player.ID, thirdPartyID, -18)
					blowbackNotes = append(blowbackNotes, fmt.Sprintf("%s also learned of your plot (Rel -18, now %+d)!", third.ShortName, t3Rel))
				}

				if target.Warlikeness >= 7 && newRel <= -55 && world.TruceYears(player.ID, targetID) == 0 && rng.Float64() < 0.35 {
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
				player.Stability = Clamp(player.Stability-3.0, 5.0, 100.0)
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
			parts = append(parts, "Your agents slipped away undetected—no trail leads back to your council.")
		} else {
			parts = append(parts, "Your agents aborted quietly and escaped before the watch could identify them.")
		}
	}

	return succeeded, strings.Join(parts, " ")
}
