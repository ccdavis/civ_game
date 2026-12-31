// works.cpp - translation of internal/game/works.go.
#include "api.h"

// The public works (Greer.Capital): roads, canals, granaries, walls and offices, and what it takes
// to keep them up. This file holds what the player can do about them and what the steward says of
// them. The yearly reckoning itself is in RunAnnualEconomy.

// (thinMargin, comfortableMargin, safeMargin, repairCoinPerPoint, repairTimberPerPoint, repairMin,
// repairMaxShare and scarceForests are in consts.h.)

const Str workNetworkOrder[4] = {"roads", "canals", "aqueducts", "harbors"};

// PORT-NOTE: slices.Contains(world.TurnActionsUsed, key). A FixedVec<Str, N> has no text search,
// so this file-local helper loops with seq.
LOCAL bool works_turnActionUsed(WorldState *world, Str key) {
    for (int i = 0; i < world->TurnActionsUsed.len(); i++) {
        if (seq(world->TurnActionsUsed[i], key)) {
            return true;
        }
    }
    return false;
}

// AqueductCoverage returns the ratio of a realm's aqueduct & sewer network to urban demand (0..1.5).
real AqueductCoverage(Nation *n) {
    GreerState g = n->Greer;
    g.SyncWorks(n->ID);
    real rawNeed = n->UrbanFree * 0.034;
    // Above ~1.8M townsfolk (large multi-province empires), aqueduct need scales with diminishing marginal
    // burden so empires do not hit an impossible demand above the overall public works ceiling.
    if (rawNeed > 60.0) {
        rawNeed = 60.0 + fmin2(25.0, (rawNeed - 60.0) * 0.30);
    }
    real need = fmax2(10.0, rawNeed);
    return Clamp(g.Aqueducts / need, 0.0, 1.5);
}

// applyWorksChange applies an annual capital delta across the four public works networks according to focus.
// Positive changes concentrate 70% into a focused network (10% each into the rest); negative changes
// (retrenchment) spare the focused priority network, drawing proportionally from the other three first.
real applyWorksChange(GreerState *g, Str nationID, Str focus, real change) {
    g->SyncWorks(nationID);
    if (change == 0) {
        return 0;
    }
    real before = g->Capital;
    bool focused = !seq(focus, "") && !seq(focus, "balanced") && g->workPtr(focus) != 0;

    if (change > 0) {
        real add = fmin2(change, fmax2(0.0, 160.0 - g->Capital));
        if (add <= 0) {
            return 0;
        }
        for (int i = 0; i < 4; i++) {
            Str k = workNetworkOrder[i];
            real share = 0.25;
            if (focused) {
                if (seq(k, focus)) {
                    share = 0.70;
                } else {
                    share = 0.10;
                }
            }
            real *p = g->workPtr(k);
            *p = RoundTo(*p + add * share, 2);
        }
        g->Capital = Clamp(RoundTo(12.0 + g->Roads + g->Canals + g->Aqueducts + g->Harbors, 2), 12.0, 160.0);
        g->Peak = fmax2(g->Peak, g->Capital);
        return RoundTo(g->Capital - before, 2);
    }

    real drop = fmin2(-change, fmax2(0.0, g->Capital - 12.0));
    if (drop <= 0) {
        return 0;
    }
    if (focused) {
        real otherSum = 0.0;
        for (int i = 0; i < 4; i++) {
            Str k = workNetworkOrder[i];
            if (!seq(k, focus)) {
                otherSum += *g->workPtr(k);
            }
        }
        if (otherSum >= drop && otherSum > 0) {
            for (int i = 0; i < 4; i++) {
                Str k = workNetworkOrder[i];
                if (!seq(k, focus)) {
                    real *op = g->workPtr(k);
                    *op = fmax2(0.0, *op - drop * (*op / otherSum));
                }
            }
        } else {
            for (int i = 0; i < 4; i++) {
                Str k = workNetworkOrder[i];
                if (!seq(k, focus)) {
                    *g->workPtr(k) = 0;
                }
            }
            real rem = drop - otherSum;
            if (rem > 0) {
                real *fp = g->workPtr(focus);
                *fp = fmax2(0.0, *fp - rem);
            }
        }
    } else {
        real sum = g->Roads + g->Canals + g->Aqueducts + g->Harbors;
        if (sum > 0) {
            for (int i = 0; i < 4; i++) {
                Str k = workNetworkOrder[i];
                real *op = g->workPtr(k);
                *op = fmax2(0.0, *op - drop * (*op / sum));
            }
        }
    }
    for (int i = 0; i < 4; i++) {
        Str k = workNetworkOrder[i];
        real *op = g->workPtr(k);
        *op = RoundTo(fmax2(0.0, *op), 2);
    }
    g->Capital = Clamp(RoundTo(12.0 + g->Roads + g->Canals + g->Aqueducts + g->Harbors, 2), 12.0, 160.0);
    return RoundTo(g->Capital - before, 2);
}

