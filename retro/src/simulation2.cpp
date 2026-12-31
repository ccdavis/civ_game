// simulation2.cpp - the second half of the translation of internal/game/simulation.go: peace,
// prisoner exchange, diplomacy, and SimulateYear. (The Go file is one; its translation is two
// because of the 16-bit build, set aside on the git branch retro-dos16, where a file's code
// had to fit in 64K.)
#include "api.h"

// ---------------------------------------------------------------------------
// Diplomacy & Prisoner Exchange
// ---------------------------------------------------------------------------

// PeaceEvaluation summarizes peace willingness factors, required indemnity, and victor demands. (types.h)

PeaceEvaluation EvaluatePeaceWillingness(WorldState *world, Str playerID, Str targetID, real indemnity) {
    Nation *player = world->Nations.get(playerID);
    Nation *target = world->Nations.get(targetID);
    Int rel = world->Relations.get(playerID, targetID);

    real militaryFactor = (real)(player->StandingTroops - target->StandingTroops) / 350.0;
    real lowGrainBonus = 0.0;
    if (target->GrainStores < 25.0) {
        lowGrainBonus = 10.0;
    }
    // A realm whose attacks on the player keep failing is readier to give the war up.
    real lessonBonus = 0.0;
    Int failed = target->FailedAttacksOn(playerID);
    if (failed >= ChastenedAfter) {
        lessonBonus = (real)imin(failed, 6) * 4.0;
    }
    real exhaustionFactor = (real)target->Greer.CollapseStage * 10.0 + (65.0 - target->Stability) * 0.7 + lowGrainBonus + lessonBonus;
    real prestigeFactor = (player->Prestige - target->Prestige) * 0.25;
    real relationFactor = (real)rel * 0.25;
    real indemnityBonus = indemnity * 0.22;

    real whiteScore = militaryFactor + exhaustionFactor + prestigeFactor + relationFactor;
    real totalScore = whiteScore + indemnityBonus;

    StrList reasons;
    if (militaryFactor < -3.0) {
        reasons.push(sfmt("stronger enemy army (%s vs %s)", FormatComma(target->StandingTroops), FormatComma(player->StandingTroops)));
    }
    if (relationFactor < -4.0) {
        reasons.push(sfmt("bitter wartime relations (%+ld)", rel));
    }
    if (exhaustionFactor < -2.0) {
        reasons.push(sfmt("high enemy stability (%.0f) and low war exhaustion", target->Stability));
    }
    if (prestigeFactor < -4.0) {
        reasons.push("higher enemy prestige");
    }

    real requiredIndemnity = 0.0;
    if (whiteScore < 0.0) {
        requiredIndemnity = fmin2(400.0, goRound(fmax2(60.0, (-whiteScore + 3.0) * 5.0)));
    }

    real demandIndemnity = 0.0;
    real demandTribute = 0.0;
    if (whiteScore >= 12.0) {
        demandIndemnity = goRound(fmin2(target->Treasury * 0.50, fmax2(45.0, whiteScore * 2.2)));
        if (whiteScore >= 30.0) {
            demandTribute = goRound(fmax2(20.0, 15.0 + (real)target->Provinces * 5.0));
        }
    }

    PeaceEvaluation pe;
    pe.Score = RoundTo(totalScore, 1);
    pe.WhiteScore = RoundTo(whiteScore, 1);
    pe.MilitaryFactor = RoundTo(militaryFactor, 1);
    pe.ExhaustionFactor = RoundTo(exhaustionFactor, 1);
    pe.PrestigeFactor = RoundTo(prestigeFactor, 1);
    pe.RelationFactor = RoundTo(relationFactor, 1);
    pe.IndemnityBonus = RoundTo(indemnityBonus, 1);
    pe.RequiredIndemnity = requiredIndemnity;
    pe.DemandIndemnity = demandIndemnity;
    pe.DemandTribute = demandTribute;
    pe.Reasons = reasons;
    return pe;
}

// PrisonerExchangeModeMeta describes one prisoner exchange proposal mode. (types.h)

// SoldierRansomCoin: coin per captured soldier (80 per 1,000); CivilianRansomCoin: coin per 1,000
// raided civilians (0.012 per person); PriestRansomCoin: premium coin per captured priest (~80x a
// soldier's rate!). (consts.h)

const Str PrisonerExchangeOrder[] = {
    "equal_military",
    "equal_civilian",
    "all_military",
    "all_civilian",
    "all_both",
    "ransom_to_them",
    "ransom_priests_from_them",
};
const int PrisonerExchangeOrder_COUNT = 7;

// PORT-NOTE: the Go map PrisonerExchangeModes is a table filled on first use (the struct has a
// constructor); slot PRISONER_EXCHANGE_MODE_COUNT stays zero-valued and answers an unknown id.
enum { PRISONER_EXCHANGE_MODE_COUNT = 7 };
// PORT-NOTE: a RawArr, not an array (see RawArr in core.h): each entry is given its zero value
// before it is filled.
static RawArr<PrisonerExchangeModeMeta, PRISONER_EXCHANGE_MODE_COUNT + 1> prisonerExchangeModeTable;
static bool prisonerExchangeModesReady = false;

LOCAL void prisonerExchangeModeRow(int i, Str id, Str name, Str desc) {
    prisonerExchangeModeTable[i] = PrisonerExchangeModeMeta();
    prisonerExchangeModeTable[i].ID = id;
    prisonerExchangeModeTable[i].Name = name;
    prisonerExchangeModeTable[i].Desc = desc;
}

LOCAL int prisonerExchangeModeIndex(Str id) {
    if (!prisonerExchangeModesReady) {
        prisonerExchangeModeRow(0, "equal_military",
                                "Equal-Number Military Exchange",
                                "Exchange captured soldiers man for man, a custom honored even while war continues.");
        prisonerExchangeModeRow(1, "equal_civilian",
                                "Equal-Number Civilian Exchange",
                                "Exchange an equal number of captive townsfolk and villagers from each side.");
        prisonerExchangeModeRow(2, "all_military",
                                "All-for-All Military Exchange",
                                "Both realms release every captured soldier they hold.");
        prisonerExchangeModeRow(3, "all_civilian",
                                "All-for-All Civilian Exchange",
                                "Both realms release every captive civilian taken in border raids.");
        prisonerExchangeModeRow(4, "all_both",
                                "All-for-All Exchange (Soldiers, Civilians & Priests)",
                                "Both realms restore all captured soldiers, raided civilians, and temple priests together.");
        prisonerExchangeModeRow(5, "ransom_to_them",
                                "Ransom Captives for Coin",
                                "Release their captive soldiers, civilians, and priests upon payment of ransom.");
        prisonerExchangeModeRow(6, "ransom_priests_from_them",
                                "Pay Ransom to Recover Your Captured Priests",
                                "Redeem your captive temple priests with silver and appease the priesthood at home.");
        prisonerExchangeModesReady = true;
    }
    for (int i = 0; i < PRISONER_EXCHANGE_MODE_COUNT; i++) {
        if (seq(prisonerExchangeModeTable[i].ID, id)) {
            return i;
        }
    }
    return -1;
}

const PrisonerExchangeModeMeta &PrisonerExchangeModes(Str id) {
    int i = prisonerExchangeModeIndex(id);
    if (i < 0) {
        return prisonerExchangeModeTable[PRISONER_EXCHANGE_MODE_COUNT];
    }
    return prisonerExchangeModeTable[i];
}

bool HasPrisonerExchangeMode(Str id) { return prisonerExchangeModeIndex(id) >= 0; }

// PrisonerExchangeEval summarizes whether an exchange is possible and accepted. (types.h)

