// military1.cpp - translation of internal/game/military.go, first part: the tactic tables and
// everything before ResolveBattle. (ResolveBattle is in military2.cpp, the rest in military3.cpp.)
#include "api.h"

// TacticOrder defines the canonical display order of battle tactics.
const Str TacticOrder[] = {
    "phalanx_push",
    "flank_cavalry",
    "skirmish_harass",
    "shield_wall",
    "feigned_retreat",
    "orderly_withdraw",
};
const int TacticOrder_COUNT = 6;

// CombatTactics lists the five active (non-withdrawal) combat tactics.
const Str CombatTactics[] = {
    "phalanx_push",
    "flank_cavalry",
    "skirmish_harass",
    "shield_wall",
    "feigned_retreat",
};
const int CombatTactics_COUNT = 5;

// Tactics maps tactic IDs to their display metadata.
// PORT-NOTE: TacticMeta has a constructor, so the table is filled by tacticsFill on first use.
enum { TACTICS_COUNT = 8 };
// PORT-NOTE: a RawArr, not an array (see RawArr in core.h): each entry is given its zero value
// before it is filled.
static RawArr<TacticMeta, TACTICS_COUNT> tacticsTable;
// PORT-NOTE: kept in a RawArr and given its zero value on first use, not declared as an object:
// an object built at program start was not possible in the 16-bit build (set aside on the git
// branch retro-dos16), and this way is kept.
static RawArr<TacticMeta, 1> tacticsZero;
static bool tacticsZeroMade = false;
static bool tacticsReady = false;

LOCAL void tacticsSet(int i, Str id, Str name, Str desc, Str hint) {
    tacticsTable[i] = TacticMeta();
    tacticsTable[i].ID = id;
    tacticsTable[i].Name = name;
    tacticsTable[i].Desc = desc;
    tacticsTable[i].Hint = hint;
}

LOCAL void tacticsFill() {
    tacticsSet(0,
        "phalanx_push",
        "Advance Heavy Line",
        "Drive forward in close order with heavy spearmen; formidable for Spartan, Roman, and Macedonian lines.",
        "Strong vs Skirmish | Weak vs Flanking & Feigned Retreat");
    tacticsSet(1,
        "flank_cavalry",
        "Flanking Envelopment",
        "Turn the enemy wings with horsemen and swift detachments; ruinous on open plains.",
        "Strong vs Heavy Line & Skirmish | Weak vs Defensive Anchor");
    tacticsSet(2,
        "skirmish_harass",
        "Skirmish & Missile Volley",
        "Gall the enemy ranks with arrows, javelins, and sling-stones to loosen their formation.",
        "Strong vs Defensive Anchor | Weak vs Heavy Line & Flanking");
    tacticsSet(3,
        "shield_wall",
        "Defensive Anchor & Entrench",
        "Lock shields and hold fast to cut losses (-25%); commanding in defiles, hills, and river fords.",
        "Strong vs Flanking, Heavy Line & Ambush | Weak vs Skirmish");
    tacticsSet(4,
        "feigned_retreat",
        "Feigned Retreat & Ambush",
        "Give ground in seeming flight to draw the foe into a trap; decisive for well-drilled troops (>=62), perilous when morale wavers.",
        "Strong vs Heavy Line & Flanking | Weak vs Defensive Anchor");
    tacticsSet(5,
        "orderly_withdraw",
        "Orderly Withdrawal",
        "Break off battle in good order to preserve the host for another season.",
        "Cedes the field immediately with light casualties");
    tacticsSet(6,
        "irregular_ambush",
        "Local Ambush & Swarm",
        "Waylay enemy columns from woods, hollow lanes, and rooftops without risking a close-order line.",
        "Strong vs Heavy Line & Flanking | Weak vs Skirmish, Shield Wall & Feigned Retreat");
    tacticsSet(7,
        "chariot_shock",
        "War-Chariot Shock Charge",
        "Hurl scythed or noble war-chariots across level ground to shatter dense enemy formations; ruinous on dry plains, crippled by mud, hills, or missile screens.",
        "Shatters Heavy Line Cohesion on Plains | Countered by Skirmishers, Hills & Mud");
    tacticsReady = true;
}

LOCAL int tacticsFind(Str id) {
    if (!tacticsReady) {
        tacticsFill();
    }
    for (int i = 0; i < TACTICS_COUNT; i++) {
        if (seq(tacticsTable[i].ID, id)) {
            return i;
        }
    }
    return -1;
}

const TacticMeta &Tactics(Str id) {
    int i = tacticsFind(id);
    if (i < 0) {
        if (!tacticsZeroMade) {
            tacticsZero[0] = TacticMeta();
            tacticsZeroMade = true;
        }
        return tacticsZero[0];
    }
    return tacticsTable[i];
}

bool HasTactic(Str id) { return tacticsFind(id) >= 0; }

// MilitiaTacticOrder defines the tactics available to a militia-dominated force (no skilled formations/entrenching).
const Str MilitiaTacticOrder[] = {
    "skirmish_harass",
    "irregular_ambush",
    "orderly_withdraw",
};
const int MilitiaTacticOrder_COUNT = 3;

// MilitiaCombatTactics lists the active (non-withdrawal) tactics available to a militia-dominated force.
const Str MilitiaCombatTactics[] = {
    "skirmish_harass",
    "irregular_ambush",
};
const int MilitiaCombatTactics_COUNT = 2;

// TacticMatchups encodes the rock-paper-scissors combat modifiers.
// PORT-NOTE: the Go map keyed by tacticPair is a table of plain rows (tacticPair has a constructor,
// so it cannot be brace-initialised), searched by TacticMatchups(mine, enemy, &ok).
struct tacticMatchupRow {
    const char *mine;
    const char *enemy;
    real edge;
};

