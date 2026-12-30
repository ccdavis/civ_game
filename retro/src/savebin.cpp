// savebin.cpp - writes and reads a world in the port's binary save format (see save.h).
// Written by tools/mkdump.py from the saved fields listed in types.h; do not edit by hand.
// The format is described at the top of tools/mkdump.py.
#include "save.h"

static const char BIN_MAGIC[8] = {'K', 'A', 'L', 'Y', 'R', 'I', 'A', 0x1A};
enum { BIN_FORMAT = 1 };
static const unsigned long BIN_CHECK = 0xA799A060UL; // changes when the saved fields do

// The checksum of what has been written or read since the header: Adler-32, kept as its two halves.
static unsigned long g_sumA, g_sumB;
LOCAL void sumByte(unsigned v) {
    g_sumA += v & 0xFFu;
    if (g_sumA >= 65521UL) g_sumA -= 65521UL;
    g_sumB += g_sumA;
    if (g_sumB >= 65521UL) g_sumB -= 65521UL;
}
LOCAL void wByte(FILE *f, unsigned v) {
    sumByte(v);
    fputc((int)(v & 0xFFu), f);
}
LOCAL void wCount(FILE *f, unsigned v) {
    wByte(f, v);
    wByte(f, v >> 8);
}
LOCAL void wBytes(FILE *f, const void *p, unsigned n) {
    const unsigned char *b = (const unsigned char *)p;
    for (unsigned i = 0; i < n; i++) sumByte(b[i]);
    fwrite(p, 1, n, f);
}
LOCAL void bput(FILE *f, Str s) {
    unsigned n = (unsigned)strlen(s);
    if (n > 0xFFFFu) n = 0xFFFFu;
    if (n < 255) {
        wByte(f, n);
    } else {
        wByte(f, 255);
        wCount(f, n);
    }
    wBytes(f, s, n);
}
LOCAL void bput(FILE *f, Int v) {
    unsigned long u = (unsigned long)v;
    wByte(f, (unsigned)(u & 0xFF));
    wByte(f, (unsigned)((u >> 8) & 0xFF));
    wByte(f, (unsigned)((u >> 16) & 0xFF));
    wByte(f, (unsigned)((u >> 24) & 0xFF));
}
// A real and an i64 are written as they lie in memory: every machine the port runs on
// keeps them low byte first, the real as an IEEE double.
LOCAL void bput(FILE *f, real v) { wBytes(f, &v, 8); }
LOCAL void bput(FILE *f, i64 v) { wBytes(f, &v, 8); }
LOCAL void bput(FILE *f, bool v) { wByte(f, v ? 1u : 0u); }
LOCAL void bput(FILE *f, const NationPair &p) {
    bput(f, p.a);
    bput(f, p.b);
}
LOCAL void bput(FILE *f, const ChronicleLog &c) {
    wCount(f, (unsigned)c.len());
    for (int i = 0; i < c.len(); i++) bput(f, c[i]);
}

LOCAL void bput(FILE *f, const Nation &v);
LOCAL void bput(FILE *f, const TempleState &v);
LOCAL void bput(FILE *f, const ReligiousRequest &v);
LOCAL void bput(FILE *f, const PolicyState &v);
LOCAL void bput(FILE *f, const TechState &v);
LOCAL void bput(FILE *f, const GreerState &v);
LOCAL void bput(FILE *f, const CaptiveCohort &v);
LOCAL void bput(FILE *f, const Deputy &v);
LOCAL void bput(FILE *f, const General &v);
LOCAL void bput(FILE *f, const WarDesign &v);
LOCAL void bput(FILE *f, const TroopCohort &v);
LOCAL void bput(FILE *f, const WorldState &v);
LOCAL void bput(FILE *f, const ReturningArmy &v);
LOCAL void bput(FILE *f, const Campaign &v);
LOCAL void bput(FILE *f, const Tribute &v);

