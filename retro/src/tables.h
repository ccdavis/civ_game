// tables.h - the Go game's package-level tables. A Go map `X` is reached here through a
// function `X(key)` that returns the entry (a zero-valued one when the key is absent) and,
// where the Go code tests for presence, `HasX(key)`. A Go slice of strings is an array `X`
// with its length `X_COUNT`. Each is defined in the .cpp of the Go file that defines it.
#ifndef KALYRIA_TABLES_H
#define KALYRIA_TABLES_H

#include "types.h"

// ----- world_data.go -----
enum { DOCTRINE_COUNT = 7 };
extern const Str DoctrineOrder[DOCTRINE_COUNT];
const MilitaryDoctrine &Doctrines(Str id);
bool HasDoctrine(Str id);
// Geography(src, dst) is Geography[src][dst]: the direct route, or 0 when the two do not touch.
const RouteInfo *Geography(Str src, Str dst);
// HasGeography(src) reports whether Geography[src] exists.
bool HasGeography(Str src);
extern const Str WorldOverview;

// ----- economy.go -----
real PatronageCosts(Str level);
bool HasPatronageCosts(Str level);

// ----- envoys.go -----
Int defaultGuile(Str nationID);

// ----- espionage.go -----
extern const Str CovertOpOrder[];
extern const int CovertOpOrder_COUNT;
const CovertOpSpec &CovertOps(Str id);
bool HasCovertOp(Str id);

// ----- marches.go -----
// coastRaidRoute() is the Go package variable coastRaidRoute (defined in marches.cpp).
const RouteInfo &coastRaidRoute();

// ----- military.go -----
extern const Str TacticOrder[];
extern const int TacticOrder_COUNT;
extern const Str CombatTactics[];
extern const int CombatTactics_COUNT;
extern const Str MilitiaTacticOrder[];
extern const int MilitiaTacticOrder_COUNT;
extern const Str MilitiaCombatTactics[];
extern const int MilitiaCombatTactics_COUNT;
const TacticMeta &Tactics(Str id);
bool HasTactic(Str id);
// TacticMatchups(mine, enemy, &ok) is TacticMatchups[tacticPair{mine, enemy}].
real TacticMatchups(Str mine, Str enemy, bool *ok);

// ----- provinces.go -----
// KalyriaProvinces is the table of provinces, KalyriaProvinces_COUNT long.
const ProvinceSpec *KalyriaProvinces();
extern const int KalyriaProvinces_COUNT;
// provinceByID returns the province, or 0 when there is none of that id.
const ProvinceSpec *provinceByID(Str id);
Str homeTerrain(Str nationID);

// ----- religion.go -----
extern const Str ReligionOrder[];
extern const int ReligionOrder_COUNT;
const ReligionSpec &Religions(Str id);
bool HasReligion(Str id);

// ----- simulation.go -----
List<OfficerCandidate> DeputyCandidatePool();
List<OfficerCandidate> GeneralCandidatePool();
extern const Str PrisonerExchangeOrder[];
extern const int PrisonerExchangeOrder_COUNT;
const PrisonerExchangeModeMeta &PrisonerExchangeModes(Str id);
bool HasPrisonerExchangeMode(Str id);

// ----- works.go -----
extern const Str workNetworkOrder[4];

#endif