static const tacticMatchupRow tacticMatchupRows[] = {
    {"phalanx_push", "skirmish_harass", 0.14},
    {"phalanx_push", "feigned_retreat", -0.18},
    {"phalanx_push", "flank_cavalry", -0.12},
    {"phalanx_push", "irregular_ambush", -0.06},
    {"flank_cavalry", "phalanx_push", 0.16},
    {"flank_cavalry", "skirmish_harass", 0.15},
    {"flank_cavalry", "shield_wall", -0.14},
    {"flank_cavalry", "irregular_ambush", -0.04},
    {"skirmish_harass", "shield_wall", 0.12},
    {"skirmish_harass", "phalanx_push", -0.10},
    {"skirmish_harass", "flank_cavalry", -0.14},
    {"skirmish_harass", "irregular_ambush", 0.12},
    {"shield_wall", "flank_cavalry", 0.16},
    {"shield_wall", "phalanx_push", 0.08},
    {"shield_wall", "feigned_retreat", 0.14},
    {"shield_wall", "irregular_ambush", 0.10},
    {"feigned_retreat", "phalanx_push", 0.22},
    {"feigned_retreat", "flank_cavalry", 0.12},
    {"feigned_retreat", "shield_wall", -0.16},
    {"feigned_retreat", "irregular_ambush", 0.14},
    {"irregular_ambush", "phalanx_push", 0.10},
    {"irregular_ambush", "flank_cavalry", 0.06},
    {"irregular_ambush", "skirmish_harass", -0.10},
    {"irregular_ambush", "shield_wall", -0.08},
    {"irregular_ambush", "feigned_retreat", -0.12},
    {"chariot_shock", "phalanx_push", 0.24},
    {"phalanx_push", "chariot_shock", -0.20},
    {"chariot_shock", "flank_cavalry", 0.08},
    {"flank_cavalry", "chariot_shock", -0.06},
    {"chariot_shock", "skirmish_harass", -0.22},
    {"skirmish_harass", "chariot_shock", 0.20},
    {"chariot_shock", "irregular_ambush", -0.18},
    {"irregular_ambush", "chariot_shock", 0.16},
    {"chariot_shock", "feigned_retreat", -0.12},
    {"feigned_retreat", "chariot_shock", 0.12},
    {"chariot_shock", "shield_wall", -0.06},
    {"shield_wall", "chariot_shock", 0.06},
};
static const int tacticMatchupRows_COUNT = (int)(sizeof(tacticMatchupRows) / sizeof(tacticMatchupRows[0]));

real TacticMatchups(Str mine, Str enemy, bool *ok) {
    for (int i = 0; i < tacticMatchupRows_COUNT; i++) {
        if (seq(tacticMatchupRows[i].mine, mine) && seq(tacticMatchupRows[i].enemy, enemy)) {
            if (ok != 0) {
                *ok = true;
            }
            return tacticMatchupRows[i].edge;
        }
    }
    if (ok != 0) {
        *ok = false;
    }
    return 0.0;
}

bool isMuddyWeather(Str weather) {
    if (seq(weather, "Heavy Floods") || seq(weather, "Tempestuous Seas") || seq(weather, "Stormy") || seq(weather, "Bountiful Rains")) {
        return true;
    } else {
        return false;
    }
}

bool isHotWeather(Str weather) {
    if (seq(weather, "Severe Drought") || seq(weather, "Dry Spell") || seq(weather, "Drought")) {
        return true;
    } else {
        return false;
    }
}

Str muddyWeatherPhrase(Str weather) {
    if (seq(weather, "Heavy Floods")) {
        return "in heavy floods";
    } else if (seq(weather, "Tempestuous Seas")) {
        return "in tempestuous squalls";
    } else if (seq(weather, "Bountiful Rains")) {
        return "in heavy rain";
    } else {
        return "in stormy weather";
    }
}

Str hotWeatherPhrase(Str weather) {
    if (seq(weather, "Severe Drought")) {
        return "Under severe drought";
    } else if (seq(weather, "Dry Spell")) {
        return "Under this dry spell";
    } else {
        return "Under drought heat";
    }
}

real effectiveCohesion(BattleSideState side) {
    if (side.Cohesion <= 0) {
        return 100.0;
    }
    return Clamp(side.Cohesion, 10.0, 100.0);
}

// CanUseChariotShock reports whether this side can launch a war-chariot shock charge on this ground.
bool CanUseChariotShock(BattleSideState side) {
    return !side.IsMilitiaForce() && side.Chariots >= 5 && !seq(side.Terrain, "pass") && !seq(side.Terrain, "siege");
}

// IsMilitiaForce reports whether this side is composed predominantly of irregular home-defense militia
// (which cannot execute disciplined formations like phalanx_push, shield_wall, flank_cavalry, or feigned_retreat).
bool BattleSideState::IsMilitiaForce() const { return MilitiaTroops > 0 && MilitiaTroops > RegularTroops; }

// AllowedTacticsForSide returns the legal tactic IDs for a side (restricting militia forces to irregular tactics,
// and unlocking chariot_shock when a regular army brings at least 5 war-chariots onto open ground).
StrList AllowedTacticsForSide(BattleSideState side) {
    if (side.IsMilitiaForce()) {
        return listOfN(MilitiaTacticOrder, MilitiaTacticOrder_COUNT);
    }
    if (CanUseChariotShock(side)) {
        return strList(
            "phalanx_push",
            "flank_cavalry",
            "skirmish_harass",
            "shield_wall",
            "feigned_retreat",
            "chariot_shock",
            "orderly_withdraw",
            (Str)0);
    }
    return listOfN(TacticOrder, TacticOrder_COUNT);
}

// AllowedCombatTacticsForSide returns the legal active combat tactic IDs for a side.
StrList AllowedCombatTacticsForSide(BattleSideState side) {
    if (side.IsMilitiaForce()) {
        return listOfN(MilitiaCombatTactics, MilitiaCombatTactics_COUNT);
    }
    if (CanUseChariotShock(side)) {
        return strList(
            "phalanx_push",
            "flank_cavalry",
            "skirmish_harass",
            "shield_wall",
            "feigned_retreat",
            "chariot_shock",
            (Str)0);
    }
    return listOfN(CombatTactics, CombatTactics_COUNT);
}