PrisonerExchangeEval EvaluatePrisonerExchange(WorldState *world, Str playerID, Str targetID, Str mode) {
    Nation *player = world->Nations.get(playerID);
    Nation *target = world->Nations.get(targetID);
    Int pHoldsMil = world->GetMilitaryPrisoners(playerID, targetID);
    Int tHoldsMil = world->GetMilitaryPrisoners(targetID, playerID);
    real pHoldsCiv = world->GetCivilianCaptives(playerID, targetID);
    real tHoldsCiv = world->GetCivilianCaptives(targetID, playerID);
    Int pHoldsPriests = world->GetCapturedPriests(playerID, targetID);
    Int tHoldsPriests = world->GetCapturedPriests(targetID, playerID);

    if (seq(mode, "ransom_priests_from_them")) {
        if (tHoldsPriests <= 0) {
            PrisonerExchangeEval e;
            e.Possible = false;
            e.Accepted = false;
            e.Reason = "they hold none of your temple priests";
            return e;
        }
        real rate = PriestRansomCoin;
        if (world->AtWar(playerID, targetID)) {
            rate = 7.5;
        }
        real fullCost = RoundTo((real)tHoldsPriests * rate, 1);
        if (player->Treasury < rate) {
            PrisonerExchangeEval e;
            e.Possible = false;
            e.Accepted = false;
            e.Reason = sfmt("need at least %.1f %s to ransom a priest", rate, player->CurrencyName);
            return e;
        }
        Int canBuy = imin(tHoldsPriests, realToInt(goFloor(player->Treasury / rate)));
        real cost = RoundTo(fmin2(fullCost, (real)canBuy * rate), 1);
        PrisonerExchangeEval e;
        e.Possible = true;
        e.Accepted = true;
        e.PriestsToPlayer = canBuy;
        e.PlayerPaysCoin = cost;
        e.Reason = "eager to collect a rich ransom for temple priests";
        return e;
    }

    if (seq(mode, "ransom_to_them")) {
        if (pHoldsMil == 0 && pHoldsCiv <= 0.01 && pHoldsPriests == 0) {
            PrisonerExchangeEval e;
            e.Possible = false;
            e.Accepted = false;
            e.Reason = "you hold no captives of theirs to ransom";
            return e;
        }
        real fullValue = (real)pHoldsMil * SoldierRansomCoin + pHoldsCiv * CivilianRansomCoin + (real)pHoldsPriests * PriestRansomCoin;
        real affordable = target->Treasury * 0.70;
        if (pHoldsPriests > 0) {
            // Temples help chip in from TempleWealth to ransom their own priests!
            affordable += target->Religion.TempleWealth * 0.60;
        }
        if (affordable < 6.0 || fullValue < 1.0) {
            PrisonerExchangeEval e;
            e.Possible = false;
            e.Accepted = false;
            e.Reason = "their treasury and temples cannot afford a ransom";
            return e;
        }
        real frac = fmin2(1.0, affordable / fullValue);
        Int milRel = realToInt(goRound((real)pHoldsMil * frac));
        if (pHoldsMil > 0 && milRel == 0 && pHoldsPriests == 0) {
            milRel = imin(pHoldsMil, imax(1, realToInt(affordable / SoldierRansomCoin)));
        }
        real civRel = RoundTo(pHoldsCiv * frac, 2);
        Int priestRel = realToInt(goRound((real)pHoldsPriests * frac));
        if (pHoldsPriests > 0 && priestRel == 0 && affordable >= PriestRansomCoin) {
            priestRel = imin(pHoldsPriests, imax(1, realToInt(affordable / PriestRansomCoin)));
        }
        real ransomCoin = RoundTo(fmin2(fullValue, affordable), 1);
        if (ransomCoin < 1.0) {
            PrisonerExchangeEval e;
            e.Possible = false;
            e.Accepted = false;
            e.Reason = "captive ransom value is negligible";
            return e;
        }
        // Target readily ransoms captives at peace, whenever priests are held, or during war if pressed
        Int rel = world->Relations.get(playerID, targetID);
        bool accepted = !world->AtWar(playerID, targetID) || pHoldsPriests > 0 || target->StandingTroops < 5000 || pHoldsMil >= 500 || rel >= -70;
        Str reason = "willing to pay coin to bring their people home";
        if (pHoldsPriests > 0) {
            reason = "temples and rulers will pay a high ransom to recover captured priests";
        }
        if (!accepted) {
            reason = "refuses to enrich an active wartime foe right now";
        }
        PrisonerExchangeEval e;
        e.Possible = true;
        e.Accepted = accepted;
        e.MilToTarget = milRel;
        e.CivToTarget = civRel;
        e.PriestsToTarget = priestRel;
        e.RansomCoin = ransomCoin;
        e.Reason = reason;
        return e;
    }

    Int milToPlayer = 0, milToTarget = 0, priestsToPlayer = 0, priestsToTarget = 0;
    real civToPlayer = 0, civToTarget = 0;

    if (seq(mode, "equal_military")) {
        Int swap = imin(pHoldsMil, tHoldsMil);
        milToPlayer = swap;
        milToTarget = swap;
    } else if (seq(mode, "equal_civilian")) {
        real swapC = RoundTo(fmin2(pHoldsCiv, tHoldsCiv), 2);
        civToPlayer = swapC;
        civToTarget = swapC;
    } else if (seq(mode, "all_military")) {
        milToPlayer = tHoldsMil;
        milToTarget = pHoldsMil;
    } else if (seq(mode, "all_civilian")) {
        civToPlayer = RoundTo(tHoldsCiv, 2);
        civToTarget = RoundTo(pHoldsCiv, 2);
    } else if (seq(mode, "all_both")) {
        milToPlayer = tHoldsMil;
        milToTarget = pHoldsMil;
        civToPlayer = RoundTo(tHoldsCiv, 2);
        civToTarget = RoundTo(pHoldsCiv, 2);
        priestsToPlayer = tHoldsPriests;
        priestsToTarget = pHoldsPriests;
    }

    if ((milToPlayer + milToTarget + priestsToPlayer + priestsToTarget) == 0 && (civToPlayer + civToTarget) <= 0.01) {
        PrisonerExchangeEval e;
        e.Possible = false;
        e.Accepted = false;
        e.Reason = "no eligible prisoners held for this exchange type";
        return e;
    }

    Int rel = world->Relations.get(playerID, targetID);
    real targetGain = (real)milToTarget / 500.0 + civToTarget + (real)priestsToTarget * 0.35;
    real targetGive = (real)milToPlayer / 500.0 + civToPlayer + (real)priestsToPlayer * 0.35;

    bool accepted = false;
    Str reason = "";
    if (seq(mode, "equal_military") || seq(mode, "equal_civilian")) {
        accepted = true;
        reason = "equal 1-for-1 exchange";
    } else if (targetGive <= 0.001 || targetGain >= targetGive * 0.85) {
        accepted = true;
        reason = "favorable or balanced exchange";
    } else {
        real gap = targetGive - targetGain;
        real score = (real)rel * 0.45 + (real)(target->Friendliness - 5) * 3.0 - gap * 18.0;
        if (target->StandingTroops < 3000 && milToTarget > 0) {
            score += 12.0;
        }
        if (priestsToTarget > 0) {
            score += (real)priestsToTarget * 2.5;
        }
        if (target->Greer.CollapseStage >= 2) {
            score += 10.0;
        }
        if (world->AtWar(playerID, targetID)) {
            score -= 12.0;
        }
        accepted = score >= 0.0;
        if (accepted) {
            reason = "diplomatic goodwill bridged the gap";
        } else {
            reason = "they hold far more of your captives than you hold of theirs";
        }
    }

    PrisonerExchangeEval e;
    e.Possible = true;
    e.Accepted = accepted;
    e.MilToPlayer = milToPlayer;
    e.MilToTarget = milToTarget;
    e.CivToPlayer = civToPlayer;
    e.CivToTarget = civToTarget;
    e.PriestsToPlayer = priestsToPlayer;
    e.PriestsToTarget = priestsToTarget;
    e.Reason = reason;
    return e;
}

// PORT-NOTE: the closure formatMilReturn of PrisonerExchangeAction; it captured nothing.
LOCAL Str PrisonerExchangeAction_formatMilReturn(Int total, Int toArm, Int toCiv) {
    if (toCiv > 0) {
        return sfmt("%s soldiers (%s to ranks, %s demobilized as civilians)", FormatComma(total), FormatComma(toArm), FormatComma(toCiv));
    }
    return sfmt("%s soldiers", FormatComma(total));
}

