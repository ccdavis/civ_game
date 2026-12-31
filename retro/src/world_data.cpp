// world_data.cpp - translation of internal/game/world_data.go, with FormatObjective from rng.go.
#include "api.h"

// DoctrineOrder defines the canonical display order of military doctrines.
const Str DoctrineOrder[DOCTRINE_COUNT] = {
    "athenian",
    "spartan",
    "roman",
    "carthaginian",
    "persian",
    "macedonian",
    "frontier",
};

// Doctrines holds the seven classical military doctrines of Kalyria.
// PORT-NOTE: the Go map literal is a table filled on first use, in DoctrineOrder order;
// Doctrines(id) is Doctrines[id] (a zero-valued doctrine when absent) and HasDoctrine(id) is the
// presence test.
struct DocInit {
    Str id, name, insp, org, desc, strengths, weaknesses;
    FixedRaw heavy, light, cav, naval, siege, standRatio, merc, coinK, grainK, train;
    Int reformYears;
    FixedRaw reformCost;
    Str tbKey[4];
    FixedRaw tbVal[4];
};

LOCAL const MilitaryDoctrine *doctrineTable() {
    static const DocInit STATIC_FAR init[DOCTRINE_COUNT] = {
        {
            "athenian", "Civic Hoplite & Trireme Fleet (Athenian)", "Classical Athens",
            "Citizen Hoplite Levy & Paid Oarsmen",
            "A citizen levy of bronze-clad spearmen backed by swift trireme squadrons and walled harbors. "
            "Master of the sea lanes and sudden descents upon a hostile coast, "
            "it fields few horsemen and depends ashore upon husbandmen who must return to their harvests.",
            "Mastery at sea, swift coastal raids, stout harbor defenses, and modest peacetime land upkeep.",
            "Thin cavalry on open plains; citizen levies chafe when campaigns drag past the harvest.",
            1.05, 0.95, 0.70, 1.45, 1.00, 0.35, 0.15, 8.5, 1.8, 68.0, 5, 260.0,
            {"coastal", "hills", "plain", 0}, {0.25, 0.05, -0.05, 0},
        },
        {
            "spartan", "Warrior-Caste Phalanx (Spartan)", "Classical Sparta",
            "Sworn Brotherhood of Heavy Spearmen",
            "A sworn brotherhood bred from boyhood to war and drilled into an unbroken wall of bronze shields. "
            "Peerless in close battle and narrow defiles, it is ever straitened for citizen numbers, "
            "ships, and horse, since its warriors live off the labor of bound helots at home.",
            "Unmatched discipline and nerve in the heavy line; formidable in defiles and pitched battle.",
            "Scant citizen reserves, weak fleet and siegecraft, few horsemen, and grave peril at home when the army marches afar.",
            1.48, 0.75, 0.55, 0.55, 0.75, 0.80, 0.05, 6.0, 2.4, 90.0, 7, 320.0,
            {"pass", "river", "plain", "siege"}, {0.30, 0.15, 0.10, -0.15},
        },
        {
            "roman", "Manipular Citizen-Levy & Engineers (Roman)", "Mid-to-Late Roman Republic",
            "Citizen Cohorts & Camp Engineers",
            "Supple lines of heavy infantry drawn from freeholding farmers, schooled as thoroughly with pick and spade "
            "as with javelin and sword. Though lacking the dash of eastern horsemen, these cohorts fortify every camp, "
            "press sieges methodically, and endure long wars that break flashier hosts.",
            "Steady on every ground, masterful in siegeworks and entrenched camps, and sustained by deep citizen reserves.",
            "Modest cavalry; its recruiting base withers if great latifundia estates swallow the freeholding peasantry.",
            1.28, 1.05, 0.85, 0.85, 1.35, 0.45, 0.05, 7.5, 2.1, 78.0, 6, 280.0,
            {"hills", "siege", "river", "plain"}, {0.20, 0.25, 0.10, 0.08},
        },
        {
            "carthaginian", "Mercenary & Naval Combine (Carthaginian)", "Carthage",
            "Sacred Citizen Band, Hired Auxiliaries & War Fleet",
            "A rich seafaring armament uniting a great fleet of war-galleys with hired companies from every shore: "
            "steppe horsemen, island slingers, veteran spearmen, and war beasts. "
            "So long as silver flows from the counting-houses it strikes hard, but an empty chest turns its own camps mutinous.",
            "Supple combined arms and formidable sea power that spare citizen husbandmen from the ranks.",
            "Costly in coin; hired companies waver or mutiny when pay falls into arrears or the coinage is debased.",
            1.00, 1.20, 1.25, 1.40, 1.10, 0.55, 0.70, 12.5, 1.9, 72.0, 5, 300.0,
            {"coastal", "plain", "hills", 0}, {0.22, 0.15, 0.05, 0},
        },
        {
            "persian", "Imperial Cavalry & Provincial Levies (Persian)", "Achaemenid Persia",
            "Standing Royal Guard, Noble Cavalry & Satrapal Levies",
            "A vast imperial host built around an armored royal guard, clouds of horse-archers, "
            "noble lancers, and the levies of many provinces. On wide plains it sweeps lesser armies from the field, "
            "though its baggage trains are heavy to feed and its multitudes crowd awkwardly in narrow mountain passes.",
            "Commanding cavalry and archery, deep provincial levies, and ample engineers for a siege.",
            "Cramped and vulnerable in mountain passes; demands heavy stores of grain and coin to keep the field.",
            0.92, 1.22, 1.45, 0.95, 1.12, 0.50, 0.25, 9.5, 2.3, 66.0, 6, 310.0,
            {"plain", "river", "pass", 0}, {0.28, 0.05, -0.18, 0},
        },
        {
            "macedonian", "Pike Phalanx & Companion Cavalry (Macedonian)", "Philip II & Alexander",
            "Standing Pike Phalanx & Noble Companion Horse",
            "A standing royal army drilled to fight as hammer and anvil: dense syntagmata of long pikes pin the enemy line "
            "while heavy companion cavalry drive home the decisive blow. Costly to maintain and slow to school, "
            "it is unmatched in a set-piece battle on open ground.",
            "Deadly concert of pike and heavy horse, seasoned regular ranks, and formidable siege engines.",
            "Heavy standing outlay in silver, long years required to train, and only a modest war fleet.",
            1.32, 1.00, 1.35, 0.75, 1.22, 0.75, 0.20, 11.0, 2.2, 84.0, 7, 350.0,
            {"plain", "river", "hills", 0}, {0.22, 0.12, -0.05, 0},
        },
        {
            "frontier", "Frontier Militia & Forest Skirmishers", "Thracian / Samnite / Highland Confederacies",
            "Clan Warbands, Woodsmen & Highland Skirmishers",
            "Hardy clan warbands, bowmen, and javelineers who know every timbered ridge, hollow road, and river ford. "
            "Light upon the treasury and ruinous to invaders in broken country, "
            "they lack the weight of armor to stand before a heavy phalanx on level ground.",
            "Lightest upkeep of all traditions, deadly in hills, woods, and passes, and sparing of the harvest.",
            "Ill-suited to pitched battle on open plains or the slow reduction of walled cities.",
            0.80, 1.35, 0.95, 0.65, 0.70, 0.20, 0.05, 4.5, 1.5, 62.0, 4, 190.0,
            {"hills", "pass", "river", "plain"}, {0.28, 0.22, 0.15, -0.15},
        },
    };
    static RawArr<MilitaryDoctrine, DOCTRINE_COUNT> table;
    static bool filled = false;
    if (filled) return table.ptr();
    filled = true;
    for (int i = 0; i < DOCTRINE_COUNT; i++) {
        table[i] = MilitaryDoctrine();
        MilitaryDoctrine *d = &table[i];
        const DocInit STATIC_FAR &s = init[i];
        d->ID = s.id;
        d->Name = s.name;
        d->HistoricalInspiration = s.insp;
        d->Organization = s.org;
        d->Description = s.desc;
        d->Strengths = s.strengths;
        d->Weaknesses = s.weaknesses;
        d->HeavyInfantry = fromFixedRaw(s.heavy);
        d->LightInfantry = fromFixedRaw(s.light);
        d->Cavalry = fromFixedRaw(s.cav);
        d->Naval = fromFixedRaw(s.naval);
        d->Siege = fromFixedRaw(s.siege);
        d->StandingRatio = fromFixedRaw(s.standRatio);
        d->MercenaryReliance = fromFixedRaw(s.merc);
        d->UpkeepCoinPerK = fromFixedRaw(s.coinK);
        d->UpkeepGrainPerK = fromFixedRaw(s.grainK);
        d->TrainingBase = fromFixedRaw(s.train);
        d->ReformYears = s.reformYears;
        d->ReformCostCoin = fromFixedRaw(s.reformCost);
        for (int j = 0; j < 4 && s.tbKey[j]; j++) {
            real tv = fromFixedRaw(s.tbVal[j]);
            d->TerrainBonuses.set(s.tbKey[j], tv);
        }
    }
    return table.ptr();
}

