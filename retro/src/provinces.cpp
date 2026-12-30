// provinces.cpp - translation of internal/game/provinces.go.
#include "api.h"

// PORT-NOTE: the map-drawing parts of provinces.go are not ported: NationMapColor,
// NationMapColors, ProvinceFillOpacity, GetNationMapColor, MapPoint, ProvincePolygon, the
// Polygon field of ProvinceSpec, polygonPointsAttr and edgeKey.

// ProvinceSpec defines one of the 31 canonical map provinces of Kalyria. (The struct is in types.h.)

// ProvinceKindLabel returns a plain classical English description for a province's geographic specialty.
Str ProvinceKindLabel(Str kind) {
    if (seq(kind, "breadbasket")) {
        return "fertile valley";
    } else if (seq(kind, "timber")) {
        return "timberlands";
    } else if (seq(kind, "mining")) {
        return "mining hills";
    } else if (seq(kind, "steppe")) {
        return "horse steppe";
    } else if (seq(kind, "port")) {
        return "harbor coast";
    } else if (seq(kind, "fortress")) {
        return "mountain fortress";
    } else {
        return "province";
    }
}

// landmass names the body of land a province stands on. Thalassos and Qart-Melqart are islands; the
// provinces listed as their neighbors on other shores lie across water.
Str ProvinceSpec::landmass() const {
    if (seq(InitialOwner, "thalassos") || seq(InitialOwner, "qart_melqart")) {
        return InitialOwner;
    }
    return "mainland";
}

// homeTerrain is the ground an army meets when it fights inside each realm's original provinces.
// PORT-NOTE: the Go map is this function; it returns "" for an id that is not in the map.
Str homeTerrain(Str nationID) {
    if (seq(nationID, "thalassos")) return "hills";
    if (seq(nationID, "veldria")) return "hills";
    if (seq(nationID, "orestia")) return "plain";
    if (seq(nationID, "kratos")) return "pass";
    if (seq(nationID, "ardasha")) return "plain";
    if (seq(nationID, "qart_melqart")) return "plain";
    if (seq(nationID, "solyma")) return "river";
    return "";
}

// PORT-NOTE: provinceOwnerOf is w.ProvinceOwners[id] as Go reads it: "" when the province has
// no entry. (The map's own get() would return a null Str for a missing key.)
LOCAL Str provinceOwnerOf(const WorldState *w, Str id) {
    int i = w->ProvinceOwners.find(id);
    if (i < 0) {
        return "";
    }
    return w->ProvinceOwners.vals[i];
}

// PORT-NOTE: provinceOwnerAt is provinceOwnerOf for the province at place `slot` of
// KalyriaProvinces. NormalizeProvinces fills the map in table order, so the entry is normally
// at the same place and is found without a search; otherwise it is looked up as usual.
LOCAL Str provinceOwnerAt(const WorldState *w, int slot, Str id) {
    if (slot < w->ProvinceOwners.n && seq(w->ProvinceOwners.keys[slot], id)) {
        return w->ProvinceOwners.vals[slot];
    }
    return provinceOwnerOf(w, id);
}

// PORT-NOTE: provinceSpecOf is provinceByID[id] read as a value, as Go reads a map: a
// zero-valued ProvinceSpec when there is no province of that id.
LOCAL const ProvinceSpec &provinceSpecOf(Str id) {
    static const ProvinceSpec zero;
    const ProvinceSpec *p = provinceByID(id);
    if (p == 0) {
        return zero;
    }
    return *p;
}

// bordersByLand reports whether p touches, on the same landmass, a province nationID holds.
bool WorldState::bordersByLand(ProvinceSpec p, Str nationID) {
    for (int i = 0; i < p.Neighbors.len(); i++) {
        Str nb = p.Neighbors[i];
        if (seq(provinceOwnerOf(this, nb), nationID) && seq(provinceSpecOf(nb).landmass(), p.landmass())) {
            return true;
        }
    }
    return false;
}