OkMsg PrisonerExchangeAction(WorldState *world, Str targetID, Str mode, RNG *rng) {
    (void)rng;
    Nation *player = world->Nations.get(world->PlayerID);
    Nation *target = world->Nations.get(targetID);
    if (target == 0 || !target->Alive) {
        if (target != 0) {
            return OkMsg(false, sfmt("%s is no longer active.", target->ShortName));
        }
        return OkMsg(false, "Target not found.");
    }
    bool ok = HasPrisonerExchangeMode(mode);
    if (!ok) {
        return OkMsg(false, "Unknown prisoner exchange mode.");
    }
    const PrisonerExchangeModeMeta &meta = PrisonerExchangeModes(mode);

    Str exchKey = scat("exchange:", targetID);
    if (simTurnActionUsed(world, exchKey)) {
        return OkMsg(false, sfmt("You have already negotiated a prisoner exchange with %s this year.", target->ShortName));
    }

    PrisonerExchangeEval info = EvaluatePrisonerExchange(world, player->ID, targetID, mode);
    if (!info.Possible) {
        return OkMsg(false, sfmt("Cannot propose %s: %s.", meta.Name, info.Reason));
    }
    if (!info.Accepted) {
        return OkMsg(false, sfmt(
                                "%s declined the %s (%s). Consider an equal-number exchange or offering both military and civilian captives together.",
                                target->ShortName, meta.Name, info.Reason));
    }

    world->TurnActionsUsed.push(keep(exchKey));

    if (seq(mode, "ransom_priests_from_them")) {
        real paid = fmin2(player->Treasury, info.PlayerPaysCoin);
        player->Treasury -= paid;
        target->Treasury += paid;
        Int relPriests = world->ReleaseCapturedPriests(targetID, player->ID, info.PriestsToPlayer);
        world->AdjustRelation(player->ID, targetID, 4);
        Str summary = sfmt(
            "PRIESTS RANSOMED HOME! Paid %.0f %s to %s to recover %ld %s (%s rejoiced; Priesthood Satisfaction now %.0f, relations +4).",
            paid, player->CurrencyName, target->ShortName, relPriests, Pluralize(relPriests, "priest", "priests"),
            thePriesthood(player->Religion.PriesthoodName), player->Religion.PriesthoodSatisfaction);
        world->Chronicle.push(sfmt("Year %ld: %s", world->Year, summary));
        return OkMsg(true, summary);
    }

    if (seq(mode, "ransom_to_them")) {
        // Target pays from Treasury first, with its temples contributing TempleWealth for captured priests
        real paidFromTreasury = fmin2(target->Treasury, info.RansomCoin);
        real remNeed = fmax2(0.0, info.RansomCoin - paidFromTreasury);
        real paidFromTemples = 0.0;
        if (remNeed > 0.01 && info.PriestsToTarget > 0) {
            paidFromTemples = fmin2(target->Religion.TempleWealth, remNeed);
            target->Religion.TempleWealth -= paidFromTemples;
        }
        target->Treasury -= paidFromTreasury;
        real paid = RoundTo(paidFromTreasury + paidFromTemples, 1);
        player->Treasury += paid;

        Int relMil = 0, relArm = 0, relCivFromMil = 0;
        if (info.MilToTarget > 0) {
            world->ReleaseMilitaryPrisonersDetailed(player->ID, targetID, info.MilToTarget, &relMil, &relArm, &relCivFromMil);
        }
        real relCiv = 0.0;
        if (info.CivToTarget > 0) {
            relCiv = world->ReleaseCivilianCaptives(player->ID, targetID, info.CivToTarget);
        }
        Int relPriests = 0;
        if (info.PriestsToTarget > 0) {
            relPriests = world->ReleaseCapturedPriests(player->ID, targetID, info.PriestsToTarget);
        }
        world->AdjustRelation(player->ID, targetID, 5);
        StrList relParts;
        if (relMil > 0) {
            if (relCivFromMil > 0) {
                relParts.push(sfmt("%s soldiers (%s to ranks, %s demobilized as civilians)",
                                   FormatComma(relMil), FormatComma(relArm), FormatComma(relCivFromMil)));
            } else {
                relParts.push(sfmt("%s soldiers", FormatComma(relMil)));
            }
        }
        if (relCiv > 0) {
            relParts.push(sfmt("%.1fk civilians", relCiv));
        }
        if (relPriests > 0) {
            relParts.push(sfmt("%ld %s", relPriests, Pluralize(relPriests, "priest", "priests")));
        }
        Str summary = sfmt(
            "CAPTIVES RANSOMED! %s paid %.0f %s to recover %s (relations +5).",
            target->ShortName, paid, player->CurrencyName, sjoin(relParts, " and "));
        world->Chronicle.push(sfmt("Year %ld: %s", world->Year, summary));
        return OkMsg(true, summary);
    }

    bool allMil = seq(mode, "all_military") || seq(mode, "all_both");
    bool allCiv = seq(mode, "all_civilian") || seq(mode, "all_both");

    Int gotMil = 0, gotArm = 0, gotCivFromMil = 0;
    if (info.MilToPlayer > 0) {
        Int cnt = info.MilToPlayer;
        if (allMil) {
            cnt = -1;
        }
        world->ReleaseMilitaryPrisonersDetailed(targetID, player->ID, cnt, &gotMil, &gotArm, &gotCivFromMil);
    }
    Int gaveMil = 0, gaveArm = 0, gaveCivFromMil = 0;
    if (info.MilToTarget > 0) {
        Int cnt = info.MilToTarget;
        if (allMil) {
            cnt = -1;
        }
        world->ReleaseMilitaryPrisonersDetailed(player->ID, targetID, cnt, &gaveMil, &gaveArm, &gaveCivFromMil);
    }
    real gotCiv = 0.0;
    if (info.CivToPlayer > 0) {
        real amt = info.CivToPlayer;
        if (allCiv) {
            amt = -1;
        }
        gotCiv = world->ReleaseCivilianCaptives(targetID, player->ID, amt);
    }
    real gaveCiv = 0.0;
    if (info.CivToTarget > 0) {
        real amt = info.CivToTarget;
        if (allCiv) {
            amt = -1;
        }
        gaveCiv = world->ReleaseCivilianCaptives(player->ID, targetID, amt);
    }
    Int gotPriests = 0;
    if (info.PriestsToPlayer > 0) {
        gotPriests = world->ReleaseCapturedPriests(targetID, player->ID, -1);
    }
    Int gavePriests = 0;
    if (info.PriestsToTarget > 0) {
        gavePriests = world->ReleaseCapturedPriests(player->ID, targetID, -1);
    }

    world->AdjustRelation(player->ID, targetID, 4);

    StrList gotParts, gaveParts;
    if (gotMil > 0) {
        gotParts.push(PrisonerExchangeAction_formatMilReturn(gotMil, gotArm, gotCivFromMil));
    }
    if (gotCiv > 0.0) {
        gotParts.push(sfmt("%.1fk civilians", gotCiv));
    }
    if (gotPriests > 0) {
        gotParts.push(sfmt("%ld %s", gotPriests, Pluralize(gotPriests, "priest", "priests")));
    }
    if (gaveMil > 0) {
        gaveParts.push(PrisonerExchangeAction_formatMilReturn(gaveMil, gaveArm, gaveCivFromMil));
    }
    if (gaveCiv > 0.0) {
        gaveParts.push(sfmt("%.1fk civilians", gaveCiv));
    }
    if (gavePriests > 0) {
        gaveParts.push(sfmt("%ld %s", gavePriests, Pluralize(gavePriests, "priest", "priests")));
    }

    Str gotStr = "none";
    if (gotParts.len() > 0) {
        gotStr = sjoin(gotParts, " and ");
    }
    Str gaveStr = "none";
    if (gaveParts.len() > 0) {
        gaveStr = sjoin(gaveParts, " and ");
    }
    Str summary = sfmt(
        "PRISONER EXCHANGE COMPLETE with %s! %s recovered %s; %s recovered %s (relations +4).",
        target->ShortName, player->ShortName, gotStr, target->ShortName, gaveStr);
    world->Chronicle.push(sfmt("Year %ld: %s", world->Year, summary));
    return OkMsg(true, summary);
}

