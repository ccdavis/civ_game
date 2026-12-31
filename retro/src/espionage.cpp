// espionage.cpp - translation of internal/game/espionage.go.
#include "api.h"

// CovertOpOrder defines the canonical display order of covert operations.
const Str CovertOpOrder[] = {
    "sabotage_forts",
    "sabotage_fleet",
    "sabotage_barracks",
    "sabotage_infra",
    "foment_unrest",
    "undermine_alliance",
    "spread_faith",
    "strike_temples",
};
const int CovertOpOrder_COUNT = 8;

// CovertOps maps covert op IDs to their specification.
// PORT-NOTE: the Go map is a table of structs filled on first use and searched by ID; an absent
// ID gives the zero-valued spec, as the Go map does.
enum { COVERT_OPS_COUNT = 8 };
// PORT-NOTE: a RawArr, not an array (see RawArr in core.h): each entry is given its zero value
// before it is filled.
static RawArr<CovertOpSpec, COVERT_OPS_COUNT> covertOpsTable;
// PORT-NOTE: kept in a RawArr and given its zero value on first use, not declared as an object:
// an object built at program start was not possible in the 16-bit build (set aside on the git
// branch retro-dos16), and this way is kept.
static RawArr<CovertOpSpec, 1> covertOpsZero;
static bool covertOpsZeroMade = false;
static bool covertOpsFilled = false;

LOCAL void covertOpsSet(int i, Str id, Str name, real cost, real baseSuccess, real baseDetect, Str desc) {
    CovertOpSpec *s = &covertOpsTable[i];
    *s = CovertOpSpec();
    s->ID = id;
    s->Name = name;
    s->Cost = cost;
    s->BaseSuccess = baseSuccess;
    s->BaseDetect = baseDetect;
    s->Desc = desc;
}

LOCAL void covertOpsFill() {
    covertOpsFilled = true;
    covertOpsSet(0, "sabotage_forts", "Sabotage Fortifications", 65.0, 0.62, 0.28,
                 "Bribe gate-wardens and undermine curtain walls and towers (-10 to -18 Forts, -1.5 Capital).");
    covertOpsSet(1, "sabotage_fleet", "Burn Dockyards & Fleet", 85.0, 0.56, 0.34,
                 "Set fire to harbor slipways and moored war-galleys (destroys 15-28% of fleet, -2.0 Forests).");
    covertOpsSet(2, "sabotage_barracks", "Sabotage Barracks & Stores", 75.0, 0.58, 0.32,
                 "Spoil camp provisions, foul wells, and suborn desertion (-6 to -11 Train, -4 to -9% Troops, -10 to -22k Grain).");
    covertOpsSet(3, "sabotage_infra", "Sabotage Civic Infrastructure", 90.0, 0.55, 0.35,
                 "Breach irrigation canals, fire public granaries, and break causeways (-3.5 to -6.5 Capital, -4 to -7 Stability).");
    covertOpsSet(4, "foment_unrest", "Foment Domestic Unrest", 60.0, 0.66, 0.26,
                 "Suborn rival factions, street orators, and restive bondmen (-7 to -12 Stability, +8 to +15 Slave Unrest).");
    covertOpsSet(5, "undermine_alliance", "Undermine Foreign Alliance / Ties", 80.0, 0.64, 0.30,
                 "Circulate forged dispatches and stir faction clamor against a rival's ally or trading partner.");
    covertOpsSet(6, "spread_faith", "Send Missionaries of Our Faith", 55.0, 0.70, 0.10,
                 "Dispatch preachers to win converts to our state faith; difficult where throne and temple stand close, though a zealous minority breeds discord and may aid our armies.");
    covertOpsSet(7, "strike_temples", "Burn Temples & Seize Priests", 80.0, 0.55, 0.36,
                 "Send night-raiders to burn shrines, seize votive offerings, and carry off priests; potent against a temple-led state, vain where priests hold little sway.");
}

LOCAL int covertOpsFind(Str id) {
    if (!covertOpsFilled) {
        covertOpsFill();
    }
    for (int i = 0; i < COVERT_OPS_COUNT; i++) {
        if (seq(covertOpsTable[i].ID, id)) {
            return i;
        }
    }
    return -1;
}