// provinceNeighbors sets p's Neighbors (the []string literal in Go); end the list with (Str)0.
LOCAL void provinceNeighbors(ProvinceSpec *p, Str first, ...) {
    va_list ap;
    va_start(ap, first);
    for (Str s = first; s != 0; s = va_arg(ap, Str)) {
        p->Neighbors.push(s);
    }
    va_end(ap);
}

enum { KALYRIA_PROVINCE_COUNT = 31 };
const int KalyriaProvinces_COUNT = KALYRIA_PROVINCE_COUNT;

// KalyriaProvinces lists all 31 provinces (matching initial realm province counts:
// Thalassos 4, Veldria 4, Orestia 5, Kratos 4, Ardasha 6, Qart-Melqart 4, Solyma 4).
// Polygons partition the mainland and islands cleanly and are clipped to the coastline in SVG.
// PORT-NOTE: the Go slice literal is a table filled on first use; the polygons are left out.
const ProvinceSpec *KalyriaProvinces() {
    // PORT-NOTE: a RawArr, not an array (see RawArr in core.h).
    static RawArr<ProvinceSpec, KALYRIA_PROVINCE_COUNT> table;
    static bool filled = false;
    if (filled) {
        return table.ptr();
    }
    filled = true;
    for (int z = 0; z < KALYRIA_PROVINCE_COUNT; z++) table[z] = ProvinceSpec();
    ProvinceSpec *p;

    // --- THALASSOS (4) ---
    p = &table[0];
    p->ID = "thal_ostrakon"; p->Name = "Ostrakon Isle"; p->Kind = "mining"; p->InitialOwner = "thalassos";
    provinceNeighbors(p, "thal_sound", "thal_kyme", "vel_west", (Str)0);
    p = &table[1];
    p->ID = "thal_sound"; p->Name = "Sound of Kyme"; p->Kind = "port"; p->InitialOwner = "thalassos";
    provinceNeighbors(p, "thal_ostrakon", "thal_kyme", "vel_west", "ore_west", (Str)0);
    p = &table[2];
    p->ID = "thal_kyme"; p->Name = "Kyme-on-the-Sound"; p->Kind = "port"; p->InitialOwner = "thalassos"; p->IsCapital = true;
    provinceNeighbors(p, "thal_ostrakon", "thal_sound", "thal_lykos", "ore_west", (Str)0);
    p = &table[3];
    p->ID = "thal_lykos"; p->Name = "Cape Lykos"; p->Kind = "fortress"; p->InitialOwner = "thalassos";
    provinceNeighbors(p, "thal_kyme", "ore_west", "kra_crags", "qart_west", (Str)0);

    // --- VELDRIA (4) ---
    p = &table[4];
    p->ID = "vel_west"; p->Name = "West Timberlands"; p->Kind = "timber"; p->InitialOwner = "veldria";
    provinceNeighbors(p, "vel_branford", "ore_west", "thal_sound", "thal_ostrakon", (Str)0);
    p = &table[5];
    p->ID = "vel_branford"; p->Name = "Branford"; p->Kind = "timber"; p->InitialOwner = "veldria"; p->IsCapital = true;
    provinceNeighbors(p, "vel_west", "vel_twin", "ore_west", "ore_north", (Str)0);
    p = &table[6];
    p->ID = "vel_twin"; p->Name = "Twin Rivers"; p->Kind = "breadbasket"; p->InitialOwner = "veldria";
    provinceNeighbors(p, "vel_branford", "vel_copper", "ore_north", "ard_plains", (Str)0);
    p = &table[7];
    p->ID = "vel_copper"; p->Name = "Copper Hills"; p->Kind = "mining"; p->InitialOwner = "veldria";
    provinceNeighbors(p, "vel_twin", "ard_plains", "ard_north", (Str)0);

    // --- ORESTIA (5) ---
    p = &table[8];
    p->ID = "ore_west"; p->Name = "Saronian Coast"; p->Kind = "port"; p->InitialOwner = "orestia";
    provinceNeighbors(p, "ore_north", "ore_orestium", "ore_halyx", "vel_west", "vel_branford", "kra_crags", "thal_kyme", "thal_sound", (Str)0);
    p = &table[9];
    p->ID = "ore_north"; p->Name = "Upper Halyx"; p->Kind = "breadbasket"; p->InitialOwner = "orestia";
    provinceNeighbors(p, "ore_west", "ore_orestium", "ore_royal", "vel_branford", "vel_twin", "ard_plains", (Str)0);
    p = &table[10];
    p->ID = "ore_orestium"; p->Name = "Orestium"; p->Kind = "breadbasket"; p->InitialOwner = "orestia"; p->IsCapital = true;
    provinceNeighbors(p, "ore_west", "ore_north", "ore_royal", "ore_halyx", (Str)0);
    p = &table[11];
    p->ID = "ore_royal"; p->Name = "Royal Road Marches"; p->Kind = "steppe"; p->InitialOwner = "orestia";
    provinceNeighbors(p, "ore_north", "ore_orestium", "ore_halyx", "ard_plains", "sol_foothills", (Str)0);
    p = &table[12];
    p->ID = "ore_halyx"; p->Name = "Lower Halyx Vale"; p->Kind = "breadbasket"; p->InitialOwner = "orestia";
    provinceNeighbors(p, "ore_west", "ore_orestium", "ore_royal", "kra_crags", "kra_ironpass", "sol_foothills", (Str)0);

    // --- KRATOS (4) ---
    p = &table[13];
    p->ID = "kra_crags"; p->Name = "West Crags"; p->Kind = "mining"; p->InitialOwner = "kratos";
    provinceNeighbors(p, "kra_ironpass", "kra_lakedor", "ore_west", "ore_halyx", "thal_lykos", (Str)0);
    p = &table[14];
    p->ID = "kra_ironpass"; p->Name = "Iron Pass"; p->Kind = "fortress"; p->InitialOwner = "kratos";
    provinceNeighbors(p, "kra_crags", "kra_lakedor", "kra_basin", "ore_halyx", "sol_foothills", (Str)0);
    p = &table[15];
    p->ID = "kra_lakedor"; p->Name = "Lakedor"; p->Kind = "fortress"; p->InitialOwner = "kratos"; p->IsCapital = true;
    provinceNeighbors(p, "kra_crags", "kra_ironpass", "kra_basin", "qart_isles", "qart_promontory", (Str)0);
    p = &table[16];
    p->ID = "kra_basin"; p->Name = "Highland Basin"; p->Kind = "breadbasket"; p->InitialOwner = "kratos";
    provinceNeighbors(p, "kra_ironpass", "kra_lakedor", "sol_foothills", "sol_delta", (Str)0);

    // --- SOLYMA (4) ---
    p = &table[17];
    p->ID = "sol_foothills"; p->Name = "Terraced Foothills"; p->Kind = "mining"; p->InitialOwner = "solyma";
    provinceNeighbors(p, "sol_heliopolis", "sol_delta", "ore_royal", "ore_halyx", "kra_ironpass", "kra_basin", (Str)0);
    p = &table[18];
    p->ID = "sol_heliopolis"; p->Name = "Heliopolis-Solyma"; p->Kind = "breadbasket"; p->InitialOwner = "solyma"; p->IsCapital = true;
    provinceNeighbors(p, "sol_foothills", "sol_delta", "sol_oasis", "ard_steppe", "ard_midsteppe", (Str)0);
    p = &table[19];
    p->ID = "sol_delta"; p->Name = "Halyx Delta"; p->Kind = "breadbasket"; p->InitialOwner = "solyma";
    provinceNeighbors(p, "sol_foothills", "sol_heliopolis", "sol_oasis", "kra_basin", "qart_isles", (Str)0);
    p = &table[20];
    p->ID = "sol_oasis"; p->Name = "Oasis Terraces"; p->Kind = "steppe"; p->InitialOwner = "solyma";
    provinceNeighbors(p, "sol_heliopolis", "sol_delta", "ard_steppe", (Str)0);

    // --- ARDASHA (6) ---
    p = &table[21];
    p->ID = "ard_plains"; p->Name = "Western Plains"; p->Kind = "breadbasket"; p->InitialOwner = "ardasha";
    provinceNeighbors(p, "ard_north", "ard_susa", "ard_midsteppe", "vel_twin", "vel_copper", "ore_north", "ore_royal", (Str)0);
    p = &table[22];
    p->ID = "ard_north"; p->Name = "Northern Steppe"; p->Kind = "steppe"; p->InitialOwner = "ardasha";
    provinceNeighbors(p, "ard_plains", "ard_susa", "ard_estuary", "vel_copper", (Str)0);
    p = &table[23];
    p->ID = "ard_susa"; p->Name = "Susa-Kalyr"; p->Kind = "breadbasket"; p->InitialOwner = "ardasha"; p->IsCapital = true;
    provinceNeighbors(p, "ard_plains", "ard_north", "ard_estuary", "ard_midsteppe", (Str)0);
    p = &table[24];
    p->ID = "ard_estuary"; p->Name = "Eastern Estuary"; p->Kind = "port"; p->InitialOwner = "ardasha";
    provinceNeighbors(p, "ard_north", "ard_susa", "ard_steppe", (Str)0);
    p = &table[25];
    p->ID = "ard_midsteppe"; p->Name = "Central Steppe"; p->Kind = "steppe"; p->InitialOwner = "ardasha";
    provinceNeighbors(p, "ard_plains", "ard_susa", "ard_steppe", "sol_heliopolis", (Str)0);
    p = &table[26];
    p->ID = "ard_steppe"; p->Name = "Steppe Marches"; p->Kind = "mining"; p->InitialOwner = "ardasha";
    provinceNeighbors(p, "ard_estuary", "ard_midsteppe", "sol_oasis", "qart_isles", (Str)0);

    // --- QART-MELQART (4) ---
    p = &table[27];
    p->ID = "qart_west"; p->Name = "Western Harbor"; p->Kind = "port"; p->InitialOwner = "qart_melqart";
    provinceNeighbors(p, "qart_hadasht", "thal_lykos", (Str)0);
    p = &table[28];
    p->ID = "qart_hadasht"; p->Name = "Qart-Hadasht"; p->Kind = "port"; p->InitialOwner = "qart_melqart"; p->IsCapital = true;
    provinceNeighbors(p, "qart_west", "qart_promontory", (Str)0);
    p = &table[29];
    p->ID = "qart_promontory"; p->Name = "Eastern Promontory"; p->Kind = "breadbasket"; p->InitialOwner = "qart_melqart";
    provinceNeighbors(p, "qart_hadasht", "qart_isles", "kra_lakedor", (Str)0);
    p = &table[30];
    p->ID = "qart_isles"; p->Name = "Barrier Isles"; p->Kind = "mining"; p->InitialOwner = "qart_melqart";
    provinceNeighbors(p, "qart_promontory", "kra_lakedor", "sol_delta", "ard_steppe", (Str)0);
    return table.ptr();
}

