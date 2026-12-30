// consts.h - the Go game package's constants, under the Go file each comes from.
// Integers are compile-time constants; reals are defined once, in consts.cpp.
#ifndef KALYRIA_CONSTS_H
#define KALYRIA_CONSTS_H

#include "core.h"

// ----- envoys.go -----
extern const real giftCost;
extern const real envoyReserve;
// ----- espionage.go -----
extern const real templeSwayNeeded;
// ----- faithwar.go -----
extern const real strifeOutbreakShare;
extern const real maxMissionShare;
// ----- lessons.go -----
const Int ChastenedAfter = 3;
extern const real drillCost;
// ----- marches.go -----
const Int SoldiersPerShip = 100;
const Int aiMinSeaForce = 2000;
const Int currentRules = 1;
// ----- models.go -----
const Int MaxDedicatedGranaries = 12;
extern const real GranaryStoragePerComplex;
extern const real GranaryBuildCoin;
extern const real GranaryBuildTimber;
extern const real GranaryUpkeepCoin;
extern const real GranaryUpkeepGreer;
const Int ShortTermServiceYears = 4;
const Int CareerServiceYears = 25;
const Int MinPrisonerFreeYears = 2;
const Int MinSlaveManumitYears = 3;
const Int ForeignSlaveRestYears = 4;
extern const real MaxMilitiaPopFraction;
const Int maxRulerName = 40;
// ----- mounted.go -----
extern const real FastCavalryCoinPerK;
extern const real FastCavalryGrainPerK;
extern const real FastCavalryUpkeepCoinK;
extern const real FastCavalryUpkeepGrainK;
extern const real FastCavalryUpkeepGreerK;
extern const real ChariotBuildCoin;
extern const real ChariotBuildTimber;
extern const real ChariotBuildOre;
extern const real ChariotBuildGrain;
extern const real ChariotUpkeepCoin;
extern const real ChariotUpkeepGrain;
extern const real ChariotUpkeepGreer;
// ----- politics.go -----
extern const real OfficerRewardCoin;
// ----- religion.go -----
extern const real homeMissionCost;
// ----- sickness.go -----
extern const real outbreakLow;
extern const real outbreakHigh;
// ----- simulation.go -----
extern const real reformUpfront;
extern const real SoldierRansomCoin;
extern const real CivilianRansomCoin;
extern const real PriestRansomCoin;
const Int maxChronicle = 2000;
// ----- works.go -----
extern const real thinMargin;
extern const real comfortableMargin;
extern const real safeMargin;
extern const real repairCoinPerPoint;
extern const real repairTimberPerPoint;
extern const real repairMin;
extern const real repairMaxShare;
extern const real scarceForests;

#endif