const MilitaryDoctrine &Doctrines(Str id) {
    static const MilitaryDoctrine zero;
    const MilitaryDoctrine *table = doctrineTable();
    for (int i = 0; i < DOCTRINE_COUNT; i++) {
        if (seq(table[i].ID, id)) {
            return table[i];
        }
    }
    return zero;
}

bool HasDoctrine(Str id) {
    const MilitaryDoctrine *table = doctrineTable();
    for (int i = 0; i < DOCTRINE_COUNT; i++) {
        if (seq(table[i].ID, id)) {
            return true;
        }
    }
    return false;
}

// RouteInfo describes the direct or transit route between two realms. (The struct is in types.h.)

// Geography maps each realm to its direct neighbors and route metadata. A bordering realm, or one
// a single voyage away, is reached and fought within the year (Distance 1); see marches.go.
// PORT-NOTE: stored in FAR_CONST (GeoInit) and copied into a single RouteInfo on lookup so that
// 49 RouteInfo structs (~1.2 KB) do not occupy DGROUP BSS on 16-bit targets.
struct GeoInit {
    Str src, dst;
    Int dist;
    Str terrain, route;
    bool sea;
};

static const GeoInit STATIC_FAR geoInit[] = {
    {"thalassos", "veldria", 1, "coastal", "sea", true},
    {"thalassos", "orestia", 1, "coastal", "sea", true},
    {"thalassos", "kratos", 1, "coastal", "sea", true},
    {"thalassos", "qart_melqart", 1, "coastal", "sea", true},
    {"thalassos", "solyma", 1, "coastal", "sea", true},
    {"veldria", "thalassos", 1, "coastal", "sea", true},
    {"veldria", "orestia", 1, "river", "land", false},
    {"veldria", "ardasha", 1, "hills", "land", false},
    {"orestia", "thalassos", 1, "coastal", "sea", true},
    {"orestia", "veldria", 1, "river", "land", false},
    {"orestia", "ardasha", 1, "plain", "land", false},
    {"orestia", "kratos", 1, "pass", "land", false},
    {"orestia", "solyma", 1, "river", "land", false},
    {"kratos", "orestia", 1, "pass", "land", false},
    {"kratos", "thalassos", 1, "coastal", "sea", true},
    {"kratos", "qart_melqart", 1, "coastal", "sea", true},
    {"kratos", "solyma", 1, "pass", "land", false},
    {"ardasha", "veldria", 1, "hills", "land", false},
    {"ardasha", "orestia", 1, "plain", "land", false},
    {"ardasha", "solyma", 1, "plain", "land", false},
    {"ardasha", "qart_melqart", 1, "coastal", "sea", true},
    {"qart_melqart", "thalassos", 1, "coastal", "sea", true},
    {"qart_melqart", "kratos", 1, "coastal", "sea", true},
    {"qart_melqart", "solyma", 1, "coastal", "sea", true},
    {"qart_melqart", "ardasha", 1, "coastal", "sea", true},
    {"solyma", "orestia", 1, "river", "land", false},
    {"solyma", "kratos", 1, "pass", "land", false},
    {"solyma", "ardasha", 1, "plain", "land", false},
    {"solyma", "qart_melqart", 1, "coastal", "sea", true},
    {"solyma", "thalassos", 1, "coastal", "sea", true},
};
enum { GEO_INIT_COUNT = (int)(sizeof(geoInit) / sizeof(geoInit[0])) };