// WorkCommissionQuote describes the current cost and effect of commissioning one major public work.
// (The struct is in types.h.)

// QuoteCommissionPublicWork calculates the coin, timber, and ore required to commission a major work.
// When domestic forests or mines are thin, materials are bought abroad for extra coin (cheaper with a trade partner).
void QuoteCommissionPublicWork(Nation *nation, WorldState *world, Str kind, WorkCommissionQuote *out1, bool *out2) {
    WorkCommissionQuote q;
    q.Kind = kind;
    if (seq(kind, "roads")) {
        q.CoinCost = 55.0;
        q.TimberCost = 1.5;
        q.Gain = 4.5;
        q.PrestigeGain = 0.5;
        q.Label = "paved roads, stone bridges, and post-stations";
        q.EffectNote = "rural and mining dues will flow more freely and armies will muster faster along the highways";
    } else if (seq(kind, "canals")) {
        q.CoinCost = 55.0;
        q.TimberCost = 2.0;
        q.Gain = 4.5;
        q.SoilGain = 2.5;
        q.PrestigeGain = 0.5;
        q.Label = "irrigation canals, sluices, and flood-dikes";
        q.EffectNote = "the fields will yield richer harvests and endure drought and high water far better";
    } else if (seq(kind, "harbors")) {
        q.CoinCost = 60.0;
        q.TimberCost = 2.0;
        q.Gain = 4.5;
        q.PrestigeGain = 0.5;
        if (nation->IsCoastal) {
            q.Label = "harbors, public granaries, and market halls";
            q.EffectNote = "granary room is enlarged, sea-borne grain grows cheaper, and harbor commerce thrives";
        } else {
            q.Label = "public granaries and market halls";
            q.EffectNote = "granary room is enlarged, imported grain grows cheaper, and town markets thrive";
        }
    } else if (seq(kind, "aqueducts")) {
        q.CoinCost = 95.0;
        q.TimberCost = 2.5;
        q.OreCost = 1.5;
        q.Gain = 5.0;
        q.PrestigeGain = 1.2;
        q.Label = "aqueducts, cisterns, and urban sewers";
        q.EffectNote = "clean water will guard the townsfolk against pestilence, though the arches and pipes demand heavy upkeep";
    } else {
        *out1 = q;
        *out2 = false;
        return;
    }

    real extraGrain;
    real extraCoin;
    bool hasTimberPartner;
    bool hasOrePartner;
    TradeEndowmentBonuses(nation, world, &extraGrain, &extraCoin, &hasTimberPartner, &hasOrePartner);
    StrList extraParts;
    if (nation->Greer.Forests < 14.0 + q.TimberCost) {
        q.ImportedTimber = true;
        if (hasTimberPartner) {
            q.CoinCost += goRound(q.TimberCost * 7.0);
            extraParts.push("timber imported via trade pact");
        } else {
            q.CoinCost += goRound(q.TimberCost * 18.0);
            extraParts.push("timber bought abroad");
        }
        q.TimberCost = 0;
    }
    if (q.OreCost > 0 && nation->Greer.MineReserves < 5.0) {
        q.ImportedOre = true;
        if (hasOrePartner) {
            q.CoinCost += 12.0;
            extraParts.push("stone and lead imported via trade pact");
        } else {
            q.CoinCost += 25.0;
            extraParts.push("stone and lead bought abroad");
        }
        q.OreCost = 0;
    }

    StrList parts;
    parts.push(sfmt("%.0f coin", q.CoinCost));
    if (q.TimberCost > 0) {
        parts.push(sfmt("%.1f timber", q.TimberCost));
    }
    if (q.OreCost > 0) {
        parts.push(sfmt("%.1f ore", q.OreCost));
    }
    q.CostText = sjoin(parts, ", ");
    if (extraParts.len() > 0) {
        q.CostText = scat(q.CostText, scat3(" (", sjoin(extraParts, "; "), ")"));
    }
    *out1 = q;
    *out2 = true;
}

