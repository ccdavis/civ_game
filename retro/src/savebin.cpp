// savebin.cpp - writes and reads a world in the port's binary save format (see save.h).
// Written by tools/mkdump.py from the saved fields listed in types.h; do not edit by hand.
// The format is described at the top of tools/mkdump.py.
#include "save.h"
#if defined(KALYRIA_EXTSTR)
#include "strpool.h"
#endif

static const char BIN_MAGIC[8] = {'K', 'A', 'L', 'Y', 'R', 'I', 'A', 0x1A};
enum { BIN_FORMAT = 1 };
static const unsigned long BIN_CHECK = 0xA756208FUL; // changes when the saved fields do

struct BinIO {
    FILE *f;
    bool write;
    Str err;
    unsigned long sumA, sumB;
    WorldState *loading;
    char *buf;
    unsigned bufCap;

    bool ok() const { return err[0] == 0; }
    void fail(Str msg);
    void sumByte(unsigned v);
    void wByte(unsigned v);
    unsigned rByte();
    void wCount(unsigned v);
    unsigned rCount();
    void bytes(void *p, unsigned n);
    void readText();
    void writeText(Str s);
};

void BinIO::fail(Str msg) {
    if (err[0] == 0) err = msg;
}
void BinIO::sumByte(unsigned v) {
    sumA += v & 0xFFu;
    if (sumA >= 65521UL) sumA -= 65521UL;
    sumB += sumA;
    if (sumB >= 65521UL) sumB -= 65521UL;
}
void BinIO::wByte(unsigned v) {
    sumByte(v);
    fputc((int)(v & 0xFFu), f);
}
unsigned BinIO::rByte() {
    if (!ok()) return 0;
    int c = fgetc(f);
    if (c == EOF) {
        fail("the save file ends too soon");
        return 0;
    }
    sumByte((unsigned)c);
    return (unsigned)c;
}
void BinIO::wCount(unsigned v) {
    wByte(v);
    wByte(v >> 8);
}
unsigned BinIO::rCount() {
    unsigned lo = rByte();
    return lo | (rByte() << 8);
}
void BinIO::bytes(void *p, unsigned n) {
    if (write) {
        const unsigned char *b = (const unsigned char *)p;
        for (unsigned i = 0; i < n; i++) sumByte(b[i]);
        fwrite(p, 1, n, f);
    } else {
        if (!ok()) return;
        if (fread(p, 1, n, f) != n) {
            fail("the save file ends too soon");
            return;
        }
        const unsigned char *b = (const unsigned char *)p;
        for (unsigned i = 0; i < n; i++) sumByte(b[i]);
    }
}
void BinIO::readText() {
    unsigned n = rByte();
    if (n == 255) n = rCount();
    buf[0] = 0;
    if (n >= bufCap) {
        fail("the save file is damaged (a text is too long)");
        return;
    }
    bytes(buf, n);
    buf[ok() ? n : 0] = 0;
}
void BinIO::writeText(Str s) {
#if defined(KALYRIA_EXTSTR)
    TmpScope scope;
    s = strResolve(s);
#endif
    unsigned n = (unsigned)strlen(s);
    if (n > 0xFFFFu) n = 0xFFFFu;
    if (n < 255) {
        wByte(n);
    } else {
        wByte(255);
        wCount(n);
    }
    bytes((void *)s, n);
}

