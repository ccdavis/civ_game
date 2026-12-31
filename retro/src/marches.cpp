// marches.cpp - translation of internal/game/marches.go.
#include "api.h"

// How long armies take to get anywhere.
//
// A neighbouring realm is a season's march away, and a realm across the water a season's sail: an
// army sent in spring fights there that year and, when its campaign ends, is home by the next
// spring. The same goes for a province the enemy holds on our own border, or one that used to be
// ours, however far away the enemy's homeland is (see FrontierRoute).
//
// A distant realm (DistanceYears 2 or more) is one that can only be reached by marching overland
// across a third realm. It is a year's march away each way. An army sent there
// spends its first year on the road and fights no battle until the year after. When its campaign
// ends it spends a further full year marching home, during which it can neither defend the
// homeland nor be sent anywhere else.

// SoldiersPerShip is how many soldiers one ship can carry over the sea with their arms and food. A
// "ship" in the game stands for a warship and its share of the transports. Antiquity gives a wide
// range: Caesar took two legions to Britain in about 80 transports, some 125 men to a ship, while
// the Athenian fleet for Sicily, crowded with rowers, carried about 40 hoplites to a trireme.
// (SoldiersPerShip = 100 is in consts.h.)

// aiMinSeaForce is the smallest army a computer realm thinks worth sending across the sea.
// (aiMinSeaForce = 2000 is in consts.h.)

// ShipsNeeded is how many ships it takes to carry an army of troops across the sea.
Int ShipsNeeded(Int troops) { return (troops + SoldiersPerShip - 1) / SoldiersPerShip; }

// GoesBySea reports whether an army on this route with this objective must be carried in ships.
bool GoesBySea(RouteInfo route, Str objective) {
    return route.NeedsSea || seq(route.Route, "sea") || seq(objective, "naval_raid");
}

// canCarryInvasion reports whether ships are enough for a computer realm to invade by sea.
bool canCarryInvasion(Int ships) { return ships * SoldiersPerShip >= aiMinSeaForce; }

// loadShips fits a computer realm's army to the ships it has for a sea crossing: it sends no more
// soldiers than they can carry, and enough ships for them (more, if it has them, to fight with).
void loadShips(Int troops, Int ships, Int *carried, Int *sent) {
    *carried = imin(troops, ships * SoldiersPerShip);
    *sent = imin(ships, imax(ShipsNeeded(*carried), realToInt((real)ships * 0.6)));
}

// canLand is how many of troops a realm could bring to bear on another's land: all of them by land,
// or as many as ships will carry when the way is by sea.
Int WorldState::canLand(Str srcID, Str dstID, Int troops, Int ships) {
    WorldState *w = this;
    if (GoesBySea(w->CampaignRoute(srcID, dstID, "conquer_border", ""), "conquer_border")) {
        return imin(troops, ships * SoldiersPerShip);
    }
    return troops;
}

// FrontierRoute reports whether dstID holds a province that srcID's army can simply walk to: one
// on the same landmass that borders srcID's land, or that srcID lost and wants back. It returns the
// province and the way there. When the two homelands already share a land border there is nothing
// to add, and ok is false.
void WorldState::FrontierRoute(Str srcID, Str dstID, RouteInfo *route, Str *province, bool *ok) {
    WorldState *w = this;
    ProvinceSpec p;
    bool found;
    w->frontierProvince(srcID, dstID, &p, &found);
    if (!found) {
        *route = RouteInfo();
        *province = "";
        *ok = false;
        return;
    }
    RouteInfo r;
    r.Distance = 1;
    r.Terrain = homeTerrain(p.InitialOwner);
    r.Route = "land";
    *route = r;
    *province = p.Name;
    *ok = true;
}

// PORT-NOTE: w.ProvinceOwners[id] for a province with no owner on record is "" in Go; SMap::get
// would return V(), which for a Str is a null pointer, so the lookup goes through this helper.
LOCAL Str marches_provinceOwner(WorldState *w, Str provinceID) {
    if (!w->ProvinceOwners.has(provinceID)) {
        return "";
    }
    return w->ProvinceOwners.get(provinceID);
}

