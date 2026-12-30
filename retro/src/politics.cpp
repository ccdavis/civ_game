// politics.cpp - translation of internal/game/politics.go.
#include "api.h"

// PORT-NOTE: the Go maps generalSuccessionRoster and deputySuccessionRoster are file-local
// tables of literal names, one row per realm, reached through functions of the same names; an
// unknown realm gives an empty list, as the Go maps do.
enum { SUCCESSION_REALMS = 7, SUCCESSION_ROSTER_LEN = 6 };

static const Str successionRosterIDs[SUCCESSION_REALMS] = {
    "thalassos", "orestia", "kratos", "ardasha", "qart_melqart", "veldria", "solyma",
};

static const Str generalSuccessionRosterNames[SUCCESSION_REALMS][SUCCESSION_ROSTER_LEN] = {
    {"Timotheos of Kyme", "Chabrias", "Iphikrates", "Phokion", "Alkibiades", "Konon"},
    {"Lucius Aemilius", "Gaius Claudius", "Publius Scipio", "Tiberius Sempronius", "Quintus Fabius", "Marcus Marcellus"},
    {"Agesilaos", "Kallikratidas", "Gylippos of Lakedor", "Kleomenes", "Brasidas the Younger", "Nikomachos"},
    {"Megabyzos", "Gobryas", "Pharnabazos", "Mithradates", "Ariobarzanes", "Bagoas"},
    {"Mago Barqa", "Himilco", "Bomilcar", "Adherbal", "Carthalo", "Hanno the Navigator"},
    {"Cadoc of the Ford", "Gareth Ash-Spear", "Taranis", "Brynjar", "Ronan of Twin Rivers", "Maelgwyn"},
    {"Khnumhotep", "Merneptah", "Ahmose", "Psamtik", "Nekau", "Khaemwaset"},
};

static const Str deputySuccessionRosterNames[SUCCESSION_REALMS][SUCCESSION_ROSTER_LEN] = {
    {"Aristeides", "Themistokles", "Euboulos", "Lycurgos", "Hyperides", "Demades"},
    {"Appius Claudius", "Marcus Porcius", "Titus Manlius", "Servius Sulpicius", "Aulus Postumius", "Gnaeus Domitius"},
    {"Chilon", "Sthenelaidas", "Endios", "Antalkidas", "Epitadeus", "Agis"},
    {"Otanes", "Artaxerxes the Scribe", "Bardiya", "Tissaphernes", "Orontes", "Autophradates"},
    {"Bostar", "Gisgo the Elder", "Malchus", "Hasdrubal the Fair", "Hamilcar the Wise", "Hannibal the Scribe"},
    {"Oswin", "Eadric of Branford", "Bram", "Cedric", "Torvald", "Dunstan"},
    {"Imhotep", "Hemiunu", "Ptahhotep", "Rekhmire", "Senenmut", "Amenhotep"},
};

LOCAL StrList generalSuccessionRoster(Str nationID) {
    for (int i = 0; i < SUCCESSION_REALMS; i++) {
        if (seq(successionRosterIDs[i], nationID)) {
            return listOfN(generalSuccessionRosterNames[i], SUCCESSION_ROSTER_LEN);
        }
    }
    return StrList();
}

LOCAL StrList deputySuccessionRoster(Str nationID) {
    for (int i = 0; i < SUCCESSION_REALMS; i++) {
        if (seq(successionRosterIDs[i], nationID)) {
            return listOfN(deputySuccessionRosterNames[i], SUCCESSION_ROSTER_LEN);
        }
    }
    return StrList();
}

enum { successionGeneralTraits_COUNT = 5, successionDeputyPersonalities_COUNT = 5 };
static const Str successionGeneralTraits[successionGeneralTraits_COUNT] = {"Tactician", "Aggressive", "Cautious", "Siegecraft", "Inspirational"};
static const Str successionDeputyPersonalities[successionDeputyPersonalities_COUNT] = {"Cautious Steward", "Scholarly Patron", "Populist Reformer", "Warhawk", "Ambitious Oligarch"};

// PORT-NOTE: slices.Contains(world.TurnActionsUsed, key). FixedVec<Str, N> has no text search,
// so this helper loops with seq.
LOCAL bool politics_turnActionUsed(WorldState *world, Str key) {
    for (int i = 0; i < world->TurnActionsUsed.len(); i++) {
        if (seq(world->TurnActionsUsed[i], key)) {
            return true;
        }
    }
    return false;
}

