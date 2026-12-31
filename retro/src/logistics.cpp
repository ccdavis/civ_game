// logistics.cpp - translation of internal/game/logistics.go.
#include "api.h"

// PORT-NOTE: slices.Contains(world.TurnActionsUsed, key). A FixedVec<Str, N> has no text search,
// so this file-local helper loops with seq.
LOCAL bool logistics_turnActionUsed(WorldState *world, Str key) {
    for (int i = 0; i < world->TurnActionsUsed.len(); i++) {
        if (seq(world->TurnActionsUsed[i], key)) {
            return true;
        }
    }
    return false;
}

// SetCampaignSupplyMode switches an active player campaign between home depot supply trains ("depot")
// and foraging off the enemy countryside ("forage").
OkMsg SetCampaignSupplyMode(WorldState *world, Str campaignID, Str mode) {
    if (world == 0) {
        return OkMsg(false, "No active world.");
    }
    if (!seq(mode, "depot") && !seq(mode, "forage")) {
        return OkMsg(false, "Supply stance must be depot or forage.");
    }
    Campaign *camp = 0;
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (seq(c->ID, campaignID) && seq(c->AttackerID, world->PlayerID)) {
            camp = c;
            break;
        }
    }
    if (camp == 0) {
        return OkMsg(false, "Campaign not found.");
    }
    Nation *dfn = world->Nations.get(camp->DefenderID);
    Str dfnName = camp->DefenderID;
    if (dfn != 0) {
        dfnName = dfn->ShortName;
    }
    camp->SupplyMode = keep(mode);
    if (seq(mode, "forage")) {
        return OkMsg(true, sfmt(
            "Ordered our host against %s to live off the enemy countryside: foraging eases home grain and silver outlays, though it slows sieges, raises camp sickness, and ravages enemy fields.",
            dfnName));
    }
    return OkMsg(true, sfmt(
        "Ordered supply trains and transport ships from our home magazines to provision our host against %s.",
        dfnName));
}

// campaignFieldUpkeep returns the annual home grain (in thousands) and coin required to sustain a
// realm's active campaigns and armies on the homeward march.
void campaignFieldUpkeep(Str nationID, WorldState *world, real *grain, real *coin) {
    *grain = 0;
    *coin = 0;
    if (world == 0) {
        return;
    }
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (!seq(c->AttackerID, nationID) || c->TroopsCommitted <= 0) {
            continue;
        }
        real k = (real)c->TroopsCommitted / 1000.0;
        if (seq(c->SupplyMode, "forage")) {
            *grain += k * 0.4;
            *coin += k * 1.6;
        } else {
            *grain += k * 1.4;
            *coin += k * 4.8;
        }
    }
    for (int i = 0; i < world->ReturningArmies.len(); i++) {
        const ReturningArmy &r = world->ReturningArmies[i];
        if (!seq(r.NationID, nationID) || r.Troops <= 0) {
            continue;
        }
        real k = (real)r.Troops / 1000.0;
        *grain += k * 1.0;
        *coin += k * 3.5;
    }
}

bool campaignBySea(Campaign *c, Nation *atk, Nation *dfn) {
    return c->FleetCommitted > 0 ||
           seq(c->Terrain, "coastal") ||
           seq(c->Objective, "naval_raid") ||
           (atk != 0 && atk->IsIsland) ||
           (dfn != 0 && dfn->IsIsland);
}

bool defenderHasSeaLifeline(WorldState *world, Campaign *camp, Nation *atk, Nation *dfn) {
    if (world == 0 || camp == 0 || atk == 0 || dfn == 0 || !dfn->IsCoastal) {
        return false;
    }
    Int defHomeFleet = world->FleetAtHome(dfn->ID);
    if (defHomeFleet < 8) {
        return false;
    }
    real defSea = (real)defHomeFleet * Doctrines(dfn->DoctrineID).Naval;
    real atkSea = (real)camp->FleetCommitted * Doctrines(atk->DoctrineID).Naval;
    return defSea >= atkSea * 0.95;
}