LOCAL Str lastingBin(const char *s) {
    Str k = nationKey(s);
    return k[0] ? k : keep(s);
}
LOCAL void bsync(BinIO &io, Str &v) {
    if (io.write) {
        io.writeText(v);
    } else {
        io.readText();
        v = io.ok() ? lastingBin(io.buf) : "";
    }
}
LOCAL void bsync(BinIO &io, Int &v) {
    if (io.write) {
        unsigned long u = (unsigned long)v;
        io.wByte((unsigned)(u & 0xFF));
        io.wByte((unsigned)((u >> 8) & 0xFF));
        io.wByte((unsigned)((u >> 16) & 0xFF));
        io.wByte((unsigned)((u >> 24) & 0xFF));
    } else {
        unsigned long u = io.rByte();
        u |= (unsigned long)io.rByte() << 8;
        u |= (unsigned long)io.rByte() << 16;
        u |= (unsigned long)io.rByte() << 24;
        v = (u & 0x80000000UL) ? -(Int)((0xFFFFFFFFUL - u) + 1UL) : (Int)u;
    }
}
#if !(defined(KALYRIA_FIXED) && !defined(KALYRIA_FIXED_AST))
LOCAL void bsync(BinIO &io, real &v) {
    if (io.write) {
        io.bytes(&v, (unsigned)sizeof(real));
    } else {
        real r = 0;
        io.bytes(&r, (unsigned)sizeof(real));
        if (io.ok()) v = r;
    }
}
#endif
LOCAL void bsyncI64(BinIO &io, i64 &v) {
#if defined(__TURBOC__)
    if (io.write) {
        unsigned char pad[4];
        unsigned char fill = v < 0 ? 0xFFu : 0x00u;
        pad[0] = pad[1] = pad[2] = pad[3] = fill;
        io.bytes(&v, 4);
        io.bytes(pad, 4);
    } else {
        i64 r = 0;
        unsigned char pad[4];
        io.bytes(&r, 4);
        io.bytes(pad, 4);
        if (io.ok()) v = r;
    }
#else
    if (io.write) {
        io.bytes(&v, 8);
    } else {
        i64 r = 0;
        io.bytes(&r, 8);
        if (io.ok()) v = r;
    }
#endif
}
LOCAL void bsync(BinIO &io, bool &v) {
    if (io.write) io.wByte(v ? 1u : 0u);
    else v = io.rByte() != 0;
}
enum { BK_STR = 1, BK_INT, BK_REAL, BK_BOOL, BK_I64 };
struct BinField { unsigned short off; unsigned char kind; };
LOCAL void bsyncFields(BinIO &io, void *base, const BinField *fs, int count) {
    char *b = (char *)base;
    for (int i = 0; i < count; i++) {
        void *p = b + fs[i].off;
        switch (fs[i].kind) {
        case BK_STR:  bsync(io, *(Str *)p); break;
        case BK_INT:  bsync(io, *(Int *)p); break;
        case BK_REAL: bsync(io, *(real *)p); break;
        case BK_BOOL: bsync(io, *(bool *)p); break;
        case BK_I64:  bsyncI64(io, *(i64 *)p); break;
        }
    }
}
LOCAL void bsync(BinIO &io, NationPair &p) {
    bsync(io, p.a);
    bsync(io, p.b);
}
LOCAL void bsync(BinIO &io, ChronicleLog &c) {
    if (io.write) {
        io.wCount((unsigned)c.len());
        for (int i = 0; i < c.len(); i++) io.writeText(c[i]);
    } else {
        unsigned n = io.rCount();
        c.clear();
        for (unsigned i = 0; i < n && io.ok(); i++) {
            io.readText();
            if (io.ok()) c.push(io.buf);
        }
    }
}

LOCAL void bsync(BinIO &io, Nation &v);
LOCAL void bsync(BinIO &io, TempleState &v);
LOCAL void bsync(BinIO &io, ReligiousRequest &v);
LOCAL void bsync(BinIO &io, PolicyState &v);
LOCAL void bsync(BinIO &io, TechState &v);
LOCAL void bsync(BinIO &io, GreerState &v);
LOCAL void bsync(BinIO &io, CaptiveCohort &v);
LOCAL void bsync(BinIO &io, Deputy &v);
LOCAL void bsync(BinIO &io, General &v);
LOCAL void bsync(BinIO &io, WarDesign &v);
LOCAL void bsync(BinIO &io, TroopCohort &v);
LOCAL void bsync(BinIO &io, WorldState &v);
LOCAL void bsync(BinIO &io, ReturningArmy &v);
LOCAL void bsync(BinIO &io, Campaign &v);
LOCAL void bsync(BinIO &io, Tribute &v);