// RewardOfficer bestows triumphal or civic honors and silver donatives on the realm's General or Deputy (1/yr per role).
OkMsg RewardOfficer(Nation *nation, WorldState *world, Str role) {
    if (nation == 0) {
        return OkMsg(false, "Realm not found.");
    }
    if (!seq(role, "general") && !seq(role, "deputy")) {
        return OkMsg(false, "Choose either the general or the deputy to honor.");
    }
    Str key = scat("reward_", role);
    if (world != 0 && politics_turnActionUsed(world, key)) {
        if (seq(role, "general")) {
            return OkMsg(false, "You have already bestowed triumphal honors upon your general this year.");
        }
        return OkMsg(false, "You have already bestowed civic honors upon your deputy this year.");
    }
    if (nation->Treasury < OfficerRewardCoin) {
        return OkMsg(false, sfmt("Bestowing honors and silver donatives requires %.0f %s (treasury holds %.0f).",
                                 OfficerRewardCoin, nation->CurrencyName, nation->Treasury));
    }
    nation->Treasury -= OfficerRewardCoin;
    nation->Prestige = Clamp(nation->Prestige + 0.8, 0.0, 100.0);
    if (world != 0) {
        world->TurnActionsUsed.push(keep(key));
    }
    if (seq(role, "general")) {
        nation->General.Loyalty = RoundTo(Clamp(nation->General.Loyalty + 16.0, 5.0, 100.0), 1);
        return OkMsg(true, sfmt(
                               "Bestowed triumphal honors and a silver donative upon Gen. %s (-%.0f %s; Loyalty now %.0f, +0.8 Prestige).",
                               nation->General.Name, OfficerRewardCoin, nation->CurrencyName, nation->General.Loyalty));
    }
    nation->Deputy.Loyalty = RoundTo(Clamp(nation->Deputy.Loyalty + 16.0, 5.0, 100.0), 1);
    return OkMsg(true, sfmt(
                           "Bestowed civic honors and a magistrate's stipend upon %s (-%.0f %s; Loyalty now %.0f, +0.8 Prestige).",
                           nation->Deputy.Titled(), OfficerRewardCoin, nation->CurrencyName, nation->Deputy.Loyalty));
}

General replaceFallenOrRetiredGeneral(Nation *nation, RNG *rng, real baseLoyalty) {
    StrList roster = generalSuccessionRoster(nation->ID);
    StrList choices;
    for (int i = 0; i < roster.len(); i++) {
        Str name = roster[i];
        if (!seq(name, nation->General.Name)) {
            choices.push(name);
        }
    }
    Str pickedName = "Kalyros";
    if (choices.len() > 0) {
        if (rng != 0) {
            pickedName = rngPick(rng, choices);
        } else {
            pickedName = choices[0];
        }
    }
    Str trait = successionGeneralTraits[0];
    Int comp = 6;
    if (rng != 0) {
        trait = rngPickN(rng, successionGeneralTraits, successionGeneralTraits_COUNT);
        comp = rng->Range(5, 8);
    }
    General g;
    g.Name = pickedName;
    g.Competence = comp;
    g.Loyalty = RoundTo(Clamp(baseLoyalty, 5.0, 100.0), 1);
    g.YearsInPost = 0;
    g.Trait = trait;
    return g;
}

Deputy replaceRetiredOrOustedDeputy(Nation *nation, RNG *rng, real baseLoyalty) {
    StrList roster = deputySuccessionRoster(nation->ID);
    StrList choices;
    for (int i = 0; i < roster.len(); i++) {
        Str name = roster[i];
        if (!seq(name, nation->Deputy.Name)) {
            choices.push(name);
        }
    }
    Str pickedName = "Diodoros";
    if (choices.len() > 0) {
        if (rng != 0) {
            pickedName = rngPick(rng, choices);
        } else {
            pickedName = choices[0];
        }
    }
    Str pers = successionDeputyPersonalities[0];
    Int comp = 6;
    if (rng != 0) {
        pers = rngPickN(rng, successionDeputyPersonalities, successionDeputyPersonalities_COUNT);
        comp = rng->Range(5, 8);
    }
    Deputy d;
    d.Name = pickedName;
    d.Competence = comp;
    d.Loyalty = RoundTo(Clamp(baseLoyalty, 5.0, 100.0), 1);
    d.YearsInPost = 0;
    d.Title = nation->Deputy.Title;
    d.Personality = pers;
    return d;
}