Str concludePeace(WorldState *world, Nation *player, Nation *target) {
    world->RemoveWar(player->ID, target->ID);
    world->SetTruce(player->ID, target->ID, 4);
    world->endCampaignsBetween(player->ID, target->ID, 0);
    world->AdjustRelation(player->ID, target->ID, 15);

    ReturnedPrisoners returned = world->ReturnAllPrisonersBetween(player->ID, target->ID);
    StrList pParts, tParts;
    if (returned.MilToA > 0) {
        if (returned.MilToACiv > 0) {
            pParts.push(sfmt("%s soldiers (%s to ranks, %s as civilians)",
                             FormatComma(returned.MilToA), FormatComma(returned.MilToAArm), FormatComma(returned.MilToACiv)));
        } else {
            pParts.push(sfmt("%s soldiers", FormatComma(returned.MilToA)));
        }
    }
    if (returned.CivToA > 0.0) {
        pParts.push(sfmt("%.1fk civilians", returned.CivToA));
    }
    if (returned.PriestsToA > 0) {
        pParts.push(sfmt("%ld %s", returned.PriestsToA, Pluralize(returned.PriestsToA, "priest", "priests")));
    }
    if (returned.MilToB > 0) {
        if (returned.MilToBCiv > 0) {
            tParts.push(sfmt("%s soldiers (%s to ranks, %s as civilians)",
                             FormatComma(returned.MilToB), FormatComma(returned.MilToBArm), FormatComma(returned.MilToBCiv)));
        } else {
            tParts.push(sfmt("%s soldiers", FormatComma(returned.MilToB)));
        }
    }
    if (returned.CivToB > 0.0) {
        tParts.push(sfmt("%.1fk civilians", returned.CivToB));
    }
    if (returned.PriestsToB > 0) {
        tParts.push(sfmt("%ld %s", returned.PriestsToB, Pluralize(returned.PriestsToB, "priest", "priests")));
    }
    if (pParts.len() == 0 && tParts.len() == 0) {
        return "";
    }
    Str pStr = "none";
    if (pParts.len() > 0) {
        pStr = sjoin(pParts, " & ");
    }
    Str tStr = "none";
    if (tParts.len() > 0) {
        tStr = sjoin(tParts, " & ");
    }
    return sfmt(" All prisoners returned on both sides (%s recovered %s; %s recovered %s).",
                player->ShortName, pStr, target->ShortName, tStr);
}