const CovertOpSpec &CovertOps(Str id) {
    int i = covertOpsFind(id);
    if (i < 0) {
        if (!covertOpsZeroMade) {
            covertOpsZero[0] = CovertOpSpec();
            covertOpsZeroMade = true;
        }
        return covertOpsZero[0];
    }
    return covertOpsTable[i];
}

bool HasCovertOp(Str id) { return covertOpsFind(id) >= 0; }

// PORT-NOTE: slices.Contains(world.TurnActionsUsed, key). FixedVec<Str, N> has no text search,
// so this helper loops with seq.
LOCAL bool espionage_turnActionUsed(WorldState *world, Str key) {
    for (int i = 0; i < world->TurnActionsUsed.len(); i++) {
        if (seq(world->TurnActionsUsed[i], key)) {
            return true;
        }
    }
    return false;
}

// CovertOpAvailable reports whether actorID can mount opID against targetID at all, and if not, why.
// It is the one statement of these rules, used by the terminal, the browser and the computer-run realms.
OkMsg CovertOpAvailable(WorldState *world, Str actorID, Str targetID, Str opID) {
    Nation *actor = world->Nations.get(actorID);
    Nation *target = world->Nations.get(targetID);
    if (actor == 0 || target == 0 || !target->Alive) {
        return OkMsg(false, "no such realm");
    }
    if (seq(opID, "sabotage_forts")) {
        if (target->Fortifications <= 12.0) {
            return OkMsg(false, "their walls are already in ruins");
        }
    } else if (seq(opID, "sabotage_fleet")) {
        if (!target->IsCoastal || target->Fleet <= 0) {
            return OkMsg(false, "they have no fleet");
        }
    } else if (seq(opID, "sabotage_barracks")) {
        if (target->StandingTroops <= 0) {
            return OkMsg(false, "they have no army");
        }
    } else if (seq(opID, "sabotage_infra")) {
        if (target->Greer.Capital <= 14.0) {
            return OkMsg(false, "they have little left to wreck");
        }
    } else if (seq(opID, "undermine_alliance")) {
        if (EligibleThirdParties(world, actorID, targetID).len() == 0) {
            return OkMsg(false, "they have no allies or friends to turn");
        }
    } else if (seq(opID, "spread_faith")) {
        Str mine = actor->Religion.StateReligionID;
        if (seq(target->Religion.StateReligionID, mine)) {
            return OkMsg(false, "they already hold to our faith");
        }
        if (target->Religion.FaithShares.get(mine) >= maxMissionShare) {
            return OkMsg(false, "our faith has spread there as far as preaching can take it");
        }
    } else if (seq(opID, "strike_temples")) {
        if (target->Religion.PriesthoodInfluence < templeSwayNeeded) {
            return OkMsg(false, "their priests hold too little sway over the state for this to shake it");
        }
        if (target->Religion.TempleNetwork <= 10.0) {
            return OkMsg(false, "they have few temples left");
        }
    }
    return OkMsg(true, "");
}

// EligibleThirdParties returns third nations sharing an alliance, trade pact, or warm ties with target.
List<ThirdPartyTie> EligibleThirdParties(WorldState *world, Str playerID, Str targetID) {
    List<ThirdPartyTie> res;
    StrList ids = world->AliveNationIDs();
    for (int i = 0; i < ids.len(); i++) {
        Str nid = ids[i];
        if (seq(nid, playerID) || seq(nid, targetID)) {
            continue;
        }
        if (world->AtWar(targetID, nid)) {
            continue;
        }
        if (world->IsAllied(targetID, nid)) {
            ThirdPartyTie tie;
            tie.NationID = nid;
            tie.TieLabel = "ALLY";
            res.push(tie);
        } else if (world->HasTradePact(targetID, nid)) {
            ThirdPartyTie tie;
            tie.NationID = nid;
            tie.TieLabel = "TRADE";
            res.push(tie);
        } else if (world->Relations.get(targetID, nid) >= 10) {
            ThirdPartyTie tie;
            tie.NationID = nid;
            tie.TieLabel = "FRIENDLY";
            res.push(tie);
        }
    }
    return res;
}

