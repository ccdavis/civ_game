// sickness.cpp - translation of internal/game/sickness.go.
#include "api.h"

// Sickness in armies.
//
// The figures follow what is known of classical armies. Rosenstein puts ordinary deaths from disease
// in the legions of the Republic at some two or three in a hundred a year: fewer than in later ages,
// for many of the diseases that ravaged those had yet to appear. The great killer was the siege, where an
// army lay for months in its own filth. Before Potidaea in 430 BC, 1,050 of 4,000 Athenians died in
// forty days, and sickness destroyed the Carthaginian army outside Syracuse in 396 BC.

//
// Many more fall sick than die. Now and then enough are laid up when a battle comes to be missed: they
// sit out its first round, neither fighting nor falling, and are back in the ranks for the second.

// An epidemic in camp kills between these shares of the army.
// (outbreakLow and outbreakHigh are declared in consts.h and defined in consts.cpp.)

// PORT-NOTE: Go's positional literal campRisk{low, high, outbreak, laidUp}.
LOCAL campRisk riskFor_risk(real low, real high, real outbreak, real laidUp) {
    campRisk r;
    r.low = low;
    r.high = high;
    r.outbreak = outbreak;
    r.laidUp = laidUp;
    return r;
}

campRisk riskFor(Campaign *c) {
    if (c->MarchYearsLeft > 0) {
        return riskFor_risk(0.010, 0.025, 0.03, 0); // on the road, never long in one camp
    } else if (seq(c->Objective, "besiege_capital")) {
        // Worse the longer the siege drags on.
        return riskFor_risk(0.020, 0.050, fmin2(0.24, 0.12 + 0.06 * (real)c->TurnsActive), 0.30);
    } else if (seq(c->Objective, "conquer_border")) {
        return riskFor_risk(0.015, 0.035, 0.05, 0.18);
    }
    return riskFor_risk(0.005, 0.015, 0.02, 0.10); // raiders are soon home
}

// campCare is how far medicine and orderly camps lower the risk: 1 is no help at all.
real campCare(Nation *n) {
    real care = 1.0 - 0.08 * (real)imin(5, n->Tech.Philosophy);
    if (seq(n->DoctrineID, "roman")) { // the entrenched camp, with its latrines and clean water
        care *= 0.8;
    }
    return care;
}