// CommissionPublicWork lets the ruler fund a major public works construction project once per year.
OkMsg CommissionPublicWork(Nation *nation, WorldState *world, Str kind) {
    bool isPlayer = world != 0 && seq(nation->ID, world->PlayerID);
    if (isPlayer && works_turnActionUsed(world, "commission_work")) {
        return OkMsg(false, "Your master builders have already undertaken a major public work this year.");
    }
    nation->Greer.SyncWorks(nation->ID);

    WorkCommissionQuote q;
    bool ok;
    QuoteCommissionPublicWork(nation, world, kind, &q, &ok);
    if (!ok) {
        return OkMsg(false, "Unknown public work (choose roads, canals, aqueducts, or harbors).");
    }

    bool atCap = nation->Greer.Capital >= 160.0;
    if (atCap) {
        real *ptr = nation->Greer.workPtr(kind);
        if (ptr != 0 && *ptr >= 90.0) {
            return OkMsg(false, sfmt("Your %s have already reached their fullest extent.", q.Label));
        }
    }

    if (nation->Treasury < q.CoinCost) {
        return OkMsg(false, sfmt("Commissioning %s requires %.0f %s (treasury holds %.0f).", q.Label, q.CoinCost, nation->CurrencyName, nation->Treasury));
    }

    nation->Treasury -= q.CoinCost;
    if (q.TimberCost > 0) {
        nation->Greer.Forests = fmax2(12.0, nation->Greer.Forests - q.TimberCost);
    }
    if (q.OreCost > 0) {
        nation->Greer.MineReserves = Clamp(nation->Greer.MineReserves - q.OreCost, 0.0, 120.0);
    }
    if (q.SoilGain > 0) {
        nation->Greer.SoilFertility = Clamp(nation->Greer.SoilFertility + q.SoilGain, 15.0, 120.0);
    }
    real added = 0;
    bool repurposed = false;
    if (atCap) {
        // At the overall public works ceiling, repurpose lesser works from the other networks into this priority.
        GreerState *g = &nation->Greer;
        real otherSum = 0.0;
        for (int i = 0; i < 4; i++) {
            Str k = workNetworkOrder[i];
            if (!seq(k, kind)) {
                otherSum += *g->workPtr(k);
            }
        }
        real shift = fmin2(q.Gain, otherSum);
        if (shift <= 0.1) {
            return OkMsg(false, "Your realm's public works have already reached the utmost extent the land can bear.");
        }
        for (int i = 0; i < 4; i++) {
            Str k = workNetworkOrder[i];
            if (!seq(k, kind)) {
                real *op = g->workPtr(k);
                *op = RoundTo(fmax2(0.0, *op - shift * (*op / otherSum)), 2);
            }
        }
        real *fp = g->workPtr(kind);
        *fp = RoundTo(*fp + shift, 2);
        g->Capital = Clamp(RoundTo(12.0 + g->Roads + g->Canals + g->Aqueducts + g->Harbors, 2), 12.0, 160.0);
        added = RoundTo(shift, 2);
        repurposed = true;
    } else {
        added = nation->Greer.AdjustWork(kind, q.Gain);
    }
    nation->Prestige = Clamp(nation->Prestige + q.PrestigeGain, 0.0, 100.0);
    if (isPlayer) {
        world->TurnActionsUsed.push("commission_work");
    }

    Str costSummary = sfmt("-%.0f %s", q.CoinCost, nation->CurrencyName);
    if (q.TimberCost > 0) {
        costSummary = scat(costSummary, sfmt(", -%.1f timber", q.TimberCost));
    } else if (q.ImportedTimber) {
        costSummary = scat(costSummary, ", timber imported");
    }
    if (q.OreCost > 0) {
        costSummary = scat(costSummary, sfmt(", -%.1f ore", q.OreCost));
    } else if (q.ImportedOre) {
        costSummary = scat(costSummary, ", ore imported");
    }
    if (repurposed) {
        return OkMsg(true, sfmt("Rebuilt and redirected lesser works into %s (%s; +%.1f network): %s.", q.Label, costSummary, added, q.EffectNote));
    }
    return OkMsg(true, sfmt("Commissioned %s (%s; +%.1f works): %s.", q.Label, costSummary, added, q.EffectNote));
}

// worksChange is how much a realm's works grow (or shrink) in a year when upkeep is covered.
real worksChange(GreerState g, Str stance, real surplus, real maint) {
    if (seq(stance, "retrench")) {
        return -fmin2(fmax2(1.8, g.Capital * 0.045), fmax2(0.0, g.Capital - 12.0));
    } else if (seq(stance, "expand") && surplus > 3.0) {
        return fmin2(4.2, surplus * 0.28);
    } else if (seq(stance, "maintain") && surplus > maint * comfortableMargin) {
        // Nothing new is built, but what has fallen into ruin is mended as means allow.
        return fmin2(g.Waste, fmin2(0.8, surplus * 0.06));
    }
    return 0;
}

// wearResources takes from the forests and mines what a year of the realm's life uses up.
void wearResources(Nation *nation, WorldState *world, Int activeWars) {
    GreerState *g = &nation->Greer;
    PolicyState p = nation->Policy;
    real forestDrain = g->Capital * 0.020 + (real)nation->Fleet * 0.016 + fmin2(1.20, nation->UrbanFree * 0.0011);
    real mineDrain = 0.45 + nation->Monetization * 0.95;
#if defined(KALYRIA_COMPACT)
    real forestRegen = 2.0 + (real)world->ProvinceKindCount(nation->ID, PK_TIMBER) * 0.60;
#else
    real forestRegen = 2.0 + (real)world->ProvinceCountsByKind(nation->ID).get("timber") * 0.60;
#endif
    if (seq(p.CapitalStance, "expand")) {
        forestDrain += 1.5;
        mineDrain += 0.6;
    }
    if (seq(p.CapitalStance, "retrench")) {
        forestRegen += 0.8;
    }
    if (seq(p.LandPolicy, "fallow_restoration")) {
        forestRegen += 0.4;
    }
    if (activeWars > 0) {
        mineDrain += 0.3;
    }
    g->Forests = Clamp(g->Forests + forestRegen - forestDrain, 12.0, 120.0);
    g->MineReserves = Clamp(g->MineReserves - mineDrain, 0.0, 120.0);
}