template <class T> void bputPtr(FILE *f, const T *p) {
    wByte(f, p ? 1u : 0u);
    if (p) bput(f, *p);
}
template <class T, int N> void bput(FILE *f, const FixedVec<T, N> &v) {
    wCount(f, (unsigned)v.len());
    for (int i = 0; i < v.len(); i++) bput(f, v[i]);
}
template <int N> void bputCampaigns(FILE *f, const FixedVec<Campaign *, N> &v) {
    wCount(f, (unsigned)v.len());
    for (int i = 0; i < v.len(); i++) bput(f, *v[i]);
}
template <class V> void bput(FILE *f, const NationMap<V> &m) {
    wByte(f, m.present);
    for (int i = 0; i < NATION_COUNT; i++)
        if (m.hasAt(i)) bput(f, m.vals[i]);
}
template <class V> void bput(FILE *f, const NationMatrix<V> &m) {
    wByte(f, m.present);
    for (int i = 0; i < NATION_COUNT; i++)
        if (m.hasRowAt(i)) bput(f, m.rows[i]);
}
template <class V, int N, bool K> void bputMap(FILE *f, const SMap<V, N, K> &m) {
    wCount(f, (unsigned)m.len());
    for (int i = 0; i < m.len(); i++) {
        bput(f, m.keys[i]);
        bput(f, m.vals[i]);
    }
}
LOCAL void bput(FILE *f, const NationTable &t) {
    unsigned mask = 0;
    int i;
    for (i = 0; i < NATION_COUNT; i++)
        if (t.slots[i]) mask |= 1u << i;
    wByte(f, mask);
    for (i = 0; i < NATION_COUNT; i++)
        if (t.slots[i]) bput(f, *t.slots[i]);
}

LOCAL void bput(FILE *f, const Nation &v) {
    bput(f, v.ID);
    bput(f, v.Name);
    bput(f, v.ShortName);
    bput(f, v.Capital);
    bput(f, v.RegionDesc);
    bput(f, v.SocietyDesc);
    bput(f, v.CurrencyName);
    bput(f, v.IsCoastal);
    bput(f, v.IsIsland);
    bput(f, v.Attractiveness);
    bput(f, v.Friendliness);
    bput(f, v.Warlikeness);
    bput(f, v.Industriousness);
    bput(f, v.Guile);
    bput(f, v.RepairFund);
    bput(f, v.Smallholders);
    bput(f, v.UrbanFree);
    bput(f, v.Slaves);
    bput(f, v.EstateShare);
    bput(f, v.Monetization);
    bput(f, v.Treasury);
    bput(f, v.CoinPurity);
    bput(f, v.GrainStores);
    bput(f, v.Granaries);
    bput(f, v.GrainSoldThisYear);
    bput(f, v.Provinces);
    bput(f, v.DoctrineID);
    bput(f, v.ServiceTerm);
    bput(f, v.StandingTroops);
    bput(f, v.TroopCohorts);
    bput(f, v.ShortTermRaisedThisYear);
    bput(f, v.LastShortTermMustered);
    bput(f, v.LastCareerRetired);
    bput(f, v.MilitiaTroops);
    bput(f, v.MilitiaInitialThisYear);
    bput(f, v.MilitiaRaisedThisYear);
    bput(f, v.FastCavalry);
    bput(f, v.Chariots);
    bput(f, v.Fleet);
    bput(f, v.ArmyTraining);
    bput(f, v.FailedAttacks);
    bput(f, v.PeaceRefusedUntil);
    bputPtr(f, v.Design);
    bputMap(f, v.EnvoyMemory);
    bput(f, v.Fortifications);
    bput(f, v.General);
    bput(f, v.Deputy);
    bput(f, v.ReformTargetID);
    bput(f, v.ReformYearsLeft);
    bput(f, v.Stability);
    bput(f, v.SlaveUnrest);
    bput(f, v.AssimilationUnrest);
    bput(f, v.Prestige);
    bput(f, v.Captives);
    bput(f, v.Greer);
    bput(f, v.Tech);
    bput(f, v.Policy);
    bput(f, v.Religion);
    bput(f, v.RulerLocation);
    bput(f, v.Alive);
    bput(f, v.ConqueredBy);
    bput(f, v.LastCoinNet);
    bput(f, v.LastGrainNet);
    bput(f, v.LastBirthsK);
    bput(f, v.LastDeathsK);
    bput(f, v.BattleDeathsThisYearK);
    bput(f, v.LastWeather);
    bput(f, v.PlagueCooldown);
}