template <class T> void bsyncFixed(BinIO &io, T *items, int &len, int cap) {
    if (io.write) {
        io.wCount((unsigned)len);
        for (int i = 0; i < len; i++) bsync(io, items[i]);
    } else {
        unsigned n = io.rCount();
        len = 0;
        if (n > (unsigned)cap) {
            io.fail("the save file is damaged (a list is too long)");
            return;
        }
        for (unsigned i = 0; i < n && io.ok(); i++) {
            T item;
            goZeroAt(&item);
            bsync(io, item);
            if (io.ok()) items[len++] = item;
        }
    }
}
template <class T> void bsync(BinIO &io, HeapVec<T> &v) {
    if (io.write) {
        io.wCount((unsigned)v.len());
        for (int i = 0; i < v.len(); i++) bsync(io, v[i]);
    } else {
        unsigned n = io.rCount();
        v.clear();
        if (n > 256u) {
            io.fail("the save file is damaged (a list is too long)");
            return;
        }
        for (unsigned i = 0; i < n && io.ok(); i++) {
            T item;
            goZeroAt(&item);
            bsync(io, item);
            if (io.ok()) v.push(item);
        }
    }
}
LOCAL void bsyncCampaigns(BinIO &io, HeapVec<Campaign *> &v) {
    if (io.write) {
        io.wCount((unsigned)v.len());
        for (int i = 0; i < v.len(); i++) bsync(io, *v[i]);
    } else {
        unsigned n = io.rCount();
        v.clear();
        if (n > 64u) {
            io.fail("the save file is damaged (too many campaigns)");
            return;
        }
        for (unsigned i = 0; i < n && io.ok(); i++) {
            Campaign *c = io.loading->allocCampaign();
            bsync(io, *c);
            v.push(c);
        }
    }
}
template <class V> void bsync(BinIO &io, NationMap<V> &m) {
    if (io.write) {
        io.wByte(m.present);
        for (int i = 0; i < NATION_COUNT; i++)
            if (m.hasAt(i)) bsync(io, m.vals[i]);
    } else {
        unsigned mask = io.rByte();
        m.make();
        for (int i = 0; i < NATION_COUNT && io.ok(); i++)
            if ((mask >> i) & 1u) bsync(io, m.at(NationOrder[i]));
    }
}
template <class V> void bsync(BinIO &io, NationMatrix<V> &m) {
    if (io.write) {
        io.wByte(m.present);
        for (int i = 0; i < NATION_COUNT; i++)
            if (m.hasRowAt(i)) bsync(io, m.rows[i]);
    } else {
        unsigned mask = io.rByte();
        m.make();
        for (int i = 0; i < NATION_COUNT && io.ok(); i++)
            if ((mask >> i) & 1u) bsync(io, m.row(NationOrder[i]));
    }
}
template <class V> void bsyncSMap(BinIO &io, Str *keys, V *vals, int &len, bool &made, int cap, bool keeps) {
    if (io.write) {
        io.wCount((unsigned)len);
        for (int i = 0; i < len; i++) {
            io.writeText(keys[i]);
            bsync(io, vals[i]);
        }
    } else {
        unsigned n = io.rCount();
        len = 0;
        made = true;
        if (n > (unsigned)cap) {
            io.fail("the save file is damaged (a table is too long)");
            return;
        }
        for (unsigned i = 0; i < n && io.ok(); i++) {
            io.readText();
            if (!io.ok()) break;
            Str key = lastingBin(io.buf);
            int idx = smapFind(keys, len, key);
            if (idx < 0) {
                idx = len++;
                keys[idx] = keeps ? keep(key) : key;
                goZeroAt(&vals[idx]);
            }
            bsync(io, vals[idx]);
        }
    }
}
LOCAL void bsync(BinIO &io, NationTable &t) {
    if (io.write) {
        unsigned mask = 0;
        int i;
        for (i = 0; i < NATION_COUNT; i++)
            if (t.slots[i]) mask |= 1u << i;
        io.wByte(mask);
        for (i = 0; i < NATION_COUNT; i++)
            if (t.slots[i]) bsync(io, *t.slots[i]);
    } else {
        unsigned mask = io.rByte();
        for (int i = 0; i < NATION_COUNT && io.ok(); i++)
            if ((mask >> i) & 1u) bsync(io, *t.add(NationOrder[i]));
    }
}