// quoteRepairs says what hiring masons for the year would cost and how much upkeep they would cover:
// enough to be safe against a bad harvest, within what can be done in a year.
void quoteRepairs(Nation *nation, WorldState *world, real *points, real *coin, real *timber) {
    GreerBreakdown bd = EstimateGreerBreakdown(nation, world, 1.0, -1.0);
    *points = Clamp(bd.Maintenance * safeMargin - bd.Surplus, repairMin, fmax2(repairMin, bd.Maintenance * repairMaxShare));
    *coin = *points * repairCoinPerPoint;
    *timber = *points * repairTimberPerPoint;
    real extraGrain;
    real extraCoin;
    bool hasTimberPartner;
    bool hasOrePartner;
    TradeEndowmentBonuses(nation, world, &extraGrain, &extraCoin, &hasTimberPartner, &hasOrePartner);
    if (nation->Greer.Forests < scarceForests) {
        if (hasTimberPartner) {
            *timber = 0;
        } else {
            *coin = *coin * 1.5;
            *timber = 0;
        }
    }
    *coin = goRound(*coin);
}

OkMsg fundRepairs(Nation *nation, WorldState *world) {
    real points;
    real coin;
    real timber;
    quoteRepairs(nation, world, &points, &coin, &timber);
    if (nation->Treasury < coin) {
        return OkMsg(false, sfmt("Hiring repair gangs requires %.0f %s (treasury holds %.0f).", coin, nation->CurrencyName, nation->Treasury));
    }
    nation->Treasury -= coin;
    nation->Greer.Forests -= timber;
    nation->RepairFund += points;
    return OkMsg(true, sfmt("Masons and timber-wrights have been hired for the year (-%.0f %s).", coin, nation->CurrencyName));
}

// PayForRepairs has the treasury bear part of the year's upkeep. It buys a year, not a cure.
OkMsg PayForRepairs(Nation *nation, WorldState *world) {
    if (works_turnActionUsed(world, "repairs")) {
        return OkMsg(false, "You have already paid for repairs this year.");
    }
    OkMsg funded = fundRepairs(nation, world);
    bool ok = funded.ok;
    Str msg = funded.msg;
    if (!ok) {
        return OkMsg(false, msg);
    }
    world->TurnActionsUsed.push("repairs");
    if (margin(nation, world) < 0) {
        return OkMsg(true, scat(msg, " Their labor will slow the decay, though it cannot halt it altogether."));
    }
    return OkMsg(true, scat(msg, " Barring misfortune, the year's upkeep is now provided for."));
}

// margin is what a realm has to spare after upkeep, as a share of that upkeep, in an ordinary year.
real margin(Nation *nation, WorldState *world) {
    GreerBreakdown bd = EstimateGreerBreakdown(nation, world, 1.0, -1.0);
    return bd.Surplus / fmax2(1.0, bd.Maintenance);
}

// projectMargins foresees the margin in each of the coming years under a stance, all else unchanged.
List<real> projectMargins(Nation *nation, WorldState *world, Str stance, Int years) {
    Nation n = *nation;
    n.Policy.CapitalStance = stance; // n is a scratch copy that does not outlive this call
    Int wars = world->EnemiesOf(n.ID).len();
    List<real> out;
    for (Int y = 0; y < years; y++) {
        GreerBreakdown bd = EstimateGreerBreakdown(&n, world, 1.0, -1.0);
        if (bd.Surplus >= 0 || seq(stance, "retrench")) {
            real change = worksChange(n.Greer, stance, bd.Surplus, bd.Maintenance);
            applyWorksChange(&n.Greer, n.ID, n.Policy.WorksFocus, change);
        }
        wearResources(&n, world, wars);
        n.RepairFund = 0; // hired for this year only
        out.push(margin(&n, world));
    }
    return out;
}

// WorksHelp is one thing that would ease the upkeep.
// WorksNetworkItem summarizes one of the four public works networks in plain language.
// WorksReport is the steward's account of the public works, in words. Both interfaces show it.
// (The structs are in types.h.)

Str networkExtentWord(real v) {
    if (v >= 24) {
        return "vast";
    } else if (v >= 16) {
        return "extensive";
    } else if (v >= 10) {
        return "sound";
    } else if (v >= 5) {
        return "modest";
    } else {
        return "scant";
    }
}