LOCAL void bput(FILE *f, const TempleState &v) {
    bput(f, v.StateReligionID);
    bputMap(f, v.FaithShares);
    bput(f, v.PriesthoodName);
    bput(f, v.PriesthoodInfluence);
    bput(f, v.PriesthoodSatisfaction);
    bput(f, v.TempleWealth);
    bput(f, v.TempleNetwork);
    bput(f, v.GreatTemples);
    bput(f, v.Policy);
    bput(f, v.RitesHeldThisYear);
    bput(f, v.LastPopularOfferings);
    bputPtr(f, v.PendingRequest);
}

LOCAL void bput(FILE *f, const ReligiousRequest &v) {
    bput(f, v.Kind);
    bput(f, v.Title);
    bput(f, v.Description);
    bput(f, v.TargetNationID);
    bput(f, v.CoinCost);
    bput(f, v.TimberCost);
    bput(f, v.YearsLeft);
    bput(f, v.Accepted);
}

LOCAL void bput(FILE *f, const PolicyState &v) {
    bput(f, v.TaxLevel);
    bput(f, v.LandPolicy);
    bput(f, v.CapitalStance);
    bput(f, v.WorksFocus);
    bput(f, v.TechPatronage);
    bput(f, v.SlaveryPolicy);
    bput(f, v.CoinPolicy);
    bput(f, v.CaptivePolicy);
}

LOCAL void bput(FILE *f, const TechState &v) {
    bput(f, v.Agronomy);
    bput(f, v.AgronomyProgress);
    bput(f, v.Mechanics);
    bput(f, v.MechanicsProgress);
    bput(f, v.Civic);
    bput(f, v.CivicProgress);
    bput(f, v.Philosophy);
    bput(f, v.PhilosophyProgress);
    bput(f, v.Focus);
}

LOCAL void bput(FILE *f, const GreerState &v) {
    bput(f, v.SoilFertility);
    bput(f, v.Forests);
    bput(f, v.MineReserves);
    bput(f, v.VirginLand);
    bput(f, v.Capital);
    bput(f, v.Roads);
    bput(f, v.Canals);
    bput(f, v.Aqueducts);
    bput(f, v.Harbors);
    bput(f, v.Waste);
    bput(f, v.Peak);
    bput(f, v.LastCapital);
    bput(f, v.LastProduction);
    bput(f, v.LastMaintenance);
    bput(f, v.LastSurplus);
    bput(f, v.CrisisType);
    bput(f, v.CollapseStage);
    bput(f, v.CrisisStreak);
}

LOCAL void bput(FILE *f, const CaptiveCohort &v) {
    bput(f, v.OriginID);
    bput(f, v.Kind);
    bput(f, v.Status);
    bput(f, v.Count);
    bput(f, v.AmountK);
    bput(f, v.YearsHeld);
    bput(f, v.ForeignRestiveYears);
}

LOCAL void bput(FILE *f, const Deputy &v) {
    bput(f, v.Name);
    bput(f, v.Competence);
    bput(f, v.Loyalty);
    bput(f, v.YearsInPost);
    bput(f, v.Title);
    bput(f, v.Personality);
}

LOCAL void bput(FILE *f, const General &v) {
    bput(f, v.Name);
    bput(f, v.Competence);
    bput(f, v.Loyalty);
    bput(f, v.YearsInPost);
    bput(f, v.Trait);
    bput(f, v.BattlesWon);
    bput(f, v.BattlesLost);
}

LOCAL void bput(FILE *f, const WarDesign &v) {
    bput(f, v.TargetID);
    bput(f, v.Since);
    bput(f, v.ReadyIn);
}