// updateCampaignSupplies updates each active campaign's seasonal SupplyLevel, applies foraging
// pillage on enemy soil/stores, and handles starvation desertion before camp sickness and battles.
void WorldState::updateCampaignSupplies(RNG *rng, StrList *playerNotes, StrList *worldNews) {
    WorldState *w = this;
    *playerNotes = StrList();
    *worldNews = StrList();
    (void)rng;
    for (int ci = 0; ci < w->Campaigns.len(); ci++) {
        Campaign *c = w->Campaigns[ci];
        Nation *atk = w->Nations.get(c->AttackerID);
        Nation *dfn = w->Nations.get(c->DefenderID);
        if (atk == 0 || dfn == 0 || !atk->Alive || !dfn->Alive || !w->AtWar(atk->ID, dfn->ID) || c->TroopsCommitted <= 0) {
            continue;
        }
        if (!seq(c->SupplyMode, "depot") && !seq(c->SupplyMode, "forage")) {
            c->SupplyMode = "depot";
        }
        if (c->SupplyLevel <= 0) {
            c->SupplyLevel = 100.0;
        }

        GreerState atkG = atk->Greer;
        atkG.SyncWorks(atk->ID);
        const MilitaryDoctrine &atkDoc = Doctrines(atk->DoctrineID);

        real target = 94.0;

        // 1. Home depot backing vs. foraging off enemy fields
        real needGrain = ((real)c->TroopsCommitted / 1000.0) * 2.5;
        real shortFrac = 0.0;
        if (atk->GrainStores < needGrain) {
            shortFrac = 1.0 - Clamp(atk->GrainStores / fmax2(1.0, needGrain), 0.0, 1.0);
        }
        if (seq(c->SupplyMode, "depot")) {
            target -= shortFrac * 34.0;
            if (atk->Treasury < 15.0) {
                target -= 12.0;
            }
        } else {
            real foragePen = 14.0;
            if (atkDoc.LightInfantry >= 1.20 || seq(atk->DoctrineID, "frontier")) {
                foragePen -= 6.0;
            }
            target -= foragePen;
            target -= shortFrac * 10.0;
            if (c->MarchYearsLeft == 0 && dfn->Alive) {
                dfn->Greer.SoilFertility = Clamp(dfn->Greer.SoilFertility - 1.2, 15.0, 120.0);
                if (dfn->GrainStores > 10.0) {
                    real plunder = fmin2(dfn->GrainStores * 0.04, 5.0);
                    dfn->GrainStores = fmax2(0.0, dfn->GrainStores - plunder);
                    real granaryCapacity = atk->GranaryCapacity();
                    atk->GrainStores = fmin2(granaryCapacity, atk->GrainStores + plunder);
                }
            }
        }

        // 2. Army size, distance, terrain & Road/Civic relief
        real rawStrain = fmax2(0.0, (real)(c->TroopsCommitted - 5500) / 1000.0) * 2.2;
        Str effTerrain = c->Terrain;
        if (seq(c->Objective, "besiege_capital") && c->Progress >= 35.0) {
            effTerrain = "siege";
        }
        if (seq(effTerrain, "pass")) {
            rawStrain += 13.0;
        } else if (seq(effTerrain, "hills")) {
            rawStrain += 6.0;
        } else if (seq(effTerrain, "siege")) {
            rawStrain += 7.0 + (real)c->TurnsActive * 4.5;
        }
        if (c->DistanceYears >= 2) {
            rawStrain += 12.0;
            if (c->MarchYearsLeft > 0) {
                rawStrain += 7.0;
            }
        }

        bool bySea = campaignBySea(c, atk, dfn);
        real roadRelief = fmin2(18.0, atkG.Roads * 0.60 + (real)atk->Tech.Civic * 2.2);
        real netOverlandStrain = fmax2(0.0, rawStrain - roadRelief);
        target -= netOverlandStrain;

        if (seq(w->ClimatePhase, "Arid Drift") || seq(w->ClimatePhase, "Volcanic Chill")) {
            if (seq(c->SupplyMode, "forage")) {
                target -= 16.0;
            } else {
                target -= 7.0;
            }
        }

        // 3. Sea supply & enemy fleet interdiction
        if (bySea) {
            target += fmin2(8.0, atkG.Harbors * 0.30);
            real mySea = (real)c->FleetCommitted * atkDoc.Naval;
            Int foeHomeFleet = w->FleetAtHome(dfn->ID);
            real foeSea = (real)foeHomeFleet * Doctrines(dfn->DoctrineID).Naval;
            if (foeHomeFleet >= 6 && foeSea > mySea * 1.10) {
                real ratio = foeSea / fmax2(2.0, mySea);
                target -= Clamp((ratio - 1.0) * 18.0, 10.0, 38.0);
            }
        }

        // 3b. Defender fast cavalry harassment of foragers and baggage trains
        if (c->MarchYearsLeft == 0) {
            Int dfnCav = w->HomeCavalry(dfn->ID);
            bool openGround = seq(c->Terrain, "plain") || seq(c->Terrain, "hills") || seq(c->Terrain, "river");
            if (dfnCav > c->CavalryCommitted + 150 && (openGround || seq(c->SupplyMode, "forage"))) {
                real cavHarass = Clamp((real)(dfnCav - c->CavalryCommitted) / 90.0, 3.0, 16.0);
                if (seq(c->SupplyMode, "forage")) {
                    cavHarass *= 1.35;
                }
                target -= cavHarass;
            }
        }

        c->SupplyLevel = RoundTo(Clamp(c->SupplyLevel * 0.30 + target * 0.70, 15.0, 100.0), 1);

        // 4. Starvation desertion
        if (c->SupplyLevel < 36.0) {
            real desRate = (36.0 - c->SupplyLevel) * 0.0018;
            if (atkDoc.MercenaryReliance >= 0.40) {
                desRate *= 1.6;
            }
            Int deserted = imin(c->TroopsCommitted / 3, realToInt(goRound((real)c->TroopsCommitted * desRate)));
            if (deserted >= 50) {
                c->TroopsCommitted = imax(0, c->TroopsCommitted - deserted);
                Int removed = imin(atk->StandingTroops, deserted);
                atk->StandingTroops = imax(0, atk->StandingTroops - removed);
                atk->RemoveTroopsProportionally(removed);
                atk->ReturnSoldiersToCivilians(removed / 2);
                if (seq(atk->ID, w->PlayerID)) {
                    playerNotes->push(sfmt(
                        "SHORTAGE IN CAMP: Want of provisions thinned our host against %s (supply %.0f%%); %s soldiers deserted the standards.",
                        dfn->ShortName, c->SupplyLevel, FormatComma(deserted)));
                } else {
                    worldNews->push(sfmt(
                        "SHORTAGE IN CAMP: Want of provisions thinned %s's host against %s (supply %.0f%%); %s soldiers deserted.",
                        atk->ShortName, dfn->ShortName, c->SupplyLevel, FormatComma(deserted)));
                }
            }
        }
    }
}