// CallDefensiveAllies honors defensive alliances when war is declared on defenderID.
StrList CallDefensiveAllies(WorldState *world, Str attackerID, Str defenderID) {
    StrList notes;
    Nation *attacker = world->Nations.get(attackerID);
    Nation *defender = world->Nations.get(defenderID);

    StrList allyIDs = world->AlliesOf(defenderID);
    for (int i = 0; i < allyIDs.len(); i++) {
        Str allyID = allyIDs[i];
        if (seq(allyID, attackerID)) {
            continue;
        }
        Nation *ally = world->Nations.get(allyID);
        if (!ally->Alive || world->AtWar(allyID, attackerID)) {
            continue;
        }

        Int strain = world->AllianceStrain(allyID, defenderID);
        Int allyRel = world->Relations.get(allyID, defenderID);
        if (strain > 0 || allyRel < 10 || ally->Stability < 36.0) {
            world->RemoveAlliance(allyID, defenderID);
            world->UnderminedAlliances.del(world->TruceKey(allyID, defenderID));
            world->AdjustRelation(allyID, defenderID, -20);
            notes.push(sfmt(
                "ALLIANCE UNDERMINED! Amid domestic unrest and distrust toward %s, %s refused to join the war against %s and dissolved the alliance!",
                defender->ShortName, ally->ShortName, attacker->ShortName));
            continue;
        }

        if (world->IsAllied(allyID, attackerID) || ally->Greer.CollapseStage >= 4 || ally->StandingTroops < 1200) {
            world->RemoveAlliance(allyID, defenderID);
            world->AdjustRelation(allyID, defenderID, -25);
            notes.push(sfmt(
                "ALLIANCE BROKEN! %s declined to aid %s against %s.",
                ally->ShortName, defender->ShortName, attacker->ShortName));
            continue;
        }

        world->RemoveTradePact(allyID, attackerID);
        StrList tids = strList(allyID, attackerID, (Str)0);
        for (int j = 0; j < tids.len(); j++) {
            Str tid = tids[j];
            if (world->Tributes.has(tid)) {
                Tribute info = world->Tributes.get(tid);
                if (seq(info.Overlord, allyID) || seq(info.Overlord, attackerID)) {
                    world->Tributes.del(tid);
                }
            }
        }
        world->Truces.del(world->TruceKey(allyID, attackerID));
        // PORT-NOTE: the ids are kept because the pair is stored in the world and the parameters
        // may be temporaries.
        world->Wars.push(MakePair(keep(allyID), keep(attackerID)));
        world->SetRelation(allyID, attackerID, imin(-40, world->Relations.get(allyID, attackerID) - 50));
        Str unrestNote = "";
        if (ally->Stability < 52.0) {
            ally->Stability = Clamp(ally->Stability - 5.0, 5.0, 100.0);
            unrestNote = " (reluctant citizens protested entering a foreign war, -5 Stability)";
        }
        notes.push(sfmt(
            "ALLIANCE HONORED! %s joined the war to defend its ally %s against %s!%s",
            ally->Name, defender->ShortName, attacker->ShortName, unrestNote));
    }
    return notes;
}

// DeputySpring has the player's deputy govern this year for an absent ruler and returns their letter.
// It runs once a year however often it is asked for, including after a save is loaded.
StrList DeputySpring(WorldState *world) {
    if (world->DeputyYear != world->Year) {
        RNG rngStore(world->RNGSeed + (i64)world->Year * 7919);
        RNG *rng = &rngStore;
        StrList letter = RunDeputyCapitalTurn(world->Nations.get(world->PlayerID), world, rng);
        // PORT-NOTE: the letter is stored in the world, so each line is kept.
        world->DeputyLetter.clear();
        for (int i = 0; i < letter.len(); i++) {
            world->DeputyLetter.push(keep(letter[i]));
        }
        world->DeputyYear = world->Year;
    }
    return world->DeputyLetter.toList();
}

// ActionRNG gives the dice for one of the player's council actions. They depend on the year and on
// what has been done in it, so the terminal and the browser throw alike.
RNG ActionRNG(WorldState *world, Str kind) {
    Nation *p = world->Nations.get(world->PlayerID);
    SMap<i64, 4> multMap;
    multMap.set("diplomacy", 31);
    multMap.set("covert", 43);
    multMap.set("religion", 53);
    multMap.set("exchange", 59);
    i64 mult = multMap.get(kind);
    SMap<i64, 4> usedMap;
    usedMap.set("diplomacy", 13);
    usedMap.set("covert", 19);
    usedMap.set("religion", 17);
    usedMap.set("exchange", 23);
    i64 used = usedMap.get(kind);
    real purse = p->Treasury;
    if (seq(kind, "religion")) {
        purse = p->Religion.TempleWealth;
    }
    return RNG(world->RNGSeed + (i64)world->Year * mult + (i64)purse + (i64)world->TurnActionsUsed.len() * used);
}

// MilitiaThreat returns the gravest invasion under way against a realm that its militia may be
// called out for ("besiege_capital" or "conquer_border"), or "" if there is none.
Str MilitiaThreat(WorldState *world, Str nationID) {
    Str threat = "";
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (!seq(c->DefenderID, nationID) || !isMilitiaEligibleObjective(c->Objective)) {
            continue;
        }
        if (seq(c->Objective, "besiege_capital")) {
            return c->Objective;
        }
        threat = c->Objective;
    }
    return threat;
}