OkMsg DiplomacyAction(WorldState *world, Str targetID, Str action, RNG *rng) {
    Nation *player = world->Nations.get(world->PlayerID);
    Nation *target = world->Nations.get(targetID);
    if (target == 0 || !target->Alive) {
        if (target != 0) {
            return OkMsg(false, sfmt("%s is no longer active.", target->ShortName));
        }
        return OkMsg(false, "Target not found.");
    }

    Int rel = world->Relations.get(player->ID, targetID);

    if (seq(action, "gift")) {
        Str giftKey = scat("gift:", targetID);
        if (simTurnActionUsed(world, giftKey)) {
            return OkMsg(false, sfmt("You have already sent diplomatic envoys with gifts to %s this year.", target->ShortName));
        }
        real cost = 40.0;
        if (player->Treasury < cost) {
            return OkMsg(false, sfmt("Need %.0f %s for diplomatic gifts.", cost, player->CurrencyName));
        }
        world->TurnActionsUsed.push(keep(giftKey));
        Int gain = 0;
        Int newRel = 0;
        SendGift(world, player, target, &gain, &newRel); // the same rule every realm's gifts follow
        if (world->AtWar(player->ID, targetID)) {
            return OkMsg(true, sfmt(
                                   "Wartime appeasement gifts delivered to %s (relations +%ld, now %+ld). Gifts alone only slowly soften open war; peace rests upon strength of arms, enemy exhaustion, or a War Indemnity.",
                                   target->Capital, gain, newRel));
        }
        return OkMsg(true, sfmt("Envoys bore rich gifts to %s (relations +%ld, now %+ld).", target->Capital, gain, newRel));

    } else if (seq(action, "trade")) {
        if (world->AtWar(player->ID, targetID)) {
            return OkMsg(false, "Cannot sign a trade pact while at war.");
        }
        if (world->HasTradePact(player->ID, targetID)) {
            return OkMsg(false, "A trade pact is already active.");
        }
        Int prestigeShift = realToInt(goRound((player->Prestige - 60.0) * 0.16));
        Int threshold = 12 - target->Friendliness - prestigeShift;
        if (seq(target->ID, "kratos")) {
            threshold += 10;
        }
        // One chance a year to win over a doubtful realm; asking again needs better relations.
        if (rel >= threshold || (firstAsking(world, scat("trade:", targetID)) && rng->Float64() < (real)(rel - threshold + 25) / 50.0)) {
            // PORT-NOTE: the pair is stored in the world, so targetID (which may be a temporary) is kept.
            world->TradePacts.push(MakePair(player->ID, keep(targetID)));
            world->AdjustRelation(player->ID, targetID, 10);
            EnvoyTradeReport tr = EvaluateTradeWith(world, player->ID, targetID);
            return OkMsg(true, sfmt("%s agreed to a Trade Pact! %s", target->Name, tr.Summary));
        }
        return OkMsg(false, sfmt("%s declined our commercial overture (relations: %+ld; consider sending gifts first).", target->ShortName, rel));

    } else if (seq(action, "cancel_trade")) {
        if (!world->HasTradePact(player->ID, targetID)) {
            return OkMsg(false, "No trade pact is currently in force with them.");
        }
        world->RemoveTradePact(player->ID, targetID);
        Int newRel = world->AdjustRelation(player->ID, targetID, -12);
        return OkMsg(true, sfmt("Ended our Trade Pact with %s (relations cooled to %+ld); bilateral grain and merchant convoys cease.", target->Name, newRel));

    } else if (seq(action, "alliance")) {
        if (world->AtWar(player->ID, targetID)) {
            return OkMsg(false, "Cannot ally while at war.");
        }
        if (world->IsAllied(player->ID, targetID)) {
            return OkMsg(false, "Already allied.");
        }
        Int prestigeShift = realToInt(goRound((player->Prestige - 60.0) * 0.16));
        Int reqRel = 35 - prestigeShift;
        if (rel + prestigeShift >= 35) {
            // PORT-NOTE: the pair is stored in the world, so targetID (which may be a temporary) is kept.
            world->Alliances.push(MakePair(player->ID, keep(targetID)));
            world->AdjustRelation(player->ID, targetID, 12);
            return OkMsg(true, sfmt("DEFENSIVE ALLIANCE FORGED with %s! Sworn mutual defense will give pause to common rivals and bring their spears to your aid if attacked.", target->Name));
        }
        return OkMsg(false, sfmt("%s does not yet trust us enough for a sworn alliance (need relations >= %ld, current %+ld).", target->ShortName, reqRel, rel));

    } else if (seq(action, "declare_war")) {
        if (world->AtWar(player->ID, targetID)) {
            return OkMsg(false, "Already at war!");
        }
        Int truceLeft = world->TruceYears(player->ID, targetID);
        if (truceLeft > 0) {
            return OkMsg(false, sfmt("Cannot declare war on %s: a Peace Truce holds for %ld more year(s).", target->ShortName, truceLeft));
        }
        world->RemoveTradePact(player->ID, targetID);
        if (world->IsAllied(player->ID, targetID)) {
            world->RemoveAlliance(player->ID, targetID);
            player->Prestige = Clamp(player->Prestige - 10.0, 0.0, 100.0);
        }
        Str tids[2];
        tids[0] = player->ID;
        tids[1] = targetID;
        for (int i = 0; i < 2; i++) {
            Str tid = tids[i];
            if (world->Tributes.has(tid)) {
                Tribute info = world->Tributes.get(tid);
                if (seq(info.Overlord, player->ID) || seq(info.Overlord, targetID)) {
                    world->Tributes.del(tid);
                }
            }
        }
        // PORT-NOTE: the pair is stored in the world, so targetID (which may be a temporary) is kept.
        world->Wars.push(MakePair(player->ID, keep(targetID)));
        Int newRel = world->SetRelation(player->ID, targetID, imin(-40, rel - 60));
        world->Chronicle.push(sfmt("Year %ld: %s declared war on %s.", world->Year, player->Name, target->Name));
        StrList allyMsgs = CallDefensiveAllies(world, player->ID, targetID);
        for (int i = 0; i < allyMsgs.len(); i++) {
            Str am = allyMsgs[i];
            world->Chronicle.push(sfmt("Year %ld: %s", world->Year, am));
        }
        Str allySuffix = "";
        if (allyMsgs.len() > 0) {
            allySuffix = scat(" ", sjoin(allyMsgs, " "));
        }
        return OkMsg(true, sfmt("War declared upon %s (relations plunged to %+ld)! You may now launch campaigns from the Military menu.%s",
                                target->Name, newRel, allySuffix));

    } else if (seq(action, "peace")) {
        if (!world->AtWar(player->ID, targetID)) {
            return OkMsg(false, "You are not at war with them.");
        }
        PeaceEvaluation info = EvaluatePeaceWillingness(world, player->ID, targetID, 0.0);
        real score = info.Score;
        bool accepted = score >= 0.0 || (score >= -8.0 && firstAsking(world, scat("peace:", targetID)) && rng->Float64() < (score + 10.0) / 25.0);
        if (accepted) {
            Str prisonerNote = concludePeace(world, player, target);
            world->Chronicle.push(sfmt(
                "Year %ld: Peace concluded between %s and %s (4-yr truce).%s",
                world->Year, player->ShortName, target->ShortName, prisonerNote));
            return OkMsg(true, sfmt("PEACE TREATY signed with %s (4-year truce)! Armies stand down.%s", target->Name, prisonerNote));
        }
        Str reasonStr = "they believe they can still win more";
        if (info.Reasons.len() > 0) {
            reasonStr = sjoin(info.Reasons, "; ");
        }
        Str indemnityHint = "";
        if (info.RequiredIndemnity > 0) {
            indemnityHint = sfmt(" Offering a War Indemnity of %.0f %s would secure peace.", info.RequiredIndemnity, player->CurrencyName);
        }
        return OkMsg(false, sfmt("%s rejected white peace (peace score %+.1f, need >= 0): %s.%s",
                                 target->ShortName, score, reasonStr, indemnityHint));

    } else if (seq(action, "peace_indemnity")) {
        if (!world->AtWar(player->ID, targetID)) {
            return OkMsg(false, "You are not at war with them.");
        }
        PeaceEvaluation info = EvaluatePeaceWillingness(world, player->ID, targetID, 0.0);
        real cost = fmax2(60.0, info.RequiredIndemnity);
        if (player->Treasury < cost) {
            return OkMsg(false, sfmt("%s demands %.0f %s in war indemnity to lay down arms (you have %.0f).",
                                     target->ShortName, cost, player->CurrencyName, player->Treasury));
        }
        player->Treasury -= cost;
        target->Treasury += cost;
        Str prisonerNote = concludePeace(world, player, target);
        world->Chronicle.push(sfmt(
            "Year %ld: %s paid %.0f %s war indemnity for peace with %s (4-yr truce).%s",
            world->Year, player->ShortName, cost, player->CurrencyName, target->ShortName, prisonerNote));
        return OkMsg(true, sfmt("PEACE BOUGHT WITH INDEMNITY! Paid %.0f %s to %s (4-year truce); armies stand down.%s",
                                cost, player->CurrencyName, target->Name, prisonerNote));

    } else if (seq(action, "peace_demand")) {
        if (!world->AtWar(player->ID, targetID)) {
            return OkMsg(false, "You are not at war with them.");
        }
        PeaceEvaluation info = EvaluatePeaceWillingness(world, player->ID, targetID, 0.0);
        if (info.WhiteScore < 12.0) {
            return OkMsg(false, sfmt("%s is not beaten enough to accept victor's terms (peace score %+.1f, need >= +12.0).", target->ShortName, info.WhiteScore));
        }
        bool accepted = info.WhiteScore >= 18.0 || (firstAsking(world, scat("peace_demand:", targetID)) && rng->Float64() < (info.WhiteScore - 8.0) / 14.0);
        if (!accepted) {
            return OkMsg(false, sfmt("%s defied your peace demands (peace score %+.1f); press another campaign or settle for white peace.", target->ShortName, info.WhiteScore));
        }
        real paid = fmin2(target->Treasury, info.DemandIndemnity);
        target->Treasury -= paid;
        player->Treasury += paid;
        player->Prestige = Clamp(player->Prestige + 6.0, 0.0, 100.0);
        StrList termParts;
        if (paid > 0) {
            termParts.push(sfmt("%.0f %s war indemnity", paid, player->CurrencyName));
        }
        if (info.DemandTribute > 0) {
            Tribute tribute;
            tribute.Overlord = player->ID;
            tribute.Amount = info.DemandTribute;
            world->Tributes.set(target->ID, tribute);
            termParts.push(sfmt("%.0f/yr tribute", info.DemandTribute));
        }
        Str termStr = "submission";
        if (termParts.len() > 0) {
            termStr = sjoin(termParts, " and ");
        }
        Str prisonerNote = concludePeace(world, player, target);
        world->Chronicle.push(sfmt(
            "Year %ld: %s forced peace terms upon %s (%s; 4-yr truce).%s",
            world->Year, player->ShortName, target->ShortName, termStr, prisonerNote));
        return OkMsg(true, sfmt("VICTOR'S PEACE IMPOSED! %s yielded %s (4-year truce); armies stand down.%s",
                                target->Name, termStr, prisonerNote));
    }

    return OkMsg(false, "Unknown diplomatic action.");
}

// ---------------------------------------------------------------------------
// Full Annual Turn Simulation
// ---------------------------------------------------------------------------

// firstAsking reports whether a request that may be granted by chance is being made for the first
// time this year, and notes that it has been.
bool firstAsking(WorldState *world, Str request) {
    if (simTurnActionUsed(world, request)) {
        return false;
    }
    world->TurnActionsUsed.push(keep(request));
    return true;
}

// PORT-NOTE: Go's variadic containsAny(s, keywords...) is written at its call sites as the
// 0-terminated containsAny(s, "A", "B", (Str)0) of core.h; this overload is the same test over
// a list.
bool containsAny(Str s, StrList keywords) {
    for (int i = 0; i < keywords.len(); i++) {
        Str k = keywords[i];
        if (scontains(s, k)) {
            return true;
        }
    }
    return false;
}

// PORT-NOTE: rolledWeather is a local type of SimulateYear in Go; it is at file scope here
// because it is the value type of a NationMap.
struct rolledWeather {
    Str name;
    real mult;
    Str note;

    rolledWeather() : name(""), mult(0), note("") {}
};

// SimulateYear advances the entire world by 1 year.
// PORT-NOTE: g_traceHook is a test aid that the Go game does not have. When set, it is called
// with the world at each stage of the year, so that a test can save the world there and two
// builds of the port can be compared stage by stage.
void (*g_traceHook)(WorldState *world, Str where) = 0;
#define TRACE(world, where) \
    do { \
        if (g_traceHook) g_traceHook(world, where); \
    } while (0)