// ReportOnWorks_part is the closure `part` of ReportOnWorks: the share of upkeep x makes, in words.
LOCAL Str ReportOnWorks_part(const GreerBreakdown &bd, real x) {
    real share = x / fmax2(1.0, bd.Maintenance);
    if (share >= 0.4) {
        return "nearly half";
    } else if (share >= 0.28) {
        return "about a third";
    } else if (share >= 0.18) {
        return "about a fifth";
    } else if (share >= 0.08) {
        return "about a tenth";
    }
    return "very little";
}

// ReportOnWorks has the steward say how the works stand, what weighs on them and what would help.
WorksReport ReportOnWorks(WorldState *world, Nation *nation) {
    // Judged without any repairs paid for, which last only the year.
    Nation lasting = *nation;
    lasting.RepairFund = 0;
    lasting.Greer.SyncWorks(lasting.ID);
    Nation *n = &lasting;
    GreerBreakdown bd = EstimateGreerBreakdown(n, world, 1.0, -1.0);
    real m = bd.Surplus / fmax2(1.0, bd.Maintenance);
    WorksReport r;
    r.Tone = "good";
    r.Stances.make();

    real cov = AqueductCoverage(n);
    Str aqHealth = "dangerously wanting for our townsfolk; squalor invites pestilence";
    if (n->UrbanFree <= 350.0) {
        if (cov >= 1.0) {
            aqHealth = "ample for our towns, warding off fever";
        } else if (cov >= 0.45) {
            aqHealth = "sufficient for our small towns";
        } else {
            aqHealth = "wells and cisterns suffice while our towns remain small";
        }
    } else {
        if (cov >= 1.0) {
            aqHealth = "ample for our townsfolk, warding off urban pestilence";
        } else if (cov >= 0.70) {
            aqHealth = "adequate for the townsfolk, though growing wards will soon need more";
        } else if (cov >= 0.45) {
            aqHealth = "thin for our townsfolk; crowded quarters risk fever";
        }
    }
    Str canalNote = sfmt("%s; enriches harvests and cushions drought", networkExtentWord(n->Greer.Canals));
    if (n->Greer.Canals >= 14.0) {
        canalNote = sfmt("%s; enriches harvests, cushions drought, and holds river floods", networkExtentWord(n->Greer.Canals));
    }
    Str harborName = "Harbors, granaries and markets";
    Str harborNote = sfmt("%s; enlarges granaries, trims sea-grain cost, and lifts trade", networkExtentWord(n->Greer.Harbors));
    if (!n->IsCoastal) {
        harborName = "Public granaries and markets";
        harborNote = sfmt("%s; enlarges granaries, eases import cost, and lifts town trade", networkExtentWord(n->Greer.Harbors));
    }
    Str aqNote = sfmt("%s (%.0f%% of urban need); %s", networkExtentWord(n->Greer.Aqueducts), cov * 100, aqHealth);
    if (n->UrbanFree <= 350.0) {
        aqNote = sfmt("%s; %s", networkExtentWord(n->Greer.Aqueducts), aqHealth);
    }
    WorkCommissionQuote qRoads;
    WorkCommissionQuote qCanals;
    WorkCommissionQuote qAqueducts;
    WorkCommissionQuote qHarbors;
    bool qOk;
    QuoteCommissionPublicWork(n, world, "roads", &qRoads, &qOk);
    QuoteCommissionPublicWork(n, world, "canals", &qCanals, &qOk);
    QuoteCommissionPublicWork(n, world, "aqueducts", &qAqueducts, &qOk);
    QuoteCommissionPublicWork(n, world, "harbors", &qHarbors, &qOk);
    {
        WorksNetworkItem item;
        item.ID = "roads";
        item.Name = "Paved roads and bridges";
        item.Extent = RoundTo(n->Greer.Roads, 1);
        item.Note = sfmt("%s; speeds rural taxes, coinage, and overland traffic", networkExtentWord(n->Greer.Roads));
        item.CommissionCost = qRoads.CostText;
        r.Networks.push(item);
    }
    {
        WorksNetworkItem item;
        item.ID = "canals";
        item.Name = "Irrigation canals and dikes";
        item.Extent = RoundTo(n->Greer.Canals, 1);
        item.Note = canalNote;
        item.CommissionCost = qCanals.CostText;
        r.Networks.push(item);
    }
    {
        WorksNetworkItem item;
        item.ID = "aqueducts";
        item.Name = "Aqueducts, cisterns and sewers";
        item.Extent = RoundTo(n->Greer.Aqueducts, 1);
        item.Note = aqNote;
        item.CommissionCost = qAqueducts.CostText;
        r.Networks.push(item);
    }
    {
        WorksNetworkItem item;
        item.ID = "harbors";
        item.Name = harborName;
        item.Extent = RoundTo(n->Greer.Harbors, 1);
        item.Note = harborNote;
        item.CommissionCost = qHarbors.CostText;
        r.Networks.push(item);
    }
    r.Breakdown = sfmt(
        "Our roads are %s, our irrigation canals %s, our aqueducts and sewers %s (%s), and our %s %s.",
        networkExtentWord(n->Greer.Roads),
        networkExtentWord(n->Greer.Canals),
        networkExtentWord(n->Greer.Aqueducts),
        aqHealth,
        slower(harborName),
        networkExtentWord(n->Greer.Harbors));

    // One-line highlight: only mention what a human steward would actually flag to the ruler.
    GrainBalance gb = EstimateGrainBalance(n, world, 1.0, -1.0);
    if (n->UrbanFree > 350.0 && cov < 0.55) {
        r.Highlight = "Crowded quarters are outgrowing our aqueducts and sewers; squalor invites pestilence.";
    } else if (n->GrainStores >= n->GranaryCapacity() * 0.90 && gb.Net >= 15.0) {
        r.Highlight = "Public granaries are nearly full; sell excess grain, trade with grain-hungry realms, rest the fields, or charter towns and workshops to move labor out of farming.";
    } else if (n->Greer.Canals >= 14.0 && world != 0 && seq(world->ClimatePhase, "Arid Drift")) {
        r.Highlight = "Our irrigation canals and dikes are cushioning the dry years.";
    } else if (n->Greer.Aqueducts >= 14.0 && m < safeMargin) {
        r.Highlight = "Our aqueducts guard the city against pestilence, though they claim a heavy share of upkeep.";
    } else if (!seq(n->Policy.WorksFocus, "") && !seq(n->Policy.WorksFocus, "balanced")) {
        SMap<Str, 4> focusNames;
        focusNames.set("roads", "paved roads and bridges");
        focusNames.set("canals", "irrigation canals and dikes");
        focusNames.set("aqueducts", "aqueducts and sewers");
        focusNames.set("harbors", slower(harborName));
        if (focusNames.has(n->Policy.WorksFocus)) {
            Str fn = focusNames.get(n->Policy.WorksFocus);
            r.Highlight = sfmt("Public works are directed chiefly toward %s.", fn);
        }
    }

    // How they stand and which way they are going.
    Str size = "modest";
    if (n->Greer.Capital >= 85) {
        size = "vast";
    } else if (n->Greer.Capital >= 65) {
        size = "extensive";
    } else if (n->Greer.Capital >= 45) {
        size = "moderate";
    }
    r.State = sfmt("Our public works are %s", size);
    real was = n->Greer.LastCapital;
    if (was > 0) {
        real change = n->Greer.Capital - was;
        if (change <= -4) {
            r.State = scat(r.State, ", having suffered heavy decay last year");
        } else if (change <= -0.5) {
            r.State = scat(r.State, ", having lost ground last year");
        } else if (change >= 0.5) {
            r.State = scat(r.State, ", having grown over the past year");
        } else {
            r.State = scat(r.State, ", standing much as they did a year ago");
        }
    }
    if (m < 0) {
        r.Tone = "bad";
        r.State = scat(r.State, ". Their upkeep now consumes more than the realm produces, leaving neglected works to crumble into ruin.");
    } else if (m < safeMargin) {
        r.Tone = "warn";
        r.State = scat(r.State, ". Revenues barely suffice to maintain them; a single lean harvest would leave repairs undone.");
    } else if (m < 0.40) {
        r.State = scat(r.State, ". Their upkeep is met with a comfortable margin to spare.");
    } else {
        r.State = scat(r.State, ". Their upkeep is easily borne by the realm.");
    }

    if (nation->RepairFund > 0) {
        r.State = scat(r.State, " Emergency repairs have been funded for this year only.");
    }

    // What weighs on them.
    r.Weighs = sfmt("The greater part of our upkeep goes to roads, canals, and public halls; the army, fleet, and walls claim %s of the whole.", ReportOnWorks_part(bd, bd.MaintMilitary));
    if (n->Greer.Aqueducts >= 14.0 || (n->Greer.Capital > 12.0 && n->Greer.Aqueducts * 0.96 >= (n->Greer.Capital - n->Greer.Aqueducts) * 0.70 * 0.32)) {
        r.Weighs = scat(r.Weighs, " Our aqueducts and sewers claim a heavy share of upkeep, though they guard the city against pestilence.");
    }
    if (bd.MaintComplexity >= bd.Maintenance * 0.06) {
        r.Weighs = scat(r.Weighs, " So wide has the fabric of the state grown that its administration has become a burden in itself.");
    }
    if (bd.MaintPopStrain >= bd.Maintenance * 0.04) {
        r.Weighs = scat(r.Weighs, " A swelling population wears heavily upon our roads, waterworks, and civic halls.");
    }
    if (bd.DepletionOverheadPct >= 4) {
        Str scarce = "ore";
        if (n->Greer.Forests < 55) {
            scarce = "timber";
        }
        r.Weighs = scat(r.Weighs, sfmt(" Scarcity of %s makes every repair dearer.", scarce));
    }

    if (m < safeMargin) { // with plenty to spare there is nothing to advise
        r.Help = worksHelp(world, n, bd);
    }
    r.stanceHints(world, n, m, bd.Surplus);

    real points;
    real coin;
    real timber;
    quoteRepairs(n, world, &points, &coin, &timber);
    r.RepairCoin = coin;
    if (m >= safeMargin) {
        r.RepairNote = "Unnecessary while ordinary output covers upkeep.";
    } else if (bd.Surplus >= 0) {
        r.RepairNote = "Provides a safeguard against a poor harvest for this year only.";
    } else if (bd.Surplus + points >= 0) {
        r.RepairNote = "Covers this year's deficit from the treasury, though next year's burden remains.";
    } else {
        r.RepairNote = "Offsets part of this year's deficit, slowing the decay.";
    }
    return r;
}