LOCAL void bsync(BinIO &io, Nation &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.ID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Name - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.ShortName - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Capital - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.RegionDesc - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.SocietyDesc - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.CurrencyName - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.IsCoastal - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.IsIsland - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.Attractiveness - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Friendliness - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Warlikeness - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Industriousness - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Guile - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.RepairFund - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Smallholders - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.UrbanFree - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Slaves - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.EstateShare - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Monetization - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Treasury - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.CoinPurity - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.GrainStores - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Granaries - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.GrainSoldThisYear - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Provinces - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.DoctrineID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.ServiceTerm - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.StandingTroops - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 29);
    bsync(io, v.TroopCohorts);
    const BinField f2[] = {
        {(unsigned short)((char *)&v.ShortTermRaisedThisYear - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.LastShortTermMustered - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.LastCareerRetired - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.MilitiaTroops - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.MilitiaInitialThisYear - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.MilitiaRaisedThisYear - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.FastCavalry - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Chariots - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Fleet - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.ArmyTraining - (char *)&v), BK_REAL},
    };
    bsyncFields(io, &v, f2, 10);
    bsync(io, v.FailedAttacks);
    bsync(io, v.PeaceRefusedUntil);
    if (io.write) {
        io.wByte(v.Design ? 1u : 0u);
        if (v.Design) bsync(io, *v.Design);
    } else {
        if (io.rByte() != 0) {
            bsync(io, v.DesignStore);
            v.Design = &v.DesignStore;
        } else {
            v.Design = 0;
        }
    }
    bsyncSMap(io, v.EnvoyMemory.keys, v.EnvoyMemory.vals.ptr(), v.EnvoyMemory.n, v.EnvoyMemory.made, v.EnvoyMemory.cap(), v.EnvoyMemory.keeps);
    bsync(io, v.Fortifications);
    bsync(io, v.General);
    bsync(io, v.Deputy);
    const BinField f3[] = {
        {(unsigned short)((char *)&v.ReformTargetID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.ReformYearsLeft - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Stability - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.SlaveUnrest - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.AssimilationUnrest - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Prestige - (char *)&v), BK_REAL},
    };
    bsyncFields(io, &v, f3, 6);
    bsync(io, v.Captives);
    bsync(io, v.Greer);
    bsync(io, v.Tech);
    bsync(io, v.Policy);
    bsync(io, v.Religion);
    const BinField f4[] = {
        {(unsigned short)((char *)&v.RulerLocation - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Alive - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.ConqueredBy - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.LastCoinNet - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.LastGrainNet - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.LastBirthsK - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.LastDeathsK - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.BattleDeathsThisYearK - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.LastWeather - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.PlagueCooldown - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f4, 10);
}

LOCAL void bsync(BinIO &io, TempleState &v) {
    bsync(io, v.StateReligionID);
    bsyncSMap(io, v.FaithShares.keys, v.FaithShares.vals.ptr(), v.FaithShares.n, v.FaithShares.made, v.FaithShares.cap(), v.FaithShares.keeps);
    const BinField f1[] = {
        {(unsigned short)((char *)&v.PriesthoodName - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.PriesthoodInfluence - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.PriesthoodSatisfaction - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.TempleWealth - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.TempleNetwork - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.GreatTemples - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Policy - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.RitesHeldThisYear - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.LastPopularOfferings - (char *)&v), BK_REAL},
    };
    bsyncFields(io, &v, f1, 9);
    if (io.write) {
        io.wByte(v.PendingRequest ? 1u : 0u);
        if (v.PendingRequest) bsync(io, *v.PendingRequest);
    } else {
        if (io.rByte() != 0) {
            bsync(io, v.PendingStore);
            v.PendingRequest = &v.PendingStore;
        } else {
            v.PendingRequest = 0;
        }
    }
}

LOCAL void bsync(BinIO &io, ReligiousRequest &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.Kind - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Title - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Description - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.TargetNationID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.CoinCost - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.TimberCost - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.YearsLeft - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Accepted - (char *)&v), BK_BOOL},
    };
    bsyncFields(io, &v, f1, 8);
}