const RouteInfo *Geography(Str src, Str dst) {
    static RawArr<RouteInfo, 1> slot;
    for (int i = 0; i < GEO_INIT_COUNT; i++) {
        if (seq(geoInit[i].src, src) && seq(geoInit[i].dst, dst)) {
            slot[0] = RouteInfo();
            slot[0].Distance = geoInit[i].dist;
            slot[0].Terrain = geoInit[i].terrain;
            slot[0].Route = geoInit[i].route;
            slot[0].NeedsSea = geoInit[i].sea;
            return &slot[0];
        }
    }
    return 0;
}

bool HasGeography(Str src) {
    for (int i = 0; i < GEO_INIT_COUNT; i++) {
        if (seq(geoInit[i].src, src)) return true;
    }
    return false;
}

// PORT-NOTE: geographyValue is Geography[src][dst] read as a value, as Go reads a map: a
// zero-valued RouteInfo when there is no such entry.
LOCAL RouteInfo geographyValue(Str src, Str dst) {
    const RouteInfo *info = Geography(src, dst);
    if (info == 0) {
        return RouteInfo();
    }
    return *info;
}

// NeighborOrder defines deterministic neighbor iteration order for Geography lookups.
StrList OrderedNeighbors(Str src) {
    StrList res;
    for (int i = 0; i < NATION_COUNT; i++) {
        Str id = NationOrder[i];
        if (Geography(src, id) != 0) {
            res.push(id);
        }
    }
    return res;
}

// IsDirectNeighbor reports whether dst is directly reachable from src without crossing a third nation.
bool IsDirectNeighbor(Str src, Str dst) {
    return Geography(src, dst) != 0;
}

// The comparison FindTransitRoutes sorts by (a Go closure there).
LOCAL int FindTransitRoutes_compare(const RouteInfo &a, const RouteInfo &b) {
    if (a.NeedsSea != b.NeedsSea) {
        if (!a.NeedsSea) {
            return -1;
        }
        return 1;
    }
    if (a.Distance < b.Distance) {
        return -1;
    }
    if (a.Distance > b.Distance) {
        return 1;
    }
    return scmp(sjoin(a.TransitIDs, ","), sjoin(b.TransitIDs, ","));
}