// RunDeputyCapitalTurn runs domestic policy via the realm's Deputy when the ruler is away.
StrList RunDeputyCapitalTurn(Nation *nation, WorldState *world, RNG *rng) {
    (void)world;
    Deputy dep = nation->Deputy;
    PolicyState *p = &nation->Policy;
    GreerState g = nation->Greer;
    StrList actions;
    actions.push(sfmt(
        "DISPATCH FROM %s: While you remained in the field, %s (%s, Skill %ld/10) governed in your stead:",
        supper(nation->Capital), dep.Titled(), dep.Personality, dep.Competence));

    if (seq(dep.Personality, "Cautious Steward")) {
        if (g.LastSurplus < 2.0 || g.CollapseStage >= 2) {
            p->CapitalStance = "retrench";
            if (seq(p->WorksFocus, "aqueducts") && nation->UrbanFree >= 350.0 && AqueductCoverage(nation) < 0.95) {
                p->WorksFocus = "roads";
            }
            actions.push("  - Ordered prudent retrenchment to safeguard the treasury and arrest the decay of public works.");
        } else {
            p->CapitalStance = "maintain";
            actions.push("  - Kept existing roads, granaries, and magistracies in repair without costly new works.");
        }
        if (g.SoilFertility < 62.0 && nation->GrainStores > 50.0) {
            p->LandPolicy = "fallow_restoration";
            actions.push("  - Enforced fallow rotation across overworked estates.");
        }
        p->TaxLevel = "moderate";
        p->CoinPolicy = "sound_coin";

    } else if (seq(dep.Personality, "Ambitious Oligarch")) {
        p->LandPolicy = "favor_estates";
        p->SlaveryPolicy = "expand_slavery";
        if (nation->Treasury > 90.0) {
            p->CapitalStance = "expand";
        } else {
            p->CapitalStance = "maintain";
        }
        if (nation->Treasury < 150.0) {
            p->TaxLevel = "heavy";
        } else {
            p->TaxLevel = "moderate";
        }
        actions.push("  - Favored senatorial latifundia estates and laid heavier dues upon smallholders to enrich the grandees.");
        if (seq(p->CapitalStance, "expand")) {
            actions.push("  - Commissioned grand monuments in the capital, adding to the state's yearly upkeep.");
        }

    } else if (seq(dep.Personality, "Populist Reformer")) {
        p->LandPolicy = "favor_smallholders";
        if (nation->Treasury > 120.0) {
            p->TaxLevel = "low";
        } else {
            p->TaxLevel = "moderate";
        }
        p->SlaveryPolicy = "restrict_manumit";
        p->CoinPolicy = "sound_coin";
        actions.push("  - Granted debt relief to freeholding farmers, curbed bondage in favor of manumission, and lightened taxes to popular acclaim.");

    } else if (seq(dep.Personality, "Warhawk")) {
        p->TaxLevel = "heavy";
        p->TechPatronage = "none";
        p->CapitalStance = "maintain";
        MilitaryDoctrine doc = Doctrines(nation->DoctrineID);
        Int headroom = imax(0, nation->MaxLevyPool(doc) - nation->StandingTroops);
        if (nation->Treasury > 80.0 && headroom >= 500) {
            Int addTroops = imin(1500, (headroom / 500) * 500);
            while (addTroops >= 500) {
                real costCoin;
                real costGrain;
                nation->QuoteRecruitCost(addTroops, nation->ServiceTerm, &costCoin, &costGrain);
                if (nation->Treasury >= costCoin + 40.0 && nation->GrainStores >= costGrain + 15.0) {
                    OkMsg recruited = RecruitTroops(nation, addTroops);
                    bool okR = recruited.ok;
                    if (okR) {
                        actions.push(sfmt("  - Levied %s fresh soldiers from the citizenry and raised war taxes to press the campaign.", FormatComma(addTroops)));
                        break;
                    }
                }
                addTroops -= 500;
            }
            if (actions.len() == 1) {
                actions.push("  - Imposed war taxes and diverted funds from the academies to military readiness.");
            }
        } else {
            actions.push("  - Tightened war taxes and drilled the home garrisons.");
        }

    } else if (seq(dep.Personality, "Scholarly Patron")) {
        if (nation->Treasury > 100.0) {
            p->TechPatronage = "generous";
        } else {
            p->TechPatronage = "modest";
        }
        p->CapitalStance = "maintain";
        p->TaxLevel = "moderate";
        actions.push(sfmt("  - Endowed academies and workshops (%s patronage) devoted to %s.", p->TechPatronage, nation->Tech.Focus));

    } else { // Corrupt Favorite
        real skimmed = fmin2(nation->Treasury * 0.18, 45.0);
        nation->Treasury = fmax2(0.0, nation->Treasury - skimmed);
        nation->Stability = Clamp(nation->Stability - 3.0, 0.0, 100.0);
        p->TaxLevel = "heavy";
        if (nation->Treasury < 60.0) {
            p->CoinPolicy = "mild_debase";
            actions.push("  - Secretly debased the coinage while enriching court favorites!");
        } else {
            actions.push(sfmt("  - Diverted ~%.0f %s in 'magistrates' dues' and raised the tax assessments.", skimmed, nation->CurrencyName));
        }
    }

    if (dep.Competence >= 8) {
        nation->Stability = Clamp(nation->Stability + 1.5, 0.0, 100.0);
        actions.push(sfmt("  - %s's steady hand kept the council calm (+1.5 stability).", dep.Name));
    } else if (dep.Competence <= 4 && rng->Float64() < 0.5) {
        nation->Stability = Clamp(nation->Stability - 2.5, 0.0, 100.0);
        actions.push(sfmt("  - Rumors of %s's fumbling administration unsettled citizens (-2.5 stability).", dep.Name));
    }

    return actions;
}

// PORT-NOTE: the Go map subordinateCommanders (used only here) is a file-local table of plain
// rows, read through subordinateCommanders(nationID), which returns an empty list for no realm.
struct subordinateCommandersRow {
    const char *nationID;
    const char *names[3];
};

static const subordinateCommandersRow subordinateCommandersRows[] = {
    {"thalassos", {"Strategos Klearchos", "Navarch Phormion", "Strategos Nikias"}},
    {"orestia", {"Legate Quintus", "Tribune Cassius", "Legate Aurelius"}},
    {"kratos", {"Harmost Pausanias", "Polemarch Lysander", "Harmost Archidamus"}},
    {"ardasha", {"Satrap Datis", "Commander Hydarnes", "Satrap Tissaphernes"}},
    {"qart_melqart", {"Boetharch Hasdrubal", "Admiral Maharbal", "Boetharch Gisgo"}},
    {"veldria", {"War-Chief Cael", "Hearth-Lord Torin", "War-Chief Corvus"}},
    {"solyma", {"Captain Amenem", "Templar-Guard Seti", "Captain Horus"}},
};
static const int subordinateCommandersRows_COUNT = (int)(sizeof(subordinateCommandersRows) / sizeof(subordinateCommandersRows[0]));

