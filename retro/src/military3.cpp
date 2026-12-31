// military3.cpp - translation of internal/game/military.go, third part: from
// liberateVictorsCaptives (Go line 2213) to the end of the file.
#include "api.h"

Str liberateVictorsCaptives(WorldState *world, Nation *victor, Nation *defeated) {
    Int freedMil, toArm, toCiv;
    world->ReleaseMilitaryPrisonersDetailed(defeated->ID, victor->ID, -1, &freedMil, &toArm, &toCiv);
    real freedCiv = world->ReleaseCivilianCaptives(defeated->ID, victor->ID, -1);
    Int freedPriests = world->ReleaseCapturedPriests(defeated->ID, victor->ID, -1);
    StrList parts;
    if (freedMil > 0) {
        if (toCiv > 0) {
            parts.push(sfmt("%s captured soldiers (%s to ranks, %s demobilized as civilians)",
                FormatComma(freedMil), FormatComma(toArm), FormatComma(toCiv)));
        } else {
            parts.push(sfmt("%s captured soldiers", FormatComma(freedMil)));
        }
    }
    if (freedCiv > 0.0) {
        parts.push(sfmt("%.1fk raided civilians", freedCiv));
    }
    if (freedPriests > 0) {
        parts.push(sfmt("%ld captured %s", freedPriests, Pluralize(freedPriests, "priest", "priests")));
    }
    if (parts.len() == 0) {
        return "";
    }
    Str msg = sfmt("CAPTIVES LIBERATED! %s returned home from %s to %s!",
        sjoin(parts, " and "), defeated->ShortName, victor->ShortName);
    world->Chronicle.push(sfmt("Year %ld: %s", world->Year, msg));
    return msg;
}

void endCampaignAndReturnRuler(WorldState *world, Campaign *camp, StrList *notes) {
    Nation *atk = world->Nations.get(camp->AttackerID);
    // Go: world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool { return c == camp })
    {
        int kept = 0;
        for (int i = 0; i < world->Campaigns.len(); i++) {
            Campaign *c = world->Campaigns[i];
            if (c == camp) continue;
            world->Campaigns[kept++] = c;
        }
        world->Campaigns.n = kept;
    }
    if (atk != 0 && seq(atk->RulerLocation, camp->ID)) {
        if (camp->DistanceYears <= 1) {
            atk->RulerLocation = "capital";
            notes->push(sfmt("The ruler of %s marched back to %s with the returning host.", atk->ShortName, atk->Capital));
        } else {
            atk->RulerLocation = "returning";
            notes->push(sfmt(
                "The distant campaign ended, but the long journey home means %s's ruler will not reach %s before next spring's council!",
                atk->ShortName, atk->Capital));
        }
    }
}