// PORT-NOTE: Go builds a map from id to ProvinceSpec at start-up; here the table is searched.
const ProvinceSpec *provinceByID(Str id) {
    const ProvinceSpec *provs = KalyriaProvinces();
    int i;
    // Ids in the game are usually the table's own literals, so the pointer often settles it.
    for (i = 0; i < KalyriaProvinces_COUNT; i++) {
        if (provs[i].ID == id) {
            return &provs[i];
        }
    }
    for (i = 0; i < KalyriaProvinces_COUNT; i++) {
        if (seq(provs[i].ID, id)) {
            return &provs[i];
        }
    }
    return 0;
}

// NormalizeProvinces initializes ProvinceOwners if absent and reconciles map province ownership
// counts with each nation's Provinces field (including when loading legacy saves).
// PORT-NOTE: a nation id stored in ProvinceOwners goes in as its canonical literal
// (nationKey), here and in the functions below; InitialOwner already is a literal.
void WorldState::NormalizeProvinces() {
    const ProvinceSpec *provs = KalyriaProvinces();
    if (ProvinceOwners.isNil()) {
        ProvinceOwners.make();
    }
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &p = provs[i];
        bool ok = ProvinceOwners.has(p.ID);
        Str owner = provinceOwnerOf(this, p.ID);
        if (!ok || Nations.get(owner) == 0) {
            ProvinceOwners.set(p.ID, p.InitialOwner);
        }
    }

    // Count current map provinces per nation and reconcile any mismatches (e.g. legacy saves).
    NationMap<Int> counts;
    counts.make();
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &p = provs[i];
        counts.at(provinceOwnerOf(this, p.ID))++;
    }
    for (int iter = 0; iter < 32; iter++) {
        StrList deficits, surpluses;
        StrList ids = OrderedNationIDs();
        for (int i = 0; i < ids.len(); i++) {
            Str nid = ids[i];
            Nation *n = Nations.get(nid);
            if (!n->Alive) {
                continue;
            }
            Int diff = n->Provinces - counts.get(nid);
            if (diff > 0) {
                deficits.push(nid);
            } else if (diff < 0) {
                surpluses.push(nid);
            }
        }
        if (deficits.len() == 0 || surpluses.len() == 0) {
            break;
        }
        bool moved = false;
        for (int wi = 0; wi < deficits.len(); wi++) {
            Str winner = deficits[wi];
            for (int li = 0; li < surpluses.len(); li++) {
                Str loser = surpluses[li];
                if (counts.get(winner) >= Nations.get(winner)->Provinces || counts.get(loser) <= Nations.get(loser)->Provinces) {
                    continue;
                }
                Str pid = pickBorderProvinceToTransfer(winner, loser);
                if (!sempty(pid)) {
                    ProvinceOwners.set(pid, nationKey(winner));
                    counts.at(winner)++;
                    counts.at(loser)--;
                    moved = true;
                    break;
                }
            }
        }
        if (!moved) {
            break;
        }
    }
}