void WorldState::frontierProvince(Str srcID, Str dstID, ProvinceSpec *found, bool *ok) {
    WorldState *w = this;
    *found = ProvinceSpec();
    Nation *dst = w->Nations.get(dstID);
    const RouteInfo *home = Geography(srcID, dstID); // 0 when the two do not touch (Go: direct == false)
    if (dst == 0 || seq(srcID, dstID) || (home != 0 && seq(home->Route, "land"))) {
        *found = ProvinceSpec();
        *ok = false;
        return;
    }
    SMap<bool, 8> onLandmass;
    const ProvinceSpec *provinces = KalyriaProvinces();
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &p = provinces[i];
        if (seq(marches_provinceOwner(w, p.ID), srcID)) {
            onLandmass.set(p.landmass(), true);
        }
    }
    Int best = -1;
    for (int i = 0; i < KalyriaProvinces_COUNT; i++) {
        const ProvinceSpec &p = provinces[i];
        if (!seq(marches_provinceOwner(w, p.ID), dstID) || !onLandmass.get(p.landmass())) {
            continue;
        }
        if (p.IsCapital && seq(p.InitialOwner, dstID) && dst->Provinces > 1) {
            continue; // a realm's own capital falls last
        }
        Int score = -1;
        if (w->bordersByLand(p, srcID)) {
            score = 1;
        }
        if (seq(p.InitialOwner, srcID)) {
            score += 3;
        }
        if (score > best) {
            best = score;
            *found = p;
        }
    }
    *ok = best >= 0;
}

// AimsAtFrontier reports whether an objective is met by taking or plundering borderland, so that an
// army can go to the nearest enemy-held province instead of the enemy's homeland.
bool AimsAtFrontier(Str objective) { return seq(objective, "raid") || seq(objective, "conquer_border"); }

// coastRaidRoute is the way of every raid from the water: straight there and back in our own ships,
// crossing no one's land.
// PORT-NOTE: RouteInfo has a constructor, so the Go package-level value is a file-local one built
// on first use and reached through coastRaidRoute(), which tables.h declares (military.go uses
// the route too).
// PORT-NOTE: kept in a RawArr and given its zero value on first use, not declared as an object:
// an object built at program start was not possible in the 16-bit build (set aside on the git
// branch retro-dos16), and this way is kept.
static RawArr<RouteInfo, 1> coastRaidRouteStore;
static bool coastRaidRouteBuilt = false;
const RouteInfo &coastRaidRoute() {
    if (!coastRaidRouteBuilt) {
        coastRaidRouteStore[0] = RouteInfo();
        coastRaidRouteStore[0].Distance = 1;
        coastRaidRouteStore[0].Terrain = "coastal";
        coastRaidRouteStore[0].Route = "sea";
        coastRaidRouteStore[0].NeedsSea = true;
        coastRaidRouteBuilt = true;
    }
    return coastRaidRouteStore[0];
}

// CampaignRoute is the way an army from srcID would go to pursue objective against dstID. transitID
// names the realm to cross when the way leads through another; "" takes the usual road.
RouteInfo WorldState::CampaignRoute(Str srcID, Str dstID, Str objective, Str transitID) {
    WorldState *w = this;
    if (seq(objective, "naval_raid")) {
        return coastRaidRoute();
    }
    if (AimsAtFrontier(objective)) {
        RouteInfo route;
        Str province;
        bool ok;
        w->FrontierRoute(srcID, dstID, &route, &province, &ok);
        if (ok) {
            return route;
        }
    }
    if (!seq(transitID, "")) {
        List<RouteInfo> routes = FindTransitRoutes(srcID, dstID, true);
        for (int i = 0; i < routes.len(); i++) {
            RouteInfo r = routes[i];
            if (slContains(r.TransitIDs, transitID)) {
                return r;
            }
        }
    }
    return GetRouteInfo(srcID, dstID);
}

// rulerComesHome sends home the ruler who was with a campaign that has ended: with the army on its
// year's march back from a distant land, otherwise straight to the capital.
void WorldState::rulerComesHome(Campaign *c) {
    WorldState *w = this;
    Nation *n = w->Nations.get(c->AttackerID);
    if (n == 0 || !seq(n->RulerLocation, c->ID)) {
        return;
    }
    n->RulerLocation = "capital";
    if (c->IsDistant() && c->YearsAway >= 1) {
        n->RulerLocation = "returning";
    }
}