LOCAL void bput(FILE *f, const TroopCohort &v) {
    bput(f, v.Count);
    bput(f, v.Term);
    bput(f, v.YearsServed);
}

LOCAL void bput(FILE *f, const WorldState &v) {
    bput(f, v.Year);
    bput(f, v.MaxYears);
    bput(f, v.PlayerID);
    bput(f, v.RulerName);
    bput(f, v.ClimatePhase);
    bput(f, v.ClimateYearsLeft);
    bput(f, v.Nations);
    bput(f, v.Relations);
    bput(f, v.Wars);
    bput(f, v.TradePacts);
    bput(f, v.Alliances);
    bput(f, v.Tributes);
    bputMap(f, v.Truces);
    bputMap(f, v.UnderminedAlliances);
    bput(f, v.MilitaryPrisoners);
    bput(f, v.CivilianCaptives);
    bput(f, v.CapturedPriests);
    bputMap(f, v.ProvinceOwners);
    bput(f, v.TurnActionsUsed);
    bputCampaigns(f, v.Campaigns);
    bput(f, v.Chronicle);
    bput(f, v.RNGSeed);
    bput(f, v.NextCampaignNum);
    bput(f, v.GameOver);
    bput(f, v.EndlessMode);
    bput(f, v.DeputyYear);
    bput(f, v.DeputyLetter);
    bput(f, v.RulesVersion);
    bput(f, v.ReturningArmies);
}

LOCAL void bput(FILE *f, const ReturningArmy &v) {
    bput(f, v.NationID);
    bput(f, v.From);
    bput(f, v.Troops);
    bput(f, v.Cavalry);
    bput(f, v.Chariots);
    bput(f, v.Fleet);
    bput(f, v.YearsLeft);
}

LOCAL void bput(FILE *f, const Campaign &v) {
    bput(f, v.ID);
    bput(f, v.AttackerID);
    bput(f, v.DefenderID);
    bput(f, v.Objective);
    bput(f, v.TroopsCommitted);
    bput(f, v.CavalryCommitted);
    bput(f, v.ChariotsCommitted);
    bput(f, v.FleetCommitted);
    bput(f, v.DistanceYears);
    bput(f, v.Terrain);
    bput(f, v.GeneralName);
    bput(f, v.RulerPresent);
    bput(f, v.TurnsActive);
    bput(f, v.Progress);
    bput(f, v.SupplyLevel);
    bput(f, v.SupplyMode);
    bput(f, v.Frontier);
    bput(f, v.MarchYearsLeft);
    bput(f, v.YearsAway);
    bput(f, v.SurpriseAttack);
    bput(f, v.DeadOfSickness);
    bput(f, v.SickThisYear);
    bput(f, v.TransitPath);
}

LOCAL void bput(FILE *f, const Tribute &v) {
    bput(f, v.Overlord);
    bput(f, v.Amount);
}

void WriteWorldBin(WorldState *world, FILE *f) {
    wBytes(f, BIN_MAGIC, 8);
    wCount(f, BIN_FORMAT);
    wCount(f, (unsigned)(BIN_CHECK & 0xFFFFUL));
    wCount(f, (unsigned)(BIN_CHECK >> 16));
    g_sumA = 1;
    g_sumB = 0;
    bput(f, *world);
    unsigned a = (unsigned)g_sumA, b = (unsigned)g_sumB;
    wCount(f, a);
    wCount(f, b);
}

// ---------------------------------------------------------------------------------------------
// Reading. Once something has gone wrong every read does nothing, and ReadWorldBin fails.
// ---------------------------------------------------------------------------------------------

struct BinIn {
    FILE *f;
    Str err;

    bool ok() const { return err[0] == 0; }
    void fail(Str msg) {
        if (err[0] == 0) err = msg;
    }
    unsigned byte() {
        if (!ok()) return 0;
        int c = fgetc(f);
        if (c == EOF) {
            fail("the save file ends too soon");
            return 0;
        }
        sumByte((unsigned)c);
        return (unsigned)c;
    }
    unsigned count() {
        unsigned lo = byte();
        return lo | (byte() << 8);
    }
    void bytes(void *p, unsigned n) {
        if (!ok()) return;
        if (fread(p, 1, n, f) != n) {
            fail("the save file ends too soon");
            return;
        }
        const unsigned char *b = (const unsigned char *)p;
        for (unsigned i = 0; i < n; i++) sumByte(b[i]);
    }
};