// applyPostBattleGeneralPolitics adjusts the victorious primary general's loyalty when fighting without the ruler
// and checks battlefield mortality when the defeated primary general suffers an overwhelming rout.
StrList applyPostBattleGeneralPolitics(Nation *winner, Nation *loser, bool winnerRulerPresent, bool loserRulerPresent, Str winnerGeneralName, Str loserGeneralName, bool overwhelming, RNG *rng) {
    StrList notes;
    if (winner != 0 && !winnerRulerPresent && seq(winnerGeneralName, winner->General.Name)) {
        if (seq(winner->ServiceTerm, "career")) {
            if (winner->General.BattlesWon >= 2) {
                winner->General.Loyalty = RoundTo(Clamp(winner->General.Loyalty - 2.0, 5.0, 100.0), 1);
            }
        } else {
            winner->General.Loyalty = RoundTo(Clamp(winner->General.Loyalty + 1.0, 5.0, 100.0), 1);
        }
    }
    if (loser != 0 && overwhelming && !loserRulerPresent && seq(loserGeneralName, loser->General.Name) && rng != 0 && rng->Float64() < 0.05) {
        Str fallenName = loser->General.Name;
        loser->General = replaceFallenOrRetiredGeneral(loser, rng, 75.0);
        notes.push(sfmt(
            "GENERAL FALLEN! Gen. %s was cut down in the rout of %s's army; Gen. %s stepped forward to rally the survivors.",
            fallenName, loser->ShortName, loser->General.Name));
    }
    return notes;
}

// handleCareerVeteranRetirement settles silver donatives or frontier land allotments for retiring 25-year veterans,
// or sparks civic unrest and military disaffection when neither silver nor public land is available.
StrList handleCareerVeteranRetirement(Nation *nation, Int careerOut) {
    if (nation == 0 || careerOut < 120) {
        return StrList();
    }
    real vetBounty = RoundTo(((real)careerOut / 1000.0) * 26.0, 1);
    if (nation->Treasury >= vetBounty + 15.0) {
        nation->Treasury -= vetBounty;
        nation->LastCoinNet = RoundTo(nation->LastCoinNet - vetBounty, 1);
        nation->General.Loyalty = RoundTo(Clamp(nation->General.Loyalty + 1.5, 5.0, 100.0), 1);
        return strList(sfmt(
                           "Veteran discharge bonus: Paid %.0f %s in silver donatives to %s retiring 25-year veterans.",
                           vetBounty, nation->CurrencyName, FormatComma(careerOut)),
                       (Str)0);
    }
    if (nation->Greer.VirginLand >= 6.0 && nation->EstateShare <= 0.58) {
        real landUsed = RoundTo(fmin2(4.0, (real)careerOut / 250.0), 1);
        nation->Greer.VirginLand = Clamp(nation->Greer.VirginLand - landUsed, 0.0, 100.0);
        return strList(sfmt(
                           "Veteran land allotments: Settled %s retiring 25-year veterans upon frontier public lands (-%.1f virgin land).",
                           FormatComma(careerOut), landUsed),
                       (Str)0);
    }
    nation->Stability = Clamp(nation->Stability - 3.5, 0.0, 100.0);
    nation->General.Loyalty = RoundTo(Clamp(nation->General.Loyalty - 5.0, 5.0, 100.0), 1);
    return strList(sfmt(
                       "VETERAN LAND CRISIS! With treasury coffers thin and great estates hoarding the public land, %s discharged career veterans agitated in the streets of %s (-3.5 Stability, General Loyalty -5).",
                       FormatComma(careerOut), nation->Capital),
                   (Str)0);
}