// NavalBlockadeInfo summarizes an active naval blockade and what is needed to relieve it.
// (The struct is in types.h. SortieOdds is "too_few", "favorable", "even", "hard" or "desperate".)

// NavalBlockadeSeverity calculates how severely hostile coastal fleets are interdicting nation's
// ports and sea lanes, returning (severity in 0..maxSev, strongest blockaderID).
// Iterates NationOrder for strict determinism.
void NavalBlockadeSeverity(Nation *nation, WorldState *world, real *severity, Str *blockaderID) {
    if (world == 0 || nation == 0 || !nation->IsCoastal || world->EnemiesOf(nation->ID).len() == 0) {
        *severity = 0;
        *blockaderID = "";
        return;
    }
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    real mySea = (real)world->FleetAtHome(nation->ID) * Doctrines(nation->DoctrineID).Naval + g.Harbors * 0.30;

    real bestFoeSea = 0.0;
    Str bestID = "";
    for (int i = 0; i < NATION_COUNT; i++) {
        Str eid = NationOrder[i];
        if (seq(eid, nation->ID) || !world->AtWar(nation->ID, eid)) {
            continue;
        }
        if (logistics_turnActionUsed(world, sfmt("blockade_broken:%s:%s", nation->ID, eid))) {
            continue;
        }
        Nation *enemy = world->Nations.get(eid);
        if (enemy == 0 || !enemy->Alive || !enemy->IsCoastal) {
            continue;
        }
        Int foeFleet = world->FleetAtHome(eid);
        if (foeFleet < 10) {
            continue;
        }
        real foeSea = (real)foeFleet * Doctrines(enemy->DoctrineID).Naval;
        if (foeSea > mySea * 1.25 && foeSea > bestFoeSea) {
            bestFoeSea = foeSea;
            bestID = eid;
        }
    }
    if (seq(bestID, "")) {
        *severity = 0;
        *blockaderID = "";
        return;
    }

    real ratio = bestFoeSea / fmax2(4.0, mySea);
    real maxSev = 0.45;
    if (nation->IsIsland) {
        maxSev = 0.68;
    }
    real sev = RoundTo(Clamp((ratio - 1.25) * 0.26, 0.0, maxSev), 3);
    if (logistics_turnActionUsed(world, sfmt("blockade_harassed:%s:%s", nation->ID, bestID))) {
        sev = RoundTo(sev * 0.5, 3);
    }
    if (sev <= 0) {
        *severity = 0;
        *blockaderID = "";
        return;
    }
    *severity = sev;
    *blockaderID = bestID;
}