LOCAL void bsync(BinIO &io, PolicyState &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.TaxLevel - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.LandPolicy - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.CapitalStance - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.WorksFocus - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.TechPatronage - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.SlaveryPolicy - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.CoinPolicy - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.CaptivePolicy - (char *)&v), BK_STR},
    };
    bsyncFields(io, &v, f1, 8);
}

LOCAL void bsync(BinIO &io, TechState &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.Agronomy - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.AgronomyProgress - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Mechanics - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.MechanicsProgress - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Civic - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.CivicProgress - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Philosophy - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.PhilosophyProgress - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Focus - (char *)&v), BK_STR},
    };
    bsyncFields(io, &v, f1, 9);
}

LOCAL void bsync(BinIO &io, GreerState &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.SoilFertility - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Forests - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.MineReserves - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.VirginLand - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Capital - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Roads - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Canals - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Aqueducts - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Harbors - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Waste - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.Peak - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.LastCapital - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.LastProduction - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.LastMaintenance - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.LastSurplus - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.CrisisType - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.CollapseStage - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.CrisisStreak - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 18);
}

LOCAL void bsync(BinIO &io, CaptiveCohort &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.OriginID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Kind - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Status - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Count - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.AmountK - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.YearsHeld - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.ForeignRestiveYears - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 7);
}

LOCAL void bsync(BinIO &io, Deputy &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.Name - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Competence - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Loyalty - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.YearsInPost - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Title - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Personality - (char *)&v), BK_STR},
    };
    bsyncFields(io, &v, f1, 6);
}

LOCAL void bsync(BinIO &io, General &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.Name - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Competence - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Loyalty - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.YearsInPost - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Trait - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.BattlesWon - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.BattlesLost - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 7);
}

LOCAL void bsync(BinIO &io, WarDesign &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.TargetID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Since - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.ReadyIn - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 3);
}

LOCAL void bsync(BinIO &io, TroopCohort &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.Count - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Term - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.YearsServed - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 3);
}

LOCAL void bsync(BinIO &io, WorldState &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.Year - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.MaxYears - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.PlayerID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.RulerName - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.ClimatePhase - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.ClimateYearsLeft - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 6);
    bsync(io, v.Nations);
    bsync(io, v.Relations);
    bsync(io, v.Wars);
    bsync(io, v.TradePacts);
    bsync(io, v.Alliances);
    bsync(io, v.Tributes);
    bsyncSMap(io, v.Truces.keys, v.Truces.vals.ptr(), v.Truces.n, v.Truces.made, v.Truces.cap(), v.Truces.keeps);
    bsyncSMap(io, v.UnderminedAlliances.keys, v.UnderminedAlliances.vals.ptr(), v.UnderminedAlliances.n, v.UnderminedAlliances.made, v.UnderminedAlliances.cap(), v.UnderminedAlliances.keeps);
    bsync(io, v.MilitaryPrisoners);
    bsync(io, v.CivilianCaptives);
    bsync(io, v.CapturedPriests);
    bsyncSMap(io, v.ProvinceOwners.keys, v.ProvinceOwners.vals.ptr(), v.ProvinceOwners.n, v.ProvinceOwners.made, v.ProvinceOwners.cap(), v.ProvinceOwners.keeps);
#if defined(KALYRIA_COMPACT)
    if (!io.write) v.InvalidateProvCache();