LOCAL StrList subordinateCommanders(Str nationID) {
    StrList r;
    for (int i = 0; i < subordinateCommandersRows_COUNT; i++) {
        if (seq(subordinateCommandersRows[i].nationID, nationID)) {
            for (int j = 0; j < 3; j++) {
                r.push(subordinateCommandersRows[i].names[j]);
            }
            break;
        }
    }
    return r;
}

// PickCampaignCommander assigns the realm's primary General if free, or a distinct subordinate officer
// when the primary General is already leading another active campaign.
Str PickCampaignCommander(WorldState *world, Nation *nation) {
    SMap<bool, 32> used; // one key at most for each campaign in the world
    used.make();
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (seq(c->AttackerID, nation->ID) && !seq(c->GeneralName, "")) {
            used.set(c->GeneralName, true);
        }
    }
    if (!used.get(nation->General.Name)) {
        return nation->General.Name;
    }
    StrList cands = subordinateCommanders(nation->ID);
    for (int i = 0; i < cands.len(); i++) {
        Str cand = cands[i];
        if (!used.get(cand)) {
            return cand;
        }
    }
    return sfmt("Field Legate of %s", nation->Capital);
}

real doctrineTacticFit(Str docID, Str tactic) {
    MilitaryDoctrine doc = Doctrines(docID);
    if (seq(tactic, "phalanx_push")) {
        return doc.HeavyInfantry;
    } else if (seq(tactic, "flank_cavalry")) {
        return doc.Cavalry * 0.75 + doc.LightInfantry * 0.25;
    } else if (seq(tactic, "skirmish_harass")) {
        return doc.LightInfantry * 0.80 + doc.Cavalry * 0.20;
    } else if (seq(tactic, "shield_wall")) {
        return doc.HeavyInfantry * 0.65 + 0.45;
    } else if (seq(tactic, "feigned_retreat")) {
        return (doc.Cavalry + doc.LightInfantry) * 0.52;
    } else if (seq(tactic, "irregular_ambush")) {
        return doc.LightInfantry * 0.85 + 0.10;
    } else if (seq(tactic, "chariot_shock")) {
        return doc.Cavalry * 0.70 + 0.35;
    } else {
        return 0.85;
    }
}

Str bestKeyByScore(StrList order, const SMap<real, 16> &scores) {
    Str best = order[0];
    real bestVal = scores.get(best);
    for (int i = 1; i < order.len(); i++) {
        Str k = order[i];
        if (scores.get(k) > bestVal) {
            best = k;
            bestVal = scores.get(k);
        }
    }
    return best;
}