YearSummary SimulateYear(WorldState *world, SimulateOptions opts) {
    // PORT-NOTE: frees campaign pool slots; safe only here, between years.
    world->sweepCampaigns();
    RNG rngStore(world->RNGSeed + (i64)world->Year * 7919);
    RNG *rng = &rngStore;
    YearSummary summary;
    summary.Year = world->Year;
    Nation *player = world->Nations.get(world->PlayerID);
    bool wasReturningAtStart = seq(player->RulerLocation, "returning");
    List<Campaign *> campaignsAtStart = world->Campaigns.toList();
    {
        StrList ids = world->OrderedNationIDs();
        for (int i = 0; i < ids.len(); i++) {
            Nation *n = world->Nations.get(ids[i]);
            n->BattleDeathsThisYearK = 0.0;
            n->Greer.LastCapital = n->Greer.Capital;
            n->Greer.Peak = fmax2(n->Greer.Peak, n->Greer.Capital);
        }
    }

    // 1. Deputy turn if ruler is away
    if (!seq(player->RulerLocation, "capital") && !opts.DeputyAlreadyRan) {
        summary.DeputyReport = RunDeputyCapitalTurn(player, world, rng);
    }

    TRACE(world, "1 deputy");
    // 2. Climate cycle
    Str climateMsg = AdvanceClimate(world, rng);
    if (!sempty(climateMsg)) {
        summary.ClimateAnnouncement = climateMsg;
        world->Chronicle.push(sfmt("Year %ld: %s", world->Year, climateMsg));
    }

    TRACE(world, "2 climate");
    // 3. AI policies & diplomacy/campaigns
#if defined(KALYRIA_COMPACT)
    {
        // Precompute world trade once so all 6 AI nations share it instead of recomputing ~24 times.
        NationMap<real> unitWeather;
        unitWeather.make();
        world->PrepareAnnualTrade(unitWeather);
    }
#endif
    // PORT-NOTE: Go's AliveNations() is an iterator that fixes the order of realms when the loop
    // starts but tests Alive only as it reaches each realm. The loops over it in this function
    // therefore walk OrderedNationIDs() and test Alive in the loop, rather than taking the list
    // of AliveNationIDs() beforehand, so a realm that falls while the loop runs is skipped as in Go.
    {
        StrList ids = world->OrderedNationIDs();
        for (int i = 0; i < ids.len(); i++) {
            Str nid = ids[i];
            Nation *nation = world->Nations.get(nid);
            if (!nation->Alive) continue;
            if (!seq(nid, world->PlayerID)) {
                // PORT-NOTE: here and at the other TmpCarry below, the temporaries a step
                // made are freed as soon as its notes are in hand, so that a year's worth
                // does not pile up: a 386SX may have only 2 MB.
                StrList news;
                {
                    TmpCarry carry;
                    news = carry.out(RunAIDomesticPolicy(nation, world, rng));
                }
                summary.WorldNews.append(news);
            }
        }
    }
#if defined(KALYRIA_COMPACT)
    world->ClearAnnualTrade();
#endif
    StrList diploNotes;
    {
        TmpCarry carry;
        diploNotes = carry.out(RunAIDiplomacyAndCampaigns(world, rng, opts.TransitPrompt, opts.EnvoyPrompt));
    }
    for (int i = 0; i < diploNotes.len(); i++) {
        Str note = diploNotes[i];
        bool mentionsPlayer = scontains(note, player->Name) || scontains(note, player->ShortName);
        if (mentionsPlayer && containsAny(note,
                                          "WAR DECLARED", "SURPRISE ATTACK", "ALLIANCE HONORED", "ALLIANCE BROKEN", "ALLIANCE UNDERMINED",
                                          "PASSAGE GRANTED", "PASSAGE DENIED", "PASSAGE BLOCKED", "PASSAGE FORCED", "secured passage", "dispatched", "sued for peace",
                                          "ENVOYS:", "SABOTAGE:", "MISSION:", "over the plot",
                                          (Str)0)) {
            summary.PlayerNotes.push(note);
            if (containsAny(note,
                            "WAR DECLARED", "SURPRISE ATTACK", "ALLIANCE HONORED", "ALLIANCE BROKEN", "ALLIANCE UNDERMINED", "PASSAGE FORCED", "sued for peace",
                            "SABOTAGE:", "MISSION:", "swore a defensive alliance", "signed a trade pact", "ceased paying tribute",
                            (Str)0)) {
                world->Chronicle.push(sfmt("Year %ld: %s", world->Year, note));
            }
        } else {
            summary.WorldNews.push(note);
        }
    }

    TRACE(world, "3 ai");
    // 3b. Roll regional weather before the campaigning season so battles and harvests share the same sky.
    // Uses its own deterministic dice (like campaignSickness) so weather stays repeatable without disturbing diplomacy/events.
    RNG weatherRNGStore(world->RNGSeed + (i64)world->Year * 9973 + 31);
    RNG *weatherRNG = &weatherRNGStore;
    NationMap<rolledWeather> yearWeather;
    yearWeather.make();
    {
        StrList ids = world->OrderedNationIDs();
        for (int i = 0; i < ids.len(); i++) {
            Str nid = ids[i];
            Nation *nation = world->Nations.get(nid);
            if (!nation->Alive) continue;
            Str wName = "";
            real wMult = 0;
            Str wNote = "";
            RollRegionalWeather(nation, world, weatherRNG, &wName, &wMult, &wNote);
            rolledWeather rw;
            rw.name = wName;
            rw.mult = wMult;
            rw.note = wNote;
            yearWeather.set(nid, rw);
        }
    }

    TRACE(world, "3b weather");
    // 4. Resolve Battles for all active campaigns (including Meeting Engagements when opposing armies cross paths)
    // Order of the year: armies sent at the spring council have already left. Every battle of the
    // season is then fought with whoever is where they were when the season began. An army whose
    // campaign ends this year spends the rest of it marching home and defends nothing until next year.
    StrList supNotes, supNews;
    world->updateCampaignSupplies(rng, &supNotes, &supNews);
    summary.PlayerNotes.append(supNotes);
    summary.WorldNews.append(supNews);
    StrList sick, sickNews;
    world->campaignSickness(&sick, &sickNews);
    summary.PlayerNotes.append(sick);
    summary.WorldNews.append(sickNews);
    world->BeginCampaignSeason();
    List<CampaignBattlePair> battlePairs = BuildBattleEventsWithInterceptions(world, rng);
    bool rulerBusyThisSeason = !seq(player->RulerLocation, "capital");
    for (int pi = 0; pi < battlePairs.len(); pi++) {
        const CampaignBattlePair &pair = battlePairs[pi];
        Campaign *camp = pair.Camp;
        Campaign *counterCamp = pair.CounterCampaign;
        BattleEvent ev = pair.Event;
        if (!world->Campaigns.contains(camp) || !world->AtWar(camp->AttackerID, camp->DefenderID)) {
            continue;
        }
        if (counterCamp != 0 && (!world->Campaigns.contains(counterCamp) || !world->AtWar(counterCamp->AttackerID, counterCamp->DefenderID))) {
            continue;
        }
        // Refresh live troop/militia/fleet counts in case an earlier battle this season already caused losses
        RefreshBattleEventForces(world, camp, counterCamp, &ev);
        {
            bool ok = yearWeather.has(camp->DefenderID);
            rolledWeather rw = yearWeather.get(camp->DefenderID);
            if (ok && !sempty(rw.name)) {
                ev.Weather = rw.name;
            } else if (sempty(ev.Weather)) {
                ev.Weather = "Normal";
            }
        }
        if (opts.BattleStart != 0 && ev.IsPlayerInvolved) {
            opts.BattleStart(ev);
        }
        if (opts.BattleAnnounce != 0 && ev.IsPlayerInvolved && (seq(ev.PlayerSide, "defender") || ev.IsSurpriseAttack || ev.IsMeetingEngagement)) {
            opts.BattleAnnounce(ev, camp);
        }

        // Emergency 1-year home-defense militia call-up before province conquest or capital siege battles
        if (counterCamp == 0 && isMilitiaEligibleObjective(camp->Objective)) {
            Nation *dfn = world->Nations.get(camp->DefenderID);
            if (dfn != 0 && dfn->Alive && !dfn->MilitiaRaisedThisYear) {
                if (seq(ev.PlayerSide, "defender")) {
                    if (opts.MilitiaPrompt != 0) {
                        MilitiaCapability cap = dfn->EstimateMilitiaCapability(camp->Objective);
                        if (cap.MaxTroops >= 200) {
                            Int req = opts.MilitiaPrompt(ev, camp, cap);
                            if (req > 0) {
                                OkMsg resM = RaiseMilitia(dfn, world, camp->Objective, imin(req, cap.MaxTroops));
                                bool okM = resM.ok;
                                Str msgM = resM.msg;
                                if (okM) {
                                    summary.BattleNotes.push(msgM);
                                    RefreshDefenderMilitiaOnEvent(world, camp, &ev);
                                }
                            }
                        }
                    }
                } else {
                    Int aiReq = ShouldAIRaiseMilitia(world, dfn, camp, ev);
                    if (aiReq > 0) {
                        OkMsg resM = RaiseMilitia(dfn, world, camp->Objective, aiReq);
                        bool okM = resM.ok;
                        Str msgM = resM.msg;
                        if (okM) {
                            RefreshDefenderMilitiaOnEvent(world, camp, &ev);
                            if (ev.IsPlayerInvolved) {
                                summary.BattleNotes.push(msgM);
                            }
                        }
                    }
                }
            } else if (dfn != 0 && dfn->MilitiaTroops > 0) {
                RefreshDefenderMilitiaOnEvent(world, camp, &ev);
            }
        }

        Campaign *playerCamp = camp;
        if (counterCamp != 0 && seq(ev.PlayerSide, "defender")) {
            playerCamp = counterCamp;
        }

        bool playerVisits = false;
        bool canVisit = ev.IsPlayerInvolved &&
                        !ev.PlayerAlreadyPresent &&
                        ev.Complicated &&
                        seq(player->RulerLocation, "capital") &&
                        !rulerBusyThisSeason &&
                        opts.VisitPrompt != 0;
        if (canVisit) {
            playerVisits = opts.VisitPrompt(ev, playerCamp);
        }
        if (ev.IsPlayerInvolved && (ev.PlayerAlreadyPresent || playerVisits)) {
            rulerBusyThisSeason = true;
        }

        // Followers of the attacker's faith inside the defender's realm may act for the attacker
        // when it comes to take land or the capital (see faithwar.go).
        if (counterCamp == 0 && (seq(camp->Objective, "conquer_border") || seq(camp->Objective, "besiege_capital"))) {
            Int regulars = ev.DefenderTroops;
            real factor = 0;
            Str note = "";
            fifthColumn(world, world->Nations.get(camp->AttackerID), world->Nations.get(camp->DefenderID), &regulars, rng, &factor, &note);
            if (!sempty(note)) {
                world->NoteHomeLosses(camp->DefenderID, ev.DefenderTroops - regulars, 0);
                ev.DefenderTroops = regulars;
                ev.WallsBetrayed = 1.0 - factor;
                ev.FifthColumn = note;
                if (ev.IsPlayerInvolved) {
                    summary.BattleNotes.push(note);
                    world->Chronicle.push(sfmt("Year %ld: %s", world->Year, note));
                    if (opts.BattleAnnounce != 0) {
                        opts.BattleAnnounce(ev, camp);
                    }
                } else {
                    summary.WorldNews.push(note);
                }
            }
        }

        TacticChooserFn tc = 0;
        PreBattleBriefFn pbb = 0;
        if (ev.IsPlayerInvolved) {
            tc = opts.TacticChooser;
            pbb = opts.PreBattleBrief;
        }
        BattleResult result;
        {
            TmpCarry carry;
            result = ResolveBattle(world, ev, rng, playerVisits, tc, pbb);
            if (!ev.IsPlayerInvolved) {
                // Non-player battle details are never displayed; keep only Summary.
                result.RoundReports = List<BattleRoundReport>();
                result.ModifiersSummary = "";
                result.NavalReport = "";
                StrList keepSum;
                keepSum.push(result.Summary);
                keepSum = carry.out(keepSum);
                result.Summary = keepSum[0];
            } else {
                // Carry only the final strings of BattleResult and RoundReports across release.
                int nrep = result.RoundReports.len();
                if (nrep > 8) nrep = 8;
                RawArr<BattleRoundReport, 8> savedReps;
                StrList keepStrs;
                keepStrs.push(result.Summary);
                keepStrs.push(result.NavalReport);
                keepStrs.push(result.ModifiersSummary);
                for (int ri = 0; ri < nrep; ri++) {
                    savedReps[ri] = result.RoundReports[ri];
                    keepStrs.push(savedReps[ri].Narrative);
                }
                keepStrs = carry.out(keepStrs);
                result.Summary = keepStrs[0];
                result.NavalReport = keepStrs[1];
                result.ModifiersSummary = keepStrs[2];
                result.RoundReports = List<BattleRoundReport>();
                result.RoundReports.grow(nrep);
                for (int ri = 0; ri < nrep; ri++) {
                    savedReps[ri].Narrative = keepStrs[3 + ri];
                    result.RoundReports.push(savedReps[ri]);
                }
            }
        }
        summary.BattleResults.push(result);
        if (opts.BattleEnd != 0 && ev.IsPlayerInvolved) {
            opts.BattleEnd(result);
        }
        if (counterCamp != 0) { // a meeting on the road: the garrisons at home had no part in it
            camp->unfit = 0;
            counterCamp->unfit = 0;
        } else {
            world->battleFought(camp);
        }

        // What each side learns from the result (see lessons.go). When two marching armies met,
        // both were attacking, so the loser of the meeting counts it as a failed attack.
        bool attackerWon = seq(result.WinnerSide, "attacker");
        bool attackerLost = seq(result.WinnerSide, "defender");
        Str lesson = "";
        if (counterCamp != 0) {
            lesson = RecordAttackOutcome(world, camp->AttackerID, counterCamp->AttackerID, attackerWon, attackerLost);
            Str other = RecordAttackOutcome(world, counterCamp->AttackerID, camp->AttackerID, attackerLost, attackerWon);
            if (!sempty(other)) {
                lesson = other;
            }
        } else {
            lesson = RecordAttackOutcome(world, camp->AttackerID, camp->DefenderID, attackerWon, attackerLost);
        }

        StrList outcomeNotes;
        {
            TmpCarry carry;
            if (counterCamp != 0) {
                outcomeNotes = carry.out(ApplyMeetingEngagementOutcome(world, camp, counterCamp, result, rng));
            } else {
                Nation *defender = world->Nations.get(camp->DefenderID);
                Int standingBefore = defender->StandingTroops;
                outcomeNotes = carry.out(ApplyBattleAndCampaignOutcome(world, camp, result, rng));
                world->NoteHomeLosses(defender->ID, standingBefore - defender->StandingTroops, result.DefenderFleetLosses);
                world->NoteHomeMountedLosses(defender->ID, result.DefenderCavalryLosses, result.DefenderChariotLosses);
            }
        }
        if (!sempty(lesson)) {
            outcomeNotes.push(lesson);
            if (!ev.IsPlayerInvolved) {
                summary.WorldNews.push(lesson);
            }
        }
        if (ev.IsPlayerInvolved) {
            summary.BattleNotes.append(outcomeNotes);
            world->Chronicle.push(sfmt("Year %ld: %s", world->Year, result.Summary));
            for (int i = 0; i < outcomeNotes.len(); i++) {
                Str note = outcomeNotes[i];
                if (scontains(note, "GENERAL FALLEN")) {
                    world->Chronicle.push(sfmt("Year %ld: %s", world->Year, note));
                }
            }
        } else {
            summary.WorldNews.push(result.Summary);
            // What the battle decided, when it changed the map or ended a realm.
            for (int i = 0; i < outcomeNotes.len(); i++) {
                Str note = outcomeNotes[i];
                if (containsAny(note, "REALM CONQUERED", "PROVINCE CONQUERED", "HUMBLED", "bowed before", "GENERAL FALLEN", (Str)0)) {
                    summary.WorldNews.push(note);
                }
            }
        }

        bool visitedOwnCampaign = playerVisits && (seq(ev.PlayerSide, "attacker") || counterCamp != 0) && playerCamp->DistanceYears >= 2;
        if (visitedOwnCampaign) {
            if (world->Campaigns.contains(playerCamp) && opts.PostVisitStay != 0 && opts.PostVisitStay(playerCamp)) {
                playerCamp->RulerPresent = true;
                player->RulerLocation = playerCamp->ID;
                summary.PlayerNotes.push(sfmt(
                    "You chose to remain in the field camp with campaign %s; %s will govern %s next spring.",
                    playerCamp->ID, player->Deputy.Titled(), player->Capital));
            } else {
                player->RulerLocation = "returning";
                summary.PlayerNotes.push(sfmt(
                    "Having ridden to the distant front in %s, you remain upon the homeward road as next spring's council convenes.",
                    world->Nations.get(playerCamp->DefenderID)->ShortName));
            }
        }
    }

    world->EndCampaignSeason();

    if (wasReturningAtStart && seq(player->RulerLocation, "returning")) {
        player->RulerLocation = "capital";
        summary.PlayerNotes.push(sfmt(
            "You completed the journey home and re-entered %s in time for the spring council.",
            player->Capital));
    }

    TRACE(world, "4 battles");
    // 5. Economy, Greer collapse, weather, and random events for all nations
    NationMap<real> weatherMults;
    weatherMults.make();
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!yearWeather.hasAt(i)) continue;
        Str nid = NationOrder[i];
        const rolledWeather &rw = yearWeather.vals[i];
        weatherMults.set(nid, rw.mult);
    }
    world->PrepareAnnualTrade(weatherMults);
    // Go: defer world.ClearAnnualTrade() -- called before the return below, the only one that follows.
    {
        StrList ids = world->OrderedNationIDs();
        for (int i = 0; i < ids.len(); i++) {
            Str nid = ids[i];
            Nation *nation = world->Nations.get(nid);
            if (!nation->Alive) continue;
            rolledWeather rw = yearWeather.get(nid);
            bool hasWeather = yearWeather.has(nid);
            Str wName = rw.name;
            real wMult = rw.mult;
            Str wNote = rw.note;
            if (!hasWeather) {
                RollRegionalWeather(nation, world, rng, &wName, &wMult, &wNote);
            }
            bool isPlayerNation = seq(nid, world->PlayerID);
            StrList econNotes;
            {
                TmpCarry carry;
                StrList rawEcon = RunAnnualEconomy(nation, world, rng, wMult, wName);
                if (isPlayerNation) {
                    econNotes = carry.out(rawEcon);
                } else {
                    StrList kept;
                    for (int j = 0; j < rawEcon.len(); j++) {
                        Str nLine = rawEcon[j];
                        if ((scontains(nLine, "NAVAL BLOCKADE") && scontains(nLine, player->ShortName)) ||
                            containsAny(nLine, "SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "EARTHQUAKE", "RELIGIOUS DISCORD", "RELIGIOUS STRIFE", "NAVAL BLOCKADE", "MILITARY MUTINY", "PALACE COUP", (Str)0)) {
                            kept.push(nLine);
                        }
                    }
                    econNotes = carry.out(kept);
                }
            }
            TRACE(world, scat("5 economy of ", nid));
            StrList evtNotes;
            {
                TmpCarry carry;
                StrList rawEvt = RollRandomEvents(nation, world, rng);
                if (isPlayerNation) {
                    evtNotes = carry.out(rawEvt);
                } else {
                    StrList kept;
                    for (int j = 0; j < rawEvt.len(); j++) {
                        Str nLine = rawEvt[j];
                        if ((scontains(nLine, "NAVAL BLOCKADE") && scontains(nLine, player->ShortName)) ||
                            containsAny(nLine, "SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "EARTHQUAKE", "RELIGIOUS DISCORD", "RELIGIOUS STRIFE", "NAVAL BLOCKADE", "MILITARY MUTINY", "PALACE COUP", (Str)0)) {
                            kept.push(nLine);
                        }
                    }
                    evtNotes = carry.out(kept);
                }
            }
            TRACE(world, scat("5 events of ", nid));

            StrList allNotes;
            if (!sempty(wNote)) {
                allNotes.push(wNote);
            }
            allNotes.append(econNotes);
            allNotes.append(evtNotes);

            if (seq(nid, world->PlayerID)) {
                summary.PlayerNotes.append(allNotes);
                for (int j = 0; j < allNotes.len(); j++) {
                    Str nLine = allNotes[j];
                    if (containsAny(nLine, "SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "BREAKTHROUGH", "REFORM COMPLETE", "RELIGIOUS DISCORD", "RELIGIOUS STRIFE", "RELIGIOUS REVIVAL", "FOREIGN FAITH", "NAVAL BLOCKADE", "MILITARY MUTINY", "PALACE COUP", "VETERAN LAND CRISIS", "GENERAL FALLEN", (Str)0)) {
                        world->Chronicle.push(sfmt("Year %ld: %s", world->Year, nLine));
                    }
                }
            } else {
                for (int j = 0; j < allNotes.len(); j++) {
                    Str nLine = allNotes[j];
                    if (scontains(nLine, "NAVAL BLOCKADE") && scontains(nLine, player->ShortName)) {
                        summary.PlayerNotes.push(nLine);
                        continue;
                    }
                    if (containsAny(nLine, "SEVERE DECLINE", "PLAGUE", "FAMINE", "UPRISING", "EARTHQUAKE", "RELIGIOUS DISCORD", "RELIGIOUS STRIFE", "NAVAL BLOCKADE", "MILITARY MUTINY", "PALACE COUP", (Str)0)) {
                        summary.WorldNews.push(sfmt("[%s] %s", nation->ShortName, nLine));
                    }
                }
            }

            if (nation->TotalPopulation() < 120.0 || nation->Provinces <= 0) {
                world->DissolveNation(nid);
                Str msg = sfmt("%s has fractured into unruled villages and passed from the roll of great powers!", nation->Name);
                world->Chronicle.push(sfmt("Year %ld: %s", world->Year, msg));
                if (seq(nid, world->PlayerID)) {
                    world->GameOver = true;
                    summary.PlayerNotes.push(msg);
                } else {
                    summary.WorldNews.push(msg);
                }
            }
        }
    }

    TRACE(world, "5 economy");
    // 6. Reconcile remaining campaign forces after economy/events, tick truces & alliance strain, clear turn actions
    world->ReconcileCampaignForces();
    // The Go loops delete from the map while ranging over it: walk from the last index down.
    for (int i = world->Truces.len() - 1; i >= 0; i--) {
        world->Truces.vals[i]--;
        if (world->Truces.vals[i] <= 0) {
            world->Truces.delAt(i);
        }
    }
    for (int i = world->UnderminedAlliances.len() - 1; i >= 0; i--) {
        world->UnderminedAlliances.vals[i]--;
        if (world->UnderminedAlliances.vals[i] <= 0) {
            world->UnderminedAlliances.delAt(i);
        }
    }
    world->TurnActionsUsed.clear();

    TRACE(world, "6 reconcile");
    // 7. Armies on the road: those marching out draw nearer, those whose campaigns ended this
    // year turn for home, and those marching home arrive (see marches.go).
    summary.PlayerNotes.append(world->advanceMarches(campaignsAtStart));

    // A reign without end must not make a save without end.
    Int extra = world->Chronicle.len() - maxChronicle;
    if (extra > 0) {
        world->Chronicle.deleteFront((int)extra);
    }

    world->Year++;
    if (!world->EndlessMode && world->Year > world->MaxYears) {
        world->GameOver = true;
    }
    world->ClearAnnualTrade();
    return summary;
}

// PORT-NOTE: the "Save / Load JSON" section of simulation.go (EncodeWorld, SaveWorld, LoadWorld,
// DecodeWorld) is not translated; see README "Left out". maxChronicle is in consts.h.