static char g_btext[4096];       // the string being read
static WorldState *g_bloading;   // the world being filled, for its campaign pool

// text reads a string into g_btext.
LOCAL void text(BinIn &in) {
    unsigned n = in.byte();
    if (n == 255) n = in.count();
    g_btext[0] = 0;
    if (n >= sizeof g_btext) {
        in.fail("the save file is damaged (a text is too long)");
        return;
    }
    in.bytes(g_btext, n);
    g_btext[in.ok() ? n : 0] = 0;
}
// A string that names a realm becomes that realm's canonical id; any other is kept.
LOCAL Str lastingBin(const char *s) {
    Str k = nationKey(s);
    return k[0] ? k : keep(s);
}
LOCAL void bget(BinIn &in, Str &v) {
    text(in);
    v = in.ok() ? lastingBin(g_btext) : "";
}
LOCAL void bget(BinIn &in, Int &v) {
    unsigned long u = in.byte();
    u |= (unsigned long)in.byte() << 8;
    u |= (unsigned long)in.byte() << 16;
    u |= (unsigned long)in.byte() << 24;
    // The four bytes are a signed number, whatever the size of an Int on this machine.
    v = (u & 0x80000000UL) ? -(Int)((0xFFFFFFFFUL - u) + 1UL) : (Int)u;
}
LOCAL void bget(BinIn &in, real &v) {
    real r = 0;
    in.bytes(&r, 8);
    if (in.ok()) v = r;
}
LOCAL void bget(BinIn &in, i64 &v) {
    i64 r = 0;
    in.bytes(&r, 8);
    if (in.ok()) v = r;
}
LOCAL void bget(BinIn &in, bool &v) { v = in.byte() != 0; }
LOCAL void bget(BinIn &in, NationPair &p) {
    bget(in, p.a);
    bget(in, p.b);
}
LOCAL void bget(BinIn &in, ChronicleLog &c) {
    unsigned n = in.count();
    c.clear();
    for (unsigned i = 0; i < n && in.ok(); i++) {
        text(in);
        if (in.ok()) c.push(g_btext);
    }
}

LOCAL void bget(BinIn &in, Nation &v);
LOCAL void bget(BinIn &in, TempleState &v);
LOCAL void bget(BinIn &in, ReligiousRequest &v);
LOCAL void bget(BinIn &in, PolicyState &v);
LOCAL void bget(BinIn &in, TechState &v);
LOCAL void bget(BinIn &in, GreerState &v);
LOCAL void bget(BinIn &in, CaptiveCohort &v);
LOCAL void bget(BinIn &in, Deputy &v);
LOCAL void bget(BinIn &in, General &v);
LOCAL void bget(BinIn &in, WarDesign &v);
LOCAL void bget(BinIn &in, TroopCohort &v);
LOCAL void bget(BinIn &in, WorldState &v);
LOCAL void bget(BinIn &in, ReturningArmy &v);
LOCAL void bget(BinIn &in, Campaign &v);
LOCAL void bget(BinIn &in, Tribute &v);