// ApplyBattleAndCampaignOutcome applies casualties, prisoners/slaves, plunder, conquest, tribute, and campaign progress.
StrList ApplyBattleAndCampaignOutcome(WorldState *world, Campaign *campaign, BattleResult result, RNG *rng) {
    StrList notes;
    Nation *atk = world->Nations.get(campaign->AttackerID);
    Nation *dfn = world->Nations.get(campaign->DefenderID);

    if (result.AttackerCaptured > 0) {
        bool enslaved = world->CaptureMilitary(dfn->ID, atk->ID, result.AttackerCaptured);
        if (seq(dfn->ID, world->PlayerID)) {
            if (enslaved) {
                notes.push(sfmt("Enslaved %s captured %s soldiers (added %.2fk foreign slaves; Slave Unrest %.0f).",
                    FormatComma(result.AttackerCaptured), atk->ShortName, (real)result.AttackerCaptured / 1000.0, dfn->SlaveUnrest));
            } else {
                notes.push(sfmt("Held %s captured %s soldiers in prisoner camps (annual guard & ration upkeep applies).",
                    FormatComma(result.AttackerCaptured), atk->ShortName));
            }
        }
    }
    Int defMilCap = imin(result.DefenderCaptured, result.DefenderMilitiaCaptured);
    Int defRegCap = imax(0, result.DefenderCaptured - defMilCap);
    if (defRegCap > 0) {
        bool enslaved = world->CaptureMilitary(atk->ID, dfn->ID, defRegCap);
        if (seq(atk->ID, world->PlayerID)) {
            if (enslaved) {
                notes.push(sfmt("Enslaved %s captured %s soldiers (added %.2fk foreign slaves; Slave Unrest %.0f).",
                    FormatComma(defRegCap), dfn->ShortName, (real)defRegCap / 1000.0, atk->SlaveUnrest));
            } else {
                notes.push(sfmt("Held %s captured %s soldiers in prisoner camps (annual guard & ration upkeep applies).",
                    FormatComma(defRegCap), dfn->ShortName));
            }
        }
    }
    if (defMilCap > 0) {
        bool enslaved = world->CaptureCivilians(atk->ID, dfn->ID, (real)defMilCap / 1000.0);
        if (seq(atk->ID, world->PlayerID)) {
            if (enslaved) {
                notes.push(sfmt("Enslaved %s captured %s militiamen as civilian captives (added %.2fk foreign slaves; Slave Unrest %.0f).",
                    FormatComma(defMilCap), dfn->ShortName, (real)defMilCap / 1000.0, atk->SlaveUnrest));
            } else {
                notes.push(sfmt("Held %s captured %s militiamen as civilian prisoners (annual upkeep applies).",
                    FormatComma(defMilCap), dfn->ShortName));
            }
        }
    }

    real atkPermFrac = 0.72;
    if (result.OverwhelmingVictory && seq(result.WinnerSide, "defender")) {
        atkPermFrac = 0.92;
    }
    real defPermFrac = 0.72;
    if (result.OverwhelmingVictory && seq(result.WinnerSide, "attacker")) {
        defPermFrac = 0.92;
    }
    Int atkNonCap = imax(0, result.AttackerLosses - result.AttackerCaptured);
    Int atkPermLoss = realToInt((real)atkNonCap * atkPermFrac);
    Int atkRecovered = atkNonCap - atkPermLoss;

    Int defRegLoss = imax(0, result.DefenderLosses - result.DefenderMilitiaLosses);
    Int defRegNonCap = imax(0, defRegLoss - defRegCap);
    Int defRegPermLoss = realToInt((real)defRegNonCap * defPermFrac);
    Int defRegRecovered = defRegNonCap - defRegPermLoss;

    Int defMilNonCap = imax(0, result.DefenderMilitiaLosses - defMilCap);
    Int defMilPermLoss = realToInt((real)defMilNonCap * defPermFrac);
    Int defMilRecovered = defMilNonCap - defMilPermLoss;
    Int defRecovered = defRegRecovered + defMilRecovered;

    Int atkTotalRemoved = imin(atk->StandingTroops, atkPermLoss + result.AttackerCaptured);
    Int defRegTotalRemoved = imin(dfn->StandingTroops, defRegPermLoss + defRegCap);
    Int defMilTotalRemoved = imin(dfn->MilitiaTroops, defMilPermLoss + defMilCap);

    atk->StandingTroops = imax(0, atk->StandingTroops - atkTotalRemoved);
    dfn->StandingTroops = imax(0, dfn->StandingTroops - defRegTotalRemoved);
    dfn->MilitiaTroops = imax(0, dfn->MilitiaTroops - defMilTotalRemoved);
    atk->RemoveTroopsProportionally(atkTotalRemoved);
    dfn->RemoveTroopsProportionally(defRegTotalRemoved);
    atk->BattleDeathsThisYearK = RoundTo(atk->BattleDeathsThisYearK + (real)atkPermLoss / 1000.0, 3);
    dfn->BattleDeathsThisYearK = RoundTo(dfn->BattleDeathsThisYearK + (real)(defRegPermLoss + defMilPermLoss) / 1000.0, 3);
    atk->LastDeathsK = RoundTo(atk->LastDeathsK + (real)atkPermLoss / 1000.0, 2);
    dfn->LastDeathsK = RoundTo(dfn->LastDeathsK + (real)(defRegPermLoss + defMilPermLoss) / 1000.0, 2);

    if (result.DefenderMilitiaInitial > 0 && (seq(dfn->ID, world->PlayerID) || seq(atk->ID, world->PlayerID))) {
        notes.push(sfmt(
            "Home militia toll (%s): %s engaged, %s killed, %s captured, %s still under arms until year's end.",
            dfn->ShortName, FormatComma(result.DefenderMilitiaInitial), FormatComma(defMilPermLoss), FormatComma(defMilCap), FormatComma(dfn->MilitiaTroops)));
    }

    if (seq(atk->ID, world->PlayerID) && atkRecovered >= 100) {
        notes.push(sfmt("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(atkRecovered), atk->ShortName));
    }
    if (seq(dfn->ID, world->PlayerID) && defRecovered >= 100) {
        notes.push(sfmt("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(defRecovered), dfn->ShortName));
    }
    atk->Fleet = imax(0, atk->Fleet - result.AttackerFleetLosses);
    dfn->Fleet = imax(0, dfn->Fleet - result.DefenderFleetLosses);
    atk->FastCavalry = imax(0, atk->FastCavalry - result.AttackerCavalryLosses);
    dfn->FastCavalry = imax(0, dfn->FastCavalry - result.DefenderCavalryLosses);
    atk->Chariots = imax(0, atk->Chariots - result.AttackerChariotLosses);
    dfn->Chariots = imax(0, dfn->Chariots - result.DefenderChariotLosses);

    campaign->TroopsCommitted = imin(atk->StandingTroops, imax(0, campaign->TroopsCommitted - result.AttackerLosses));
    campaign->CavalryCommitted = imin(atk->FastCavalry, imax(0, campaign->CavalryCommitted - result.AttackerCavalryLosses));
    campaign->ChariotsCommitted = imin(atk->Chariots, imax(0, campaign->ChariotsCommitted - result.AttackerChariotLosses));
    campaign->FleetCommitted = imin(atk->Fleet, imax(0, campaign->FleetCommitted - result.AttackerFleetLosses));
    campaign->TurnsActive++;
    campaign->SurpriseAttack = false;

    if (campaignBySea(campaign, atk, dfn) &&
        result.AttackerFleetLosses > result.DefenderFleetLosses &&
        campaign->FleetCommitted < ShipsNeeded(campaign->TroopsCommitted)) {
        if (campaign->SupplyLevel <= 0) {
            campaign->SupplyLevel = 100.0;
        }
        campaign->SupplyLevel = RoundTo(fmax2(15.0, campaign->SupplyLevel - 22.0), 1);
        if (seq(atk->ID, world->PlayerID)) {
            notes.push(sfmt(
                "Loss of warships disrupted our sea supply lines against %s (supply dropped to %.0f%%).",
                dfn->ShortName, campaign->SupplyLevel));
        }
    }

    world->AdjustRelation(atk->ID, dfn->ID, -6);

    bool atkRulerPresent = campaign->RulerPresent && seq(atk->RulerLocation, campaign->ID);
    bool defRulerPresent = seq(campaign->Objective, "besiege_capital") && seq(dfn->RulerLocation, "capital");
    if (seq(result.WinnerSide, "attacker")) {
        atk->General.BattlesWon++;
        dfn->General.BattlesLost++;
        notes.append(applyPostBattleGeneralPolitics(atk, dfn, atkRulerPresent, defRulerPresent, campaign->GeneralName, dfn->General.Name, result.OverwhelmingVictory, rng));
        atk->Prestige = Clamp(atk->Prestige + 4.5, 0.0, 100.0);
        dfn->Prestige = Clamp(dfn->Prestige - 4.0, 0.0, 100.0);
        dfn->Stability = Clamp(dfn->Stability - 4.5, 0.0, 100.0);
        real progressGain = 48.0;
        if (seq(campaign->Objective, "raid") || seq(campaign->Objective, "naval_raid")) {
            progressGain = 55.0;
        }
        if (seq(campaign->SupplyMode, "forage") && !seq(campaign->Objective, "raid") && !seq(campaign->Objective, "naval_raid")) {
            progressGain = fmax2(25.0, progressGain - 7.0);
        }
        if (seq(campaign->Objective, "besiege_capital") && dfn->GrainStores < 18.0 && !defenderHasSeaLifeline(world, campaign, atk, dfn)) {
            progressGain += 12.0;
            notes.push(sfmt("Hunger within the walls of %s hastened the siege!", dfn->Capital));
        }
        if (result.OverwhelmingVictory) {
            if (dfn->StandingTroops + dfn->MilitiaTroops < 900) {
                if (seq(campaign->Objective, "conquer_border")) {
                    progressGain += 30.0;
                } else if (seq(campaign->Objective, "besiege_capital")) {
                    if (dfn->Fortifications < 55.0 || campaign->TurnsActive >= 2) {
                        progressGain += 40.0;
                    } else {
                        progressGain += 28.0;
                    }
                }
                notes.push(sfmt(
                    "DECISIVE COLLAPSE: With %s's remaining defenders shattered or in flight, %s's host swept forward rapidly!",
                    dfn->ShortName, atk->ShortName));
            } else {
                progressGain += 16.0;
            }
        }
        campaign->Progress += progressGain;
    } else if (seq(result.WinnerSide, "defender")) {
        dfn->General.BattlesWon++;
        atk->General.BattlesLost++;
        notes.append(applyPostBattleGeneralPolitics(dfn, atk, defRulerPresent, atkRulerPresent, dfn->General.Name, campaign->GeneralName, result.OverwhelmingVictory, rng));
        dfn->Prestige = Clamp(dfn->Prestige + 4.5, 0.0, 100.0);
        atk->Prestige = Clamp(atk->Prestige - 4.0, 0.0, 100.0);
        atk->Stability = Clamp(atk->Stability - 4.5, 0.0, 100.0);
        campaign->Progress -= 35.0;
    } else {
        campaign->Progress += 15.0;
    }

    bool campaignEnded = false;
    if (seq(result.WinnerSide, "defender") || campaign->TroopsCommitted < 900) {
        notes.push(sfmt("%s's host marching against %s was repulsed and withdrew!", atk->ShortName, dfn->ShortName));
        campaignEnded = true;
    } else if ((seq(campaign->Objective, "raid") || seq(campaign->Objective, "naval_raid")) && seq(result.WinnerSide, "attacker")) {
        real plunderCoin = fmin2(dfn->Treasury * 0.25, rng->Uniform(35.0, 85.0));
        real plunderGrain = fmin2(dfn->GrainStores * 0.22, rng->Uniform(18.0, 42.0));
        real captives = RoundTo(fmin2(rng->Uniform(1.8, 4.5), fmax2(0.0, dfn->Smallholders - 50.0)), 3);
        dfn->Treasury = fmax2(0.0, dfn->Treasury - plunderCoin);
        atk->Treasury += plunderCoin;
        dfn->GrainStores = fmax2(0.0, dfn->GrainStores - plunderGrain);
        atk->GrainStores += plunderGrain;
        dfn->Smallholders -= captives;
        bool enslaved = world->CaptureCivilians(atk->ID, dfn->ID, captives);
        real raidCapLoss = fmin2(2.5, fmax2(0.0, dfn->Greer.Capital - 12.0));
        dfn->Greer.Capital -= raidCapLoss;
        dfn->Greer.SyncWorks(dfn->ID);
        dfn->Greer.Waste += raidCapLoss;
        Str capDisp = "held as prisoners";
        if (enslaved) {
            capDisp = "enslaved";
        }
        notes.push(sfmt(
            "RAID SUCCEEDED! %s carried off %.0f %s, %.0fk grain, and %.1fk captives (%s) from %s.",
            atk->ShortName, plunderCoin, dfn->CurrencyName, plunderGrain, captives, capDisp, dfn->ShortName));

        // Possible temple raid: plunder temple treasuries & capture high-value priests for ransom
        real templeChance = 0.25 + (dfn->Religion.TempleNetwork / 100.0) * 0.30;
        if (seq(atk->Religion.StateReligionID, dfn->Religion.StateReligionID)) {
            templeChance *= 0.35;
        } else if (ReligionsShareParent(atk->Religion.StateReligionID, dfn->Religion.StateReligionID)) {
            templeChance *= 0.65;
        } else if (Religions(atk->Religion.StateReligionID).Intolerant) {
            templeChance *= 1.25;
        }
        if ((dfn->Religion.TempleWealth >= 8.0 || dfn->Religion.TempleNetwork >= 15.0) && rng->Float64() < Clamp(templeChance, 0.10, 0.72)) {
            real templeLoot = RoundTo(fmin2(120.0, dfn->Religion.TempleWealth * rng->Uniform(0.22, 0.42)), 1);
            dfn->Religion.TempleWealth = fmax2(0.0, dfn->Religion.TempleWealth - templeLoot);
            atk->Treasury += templeLoot;
            dfn->Religion.TempleNetwork = Clamp(dfn->Religion.TempleNetwork - rng->Uniform(2.0, 4.5), 5.0, 100.0);

            // Same-faith sacrilege angers the raider's own priesthood; rival-faith spoils please zealous priests
            Str sacrilegeNote = "";
            if (seq(atk->Religion.StateReligionID, dfn->Religion.StateReligionID)) {
                atk->Religion.PriesthoodSatisfaction = Clamp(atk->Religion.PriesthoodSatisfaction - 6.0, 0.0, 100.0);
                sacrilegeNote = sfmt(" (Sacrilege angered %s's own priests: -6 Satisfaction)", atk->ShortName);
            } else if (Religions(atk->Religion.StateReligionID).UrgesConquest) {
                real share = RoundTo(templeLoot * 0.25, 1);
                atk->Religion.TempleWealth += share;
                atk->Religion.PriesthoodSatisfaction = Clamp(atk->Religion.PriesthoodSatisfaction + 4.0, 0.0, 100.0);
            }

            Int priestsCaptured = 0;
            if (rng->Float64() < 0.68) {
                Int maxPriests = imax(5, realToInt(dfn->Religion.TempleNetwork / 7.5));
                priestsCaptured = rng->Range(3, imin(14, maxPriests));
                world->CapturePriests(atk->ID, dfn->ID, priestsCaptured);
            }
            real satDrop = RoundTo(5.0 + (real)priestsCaptured * 0.85, 1);
            dfn->Religion.PriesthoodSatisfaction = Clamp(dfn->Religion.PriesthoodSatisfaction - satDrop, 0.0, 100.0);
            dfn->Stability = Clamp(dfn->Stability - 2.5, 0.0, 100.0);
            world->AdjustRelation(atk->ID, dfn->ID, -8);

            Str templeMsg = "";
            Str lootDesc = sfmt("%.0f %s", templeLoot, dfn->CurrencyName);
            if (templeLoot < 1.0) {
                lootDesc = "sacred relics";
            }
            if (priestsCaptured > 0) {
                templeMsg = sfmt(
                    "TEMPLE RAIDED! %s looted %s from sanctuaries of %s in %s and captured %ld %s for high ransom (%s outraged: -%.0f Satisfaction)!%s",
                    atk->ShortName, lootDesc, Religions(dfn->Religion.StateReligionID).ShortName, dfn->ShortName,
                    priestsCaptured, Pluralize(priestsCaptured, "priest", "priests"), thePriesthood(dfn->Religion.PriesthoodName), satDrop, sacrilegeNote);
            } else {
                templeMsg = sfmt(
                    "TEMPLE RAIDED! %s plundered %s from shrines of %s in %s (%s outraged: -%.0f Satisfaction)!%s",
                    atk->ShortName, lootDesc, Religions(dfn->Religion.StateReligionID).ShortName, dfn->ShortName,
                    thePriesthood(dfn->Religion.PriesthoodName), satDrop, sacrilegeNote);
            }
            notes.push(templeMsg);
            if (seq(atk->ID, world->PlayerID) || seq(dfn->ID, world->PlayerID)) {
                world->Chronicle.push(sfmt("Year %ld: %s", world->Year, templeMsg));
            }
        }
        campaignEnded = true;
    } else if (seq(campaign->Objective, "conquer_border") && campaign->Progress >= 75.0) {
        if (dfn->Provinces > 1) {
            // The map first: it is settled against the counts, which must still agree with it.
            ProvinceSpec conqueredProv;
            bool gotSpec = false;
            world->conquerProvinceSpec(campaign, &conqueredProv, &gotSpec);
            real provShare = 1.0 / (real)imax(2, dfn->Provinces);
            dfn->Provinces--;
            atk->Provinces++;

            // Population shifts proportionally to the conquered province's share of the realm.
            // Outer provinces carry most rural labor (freeholders + domestic estate slaves/helots)
            // while the capital retains a larger share of urban folk.
            real ruralShare = Clamp(provShare * 0.85, 0.12, 0.48);
            if (seq(conqueredProv.Kind, "breadbasket")) {
                ruralShare = fmin2(0.55, ruralShare * 1.15);
            }
            real urbanShare = provShare * 0.55;
            if (seq(conqueredProv.Kind, "port")) {
                urbanShare = fmin2(0.55, provShare * 0.75);
            }

            // Freeholders & realistic war captives (~4%, capped at 12k; most peasants stay on their farms)
            real shiftedFarmers = RoundTo(fmin2(dfn->Smallholders * ruralShare, fmax2(0.0, dfn->Smallholders - 60.0)), 3);
            dfn->Smallholders -= shiftedFarmers;
            real capturedK = RoundTo(fmin2(12.0, shiftedFarmers * 0.04), 3);
            real annexedK = RoundTo(shiftedFarmers - capturedK, 3);
            atk->Smallholders += annexedK;

            // Domestic slaves / estate laborers transfer with the annexed countryside (foreign captive cohorts remain tracked)
            real foreignSlaves, foreignSlaves2, foreignSlaves3; // Go: foreignSlaves, _, _
            dfn->ForeignSlaveCounts(&foreignSlaves, &foreignSlaves2, &foreignSlaves3);
            real domesticSlaves = fmax2(0.0, dfn->Slaves - foreignSlaves);
            real shiftedSlaves = RoundTo(domesticSlaves * ruralShare, 3);
            dfn->Slaves = fmax2(0.0, dfn->Slaves - shiftedSlaves);
            atk->Slaves += shiftedSlaves;

            // Townsfolk & provincial public works transfer (conquest brings real maintenance burden!)
            real shiftedUrban = RoundTo(fmin2(dfn->UrbanFree * urbanShare, fmax2(0.0, dfn->UrbanFree - 30.0)), 3);
            dfn->UrbanFree -= shiftedUrban;
            atk->UrbanFree += shiftedUrban;
            atk->Religion.BlendForeignPopulation(dfn->Religion.StateReligionID, annexedK + shiftedUrban + shiftedSlaves, atk->TotalPopulation());

            real worksPool = fmax2(0.0, dfn->Greer.Capital - 12.0);
            real lostWorks = RoundTo(worksPool * provShare * 0.65, 2);
            dfn->Greer.Capital = Clamp(dfn->Greer.Capital - lostWorks, 12.0, 160.0);
            dfn->Greer.SyncWorks(dfn->ID);
            atk->Greer.Waste = RoundTo(atk->Greer.Waste + RoundTo(lostWorks * 0.25, 2), 2);
            real beforeAtkCap = atk->Greer.Capital;
            real gainedWorks = RoundTo(lostWorks * 0.75, 2);
            atk->Greer.Capital = Clamp(atk->Greer.Capital + gainedWorks, 12.0, 160.0);
            atk->Greer.SyncWorks(atk->ID);
            atk->Greer.Peak = fmax2(atk->Greer.Peak, atk->Greer.Capital);
            real actualGainedWorks = RoundTo(atk->Greer.Capital - beforeAtkCap, 1);

            bool enslavedProv = world->CaptureCivilians(atk->ID, dfn->ID, capturedK);
            Str provCapDisp = "held as prisoners";
            if (enslavedProv) {
                provCapDisp = "enslaved";
            }
            atk->AssimilationUnrest = Clamp(atk->AssimilationUnrest + 2.5, 0.0, 25.0);
            atk->Prestige = Clamp(atk->Prestige + 8.0, 0.0, 100.0);
            dfn->Stability = Clamp(dfn->Stability - 8.0, 0.0, 100.0);

            // Provincial specialty resource & asset transfer
            StrList bountyNotes;
            if (annexedK >= 1.0) {
                bountyNotes.push(sfmt("+%s farmers", FormatPopK(annexedK)));
            }
            if (shiftedUrban >= 1.0) {
                bountyNotes.push(sfmt("+%s townsfolk", FormatPopK(shiftedUrban)));
            }
            if (shiftedSlaves >= 1.0) {
                bountyNotes.push(sfmt("+%s bondmen", FormatPopK(shiftedSlaves)));
            }
            if (actualGainedWorks >= 0.5) {
                bountyNotes.push(sfmt("+%.1f provincial works", actualGainedWorks));
            }
            if (seq(conqueredProv.Kind, "mining")) {
                real oreShift = RoundTo(fmin2(16.0, dfn->Greer.MineReserves * 0.24), 1);
                dfn->Greer.MineReserves = Clamp(dfn->Greer.MineReserves - oreShift, 0.0, 120.0);
                atk->Greer.MineReserves = Clamp(atk->Greer.MineReserves + oreShift, 0.0, 120.0);
                if (oreShift > 0) {
                    bountyNotes.push(sfmt("+%.1f ore seams", oreShift));
                }
            } else if (seq(conqueredProv.Kind, "timber")) {
                real timShift = RoundTo(fmin2(18.0, fmax2(0.0, dfn->Greer.Forests - 15.0) * 0.25), 1);
                dfn->Greer.Forests = Clamp(dfn->Greer.Forests - timShift, 12.0, 120.0);
                atk->Greer.Forests = Clamp(atk->Greer.Forests + timShift, 12.0, 120.0);
                if (timShift > 0) {
                    bountyNotes.push(sfmt("+%.1f timberlands", timShift));
                }
            } else if (seq(conqueredProv.Kind, "breadbasket")) {
                dfn->Greer.SoilFertility = Clamp(dfn->Greer.SoilFertility - 3.5, 15.0, 120.0);
                atk->Greer.SoilFertility = Clamp(atk->Greer.SoilFertility + 6.5, 15.0, 120.0);
                atk->Greer.VirginLand = Clamp(atk->Greer.VirginLand + 10.0, 0.0, 100.0);
                bountyNotes.push("fertile river-valley fields");
            } else if (seq(conqueredProv.Kind, "steppe")) {
                atk->Greer.VirginLand = Clamp(atk->Greer.VirginLand + 8.0, 0.0, 100.0);
                atk->Greer.SoilFertility = Clamp(atk->Greer.SoilFertility + 3.0, 15.0, 120.0);
                bountyNotes.push("open horse pastures");
            } else if (seq(conqueredProv.Kind, "port")) {
                atk->Greer.AdjustWork("harbors", 1.5);
                Int capShips = 0;
                if (atk->IsCoastal && dfn->Fleet >= 4) {
                    capShips = imin(4, dfn->Fleet / 5);
                    dfn->Fleet -= capShips;
                    atk->Fleet += capShips;
                    world->ReconcileCampaignForces();
                }
                if (capShips > 0) {
                    bountyNotes.push(sfmt("harbor works and %ld captured %s", capShips, Pluralize(capShips, "warship", "warships")));
                } else {
                    bountyNotes.push("harbor works");
                }
            } else if (seq(conqueredProv.Kind, "fortress")) {
                dfn->Fortifications = Clamp(dfn->Fortifications - 6.0, 10.0, 100.0);
                atk->Fortifications = Clamp(atk->Fortifications + 5.0, 10.0, 100.0);
                bountyNotes.push("mountain strongholds");
            } else {
                atk->Greer.VirginLand = Clamp(atk->Greer.VirginLand + 10.0, 0.0, 100.0);
                atk->Greer.SoilFertility = Clamp(atk->Greer.SoilFertility + 4.0, 15.0, 120.0);
            }

            Str provLabel = "a border province";
            if (gotSpec && !seq(conqueredProv.Name, "")) {
                provLabel = sfmt("%s (%s)", conqueredProv.Name, ProvinceKindLabel(conqueredProv.Kind));
            }
            Str bountySuffix = "";
            if (bountyNotes.len() > 0) {
                bountySuffix = sfmt(" Annexed %s.", sjoin(bountyNotes, ", "));
            }
            notes.push(sfmt(
                "PROVINCE CONQUERED! %s annexed %s from %s (now %ld vs %ld provinces) and took %.1fk war captives (%s)!%s",
                atk->ShortName, provLabel, dfn->ShortName, atk->Provinces, dfn->Provinces, capturedK, provCapDisp, bountySuffix));
            Str urgeMsg = CheckConquestUrgeFulfilled(world, atk, dfn);
            if (!seq(urgeMsg, "")) {
                notes.push(urgeMsg);
            }
        } else {
            // The defender has nothing left but its capital province: taking that ends the realm.
            notes.append(ConquerRealm(world, atk, dfn));
        }
        campaignEnded = true;
    } else if (seq(campaign->Objective, "besiege_capital") && campaign->Progress >= 85.0 && dfn->Provinces <= 1) {
        // A capital with no provinces behind it cannot buy the besiegers off with tribute.
        notes.append(ConquerRealm(world, atk, dfn));
        campaignEnded = true;
    } else if (seq(campaign->Objective, "besiege_capital") && campaign->Progress >= 85.0) {
        real plunder = fmin2(dfn->Treasury * 0.40, 150.0);
        dfn->Treasury = fmax2(0.0, dfn->Treasury - plunder);
        atk->Treasury += plunder;
        real tributeAmt = RoundTo(fmax2(28.0, 20.0 + (real)dfn->Provinces * 7.0), 1);
        Tribute tribute; // Go: Tribute{Overlord: atk.ID, Amount: tributeAmt}
        tribute.Overlord = atk->ID;
        tribute.Amount = tributeAmt;
        world->Tributes.set(dfn->ID, tribute);
        real siegeCapLoss = fmin2(6.0, fmax2(0.0, dfn->Greer.Capital - 12.0));
        dfn->Greer.Capital -= siegeCapLoss;
        dfn->Greer.SyncWorks(dfn->ID);
        dfn->Greer.Waste += siegeCapLoss;
        dfn->Fortifications = fmax2(15.0, dfn->Fortifications - 15.0);
        atk->Prestige = Clamp(atk->Prestige + 12.0, 0.0, 100.0);
        notes.push(sfmt(
            "%s HUMBLED! %s took %.0f in spoils and imposed %.0f/yr tribute on %s!",
            supper(dfn->Capital), atk->ShortName, plunder, tributeAmt, dfn->ShortName));
        Str libMsg = liberateVictorsCaptives(world, atk, dfn);
        if (!seq(libMsg, "")) {
            notes.push(libMsg);
        }
        world->RemoveWar(atk->ID, dfn->ID);
        world->SetTruce(atk->ID, dfn->ID, 4);
        world->endCampaignsBetween(atk->ID, dfn->ID, campaign);
        campaignEnded = true;
    } else {
        notes.push(sfmt(
            "The campaign in %s continues into the next season (progress %.0f%%, %s troops holding the field).",
            dfn->ShortName, campaign->Progress, FormatComma(campaign->TroopsCommitted)));
    }

    if (campaignEnded) {
        endCampaignAndReturnRuler(world, campaign, &notes);
    } else if (campaign->RulerPresent && seq(atk->RulerLocation, campaign->ID)) {
        notes.push(sfmt("With the campaign ongoing in %s, %s's ruler winters in the field camp!", dfn->ShortName, atk->ShortName));
    }

    world->ReconcileCampaignForces();
    return notes;
}

// ConquerRealm ends dfn as a realm when its last province is taken: its remaining land, most of
// its people and its treasury pass to atk. If dfn is the player, the game is over.
StrList ConquerRealm(WorldState *world, Nation *atk, Nation *dfn) {
    real spoils = RoundTo(dfn->Treasury * 0.6, 1);
    atk->Treasury += spoils;
    dfn->Treasury = 0;
    atk->GrainStores = fmin2(atk->GranaryCapacity(), atk->GrainStores + dfn->GrainStores * 0.5);
    dfn->GrainStores = 0;

    real farmers = RoundTo(dfn->Smallholders * 0.6, 3);
    real townsfolk = RoundTo(dfn->UrbanFree * 0.5, 3);
    // Captives from other lands go home when the realm falls (see DissolveNation); the conqueror
    // takes its share of the rest.
    real foreign, foreign2, foreign3; // Go: foreign, _, _
    dfn->ForeignSlaveCounts(&foreign, &foreign2, &foreign3);
    real slaves = RoundTo(fmax2(0.0, dfn->Slaves - foreign) * 0.5, 3);
    atk->Smallholders += farmers;
    atk->UrbanFree += townsfolk;
    atk->Slaves += slaves;
    atk->Religion.BlendForeignPopulation(dfn->Religion.StateReligionID, farmers + townsfolk + slaves, atk->TotalPopulation());

    // Annex surviving public works of the fallen capital (with war ruin)
    real worksPool = fmax2(0.0, dfn->Greer.Capital - 12.0);
    if (worksPool > 0) {
        real gainedWorks = RoundTo(worksPool * 0.50, 2);
        atk->Greer.Capital = Clamp(atk->Greer.Capital + gainedWorks, 12.0, 160.0);
        atk->Greer.SyncWorks(atk->ID);
        atk->Greer.Peak = fmax2(atk->Greer.Peak, atk->Greer.Capital);
        atk->Greer.Waste = RoundTo(atk->Greer.Waste + RoundTo(worksPool * 0.25, 2), 2);
    }

    world->NormalizeProvinces();
    const ProvinceSpec *provinces = KalyriaProvinces();
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &p = provinces[i];
        // PORT-NOTE: the presence test stands in for Go's "" for a missing key: get() on a map
        // of strings gives a null pointer for an absent key, which seq must not be handed.
        if (world->ProvinceOwners.has(p.ID) && seq(world->ProvinceOwners.get(p.ID), dfn->ID)) {
            world->ProvinceOwners.set(p.ID, atk->ID);
        }
    }
#if defined(KALYRIA_COMPACT)
    world->InvalidateProvCache();
#endif
    atk->Provinces += imax(1, dfn->Provinces);
    dfn->Provinces = 0;
    dfn->ConqueredBy = atk->ID;

    atk->AssimilationUnrest = Clamp(atk->AssimilationUnrest + 5.0, 0.0, 25.0);
    atk->Prestige = Clamp(atk->Prestige + 15.0, 0.0, 100.0);

    Str msg = sfmt(
        "REALM CONQUERED! %s has fallen: %s took %s, its last stronghold, and annexed what remained of its lands and people.",
        dfn->Name, atk->ShortName, dfn->Capital);
    StrList notes = strList(msg, (Str)0);
    Str urgeMsg = CheckConquestUrgeFulfilled(world, atk, dfn);
    if (!seq(urgeMsg, "")) {
        notes.push(urgeMsg);
    }
    world->DissolveNation(dfn->ID);
    world->Chronicle.push(sfmt("Year %ld: %s", world->Year, msg));
    if (seq(dfn->ID, world->PlayerID)) {
        world->GameOver = true;
    }
    return notes;
}

// ApplyMeetingEngagementOutcome applies the outcome when two opposing armies cross paths in the field.
// The defeated army's campaign is repulsed while the victor retains initiative on the route.
StrList ApplyMeetingEngagementOutcome(WorldState *world, Campaign *campA, Campaign *campB, BattleResult result, RNG *rng) {
    StrList notes;
    Nation *atk = world->Nations.get(campA->AttackerID);
    Nation *dfn = world->Nations.get(campB->AttackerID);

    if (result.AttackerCaptured > 0) {
        bool enslaved = world->CaptureMilitary(dfn->ID, atk->ID, result.AttackerCaptured);
        if (seq(dfn->ID, world->PlayerID)) {
            if (enslaved) {
                notes.push(sfmt("Enslaved %s captured %s soldiers (added %.2fk foreign slaves; Slave Unrest %.0f).",
                    FormatComma(result.AttackerCaptured), atk->ShortName, (real)result.AttackerCaptured / 1000.0, dfn->SlaveUnrest));
            } else {
                notes.push(sfmt("Held %s captured %s soldiers in prisoner camps (annual guard & ration upkeep applies).",
                    FormatComma(result.AttackerCaptured), atk->ShortName));
            }
        }
    }
    if (result.DefenderCaptured > 0) {
        bool enslaved = world->CaptureMilitary(atk->ID, dfn->ID, result.DefenderCaptured);
        if (seq(atk->ID, world->PlayerID)) {
            if (enslaved) {
                notes.push(sfmt("Enslaved %s captured %s soldiers (added %.2fk foreign slaves; Slave Unrest %.0f).",
                    FormatComma(result.DefenderCaptured), dfn->ShortName, (real)result.DefenderCaptured / 1000.0, atk->SlaveUnrest));
            } else {
                notes.push(sfmt("Held %s captured %s soldiers in prisoner camps (annual guard & ration upkeep applies).",
                    FormatComma(result.DefenderCaptured), dfn->ShortName));
            }
        }
    }

    real atkPermFrac = 0.72;
    if (result.OverwhelmingVictory && seq(result.WinnerSide, "defender")) {
        atkPermFrac = 0.92;
    }
    real defPermFrac = 0.72;
    if (result.OverwhelmingVictory && seq(result.WinnerSide, "attacker")) {
        defPermFrac = 0.92;
    }
    Int atkNonCap = imax(0, result.AttackerLosses - result.AttackerCaptured);
    Int defNonCap = imax(0, result.DefenderLosses - result.DefenderCaptured);
    Int atkPermLoss = realToInt((real)atkNonCap * atkPermFrac);
    Int defPermLoss = realToInt((real)defNonCap * defPermFrac);
    Int atkRecovered = atkNonCap - atkPermLoss;
    Int defRecovered = defNonCap - defPermLoss;

    Int atkRem = imin(atk->StandingTroops, atkPermLoss + result.AttackerCaptured);
    Int defRem = imin(dfn->StandingTroops, defPermLoss + result.DefenderCaptured);
    atk->StandingTroops = imax(0, atk->StandingTroops - atkRem);
    dfn->StandingTroops = imax(0, dfn->StandingTroops - defRem);
    atk->RemoveTroopsProportionally(atkRem);
    dfn->RemoveTroopsProportionally(defRem);
    atk->BattleDeathsThisYearK = RoundTo(atk->BattleDeathsThisYearK + (real)atkPermLoss / 1000.0, 3);
    dfn->BattleDeathsThisYearK = RoundTo(dfn->BattleDeathsThisYearK + (real)defPermLoss / 1000.0, 3);
    atk->LastDeathsK = RoundTo(atk->LastDeathsK + (real)atkPermLoss / 1000.0, 2);
    dfn->LastDeathsK = RoundTo(dfn->LastDeathsK + (real)defPermLoss / 1000.0, 2);

    if (seq(atk->ID, world->PlayerID) && atkRecovered >= 100) {
        notes.push(sfmt("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(atkRecovered), atk->ShortName));
    }
    if (seq(dfn->ID, world->PlayerID) && defRecovered >= 100) {
        notes.push(sfmt("After the battle, ~%s lightly wounded and scattered %s soldiers rejoined the ranks.", FormatComma(defRecovered), dfn->ShortName));
    }

    atk->Fleet = imax(0, atk->Fleet - result.AttackerFleetLosses);
    dfn->Fleet = imax(0, dfn->Fleet - result.DefenderFleetLosses);
    atk->FastCavalry = imax(0, atk->FastCavalry - result.AttackerCavalryLosses);
    dfn->FastCavalry = imax(0, dfn->FastCavalry - result.DefenderCavalryLosses);
    atk->Chariots = imax(0, atk->Chariots - result.AttackerChariotLosses);
    dfn->Chariots = imax(0, dfn->Chariots - result.DefenderChariotLosses);

    campA->TroopsCommitted = imin(atk->StandingTroops, imax(0, campA->TroopsCommitted - result.AttackerLosses));
    campA->CavalryCommitted = imin(atk->FastCavalry, imax(0, campA->CavalryCommitted - result.AttackerCavalryLosses));
    campA->ChariotsCommitted = imin(atk->Chariots, imax(0, campA->ChariotsCommitted - result.AttackerChariotLosses));
    campA->FleetCommitted = imin(atk->Fleet, imax(0, campA->FleetCommitted - result.AttackerFleetLosses));
    campA->TurnsActive++;
    campA->SurpriseAttack = false;

    campB->TroopsCommitted = imin(dfn->StandingTroops, imax(0, campB->TroopsCommitted - result.DefenderLosses));
    campB->CavalryCommitted = imin(dfn->FastCavalry, imax(0, campB->CavalryCommitted - result.DefenderCavalryLosses));
    campB->ChariotsCommitted = imin(dfn->Chariots, imax(0, campB->ChariotsCommitted - result.DefenderChariotLosses));
    campB->FleetCommitted = imin(dfn->Fleet, imax(0, campB->FleetCommitted - result.DefenderFleetLosses));
    campB->TurnsActive++;
    campB->SurpriseAttack = false;

    world->AdjustRelation(atk->ID, dfn->ID, -6);

    bool atkRulerPresent = campA->RulerPresent && seq(atk->RulerLocation, campA->ID);
    bool defRulerPresent = campB->RulerPresent && seq(dfn->RulerLocation, campB->ID);
    bool aEnded = false, bEnded = false;
    if (seq(result.WinnerSide, "attacker")) {
        atk->General.BattlesWon++;
        dfn->General.BattlesLost++;
        notes.append(applyPostBattleGeneralPolitics(atk, dfn, atkRulerPresent, defRulerPresent, campA->GeneralName, campB->GeneralName, result.OverwhelmingVictory, rng));
        atk->Prestige = Clamp(atk->Prestige + 5.0, 0.0, 100.0);
        dfn->Prestige = Clamp(dfn->Prestige - 4.5, 0.0, 100.0);
        dfn->Stability = Clamp(dfn->Stability - 4.5, 0.0, 100.0);
        real gain = 30.0;
        if (result.OverwhelmingVictory) {
            gain = 45.0;
        }
        campA->Progress = Clamp(campA->Progress + gain, 0.0, 95.0);
        bEnded = true;
        if (campA->TroopsCommitted < 900) {
            aEnded = true;
            notes.push(sfmt(
                "FIELD INTERCEPTION: %s drove back %s's advancing army on the %s road, though heavy losses forced %s to withdraw as well.",
                atk->ShortName, dfn->ShortName, result.Terrain, atk->ShortName));
        } else {
            notes.push(sfmt(
                "FIELD INTERCEPTION: %s shattered %s's counter-march on the %s road! %s's offensive was repulsed while %s holds the field (%s troops, progress %.0f%%).",
                atk->ShortName, dfn->ShortName, result.Terrain, dfn->ShortName, atk->ShortName, FormatComma(campA->TroopsCommitted), campA->Progress));
        }
    } else if (seq(result.WinnerSide, "defender")) {
        dfn->General.BattlesWon++;
        atk->General.BattlesLost++;
        notes.append(applyPostBattleGeneralPolitics(dfn, atk, defRulerPresent, atkRulerPresent, campB->GeneralName, campA->GeneralName, result.OverwhelmingVictory, rng));
        dfn->Prestige = Clamp(dfn->Prestige + 5.0, 0.0, 100.0);
        atk->Prestige = Clamp(atk->Prestige - 4.5, 0.0, 100.0);
        atk->Stability = Clamp(atk->Stability - 4.5, 0.0, 100.0);
        real gain = 30.0;
        if (result.OverwhelmingVictory) {
            gain = 45.0;
        }
        campB->Progress = Clamp(campB->Progress + gain, 0.0, 95.0);
        aEnded = true;
        if (campB->TroopsCommitted < 900) {
            bEnded = true;
            notes.push(sfmt(
                "FIELD INTERCEPTION: %s drove back %s's advancing army on the %s road, though heavy losses forced %s to withdraw as well.",
                dfn->ShortName, atk->ShortName, result.Terrain, dfn->ShortName));
        } else {
            notes.push(sfmt(
                "FIELD INTERCEPTION: %s shattered %s's advance on the %s road! %s's offensive was repulsed while %s holds the field (%s troops, progress %.0f%%).",
                dfn->ShortName, atk->ShortName, result.Terrain, atk->ShortName, dfn->ShortName, FormatComma(campB->TroopsCommitted), campB->Progress));
        }
    } else {
        campA->Progress = Clamp(campA->Progress + 5.0, 0.0, 95.0);
        campB->Progress = Clamp(campB->Progress + 5.0, 0.0, 95.0);
        if (campA->TroopsCommitted < 900) {
            aEnded = true;
        }
        if (campB->TroopsCommitted < 900) {
            bEnded = true;
        }
        notes.push(sfmt(
            "FIELD INTERCEPTION STALEMATE: %s and %s clashed head-on along the %s corridor, stalling both offensives for the season.",
            atk->ShortName, dfn->ShortName, result.Terrain));
    }

    if (aEnded) {
        endCampaignAndReturnRuler(world, campA, &notes);
    } else if (campA->RulerPresent && seq(atk->RulerLocation, campA->ID)) {
        notes.push(sfmt("With the campaign ongoing in %s, %s's ruler winters in the field camp!", world->Nations.get(campA->DefenderID)->ShortName, atk->ShortName));
    }
    if (bEnded) {
        endCampaignAndReturnRuler(world, campB, &notes);
    } else if (campB->RulerPresent && seq(dfn->RulerLocation, campB->ID)) {
        notes.push(sfmt("With the campaign ongoing in %s, %s's ruler winters in the field camp!", world->Nations.get(campB->DefenderID)->ShortName, dfn->ShortName));
    }

    world->ReconcileCampaignForces();
    return notes;
}

// CampaignBattlePair pairs a live Campaign pointer (and optional CounterCampaign for meeting engagements) with its BattleEvent.
// (The struct is in types.h; its Go field Campaign is Camp here.)

StrList campaignPathNodes(Campaign *c) {
    if (c->TransitPath.len() >= 2) {
        return c->TransitPath.toList();
    }
    if (IsDirectNeighbor(c->AttackerID, c->DefenderID)) {
        return strList(c->AttackerID, c->DefenderID, (Str)0);
    }
    RouteInfo r = GetRouteInfo(c->AttackerID, c->DefenderID);
    if (r.Path.len() >= 2) {
        return r.Path;
    }
    return strList(c->AttackerID, c->DefenderID, (Str)0);
}

// CampaignInterceptionChance returns the probability (0..0.95) and shared terrain when two opposing
// campaigns cross paths along the same route corridor.
void CampaignInterceptionChance(WorldState *world, Campaign *c1, Campaign *c2, real *out1, Str *out2) {
    if (c1 == c2 || seq(c1->AttackerID, c2->AttackerID)) {
        *out1 = 0.0;
        *out2 = "";
        return;
    }
    if (!world->AtWar(c1->AttackerID, c2->AttackerID)) {
        *out1 = 0.0;
        *out2 = "";
        return;
    }

    // An army walking to a province next door shares no road with one bound for its homeland.
    if (c1->Frontier != c2->Frontier) {
        *out1 = 0.0;
        *out2 = "";
        return;
    }

    bool directMutual = seq(c1->AttackerID, c2->DefenderID) && seq(c1->DefenderID, c2->AttackerID);
    Str sharedTerrain = "";
    if (directMutual) {
        sharedTerrain = c1->Terrain;
        if (seq(sharedTerrain, "siege") || seq(sharedTerrain, "")) {
            sharedTerrain = GetRouteInfo(c1->AttackerID, c1->DefenderID).Terrain;
        }
    } else {
        // Check if two hostile campaigns traverse the same route edge in opposite directions
        StrList p1 = campaignPathNodes(c1);
        StrList p2 = campaignPathNodes(c2);
        for (int i = 0; i < p1.len() - 1 && seq(sharedTerrain, ""); i++) {
            Str u1 = p1[i], v1 = p1[i + 1];
            for (int j = 0; j < p2.len() - 1; j++) {
                if (seq(p2[j], v1) && seq(p2[j + 1], u1)) {
                    // PORT-NOTE: Go's Geography[u1][v1].Terrain is "" when the two do not touch;
                    // Geography() gives 0 then.
                    const RouteInfo *edge = Geography(u1, v1);
                    sharedTerrain = edge != 0 ? edge->Terrain : "";
                    break;
                }
            }
        }
        if (seq(sharedTerrain, "")) {
            *out1 = 0.0;
            *out2 = "";
            return;
        }
    }

    // If one army is already besieging the other's capital and the besieged nation marches out against them,
    // they almost always meet in the field rather than walking past each other!
    if (directMutual && ((seq(c1->Objective, "besiege_capital") && c1->Progress >= 35.0) || (seq(c2->Objective, "besiege_capital") && c2->Progress >= 35.0))) {
        *out1 = 0.95;
        *out2 = sharedTerrain;
        return;
    }

    real chance = 0;
    if (seq(sharedTerrain, "pass") || seq(sharedTerrain, "river")) {
        chance = 0.85;
    } else if (seq(sharedTerrain, "hills") || seq(sharedTerrain, "plain")) {
        chance = 0.72;
    } else if (seq(sharedTerrain, "coastal")) {
        chance = 0.48;
    } else {
        chance = 0.65;
    }

    bool bothMajor = (seq(c1->Objective, "conquer_border") || seq(c1->Objective, "besiege_capital")) &&
        (seq(c2->Objective, "conquer_border") || seq(c2->Objective, "besiege_capital"));
    if (bothMajor) {
        chance += 0.10;
    }
    if (seq(c1->Objective, "raid") || seq(c1->Objective, "naval_raid") || seq(c2->Objective, "raid") || seq(c2->Objective, "naval_raid")) {
        chance -= 0.12;
    }
    // One coastal/naval raid vs an overland march slips past more easily
    if (seq(c1->Objective, "naval_raid") != seq(c2->Objective, "naval_raid")) {
        chance -= 0.18;
    }
    if (!directMutual) {
        chance -= 0.15;
    }
    if (seq(sharedTerrain, "plain") || seq(sharedTerrain, "hills") || seq(sharedTerrain, "river") || seq(sharedTerrain, "pass")) {
        real maxRoads = 0.0;
        Str nids[4];
        nids[0] = c1->AttackerID;
        nids[1] = c1->DefenderID;
        nids[2] = c2->AttackerID;
        nids[3] = c2->DefenderID;
        for (int i = 0; i < 4; i++) {
            Str nid = nids[i];
            Nation *n = world->Nations.get(nid);
            if (n != 0) {
                GreerState g = n->Greer;
                g.SyncWorks(n->ID);
                if (g.Roads > maxRoads) {
                    maxRoads = g.Roads;
                }
            }
        }
        if (maxRoads >= 15.0) {
            chance += fmin2(0.08, maxRoads * 0.0025);
        }
    }
    // Fast cavalry scouting on major invasions vs. swift cavalry raiders slipping past heavy foot
    bool majorInv = seq(c1->Objective, "conquer_border") || seq(c1->Objective, "besiege_capital") ||
        seq(c2->Objective, "conquer_border") || seq(c2->Objective, "besiege_capital");
    if (majorInv) {
        Int bestCav = imax(c1->CavalryCommitted, c2->CavalryCommitted);
        if (bestCav > 0) {
            chance += Clamp((real)bestCav / 1200.0 * 0.08, 0.0, 0.08);
        }
    }
    if ((seq(c1->Objective, "raid") && c1->CavalryCommitted >= 300 && c1->CavalryCommitted > c2->CavalryCommitted) ||
        (seq(c2->Objective, "raid") && c2->CavalryCommitted >= 300 && c2->CavalryCommitted > c1->CavalryCommitted)) {
        chance -= 0.08;
    }
    *out1 = Clamp(chance, 0.15, 0.95);
    *out2 = sharedTerrain;
}

bool isMilitiaEligibleObjective(Str objective) {
    return seq(objective, "conquer_border") || seq(objective, "besiege_capital");
}

// RefreshBattleEventForces refreshes live troop, militia, and fleet counts on a BattleEvent
// immediately before resolution so earlier battles in the same year are accurately reflected.
void RefreshBattleEventForces(WorldState *world, Campaign *camp, Campaign *counterCamp, BattleEvent *ev) {
    if (ev == 0 || camp == 0) {
        return;
    }
    Str prevWeather = ev->Weather;
    if (counterCamp != 0) {
        BattleEvent updated = buildMeetingEngagementPair(world, camp, counterCamp, ev->Terrain).Event;
        updated.Weather = prevWeather;
        *ev = updated;
        return;
    }
    BattleEvent updated = buildSingleCampaignBattlePair(world, camp).Event;
    updated.Weather = prevWeather;
    *ev = updated;
}

// RefreshDefenderMilitiaOnEvent updates a single-campaign BattleEvent to include any active defender militia.
void RefreshDefenderMilitiaOnEvent(WorldState *world, Campaign *camp, BattleEvent *ev) {
    if (ev == 0 || camp == 0 || ev->IsMeetingEngagement || !isMilitiaEligibleObjective(camp->Objective)) {
        return;
    }
    Nation *atk = world->Nations.get(camp->AttackerID);
    Nation *dfn = world->Nations.get(camp->DefenderID);
    if (atk == 0 || dfn == 0) {
        return;
    }
    ev->DefenderMilitiaTroops = imax(0, dfn->MilitiaTroops);
    Int defTotal = ev->DefenderTroops + ev->DefenderMilitiaTroops;
    if (seq(ev->PlayerSide, "defender")) {
        ev->PlayerAlreadyPresent = seq(camp->Objective, "besiege_capital") && seq(dfn->RulerLocation, "capital") && defTotal > 0;
    }
    Int totalMen = ev->AttackerTroops + defTotal;
    ev->Complicated = defTotal > 0 && (totalMen >= 4000 ||
        seq(camp->Terrain, "pass") || seq(camp->Terrain, "river") || seq(camp->Terrain, "siege") || seq(camp->Terrain, "coastal") ||
        seq(camp->Objective, "conquer_border") || seq(camp->Objective, "besiege_capital") ||
        camp->SurpriseAttack);

    Str prefix = "";
    if (camp->SurpriseAttack) {
        prefix = "[SURPRISE ATTACK!] ";
    }
    Str fleetTxt = "";
    if (ev->AttackerFleet > 0 || ev->DefenderFleet > 0) {
        fleetTxt = sfmt(" | Ships: %ld vs %ld", ev->AttackerFleet, ev->DefenderFleet);
    }
    Str defForceTxt = sfmt("%s troops", FormatComma(ev->DefenderTroops));
    real defTrainShow = dfn->ArmyTraining;
    if (ev->DefenderMilitiaTroops > 0) {
        defForceTxt = sfmt("%s regulars + %s militia", FormatComma(ev->DefenderTroops), FormatComma(ev->DefenderMilitiaTroops));
        MilitiaCapability mCap = dfn->EstimateMilitiaCapability(camp->Objective);
        if (defTotal > 0) {
            defTrainShow = RoundTo(((real)ev->DefenderTroops * dfn->ArmyTraining + (real)ev->DefenderMilitiaTroops * mCap.Training) / (real)defTotal, 1);
        }
    }
    ev->Description = sfmt(
        "%s%s (%s troops, Train %.0f, Gen. %s) clashes with %s (%s, Train %.0f, Forts %.0f, Gen. %s) on %s terrain [%s]%s.",
        prefix, atk->Name, FormatComma(ev->AttackerTroops), atk->ArmyTraining, camp->GeneralName,
        dfn->Name, defForceTxt, defTrainShow, dfn->Fortifications, dfn->General.Name,
        ev->Terrain, FormatObjective(camp->Objective), fleetTxt);
}

CampaignBattlePair buildSingleCampaignBattlePair(WorldState *world, Campaign *camp) {
    Nation *atk = world->Nations.get(camp->AttackerID);
    Nation *dfn = world->Nations.get(camp->DefenderID);

    // Only soldiers actually at home defend it: not those on campaign, and not those on the road
    // back from a campaign that ended earlier this year.
    Int dfnTroops = world->GarrisonAtHome(dfn->ID);
    Int dfnMilitia = 0;
    if (isMilitiaEligibleObjective(camp->Objective)) {
        dfnMilitia = imax(0, dfn->MilitiaTroops);
    }
    bool isNavalContext = seq(camp->Terrain, "coastal") || seq(camp->Objective, "naval_raid");
    Int atkFleet = 0;
    Int dfnFleet = 0;
    if (isNavalContext) {
        atkFleet = camp->FleetCommitted;
        if (dfn->IsCoastal) {
            dfnFleet = world->FleetAtHome(dfn->ID);
        }
    }

    bool isPlayer = seq(world->PlayerID, atk->ID) || seq(world->PlayerID, dfn->ID);
    Str playerSide = "";
    if (seq(world->PlayerID, atk->ID)) {
        playerSide = "attacker";
    } else if (seq(world->PlayerID, dfn->ID)) {
        playerSide = "defender";
    }

    Str terrain = camp->Terrain;
    if (seq(camp->Objective, "besiege_capital") && camp->Progress >= 35.0) {
        terrain = "siege";
    }

    real atkSupply = camp->SupplyLevel;
    if (atkSupply <= 0) {
        atkSupply = 100.0;
    }
    real defSupply = 100.0;
    if (seq(camp->Objective, "besiege_capital") && camp->Progress >= 35.0 && dfn->GrainStores < 25.0) {
        if (defenderHasSeaLifeline(world, camp, atk, dfn)) {
            defSupply = 82.0;
        } else {
            defSupply = RoundTo(Clamp(38.0 + dfn->GrainStores * 1.5, 35.0, 72.0), 1);
        }
    }

    BattleEvent ev;
    ev.CampaignID = camp->ID;
    ev.AttackerID = atk->ID;
    ev.DefenderID = dfn->ID;
    ev.Terrain = terrain;
    ev.AttackerTroops = camp->TroopsCommitted;
    ev.DefenderTroops = dfnTroops;
    ev.AttackerCavalry = camp->CavalryCommitted;
    ev.DefenderCavalry = world->CavalryAtHome(dfn->ID);
    ev.AttackerChariots = camp->ChariotsCommitted;
    ev.DefenderChariots = world->ChariotsAtHome(dfn->ID);
    ev.AttackerSick = imin(camp->unfit, camp->TroopsCommitted);
    ev.DefenderSick = realToInt((real)dfnTroops * world->unfitAtHome.get(dfn->ID));
    ev.AttackerSupply = atkSupply;
    ev.DefenderSupply = defSupply;
    ev.DefenderMilitiaTroops = dfnMilitia;
    ev.AttackerFleet = atkFleet;
    ev.DefenderFleet = dfnFleet;
    ev.IsPlayerInvolved = isPlayer;
    ev.PlayerSide = playerSide;
    ev.IsSurpriseAttack = camp->SurpriseAttack;
    RefreshDefenderMilitiaOnEvent(world, camp, &ev);
    if (!isMilitiaEligibleObjective(camp->Objective)) {
        // Ensure non-militia objectives (raids) still compute flags & description cleanly
        if (seq(playerSide, "attacker")) {
            ev.PlayerAlreadyPresent = camp->RulerPresent && seq(atk->RulerLocation, camp->ID);
        }
        Int totalMen = camp->TroopsCommitted + dfnTroops;
        ev.Complicated = dfnTroops > 0 && (totalMen >= 4000 ||
            seq(camp->Terrain, "pass") || seq(camp->Terrain, "river") || seq(camp->Terrain, "siege") || seq(camp->Terrain, "coastal") ||
            camp->SurpriseAttack);
        Str prefix = "";
        if (camp->SurpriseAttack) {
            prefix = "[SURPRISE ATTACK!] ";
        }
        Str fleetTxt = "";
        if (camp->FleetCommitted > 0 || dfnFleet > 0) {
            fleetTxt = sfmt(" | Ships: %ld vs %ld", camp->FleetCommitted, dfnFleet);
        }
        ev.Description = sfmt(
            "%s%s (%s troops, Train %.0f, Gen. %s) clashes with %s (%s troops, Train %.0f, Forts %.0f, Gen. %s) on %s terrain [%s]%s.",
            prefix, atk->Name, FormatComma(camp->TroopsCommitted), atk->ArmyTraining, camp->GeneralName,
            dfn->Name, FormatComma(dfnTroops), dfn->ArmyTraining, dfn->Fortifications, dfn->General.Name,
            terrain, FormatObjective(camp->Objective), fleetTxt);
    } else if (seq(playerSide, "attacker")) {
        ev.PlayerAlreadyPresent = camp->RulerPresent && seq(atk->RulerLocation, camp->ID);
    }
    CampaignBattlePair pair; // Go: CampaignBattlePair{Campaign: camp, Event: ev}
    pair.Camp = camp;
    pair.Event = ev;
    return pair;
}

CampaignBattlePair buildMeetingEngagementPair(WorldState *world, Campaign *c1, Campaign *c2, Str sharedTerrain) {
    Nation *atk = world->Nations.get(c1->AttackerID);
    Nation *dfn = world->Nations.get(c2->AttackerID);

    bool isPlayer = seq(world->PlayerID, atk->ID) || seq(world->PlayerID, dfn->ID);
    Str playerSide = "";
    bool playerAlreadyPresent = false;
    if (seq(world->PlayerID, atk->ID)) {
        playerSide = "attacker";
        playerAlreadyPresent = c1->RulerPresent && seq(atk->RulerLocation, c1->ID);
    } else if (seq(world->PlayerID, dfn->ID)) {
        playerSide = "defender";
        playerAlreadyPresent = c2->RulerPresent && seq(dfn->RulerLocation, c2->ID);
    }

    Int atkFleet = 0;
    Int defFleet = 0;
    if (seq(sharedTerrain, "coastal")) {
        atkFleet = c1->FleetCommitted;
        defFleet = c2->FleetCommitted;
    }
    Str fleetTxt = "";
    if (atkFleet > 0 || defFleet > 0) {
        fleetTxt = sfmt(" | Ships: %ld vs %ld", atkFleet, defFleet);
    }
    Str desc = sfmt(
        "MEETING ENGAGEMENT! Advancing armies of %s (%s troops, Train %.0f, Gen. %s) and %s (%s troops, Train %.0f, Gen. %s) crossed paths on %s ground!%s",
        atk->Name, FormatComma(c1->TroopsCommitted), atk->ArmyTraining, c1->GeneralName,
        dfn->Name, FormatComma(c2->TroopsCommitted), dfn->ArmyTraining, c2->GeneralName,
        sharedTerrain, fleetTxt);

    real c1Supply = c1->SupplyLevel;
    if (c1Supply <= 0) {
        c1Supply = 100.0;
    }
    real c2Supply = c2->SupplyLevel;
    if (c2Supply <= 0) {
        c2Supply = 100.0;
    }

    BattleEvent ev;
    ev.CampaignID = c1->ID;
    ev.DefenderCampaignID = c2->ID;
    ev.AttackerID = atk->ID;
    ev.DefenderID = dfn->ID;
    ev.Terrain = sharedTerrain;
    ev.AttackerTroops = c1->TroopsCommitted;
    ev.DefenderTroops = c2->TroopsCommitted;
    ev.AttackerCavalry = c1->CavalryCommitted;
    ev.DefenderCavalry = c2->CavalryCommitted;
    ev.AttackerChariots = c1->ChariotsCommitted;
    ev.DefenderChariots = c2->ChariotsCommitted;
    ev.AttackerSick = imin(c1->unfit, c1->TroopsCommitted);
    ev.DefenderSick = imin(c2->unfit, c2->TroopsCommitted);
    ev.AttackerSupply = c1Supply;
    ev.DefenderSupply = c2Supply;
    ev.AttackerFleet = atkFleet;
    ev.DefenderFleet = defFleet;
    ev.IsPlayerInvolved = isPlayer;
    ev.PlayerSide = playerSide;
    ev.PlayerAlreadyPresent = playerAlreadyPresent;
    ev.Complicated = true;
    ev.Description = desc;
    ev.IsSurpriseAttack = c1->SurpriseAttack || c2->SurpriseAttack;
    ev.IsMeetingEngagement = true;
    ev.DefenderGeneralName = c2->GeneralName;
    ev.DefenderRulerPresent = c2->RulerPresent && seq(dfn->RulerLocation, c2->ID);
    CampaignBattlePair pair; // Go: CampaignBattlePair{Campaign: c1, CounterCampaign: c2, Event: ev}
    pair.Camp = c1;
    pair.CounterCampaign = c2;
    pair.Event = ev;
    return pair;
}

// BuildBattleEvents builds single-campaign battle events for all active campaigns (without interception pairing).
List<CampaignBattlePair> BuildBattleEvents(WorldState *world) {
    world->ReconcileCampaignForces();
    List<CampaignBattlePair> events;
    List<Campaign *> snapshot = world->Campaigns.toList();
    for (int si = 0; si < snapshot.len(); si++) {
        Campaign *camp = snapshot[si];
        Nation *atk = world->Nations.get(camp->AttackerID);
        Nation *dfn = world->Nations.get(camp->DefenderID);
        if (!atk->Alive || !dfn->Alive || !world->AtWar(atk->ID, dfn->ID)) {
            // Go: world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool { return c == camp })
            int kept = 0;
            for (int i = 0; i < world->Campaigns.len(); i++) {
                Campaign *c = world->Campaigns[i];
                if (c == camp) continue;
                world->Campaigns[kept++] = c;
            }
            world->Campaigns.n = kept;
            world->rulerComesHome(camp);
            continue;
        }
        if (camp->MarchYearsLeft > 0) {
            continue; // still on the road: no battle this year
        }
        events.push(buildSingleCampaignBattlePair(world, camp));
    }
    return events;
}

// BuildBattleEventsWithInterceptions checks for opposing campaigns crossing paths on shared routes,
// pairing them into head-on Meeting Engagements so armies don't blindly walk past each other.
List<CampaignBattlePair> BuildBattleEventsWithInterceptions(WorldState *world, RNG *rng) {
    world->ReconcileCampaignForces();
    List<CampaignBattlePair> events;
    List<Campaign *> snapshot = world->Campaigns.toList();

    List<Campaign *> valid;
    for (int si = 0; si < snapshot.len(); si++) {
        Campaign *camp = snapshot[si];
        Nation *atk = world->Nations.get(camp->AttackerID);
        Nation *dfn = world->Nations.get(camp->DefenderID);
        if (!atk->Alive || !dfn->Alive || !world->AtWar(atk->ID, dfn->ID)) {
            // Go: world.Campaigns = slices.DeleteFunc(world.Campaigns, func(c *Campaign) bool { return c == camp })
            int kept = 0;
            for (int i = 0; i < world->Campaigns.len(); i++) {
                Campaign *c = world->Campaigns[i];
                if (c == camp) continue;
                world->Campaigns[kept++] = c;
            }
            world->Campaigns.n = kept;
            world->rulerComesHome(camp);
            continue;
        }
        if (camp->MarchYearsLeft > 0) {
            continue; // still on the road: no battle this year
        }
        valid.push(camp);
    }

    // PORT-NOTE: Go's map[string]bool, keyed by campaign id, is an SMap sized for every campaign
    // the world can hold; the ids are kept strings held by the campaigns themselves.
    SMap<bool, 32> paired;
    paired.make();
    for (int i = 0; i < valid.len(); i++) {
        Campaign *c1 = valid[i];
        if (paired.get(c1->ID)) {
            continue;
        }
        Campaign *bestMatch = 0;
        real bestChance = 0.0;
        Str bestTerrain = "";
        for (int j = i + 1; j < valid.len(); j++) {
            Campaign *c2 = valid[j];
            if (paired.get(c2->ID)) {
                continue;
            }
            real chance;
            Str terrain;
            CampaignInterceptionChance(world, c1, c2, &chance, &terrain);
            if (chance > bestChance) {
                bestChance = chance;
                bestMatch = c2;
                bestTerrain = terrain;
            }
        }
        if (bestMatch != 0 && rng != 0 && rng->Float64() < bestChance) {
            paired.set(c1->ID, true);
            paired.set(bestMatch->ID, true);
            events.push(buildMeetingEngagementPair(world, c1, bestMatch, bestTerrain));
            continue;
        }
        events.push(buildSingleCampaignBattlePair(world, c1));
    }
    return events;
}

// EvaluateTransitPermission evaluates whether AI realm transitID grants military passage.
OkMsg EvaluateTransitPermission(WorldState *world, Str attackerID, Str targetID, Str transitID) {
    Nation *transit = world->Nations.get(transitID);
    Nation *attacker = world->Nations.get(attackerID);
    Nation *target = world->Nations.get(targetID);

    if (!transit->Alive) {
        return OkMsg(true, sfmt("%s's abandoned borderlands lie unguarded", transit->ShortName));
    }
    if (world->AtWar(transitID, attackerID)) {
        return OkMsg(false, sfmt("at war with %s", attacker->ShortName));
    }
    if (world->IsAllied(transitID, targetID)) {
        return OkMsg(false, sfmt("allied with %s", target->ShortName));
    }
    if (world->IsAllied(transitID, attackerID)) {
        return OkMsg(true, sfmt("honored alliance with %s", attacker->ShortName));
    }
    if (world->AtWar(transitID, targetID)) {
        return OkMsg(true, sfmt("shares common enemy %s", target->ShortName));
    }

    Int relAtk = world->Relations.get(transitID, attackerID);
    Int relTgt = world->Relations.get(transitID, targetID);
    real score = (real)relAtk - (real)relTgt * 0.65 + (real)(transit->Friendliness - 5) * 2.0 + (attacker->Prestige - 60.0) * 0.15;
    if (world->HasTradePact(transitID, attackerID)) {
        score += 12.0;
    }
    if (world->HasTradePact(transitID, targetID)) {
        score -= 14.0;
    }
    if ((real)attacker->StandingTroops > (real)transit->StandingTroops * 1.6 && transit->Warlikeness <= 5) {
        score += 8.0;
    }

    if (score >= 12.0) {
        return OkMsg(true, sfmt("warm ties with %s (Rel %+ld)", attacker->ShortName, relAtk));
    }

    StrList reasons;
    if (relAtk < 10) {
        reasons.push(sfmt("cool relations with %s (%+ld)", attacker->ShortName, relAtk));
    }
    if (relTgt >= 10 || world->HasTradePact(transitID, targetID)) {
        reasons.push(sfmt("friendly/trade ties with %s (%+ld)", target->ShortName, relTgt));
    }
    if (reasons.len() == 0) {
        reasons.push(sfmt("reluctant to let foreign armies cross (Rel %+ld)", relAtk));
    }
    return OkMsg(false, sjoin(reasons, "; "));
}

void ensureWarState(WorldState *world, Str attackerID, Str defenderID, bool *out1, Str *out2, StrList *out3) {
    Nation *attacker = world->Nations.get(attackerID);
    Nation *defender = world->Nations.get(defenderID);
    if (world->AtWar(attackerID, defenderID)) {
        *out1 = true;
        *out2 = "";
        *out3 = StrList();
        return;
    }
    Int truceLeft = world->TruceYears(attackerID, defenderID);
    if (truceLeft > 0) {
        *out1 = false;
        *out2 = sfmt("Cannot attack %s: a Peace Truce holds for %ld more year(s).", defender->ShortName, truceLeft);
        *out3 = StrList();
        return;
    }
    world->RemoveTradePact(attackerID, defenderID);
    if (world->IsAllied(attackerID, defenderID)) {
        world->RemoveAlliance(attackerID, defenderID);
        attacker->Prestige = Clamp(attacker->Prestige - 10.0, 0.0, 100.0);
    }
    Str tids[2];
    tids[0] = attackerID;
    tids[1] = defenderID;
    for (int i = 0; i < 2; i++) {
        Str tid = tids[i];
        if (world->Tributes.has(tid)) {
            Tribute info = world->Tributes.get(tid);
            if (seq(info.Overlord, attackerID) || seq(info.Overlord, defenderID)) {
                world->Tributes.del(tid);
            }
        }
    }
    // PORT-NOTE: the pair is stored in the world, so it holds the realms' canonical ids
    // (nationKey), which read the same as attackerID and defenderID but are sure to last.
    world->Wars.push(MakePair(nationKey(attackerID), nationKey(defenderID)));
    world->SetRelation(attackerID, defenderID, imin(-40, world->Relations.get(attackerID, defenderID) - 60));
    StrList allyMsgs = CallDefensiveAllies(world, attackerID, defenderID);
    for (int i = 0; i < allyMsgs.len(); i++) {
        Str am = allyMsgs[i];
        world->Chronicle.push(sfmt("Year %ld: %s", world->Year, am));
    }
    *out1 = true;
    *out2 = "";
    *out3 = allyMsgs;
}

// LaunchPlayerCampaign creates a player military campaign, negotiating third-party transit if needed.
OkMsg LaunchPlayerCampaign(
    WorldState *world,
    Str targetID, Str objective,
    Int troops, Int fleet,
    bool rulerGoesWithArmy,
    Str transitID,
    bool forcePassage) {
    Nation *player = world->Nations.get(world->PlayerID);
    Nation *target = world->Nations.get(targetID);
    if (target == 0 || !target->Alive) {
        if (target != 0) {
            return OkMsg(false, sfmt("%s is no longer an active power.", target->ShortName));
        }
        return OkMsg(false, "Target realm not found.");
    }

    if (rulerGoesWithArmy && !seq(player->RulerLocation, "capital")) {
        return OkMsg(false, sfmt("You are already committed to field operations (%s) and cannot march with a second army!", player->RulerLocation));
    }

    Int alreadyCommitted = 0;
    Int alreadyFleet = 0;
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (seq(c->AttackerID, player->ID)) {
            alreadyCommitted += c->TroopsCommitted;
            alreadyFleet += c->FleetCommitted;
        }
    }
    alreadyCommitted += world->TroopsOnRoadHome(player->ID);
    alreadyFleet += world->FleetOnRoadHome(player->ID);
    Int avail = imax(0, player->StandingTroops - alreadyCommitted);
    if (troops < 1000 || troops > avail) {
        return OkMsg(false, sfmt("Invalid troop commitment (available standing/levied troops: %s).", FormatComma(avail)));
    }
    Int availFleet = imax(0, player->Fleet - alreadyFleet);
    if (fleet < 0 || fleet > availFleet) {
        return OkMsg(false, sfmt("Invalid fleet commitment (available ships: %ld).", availFleet));
    }

    Str actualTargetID = targetID;
    Str transitNote = "";
    Str forcedBlockerName = "";
    List<Nation *> grantedMids;
    RouteInfo route;

    RouteInfo frontier;
    Str frontierName = "";
    bool byFrontier = false;
    world->FrontierRoute(player->ID, targetID, &frontier, &frontierName, &byFrontier);
    byFrontier = byFrontier && AimsAtFrontier(objective);
    if (seq(objective, "naval_raid")) {
        if (!player->IsCoastal || !target->IsCoastal) {
            return OkMsg(false, sfmt("A raid from the sea requires a coast at both ends; %s cannot mount one against %s.", player->ShortName, target->ShortName));
        }
        route = coastRaidRoute(); // PORT-NOTE: Go's package variable coastRaidRoute is a function here (tables.h)
    } else if (byFrontier) {
        route = frontier;
        transitNote = sfmt(" The host marches overland upon %s, now held by the enemy.", frontierName);
    } else if (IsDirectNeighbor(player->ID, targetID)) {
        route = GetRouteInfo(player->ID, targetID);
    } else {
        List<RouteInfo> allRoutes = FindTransitRoutes(player->ID, targetID, true);
        if (allRoutes.len() == 0) {
            return OkMsg(false, sfmt("No overland or sea route exists to reach %s.", target->ShortName));
        }

        RouteInfo *selectedRoute = 0;
        if (!seq(transitID, "")) {
            for (int i = 0; i < allRoutes.len(); i++) {
                if (slContains(allRoutes[i].TransitIDs, transitID)) {
                    selectedRoute = &allRoutes[i];
                    break;
                }
            }
            if (selectedRoute == 0) {
                Nation *mid = world->Nations.get(transitID);
                if (mid == 0) {
                    return OkMsg(false, "There is no such realm to march through.");
                }
                return OkMsg(false, sfmt("%s does not lie on a route to %s.", mid->ShortName, target->ShortName));
            }
        } else {
            List<RouteInfo> feasible;
            for (int i = 0; i < allRoutes.len(); i++) {
                const RouteInfo &r = allRoutes[i];
                if (!r.NeedsSea || fleet >= ShipsNeeded(troops)) {
                    feasible.push(r);
                }
            }
            if (feasible.len() == 0) {
                feasible = allRoutes;
            }
            for (int i = 0; i < feasible.len(); i++) {
                bool allOK = true;
                for (int k = 0; k < feasible[i].TransitIDs.len(); k++) {
                    Str m = feasible[i].TransitIDs[k];
                    OkMsg perm = EvaluateTransitPermission(world, player->ID, targetID, m);
                    bool allowed = perm.ok;
                    if (!allowed) {
                        allOK = false;
                        break;
                    }
                }
                if (allOK) {
                    selectedRoute = &feasible[i];
                    break;
                }
            }
            if (selectedRoute == 0) {
                selectedRoute = &feasible[0];
            }
        }

        Str blockedMid = "";
        Str blockedReason = "";
        for (int i = 0; i < selectedRoute->TransitIDs.len(); i++) {
            Str mID = selectedRoute->TransitIDs[i];
            OkMsg perm = EvaluateTransitPermission(world, player->ID, targetID, mID);
            bool allowed = perm.ok;
            Str reason = perm.msg;
            if (!allowed) {
                blockedMid = mID;
                blockedReason = reason;
                break;
            }
        }

        if (!seq(blockedMid, "")) {
            Nation *blocker = world->Nations.get(blockedMid);
            if (!forcePassage) {
                return OkMsg(false, sfmt(
                    "TRANSIT DENIED by %s (%s)! Try another route, improve relations, or force passage through %s.",
                    blocker->ShortName, blockedReason, blocker->ShortName));
            }
            if (!IsDirectNeighbor(player->ID, blockedMid)) {
                return OkMsg(false, sfmt("Cannot force passage directly into %s.", blocker->ShortName));
            }
            actualTargetID = blockedMid;
            target = blocker;
            route = GetRouteInfo(player->ID, blockedMid);
            if (seq(objective, "besiege_capital")) {
                objective = "conquer_border";
            }
            transitNote = sfmt(
                " PASSAGE FORCED! Defying %s's refusal (%s), your army crossed their border and sparked war!",
                blocker->ShortName, blockedReason);
            forcedBlockerName = blocker->ShortName;
        } else {
            route = *selectedRoute;
            StrList midNames;
            for (int i = 0; i < selectedRoute->TransitIDs.len(); i++) {
                Str m = selectedRoute->TransitIDs[i];
                if (world->Nations.get(m)->Alive) {
                    grantedMids.push(world->Nations.get(m));
                    midNames.push(world->Nations.get(m)->ShortName);
                }
            }
            if (midNames.len() > 0) {
                transitNote = sfmt(" (Granted military passage through %s.)", sjoin(midNames, ", "));
            }
        }
    }

    Int need = ShipsNeeded(troops);
    if (GoesBySea(route, objective) && fleet < need) {
        return OkMsg(false, sfmt(
            "Carrying %s soldiers across the sea to %s takes %ld ships, at %ld soldiers to a ship. You are sending %ld.",
            FormatComma(troops), target->ShortName, need, SoldiersPerShip, fleet));
    }

    bool okWar;
    Str warErr;
    StrList allyMsgs;
    ensureWarState(world, player->ID, actualTargetID, &okWar, &warErr, &allyMsgs);
    if (!okWar) {
        return OkMsg(false, warErr);
    }

    if (!seq(forcedBlockerName, "")) {
        world->Chronicle.push(sfmt(
            "Year %ld: %s forced military passage into %s, sparking war!",
            world->Year, player->ShortName, forcedBlockerName));
    }
    for (int i = 0; i < grantedMids.len(); i++) {
        Nation *m = grantedMids[i];
        if (!world->IsAllied(player->ID, m->ID)) {
            world->AdjustRelation(player->ID, m->ID, 3);
        }
        if (!seq(m->ID, targetID) && !world->AtWar(m->ID, targetID)) {
            world->AdjustRelation(m->ID, targetID, -8);
        }
    }

    StrList pathNodes = route.Path.clone();
    if (pathNodes.len() < 2) {
        pathNodes = strList(player->ID, actualTargetID, (Str)0);
    }
    Str cmdName = PickCampaignCommander(world, player);
    Int cavCommit, chCommit;
    attachMountedToCampaign(world, player, objective, troops, avail, &cavCommit, &chCommit);
    // Go: camp := &Campaign{...}.
    // PORT-NOTE: the strings a campaign holds must last, so realm ids are stored as the realms'
    // canonical ids (nationKey) and text made or passed in at run time is kept (keep).
    Campaign *camp = world->allocCampaign();
    camp->ID = keep(sfmt("C%ld", world->NextCampaignNum));
    camp->AttackerID = player->ID;
    camp->DefenderID = nationKey(actualTargetID);
    camp->Objective = keep(objective);
    camp->TroopsCommitted = troops;
    camp->CavalryCommitted = cavCommit;
    camp->ChariotsCommitted = chCommit;
    camp->FleetCommitted = fleet;
    camp->DistanceYears = route.Distance;
    camp->MarchYearsLeft = imax(0, route.Distance - 1);
    camp->Terrain = keep(route.Terrain);
    camp->Frontier = byFrontier;
    camp->GeneralName = keep(cmdName);
    camp->RulerPresent = rulerGoesWithArmy;
    camp->SupplyLevel = 100.0;
    camp->SupplyMode = "depot";
    for (int i = 0; i < pathNodes.len(); i++) {
        camp->TransitPath.push(nationKey(pathNodes[i]));
    }
    world->NextCampaignNum++;
    world->Campaigns.push(camp);

    Int homeTroops = imax(0, avail - troops);
    Int homeShips = imax(0, availFleet - fleet);
    Str allySuffix = "";
    if (allyMsgs.len() > 0) {
        allySuffix = scat(" ", sjoin(allyMsgs, " "));
    }
    StrList mountedParts;
    if (cavCommit > 0) {
        mountedParts.push(sfmt("%s fast horsemen", FormatComma(cavCommit)));
    }
    if (chCommit > 0) {
        mountedParts.push(sfmt("%ld %s", chCommit, Pluralize(chCommit, "war-chariot", "war-chariots")));
    }
    Str mountedNote = "";
    if (mountedParts.len() > 0) {
        mountedNote = scat(" with ", sjoin(mountedParts, " and "));
    }
    Str garrisonNote = sfmt(" (Leaving %s troops and %ld %s to guard home.)", FormatComma(homeTroops), homeShips, Pluralize(homeShips, "ship", "ships"));
    if (camp->MarchYearsLeft > 0) {
        garrisonNote = scat(garrisonNote, sfmt(" %s is a year's march away: the host will spend this year upon the road, join battle no sooner than next spring, and require another full year for the march home.", target->ShortName));
    }

    if (rulerGoesWithArmy) {
        player->RulerLocation = camp->ID;
        return OkMsg(true, sfmt(
            "You take personal command of %s troops%s marching on %s (%s).%s%s If the campaign stretches into next year, %s will govern %s!%s",
            FormatComma(troops), mountedNote, target->ShortName, FormatObjective(objective), transitNote, garrisonNote,
            player->Deputy.Titled(), player->Capital, allySuffix));
    }
    return OkMsg(true, sfmt(
        "%s departs with %s troops%s toward %s (%s).%s%s You remain in %s.%s",
        cmdName, FormatComma(troops), mountedNote, target->ShortName, FormatObjective(objective),
        transitNote, garrisonNote, player->Capital, allySuffix));
}