// GetNavalBlockadeInfo returns detailed blockade status, the warships needed at home to lift
// it passively, and the marshal's estimate of a harbor sortie's odds.
NavalBlockadeInfo GetNavalBlockadeInfo(Nation *nation, WorldState *world) {
    real sev;
    Str bID;
    NavalBlockadeSeverity(nation, world, &sev, &bID);
    if (sev <= 0 || seq(bID, "") || world == 0 || nation == 0) {
        return NavalBlockadeInfo();
    }
    Nation *foe = world->Nations.get(bID);
    if (foe == 0) {
        return NavalBlockadeInfo();
    }
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    const MilitaryDoctrine &myDoc = Doctrines(nation->DoctrineID);
    const MilitaryDoctrine &foeDoc = Doctrines(foe->DoctrineID);
    Int homeFleet = world->FleetAtHome(nation->ID);
    Int awayFleet = imax(0, nation->Fleet - homeFleet);
    Int foeFleet = world->FleetAtHome(bID);
    real foeSea = (real)foeFleet * foeDoc.Naval;
    real needSea = foeSea / 1.25;
    Int needTotalFleet = realToInt(goCeil(fmax2(0.0, (needSea - g.Harbors * 0.30) / fmax2(0.5, myDoc.Naval))));
    Int shipsNeeded = imax(0, needTotalFleet - homeFleet);

    Str odds = "too_few";
    if (homeFleet >= 4) {
        real homeEdge = 1.25 + fmin2(0.20, g.Harbors * 0.008);
        real myBase = ((real)homeFleet * myDoc.Naval + g.Harbors * 0.40) * (1.0 + ((real)nation->General.Competence - 5.0) * 0.03) * homeEdge;
        // A blockading screen patrolling off enemy ports brings roughly three-quarters of its fleet power to bear at once.
        real foeBase = (real)foeFleet * foeDoc.Naval * 0.75 * (1.0 + ((real)foe->General.Competence - 5.0) * 0.02);
        real ratio = myBase / fmax2(1.0, foeBase);
        if (ratio >= 1.08) {
            odds = "favorable";
        } else if (ratio >= 0.85) {
            odds = "even";
        } else if (ratio >= 0.62) {
            odds = "hard";
        } else {
            odds = "desperate";
        }
    }

    NavalBlockadeInfo info;
    info.Severity = sev;
    info.BlockaderID = bID;
    info.BlockaderName = foe->ShortName;
    info.BlockaderFleet = foeFleet;
    info.HomeFleet = homeFleet;
    info.AwayFleet = awayFleet;
    info.ShipsNeededToLift = shipsNeeded;
    info.SortieOdds = odds;
    return info;
}