LOCAL bool FindTransitRoutes_less(const RouteInfo &a, const RouteInfo &b) {
    return FindTransitRoutes_compare(a, b) < 0;
}

struct bfsPath {
    unsigned char nodes[NATION_COUNT];
    unsigned char len;
};

// FindTransitRoutes returns shortest transit routes between non-adjacent nations (empty if direct neighbors).
List<RouteInfo> FindTransitRoutes(Str src, Str dst, bool allowSea) {
    if (seq(src, dst) || IsDirectNeighbor(src, dst)) {
        return List<RouteInfo>();
    }
    int srcIdx = nationIndex(src);
    int dstIdx = nationIndex(dst);
    if (srcIdx < 0 || dstIdx < 0 || !HasGeography(src) || !HasGeography(dst)) {
        return List<RouteInfo>();
    }

    HeapVec<bfsPath> queue;
    HeapVec<bfsPath> found;
    {
        bfsPath start;
        start.nodes[0] = (unsigned char)srcIdx;
        start.len = 1;
        queue.push(start);
    }
    int head = 0;
    int bestLen = -1;

    while (head < queue.len()) {
        bfsPath path = queue[head++];
        if (bestLen >= 0 && (int)path.len > bestLen) {
            break;
        }
        unsigned char curIdx = path.nodes[path.len - 1];
        if ((int)curIdx == dstIdx) {
            bestLen = (int)path.len;
            found.push(path);
            continue;
        }
        if (bestLen >= 0 && (int)path.len >= bestLen) {
            continue;
        }
        Str cur = NationOrder[curIdx];
        for (int i = 0; i < NATION_COUNT; i++) {
            const RouteInfo *info = Geography(cur, NationOrder[i]);
            if (info == 0) continue;
            bool seen = false;
            for (int j = 0; j < (int)path.len; j++) {
                if (path.nodes[j] == (unsigned char)i) {
                    seen = true;
                    break;
                }
            }
            if (seen) continue;
            if (!allowSea && seq(info->Route, "sea")) {
                continue;
            }
            bfsPath nextPath = path;
            nextPath.nodes[nextPath.len++] = (unsigned char)i;
            queue.push(nextPath);
        }
    }

    List<RouteInfo> routes;
    for (int f = 0; f < found.len(); f++) {
        const bfsPath &bp = found[f];
        StrList path;
        path.resize((int)bp.len);
        for (int j = 0; j < (int)bp.len; j++) {
            path[j] = NationOrder[bp.nodes[j]];
        }
        bool needsSea = false;
        Int landLegs = 0;
        RouteInfo lastLeg;
        for (int i = 0; i < path.len() - 1; i++) {
            RouteInfo leg = geographyValue(path[i], path[i + 1]);
            if (seq(leg.Route, "sea")) {
                needsSea = true;
            } else {
                landLegs++;
            }
            lastLeg = leg;
        }
        // Only marching overland across another realm takes a year; a voyage does not.
        Int dist = 1;
        if (landLegs >= 2) {
            dist = 2;
        }
        Str routeKind = "land";
        if (needsSea) {
            routeKind = "sea";
        }
        StrList transitIDs = path.slice(1, path.len() - 1).clone();
        RouteInfo route;
        route.Path = path;
        route.TransitIDs = transitIDs;
        route.NeedsSea = needsSea;
        route.Distance = dist;
        route.Terrain = lastLeg.Terrain;
        route.Route = routeKind;
        routes.push(route);
    }

    // Go sorts with slices.SortFunc. No two routes compare equal (routes between the same two
    // realms differ in their TransitIDs), so the order is the same whatever the sort.
    sortStable(routes.p, routes.len(), FindTransitRoutes_less);
    return routes;
}

// GetRouteInfo returns distance, terrain, and route kind between two nations.
RouteInfo GetRouteInfo(Str src, Str dst) {
    const RouteInfo *info = Geography(src, dst);
    if (info != 0) {
        return *info;
    }
    List<RouteInfo> transitRoutes = FindTransitRoutes(src, dst, true);
    if (transitRoutes.len() > 0) {
        RouteInfo best = transitRoutes[0];
        Str routeKind = "transit";
        if (best.NeedsSea) {
            routeKind = "sea";
        }
        RouteInfo r;
        r.Distance = best.Distance;
        r.Terrain = best.Terrain;
        r.Route = routeKind;
        r.TransitIDs = best.TransitIDs.clone();
        r.Path = best.Path.clone();
        r.NeedsSea = best.NeedsSea;
        return r;
    }
    RouteInfo r;
    r.Distance = 2;
    r.Terrain = "plain";
    r.Route = "distant";
    return r;
}