// EstimateCovertOdds computes transparent success and exposure odds for a covert operation.
CovertOdds EstimateCovertOdds(WorldState *world, Str playerID, Str targetID, Str opID) {
    CovertOpSpec op = CovertOps(opID);
    Nation *player = world->Nations.get(playerID);
    Nation *target = world->Nations.get(targetID);
    bool atWar = world->AtWar(playerID, targetID);

    real success = op.BaseSuccess;
    real detect = op.BaseDetect;
    StrList factors;

    if (atWar) {
        success -= 0.18;
        detect += 0.14;
        factors.push("wartime security (-18% succ, +14% risk)");
    } else if (world->HasTradePact(playerID, targetID)) {
        success += 0.07;
        detect -= 0.04;
        factors.push("trade merchant cover (+7% succ)");
    }

    if (target->Stability < 50.0) {
        success += 0.10;
        detect -= 0.05;
        factors.push("low target stability (+10% succ)");
    } else if (target->Stability >= 78.0) {
        success -= 0.07;
        detect += 0.06;
        factors.push("high target stability (-7% succ)");
    }

    if (target->Greer.CollapseStage >= 2) {
        success += 0.08;
        detect -= 0.04;
        factors.push("weakened institutions (+8% succ)");
    }

    if (target->Friendliness <= 3 && target->Monetization < 0.25) {
        success -= 0.08;
        detect += 0.07;
        factors.push("closed/xenophobic realm (-8% succ)");
    } else if (target->Monetization >= 0.55) {
        success += 0.05;
        factors.push("commercial bribery (+5% succ)");
    }

    if (player->Tech.Civic > 0) {
        success += (real)player->Tech.Civic * 0.04;
        detect -= (real)player->Tech.Civic * 0.025;
        factors.push(sfmt("Civic Lv.%ld (+%ld%% succ)", player->Tech.Civic, player->Tech.Civic * 4));
    }

    real sway = target->Religion.PriesthoodInfluence / 100.0;
    if (seq(opID, "spread_faith")) {
        // Preaching is easy where the temples are weak and tolerant, hard and dangerous where
        // throne and temple are one.
        success -= 0.35 * sway;
        detect += 0.50 * sway;
        if (Religions(target->Religion.StateReligionID).Intolerant) {
            success -= 0.12;
            detect += 0.15;
            factors.push("their faith tolerates no other (-12% succ, +15% risk)");
        }
        real succPen = goRound(35 * sway);
        real riskAdd = goRound(50 * sway);
        if (succPen >= 1 && riskAdd >= 1) {
            factors.push(sfmt("their priesthood's sway (-%.0f%% succ, +%.0f%% risk)", succPen, riskAdd));
        } else if (riskAdd >= 1) {
            factors.push(sfmt("their priesthood's sway (+%.0f%% risk)", riskAdd));
        }
    } else if (seq(opID, "strike_temples")) {
        detect += 0.10 * sway;
        factors.push("temples are watched");
    }

    success = RoundTo(Clamp(success, 0.15, 0.88), 2);
    real detectOnSuccess = RoundTo(Clamp(detect, 0.12, 0.78), 2);
    real detectOnFail = RoundTo(Clamp(detectOnSuccess + 0.16, 0.20, 0.88), 2);

    CovertOdds odds;
    odds.OpID = opID;
    odds.Name = op.Name;
    odds.Cost = op.Cost;
    odds.AtWar = atWar;
    odds.SuccessChance = success;
    odds.DetectOnSuccess = detectOnSuccess;
    odds.DetectOnFail = detectOnFail;
    odds.Factors = factors;
    return odds;
}

// RunCovertOperation executes a covert sabotage or subversion operation by the player against targetID.
OkMsg RunCovertOperation(WorldState *world, Str targetID, Str opID, RNG *rng, Str thirdPartyID) {
    CovertResult res = RunCovertOperationBy(world, world->PlayerID, targetID, opID, rng, thirdPartyID);
    return OkMsg(res.Succeeded, res.Message);
}