// BreakNavalBlockade orders the home fleet to sally from port and contest an active naval blockade.
// Fighting in home coastal waters aided by harbor defenses gives a defending fleet a chance to
// drive off or bloody a larger enemy squadron for the rest of the year.
OkMsg BreakNavalBlockade(Nation *nation, WorldState *world) {
    if (world == 0 || nation == 0) {
        return OkMsg(false, "No active world.");
    }
    if (logistics_turnActionUsed(world, "break_blockade")) {
        return OkMsg(false, "Our home fleet has already sallied out against the blockade this year.");
    }
    NavalBlockadeInfo info = GetNavalBlockadeInfo(nation, world);
    if (info.Severity < 0.15 || seq(info.BlockaderID, "")) {
        return OkMsg(false, "No enemy fleet is currently blockading our ports.");
    }
    if (info.HomeFleet < 4) {
        Str awayNote = "";
        if (info.AwayFleet > 0) {
            awayNote = sfmt(" or recall the %ld %s currently at sea", info.AwayFleet, Pluralize(info.AwayFleet, "warship", "warships"));
        }
        return OkMsg(false, sfmt(
            "At least 4 warships at home are needed to sally out against %s's blockade (only %ld at home; build warships%s first).",
            info.BlockaderName, info.HomeFleet, awayNote));
    }

    Nation *foe = world->Nations.get(info.BlockaderID);
    if (foe == 0 || !foe->Alive) {
        return OkMsg(false, "The blockading realm no longer holds the seas.");
    }
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    const MilitaryDoctrine &myDoc = Doctrines(nation->DoctrineID);
    const MilitaryDoctrine &foeDoc = Doctrines(foe->DoctrineID);

    RNG rngStore(world->RNGSeed + (i64)world->Year * 3571 + (i64)info.HomeFleet * 31 + (i64)info.BlockaderFleet * 17);
    RNG *rng = &rngStore;
    real homeEdge = 1.25 + fmin2(0.20, g.Harbors * 0.008);
    real myRoll = rng->Uniform(0.86, 1.16);
    real myPower = ((real)info.HomeFleet * myDoc.Naval + g.Harbors * 0.40) *
                   (1.0 + ((real)nation->General.Competence - 5.0) * 0.03) * homeEdge * myRoll;
    real foeRoll = rng->Uniform(0.86, 1.16);
    real foePower = (real)info.BlockaderFleet * foeDoc.Naval * 0.75 *
                    (1.0 + ((real)foe->General.Competence - 5.0) * 0.02) * foeRoll;

    world->TurnActionsUsed.push("break_blockade");

    if (myPower >= foePower * 1.05) {
        Int foeLoss = imin(foe->Fleet, imax(2, realToInt(goRound((real)info.BlockaderFleet * Clamp(0.20 + (myPower / fmax2(1.0, foePower) - 1.0) * 0.15, 0.20, 0.38)))));
        Int myLoss = imin(info.HomeFleet, imax(0, realToInt(goRound((real)info.HomeFleet * Clamp(0.06 + (foePower / fmax2(1.0, myPower)) * 0.08, 0.05, 0.18)))));
        foe->Fleet = imax(0, foe->Fleet - foeLoss);
        nation->Fleet = imax(0, nation->Fleet - myLoss);
        nation->Prestige = Clamp(nation->Prestige + 1.5, 0.0, 100.0);
        world->TurnActionsUsed.push(keep(sfmt("blockade_broken:%s:%s", nation->ID, info.BlockaderID)));
        world->Chronicle.push(sfmt(
            "Year %ld: BLOCKADE BROKEN! Warships of %s sallied from port and drove off %s's blockading fleet (lost %ld vs %ld enemy ships sunk).",
            world->Year, nation->ShortName, foe->ShortName, myLoss, foeLoss));
        return OkMsg(true, sfmt(
            "Victory off our coast! Our %ld warships sallied from harbor and shattered %s's blockade (we lost %ld %s; %s lost %ld %s). Our ports and sea lanes are open for the rest of the year.",
            info.HomeFleet, foe->ShortName, myLoss, Pluralize(myLoss, "ship", "ships"), foe->ShortName, foeLoss, Pluralize(foeLoss, "ship", "ships")));
    }

    if (myPower >= foePower * 0.80) {
        Int minF = imin(info.HomeFleet, info.BlockaderFleet);
        Int foeLoss = imin(foe->Fleet, imax(1, realToInt(goRound((real)minF * 0.22))));
        Int myLoss = imin(info.HomeFleet, imax(1, realToInt(goRound((real)minF * 0.18))));
        foe->Fleet = imax(0, foe->Fleet - foeLoss);
        nation->Fleet = imax(0, nation->Fleet - myLoss);

        real remSev;
        Str remID;
        NavalBlockadeSeverity(nation, world, &remSev, &remID);
        if (remSev < 0.15 || !seq(remID, info.BlockaderID)) {
            world->TurnActionsUsed.push(keep(sfmt("blockade_broken:%s:%s", nation->ID, info.BlockaderID)));
            world->Chronicle.push(sfmt(
                "Year %ld: BLOCKADE BROKEN! After a fierce coastal clash, %s's ships forced %s's blockading squadron to withdraw (lost %ld vs %ld enemy ships).",
                world->Year, nation->ShortName, foe->ShortName, myLoss, foeLoss));
            return OkMsg(true, sfmt(
                "Hard-fought breakthrough! Our %ld warships bloodied %s's squadron (we lost %ld %s; %s lost %ld %s), forcing their blockade to lift.",
                info.HomeFleet, foe->ShortName, myLoss, Pluralize(myLoss, "ship", "ships"), foe->ShortName, foeLoss, Pluralize(foeLoss, "ship", "ships")));
        }
        world->TurnActionsUsed.push(keep(sfmt("blockade_harassed:%s:%s", nation->ID, info.BlockaderID)));
        world->Chronicle.push(sfmt(
            "Year %ld: Our fleet sallied against %s's blockade in a fierce coastal clash, loosening their grip on our ports (lost %ld vs %ld enemy ships).",
            world->Year, foe->ShortName, myLoss, foeLoss));
        return OkMsg(true, sfmt(
            "Fierce coastal clash! Our %ld warships traded heavy blows with %s (we lost %ld %s; %s lost %ld %s), loosening their blockade for the rest of the year.",
            info.HomeFleet, foe->ShortName, myLoss, Pluralize(myLoss, "ship", "ships"), foe->ShortName, foeLoss, Pluralize(foeLoss, "ship", "ships")));
    }

    Int myLoss = imin(info.HomeFleet, imax(1, realToInt(goRound((real)info.HomeFleet * Clamp(0.22 + (foePower / fmax2(1.0, myPower) - 1.0) * 0.10, 0.22, 0.40)))));
    Int foeLoss = imin(foe->Fleet, imax(0, realToInt(goRound((real)info.HomeFleet * 0.10))));
    nation->Fleet = imax(0, nation->Fleet - myLoss);
    foe->Fleet = imax(0, foe->Fleet - foeLoss);
    world->Chronicle.push(sfmt(
        "Year %ld: Our sortie against %s's blockade was driven back to harbor (lost %ld vs %ld enemy ships).",
        world->Year, foe->ShortName, myLoss, foeLoss));
    return OkMsg(false, sfmt(
        "Sally repulsed! %s's stronger fleet drove our %ld warships back into harbor (we lost %ld %s; %s lost %ld %s). Build more warships or seek peace to lift the blockade.",
        foe->ShortName, info.HomeFleet, myLoss, Pluralize(myLoss, "ship", "ships"), foe->ShortName, foeLoss, Pluralize(foeLoss, "ship", "ships")));
}
