// counsel.cpp - translation of internal/game/counsel.go.
#include "api.h"

// Counsel is what the general thinks of a plan of campaign before the army is sent. It is worked
// out here, once, so that the terminal and the browser give the player the same advice.
// (The struct is declared in types.h.)

// terrainNames is Go's map of the same name: the entry for key, or "" when there is none.
LOCAL Str terrainNames(Str key) {
    static const Str names[7][2] = {
        {"plain", "open plain"}, {"pass", "mountain passes"}, {"hills", "hill country"}, {"river", "river crossings"},
        {"coastal", "coast"}, {"siege", "city walls"}, {"sea", "open sea"},
    };
    for (int i = 0; i < 7; i++) {
        if (seq(names[i][0], key)) {
            return names[i][1];
        }
    }
    return "";
}

// say is the closure of CampaignCounsel: it notes the worst level so far and adds the line.
// PORT-NOTE: the Go closure formats its arguments itself; here each caller passes the line
// already formatted with sfmt, so that the compiler checks the arguments against the format.
LOCAL void CampaignCounsel_say(Int *worst, StrList *lines, Int level, Str line) {
    *worst = imax(*worst, level);
    lines->push(line);
}

// CampaignCounsel weighs a plan to send troops and fleet against targetID with the given objective,
// crossing transitID if the way leads through another realm.
Counsel CampaignCounsel(WorldState *world, Str targetID, Str objective, Str transitID, Int troops, Int fleet, bool rulerLeads) {
    Nation *p = world->Nations.get(world->PlayerID);
    Nation *t = world->Nations.get(targetID);
    if (p == 0 || t == 0) {
        return Counsel();
    }
    Int worst = 0;
    StrList lines;
    RouteInfo route = world->CampaignRoute(p->ID, targetID, objective, transitID);

    // Numbers, counting the militia they will call out to defend their own land.
    Int militia = 0;
    if (seq(objective, "conquer_border") || seq(objective, "besiege_capital")) {
        militia = t->EstimateMilitiaCapability(objective).MaxTroops;
    }
    Str facingText = sfmt("about %s soldiers", FormatComma(t->StandingTroops));
    if (militia > 0) {
        facingText = scat(facingText, sfmt(" and as many as %s militia", FormatComma(militia)));
    }
    real ratio = (real)troops / (real)imax(1, t->StandingTroops + militia);
    if (ratio < 0.6) {
        CampaignCounsel_say(&worst, &lines, 2, sfmt("They can meet our %s with %s; to march with so small a force invites disaster.", FormatComma(troops), facingText));
    } else if (ratio < 1.0) {
        CampaignCounsel_say(&worst, &lines, 1, sfmt("They can meet our %s with %s, leaving us outnumbered in the field.", FormatComma(troops), facingText));
    } else if (ratio >= 1.6) {
        if (militia > 0) {
            CampaignCounsel_say(&worst, &lines, 0, "Our host would outnumber theirs with room to spare, even should they call out their militia.");
        } else {
            CampaignCounsel_say(&worst, &lines, 0, "Our host would outnumber every soldier they can put into the field.");
        }
    } else {
        CampaignCounsel_say(&worst, &lines, 0, sfmt("Our strengths are closely matched: %s against %s.", FormatComma(troops), facingText));
    }

    // The sea.
    if (GoesBySea(route, objective) && t->Fleet > 0) {
        if (fleet == 0) {
            CampaignCounsel_say(&worst, &lines, 2, sfmt("They command %ld warships while we send no escort; our transports risk being rammed at sea before a single man sets foot ashore.", t->Fleet));
        } else if ((real)fleet < (real)t->Fleet * 0.6) {
            CampaignCounsel_say(&worst, &lines, 1, sfmt("They muster %ld warships against our %ld; we must expect losses among our transports at sea.", t->Fleet, fleet));
        } else if ((real)fleet > (real)t->Fleet * 1.4) {
            CampaignCounsel_say(&worst, &lines, 0, "Our fleet commands the crossing; the voyage should go unmolested.");
        }
    }

    // Drill, ground and walls.
    real gap = p->ArmyTraining - t->ArmyTraining;
    if (gap <= -10.0) {
        CampaignCounsel_say(&worst, &lines, 1, "Their soldiers are better drilled than ours.");
    } else if (gap >= 10.0) {
        CampaignCounsel_say(&worst, &lines, 0, "Our soldiers are better drilled than theirs.");
    }
    Str ground = terrainNames(route.Terrain);
    if (seq(ground, "")) {
        ground = "ground";
    }
    real edge = Doctrines(p->DoctrineID).TerrainBonuses.get(route.Terrain) - Doctrines(t->DoctrineID).TerrainBonuses.get(route.Terrain);
    if (edge <= -0.12) {
        CampaignCounsel_say(&worst, &lines, 1, sfmt("Fighting in the %s favors their manner of war over ours.", ground));
    } else if (edge >= 0.12) {
        CampaignCounsel_say(&worst, &lines, 0, sfmt("Fighting in the %s favors our manner of war.", ground));
    }
    if ((seq(objective, "conquer_border") || seq(objective, "besiege_capital")) && t->Fortifications >= 70.0) {
        CampaignCounsel_say(&worst, &lines, 1, "Their fortifications are formidable.");
    }
    if ((seq(objective, "conquer_border") || seq(objective, "besiege_capital")) && t->Provinces <= 1) {
        CampaignCounsel_say(&worst, &lines, 0, sfmt("They hold nothing now save %s; take the city and their dominion is ended.", t->Capital));
    }

    // Friends inside the walls.
    if (seq(objective, "conquer_border") || seq(objective, "besiege_capital")) {
        real share;
        Str faith;
        FaithFollowing(t, p, &share, &faith);
        if (FifthColumnChance(p, t) > 0) {
            CampaignCounsel_say(&worst, &lines, 0, sfmt("Roughly %.0f in every hundred of their people follow %s; coreligionists within the walls may aid our assault, though no general should count upon it.", t->Religion.FaithShares.get(faith) * 100.0, FaithWords(faith)));
        }
    }

    // What it means for peace and friends.
    if (world->IsAllied(p->ID, targetID)) {
        CampaignCounsel_say(&worst, &lines, 2, "They are bound to us by sworn alliance; turning our spears upon them would blacken our name.");
    } else if (world->TruceYears(p->ID, targetID) > 0) {
        Int yrs = world->TruceYears(p->ID, targetID);
        CampaignCounsel_say(&worst, &lines, 2, sfmt("A sworn truce with them still has %ld %s to run.", yrs, Pluralize(yrs, "year", "years")));
    } else if (!world->AtWar(p->ID, targetID)) {
        if (world->HasTradePact(p->ID, targetID)) {
            CampaignCounsel_say(&worst, &lines, 0, sfmt("Marching means open war with %s and the rupture of our trade pact.", t->ShortName));
        } else {
            CampaignCounsel_say(&worst, &lines, 0, sfmt("Marching means open war with %s.", t->ShortName));
        }
        StrList friends;
        StrList targetAllies = world->AlliesOf(targetID);
        for (int i = 0; i < targetAllies.len(); i++) {
            Str a = targetAllies[i];
            if (!seq(a, p->ID) && world->AllianceStrain(targetID, a) == 0) {
                friends.push(world->Nations.get(a)->ShortName);
            }
        }
        if (friends.len() == 1) {
            CampaignCounsel_say(&worst, &lines, 1, sfmt("%s is sworn to defend them.", friends[0]));
        } else if (friends.len() > 1) {
            CampaignCounsel_say(&worst, &lines, 1, sfmt("%s are sworn to defend them.", scat3(sjoin(friends.slice(0, friends.len() - 1), ", "), " and ", friends[friends.len() - 1])));
        }
    }
    Int failed = p->FailedAttacksOn(targetID);
    if (failed >= 2) {
        CampaignCounsel_say(&worst, &lines, 1, sfmt("Our last %ld expeditions against them ended in repulse.", failed));
    }

    // What is left behind.
    Int left = world->HomeTroops(p->ID) - troops;
    bool threatened = false;
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (seq(c->DefenderID, p->ID)) {
            threatened = true;
        }
    }
    StrList enemies = world->EnemiesOf(p->ID);
    for (int i = 0; i < enemies.len(); i++) {
        Str e = enemies[i];
        if (!seq(e, targetID)) {
            threatened = true;
        }
    }
    Str leftText = "no one";
    if (left > 0) {
        leftText = sfmt("only %s soldiers", FormatComma(left));
    }
    if (left < 1500 && threatened) {
        CampaignCounsel_say(&worst, &lines, 2, sfmt("That leaves %s to guard the homeland while other foes remain under arms against us.", leftText));
    } else if (left < 1000) {
        CampaignCounsel_say(&worst, &lines, 1, sfmt("That leaves %s to guard the homeland.", leftText));
    }

    // Logistics & supply lines.
    real needGrain = ((real)troops / 1000.0) * 2.5;
    if (p->GrainStores < needGrain) {
        CampaignCounsel_say(&worst, &lines, 1, sfmt("Our home granaries hold too little grain to sustain a full depot wagon train for %s soldiers; the host may run short unless it forages enemy fields.", FormatComma(troops)));
    }
    GreerState g = p->Greer;
    g.SyncWorks(p->ID);
    real roadRelief = fmin2(18.0, g.Roads * 0.60 + (real)p->Tech.Civic * 2.2);
    bool bySea = GoesBySea(route, objective);
    if (!bySea && ((troops >= 8000 && roadRelief < 10.0) || (seq(route.Terrain, "pass") && troops >= 6000) || (route.Distance >= 2 && roadRelief < 12.0))) {
        CampaignCounsel_say(&worst, &lines, 1, sfmt("Keeping %s soldiers supplied over such roads and ground will strain our baggage trains; stronger paved roads or living off the countryside may be needed.", FormatComma(troops)));
    }
    if (bySea) {
        real mySea = (real)fleet * Doctrines(p->DoctrineID).Naval;
        Int foeHomeFleet = world->FleetAtHome(t->ID);
        real foeSea = (real)foeHomeFleet * Doctrines(t->DoctrineID).Naval;
        if (foeHomeFleet >= 6 && foeSea > mySea * 1.10) {
            CampaignCounsel_say(&worst, &lines, 1, sfmt("%s's warships outmatch our escort and could harass our supply transports at sea, starving the army ashore.", t->ShortName));
        }
    }

    // Time.
    if (route.Distance >= 2) {
        lines.push(sfmt("%s lies a full year's march away: the host will spend this year on the road, join battle no sooner than next spring, and require another year to march home.", t->ShortName));
    }
    if (GoesBySea(route, objective) && (seq(objective, "conquer_border") || seq(objective, "besiege_capital"))) {
        lines.push("Campaigns over the water take as long to decide as those by land, commonly two seasons; the army and its fleet remain abroad until the work is done, returning by the following spring.");
    }
    if (seq(objective, "besiege_capital")) {
        if (campCare(p) <= 0.7) {
            lines.push("Long sieges breed camp fever, though our physicians and well-ordered lines should ward off the worst of it.");
        } else {
            lines.push("Long sieges breed pestilence in the lines; disease will thin our ranks, and a protracted investment may cost us dearly.");
        }
    }
    if (rulerLeads) {
        lines.push(sfmt("In your absence, %s will govern the capital according to their own judgment.", p->Deputy.Titled()));
    }

    static const Str verdicts[3] = {"is confident", "has doubts", "advises against it"};
    Str verdict = verdicts[(int)worst];
    Counsel result;
    result.Level = worst;
    result.Verdict = sfmt("Gen. %s %s.", p->General.Name, verdict);
    result.Text = sjoin(lines, " ");
    return result;
}

// MarchWords says how far away a realm is in the terms the game uses for marching time.
Str MarchWords(RouteInfo route) {
    if (route.Distance >= 2) {
        return "a year's march";
    }
    if (route.NeedsSea) {
        return "a season's sail";
    }
    return "a season's march";
}