// campaignSickness takes the year's toll of disease from every army in the field, before the
// season's battles are fought. It returns what the player should hear of their own armies, and news of
// epidemics in other camps.
void WorldState::campaignSickness(StrList *player, StrList *news) {
    int i;
    // PORT-NOTE: Go's named results start out nil.
    *player = StrList();
    *news = StrList();
    // Its own dice, so that the health of armies does not disturb the rest of the year's fortunes.
    RNG rngStore(RNGSeed + (i64)Year * 6151 + 77);
    RNG *rng = &rngStore;
    unfitAtHome.make();
    for (i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        c->SickThisYear = 0;
        c->unfit = 0;
        Nation *atk = Nations.get(c->AttackerID);
        Nation *dfn = Nations.get(c->DefenderID);
        if (atk == 0 || dfn == 0 || !atk->Alive || c->TroopsCommitted <= 0) {
            continue;
        }
        campRisk risk = riskFor(c);
        real care = campCare(atk);
        real hungerMult = 1.0;
        if (c->SupplyLevel > 0 && c->SupplyLevel < 68.0) {
            hungerMult = 1.0 + (68.0 - c->SupplyLevel) * 0.015;
        }
        if (seq(c->SupplyMode, "forage")) {
            hungerMult *= 1.15;
        }
        real share = rng->Uniform(risk.low, risk.high) * hungerMult;
        bool epidemic = rng->Float64() < fmin2(0.85, risk.outbreak * care * hungerMult);
        if (epidemic) {
            share += rng->Uniform(outbreakLow, outbreakHigh);
        }
        real laidUp = 0.0;
        if (epidemic) {
            laidUp = rng->Uniform(0.15, 0.35);
        } else if (rng->Float64() < risk.laidUp * care) {
            laidUp = rng->Uniform(0.05, 0.18);
        }
        Int before = c->TroopsCommitted;
        Int dead = realToInt((real)before * share * care);
        c->unfit = realToInt((real)(before - dead) * laidUp * care);
        if (dead <= 0) {
            continue;
        }
        c->TroopsCommitted -= dead;
        c->DeadOfSickness += dead;
        atk->loseToDisease(dead);
        atk->BattleDeathsThisYearK += (real)dead / 1000.0;

        Str where = scat("in the field against ", dfn->ShortName);
        if (c->MarchYearsLeft > 0) {
            where = scat("on the march to ", dfn->ShortName);
        } else if (seq(c->Objective, "besiege_capital")) {
            where = scat("before the walls of ", dfn->Capital);
        }
        if (epidemic) {
            c->SickThisYear = dead;
            Str line = sfmt("SICKNESS IN THE CAMP! Camp fever and flux swept %s's host %s, carrying off %s of its %s soldiers.",
                            atk->ShortName, where, FormatComma(dead), FormatComma(before));
            if (seq(atk->ID, PlayerID)) {
                player->push(line);
                Chronicle.push(sfmt("Year %ld: %s", Year, line));
            } else {
                news->push(line);
            }
        } else if (seq(atk->ID, PlayerID)) {
            player->push(sfmt("Camp sickness carried off %s of our soldiers %s.", FormatComma(dead), where));
        }
    }
    // The defenders can be sick too, above all when they are shut up behind their walls.
    for (i = 0; i < NATION_COUNT; i++) {
        Str id = NationOrder[i];
        real chance = 0.0;
        for (int j = 0; j < Campaigns.len(); j++) {
            Campaign *c = Campaigns[j];
            if (seq(c->DefenderID, id) && c->MarchYearsLeft == 0) {
                chance = fmax2(chance, 0.08);
                if (seq(c->Objective, "besiege_capital")) {
                    chance = 0.20;
                }
            }
        }
        Nation *n = Nations.get(id);
        if (n != 0 && chance > 0) {
            real care = campCare(n);
            if (rng->Float64() < chance * care) {
                unfitAtHome.set(id, rng->Uniform(0.04, 0.14) * care);
            }
        }
    }
}

// battleFought sends the sick of both sides back to duty: they miss one battle's first round only.
void WorldState::battleFought(Campaign *c) {
    c->unfit = 0;
    unfitAtHome.del(c->DefenderID);
}

// SickWords tells the player who on either side is too sick to fight the first round of a battle.
Str BattleEvent::SickWords() const {
    Int ours = AttackerSick;
    Int theirs = DefenderSick;
    if (seq(PlayerSide, "defender")) {
        Int swap = ours;
        ours = theirs;
        theirs = swap;
    }
    Str out = "";
    if (ours > 0) {
        out = scat(out, sfmt(" %s of our soldiers are sick and unfit for the opening round.", FormatComma(ours)));
    }
    if (theirs > 0) {
        out = scat(out, sfmt(" %s of the enemy lie sick as well and will miss it.", FormatComma(theirs)));
        if (ours == 0) {
            out = sfmt(" %s of the enemy lie sick and unfit for the opening round.", FormatComma(theirs));
        }
    }
    return out;
}

// loseToDisease removes dead soldiers from a realm's strength, from every age of service alike.
void Nation::loseToDisease(Int dead) {
    dead = imin(dead, StandingTroops);
    StandingTroops -= dead;
    RemoveTroopsProportionally(dead);
}

// plagueInTheRanks makes the army share in a plague at home: soldiers die at the same rate as the
// people. Those in the field are not spared, for reinforcements and supplies bring the sickness with
// them, as they did from Athens to the camp at Potidaea. It returns how many died.
Int WorldState::plagueInTheRanks(Nation *n, real share) {
    int i;
    Int dead = realToInt(goRound((real)n->StandingTroops * share));
    for (i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        if (seq(c->AttackerID, n->ID)) {
            Int lost = realToInt(goRound((real)c->TroopsCommitted * share));
            c->TroopsCommitted -= lost;
            c->DeadOfSickness += lost;
        }
    }
    for (i = 0; i < ReturningArmies.len(); i++) {
        ReturningArmy *r = &ReturningArmies[i];
        if (seq(r->NationID, n->ID)) {
            r->Troops -= realToInt(goRound((real)r->Troops * share));
        }
    }
    n->loseToDisease(dead);
    return dead;
}