// RunAnnualPolitics advances officer tenure, loyalty drift, mutiny/coup risks, and natural aging succession.
StrList RunAnnualPolitics(Nation *nation, WorldState *world, RNG *rng) {
    StrList notes;
    if (nation == 0 || !nation->Alive) {
        return notes;
    }

    nation->General.YearsInPost++;
    nation->Deputy.YearsInPost++;

    // 1. Annual loyalty drift
    if (nation->Prestige >= 72.0 && nation->Stability >= 68.0) {
        nation->General.Loyalty += 1.5;
        nation->Deputy.Loyalty += 1.5;
    }
    if (nation->CoinPurity < 0.72 || nation->Greer.CollapseStage >= 3) {
        nation->General.Loyalty -= 3.0;
        nation->Deputy.Loyalty -= 2.0;
    }
    if (nation->Treasury <= 0.5) {
        nation->General.Loyalty -= 4.5;
    }
    if (!seq(nation->RulerLocation, "capital")) {
        if (seq(nation->Deputy.Personality, "Ambitious Oligarch") || seq(nation->Deputy.Personality, "Corrupt Favorite") || seq(nation->Deputy.Personality, "Warhawk")) {
            nation->Deputy.Loyalty -= 4.5;
        } else {
            nation->Deputy.Loyalty -= 1.5;
        }
    } else if (nation->Deputy.Loyalty < 75.0) {
        nation->Deputy.Loyalty = fmin2(75.0, nation->Deputy.Loyalty + 2.0);
    }
    nation->General.Loyalty = RoundTo(Clamp(nation->General.Loyalty, 5.0, 100.0), 1);
    nation->Deputy.Loyalty = RoundTo(Clamp(nation->Deputy.Loyalty, 5.0, 100.0), 1);

    // 2. General's mutiny / forced donative
    if (nation->General.Loyalty < 24.0 && nation->StandingTroops >= 2500) {
        real mutinyChance = 0.24;
        if (nation->CareerTroopCount() > nation->ShortTermTroopCount()) {
            mutinyChance += 0.12;
        }
        if (rng != 0 && rng->Float64() < mutinyChance) {
            real seized = RoundTo(fmin2(nation->Treasury * 0.22, 65.0), 1);
            nation->Treasury = fmax2(0.0, nation->Treasury - seized);
            nation->Stability = Clamp(nation->Stability - 8.0, 0.0, 100.0);
            nation->Prestige = Clamp(nation->Prestige - 5.0, 0.0, 100.0);
            Int deserted = imin(nation->StandingTroops / 10, 400);
            nation->StandingTroops = imax(0, nation->StandingTroops - deserted);
            nation->RemoveTroopsProportionally(deserted);
            if (world != 0) {
                world->ReconcileCampaignForces();
            }
            Str oldName = nation->General.Name;
            nation->General = replaceFallenOrRetiredGeneral(nation, rng, 72.0);
            notes.push(sfmt(
                "MILITARY MUTINY! Disaffected cohorts under Gen. %s marched to demand arrears, seizing %.0f %s before %s soldiers scattered; Gen. %s took command.",
                oldName, seized, nation->CurrencyName, FormatComma(deserted), nation->General.Name));
        }
    }

    // 3. Deputy's factional usurpation / skimming when ruler is away
    if (!seq(nation->RulerLocation, "capital") && nation->Deputy.Loyalty < 32.0) {
        real skimmed = RoundTo(fmin2(nation->Treasury * 0.10, 25.0), 1);
        nation->Treasury = fmax2(0.0, nation->Treasury - skimmed);
        nation->Stability = Clamp(nation->Stability - 2.5, 0.0, 100.0);
        if (nation->Deputy.Loyalty < 20.0 && nation->Stability < 48.0 && rng != 0 && rng->Float64() < 0.30) {
            Str oldTitled = nation->Deputy.Titled();
            nation->Stability = Clamp(nation->Stability - 8.0, 0.0, 100.0);
            nation->Prestige = Clamp(nation->Prestige - 4.0, 0.0, 100.0);
            nation->Deputy = replaceRetiredOrOustedDeputy(nation, rng, 68.0);
            notes.push(sfmt(
                "PALACE COUP ATTEMPT! While the ruler remained afar, %s's faction seized the magistracies in %s; loyal senators restored order and installed %s.",
                oldTitled, nation->Capital, nation->Deputy.Titled()));
        } else if (skimmed >= 1.0) {
            notes.push(sfmt(
                "CAPITAL INTRIGUE: In your absence, %s quietly diverted %.0f %s from the treasury to factional clients.",
                nation->Deputy.Titled(), skimmed, nation->CurrencyName));
        }
    }

    // 4. Natural officer aging & succession
    if (nation->General.YearsInPost >= 18 && rng != 0) {
        real retireChance = 0.04 + (real)(nation->General.YearsInPost - 18) * 0.02;
        if (rng->Float64() < retireChance) {
            Str oldName = nation->General.Name;
            Int oldYrs = nation->General.YearsInPost;
            nation->General = replaceFallenOrRetiredGeneral(nation, rng, 75.0);
            if (world != 0 && seq(nation->ID, world->PlayerID)) {
                notes.push(sfmt(
                    "OFFICER SUCCESSION: After %ld years of faithful service, the aged Gen. %s stepped down in honor; Gen. %s (%s) assumed command of the host.",
                    oldYrs, oldName, nation->General.Name, nation->General.Trait));
            }
        }
    }
    if (nation->Deputy.YearsInPost >= 20 && rng != 0) {
        real retireChance = 0.04 + (real)(nation->Deputy.YearsInPost - 20) * 0.02;
        if (rng->Float64() < retireChance) {
            Str oldTitled = nation->Deputy.Titled();
            Int oldYrs = nation->Deputy.YearsInPost;
            nation->Deputy = replaceRetiredOrOustedDeputy(nation, rng, 75.0);
            if (world != 0 && seq(nation->ID, world->PlayerID)) {
                notes.push(sfmt(
                    "OFFICER SUCCESSION: After %ld years in office, %s retired from public life; %s (%s) succeeded to the magistracy.",
                    oldYrs, oldTitled, nation->Deputy.Titled(), nation->Deputy.Personality));
            }
        }
    }

    return notes;
}