// WorldOverview is the introductory lore text for Kalyria.
const Str WorldOverview =
    "THE CONTINENT OF KALYRIA & THE GULF OF SARON\n"
    "============================================\n"
    "Bounded on the west by the wide Myrtoan Ocean lies the continent of KALYRIA, a land of\n"
    "alluvial river valleys, terraced limestone highlands, cedar-clad northern ridges, arid\n"
    "southern oases, and island-strewn inner seas.\n"
    "\n"
    "Its peoples stand in the full tide of a classical age. Iron shares break the valley loam,\n"
    "bronze-clad spearmen and trireme fleets contest the straits, and stamped silver passes\n"
    "from hand to hand in the harbor markets while upland villages still reckon their dues in\n"
    "barley and oil. Across the older plains, senator and grandee buy up indebted crofts to\n"
    "work wide estates with captives taken in war.\n"
    "\n"
    "Seven powers contend for primacy around the Gulf of Saron, yet every throne answers to an\n"
    "older reckoning than rival spears. Roads, canals, granaries, fleets, and magistracies must\n"
    "all be kept in repair out of the yearly yield of soil, forest, and mine. When a state's\n"
    "works outgrow the land that feeds them, its splendors become its burden, and the long\n"
    "descent into ruin begins.\n";

// CreateInitialNations builds the seven distinct civilizations of Kalyria.
// Uses Go 1.27 promoted field selectors in struct literals for NationIdentity, NationTraits, and Officer.
// PORT-NOTE: Go returns a new map[string]*Nation; here the realms are added to the table the
// caller gives (the world's own Nations).
void CreateInitialNations(NationTable *nations) {
    initialNations(nations);
    for (int i = 0; i < NATION_COUNT; i++) {
        Str id = NationOrder[i];
        Nation *n = nations->get(id);
        if (n == 0) continue;
        n->Guile = defaultGuile(id);
        if (!ValidWorksFocus(n->Policy.WorksFocus)) {
            n->Policy.WorksFocus = "balanced";
        }
        n->Greer.SyncWorks(id);
        n->Greer.Peak = n->Greer.Capital;
    }
}

struct NationInit {
    Str id, name, shortName, capital, regionDesc, societyDesc, currency;
    bool isIsland;
    Int attr, friendly, warlike, ind;
    FixedRaw smallholders, urbanFree, slaves, estateShare;
    FixedRaw mon, treasury, coinPurity, grainStores;
    Int provinces;
    Str docID;
    Int troops, cav, chariots, fleet;
    FixedRaw train, forts;
    Str genName, genTrait;
    Int genComp;
    Str depName, depTitle, depPers;
    Int depComp;
    FixedRaw stab, slaveUnrest, prestige;
    FixedRaw soil, forests, mines, virgin, cap, lastProd, lastMaint, lastSurp;
    Int tAgro, tMech, tCiv, tPhil;
    Str tFocus, pTax, pLand, pCap, pPatr;
};

