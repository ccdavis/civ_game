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
LOCAL const MilitaryDoctrine *doctrineTable() {
    // PORT-NOTE: a RawArr, not an array (see RawArr in core.h).
    static RawArr<MilitaryDoctrine, DOCTRINE_COUNT> table;
    static bool filled = false;
    if (filled) {
        return table.ptr();
    }
    filled = true;
    for (int z = 0; z < DOCTRINE_COUNT; z++) table[z] = MilitaryDoctrine();
    MilitaryDoctrine *d;

    d = &table[0]; // "athenian"
    d->ID = "athenian";
    d->Name = "Civic Hoplite & Trireme Fleet (Athenian)";
    d->HistoricalInspiration = "Classical Athens";
    d->Organization = "Citizen Hoplite Levy & Paid Oarsmen";
    d->Description = "A citizen levy of bronze-clad spearmen backed by swift trireme squadrons and walled harbors. "
                     "Master of the sea lanes and sudden descents upon a hostile coast, "
                     "it fields few horsemen and depends ashore upon husbandmen who must return to their harvests.";
    d->HeavyInfantry = 1.05;
    d->LightInfantry = 0.95;
    d->Cavalry = 0.70;
    d->Naval = 1.45;
    d->Siege = 1.00;
    d->StandingRatio = 0.35;
    d->MercenaryReliance = 0.15;
    d->UpkeepCoinPerK = 8.5;
    d->UpkeepGrainPerK = 1.8;
    d->TrainingBase = 68.0;
    d->TerrainBonuses.set("coastal", 0.25);
    d->TerrainBonuses.set("hills", 0.05);
    d->TerrainBonuses.set("plain", -0.05);
    d->ReformYears = 5;
    d->ReformCostCoin = 260.0;
    d->Strengths = "Mastery at sea, swift coastal raids, stout harbor defenses, and modest peacetime land upkeep.";
    d->Weaknesses = "Thin cavalry on open plains; citizen levies chafe when campaigns drag past the harvest.";

    d = &table[1]; // "spartan"
    d->ID = "spartan";
    d->Name = "Warrior-Caste Phalanx (Spartan)";
    d->HistoricalInspiration = "Classical Sparta";
    d->Organization = "Sworn Brotherhood of Heavy Spearmen";
    d->Description = "A sworn brotherhood bred from boyhood to war and drilled into an unbroken wall of bronze shields. "
                     "Peerless in close battle and narrow defiles, it is ever straitened for citizen numbers, "
                     "ships, and horse, since its warriors live off the labor of bound helots at home.";
    d->HeavyInfantry = 1.48;
    d->LightInfantry = 0.75;
    d->Cavalry = 0.55;
    d->Naval = 0.55;
    d->Siege = 0.75;
    d->StandingRatio = 0.80;
    d->MercenaryReliance = 0.05;
    d->UpkeepCoinPerK = 6.0;
    d->UpkeepGrainPerK = 2.4;
    d->TrainingBase = 90.0;
    d->TerrainBonuses.set("pass", 0.30);
    d->TerrainBonuses.set("river", 0.15);
    d->TerrainBonuses.set("plain", 0.10);
    d->TerrainBonuses.set("siege", -0.15);
    d->ReformYears = 7;
    d->ReformCostCoin = 320.0;
    d->Strengths = "Unmatched discipline and nerve in the heavy line; formidable in defiles and pitched battle.";
    d->Weaknesses = "Scant citizen reserves, weak fleet and siegecraft, few horsemen, and grave peril at home when the army marches afar.";

    d = &table[2]; // "roman"
    d->ID = "roman";
    d->Name = "Manipular Citizen-Levy & Engineers (Roman)";
    d->HistoricalInspiration = "Mid-to-Late Roman Republic";
    d->Organization = "Citizen Cohorts & Camp Engineers";
    d->Description = "Supple lines of heavy infantry drawn from freeholding farmers, schooled as thoroughly with pick and spade "
                     "as with javelin and sword. Though lacking the dash of eastern horsemen, these cohorts fortify every camp, "
                     "press sieges methodically, and endure long wars that break flashier hosts.";
    d->HeavyInfantry = 1.28;
    d->LightInfantry = 1.05;
    d->Cavalry = 0.85;
    d->Naval = 0.85;
    d->Siege = 1.35;
    d->StandingRatio = 0.45;
    d->MercenaryReliance = 0.05;
    d->UpkeepCoinPerK = 7.5;
    d->UpkeepGrainPerK = 2.1;
    d->TrainingBase = 78.0;
    d->TerrainBonuses.set("hills", 0.20);
    d->TerrainBonuses.set("siege", 0.25);
    d->TerrainBonuses.set("river", 0.10);
    d->TerrainBonuses.set("plain", 0.08);
    d->ReformYears = 6;
    d->ReformCostCoin = 280.0;
    d->Strengths = "Steady on every ground, masterful in siegeworks and entrenched camps, and sustained by deep citizen reserves.";
    d->Weaknesses = "Modest cavalry; its recruiting base withers if great latifundia estates swallow the freeholding peasantry.";

    d = &table[3]; // "carthaginian"
    d->ID = "carthaginian";
    d->Name = "Mercenary & Naval Combine (Carthaginian)";
    d->HistoricalInspiration = "Carthage";
    d->Organization = "Sacred Citizen Band, Hired Auxiliaries & War Fleet";
    d->Description = "A rich seafaring armament uniting a great fleet of war-galleys with hired companies from every shore: "
                     "steppe horsemen, island slingers, veteran spearmen, and war beasts. "
                     "So long as silver flows from the counting-houses it strikes hard, but an empty chest turns its own camps mutinous.";
    d->HeavyInfantry = 1.00;
    d->LightInfantry = 1.20;
    d->Cavalry = 1.25;
    d->Naval = 1.40;
    d->Siege = 1.10;
    d->StandingRatio = 0.55;
    d->MercenaryReliance = 0.70;
    d->UpkeepCoinPerK = 12.5;
    d->UpkeepGrainPerK = 1.9;
    d->TrainingBase = 72.0;
    d->TerrainBonuses.set("coastal", 0.22);
    d->TerrainBonuses.set("plain", 0.15);
    d->TerrainBonuses.set("hills", 0.05);
    d->ReformYears = 5;
    d->ReformCostCoin = 300.0;
    d->Strengths = "Supple combined arms and formidable sea power that spare citizen husbandmen from the ranks.";
    d->Weaknesses = "Costly in coin; hired companies waver or mutiny when pay falls into arrears or the coinage is debased.";

    d = &table[4]; // "persian"
    d->ID = "persian";
    d->Name = "Imperial Cavalry & Provincial Levies (Persian)";
    d->HistoricalInspiration = "Achaemenid Persia";
    d->Organization = "Standing Royal Guard, Noble Cavalry & Satrapal Levies";
    d->Description = "A vast imperial host built around an armored royal guard, clouds of horse-archers, "
                     "noble lancers, and the levies of many provinces. On wide plains it sweeps lesser armies from the field, "
                     "though its baggage trains are heavy to feed and its multitudes crowd awkwardly in narrow mountain passes.";
    d->HeavyInfantry = 0.92;
    d->LightInfantry = 1.22;
    d->Cavalry = 1.45;
    d->Naval = 0.95;
    d->Siege = 1.12;
    d->StandingRatio = 0.50;
    d->MercenaryReliance = 0.25;
    d->UpkeepCoinPerK = 9.5;
    d->UpkeepGrainPerK = 2.3;
    d->TrainingBase = 66.0;
    d->TerrainBonuses.set("plain", 0.28);
    d->TerrainBonuses.set("river", 0.05);
    d->TerrainBonuses.set("pass", -0.18);
    d->ReformYears = 6;
    d->ReformCostCoin = 310.0;
    d->Strengths = "Commanding cavalry and archery, deep provincial levies, and ample engineers for a siege.";
    d->Weaknesses = "Cramped and vulnerable in mountain passes; demands heavy stores of grain and coin to keep the field.";

    d = &table[5]; // "macedonian"
    d->ID = "macedonian";
    d->Name = "Pike Phalanx & Companion Cavalry (Macedonian)";
    d->HistoricalInspiration = "Philip II & Alexander";
    d->Organization = "Standing Pike Phalanx & Noble Companion Horse";
    d->Description = "A standing royal army drilled to fight as hammer and anvil: dense syntagmata of long pikes pin the enemy line "
                     "while heavy companion cavalry drive home the decisive blow. Costly to maintain and slow to school, "
                     "it is unmatched in a set-piece battle on open ground.";
    d->HeavyInfantry = 1.32;
    d->LightInfantry = 1.00;
    d->Cavalry = 1.35;
    d->Naval = 0.75;
    d->Siege = 1.22;
    d->StandingRatio = 0.75;
    d->MercenaryReliance = 0.20;
    d->UpkeepCoinPerK = 11.0;
    d->UpkeepGrainPerK = 2.2;
    d->TrainingBase = 84.0;
    d->TerrainBonuses.set("plain", 0.22);
    d->TerrainBonuses.set("river", 0.12);
    d->TerrainBonuses.set("hills", -0.05);
    d->ReformYears = 7;
    d->ReformCostCoin = 350.0;
    d->Strengths = "Deadly concert of pike and heavy horse, seasoned regular ranks, and formidable siege engines.";
    d->Weaknesses = "Heavy standing outlay in silver, long years required to train, and only a modest war fleet.";

    d = &table[6]; // "frontier"
    d->ID = "frontier";
    d->Name = "Frontier Militia & Forest Skirmishers";
    d->HistoricalInspiration = "Thracian / Samnite / Highland Confederacies";
    d->Organization = "Clan Warbands, Woodsmen & Highland Skirmishers";
    d->Description = "Hardy clan warbands, bowmen, and javelineers who know every timbered ridge, hollow road, and river ford. "
                     "Light upon the treasury and ruinous to invaders in broken country, "
                     "they lack the weight of armor to stand before a heavy phalanx on level ground.";
    d->HeavyInfantry = 0.80;
    d->LightInfantry = 1.35;
    d->Cavalry = 0.95;
    d->Naval = 0.65;
    d->Siege = 0.70;
    d->StandingRatio = 0.20;
    d->MercenaryReliance = 0.05;
    d->UpkeepCoinPerK = 4.5;
    d->UpkeepGrainPerK = 1.5;
    d->TrainingBase = 62.0;
    d->TerrainBonuses.set("hills", 0.28);
    d->TerrainBonuses.set("pass", 0.22);
    d->TerrainBonuses.set("river", 0.15);
    d->TerrainBonuses.set("plain", -0.15);
    d->ReformYears = 4;
    d->ReformCostCoin = 190.0;
    d->Strengths = "Lightest upkeep of all traditions, deadly in hills, woods, and passes, and sparing of the harvest.";
    d->Weaknesses = "Ill-suited to pitched battle on open plains or the slow reduction of walled cities.";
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
// PORT-NOTE: the Go map of maps is a table indexed by each realm's place in NationOrder, filled
// on first use. Geography(src, dst) is the entry Geography[src][dst], or 0 when there is none;
// HasGeography(src) says whether Geography[src] exists.
struct geographyTable {
    // PORT-NOTE: a RawArr, not an array (see RawArr in core.h); entry [i][j] is at i * NATION_COUNT + j.
    RawArr<RouteInfo, NATION_COUNT * NATION_COUNT> routes;
    bool present[NATION_COUNT][NATION_COUNT];
    bool hasSrc[NATION_COUNT];

    geographyTable() {
        for (int i = 0; i < NATION_COUNT; i++) {
            hasSrc[i] = false;
            for (int j = 0; j < NATION_COUNT; j++) {
                present[i][j] = false;
                routes[i * NATION_COUNT + j] = RouteInfo();
            }
        }
    }
};

LOCAL void geographySet(geographyTable *g, Str src, Str dst, Int distance, Str terrain, Str route, bool needsSea) {
    int i = nationIndex(src);
    int j = nationIndex(dst);
    RouteInfo *r = &g->routes[i * NATION_COUNT + j];
    r->Distance = distance;
    r->Terrain = terrain;
    r->Route = route;
    r->NeedsSea = needsSea;
    g->present[i][j] = true;
    g->hasSrc[i] = true;
}

LOCAL const geographyTable *geographyData() {
    static geographyTable table;
    static bool filled = false;
    if (filled) {
        return &table;
    }
    filled = true;
    geographyTable *g = &table;

    geographySet(g, "thalassos", "veldria", 1, "coastal", "sea", true);
    geographySet(g, "thalassos", "orestia", 1, "coastal", "sea", true);
    geographySet(g, "thalassos", "kratos", 1, "coastal", "sea", true);
    geographySet(g, "thalassos", "qart_melqart", 1, "coastal", "sea", true);
    geographySet(g, "thalassos", "solyma", 1, "coastal", "sea", true);
    geographySet(g, "veldria", "thalassos", 1, "coastal", "sea", true);
    geographySet(g, "veldria", "orestia", 1, "river", "land", false);
    geographySet(g, "veldria", "ardasha", 1, "hills", "land", false);
    geographySet(g, "orestia", "thalassos", 1, "coastal", "sea", true);
    geographySet(g, "orestia", "veldria", 1, "river", "land", false);
    geographySet(g, "orestia", "ardasha", 1, "plain", "land", false);
    geographySet(g, "orestia", "kratos", 1, "pass", "land", false);
    geographySet(g, "orestia", "solyma", 1, "river", "land", false);
    geographySet(g, "kratos", "orestia", 1, "pass", "land", false);
    geographySet(g, "kratos", "thalassos", 1, "coastal", "sea", true);
    geographySet(g, "kratos", "qart_melqart", 1, "coastal", "sea", true);
    geographySet(g, "kratos", "solyma", 1, "pass", "land", false);
    geographySet(g, "ardasha", "veldria", 1, "hills", "land", false);
    geographySet(g, "ardasha", "orestia", 1, "plain", "land", false);
    geographySet(g, "ardasha", "solyma", 1, "plain", "land", false);
    geographySet(g, "ardasha", "qart_melqart", 1, "coastal", "sea", true);
    geographySet(g, "qart_melqart", "thalassos", 1, "coastal", "sea", true);
    geographySet(g, "qart_melqart", "kratos", 1, "coastal", "sea", true);
    geographySet(g, "qart_melqart", "solyma", 1, "coastal", "sea", true);
    geographySet(g, "qart_melqart", "ardasha", 1, "coastal", "sea", true);
    geographySet(g, "solyma", "orestia", 1, "river", "land", false);
    geographySet(g, "solyma", "kratos", 1, "pass", "land", false);
    geographySet(g, "solyma", "ardasha", 1, "plain", "land", false);
    geographySet(g, "solyma", "qart_melqart", 1, "coastal", "sea", true);
    geographySet(g, "solyma", "thalassos", 1, "coastal", "sea", true);
    return &table;
}

const RouteInfo *Geography(Str src, Str dst) {
    const geographyTable *g = geographyData();
    int i = nationIndex(src);
    int j = nationIndex(dst);
    if (i < 0 || j < 0 || !g->present[i][j]) {
        return 0;
    }
    return &g->routes[i * NATION_COUNT + j];
}

bool HasGeography(Str src) {
    const geographyTable *g = geographyData();
    int i = nationIndex(src);
    return i >= 0 && g->hasSrc[i];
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

// FindTransitRoutes returns shortest transit routes between non-adjacent nations (empty if direct neighbors).
List<RouteInfo> FindTransitRoutes(Str src, Str dst, bool allowSea) {
    if (seq(src, dst) || IsDirectNeighbor(src, dst)) {
        return List<RouteInfo>();
    }
    if (!HasGeography(src)) {
        return List<RouteInfo>();
    }
    if (!HasGeography(dst)) {
        return List<RouteInfo>();
    }

    List<StrList> queue;
    queue.push(strList(src, (Str)0));
    List<StrList> found;
    int bestLen = -1;

    while (queue.len() > 0) {
        StrList path = queue[0];
        queue = queue.slice(1, queue.len());
        if (bestLen >= 0 && path.len() > bestLen) {
            break;
        }
        Str cur = path[path.len() - 1];
        if (seq(cur, dst)) {
            bestLen = path.len();
            found.push(path);
            continue;
        }
        StrList neighbors = OrderedNeighbors(cur);
        for (int i = 0; i < neighbors.len(); i++) {
            Str nb = neighbors[i];
            if (slContains(path, nb)) {
                continue;
            }
            RouteInfo info = geographyValue(cur, nb);
            if (!allowSea && seq(info.Route, "sea")) {
                continue;
            }
            StrList nextPath;
            nextPath.resize(path.len() + 1);
            for (int j = 0; j < path.len(); j++) {
                nextPath[j] = path[j];
            }
            nextPath[path.len()] = nb;
            queue.push(nextPath);
        }
    }

    List<RouteInfo> routes;
    for (int f = 0; f < found.len(); f++) {
        StrList path = found[f];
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

void initialNations(NationTable *nations) {
    Nation *n;

    n = nations->add("thalassos");
    n->ID = "thalassos";
    n->Name = "The League of Thalassos";
    n->ShortName = "Thalassos";
    n->Capital = "Kyme-on-the-Sound";
    n->RegionDesc = "Western Archipelago & Rocky Headlands on the Gulf of Saron";
    n->SocietyDesc = "A seafaring merchant league of shipwrights, potters, and silver-changers. Though rich in coin and civic pride, its stony headlands cannot feed its crowded ports; Thalassos lives by its oars, its trade pacts, and grain brought over the water.";
    n->CurrencyName = "Silver Staters";
    n->IsCoastal = true;
    n->IsIsland = true;

    n->Attractiveness = 9;
    n->Friendliness = 6;
    n->Warlikeness = 5;
    n->Industriousness = 9;

    n->Smallholders = 520.0;
    n->UrbanFree = 620.0;
    n->Slaves = 340.0;
    n->EstateShare = 0.25;

    n->Monetization = 0.68;
    n->Treasury = 340.0;
    n->CoinPurity = 0.98;
    n->GrainStores = 95.0;
    n->Provinces = 4;

    n->DoctrineID = "athenian";
    n->StandingTroops = 4500;
    n->FastCavalry = 200;
    n->Chariots = 0;
    n->Fleet = 65;
    n->ArmyTraining = 70.0;
    n->Fortifications = 65.0;
    n->General.Name = "Nikandros of Kyme";
    n->General.Competence = 7;
    n->General.Trait = "Tactician";
    n->General.Loyalty = 75.0;
    n->Deputy.Name = "Kallias";
    n->Deputy.Title = "First Archon";
    n->Deputy.Competence = 7;
    n->Deputy.Personality = "Scholarly Patron";
    n->Deputy.Loyalty = 75.0;

    n->Stability = 74.0;
    n->SlaveUnrest = 18.0;
    n->Prestige = 66.0;

    n->Greer.SoilFertility = 66.0;
    n->Greer.Forests = 62.0;
    n->Greer.MineReserves = 68.0;
    n->Greer.VirginLand = 24.0;
    n->Greer.Capital = 66.0;
    n->Greer.LastProduction = 69.0;
    n->Greer.LastMaintenance = 63.0;
    n->Greer.LastSurplus = 6.0;
    n->Greer.CrisisType = "none";
    n->Tech.Agronomy = 0;
    n->Tech.Mechanics = 1;
    n->Tech.Civic = 1;
    n->Tech.Philosophy = 1;
    n->Tech.Focus = "mechanics";
    n->Policy.TaxLevel = "moderate";
    n->Policy.LandPolicy = "balanced";
    n->Policy.CapitalStance = "maintain";
    n->Policy.TechPatronage = "modest";
    n->Policy.SlaveryPolicy = "status_quo";
    n->Policy.CoinPolicy = "sound_coin";
    n->RulerLocation = "capital";
    n->Alive = true;
    n->LastWeather = "Normal";

    n = nations->add("orestia");
    n->ID = "orestia";
    n->Name = "The Republic of Orestia";
    n->ShortName = "Orestia";
    n->Capital = "Orestium";
    n->RegionDesc = "Fertile Central Valley of the Great River Halyx";
    n->SocietyDesc = "A vigorous civic republic raised upon freeholding country towns along the Halyx. Its legions draw their strength from those small farms, even as senatorial grandees buy up debt-burdened plots to work broad estates with captives of war.";
    n->CurrencyName = "Silver Drachms";
    n->IsCoastal = true;
    n->IsIsland = false;

    n->Attractiveness = 8;
    n->Friendliness = 6;
    n->Warlikeness = 7;
    n->Industriousness = 8;

    n->Smallholders = 980.0;
    n->UrbanFree = 400.0;
    n->Slaves = 380.0;
    n->EstateShare = 0.35;

    n->Monetization = 0.45;
    n->Treasury = 240.0;
    n->CoinPurity = 0.95;
    n->GrainStores = 145.0;
    n->Provinces = 5;

    n->DoctrineID = "roman";
    n->StandingTroops = 6500;
    n->FastCavalry = 500;
    n->Chariots = 0;
    n->Fleet = 22;
    n->ArmyTraining = 76.0;
    n->Fortifications = 62.0;
    n->General.Name = "Marcus Valerios";
    n->General.Competence = 8;
    n->General.Trait = "Siegecraft";
    n->General.Loyalty = 75.0;
    n->Deputy.Name = "Gaius Tellenus";
    n->Deputy.Title = "Proconsul";
    n->Deputy.Competence = 7;
    n->Deputy.Personality = "Cautious Steward";
    n->Deputy.Loyalty = 75.0;

    n->Stability = 76.0;
    n->SlaveUnrest = 20.0;
    n->Prestige = 60.0;

    n->Greer.SoilFertility = 92.0;
    n->Greer.Forests = 78.0;
    n->Greer.MineReserves = 72.0;
    n->Greer.VirginLand = 48.0;
    n->Greer.Capital = 56.0;
    n->Greer.LastProduction = 66.0;
    n->Greer.LastMaintenance = 53.0;
    n->Greer.LastSurplus = 13.0;
    n->Greer.CrisisType = "none";
    n->Tech.Agronomy = 1;
    n->Tech.Mechanics = 0;
    n->Tech.Civic = 1;
    n->Tech.Philosophy = 0;
    n->Tech.Focus = "agronomy";
    n->Policy.TaxLevel = "moderate";
    n->Policy.LandPolicy = "balanced";
    n->Policy.CapitalStance = "expand";
    n->Policy.TechPatronage = "modest";
    n->Policy.SlaveryPolicy = "status_quo";
    n->Policy.CoinPolicy = "sound_coin";
    n->RulerLocation = "capital";
    n->Alive = true;
    n->LastWeather = "Normal";

    n = nations->add("kratos");
    n->ID = "kratos";
    n->Name = "The Iron Ephorate of Kratos";
    n->ShortName = "Kratos";
    n->Capital = "Lakedor";
    n->RegionDesc = "Fortified Highland Basin & Southern Mountain Passes";
    n->SocietyDesc = "A stern warrior oligarchy set over a subjected multitude of bound helots. Silver and foreign trade are spurned by law for iron spits and the discipline of the barracks; feared on every field of battle, Kratos rules in unceasing dread of a rising among its bondmen.";
    n->CurrencyName = "Iron Obeloi";
    n->IsCoastal = true;
    n->IsIsland = false;

    n->Attractiveness = 3;
    n->Friendliness = 2;
    n->Warlikeness = 9;
    n->Industriousness = 5;

    n->Smallholders = 320.0;
    n->UrbanFree = 140.0;
    n->Slaves = 780.0;
    n->EstateShare = 0.62;

    n->Monetization = 0.16;
    n->Treasury = 120.0;
    n->CoinPurity = 0.90;
    n->GrainStores = 135.0;
    n->Provinces = 4;

    n->DoctrineID = "spartan";
    n->StandingTroops = 8200;
    n->FastCavalry = 150;
    n->Chariots = 0;
    n->Fleet = 10;
    n->ArmyTraining = 92.0;
    n->Fortifications = 58.0;
    n->General.Name = "Leonydas the Stern";
    n->General.Competence = 9;
    n->General.Trait = "Inspirational";
    n->General.Loyalty = 75.0;
    n->Deputy.Name = "Ephor Theron";
    n->Deputy.Title = "Chief Ephor";
    n->Deputy.Competence = 6;
    n->Deputy.Personality = "Warhawk";
    n->Deputy.Loyalty = 75.0;

    n->Stability = 70.0;
    n->SlaveUnrest = 38.0;
    n->Prestige = 68.0;

    n->Greer.SoilFertility = 78.0;
    n->Greer.Forests = 74.0;
    n->Greer.MineReserves = 76.0;
    n->Greer.VirginLand = 40.0;
    n->Greer.Capital = 40.0;
    n->Greer.LastProduction = 48.0;
    n->Greer.LastMaintenance = 39.0;
    n->Greer.LastSurplus = 9.0;
    n->Greer.CrisisType = "none";
    n->Tech.Agronomy = 0;
    n->Tech.Mechanics = 0;
    n->Tech.Civic = 0;
    n->Tech.Philosophy = 0;
    n->Tech.Focus = "none";
    n->Policy.TaxLevel = "moderate";
    n->Policy.LandPolicy = "favor_estates";
    n->Policy.CapitalStance = "maintain";
    n->Policy.TechPatronage = "none";
    n->Policy.SlaveryPolicy = "status_quo";
    n->Policy.CoinPolicy = "sound_coin";
    n->RulerLocation = "capital";
    n->Alive = true;
    n->LastWeather = "Normal";

    n = nations->add("ardasha");
    n->ID = "ardasha";
    n->Name = "The Golden Satrapy of Ardasha";
    n->ShortName = "Ardasha";
    n->Capital = "Susa-Kalyr";
    n->RegionDesc = "Broad Eastern Plains, Royal Roads & Steppe Marches";
    n->SocietyDesc = "A splendid eastern monarchy of royal post-roads, watered gardens, horse-breeding plains, and full tribute-chests. Its might and magnificence awe its neighbors, though the yearly upkeep of so many palaces, canals, and garrisons already strains even its wide domains.";
    n->CurrencyName = "Gold Dariks";
    n->IsCoastal = true;
    n->IsIsland = false;

    n->Attractiveness = 8;
    n->Friendliness = 5;
    n->Warlikeness = 7;
    n->Industriousness = 7;

    n->Smallholders = 1080.0;
    n->UrbanFree = 580.0;
    n->Slaves = 640.0;
    n->EstateShare = 0.48;

    n->Monetization = 0.52;
    n->Treasury = 430.0;
    n->CoinPurity = 0.97;
    n->GrainStores = 185.0;
    n->Provinces = 6;

    n->DoctrineID = "persian";
    n->StandingTroops = 10500;
    n->FastCavalry = 1400;
    n->Chariots = 24;
    n->Fleet = 30;
    n->ArmyTraining = 68.0;
    n->Fortifications = 68.0;
    n->General.Name = "Artaphernes";
    n->General.Competence = 7;
    n->General.Trait = "Aggressive";
    n->General.Loyalty = 75.0;
    n->Deputy.Name = "Mardonios";
    n->Deputy.Title = "Grand Vizier";
    n->Deputy.Competence = 6;
    n->Deputy.Personality = "Ambitious Oligarch";
    n->Deputy.Loyalty = 75.0;

    n->Stability = 68.0;
    n->SlaveUnrest = 24.0;
    n->Prestige = 82.0;

    n->Greer.SoilFertility = 82.0;
    n->Greer.Forests = 56.0;
    n->Greer.MineReserves = 78.0;
    n->Greer.VirginLand = 30.0;
    n->Greer.Capital = 92.0;
    n->Greer.LastProduction = 93.0;
    n->Greer.LastMaintenance = 90.0;
    n->Greer.LastSurplus = 3.0;
    n->Greer.CrisisType = "none";
    n->Tech.Agronomy = 1;
    n->Tech.Mechanics = 1;
    n->Tech.Civic = 1;
    n->Tech.Philosophy = 0;
    n->Tech.Focus = "civic";
    n->Policy.TaxLevel = "heavy";
    n->Policy.LandPolicy = "favor_estates";
    n->Policy.CapitalStance = "expand";
    n->Policy.TechPatronage = "modest";
    n->Policy.SlaveryPolicy = "status_quo";
    n->Policy.CoinPolicy = "sound_coin";
    n->RulerLocation = "capital";
    n->Alive = true;
    n->LastWeather = "Normal";

    n = nations->add("qart_melqart");
    n->ID = "qart_melqart";
    n->Name = "The Suffetate of Qart-Melqart";
    n->ShortName = "Qart-Melqart";
    n->Capital = "Qart-Hadasht";
    n->RegionDesc = "Southern Barrier Isles & Fertile Cape across the Gulf of Saron";
    n->SocietyDesc = "A mercantile commonwealth of master mariners, silver-factors, and coastal planters. Foreign wares and hired soldiers throng its double harbors, while great slave-worked plantations ship oil and wheat abroad at a steady cost to the thin soils of the cape.";
    n->CurrencyName = "Silver Shekels";
    n->IsCoastal = true;
    n->IsIsland = true;

    n->Attractiveness = 8;
    n->Friendliness = 6;
    n->Warlikeness = 6;
    n->Industriousness = 9;

    n->Smallholders = 440.0;
    n->UrbanFree = 560.0;
    n->Slaves = 580.0;
    n->EstateShare = 0.58;

    n->Monetization = 0.72;
    n->Treasury = 410.0;
    n->CoinPurity = 0.96;
    n->GrainStores = 120.0;
    n->Provinces = 4;

    n->DoctrineID = "carthaginian";
    n->StandingTroops = 7000;
    n->FastCavalry = 900;
    n->Chariots = 0;
    n->Fleet = 60;
    n->ArmyTraining = 73.0;
    n->Fortifications = 72.0;
    n->General.Name = "Hamilcar Barqa";
    n->General.Competence = 8;
    n->General.Trait = "Tactician";
    n->General.Loyalty = 75.0;
    n->Deputy.Name = "Hanno the Elder";
    n->Deputy.Title = "Senior Suffete";
    n->Deputy.Competence = 8;
    n->Deputy.Personality = "Cautious Steward";
    n->Deputy.Loyalty = 75.0;

    n->Stability = 72.0;
    n->SlaveUnrest = 28.0;
    n->Prestige = 70.0;

    n->Greer.SoilFertility = 74.0;
    n->Greer.Forests = 58.0;
    n->Greer.MineReserves = 88.0;
    n->Greer.VirginLand = 26.0;
    n->Greer.Capital = 72.0;
    n->Greer.LastProduction = 77.0;
    n->Greer.LastMaintenance = 70.0;
    n->Greer.LastSurplus = 7.0;
    n->Greer.CrisisType = "none";
    n->Tech.Agronomy = 1;
    n->Tech.Mechanics = 1;
    n->Tech.Civic = 1;
    n->Tech.Philosophy = 0;
    n->Tech.Focus = "civic";
    n->Policy.TaxLevel = "moderate";
    n->Policy.LandPolicy = "favor_estates";
    n->Policy.CapitalStance = "maintain";
    n->Policy.TechPatronage = "modest";
    n->Policy.SlaveryPolicy = "status_quo";
    n->Policy.CoinPolicy = "sound_coin";
    n->RulerLocation = "capital";
    n->Alive = true;
    n->LastWeather = "Normal";

    n = nations->add("veldria");
    n->ID = "veldria";
    n->Name = "The River Confederacy of Veldria";
    n->ShortName = "Veldria";
    n->Capital = "Branford";
    n->RegionDesc = "Northern Timberlands, Twin Rivers & Copper Hills";
    n->SocietyDesc = "A loose confederacy of freeholding clans, timber-rafters, and hill-miners in the north. Stamped coin is scarce beyond its market fords and great stone monuments are few, leaving Veldria rich in unbroken soil, tall timber, and room to grow unburdened by costly public works.";
    n->CurrencyName = "Copper Talons";
    n->IsCoastal = true;
    n->IsIsland = false;

    n->Attractiveness = 6;
    n->Friendliness = 8;
    n->Warlikeness = 4;
    n->Industriousness = 7;

    n->Smallholders = 940.0;
    n->UrbanFree = 200.0;
    n->Slaves = 100.0;
    n->EstateShare = 0.12;

    n->Monetization = 0.22;
    n->Treasury = 130.0;
    n->CoinPurity = 0.94;
    n->GrainStores = 130.0;
    n->Provinces = 4;

    n->DoctrineID = "frontier";
    n->StandingTroops = 4200;
    n->FastCavalry = 450;
    n->Chariots = 14;
    n->Fleet = 12;
    n->ArmyTraining = 62.0;
    n->Fortifications = 48.0;
    n->General.Name = "Brenn of the Ashwood";
    n->General.Competence = 7;
    n->General.Trait = "Cautious";
    n->General.Loyalty = 75.0;
    n->Deputy.Name = "Alden";
    n->Deputy.Title = "High Elder";
    n->Deputy.Competence = 7;
    n->Deputy.Personality = "Populist Reformer";
    n->Deputy.Loyalty = 75.0;

    n->Stability = 82.0;
    n->SlaveUnrest = 6.0;
    n->Prestige = 42.0;

    n->Greer.SoilFertility = 98.0;
    n->Greer.Forests = 112.0;
    n->Greer.MineReserves = 102.0;
    n->Greer.VirginLand = 82.0;
    n->Greer.Capital = 32.0;
    n->Greer.LastProduction = 50.0;
    n->Greer.LastMaintenance = 29.0;
    n->Greer.LastSurplus = 21.0;
    n->Greer.CrisisType = "none";
    n->Tech.Agronomy = 0;
    n->Tech.Mechanics = 0;
    n->Tech.Civic = 0;
    n->Tech.Philosophy = 0;
    n->Tech.Focus = "agronomy";
    n->Policy.TaxLevel = "low";
    n->Policy.LandPolicy = "favor_smallholders";
    n->Policy.CapitalStance = "expand";
    n->Policy.TechPatronage = "modest";
    n->Policy.SlaveryPolicy = "status_quo";
    n->Policy.CoinPolicy = "sound_coin";
    n->RulerLocation = "capital";
    n->Alive = true;
    n->LastWeather = "Normal";

    n = nations->add("solyma");
    n->ID = "solyma";
    n->Name = "The Sun-Temples of Solyma";
    n->ShortName = "Solyma";
    n->Capital = "Heliopolis-Solyma";
    n->RegionDesc = "Ancient Southern River Oasis & Terraced Foothills";
    n->SocietyDesc = "The oldest seat of letters in Kalyria, governed from ancient temple-precincts by astronomers, physicians, canal-wardens, and scribes. Honored everywhere for learning and peace, it nonetheless tills fields grown salt from ages of irrigation and felled hillsides that leave scant margin for misfortune.";
    n->CurrencyName = "Electrum Minas";
    n->IsCoastal = true;
    n->IsIsland = false;

    n->Attractiveness = 9;
    n->Friendliness = 8;
    n->Warlikeness = 3;
    n->Industriousness = 8;

    n->Smallholders = 660.0;
    n->UrbanFree = 480.0;
    n->Slaves = 260.0;
    n->EstateShare = 0.32;

    n->Monetization = 0.50;
    n->Treasury = 280.0;
    n->CoinPurity = 0.96;
    n->GrainStores = 135.0;
    n->Provinces = 4;

    n->DoctrineID = "macedonian";
    n->StandingTroops = 5000;
    n->FastCavalry = 400;
    n->Chariots = 28;
    n->Fleet = 18;
    n->ArmyTraining = 74.0;
    n->Fortifications = 70.0;
    n->General.Name = "Philon the Guardian";
    n->General.Competence = 6;
    n->General.Trait = "Cautious";
    n->General.Loyalty = 75.0;
    n->Deputy.Name = "Amasis";
    n->Deputy.Title = "High Scribe";
    n->Deputy.Competence = 8;
    n->Deputy.Personality = "Scholarly Patron";
    n->Deputy.Loyalty = 75.0;

    n->Stability = 78.0;
    n->SlaveUnrest = 14.0;
    n->Prestige = 78.0;

    n->Greer.SoilFertility = 64.0;
    n->Greer.Forests = 44.0;
    n->Greer.MineReserves = 56.0;
    n->Greer.VirginLand = 18.0;
    n->Greer.Capital = 80.0;
    n->Greer.LastProduction = 79.0;
    n->Greer.LastMaintenance = 78.0;
    n->Greer.LastSurplus = 1.0;
    n->Greer.CrisisType = "none";
    n->Tech.Agronomy = 1;
    n->Tech.Mechanics = 1;
    n->Tech.Civic = 1;
    n->Tech.Philosophy = 2;
    n->Tech.Focus = "philosophy";
    n->Policy.TaxLevel = "moderate";
    n->Policy.LandPolicy = "balanced";
    n->Policy.CapitalStance = "maintain";
    n->Policy.TechPatronage = "generous";
    n->Policy.SlaveryPolicy = "status_quo";
    n->Policy.CoinPolicy = "sound_coin";
    n->RulerLocation = "capital";
    n->Alive = true;
    n->LastWeather = "Normal";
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