SMap<real, 16> scoreGeneralTactics(BattleSideState me, BattleSideState enemy, Str terrain, List<BattleRoundReport> prevReports) {
    MilitaryDoctrine doc = Doctrines(me.DoctrineID);
    MilitaryDoctrine enemyDoc = Doctrines(enemy.DoctrineID);

    StrList allowed = AllowedCombatTacticsForSide(me);
    SMap<real, 16> weights;
    weights.make();
    for (int i = 0; i < allowed.len(); i++) {
        Str t = allowed[i];
        weights.set(t, goPow(doctrineTacticFit(me.DoctrineID, t), 3.0));
    }

    if (me.IsMilitiaForce()) {
        if (seq(terrain, "hills") || seq(terrain, "pass") || seq(terrain, "river") || seq(terrain, "siege")) {
            weights.at("irregular_ambush") *= 1.35;
            weights.at("skirmish_harass") *= 1.15;
        } else if (seq(terrain, "plain") || seq(terrain, "coastal")) {
            weights.at("skirmish_harass") *= 1.35;
        }
        if (enemyDoc.HeavyInfantry >= 1.20) {
            weights.at("irregular_ambush") *= 1.25;
        }
        if (enemy.Fortifications >= 45.0) {
            weights.at("skirmish_harass") *= 1.30;
        }
        if (prevReports.len() > 0 && me.CommanderSkill >= 7) {
            BattleRoundReport last = prevReports[prevReports.len() - 1];
            Str enemyPrev = last.AttackerTactic;
            for (int i = 0; i < allowed.len(); i++) {
                Str t = allowed[i];
                bool ok;
                real edge = TacticMatchups(t, enemyPrev, &ok);
                if (edge > 0.0) {
                    weights.at(t) *= 1.0 + edge * 2.0;
                } else if (edge < 0.0) {
                    weights.at(t) *= fmax2(0.65, 1.0 + edge * 1.5);
                }
            }
        }
        return weights;
    }

    weights.at("feigned_retreat") *= 0.65 + ((real)me.CommanderSkill / 20.0);
    if ((me.Training < 62.0 || me.Morale < 48.0) && !seq(me.CommanderTrait, "Reckless")) {
        weights.at("feigned_retreat") *= 0.20;
    }

    if (seq(terrain, "pass") || seq(terrain, "river") || seq(terrain, "siege")) {
        weights.at("shield_wall") *= 1.45;
        weights.at("flank_cavalry") *= 0.45;
    } else if (seq(terrain, "plain")) {
        weights.at("flank_cavalry") *= 1.30;
    } else if (seq(terrain, "hills")) {
        weights.at("skirmish_harass") *= 1.35;
        weights.at("shield_wall") *= 1.20;
    }

    if (me.Fortifications >= 45.0) {
        weights.at("shield_wall") *= 1.0 + (me.Fortifications / 220.0);
    }
    if ((real)me.Troops < (real)enemy.Troops * 0.90) {
        weights.at("shield_wall") *= 1.30;
        weights.at("phalanx_push") *= 0.85;
    } else if (me.Fortifications == 0.0 && (real)me.Troops >= (real)enemy.Troops * 1.35) {
        // On offense with clear numerical superiority, press the attack rather than turtling
        weights.at("phalanx_push") *= 1.40;
        if (doc.Cavalry >= 1.05) {
            weights.at("flank_cavalry") *= 1.45;
        }
        weights.at("shield_wall") *= 0.68;
    }

    real skillScale = fmax2(0.0, (real)(me.CommanderSkill - 5) / 5.0);
    if (skillScale > 0.0) {
        if (enemyDoc.Cavalry >= 1.25) {
            weights.at("shield_wall") *= 1.0 + 0.50 * skillScale;
            weights.at("phalanx_push") *= 1.0 - 0.25 * skillScale;
        }
        if (enemyDoc.HeavyInfantry >= 1.25 && doc.Cavalry >= 1.05) {
            weights.at("flank_cavalry") *= 1.0 + 0.35 * skillScale;
        }
        if (enemy.Fortifications >= 55.0 && doc.LightInfantry >= 1.05) {
            weights.at("skirmish_harass") *= 1.0 + 0.35 * skillScale;
        }
    }

    if (prevReports.len() > 0 && me.CommanderSkill >= 7) {
        BattleRoundReport last = prevReports[prevReports.len() - 1];
        Str enemyPrev = last.DefenderTactic;
        if (me.IsDefender) {
            enemyPrev = last.AttackerTactic;
        }
        for (int i = 0; i < allowed.len(); i++) {
            Str t = allowed[i];
            bool ok;
            real edge = TacticMatchups(t, enemyPrev, &ok);
            if (edge > 0.0) {
                weights.at(t) *= 1.0 + edge * 2.0;
            } else if (edge < 0.0) {
                weights.at(t) *= fmax2(0.65, 1.0 + edge * 1.5);
            }
        }
    }

    // Mounted wings, weather, cohesion, fatigue, and missile depletion
    real cavRatio = (real)me.FastCavalry / (real)imax(800, me.Troops);
    if (me.FastCavalry > 0) {
        weights.at("flank_cavalry") *= 1.0 + Clamp(cavRatio * 0.35, 0.0, 0.25);
        weights.at("skirmish_harass") *= 1.0 + Clamp(cavRatio * 0.20, 0.0, 0.15);
    }
    bool hasCh = weights.has("chariot_shock");
    if (hasCh) {
        real chScale = Clamp((real)me.Chariots * 35.0 / (real)imax(800, me.Troops), 0.45, 1.35);
        weights.at("chariot_shock") *= 0.85 + chScale * 0.45;
        if (seq(terrain, "plain") && !isMuddyWeather(me.Weather)) {
            if (prevReports.len() == 0) {
                weights.at("chariot_shock") *= 1.65;
            } else {
                weights.at("chariot_shock") *= 1.20;
            }
            if (enemyDoc.HeavyInfantry >= 1.10) {
                weights.at("chariot_shock") *= 1.35;
            }
        }
        if (isMuddyWeather(me.Weather)) {
            weights.at("chariot_shock") *= 0.12;
        }
        if (seq(terrain, "hills")) {
            weights.at("chariot_shock") *= 0.20;
        } else if (seq(terrain, "river")) {
            weights.at("chariot_shock") *= 0.35;
        }
        if (enemyDoc.LightInfantry >= 1.20) {
            weights.at("chariot_shock") *= 0.45;
        }
        if (seq(enemy.DoctrineID, "roman") && enemy.Training >= 72.0) {
            weights.at("chariot_shock") *= 0.40;
        }
    }
    real myCoh = effectiveCohesion(me);
    real enemyCoh = effectiveCohesion(enemy);
    if (myCoh < 62.0) {
        weights.at("shield_wall") *= 1.35;
        weights.at("phalanx_push") *= 0.78;
    }
    if (enemyCoh < 65.0) {
        weights.at("flank_cavalry") *= 1.35;
    }
    if (isHotWeather(me.Weather) && me.Fatigue > 25.0) {
        weights.at("phalanx_push") *= 0.80;
        weights.at("shield_wall") *= 1.15;
    }
    if (me.SkirmishRounds >= 2) {
        weights.at("skirmish_harass") *= 0.70;
    }

    if (seq(me.CommanderTrait, "Aggressive")) {
        weights.at("phalanx_push") *= 1.35;
        weights.at("flank_cavalry") *= 1.30;
        weights.at("shield_wall") *= 0.70;
    } else if (seq(me.CommanderTrait, "Cautious")) {
        weights.at("shield_wall") *= 1.50;
        weights.at("skirmish_harass") *= 1.25;
        weights.at("feigned_retreat") *= 0.45;
    } else if (seq(me.CommanderTrait, "Tactician")) {
        weights.at("feigned_retreat") *= 1.35;
        weights.at("flank_cavalry") *= 1.20;
        weights.at("skirmish_harass") *= 1.15;
    } else if (seq(me.CommanderTrait, "Siegecraft")) {
        weights.at("shield_wall") *= 1.35;
        weights.at("phalanx_push") *= 1.20;
        if (seq(terrain, "siege") || me.Fortifications >= 50.0) {
            weights.at("shield_wall") *= 1.15;
        }
    } else if (seq(me.CommanderTrait, "Inspirational")) {
        weights.at("phalanx_push") *= 1.30;
        weights.at("shield_wall") *= 1.15;
    } else if (seq(me.CommanderTrait, "Reckless")) {
        weights.at("phalanx_push") *= 1.45;
        weights.at("feigned_retreat") *= 1.30;
        weights.at("shield_wall") *= 0.45;
    }

    return weights;
}

// ChooseGeneralTactic selects a battle tactic based on doctrine fit, trait, terrain, enemy, and state.
Str ChooseGeneralTactic(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, RNG *rng, List<BattleRoundReport> prevReports) {
    bool hopelessOdds = me.Troops > 0 &&
        (real)enemy.Troops >= (real)me.Troops * 4.0 &&
        !seq(me.CommanderTrait, "Reckless") &&
        !((seq(terrain, "siege") || seq(terrain, "pass")) && me.Fortifications >= 60.0);
    if (roundNum == 1 && hopelessOdds) {
        real withdrawChance = 0.25;
        if (seq(me.CommanderTrait, "Cautious")) {
            withdrawChance = 0.65;
        } else if (me.CommanderSkill >= 7) {
            withdrawChance = 0.45;
        }
        if (rng->Float64() < withdrawChance) {
            return "orderly_withdraw";
        }
    }

    if (roundNum >= 2 && (me.Morale < 28.0 || (real)me.Troops < (real)me.InitialTroops * 0.42)) {
        if (!seq(me.CommanderTrait, "Reckless") && (seq(me.CommanderTrait, "Cautious") || rng->Float64() < 0.55)) {
            return "orderly_withdraw";
        }
    }

    StrList allowed = AllowedCombatTacticsForSide(me);
    SMap<real, 16> weights = scoreGeneralTactics(me, enemy, terrain, prevReports);
    if (me.CommanderSkill >= 8 && rng->Float64() < 0.65) {
        return bestKeyByScore(allowed, weights);
    }

    List<real> probs;
    probs.resize(allowed.len());
    for (int i = 0; i < allowed.len(); i++) {
        Str c = allowed[i];
        probs[i] = fmax2(0.05, weights.get(c));
    }
    return rngWeightedPick(rng, allowed, probs);
}