void initialNations(NationTable *nations) {
    static const NationInit STATIC_FAR init[NATION_COUNT] = {
        {
            "thalassos", "The League of Thalassos", "Thalassos", "Kyme-on-the-Sound",
            "Western Archipelago & Rocky Headlands on the Gulf of Saron",
            "A seafaring merchant league of shipwrights, potters, and silver-changers. Though rich in coin and civic pride, its stony headlands cannot feed its crowded ports; Thalassos lives by its oars, its trade pacts, and grain brought over the water.",
            "Silver Staters", true, 9, 6, 5, 9,
            520.0, 620.0, 340.0, 0.25, 0.68, 340.0, 0.98, 95.0, 4,
            "athenian", 4500, 200, 0, 65, 70.0, 65.0,
            "Nikandros of Kyme", "Tactician", 7,
            "Kallias", "First Archon", "Scholarly Patron", 7,
            74.0, 18.0, 66.0, 66.0, 62.0, 68.0, 24.0, 66.0, 69.0, 63.0, 6.0,
            0, 1, 1, 1, "mechanics", "moderate", "balanced", "maintain", "modest",
        },
        {
            "orestia", "The Republic of Orestia", "Orestia", "Orestium",
            "Fertile Central Valley of the Great River Halyx",
            "A vigorous civic republic raised upon freeholding country towns along the Halyx. Its legions draw their strength from those small farms, even as senatorial grandees buy up debt-burdened plots to work broad estates with captives of war.",
            "Silver Drachms", false, 8, 6, 7, 8,
            980.0, 400.0, 380.0, 0.35, 0.45, 240.0, 0.95, 145.0, 5,
            "roman", 6500, 500, 0, 22, 76.0, 62.0,
            "Marcus Valerios", "Siegecraft", 8,
            "Gaius Tellenus", "Proconsul", "Cautious Steward", 7,
            76.0, 20.0, 60.0, 92.0, 78.0, 72.0, 48.0, 56.0, 66.0, 53.0, 13.0,
            1, 0, 1, 0, "agronomy", "moderate", "balanced", "expand", "modest",
        },
        {
            "kratos", "The Iron Ephorate of Kratos", "Kratos", "Lakedor",
            "Fortified Highland Basin & Southern Mountain Passes",
            "A stern warrior oligarchy set over a subjected multitude of bound helots. Silver and foreign trade are spurned by law for iron spits and the discipline of the barracks; feared on every field of battle, Kratos rules in unceasing dread of a rising among its bondmen.",
            "Iron Obeloi", false, 3, 2, 9, 5,
            320.0, 140.0, 780.0, 0.62, 0.16, 120.0, 0.90, 135.0, 4,
            "spartan", 8200, 150, 0, 10, 92.0, 58.0,
            "Leonydas the Stern", "Inspirational", 9,
            "Ephor Theron", "Chief Ephor", "Warhawk", 6,
            70.0, 38.0, 68.0, 78.0, 74.0, 76.0, 40.0, 40.0, 48.0, 39.0, 9.0,
            0, 0, 0, 0, "none", "moderate", "favor_estates", "maintain", "none",
        },
        {
            "ardasha", "The Golden Satrapy of Ardasha", "Ardasha", "Susa-Kalyr",
            "Broad Eastern Plains, Royal Roads & Steppe Marches",
            "A splendid eastern monarchy of royal post-roads, watered gardens, horse-breeding plains, and full tribute-chests. Its might and magnificence awe its neighbors, though the yearly upkeep of so many palaces, canals, and garrisons already strains even its wide domains.",
            "Gold Dariks", false, 8, 5, 7, 7,
            1080.0, 580.0, 640.0, 0.48, 0.52, 430.0, 0.97, 185.0, 6,
            "persian", 10500, 1400, 24, 30, 68.0, 68.0,
            "Artaphernes", "Aggressive", 7,
            "Mardonios", "Grand Vizier", "Ambitious Oligarch", 6,
            68.0, 24.0, 82.0, 82.0, 56.0, 78.0, 30.0, 92.0, 93.0, 90.0, 3.0,
            1, 1, 1, 0, "civic", "heavy", "favor_estates", "expand", "modest",
        },
        {
            "qart_melqart", "The Suffetate of Qart-Melqart", "Qart-Melqart", "Qart-Hadasht",
            "Southern Barrier Isles & Fertile Cape across the Gulf of Saron",
            "A mercantile commonwealth of master mariners, silver-factors, and coastal planters. Foreign wares and hired soldiers throng its double harbors, while great slave-worked plantations ship oil and wheat abroad at a steady cost to the thin soils of the cape.",
            "Silver Shekels", true, 8, 6, 6, 9,
            440.0, 560.0, 580.0, 0.58, 0.72, 410.0, 0.96, 120.0, 4,
            "carthaginian", 7000, 900, 0, 60, 73.0, 72.0,
            "Hamilcar Barqa", "Tactician", 8,
            "Hanno the Elder", "Senior Suffete", "Cautious Steward", 8,
            72.0, 28.0, 70.0, 74.0, 58.0, 88.0, 26.0, 72.0, 77.0, 70.0, 7.0,
            1, 1, 1, 0, "civic", "moderate", "favor_estates", "maintain", "modest",
        },
        {
            "veldria", "The River Confederacy of Veldria", "Veldria", "Branford",
            "Northern Timberlands, Twin Rivers & Copper Hills",
            "A loose confederacy of freeholding clans, timber-rafters, and hill-miners in the north. Stamped coin is scarce beyond its market fords and great stone monuments are few, leaving Veldria rich in unbroken soil, tall timber, and room to grow unburdened by costly public works.",
            "Copper Talons", false, 6, 8, 4, 7,
            940.0, 200.0, 100.0, 0.12, 0.22, 130.0, 0.94, 130.0, 4,
            "frontier", 4200, 450, 14, 12, 62.0, 48.0,
            "Brenn of the Ashwood", "Cautious", 7,
            "Alden", "High Elder", "Populist Reformer", 7,
            82.0, 6.0, 42.0, 98.0, 112.0, 102.0, 82.0, 32.0, 50.0, 29.0, 21.0,
            0, 0, 0, 0, "agronomy", "low", "favor_smallholders", "expand", "modest",
        },
        {
            "solyma", "The Sun-Temples of Solyma", "Solyma", "Heliopolis-Solyma",
            "Ancient Southern River Oasis & Terraced Foothills",
            "The oldest seat of letters in Kalyria, governed from ancient temple-precincts by astronomers, physicians, canal-wardens, and scribes. Honored everywhere for learning and peace, it nonetheless tills fields grown salt from ages of irrigation and felled hillsides that leave scant margin for misfortune.",
            "Electrum Minas", false, 9, 8, 3, 8,
            660.0, 480.0, 260.0, 0.32, 0.50, 280.0, 0.96, 135.0, 4,
            "macedonian", 5000, 400, 28, 18, 74.0, 70.0,
            "Philon the Guardian", "Cautious", 6,
            "Amasis", "High Scribe", "Scholarly Patron", 8,
            78.0, 14.0, 78.0, 64.0, 44.0, 56.0, 18.0, 80.0, 79.0, 78.0, 1.0,
            1, 1, 1, 2, "philosophy", "moderate", "balanced", "maintain", "generous",
        },
    };
    for (int i = 0; i < NATION_COUNT; i++) {
        const NationInit STATIC_FAR &s = init[i];
        Nation *n = nations->add(s.id);
        n->ID = s.id;
        n->Name = s.name;
        n->ShortName = s.shortName;
        n->Capital = s.capital;
        n->RegionDesc = s.regionDesc;
        n->SocietyDesc = s.societyDesc;
        n->CurrencyName = s.currency;
        n->IsCoastal = true;
        n->IsIsland = s.isIsland;
        n->Attractiveness = s.attr;
        n->Friendliness = s.friendly;
        n->Warlikeness = s.warlike;
        n->Industriousness = s.ind;
        n->Smallholders = fromFixedRaw(s.smallholders);
        n->UrbanFree = fromFixedRaw(s.urbanFree);
        n->Slaves = fromFixedRaw(s.slaves);
        n->EstateShare = fromFixedRaw(s.estateShare);
        n->Monetization = fromFixedRaw(s.mon);
        n->Treasury = fromFixedRaw(s.treasury);
        n->CoinPurity = fromFixedRaw(s.coinPurity);
        n->GrainStores = fromFixedRaw(s.grainStores);
        n->Provinces = s.provinces;
        n->DoctrineID = s.docID;
        n->StandingTroops = s.troops;
        n->FastCavalry = s.cav;
        n->Chariots = s.chariots;
        n->Fleet = s.fleet;
        n->ArmyTraining = fromFixedRaw(s.train);
        n->Fortifications = fromFixedRaw(s.forts);
        n->General.Name = s.genName;
        n->General.Competence = s.genComp;
        n->General.Trait = s.genTrait;
        n->General.Loyalty = 75.0;
        n->Deputy.Name = s.depName;
        n->Deputy.Title = s.depTitle;
        n->Deputy.Competence = s.depComp;
        n->Deputy.Personality = s.depPers;
        n->Deputy.Loyalty = 75.0;
        n->Stability = fromFixedRaw(s.stab);
        n->SlaveUnrest = fromFixedRaw(s.slaveUnrest);
        n->Prestige = fromFixedRaw(s.prestige);
        n->Greer.SoilFertility = fromFixedRaw(s.soil);
        n->Greer.Forests = fromFixedRaw(s.forests);
        n->Greer.MineReserves = fromFixedRaw(s.mines);
        n->Greer.VirginLand = fromFixedRaw(s.virgin);
        n->Greer.Capital = fromFixedRaw(s.cap);
        n->Greer.LastProduction = fromFixedRaw(s.lastProd);
        n->Greer.LastMaintenance = fromFixedRaw(s.lastMaint);
        n->Greer.LastSurplus = fromFixedRaw(s.lastSurp);
        n->Greer.CrisisType = "none";
        n->Tech.Agronomy = s.tAgro;
        n->Tech.Mechanics = s.tMech;
        n->Tech.Civic = s.tCiv;
        n->Tech.Philosophy = s.tPhil;
        n->Tech.Focus = s.tFocus;
        n->Policy.TaxLevel = s.pTax;
        n->Policy.LandPolicy = s.pLand;
        n->Policy.CapitalStance = s.pCap;
        n->Policy.TechPatronage = s.pPatr;
        n->Policy.SlaveryPolicy = "status_quo";
        n->Policy.CoinPolicy = "sound_coin";
        n->RulerLocation = "capital";
        n->Alive = true;
        n->LastWeather = "Normal";
    }
}