template <class T, int N> void bget(BinIn &in, FixedVec<T, N> &v) {
    unsigned n = in.count();
    v.clear();
    if (n > (unsigned)N) {
        in.fail("the save file is damaged (a list is too long)");
        return;
    }
    for (unsigned i = 0; i < n && in.ok(); i++) {
        T item = T();
        bget(in, item);
        if (in.ok()) v.push(item);
    }
}
template <int N> void bgetCampaigns(BinIn &in, FixedVec<Campaign *, N> &v) {
    unsigned n = in.count();
    v.clear();
    if (n > (unsigned)N) {
        in.fail("the save file is damaged (too many campaigns)");
        return;
    }
    for (unsigned i = 0; i < n && in.ok(); i++) {
        Campaign *c = g_bloading->allocCampaign();
        bget(in, *c);
        v.push(c);
    }
}
template <class V> void bget(BinIn &in, NationMap<V> &m) {
    unsigned mask = in.byte();
    m.make();
    for (int i = 0; i < NATION_COUNT && in.ok(); i++)
        if ((mask >> i) & 1u) bget(in, m.at(NationOrder[i]));
}
template <class V> void bget(BinIn &in, NationMatrix<V> &m) {
    unsigned mask = in.byte();
    m.make();
    for (int i = 0; i < NATION_COUNT && in.ok(); i++)
        if ((mask >> i) & 1u) bget(in, m.row(NationOrder[i]));
}
template <class V, int N, bool K> void bgetMap(BinIn &in, SMap<V, N, K> &m) {
    unsigned n = in.count();
    m.make();
    if (n > (unsigned)N) {
        in.fail("the save file is damaged (a table is too long)");
        return;
    }
    for (unsigned i = 0; i < n && in.ok(); i++) {
        text(in);
        if (!in.ok()) break;
        Str key = lastingBin(g_btext);
        bget(in, m.at(key));
    }
}
LOCAL void bget(BinIn &in, NationTable &t) {
    unsigned mask = in.byte();
    for (int i = 0; i < NATION_COUNT && in.ok(); i++)
        if ((mask >> i) & 1u) bget(in, *t.add(NationOrder[i]));
}

LOCAL void bget(BinIn &in, Nation &v) {
    bget(in, v.ID);
    bget(in, v.Name);
    bget(in, v.ShortName);
    bget(in, v.Capital);
    bget(in, v.RegionDesc);
    bget(in, v.SocietyDesc);
    bget(in, v.CurrencyName);
    bget(in, v.IsCoastal);
    bget(in, v.IsIsland);
    bget(in, v.Attractiveness);
    bget(in, v.Friendliness);
    bget(in, v.Warlikeness);
    bget(in, v.Industriousness);
    bget(in, v.Guile);
    bget(in, v.RepairFund);
    bget(in, v.Smallholders);
    bget(in, v.UrbanFree);
    bget(in, v.Slaves);
    bget(in, v.EstateShare);
    bget(in, v.Monetization);
    bget(in, v.Treasury);
    bget(in, v.CoinPurity);
    bget(in, v.GrainStores);
    bget(in, v.Granaries);
    bget(in, v.GrainSoldThisYear);
    bget(in, v.Provinces);
    bget(in, v.DoctrineID);
    bget(in, v.ServiceTerm);
    bget(in, v.StandingTroops);
    bget(in, v.TroopCohorts);
    bget(in, v.ShortTermRaisedThisYear);
    bget(in, v.LastShortTermMustered);
    bget(in, v.LastCareerRetired);
    bget(in, v.MilitiaTroops);
    bget(in, v.MilitiaInitialThisYear);
    bget(in, v.MilitiaRaisedThisYear);
    bget(in, v.FastCavalry);
    bget(in, v.Chariots);
    bget(in, v.Fleet);
    bget(in, v.ArmyTraining);
    bget(in, v.FailedAttacks);
    bget(in, v.PeaceRefusedUntil);
    if (in.byte() != 0) {
        bget(in, v.DesignStore);
        v.Design = &v.DesignStore;
    } else {
        v.Design = 0;
    }
    bgetMap(in, v.EnvoyMemory);
    bget(in, v.Fortifications);
    bget(in, v.General);
    bget(in, v.Deputy);
    bget(in, v.ReformTargetID);
    bget(in, v.ReformYearsLeft);
    bget(in, v.Stability);
    bget(in, v.SlaveUnrest);
    bget(in, v.AssimilationUnrest);
    bget(in, v.Prestige);
    bget(in, v.Captives);
    bget(in, v.Greer);
    bget(in, v.Tech);
    bget(in, v.Policy);
    bget(in, v.Religion);
    bget(in, v.RulerLocation);
    bget(in, v.Alive);
    bget(in, v.ConqueredBy);
    bget(in, v.LastCoinNet);
    bget(in, v.LastGrainNet);
    bget(in, v.LastBirthsK);
    bget(in, v.LastDeathsK);
    bget(in, v.BattleDeathsThisYearK);
    bget(in, v.LastWeather);
    bget(in, v.PlagueCooldown);
}

