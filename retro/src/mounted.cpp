// mounted.cpp - translation of internal/game/mounted.go.
#include "api.h"

// (FastCavalryCoinPerK, FastCavalryGrainPerK, FastCavalryUpkeepCoinK, FastCavalryUpkeepGrainK,
// FastCavalryUpkeepGreerK, ChariotBuildCoin, ChariotBuildTimber, ChariotBuildOre, ChariotBuildGrain,
// ChariotUpkeepCoin, ChariotUpkeepGrain and ChariotUpkeepGreer are in consts.h.)

// HasHorseTradePartner reports whether nation holds a trade pact with an alive horse-breeding realm.
// Iterates NationOrder for strict determinism.
bool HasHorseTradePartner(Nation *nation, WorldState *world) {
    if (world == 0 || nation == 0) {
        return false;
    }
    for (int i = 0; i < NATION_COUNT; i++) {
        Str pid = NationOrder[i];
        if (seq(pid, nation->ID) || !world->HasTradePact(nation->ID, pid)) {
            continue;
        }
        Nation *partner = world->Nations.get(pid);
        if (partner == 0 || !partner->Alive) {
            continue;
        }
        if (seq(pid, "ardasha") || seq(pid, "orestia") || seq(pid, "veldria") || Doctrines(partner->DoctrineID).Cavalry >= 1.25) {
            return true;
        }
    }
    return false;
}

// MaxFastCavalry returns the maximum fast cavalry headcount supported by pasture, steppe provinces, doctrine, and horse trade.
Int MaxFastCavalry(Nation *nation, WorldState *world) {
    if (nation == 0) {
        return 0;
    }
    // NationOrder: thalassos, orestia, kratos, ardasha, qart_melqart, veldria, solyma
    static const FixedRaw perProvTbl[NATION_COUNT] = {120.0, 250.0, 120.0, 320.0, 240.0, 250.0, 250.0};
    int ni = nationIndex(nation->ID);
    real perProv = ni >= 0 ? fromFixedRaw(perProvTbl[ni]) : (real)220.0;
    real docMult = Clamp(Doctrines(nation->DoctrineID).Cavalry, 0.70, 1.45);
#if defined(KALYRIA_COMPACT)
    Int steppeBonus = world->ProvinceKindCount(nation->ID, PK_STEPPE) * 180;
#else
    Int steppeBonus = world->ProvinceCountsByKind(nation->ID).get("steppe") * 180;
#endif
    Int capVal = realToInt(goRound(perProv * (real)imax(1, nation->Provinces) * docMult)) + steppeBonus;
    if (HasHorseTradePartner(nation, world)) {
        capVal += 450;
    }
    return ClampInt(capVal, 250, 3500);
}

// MaxChariots returns the maximum war-chariot teams a realm can field.
// Realms outside a chariot tradition must first master Mechanics Lv.1.
Int MaxChariots(Nation *nation) {
    if (nation == 0) {
        return 0;
    }
    bool hasTradition = seq(nation->ID, "ardasha") || seq(nation->ID, "solyma") || seq(nation->ID, "veldria") ||
                        seq(nation->DoctrineID, "persian") || nation->Tech.Mechanics >= 1;
    if (!hasTradition) {
        return 0;
    }
    Int maxCh = 16 + imax(1, nation->Provinces) * 10 + nation->Tech.Mechanics * 10;
    if (seq(nation->ID, "ardasha") || seq(nation->ID, "solyma")) {
        maxCh += 12;
    }
    return ClampInt(maxCh, 0, 100);
}

// MountedUpkeep returns annual (coin, grainK, greerMaint) upkeep for a nation's fast cavalry and war-chariots.
void MountedUpkeep(Nation *nation, real *coin, real *grain, real *greerMaint) {
    if (nation == 0) {
        *coin = 0;
        *grain = 0;
        *greerMaint = 0;
        return;
    }
    real cavK = (real)imax(0, nation->FastCavalry) / 1000.0;
    real ch = (real)imax(0, nation->Chariots);
    *coin = cavK * FastCavalryUpkeepCoinK + ch * ChariotUpkeepCoin;
    *grain = cavK * FastCavalryUpkeepGrainK + ch * ChariotUpkeepGrain;
    *greerMaint = cavK * FastCavalryUpkeepGreerK + ch * ChariotUpkeepGreer;
}