// The setPair closure of CreateInitialRelations.
LOCAL void CreateInitialRelations_setPair(NationMatrix<Int> *rel, Str a, Str b, Int val) {
    rel->set(a, b, val);
    rel->set(b, a, val);
}

// CreateInitialRelations builds the initial diplomatic matrix (-100..+100).
// PORT-NOTE: Go returns a new map; here the matrix the caller gives is made and filled.
void CreateInitialRelations(NationMatrix<Int> *rel) {
    rel->make();
    for (int i = 0; i < NATION_COUNT; i++) {
        Str a = NationOrder[i];
        rel->row(a).make();
        for (int j = 0; j < NATION_COUNT; j++) {
            Str b = NationOrder[j];
            if (!seq(a, b)) {
                rel->set(a, b, 0);
            }
        }
    }

    // Maritime commercial rivals
    CreateInitialRelations_setPair(rel, "thalassos", "qart_melqart", -25);
    // Ideological rivals (like Athens & Sparta)
    CreateInitialRelations_setPair(rel, "thalassos", "kratos", -35);
    // Friendly northern trade
    CreateInitialRelations_setPair(rel, "thalassos", "veldria", 28);
    CreateInitialRelations_setPair(rel, "thalassos", "orestia", 15);
    CreateInitialRelations_setPair(rel, "thalassos", "solyma", 22);
    CreateInitialRelations_setPair(rel, "thalassos", "ardasha", -10);

    // Central power tensions
    CreateInitialRelations_setPair(rel, "orestia", "veldria", 20);
    CreateInitialRelations_setPair(rel, "orestia", "kratos", -18);
    CreateInitialRelations_setPair(rel, "orestia", "ardasha", -22);
    CreateInitialRelations_setPair(rel, "orestia", "qart_melqart", -12);
    CreateInitialRelations_setPair(rel, "orestia", "solyma", 18);

    // Spartan isolation / border friction
    CreateInitialRelations_setPair(rel, "kratos", "solyma", -15);
    CreateInitialRelations_setPair(rel, "kratos", "qart_melqart", 5);
    CreateInitialRelations_setPair(rel, "kratos", "ardasha", -10);
    CreateInitialRelations_setPair(rel, "kratos", "veldria", -8);

    // Imperial East
    CreateInitialRelations_setPair(rel, "ardasha", "solyma", -15);
    CreateInitialRelations_setPair(rel, "ardasha", "veldria", -12);
    CreateInitialRelations_setPair(rel, "ardasha", "qart_melqart", 14);

    // Southern commerce & learning
    CreateInitialRelations_setPair(rel, "qart_melqart", "solyma", 24);
    CreateInitialRelations_setPair(rel, "qart_melqart", "veldria", 5);
    CreateInitialRelations_setPair(rel, "veldria", "solyma", 20);
}