LOCAL void bget(BinIn &in, TempleState &v) {
    bget(in, v.StateReligionID);
    bgetMap(in, v.FaithShares);
    bget(in, v.PriesthoodName);
    bget(in, v.PriesthoodInfluence);
    bget(in, v.PriesthoodSatisfaction);
    bget(in, v.TempleWealth);
    bget(in, v.TempleNetwork);
    bget(in, v.GreatTemples);
    bget(in, v.Policy);
    bget(in, v.RitesHeldThisYear);
    bget(in, v.LastPopularOfferings);
    if (in.byte() != 0) {
        bget(in, v.PendingStore);
        v.PendingRequest = &v.PendingStore;
    } else {
        v.PendingRequest = 0;
    }
}

LOCAL void bget(BinIn &in, ReligiousRequest &v) {
    bget(in, v.Kind);
    bget(in, v.Title);
    bget(in, v.Description);
    bget(in, v.TargetNationID);
    bget(in, v.CoinCost);
    bget(in, v.TimberCost);
    bget(in, v.YearsLeft);
    bget(in, v.Accepted);
}

LOCAL void bget(BinIn &in, PolicyState &v) {
    bget(in, v.TaxLevel);
    bget(in, v.LandPolicy);
    bget(in, v.CapitalStance);
    bget(in, v.WorksFocus);
    bget(in, v.TechPatronage);
    bget(in, v.SlaveryPolicy);
    bget(in, v.CoinPolicy);
    bget(in, v.CaptivePolicy);
}

LOCAL void bget(BinIn &in, TechState &v) {
    bget(in, v.Agronomy);
    bget(in, v.AgronomyProgress);
    bget(in, v.Mechanics);
    bget(in, v.MechanicsProgress);
    bget(in, v.Civic);
    bget(in, v.CivicProgress);
    bget(in, v.Philosophy);
    bget(in, v.PhilosophyProgress);
    bget(in, v.Focus);
}

LOCAL void bget(BinIn &in, GreerState &v) {
    bget(in, v.SoilFertility);
    bget(in, v.Forests);
    bget(in, v.MineReserves);
    bget(in, v.VirginLand);
    bget(in, v.Capital);
    bget(in, v.Roads);
    bget(in, v.Canals);
    bget(in, v.Aqueducts);
    bget(in, v.Harbors);
    bget(in, v.Waste);
    bget(in, v.Peak);
    bget(in, v.LastCapital);
    bget(in, v.LastProduction);
    bget(in, v.LastMaintenance);
    bget(in, v.LastSurplus);
    bget(in, v.CrisisType);
    bget(in, v.CollapseStage);
    bget(in, v.CrisisStreak);
}

LOCAL void bget(BinIn &in, CaptiveCohort &v) {
    bget(in, v.OriginID);
    bget(in, v.Kind);
    bget(in, v.Status);
    bget(in, v.Count);
    bget(in, v.AmountK);
    bget(in, v.YearsHeld);
    bget(in, v.ForeignRestiveYears);
}

LOCAL void bget(BinIn &in, Deputy &v) {
    bget(in, v.Name);
    bget(in, v.Competence);
    bget(in, v.Loyalty);
    bget(in, v.YearsInPost);
    bget(in, v.Title);
    bget(in, v.Personality);
}

LOCAL void bget(BinIn &in, General &v) {
    bget(in, v.Name);
    bget(in, v.Competence);
    bget(in, v.Loyalty);
    bget(in, v.YearsInPost);
    bget(in, v.Trait);
    bget(in, v.BattlesWon);
    bget(in, v.BattlesLost);
}