// worksHelp_add is the closure `add` of worksHelp: it tries a remedy on a copy of the realm and
// records what it would be worth.
// slow remedies count for half, so that those which act at once come before them.
LOCAL void worksHelp_add(List<WorksHelp> *all, WorldState *world, Nation *n, const GreerBreakdown &now, Str text, bool slow, void (*change)(Nation *n)) {
    // Save and restore only the four fields that the remedy functions touch instead of copying
    // the entire Nation struct onto the stack.
    GreerState savedGreer = n->Greer;
    real savedStability = n->Stability;
    Int savedCivic = n->Tech.Civic;
    Int savedTroops = n->StandingTroops;
    change(n);
    real gain = EstimateGreerBreakdown(n, world, 1.0, -1.0).Surplus - now.Surplus;
    n->Greer = savedGreer;
    n->Stability = savedStability;
    n->Tech.Civic = savedCivic;
    n->StandingTroops = savedTroops;
    WorksHelp h;
    h.Text = text;
    h.gain = rankGain(gain, slow);
    h.Size = sizeWord(gain / fmax2(1.0, now.Maintenance));
    all->push(h);
}

// worksHelp_addGain is the closure `addGain` of worksHelp.
LOCAL void worksHelp_addGain(List<WorksHelp> *all, const GreerBreakdown &now, Str text, real gain) {
    WorksHelp h;
    h.Text = text;
    h.gain = gain;
    h.Size = sizeWord(gain / fmax2(1.0, now.Maintenance));
    all->push(h);
}