Str WorldState::pickBorderProvinceToTransfer(Str attackerID, Str defenderID) {
    // Prefer a non-capital province of defenderID adjacent to a province currently owned by attackerID.
    const ProvinceSpec *provs = KalyriaProvinces();
    Str best = "";
    Int bestScore = -1;
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &p = provs[i];
        if (!seq(provinceOwnerAt(this, i, p.ID), defenderID)) {
            continue;
        }
        if (p.IsCapital && seq(p.InitialOwner, defenderID)) {
            continue;
        }
        Int score = 1;
        // Bonus if directly adjacent on the map to any province owned by attackerID
        for (int j = 0; j < p.Neighbors.len(); j++) {
            Str nbID = p.Neighbors[j];
            if (seq(provinceOwnerOf(this, nbID), attackerID)) {
                score += 10;
                break;
            }
        }
        // An army takes the province it can walk to before one across the water.
        if (bordersByLand(p, attackerID)) {
            score++;
        }
        // Bonus if it originally belonged to attackerID (reclaiming lost territory!)
        if (seq(p.InitialOwner, attackerID)) {
            score += 20;
        }
        if (score > bestScore) {
            bestScore = score;
            best = p.ID;
        }
    }
    return best;
}

// TransferBorderProvince flips one border province on the map from defenderID to attackerID,
// returning the transferred province's name (or "" if none available).
Str WorldState::TransferBorderProvince(Str attackerID, Str defenderID) {
    NormalizeProvinces();
    Str pid = pickBorderProvinceToTransfer(attackerID, defenderID);
    if (sempty(pid)) {
        return "";
    }
    ProvinceOwners.set(pid, nationKey(attackerID));
    return provinceSpecOf(pid).Name;
}