// endCampaignsBetween calls off every campaign two realms have against each other, except keep, and
// starts their armies home. The campaigns come off the books first, so that the soldiers are not
// counted both in the field and on the road.
void WorldState::endCampaignsBetween(Str a, Str b, Campaign *keep) {
    WorldState *w = this;
    List<Campaign *> ended;
    // slices.DeleteFunc(w.Campaigns, ...): keep the others, in order.
    int kept = 0;
    for (int i = 0; i < w->Campaigns.len(); i++) {
        Campaign *c = w->Campaigns[i];
        if (c == keep || MakePair(c->AttackerID, c->DefenderID) != MakePair(a, b)) {
            w->Campaigns[kept] = c;
            kept++;
            continue;
        }
        ended.push(c);
    }
    w->Campaigns.n = kept;
    for (int i = 0; i < ended.len(); i++) {
        Campaign *c = ended[i];
        w->sendHome(c);
        w->rulerComesHome(c);
    }
}

// currentRules numbers the rules a save was made under; see WorldState.RulesVersion.
// (currentRules = 1 is in consts.h.)

// shortenOldMarches corrects saves made when every long voyage, and every march to a province held
// by an overseas enemy, took a year each way: armies on those roads arrive or are home at once.
// It runs once per save, so that the marches of the present rules are never cut short.
void WorldState::shortenOldMarches() {
    WorldState *w = this;
    if (w->RulesVersion >= currentRules) {
        return;
    }
    w->RulesVersion = currentRules;
    for (int i = 0; i < w->Campaigns.len(); i++) {
        Campaign *c = w->Campaigns[i];
        if (c->DistanceYears < 2) {
            continue;
        }
        Str transitID = "";
        if (c->TransitPath.len() > 2) {
            transitID = c->TransitPath[1];
        }
        if (w->CampaignRoute(c->AttackerID, c->DefenderID, c->Objective, transitID).Distance < 2) {
            c->DistanceYears = 1;
            c->MarchYearsLeft = 0;
        }
    }
    // slices.DeleteFunc(w.ReturningArmies, ...): keep the others, in order.
    int kept = 0;
    for (int i = 0; i < w->ReturningArmies.len(); i++) {
        ReturningArmy r = w->ReturningArmies[i];
        if (w->CampaignRoute(r.NationID, r.From, "raid", "").Distance < 2) {
            continue;
        }
        w->ReturningArmies[kept] = r;
        kept++;
    }
    w->ReturningArmies.n = kept;
}

// ReturningArmy is a force on the road home from a distant campaign.
// (The struct is in types.h.)

// TroopsOnRoadHome returns the soldiers a realm has marching home from distant campaigns.
Int WorldState::TroopsOnRoadHome(Str nationID) {
    WorldState *w = this;
    Int total = 0;
    for (int i = 0; i < w->ReturningArmies.len(); i++) {
        const ReturningArmy &r = w->ReturningArmies[i];
        if (seq(r.NationID, nationID)) {
            total += r.Troops;
        }
    }
    return total;
}

// CavalryOnRoadHome returns the fast horsemen a realm has riding home from distant campaigns.
Int WorldState::CavalryOnRoadHome(Str nationID) {
    WorldState *w = this;
    Int total = 0;
    for (int i = 0; i < w->ReturningArmies.len(); i++) {
        const ReturningArmy &r = w->ReturningArmies[i];
        if (seq(r.NationID, nationID)) {
            total += r.Cavalry;
        }
    }
    return total;
}

// ChariotsOnRoadHome returns the war-chariots a realm has returning from distant campaigns.
Int WorldState::ChariotsOnRoadHome(Str nationID) {
    WorldState *w = this;
    Int total = 0;
    for (int i = 0; i < w->ReturningArmies.len(); i++) {
        const ReturningArmy &r = w->ReturningArmies[i];
        if (seq(r.NationID, nationID)) {
            total += r.Chariots;
        }
    }
    return total;
}

// FleetOnRoadHome returns the warships a realm has sailing home from distant campaigns.
Int WorldState::FleetOnRoadHome(Str nationID) {
    WorldState *w = this;
    Int total = 0;
    for (int i = 0; i < w->ReturningArmies.len(); i++) {
        const ReturningArmy &r = w->ReturningArmies[i];
        if (seq(r.NationID, nationID)) {
            total += r.Fleet;
        }
    }
    return total;
}