#endif
    bsync(io, v.TurnActionsUsed);
    bsyncCampaigns(io, v.Campaigns);
    bsync(io, v.Chronicle);
    const BinField f2[] = {
        {(unsigned short)((char *)&v.RNGSeed - (char *)&v), BK_I64},
        {(unsigned short)((char *)&v.NextCampaignNum - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.GameOver - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.EndlessMode - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.DeputyYear - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f2, 5);
    bsync(io, v.DeputyLetter);
    bsync(io, v.RulesVersion);
    bsync(io, v.ReturningArmies);
}

LOCAL void bsync(BinIO &io, ReturningArmy &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.NationID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.From - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Troops - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Cavalry - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Chariots - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Fleet - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.YearsLeft - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 7);
}

LOCAL void bsync(BinIO &io, Campaign &v) {
    const BinField f1[] = {
        {(unsigned short)((char *)&v.ID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.AttackerID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.DefenderID - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Objective - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.TroopsCommitted - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.CavalryCommitted - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.ChariotsCommitted - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.FleetCommitted - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.DistanceYears - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Terrain - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.GeneralName - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.RulerPresent - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.TurnsActive - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.Progress - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.SupplyLevel - (char *)&v), BK_REAL},
        {(unsigned short)((char *)&v.SupplyMode - (char *)&v), BK_STR},
        {(unsigned short)((char *)&v.Frontier - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.MarchYearsLeft - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.YearsAway - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.SurpriseAttack - (char *)&v), BK_BOOL},
        {(unsigned short)((char *)&v.DeadOfSickness - (char *)&v), BK_INT},
        {(unsigned short)((char *)&v.SickThisYear - (char *)&v), BK_INT},
    };
    bsyncFields(io, &v, f1, 22);
    bsyncFixed(io, v.TransitPath.items.ptr(), v.TransitPath.n, v.TransitPath.cap());
}

LOCAL void bsync(BinIO &io, Tribute &v) {
    bsync(io, v.Overlord);
    bsync(io, v.Amount);
}

void WriteWorldBin(WorldState *world, FILE *f) {
    BinIO io;
    io.f = f; io.write = true; io.err = ""; io.sumA = 1; io.sumB = 0; io.loading = 0; io.buf = 0; io.bufCap = 0;
    io.bytes((void *)BIN_MAGIC, 8);
    io.wCount(BIN_FORMAT);
    io.wCount((unsigned)(BIN_CHECK & 0xFFFFUL));
    io.wCount((unsigned)(BIN_CHECK >> 16));
    io.sumA = 1;
    io.sumB = 0;
    bsync(io, *world);
    unsigned a = (unsigned)io.sumA, b = (unsigned)io.sumB;
    io.wCount(a);
    io.wCount(b);
}

bool ReadWorldBin(WorldState *world, FILE *f, Str *err) {
    BinIO io;
    io.f = f; io.write = false; io.err = ""; io.sumA = 1; io.sumB = 0; io.loading = world;
    io.bufCap = 4096;
    io.buf = (char *)malloc(io.bufCap);
    if (!io.buf) fatal("out of memory");
    char magic[8];
    io.bytes(magic, 8);
    if (!io.ok() || memcmp(magic, BIN_MAGIC, 8) != 0) {
        free(io.buf);
        *err = "this is not a Kalyria save file";
        return false;
    }
    unsigned format = io.rCount();
    unsigned long check = io.rCount();
    check |= (unsigned long)io.rCount() << 16;
    if (!io.ok() || format != BIN_FORMAT || check != BIN_CHECK) {
        free(io.buf);
        *err = "this save file was written by a different version of the game";
        return false;
    }
    io.sumA = 1;
    io.sumB = 0;
    bsync(io, *world);
    unsigned long a = io.sumA, b = io.sumB;
    unsigned gotA = io.rCount();
    unsigned gotB = io.rCount();
    if (io.ok() && (gotA != a || gotB != b)) io.fail("the save file is damaged (its checksum is wrong)");
    free(io.buf);
    *err = io.err;
    return io.ok();
}