// conquerProvinceSpec flips on the map the province a campaign has won, returning its full ProvinceSpec.
void WorldState::conquerProvinceSpec(Campaign *c, ProvinceSpec *out1, bool *out2) {
    NormalizeProvinces();
    if (c->Frontier) {
        ProvinceSpec p;
        bool ok;
        frontierProvince(c->AttackerID, c->DefenderID, &p, &ok);
        if (ok) {
            ProvinceOwners.set(p.ID, nationKey(c->AttackerID));
            *out1 = p;
            *out2 = true;
            return;
        }
    }
    Str pid = pickBorderProvinceToTransfer(c->AttackerID, c->DefenderID);
    if (sempty(pid)) {
        *out1 = ProvinceSpec();
        *out2 = false;
        return;
    }
    ProvinceOwners.set(pid, nationKey(c->AttackerID));
    *out1 = provinceSpecOf(pid);
    *out2 = true;
}

// conquerProvince flips on the map the province a campaign has won, and returns its name.
Str WorldState::conquerProvince(Campaign *c) {
    ProvinceSpec p;
    bool ok;
    conquerProvinceSpec(c, &p, &ok);
    if (ok) {
        return p.Name;
    }
    return "";
}

// ProvinceCountsByKind returns the count of provinces of each specialty kind currently controlled by nationID.
// When w == nil or w.ProvinceOwners == nil, it counts provinces by InitialOwner.
// PORT-NOTE: Go lets this be called on a nil world; C++ cannot test `this` for null, so a caller
// here must have a world. The nil ProvinceOwners case is kept.
SMap<Int, 8> WorldState::ProvinceCountsByKind(Str nationID) {
    const ProvinceSpec *provs = KalyriaProvinces();
    SMap<Int, 8> counts;
    counts.make();
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &p = provs[i];
        Str owner = p.InitialOwner;
        if (!ProvinceOwners.isNil()) {
            Str o = provinceOwnerAt(this, i, p.ID);
            if (!sempty(o)) {
                owner = o;
            }
        }
        if (seq(owner, nationID)) {
            counts.at(p.Kind)++;
        }
    }
    return counts;
}