// QuoteFastCavalryCost returns the (coin, grainK) cost to muster amount fast horsemen.
void QuoteFastCavalryCost(Nation *nation, WorldState *world, Int amount, real *out1, real *out2) {
    if (nation == 0 || amount <= 0) {
        *out1 = 0;
        *out2 = 0;
        return;
    }
    real coinPerK = FastCavalryCoinPerK;
    if ((nation->IsIsland || seq(nation->ID, "kratos")) && !HasHorseTradePartner(nation, world)) {
        coinPerK *= 1.22;
    }
    real k = (real)amount / 1000.0;
    *out1 = RoundTo(k * coinPerK, 1);
    *out2 = RoundTo(k * FastCavalryGrainPerK, 1);
}

// RecruitFastCavalry raises fast outriders and horse-skirmishers within pasture and remount limits.
OkMsg RecruitFastCavalry(Nation *nation, WorldState *world, Int amount) {
    if (nation == 0) {
        return OkMsg(false, "Nation not found.");
    }
    if (amount <= 0) {
        return OkMsg(false, "The number of horsemen must be greater than zero.");
    }
    Int capCav = MaxFastCavalry(nation, world);
    Int room = capCav - nation->FastCavalry;
    if (room <= 0 || amount > room) {
        Str hint = "";
        if (!HasHorseTradePartner(nation, world)) {
            hint = " Signing a trade pact with a horse-breeding realm would add 450 remounts of capacity.";
        }
        return OkMsg(false, sfmt("Our pastures and remount stables can support at most %s fast horsemen (%s already under arms).%s",
                                 FormatComma(capCav), FormatComma(nation->FastCavalry), hint));
    }
    real costCoin;
    real costGrain;
    QuoteFastCavalryCost(nation, world, amount, &costCoin, &costGrain);
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.1f %s to mount and equip %s horsemen (have %.0f).",
                                 costCoin, nation->CurrencyName, FormatComma(amount), nation->Treasury));
    }
    if (nation->GrainStores < costGrain) {
        return OkMsg(false, sfmt("Need %.1fk fodder grain to provision %s horsemen (have %.1fk).",
                                 costGrain, FormatComma(amount), nation->GrainStores));
    }
    Int citizenDraw = realToInt(goRound((real)amount * (1.0 - Doctrines(nation->DoctrineID).MercenaryReliance * 0.5)));
    if (citizenDraw > 0) {
        OkMsg drawn = nation->DrawCiviliansForTroops(citizenDraw);
        bool okPop = drawn.ok;
        Str popMsg = drawn.msg;
        if (!okPop) {
            return OkMsg(false, popMsg);
        }
    }
    nation->Treasury -= costCoin;
    nation->GrainStores -= costGrain;
    nation->FastCavalry += amount;
    return OkMsg(true, sfmt(
        "Mustered %s fast horsemen at a cost of %.1f %s and %.1fk fodder grain (now %s / %s max).",
        FormatComma(amount), costCoin, nation->CurrencyName, costGrain, FormatComma(nation->FastCavalry), FormatComma(capCav)));
}

// DisbandFastCavalry dismisses fast horsemen at home, returning the citizen share to civil life.
OkMsg DisbandFastCavalry(Nation *nation, WorldState *world, Int amount) {
    if (nation == 0) {
        return OkMsg(false, "Nation not found.");
    }
    Int away = 0;
    if (world != 0) {
        for (int i = 0; i < world->Campaigns.len(); i++) {
            Campaign *c = world->Campaigns[i];
            if (seq(c->AttackerID, nation->ID)) {
                away += c->CavalryCommitted;
            }
        }
        away += world->CavalryOnRoadHome(nation->ID);
    }
    if (amount <= 0 || nation->FastCavalry - amount < away) {
        return OkMsg(false, sfmt("Must retain at least %s fast horsemen to cover riders now on campaign or marching home.", FormatComma(away)));
    }
    nation->FastCavalry -= amount;
    Int citizenRet = realToInt(goRound((real)amount * (1.0 - Doctrines(nation->DoctrineID).MercenaryReliance * 0.5)));
    nation->ReturnSoldiersToCivilians(citizenRet);
    return OkMsg(true, sfmt("Dismissed %s fast horsemen to their estates and pastures, easing fodder and silver upkeep.", FormatComma(amount)));
}