LOCAL void bget(BinIn &in, WarDesign &v) {
    bget(in, v.TargetID);
    bget(in, v.Since);
    bget(in, v.ReadyIn);
}

LOCAL void bget(BinIn &in, TroopCohort &v) {
    bget(in, v.Count);
    bget(in, v.Term);
    bget(in, v.YearsServed);
}

LOCAL void bget(BinIn &in, WorldState &v) {
    bget(in, v.Year);
    bget(in, v.MaxYears);
    bget(in, v.PlayerID);
    bget(in, v.RulerName);
    bget(in, v.ClimatePhase);
    bget(in, v.ClimateYearsLeft);
    bget(in, v.Nations);
    bget(in, v.Relations);
    bget(in, v.Wars);
    bget(in, v.TradePacts);
    bget(in, v.Alliances);
    bget(in, v.Tributes);
    bgetMap(in, v.Truces);
    bgetMap(in, v.UnderminedAlliances);
    bget(in, v.MilitaryPrisoners);
    bget(in, v.CivilianCaptives);
    bget(in, v.CapturedPriests);
    bgetMap(in, v.ProvinceOwners);
    bget(in, v.TurnActionsUsed);
    bgetCampaigns(in, v.Campaigns);
    bget(in, v.Chronicle);
    bget(in, v.RNGSeed);
    bget(in, v.NextCampaignNum);
    bget(in, v.GameOver);
    bget(in, v.EndlessMode);
    bget(in, v.DeputyYear);
    bget(in, v.DeputyLetter);
    bget(in, v.RulesVersion);
    bget(in, v.ReturningArmies);
}

LOCAL void bget(BinIn &in, ReturningArmy &v) {
    bget(in, v.NationID);
    bget(in, v.From);
    bget(in, v.Troops);
    bget(in, v.Cavalry);
    bget(in, v.Chariots);
    bget(in, v.Fleet);
    bget(in, v.YearsLeft);
}

LOCAL void bget(BinIn &in, Campaign &v) {
    bget(in, v.ID);
    bget(in, v.AttackerID);
    bget(in, v.DefenderID);
    bget(in, v.Objective);
    bget(in, v.TroopsCommitted);
    bget(in, v.CavalryCommitted);
    bget(in, v.ChariotsCommitted);
    bget(in, v.FleetCommitted);
    bget(in, v.DistanceYears);
    bget(in, v.Terrain);
    bget(in, v.GeneralName);
    bget(in, v.RulerPresent);
    bget(in, v.TurnsActive);
    bget(in, v.Progress);
    bget(in, v.SupplyLevel);
    bget(in, v.SupplyMode);
    bget(in, v.Frontier);
    bget(in, v.MarchYearsLeft);
    bget(in, v.YearsAway);
    bget(in, v.SurpriseAttack);
    bget(in, v.DeadOfSickness);
    bget(in, v.SickThisYear);
    bget(in, v.TransitPath);
}

LOCAL void bget(BinIn &in, Tribute &v) {
    bget(in, v.Overlord);
    bget(in, v.Amount);
}

bool ReadWorldBin(WorldState *world, FILE *f, Str *err) {
    BinIn in;
    in.f = f;
    in.err = "";
    char magic[8];
    in.bytes(magic, 8);
    if (!in.ok() || memcmp(magic, BIN_MAGIC, 8) != 0) {
        *err = "this is not a Kalyria save file";
        return false;
    }
    unsigned format = in.count();
    unsigned long check = in.count();
    check |= (unsigned long)in.count() << 16;
    if (!in.ok() || format != BIN_FORMAT || check != BIN_CHECK) {
        *err = "this save file was written by a different version of the game";
        return false;
    }
    g_sumA = 1;
    g_sumB = 0;
    g_bloading = world;
    bget(in, *world);
    g_bloading = 0;
    unsigned long a = g_sumA, b = g_sumB;
    unsigned gotA = in.count();
    unsigned gotB = in.count();
    if (in.ok() && (gotA != a || gotB != b)) in.fail("the save file is damaged (its checksum is wrong)");
    *err = in.err;
    return in.ok();
}