// ProvincesSpecControlledBy returns the ordered ProvinceSpecs currently controlled by nationID.
// PORT-NOTE: as ProvinceCountsByKind, this cannot be called on a null world.
List<ProvinceSpec> WorldState::ProvincesSpecControlledBy(Str nationID) {
    const ProvinceSpec *provs = KalyriaProvinces();
    List<ProvinceSpec> out;
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &p = provs[i];
        Str owner = p.InitialOwner;
        if (!ProvinceOwners.isNil()) {
            Str o = provinceOwnerAt(this, i, p.ID);
            if (!sempty(o)) {
                owner = o;
            }
        }
        if (seq(owner, nationID)) {
            out.push(p);
        }
    }
    return out;
}

// ProvincesControlledBy returns the ordered names of provinces currently controlled by nationID.
// PORT-NOTE: Go returns nil for a nil world; C++ cannot test `this` for null, so that test is dropped.
StrList WorldState::ProvincesControlledBy(Str nationID) {
    List<ProvinceSpec> specs = ProvincesSpecControlledBy(nationID);
    StrList out;
    for (int i = 0; i < specs.len(); i++) {
        const ProvinceSpec &p = specs[i];
        out.push(p.Name);
    }
    return out;
}

// Check if any province belongs to an alive nation (helper for rendering).
bool isProvinceOwnerAlive(WorldState *world, Str ownerID) {
    if (world == 0) {
        return true;
    }
    Nation *n = world->Nations.get(ownerID);
    return n != 0 && n->Alive;
}