// RunCovertOperationBy executes a covert operation by any realm against targetID. The rules,
// costs, odds and consequences are the same whoever acts; only the player's own operations are
// limited to one per target per year through the turn's action list.
CovertResult RunCovertOperationBy(WorldState *world, Str actorID, Str targetID, Str opID, RNG *rng, Str thirdPartyID) {
    bool ok;
    bool discovered;
    bool attempted;
    Str msg;
    Str effect;
    real cost;
    StrList fallout;
    runCovertOperation(world, actorID, targetID, opID, rng, thirdPartyID, &ok, &discovered, &attempted, &msg, &effect, &cost, &fallout);
    CovertResult res;
    res.Attempted = attempted;
    res.Succeeded = ok;
    res.Discovered = discovered;
    res.Message = msg;
    res.Effect = effect;
    res.Fallout = fallout;
    res.OpID = opID;
    res.Cost = cost;
    return res;
}

// PORT-NOTE: Go's closure `fail` inside runCovertOperation, which returns the seven results of an
// operation that could not be mounted. Here it fills the result parameters; the caller returns
// straight after calling it.
LOCAL void runCovertOperation_fail(Str msg, bool *succeededOut, bool *discoveredOut, bool *attempted, Str *message, Str *effect, real *costOut, StrList *fallout) {
    *succeededOut = false;
    *discoveredOut = false;
    *attempted = false;
    *message = msg;
    *effect = "";
    *costOut = 0;
    *fallout = StrList();
}