// CreateNewWorld creates a fresh WorldState for a new chronicle.
// PORT-NOTE: the world is allocated first so that the realms can be built in its own Nations
// table (Go builds the map of realms and then puts it in the world literal). On the
// unknown-nation error the world is deleted and 0 returned with *err set; otherwise *err is "".
WorldState *CreateNewWorld(Str playerID, Str chosenDoctrineID, i64 seed, Int maxYears, Str *err) {
    if (maxYears <= 0) {
        maxYears = 50;
    }
    tmpGiveBack(); // PORT-NOTE: make room (see core.h)
    WorldState *world = new WorldState;
    if (world == 0) fatal("out of memory");
    CreateInitialNations(&world->Nations);
    Nation *player = world->Nations.get(playerID);
    if (player == 0) {
        *err = sfmt("unknown nation id: %s", playerID);
        delete world;
        return 0;
    }

    if (!sempty(chosenDoctrineID)) {
        if (HasDoctrine(chosenDoctrineID)) {
            const MilitaryDoctrine &doc = Doctrines(chosenDoctrineID);
            player->DoctrineID = keep(chosenDoctrineID);
            player->ArmyTraining = RoundTo((player->ArmyTraining + doc.TrainingBase) / 2.0, 1);
            if (doc.Naval >= 1.3 && player->IsCoastal && player->Fleet < 35) {
                player->Fleet = 35;
            } else if (seq(doc.ID, "spartan")) {
                player->StandingTroops = imax(player->StandingTroops, 7000);
            }
        }
    }

    world->Year = 1;
    world->MaxYears = maxYears;
    world->RulesVersion = currentRules;
    world->PlayerID = nationKey(playerID);
    world->ClimatePhase = "Temperate";
    world->ClimateYearsLeft = 4;
    // Nations: built in place above.
    CreateInitialRelations(&world->Relations);
    world->Wars.clear();
    world->TradePacts.clear();
    world->TradePacts.push(MakePair("thalassos", "veldria"));
    world->TradePacts.push(MakePair("qart_melqart", "solyma"));
    world->TradePacts.push(MakePair("orestia", "thalassos"));
    world->Alliances.clear();
    world->Tributes.make();
    world->Truces.make();
    world->UnderminedAlliances.make();
    world->MilitaryPrisoners.make();
    world->CivilianCaptives.make();
    world->TurnActionsUsed.clear();
    world->Campaigns.clear();
    world->Chronicle.push(sfmt("Year 1: You ascend to the rule of %s at %s, marshaling its forces in the %s tradition.",
                               player->Name, player->Capital, Doctrines(player->DoctrineID).Name));
    world->RNGSeed = seed;
    world->NextCampaignNum = 1;

    // Initialize service terms, captive policies, troop cohorts, and sync Greer P / M_p / Surplus
    world->Normalize();
    StrList ids = world->OrderedNationIDs();
    for (int i = 0; i < ids.len(); i++) {
        Nation *n = world->Nations.get(ids[i]);
        real prod, maint;
        CalculateProductionAndMaintenance(n, world, 1.0, 0.0, &prod, &maint);
        n->Greer.LastProduction = prod;
        n->Greer.LastMaintenance = maint;
        n->Greer.LastSurplus = RoundTo(prod - maint, 2);
    }
    *err = "";
    return world;
}

// ----- from internal/game/rng.go -----

// FormatTitle replaces underscores with spaces for display (e.g. "conquer_border" -> "conquer border").
Str FormatObjective(Str obj) {
    return sreplaceAll(obj, "_", " ");
}