Str titleFirst(Str s) {
    if (seq(s, "")) {
        return "";
    }
    return scat(supper(ssub(s, 0, 1)), sfrom(s, 1));
}

// AdviseBattleTactic returns (recommendedTacticID, adviceText) from the player's general.
void AdviseBattleTactic(BattleSideState me, BattleSideState enemy, Str terrain, Int roundNum, List<BattleRoundReport> prevReports, Str *out1, Str *out2) {
    MilitaryDoctrine doc = Doctrines(me.DoctrineID);
    MilitaryDoctrine enemyDoc = Doctrines(enemy.DoctrineID);
    Str myDocLbl = titleFirst(me.DoctrineID);
    Str enemyDocLbl = titleFirst(enemy.DoctrineID);

    SMap<Str, 8> terrainPhrases;
    terrainPhrases.set("plain", "on open plains");
    terrainPhrases.set("pass", "in a narrow pass");
    terrainPhrases.set("river", "at a river crossing");
    terrainPhrases.set("hills", "in broken hills");
    terrainPhrases.set("coastal", "on coastal ground");
    terrainPhrases.set("siege", "in a siege");
    bool ok = terrainPhrases.has(terrain);
    Str terPhrase = "";
    if (ok) {
        terPhrase = terrainPhrases.get(terrain);
    }
    if (!ok) {
        terPhrase = sfmt("on %s ground", terrain);
    }

    bool hopelessOdds = me.Troops > 0 &&
        (real)enemy.Troops >= (real)me.Troops * 3.5 &&
        !seq(me.CommanderTrait, "Reckless") &&
        !((seq(terrain, "siege") || seq(terrain, "pass")) && me.Fortifications >= 65.0);
    bool shouldWithdraw = hopelessOdds || (roundNum >= 2 &&
        (me.Morale < 28.0 || (real)me.Troops < (real)me.InitialTroops * 0.42) &&
        !seq(me.CommanderTrait, "Reckless"));

    Str rec = "orderly_withdraw";
    if (!shouldWithdraw) {
        SMap<real, 16> weights = scoreGeneralTactics(me, enemy, terrain, prevReports);
        rec = bestKeyByScore(AllowedCombatTacticsForSide(me), weights);
    }

    real myTer = doc.TerrainBonuses.get(terrain);
    real enemyTer = enemyDoc.TerrainBonuses.get(terrain);

    Str deficiency = "";
    if (doc.Cavalry <= 0.85 && (seq(terrain, "plain") || enemyDoc.Cavalry >= 1.25)) {
        deficiency = sfmt("our %s doctrine lacks strong cavalry", myDocLbl);
    } else if (doc.HeavyInfantry <= 0.95 && (enemyDoc.HeavyInfantry >= 1.25 || seq(terrain, "pass") || seq(terrain, "river"))) {
        deficiency = sfmt("our %s infantry is lighter in a head-on clash", myDocLbl);
    } else if (doc.Siege <= 0.85 && seq(terrain, "siege")) {
        deficiency = sfmt("our %s tradition is weak in siegecraft", myDocLbl);
    } else if (doc.LightInfantry <= 0.85 && (seq(terrain, "hills") || enemy.Fortifications >= 55.0)) {
        deficiency = sfmt("our %s host is short on skirmishers", myDocLbl);
    }

    Str s1 = "";
    if (enemyTer - myTer >= 0.10) {
        if (me.CommanderSkill >= 6 && !seq(deficiency, "")) {
            s1 = sfmt("%s's %s doctrine excels %s (%+.0f%% vs our %+.0f%%), while %s.",
                enemy.Name, enemyDocLbl, terPhrase, enemyTer * 100, myTer * 100, deficiency);
        } else {
            s1 = sfmt("%s's %s doctrine has the edge %s (%+.0f%% vs our %+.0f%%).",
                enemy.Name, enemyDocLbl, terPhrase, enemyTer * 100, myTer * 100);
        }
    } else if (myTer <= -0.05) {
        Str suffix = ".";
        if (!seq(deficiency, "")) {
            suffix = sfmt(", where %s.", deficiency);
        }
        s1 = sfmt("Our %s formations struggle %s (%+.0f%%)%s", myDocLbl, terPhrase, myTer * 100, suffix);
    } else if (myTer - enemyTer >= 0.10) {
        s1 = sfmt("Fighting %s favors our %s doctrine (%+.0f%% vs their %+.0f%%).",
            terPhrase, myDocLbl, myTer * 100, enemyTer * 100);
    } else if (enemyDoc.Cavalry >= 1.25 && doc.Cavalry <= 0.85 && !seq(deficiency, "")) {
        s1 = sfmt("%s's %s cavalry threatens our wings, where %s.", enemy.Name, enemyDocLbl, deficiency);
    } else if (enemyDoc.HeavyInfantry >= 1.25 && doc.HeavyInfantry <= 0.95) {
        s1 = sfmt("%s's %s heavy line outmatches ours in a direct clash.", enemy.Name, enemyDocLbl);
    } else if (!seq(deficiency, "")) {
        s1 = sfmt("Keep in mind %s against %s's %s host.", deficiency, enemy.Name, enemyDocLbl);
    } else {
        s1 = sfmt("Our %s host meets %s's %s army %s.", myDocLbl, enemy.Name, enemyDocLbl, terPhrase);
    }

    Str recName = Tactics(rec).Name;
    if (seq(rec, "orderly_withdraw")) {
        Str s2 = "";
        if (hopelessOdds) {
            s2 = sfmt(
                "We are hopelessly outnumbered (%s vs %s) and court destruction in a pitched battle; I advise %s to preserve the army for another season.",
                FormatComma(me.Troops), FormatComma(enemy.Troops), recName);
        } else {
            s2 = sfmt(
                "With %s troops remaining and morale at %.0f, I advise %s to preserve the army for another season.",
                FormatComma(me.Troops), me.Morale, recName);
        }
        *out1 = rec;
        *out2 = scat3(s1, " ", s2);
        return;
    }

    Str enemyPrev = "";
    if (prevReports.len() > 0) {
        BattleRoundReport last = prevReports[prevReports.len() - 1];
        if (me.IsDefender) {
            enemyPrev = last.AttackerTactic;
        } else {
            enemyPrev = last.DefenderTactic;
        }
    }

    StrList contextBits;
    if ((real)me.Troops < (real)enemy.Troops * 0.88) {
        contextBits.push(sfmt("we are outnumbered (%s vs %s)", FormatComma(me.Troops), FormatComma(enemy.Troops)));
    } else if ((real)me.Troops > (real)enemy.Troops * 1.18) {
        contextBits.push(sfmt("we outnumber them (%s vs %s)", FormatComma(me.Troops), FormatComma(enemy.Troops)));
    }

    if (me.Fortifications >= 45.0 && seq(rec, "shield_wall")) {
        contextBits.push(sfmt("our fortifications (%.0f) bolster the line", me.Fortifications));
    } else if (enemy.Fortifications >= 55.0 && seq(rec, "skirmish_harass")) {
        contextBits.push(sfmt("their fortifications (%.0f) anchor their defense", enemy.Fortifications));
    }

    if (me.Training - enemy.Training >= 12.0) {
        contextBits.push(sfmt("we hold a training edge (%.0f vs %.0f)", me.Training, enemy.Training));
    } else if (enemy.Training - me.Training >= 12.0) {
        contextBits.push(sfmt("they hold a training edge (%.0f vs %.0f)", enemy.Training, me.Training));
    }

    if (contextBits.len() < 2) {
        if (effectiveCohesion(enemy) < 65.0 && seq(rec, "flank_cavalry")) {
            contextBits.push(sfmt("their ranks are disordered (cohesion %.0f)", effectiveCohesion(enemy)));
        } else if (effectiveCohesion(me) < 62.0) {
            contextBits.push(sfmt("our formation is shaken (cohesion %.0f)", effectiveCohesion(me)));
        } else if (me.Fatigue >= 40.0) {
            contextBits.push(sfmt("our soldiers are growing weary (fatigue %.0f)", me.Fatigue));
        } else if (me.Morale < 48.0) {
            contextBits.push(sfmt("our morale is shaken (%.0f)", me.Morale));
        } else if (enemy.Morale < 45.0) {
            contextBits.push(sfmt("their morale is wavering (%.0f)", enemy.Morale));
        }
    }
    if (contextBits.len() > 2) {
        contextBits = contextBits.slice(0, 2);
    }

    Str purpose = "";
    if (seq(rec, "shield_wall")) {
        bool matchOk;
        if (effectiveCohesion(me) < 62.0) {
            purpose = "to steady our disordered ranks (+8 cohesion) and cut casualties by 25%";
        } else if (!seq(enemyPrev, "") && TacticMatchups("shield_wall", enemyPrev, &matchOk) > 0 && me.CommanderSkill >= 7) {
            purpose = sfmt("to counter their %s and cut losses by 25%%", slower(Tactics(enemyPrev).Name));
        } else if (enemyDoc.Cavalry >= 1.25 && me.CommanderSkill >= 6) {
            purpose = "to blunt their flanking cavalry and cut casualties by 25%";
        } else {
            purpose = "to anchor the line and cut losses by 25%";
        }
    } else if (seq(rec, "phalanx_push")) {
        if (enemyDoc.LightInfantry >= 1.20 && me.CommanderSkill >= 6) {
            purpose = "to smash through their skirmishers with heavy infantry shock";
        } else {
            purpose = "to press our heavy-infantry shock advantage";
        }
    } else if (seq(rec, "flank_cavalry")) {
        if (effectiveCohesion(enemy) < 65.0) {
            purpose = "to ride down their disordered ranks before they can dress the line";
        } else if (enemyDoc.HeavyInfantry >= 1.25 && me.CommanderSkill >= 6) {
            purpose = "to turn their heavy infantry wings";
        } else {
            purpose = "to envelop their flanks with our cavalry";
        }
    } else if (seq(rec, "skirmish_harass")) {
        if (enemy.Fortifications >= 55.0 || seq(enemyPrev, "shield_wall")) {
            purpose = "to wear down their entrenched line from range";
        } else {
            purpose = "to disorder their ranks with missile volleys";
        }
    } else if (seq(rec, "chariot_shock")) {
        purpose = "to hurl our war-chariots across the plain and shatter their dense formation";
    } else if (seq(rec, "irregular_ambush")) {
        purpose = "to turn our militia's knowledge of the local country against their columns without hazarding close-order formations";
    } else {
        purpose = "to draw their advancing ranks into a prepared ambush";
    }

    Str weatherNote = "";
    if (me.Chariots >= 5 && isMuddyWeather(me.Weather)) {
        weatherNote = sfmt(" Beware launching war-chariots %s—the wheels will mire in the mud.", muddyWeatherPhrase(me.Weather));
    } else if (isHotWeather(me.Weather) && doc.HeavyInfantry >= 1.15) {
        weatherNote = sfmt(" %s, heavy armored lines will tire quickly.", hotWeatherPhrase(me.Weather));
    }

    Str s2 = "";
    if (contextBits.len() > 0) {
        s2 = sfmt("Since %s, I advise %s %s.%s", sjoin(contextBits, " and "), recName, purpose, weatherNote);
    } else {
        s2 = sfmt("I advise %s %s.%s", recName, purpose, weatherNote);
    }
    *out1 = rec;
    *out2 = scat3(s1, " ", s2);
}