void runCovertOperation(WorldState *world, Str actorID, Str targetID, Str opID, RNG *rng, Str thirdPartyID, bool *succeededOut, bool *discoveredOut, bool *attempted, Str *message, Str *effect, real *costOut, StrList *fallout) {
    // PORT-NOTE: Go's named results start at their zero values; effect and fallout are built up
    // in place below, as the Go code does.
    *succeededOut = false;
    *discoveredOut = false;
    *attempted = false;
    *message = "";
    *effect = "";
    *costOut = 0;
    *fallout = StrList();

    if (!HasCovertOp(opID)) {
        runCovertOperation_fail("Unknown covert operation.", succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
        return;
    }
    Nation *player = world->Nations.get(actorID); // the realm that acts; named for the commonest case
    if (player == 0) {
        runCovertOperation_fail("Unknown realm.", succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
        return;
    }
    bool actorIsPlayer = seq(actorID, world->PlayerID);
    if (seq(targetID, player->ID)) {
        runCovertOperation_fail("Cannot conduct covert operations against your own realm.", succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
        return;
    }
    Nation *target = world->Nations.get(targetID);
    if (target == 0 || !target->Alive) {
        if (target != 0) {
            runCovertOperation_fail(sfmt("%s is no longer active.", target->ShortName), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
            return;
        }
        runCovertOperation_fail("Target realm not found.", succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
        return;
    }

    Str actionKey = scat("covert:", targetID);
    if (actorIsPlayer && espionage_turnActionUsed(world, actionKey)) {
        runCovertOperation_fail(sfmt("Your agents have already run a covert operation against %s this year.", target->ShortName), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
        return;
    }

    if (seq(opID, "sabotage_forts")) {
        if (target->Fortifications <= 12.0) {
            runCovertOperation_fail(sfmt("%s's fortifications are already minimal (%.0f).", target->ShortName, target->Fortifications), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
            return;
        }
    } else if (seq(opID, "sabotage_fleet")) {
        if (!target->IsCoastal || target->Fleet <= 0) {
            runCovertOperation_fail(sfmt("%s has no warships or naval dockyards to sabotage.", target->ShortName), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
            return;
        }
    } else if (seq(opID, "sabotage_barracks")) {
        if (target->StandingTroops <= 0) {
            runCovertOperation_fail(sfmt("%s has no standing army barracks to sabotage.", target->ShortName), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
            return;
        }
    } else if (seq(opID, "sabotage_infra")) {
        if (target->Greer.Capital <= 14.0) {
            runCovertOperation_fail(sfmt("%s has little civic infrastructure left to sabotage.", target->ShortName), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
            return;
        }
    } else if (seq(opID, "spread_faith") || seq(opID, "strike_temples")) {
        OkMsg avail = CovertOpAvailable(world, actorID, targetID, opID);
        if (!avail.ok) {
            runCovertOperation_fail(sfmt("Cannot do this in %s: %s.", target->ShortName, avail.msg), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
            return;
        }
    } else if (seq(opID, "undermine_alliance")) {
        bool valid = false;
        List<ThirdPartyTie> ties = EligibleThirdParties(world, player->ID, targetID);
        for (int i = 0; i < ties.len(); i++) {
            const ThirdPartyTie &tp = ties[i];
            if (seq(tp.NationID, thirdPartyID)) {
                valid = true;
                break;
            }
        }
        if (seq(thirdPartyID, "") || !valid) {
            runCovertOperation_fail(sfmt("%s has no eligible foreign alliance or warm partnership with that realm to undermine.", target->ShortName), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
            return;
        }
    }

    CovertOdds odds = EstimateCovertOdds(world, player->ID, targetID, opID);
    real cost = odds.Cost;
    if (player->Treasury < cost) {
        runCovertOperation_fail(sfmt("Need %.0f %s to fund %s (have %.0f).", cost, player->CurrencyName, odds.Name, player->Treasury), succeededOut, discoveredOut, attempted, message, effect, costOut, fallout);
        return;
    }

    player->Treasury -= cost;
    if (actorIsPlayer) {
        world->TurnActionsUsed.push(keep(actionKey));
    }

    bool succeeded = rng->Float64() < odds.SuccessChance;
    real detectProb = odds.DetectOnFail;
    if (succeeded) {
        detectProb = odds.DetectOnSuccess;
    }
    bool discovered = rng->Float64() < detectProb;
    bool atWar = odds.AtWar;

    StrList parts;

    if (succeeded) {
        if (seq(opID, "sabotage_forts")) {
            real dmg = rng->Uniform(10.0, 18.0);
            real oldF = target->Fortifications;
            target->Fortifications = Clamp(target->Fortifications - dmg, 10.0, 100.0);
            real actual = oldF - target->Fortifications;
            real capLoss = fmin2(1.5, fmax2(0.0, target->Greer.Capital - 12.0));
            target->Greer.Capital -= capLoss;
            target->Greer.SyncWorks(target->ID);
            target->Greer.Waste += capLoss;
            parts.push(sfmt(
                "SABOTAGE SUCCEEDED! Paid sappers and bribed watchmen crippled %s's walls (-%.0f Forts, now %.0f).",
                target->ShortName, actual, target->Fortifications));
            *effect = sfmt("saboteurs brought down stretches of %s's walls", target->ShortName);

        } else if (seq(opID, "sabotage_fleet")) {
            real fleetShare = rng->Uniform(0.15, 0.28);
            Int lost = imin(target->Fleet, imin(14, imax(2, realToInt(goRound((real)target->Fleet * fleetShare)))));
            target->Fleet = imax(0, target->Fleet - lost);
            target->Greer.Forests = fmax2(12.0, target->Greer.Forests - 2.0);
            world->ReconcileCampaignForces();
            parts.push(sfmt(
                "DOCKYARD FIRE SUCCEEDED! Arsonists burned %ld of %s's %s at anchor (%ld %s left) and scorched timber yards.",
                lost, target->ShortName, Pluralize(lost, "warship", "warships"), target->Fleet, Pluralize(target->Fleet, "ship", "ships")));
            *effect = sfmt("fire in the dockyards destroyed %ld of %s's %s", lost, target->ShortName, Pluralize(lost, "warship", "warships"));

        } else if (seq(opID, "sabotage_barracks")) {
            real trainLoss = rng->Uniform(6.0, 11.0);
            target->ArmyTraining = Clamp(target->ArmyTraining - trainLoss, 20.0, 100.0);
            real troopShare = rng->Uniform(0.04, 0.09);
            Int troopLoss = imin(target->StandingTroops, imax(150, realToInt((real)target->StandingTroops * troopShare)));
            target->StandingTroops = imax(0, target->StandingTroops - troopLoss);
            target->RemoveTroopsProportionally(troopLoss);
            target->ReturnSoldiersToCivilians(troopLoss / 2); // bribed deserters scatter home or abroad
            real grainLoss = fmin2(target->GrainStores, rng->Uniform(10.0, 22.0));
            target->GrainStores = fmax2(0.0, target->GrainStores - grainLoss);
            world->ReconcileCampaignForces();
            parts.push(sfmt(
                "BARRACKS SABOTAGE SUCCEEDED! Tainted stores and bribed deserters cost %s %s soldiers, -%.0f Training (now %.0f), and -%.0fk grain!",
                target->ShortName, FormatComma(troopLoss), trainLoss, target->ArmyTraining, grainLoss));
            *effect = sfmt("poisoned stores and bribed deserters cost %s's army %s soldiers and much of its drill", target->ShortName, FormatComma(troopLoss));

        } else if (seq(opID, "sabotage_infra")) {
            real capDmg = fmin2(fmax2(0.0, target->Greer.Capital - 12.0), rng->Uniform(3.5, 6.5));
            target->Greer.Capital -= capDmg;
            target->Greer.SyncWorks(target->ID);
            target->Greer.Waste += capDmg;
            real stabDmg = rng->Uniform(4.0, 7.0);
            target->Stability = Clamp(target->Stability - stabDmg, 0.0, 100.0);
            parts.push(sfmt(
                "INFRASTRUCTURE SABOTAGE SUCCEEDED! Breached canals and fired granaries laid waste %.1f of %s's public works and shook public order (-%.0f).",
                capDmg, target->ShortName, stabDmg));
            *effect = sfmt("breached canals and burned granaries did great damage to %s's public works", target->ShortName);

        } else if (seq(opID, "foment_unrest")) {
            real stabDmg = rng->Uniform(7.0, 12.0);
            target->Stability = Clamp(target->Stability - stabDmg, 0.0, 100.0);
            Str slaveMsg = "";
            if (target->Slaves >= 50.0) {
                real unrestAdd = rng->Uniform(8.0, 15.0);
                target->SlaveUnrest = Clamp(target->SlaveUnrest + unrestAdd, 0.0, 100.0);
                slaveMsg = sfmt(" and inflamed servile unrest (+%.0f, now %.0f)", unrestAdd, target->SlaveUnrest);
            }
            parts.push(sfmt(
                "SUBVERSION SUCCEEDED! Suborned factions and street agitators convulsed %s (-%.0f Stability, now %.0f)%s.",
                target->ShortName, stabDmg, target->Stability, slaveMsg));
            *effect = sfmt("paid agitators stirred riots and faction strife in %s", target->ShortName);

        } else if (seq(opID, "spread_faith")) {
            real gained;
            Str name;
            spreadFaith(player, target, rng, &gained, &name);
            parts.push(sfmt(
                "MISSION SUCCEEDED! Our preachers won converts in %s: %.0f in every hundred there now follow %s.",
                target->ShortName, target->Religion.FaithShares.get(player->Religion.StateReligionID) * 100, name));
            *effect = sfmt("preachers of %s won many converts in %s (about %.0f in every hundred more)", name, target->ShortName, gained * 100);

        } else if (seq(opID, "strike_temples")) {
            Int priests;
            real loot;
            strikeTemples(world, player, target, rng, &priests, &loot);
            parts.push(sfmt(
                "TEMPLES STRUCK! Raiders put shrines in %s to the torch, carrying off %ld %s and %.0f in votive treasure; their priesthood is in uproar.",
                target->ShortName, priests, Pluralize(priests, "priest", "priests"), loot));
            *effect = sfmt("raiders in the night burned shrines in %s and carried off %ld %s", target->ShortName, priests, Pluralize(priests, "priest", "priests"));

        } else if (seq(opID, "undermine_alliance")) {
            Nation *third = world->Nations.get(thirdPartyID);
            Int relDrop = rng->Range(25, 40);
            Int newTRel = world->AdjustRelation(targetID, thirdPartyID, -relDrop);

            target->Stability = Clamp(target->Stability - rng->Uniform(4.0, 7.0), 0.0, 100.0);
            third->Stability = Clamp(third->Stability - rng->Uniform(2.0, 4.0), 0.0, 100.0);
            world->SetAllianceStrain(targetID, thirdPartyID, 3);

            if (world->IsAllied(targetID, thirdPartyID)) {
                if (newTRel < 12 || (target->Stability < 50.0 && rng->Float64() < 0.65)) {
                    world->RemoveAlliance(targetID, thirdPartyID);
                    parts.push(sfmt(
                        "ALLIANCE SHATTERED! Forged dispatches and paid orators turned %s and %s against one another (mutual Rel %+ld), shattering their Defensive Alliance!",
                        target->ShortName, third->ShortName, newTRel));
                    *effect = sfmt("forged letters and paid orators broke the alliance between %s and %s", target->ShortName, third->ShortName);
                    world->Chronicle.push(sfmt(
                        "Year %ld: Amid faction unrest and mutual suspicion, the alliance between %s and %s collapsed!",
                        world->Year, target->ShortName, third->ShortName));
                } else {
                    parts.push(sfmt(
                        "ALLIANCE UNDERMINED! Suspicion and faction clamor now divide %s and %s (mutual Rel %+ld); for the next 3 years they are likely to refuse aid if either is attacked!",
                        target->ShortName, third->ShortName, newTRel));
                    *effect = sfmt("forged letters and paid orators turned %s and its ally %s against each other; for some years neither is likely to come to the other's aid", target->ShortName, third->ShortName);
                }
            } else if (world->HasTradePact(targetID, thirdPartyID) && newTRel < 0) {
                world->RemoveTradePact(targetID, thirdPartyID);
                parts.push(sfmt(
                    "DISCORD SOWN! Paid agitators poisoned ties between %s and %s (mutual Rel %+ld), breaking their Trade Pact and blocking any alliance!",
                    target->ShortName, third->ShortName, newTRel));
                *effect = sfmt("forged letters and paid orators set %s and %s at odds and ended their trade pact", target->ShortName, third->ShortName);
            } else {
                parts.push(sfmt(
                    "DISCORD SOWN! Forged rumors chilled ties between %s and %s (mutual Rel %+ld) and stirred domestic opposition against cooperation.",
                    target->ShortName, third->ShortName, newTRel));
                *effect = sfmt("forged letters and paid orators set %s and %s against each other", target->ShortName, third->ShortName);
            }
        }
    } else {
        parts.push(sfmt("COVERT OPERATION FAILED! Your agents could not carry out %s in %s.", odds.Name, target->ShortName));
    }

    if (discovered) {
        if (!atWar) {
            Int relPen = 34;
            real presPen = 6.5;
            if (succeeded) {
                relPen = 24;
                presPen = 4.0;
            }
            Int newRel = world->AdjustRelation(player->ID, targetID, -relPen);
            player->Prestige = Clamp(player->Prestige - presPen, 0.0, 100.0);

            StrList blowbackNotes = strList(
                sfmt("EXPOSED! %s's watchmen traced the plot to %s (Rel -%ld to %+ld, Prestige -%.0f).",
                     target->ShortName, player->Capital, relPen, newRel, presPen),
                (Str)0);
            if (world->IsAllied(player->ID, targetID)) {
                world->RemoveAlliance(player->ID, targetID);
                blowbackNotes.push(sfmt("%s tore up its Alliance with you in outrage!", target->ShortName));
                fallout->push(sfmt("%s tore up its alliance with %s over the plot.", target->ShortName, player->ShortName));
            } else if (world->HasTradePact(player->ID, targetID) && (!succeeded || newRel < 0)) {
                world->RemoveTradePact(player->ID, targetID);
                blowbackNotes.push(sfmt("%s cancelled its Trade Pact with you!", target->ShortName));
                fallout->push(sfmt("%s cancelled its trade pact with %s over the plot.", target->ShortName, player->ShortName));
            }

            if (!succeeded) {
                real seized = RoundTo(cost * 0.40, 1);
                target->Treasury += seized;
                player->Stability = Clamp(player->Stability - 4.0, 0.0, 100.0);
                blowbackNotes.push(sfmt(
                    "BLOW-BACK: Captured agents confessed under questioning; %s seized %.0f of your bribe silver and scandal shook your council (-4 Stability)!",
                    target->ShortName, seized));
                if (seq(opID, "undermine_alliance") && !seq(thirdPartyID, "")) {
                    Nation *third = world->Nations.get(thirdPartyID);
                    Int t3Rel = world->AdjustRelation(player->ID, thirdPartyID, -18);
                    blowbackNotes.push(sfmt("%s also learned of your plot (Rel -18, now %+ld)!", third->ShortName, t3Rel));
                }

                // A wronged computer-run realm may answer with war. The player decides that for himself.
                if (!seq(targetID, world->PlayerID) && target->Warlikeness >= 7 && newRel <= -55 && world->TruceYears(player->ID, targetID) == 0 && rng->Float64() < 0.35) {
                    world->RemoveTradePact(player->ID, targetID);
                    Str tids[2];
                    tids[0] = player->ID;
                    tids[1] = targetID;
                    for (int ti = 0; ti < 2; ti++) {
                        Str tid = tids[ti];
                        if (world->Tributes.has(tid)) {
                            Tribute info = world->Tributes.get(tid);
                            if (seq(info.Overlord, player->ID) || seq(info.Overlord, targetID)) {
                                world->Tributes.del(tid);
                            }
                        }
                    }
                    // PORT-NOTE: the pair is kept in the world, so the target's id is taken from
                    // the realm itself (target->ID, the same text as targetID) rather than from
                    // the parameter, which may be a temporary string.
                    world->Wars.push(MakePair(player->ID, target->ID));
                    world->SetRelation(player->ID, targetID, imin(-60, newRel));
                    blowbackNotes.push(sfmt("RETALIATION! Enraged by your sabotage, %s DECLARED WAR on you!", target->Name));
                    world->Chronicle.push(sfmt("Year %ld: Exposed sabotage provoked %s to declare war on %s!", world->Year, target->Name, player->Name));
                    StrList allyNotes = CallDefensiveAllies(world, targetID, player->ID);
                    for (int ai = 0; ai < allyNotes.len(); ai++) {
                        Str an = allyNotes[ai];
                        world->Chronicle.push(sfmt("Year %ld: %s", world->Year, an));
                    }
                    blowbackNotes.append(allyNotes);
                    fallout->push(sfmt("WAR DECLARED! Enraged by the plot, %s declared war on %s!", target->Name, player->Name));
                    fallout->append(allyNotes);
                }
            } else {
                world->Chronicle.push(sfmt("Year %ld: %s's agents were exposed sabotaging %s!", world->Year, player->ShortName, target->ShortName));
            }
            parts.append(blowbackNotes);
        } else {
            real presPen = 5.0;
            if (succeeded) {
                presPen = 3.0;
            }
            player->Prestige = Clamp(player->Prestige - presPen, 0.0, 100.0);
            world->AdjustRelation(player->ID, targetID, -10);
            if (!succeeded) {
                real seized = RoundTo(cost * 0.35, 1);
                target->Treasury += seized;
                player->Stability = Clamp(player->Stability - 3.0, 0.0, 100.0);
                parts.push(sfmt(
                    "CAPTURED & BLOW-BACK! Wartime guards caught your agents, seized %.0f of your bribe coin, and paraded captives (-%.0f Prestige, -3 Stability).",
                    seized, presPen));
            } else {
                parts.push(sfmt(
                    "EXPOSED! Enemy sentries identified %s's hand behind the strike (-%.0f Prestige).",
                    player->ShortName, presPen));
            }
        }
    } else {
        if (succeeded) {
            parts.push("Your agents withdrew undetected, leaving no trail back to your council.");
        } else {
            parts.push("Your agents broke off the attempt quietly and slipped past the watch unrecognized.");
        }
    }

    *succeededOut = succeeded;
    *discoveredOut = discovered;
    *attempted = true;
    *message = sjoin(parts, " ");
    *costOut = cost;
}