// trimReturningArmies keeps the armies on the road home within what the realm actually has:
// battle losses and year-end discharges shrink the whole army, including those still marching.
void WorldState::trimReturningArmies() {
    WorldState *w = this;
    if (w->ReturningArmies.len() == 0) {
        return;
    }
    // PORT-NOTE: the Go scratch maps are keyed by any string; NationMap::at stops the program on
    // a string that names no realm. Such a key can never hold anything but zero here (room is
    // only made for realms of the world), so entries for it are skipped rather than written.
    NationMap<Int> campaignTroops;
    NationMap<Int> campaignFleet;
    NationMap<Int> campaignCav;
    NationMap<Int> campaignChariots;
    for (int i = 0; i < w->Campaigns.len(); i++) {
        Campaign *c = w->Campaigns[i];
        if (nationIndex(c->AttackerID) < 0) {
            continue;
        }
        campaignTroops.at(c->AttackerID) += c->TroopsCommitted;
        campaignFleet.at(c->AttackerID) += c->FleetCommitted;
        campaignCav.at(c->AttackerID) += c->CavalryCommitted;
        campaignChariots.at(c->AttackerID) += c->ChariotsCommitted;
    }
    NationMap<Int> roomTroops;
    NationMap<Int> roomFleet;
    NationMap<Int> roomCav;
    NationMap<Int> roomChariots;
    for (int i = 0; i < NATION_COUNT; i++) {
        Str id = NationOrder[i];
        Nation *n = w->Nations.get(id);
        if (n == 0) {
            continue;
        }
        roomTroops.set(id, imax(0, n->StandingTroops - campaignTroops.get(id)));
        roomFleet.set(id, imax(0, n->Fleet - campaignFleet.get(id)));
        roomCav.set(id, imax(0, n->FastCavalry - campaignCav.get(id)));
        roomChariots.set(id, imax(0, n->Chariots - campaignChariots.get(id)));
    }
    // kept := w.ReturningArmies[:0]: the list is filtered in place.
    int kept = 0;
    for (int i = 0; i < w->ReturningArmies.len(); i++) {
        ReturningArmy r = w->ReturningArmies[i];
        r.Troops = imin(imax(0, r.Troops), roomTroops.get(r.NationID));
        r.Fleet = imin(imax(0, r.Fleet), roomFleet.get(r.NationID));
        r.Cavalry = imin(imax(0, r.Cavalry), roomCav.get(r.NationID));
        r.Chariots = imin(imax(0, r.Chariots), roomChariots.get(r.NationID));
        if (nationIndex(r.NationID) >= 0) {
            roomTroops.at(r.NationID) -= r.Troops;
            roomFleet.at(r.NationID) -= r.Fleet;
            roomCav.at(r.NationID) -= r.Cavalry;
            roomChariots.at(r.NationID) -= r.Chariots;
        }
        if (r.Troops > 0 || r.Fleet > 0 || r.Cavalry > 0 || r.Chariots > 0) {
            w->ReturningArmies[kept] = r;
            kept++;
        }
    }
    w->ReturningArmies.n = kept;
}

// sendHome starts a campaign's army on its way home. An army that has been away a year or more
// on a distant campaign takes a full year to return; any other is simply home by next spring.
// It is safe to call more than once for the same campaign.
void WorldState::sendHome(Campaign *c) {
    WorldState *w = this;
    if (c == 0 || c->sentHome) {
        return;
    }
    c->sentHome = true;
    Nation *atk = w->Nations.get(c->AttackerID);
    if (atk == 0 || !atk->Alive || c->DistanceYears < 2 || c->YearsAway < 1 || c->TroopsCommitted <= 0) {
        return;
    }
    ReturningArmy r;
    // PORT-NOTE: realm ids kept in ReturningArmies are the canonical literals. A From that names
    // no realm (which the game never makes) is stored as the campaign holds it.
    r.NationID = nationKey(c->AttackerID);
    r.From = nationKey(c->DefenderID);
    if (seq(r.From, "")) {
        r.From = c->DefenderID;
    }
    r.Troops = c->TroopsCommitted;
    r.Cavalry = c->CavalryCommitted;
    r.Chariots = c->ChariotsCommitted;
    r.Fleet = c->FleetCommitted;
    r.YearsLeft = 1;
    w->ReturningArmies.push(r);
    w->trimReturningArmies();
}

// RecallCampaign ends a campaign on its owner's orders and starts its army home.
void WorldState::RecallCampaign(Campaign *c) {
    WorldState *w = this;
    // The campaign comes off the books first, so that its soldiers are not counted twice
    // (once in the field, once on the road) when the returning army is checked against the realm's strength.
    int kept = 0;
    for (int i = 0; i < w->Campaigns.len(); i++) {
        Campaign *x = w->Campaigns[i];
        if (x == c) {
            continue;
        }
        w->Campaigns[kept] = x;
        kept++;
    }
    w->Campaigns.n = kept;
    w->sendHome(c);
}

