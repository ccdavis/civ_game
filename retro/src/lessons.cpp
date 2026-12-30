// lessons.cpp - translation of internal/game/lessons.go.
#include "api.h"

// What a realm learns from attacks that fail.
//
// A realm does not know how good a neighbour's army is until it has fought it, so its first
// attacks are made on hope. After three failed attacks in a row against the same foe it holds
// back: it sends no army against that foe until its own soldiers are nearly as well drilled and
// clearly more numerous than the foe's home army. Each further failure makes it more cautious.
//
// While it holds back it decides afresh each year, with some chance in it: march again if it
// believes (not always rightly) that it can now win, sue for peace, or wait and keep drilling.

// FailedAttacksOn returns how many attacks in a row this realm has lost against foeID.
Int Nation::FailedAttacksOn(Str foeID) { return FailedAttacks.get(foeID); }

// RecordAttackOutcome updates what the attacker has learned about the defender. It returns a line
// for the chronicle when a computer-run realm reaches the point of holding back, or "".
Str RecordAttackOutcome(WorldState *world, Str attackerID, Str defenderID, bool attackerWon, bool attackerLost) {
    Nation *atk = world->Nations.get(attackerID);
    Nation *dfn = world->Nations.get(defenderID);
    if (atk == 0 || dfn == 0) {
        return "";
    }
    if (attackerWon) {
        atk->FailedAttacks.del(defenderID);
    } else if (attackerLost) {
        if (atk->FailedAttacks.isNil()) {
            atk->FailedAttacks.make();
        }
        atk->FailedAttacks.at(defenderID)++;
        if (atk->FailedAttacks.get(defenderID) == ChastenedAfter && atk->Alive && dfn->Alive && !seq(attackerID, world->PlayerID)) {
            return sfmt(
                "%s has now failed three times running against %s; chastened by defeat, its commanders will mount no fresh expedition until their soldiers are better drilled and stronger in number.",
                atk->ShortName, dfn->ShortName);
        }
    }
    return "";
}

// HomeTroops returns the soldiers a realm has at home: not committed to campaigns abroad and not
// on the road back from a distant one.
Int WorldState::HomeTroops(Str nationID) {
    Nation *n = Nations.get(nationID);
    if (n == 0) {
        return 0;
    }
    Int away = 0;
    for (int i = 0; i < Campaigns.len(); i++) {
        Campaign *c = Campaigns[i];
        if (seq(c->AttackerID, nationID)) {
            away += c->TroopsCommitted;
        }
    }
    return imax(0, n->StandingTroops - away - TroopsOnRoadHome(nationID));
}

// ReadyToAttack reports whether a computer-run realm should send commit soldiers against foe.
// Until it has failed ChastenedAfter times in a row it attacks freely.
bool ReadyToAttack(WorldState *world, Nation *atk, Nation *foe, Int commit) {
    Int streak = atk->FailedAttacksOn(foe->ID);
    if (streak < ChastenedAfter) {
        return true;
    }
    real further = (real)(streak - ChastenedAfter);
    real allowedDrillGap = fmax2(0.0, 10.0 - 3.0 * further);
    if (foe->ArmyTraining - atk->ArmyTraining > allowedDrillGap) {
        return false;
    }
    real needed = (real)world->HomeTroops(foe->ID) * (1.2 + 0.2 * further);
    return (real)commit >= needed;
}

// BelievesReadyToAttack is ReadyToAttack as the realm's own commanders judge it. They misjudge
// the foe's drill by up to eight points and its numbers by up to a fifth either way, so a beaten
// realm sometimes marches again too soon and sometimes waits longer than it need.
bool BelievesReadyToAttack(WorldState *world, Nation *atk, Nation *foe, Int commit, RNG *rng) {
    Int streak = atk->FailedAttacksOn(foe->ID);
    if (streak < ChastenedAfter) {
        return true;
    }
    real further = (real)(streak - ChastenedAfter);
    real believedDrill = foe->ArmyTraining + rng->Uniform(-8.0, 8.0);
    if (believedDrill - atk->ArmyTraining > fmax2(0.0, 10.0 - 3.0 * further)) {
        return false;
    }
    real homeTroops = (real)world->HomeTroops(foe->ID);
    real believedHome = homeTroops * rng->Uniform(0.8, 1.2);
    return (real)commit >= believedHome * (1.2 + 0.2 * further);
}

// peaceChance is the yearly chance that a beaten realm, not believing it can win, asks for peace
// rather than waiting another year. Each further failure, and trouble at home, makes it likelier.
real peaceChance(Nation *nation, Int failed) {
    real chance = 0.30 + 0.10 * (real)(failed - ChastenedAfter);
    if (nation->Stability < 42.0 || nation->GrainStores < 20.0 || nation->StandingTroops < 2500 || nation->Greer.CollapseStage >= 3) {
        chance += 0.20;
    }
    if (nation->Warlikeness >= 8) {
        chance -= 0.10; // proud realms hold out longer
    }
    return Clamp(chance, 0.10, 0.75);
}

// IsChastened reports whether the realm is holding back from any living foe.
bool Nation::IsChastened(WorldState *world) {
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!FailedAttacks.hasAt(i)) continue;
        Str foeID = NationOrder[i];
        Int streak = FailedAttacks.vals[i];
        if (streak >= ChastenedAfter) {
            Nation *foe = world->Nations.get(foeID);
            if (foe != 0 && foe->Alive) {
                return true;
            }
        }
    }
    return false;
}

// DrillCeiling is the best training a realm's doctrine can reach by drill.
real DrillCeiling(Nation *nation) { return fmin2(98.0, Doctrines(nation->DoctrineID).TrainingBase + 14.0); }

real drillCeiling(Nation *nation) { return DrillCeiling(nation); }

// applyDrill pays for and applies one season of drill, returning the gain and the troops away on campaign.
void applyDrill(Nation *nation, WorldState *world, real *gain, Int *deployed) {
    nation->Treasury -= drillCost;
    Int home = nation->StandingTroops;
    if (world != 0) {
        home = world->HomeTroops(nation->ID);
    }
    *deployed = imax(0, nation->StandingTroops - home);
    real homeFrac = Clamp((real)home / (real)imax(1, nation->StandingTroops), 0.0, 1.0);
    *gain = 6.5 * (0.40 + 0.60 * homeFrac);
    nation->ArmyTraining = Clamp(nation->ArmyTraining + *gain, 20.0, drillCeiling(nation));
}

// runAIDrill has a computer-run realm drill its army when it can afford to. In peace it keeps its
// soldiers up to its doctrine's ordinary standard; at war, or after being beaten, it drills as
// far as the doctrine allows.
void runAIDrill(Nation *nation, WorldState *world) {
    if (nation->StandingTroops <= 0 || nation->Treasury < drillCost + 50.0) {
        return;
    }
    real target = Doctrines(nation->DoctrineID).TrainingBase;
    if (world->EnemiesOf(nation->ID).len() > 0 || nation->IsChastened(world)) {
        target = drillCeiling(nation);
    }
    if (nation->ArmyTraining < target) {
        real gain;
        Int deployed;
        applyDrill(nation, world, &gain, &deployed);
    }
}