// BuildChariots constructs scythed or noble war-chariot teams from silver, timber, ore, and fodder.
OkMsg BuildChariots(Nation *nation, WorldState *world, Int count) {
    (void)world;
    if (nation == 0) {
        return OkMsg(false, "Nation not found.");
    }
    if (count <= 0) {
        return OkMsg(false, "The number of war-chariots must be greater than zero.");
    }
    Int maxCh = MaxChariots(nation);
    if (maxCh == 0) {
        return OkMsg(false, "Our wheelwrights lack the craft to build scythed war-chariots; master Mechanics Lv.1 or adopt an eastern chariot tradition first.");
    }
    if (count > maxCh - nation->Chariots) {
        return OkMsg(false, sfmt("Our chariot stables and workshops can maintain at most %ld war-chariots (%ld already in service).", maxCh, nation->Chariots));
    }
    real costCoin = RoundTo((real)count * ChariotBuildCoin, 1);
    real timberCost = RoundTo((real)count * ChariotBuildTimber, 2);
    real oreCost = RoundTo((real)count * ChariotBuildOre, 2);
    real grainCost = RoundTo((real)count * ChariotBuildGrain, 2);
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.1f %s to build %ld %s (have %.0f).",
                                 costCoin, nation->CurrencyName, count, Pluralize(count, "war-chariot", "war-chariots"), nation->Treasury));
    }
    if (nation->Greer.Forests < 13.0 + timberCost) {
        return OkMsg(false, "Our forests are too depleted to supply seasoned ash and elm for chariot wheels and poles.");
    }
    if (nation->Greer.MineReserves < 2.0 + oreCost) {
        return OkMsg(false, "Our mines hold too little bronze and iron ore for chariot rims, axles, and scythe-blades.");
    }
    if (nation->GrainStores < grainCost) {
        return OkMsg(false, sfmt("Need %.1fk fodder grain to outfit chariot teams (have %.1fk).", grainCost, nation->GrainStores));
    }
    nation->Treasury -= costCoin;
    nation->Greer.Forests = fmax2(12.0, nation->Greer.Forests - timberCost);
    nation->Greer.MineReserves = fmax2(0.0, nation->Greer.MineReserves - oreCost);
    nation->GrainStores -= grainCost;
    nation->Chariots += count;
    return OkMsg(true, sfmt(
        "Built and harnessed %ld %s (-%.1f %s, -%.1f timber, -%.1f ore, -%.1fk fodder; now %ld / %ld max).",
        count, Pluralize(count, "war-chariot", "war-chariots"), costCoin, nation->CurrencyName, timberCost, oreCost, grainCost, nation->Chariots, maxCh));
}

// DisbandChariots retires war-chariot teams currently at home, freeing stables and fodder.
OkMsg DisbandChariots(Nation *nation, WorldState *world, Int count) {
    if (nation == 0) {
        return OkMsg(false, "Nation not found.");
    }
    Int away = 0;
    if (world != 0) {
        for (int i = 0; i < world->Campaigns.len(); i++) {
            Campaign *c = world->Campaigns[i];
            if (seq(c->AttackerID, nation->ID)) {
                away += c->ChariotsCommitted;
            }
        }
        away += world->ChariotsOnRoadHome(nation->ID);
    }
    if (count <= 0 || nation->Chariots - count < away) {
        return OkMsg(false, sfmt("Must retain at least %ld war-chariots to cover teams now on campaign or returning home.", away));
    }
    nation->Chariots -= count;
    return OkMsg(true, sfmt("Retired %ld %s from active service, easing stable and fodder upkeep.",
                            count, Pluralize(count, "war-chariot", "war-chariots")));
}

// attachMountedToCampaign computes the proportional fast cavalry and war-chariot wing attached
// automatically to a newly launched campaign.
void attachMountedToCampaign(WorldState *world, Nation *nation, Str objective, Int troops, Int availTroops, Int *cavCommit, Int *chCommit) {
    if (world == 0 || nation == 0 || troops <= 0) {
        *cavCommit = 0;
        *chCommit = 0;
        return;
    }
    Int availCav = world->HomeCavalry(nation->ID);
    Int availCh = world->HomeChariots(nation->ID);
    real frac = Clamp((real)troops / (real)imax(1, availTroops), 0.25, 0.85);
    if (seq(objective, "raid")) {
        *cavCommit = imin(availCav, imax(realToInt(goRound((real)availCav * frac)), imin(availCav, 500)));
    } else {
        *cavCommit = imin(availCav, realToInt(goRound((real)availCav * frac)));
    }
    if (seq(objective, "naval_raid")) {
        *chCommit = 0;
    } else {
        *chCommit = imin(availCh, realToInt(goRound((real)availCh * frac)));
    }
}