// The remedies worksHelp tries (its func(c *Nation) literals), in the order it tries them.
LOCAL void worksHelp_letGo(Nation *c) {
    for (int i = 0; i < 2; i++) {
        real change = worksChange(c->Greer, "retrench", 0, 1);
        applyWorksChange(&c->Greer, c->ID, c->Policy.WorksFocus, change);
    }
}
LOCAL void worksHelp_quiet(Nation *c) { c->Stability += 8; }
LOCAL void worksHelp_soil(Nation *c) { c->Greer.SoilFertility += 8; }
LOCAL void worksHelp_forests(Nation *c) { c->Greer.Forests += 8; }
LOCAL void worksHelp_civic(Nation *c) { c->Tech.Civic++; }
LOCAL void worksHelp_army(Nation *c) { c->StandingTroops -= 1000; }

// worksHelp_less orders remedies by gain, greatest first (Go: cmp.Compare(b.gain, a.gain) < 0,
// in which a NaN counts as less than any number).
LOCAL bool worksHelp_less(const WorksHelp &a, const WorksHelp &b) {
    if (b.gain < a.gain) {
        return true;
    }
    return goIsNaN(b.gain) && !goIsNaN(a.gain);
}

// worksHelp works out what each remedy open to the realm would be worth, and keeps the best three.
List<WorksHelp> worksHelp(WorldState *world, Nation *n, GreerBreakdown now) {
    List<WorksHelp> all;

    if (!seq(n->Policy.CapitalStance, "retrench")) {
        worksHelp_add(&all, world, n, now, "Letting some works go. Abandoning lesser roads and buildings steadily lightens our yearly burden.", false, worksHelp_letGo);
    }
    real outMult = now.OutTrade; // what our present pacts bring, for judging one more
    Int partners = world->TradePartnersOf(n->ID).len();
    if (partners > 0) {
        outMult /= (real)partners;
    } else {
        outMult = (2.6 + n->Monetization * 3.0) * n->CoinPurity * 0.9;
    }
    StrList neighbors = OrderedNeighbors(n->ID);
    for (int i = 0; i < neighbors.len(); i++) {
        Str id = neighbors[i];
        Nation *o = world->Nations.get(id);
        if (o != 0 && o->Alive && !world->AtWar(n->ID, id) && !world->HasTradePact(n->ID, id)) {
            worksHelp_addGain(&all, now, "Concluding another trade pact with a neighboring power.", outMult);
            break;
        }
    }
    StrList enemies = world->EnemiesOf(n->ID);
    if (enemies.len() > 0) {
        real disruption;
        Int deployedTroops;
        computeWarDisruption(n, world, &disruption, &deployedTroops);
        real without = fmax2(0.0, disruption - 0.045);
        real gain = EstimateGreerBreakdown(n, world, 1.0, without).Surplus - now.Surplus;
        StrList names;
        names.resize(enemies.len());
        for (int i = 0; i < enemies.len(); i++) {
            Str e = enemies[i];
            names[i] = world->Nations.get(e)->ShortName;
        }
        worksHelp_addGain(&all, now, sfmt("Making peace with %s. War disrupts field and workshop alike.", sjoin(names, " or ")), gain);
    }
    if (n->Stability < 60) {
        worksHelp_add(&all, world, n, now, "Restoring civic quiet. Lower taxes or a public festival would steady labor across town and countryside.", false, worksHelp_quiet);
    }
    if (n->Greer.SoilFertility < 75) {
        worksHelp_add(&all, world, n, now, "Restoring tired soil. Irrigation works or fallow rotation will replenish the fields.", true, worksHelp_soil);
    }
    if (n->Greer.Forests < 55) {
        worksHelp_add(&all, world, n, now, "Replenishing the woodlands for timber. Pausing new construction and resting the land let the forests recover.", true, worksHelp_forests);
    }
    if (n->Tech.Civic < 5 && !seq(n->Tech.Focus, "civic")) {
        worksHelp_add(&all, world, n, now, "Advancing civic and fiscal scholarship, which renders public administration thriftier.", true, worksHelp_civic);
    }
    if (n->StandingTroops >= 2000) {
        worksHelp_add(&all, world, n, now, "Keeping a smaller army by disbanding a thousand soldiers.", false, worksHelp_army);
    }

    // slices.DeleteFunc(all, h.Size == ""): keep the others, in order.
    int kept = 0;
    for (int i = 0; i < all.len(); i++) {
        if (seq(all[i].Size, "")) {
            continue;
        }
        all[kept] = all[i];
        kept++;
    }
    all.n = kept;
    sortStable(all.p, all.len(), worksHelp_less);
    return all.slice(0, (int)imin(3, all.len()));
}