// FallVerdict says how a fallen realm met its end, in the words both the terminal and the browser
// use on the closing page. year is the last year played.
Str FallVerdict(WorldState *world, Nation *n, Int year) {
    Nation *by = world->Nations.get(n->ConqueredBy);
    if (by != 0) {
        return sfmt("%s was conquered by %s. With the fall of %s in Year %ld, the last province answering to your rule was lost; its cities endure, though they take their law now from %s.",
                    n->Name, by->Name, n->Capital, year, by->Capital);
    }
    return sfmt("%s has passed out of history, its magistracies dissolved and its surviving folk scattered among unruled villages.", n->Name);
}

// IsDistant reports whether the campaign's target is a year's march away.
bool Campaign::IsDistant() { return DistanceYears >= 2; }

// advanceMarches_name is the closure `name` of advanceMarches: a realm's short name, or its id
// when there is no such realm.
LOCAL Str advanceMarches_name(WorldState *w, Str id) {
    Nation *n = w->Nations.get(id);
    if (n != 0) {
        return n->ShortName;
    }
    return id;
}

// advanceMarches closes the year for every army on the road. startOfYear is the list of campaigns
// as it stood when the year began, used to find those that ended during it. It returns lines for
// the player's year-end report.
StrList WorldState::advanceMarches(List<Campaign *> startOfYear) {
    WorldState *w = this;
    StrList notes;
    Nation *player = w->Nations.get(w->PlayerID);

    // 1. Armies already marching home get a year nearer; those that arrive are home for spring.
    // kept := w.ReturningArmies[:0]: the list is filtered in place.
    int kept = 0;
    for (int i = 0; i < w->ReturningArmies.len(); i++) {
        ReturningArmy r = w->ReturningArmies[i];
        r.YearsLeft--;
        Nation *owner = w->Nations.get(r.NationID);
        if (r.YearsLeft > 0 && owner != 0 && owner->Alive) {
            w->ReturningArmies[kept] = r;
            kept++;
            continue;
        }
        if (seq(r.NationID, w->PlayerID) && r.Troops > 0) {
            notes.push(sfmt("Our army of %s has come home from %s after a year on the road.", FormatComma(r.Troops), advanceMarches_name(w, r.From)));
        }
    }
    w->ReturningArmies.n = kept;

    // 2. Campaigns that ended this year: their armies turn for home.
    for (int i = 0; i < startOfYear.len(); i++) {
        Campaign *c = startOfYear[i];
        if (w->Campaigns.contains(c) || c->sentHome) {
            continue;
        }
        int before = w->ReturningArmies.len();
        w->sendHome(c);
        if (w->ReturningArmies.len() > before && seq(c->AttackerID, w->PlayerID)) {
            Int marching = w->ReturningArmies[w->ReturningArmies.len() - 1].Troops;
            notes.push(sfmt(
                "Our army of %s has left %s and begun the long march home; it will remain on the road throughout the coming year.",
                FormatComma(marching), advanceMarches_name(w, c->DefenderID)));
        }
    }

    w->trimReturningArmies();

    // 3. Armies still marching out get a year nearer to their target.
    for (int i = 0; i < w->Campaigns.len(); i++) {
        Campaign *c = w->Campaigns[i];
        c->YearsAway++;
        if (c->MarchYearsLeft <= 0) {
            continue;
        }
        c->MarchYearsLeft--;
        c->SurpriseAttack = false; // an army a year on the road is no surprise to anyone
        Str when = "this coming year";
        if (c->MarchYearsLeft > 0) {
            when = "the year after next";
        }
        if (player != 0 && seq(c->AttackerID, w->PlayerID)) {
            notes.push(sfmt(
                "Our army of %s spent the year on the march toward %s; it will reach the field %s.",
                FormatComma(c->TroopsCommitted), advanceMarches_name(w, c->DefenderID), when));
        } else if (player != 0 && seq(c->DefenderID, w->PlayerID)) {
            notes.push(sfmt(
                "An army of %s from %s is on the march toward us; it will reach our borders %s.",
                FormatComma(c->TroopsCommitted), advanceMarches_name(w, c->AttackerID), when));
        }
    }
    return notes;
}