real rankGain(real gain, bool slow) {
    if (slow) {
        return gain / 2;
    }
    return gain;
}

Str sizeWord(real share) {
    if (share >= 0.075) {
        return "a great deal";
    } else if (share >= 0.03) {
        return "a fair amount";
    } else if (share >= 0.006) {
        return "a little";
    }
    return "";
}

// stanceHints_last is the closure `last` of stanceHints.
LOCAL real stanceHints_last(const List<real> &ms) { return ms[ms.len() - 1]; }

// stanceHints says what to expect of each policy on public works, looking a few years ahead.
void WorksReport::stanceHints(WorldState *world, Nation *n, real now, real surplus) {
    const Int years = 4;

    {
        real ahead = stanceHints_last(projectMargins(n, world, "expand", years));
        if (surplus <= 3.0) {
            Stances.set("expand", "The realm has no surplus with which to build.");
        } else if (ahead < thinMargin) {
            Stances.set("expand", "New works would soon outrun our means to maintain them.");
        } else if (ahead < 0.30) {
            Stances.set("expand", "The realm can bear modest new construction, though little more.");
        } else {
            Stances.set("expand", "Our surplus can sustain new construction for years to come.");
        }
    }

    {
        real ahead = stanceHints_last(projectMargins(n, world, "maintain", years));
        if (now < 0) {
            Stances.set("maintain", "Existing works will continue to fall into decay.");
        } else if (ahead < 0) {
            Stances.set("maintain", "Upkeep will outstrip our output within a few years.");
        } else if (ahead < safeMargin) {
            Stances.set("maintain", "Adequate in fair years, though vulnerable to a poor harvest.");
        } else {
            Stances.set("maintain", "Well within the realm's means to sustain.");
        }
    }

    Str hint = "Retrenchment would lighten the burden, though not enough on its own to restore safety soon.";
    List<real> ms = projectMargins(n, world, "retrench", years);
    for (int i = 0; i < ms.len(); i++) {
        real m = ms[i];
        if (m >= safeMargin) {
            hint = sfmt("Upkeep would return to a safe margin in roughly %ld %s.", (long)(i + 1), Pluralize(i + 1, "year", "years"));
            break;
        }
    }
    if (now >= safeMargin) {
        hint = "Unnecessary while upkeep is well covered.";
    }
    Stances.set("retrench", hint);
}
