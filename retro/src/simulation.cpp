// simulation.cpp - translation of internal/game/simulation.go.
#include "api.h"

// YearSummary captures everything that happened during one simulated year. (types.h)

// MilitiaPromptFn asks the player how many emergency home-defense militia to raise (0 = decline)
// when an invading army threatens a border province or the capital. (types.h)

// SimulateOptions configures interactive callbacks for SimulateYear. (types.h)

// PORT-NOTE: slices.Contains(world.TurnActionsUsed, key). A FixedVec<Str, N> has no text search,
// so this helper loops with seq.
bool simTurnActionUsed(WorldState *world, Str key) {
    for (int i = 0; i < world->TurnActionsUsed.len(); i++) {
        if (seq(world->TurnActionsUsed[i], key)) {
            return true;
        }
    }
    return false;
}

// ---------------------------------------------------------------------------
// Player Capital Actions
// ---------------------------------------------------------------------------

OkMsg RecruitTroops(Nation *nation, Int amount) {
    const MilitaryDoctrine &doc = Doctrines(nation->DoctrineID);
    Int maxPool = nation->MaxLevyPool(doc);
    if (amount <= 0) {
        return OkMsg(false, "The number of recruits must be greater than zero.");
    }
    if (amount > maxPool - nation->StandingTroops) {
        return OkMsg(false, sfmt("Cannot exceed our levy and mercenary ceiling of %s soldiers.", FormatComma(maxPool)));
    }
    Str term = nation->ServiceTerm;
    if (!seq(term, "short_term") && !seq(term, "career")) {
        term = DefaultServiceTerm(nation->DoctrineID);
        nation->ServiceTerm = keep(term);
    }
    real costCoin = 0;
    real costGrain = 0;
    nation->QuoteRecruitCost(amount, term, &costCoin, &costGrain);
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.0f %s (have %.0f).", costCoin, nation->CurrencyName, nation->Treasury));
    }
    if (nation->GrainStores < costGrain) {
        return OkMsg(false, sfmt("Need %.1fk grain to equip and ration recruits.", costGrain));
    }
    OkMsg popRes = nation->DrawCiviliansForTroops(amount);
    bool okPop = popRes.ok;
    Str popMsg = popRes.msg;
    if (!okPop) {
        return OkMsg(false, popMsg);
    }
    nation->Treasury -= costCoin;
    nation->GrainStores -= costGrain;
    nation->StandingTroops += amount;
    nation->AddTroopsToCohorts(amount, term, 0);
    if (seq(term, "short_term")) {
        nation->ShortTermRaisedThisYear += amount;
    }
    nation->ArmyTraining = Clamp(nation->ArmyTraining - ((real)amount / (real)imax(1, nation->StandingTroops)) * 8.0, 25.0, 100.0);
    Str termLbl = "4-year short-term";
    if (seq(term, "career")) {
        termLbl = "25-year career";
    }
    return OkMsg(true, sfmt("Levied %s %s soldiers from the free citizenry (-%.1fk civilians) at a cost of %.0f %s and %.1fk grain.",
                            FormatComma(amount), termLbl, (real)amount / 1000.0, costCoin, nation->CurrencyName, costGrain));
}

OkMsg DisbandTroops(Nation *nation, WorldState *world, Int amount) {
    Int deployed = 0;
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (seq(c->AttackerID, nation->ID)) {
            deployed += c->TroopsCommitted;
        }
    }
    deployed += world->TroopsOnRoadHome(nation->ID);
    if (amount <= 0 || nation->StandingTroops - amount < deployed) {
        return OkMsg(false, sfmt("Must retain at least %s soldiers to cover forces now on campaign.", FormatComma(deployed)));
    }
    nation->ReconcileTroopCohorts();
    nation->RemoveTroopsForDisband(amount);
    nation->StandingTroops -= amount;
    nation->ReturnSoldiersToCivilians(amount);
    return OkMsg(true, sfmt("Disbanded %s soldiers to their homes (+%.1fk farmers and townsfolk), easing yearly upkeep.",
                            FormatComma(amount), (real)amount / 1000.0));
}

OkMsg SetServiceTerm(Nation *nation, WorldState *world, Str term) {
    if (!seq(term, "short_term") && !seq(term, "career")) {
        return OkMsg(false, "Invalid service term (must be 'short_term' or 'career').");
    }
    if (seq(nation->ServiceTerm, term)) {
        return OkMsg(false, "Your realm already recruits under that service term.");
    }
    if (world != 0 && simTurnActionUsed(world, "service_term")) {
        return OkMsg(false, "You have already changed your military service edict this year.");
    }
    nation->ServiceTerm = keep(term);
    if (world != 0) {
        world->TurnActionsUsed.push("service_term");
    }
    if (seq(term, "career")) {
        return OkMsg(true, "Enacted 25-year Career Service: recruits cost more to equip and maintain year-round, yet harden into seasoned veterans.");
    }
    return OkMsg(true, "Enacted 4-year Short-Term Service: citizen levies muster cheaply in modest numbers and return to their farms after four years.");
}

// RaiseMilitia mobilizes an emergency 1-year home-defense militia from free civilians when defending
// against a border conquest ("conquer_border") or capital siege ("besiege_capital").
OkMsg RaiseMilitia(Nation *nation, WorldState *world, Str objective, Int amount) {
    (void)world;
    if (!isMilitiaEligibleObjective(objective)) {
        return OkMsg(false, "Home militia can only be raised to defend against a province conquest or capital attack.");
    }
    if (nation->MilitiaRaisedThisYear) {
        return OkMsg(false, "Home militia has already been called out this year (surviving militiamen stand down at year's end).");
    }
    MilitiaCapability cap = nation->EstimateMilitiaCapability(objective);
    if (cap.MaxTroops < 200) {
        return OkMsg(false, "Insufficient free local population to raise a viable home-defense militia.");
    }
    if (amount <= 0 || amount > cap.MaxTroops) {
        return OkMsg(false, sfmt("Can raise between 200 and %s militia (%s).", FormatComma(cap.MaxTroops), cap.Summary));
    }
    if (amount < 200) {
        return OkMsg(false, "Minimum militia call-up is 200 citizens.");
    }
    OkMsg popRes = nation->DrawCiviliansForTroops(amount);
    bool okPop = popRes.ok;
    Str popMsg = popRes.msg;
    if (!okPop) {
        return OkMsg(false, popMsg);
    }
    real rationGrain = fmin2(nation->GrainStores, RoundTo(((real)amount / 1000.0) * 1.2, 1));
    nation->GrainStores = fmax2(0.0, nation->GrainStores - rationGrain);
    nation->MilitiaTroops = amount;
    nation->MilitiaInitialThisYear = amount;
    nation->MilitiaRaisedThisYear = true;
    return OkMsg(true, sfmt(
                           "MILITIA CALLED OUT! %s raised %s home-defense militia (-%.1fk civilians, Train %.0f, Eff %.0f%%; active for this year only).",
                           nation->ShortName, FormatComma(amount), (real)amount / 1000.0, cap.Training, cap.Effectiveness * 100.0));
}

// StandDownMilitia returns surviving emergency militia back to civilian life at year's end.
void StandDownMilitia(Nation *nation, Int *out1, Str *out2) {
    Int returned = nation->MilitiaTroops;
    bool wasRaised = nation->MilitiaRaisedThisYear || nation->MilitiaInitialThisYear > 0;
    if (returned > 0) {
        nation->ReturnSoldiersToCivilians(returned);
    }
    nation->MilitiaTroops = 0;
    nation->MilitiaInitialThisYear = 0;
    nation->MilitiaRaisedThisYear = false;
    if (returned > 0) {
        *out1 = returned;
        *out2 = sfmt(
            "Home militia stood down at year's end: %s surviving citizens returned to their farms and workshops.",
            FormatComma(returned));
        return;
    }
    if (wasRaised) {
        *out1 = 0;
        *out2 = "The emergency militia called out this year perished to the last man in defense of the homeland.";
        return;
    }
    *out1 = 0;
    *out2 = "";
}

// ShouldAIRaiseMilitia decides how many emergency militia an AI defender calls up against a major invasion.
Int ShouldAIRaiseMilitia(WorldState *world, Nation *dfn, Campaign *camp, BattleEvent ev) {
    (void)world;
    if (dfn == 0 || !dfn->Alive || dfn->MilitiaRaisedThisYear || !isMilitiaEligibleObjective(camp->Objective)) {
        return 0;
    }
    MilitiaCapability cap = dfn->EstimateMilitiaCapability(camp->Objective);
    if (cap.MaxTroops < 400) {
        return 0;
    }
    // Raise militia if defending the capital against a serious force or outnumbered on a border conquest
    bool threatenedCapital = seq(camp->Objective, "besiege_capital") && (real)ev.AttackerTroops >= (real)imax(1, ev.DefenderTroops) * 0.70;
    bool outnumberedBorder = seq(camp->Objective, "conquer_border") && (real)ev.AttackerTroops >= (real)imax(1, ev.DefenderTroops) * 0.95;
    if (!threatenedCapital && !outnumberedBorder) {
        return 0;
    }
    // Size the call-up to the gap (scaled up for frontier/capital defense, modest for weak militias)
    Int gap = imax(600, realToInt((real)ev.AttackerTroops * 1.35) - ev.DefenderTroops);
    if (seq(camp->Objective, "besiege_capital")) {
        gap = imax(gap, realToInt((real)cap.MaxTroops * 0.85));
    }
    Int want = imin(cap.MaxTroops, imax(400, gap));
    // Non-frontier realms with poor militia effectiveness hold back a bit on routine border fights
    if (!seq(dfn->DoctrineID, "frontier") && seq(camp->Objective, "conquer_border") && ev.DefenderTroops >= 1500) {
        want = imin(want, realToInt((real)cap.MaxTroops * 0.75));
    }
    if (want < 400) {
        return 0;
    }
    return want;
}

OkMsg EnslavePrisonersAction(WorldState *world, Str nationID) {
    Nation *nation = world->Nations.get(nationID);
    if (nation == 0) {
        return OkMsg(false, "Nation not found.");
    }
    Int heldMil = 0;
    real heldCiv = 0;
    nation->HeldPrisonerCounts(&heldMil, &heldCiv);
    if (heldMil == 0 && heldCiv <= 0.01) {
        return OkMsg(false, "You hold no prisoners in camps to convert into slaves.");
    }
    Int mil = 0;
    real civK = 0;
    world->EnslaveHeldPrisoners(nationID, &mil, &civK);
    StrList parts;
    if (mil > 0) {
        parts.push(sfmt("%s captured soldiers", FormatComma(mil)));
    }
    if (civK > 0.01) {
        parts.push(sfmt("%.1fk captured civilians", civK));
    }
    return OkMsg(true, sfmt(
                           "Converted %s into foreign slaves (prisoner camp upkeep ended; Slaves now %.1fk [%.0f%%], Slave Unrest %.0f; restive for %ld years, must serve %ld years before manumission).",
                           sjoin(parts, " and "), nation->Slaves, nation->SlaveRatio() * 100.0, nation->SlaveUnrest, ForeignSlaveRestYears, MinSlaveManumitYears));
}

OkMsg FreeEligiblePrisonersAction(WorldState *world, Str nationID) {
    Nation *nation = world->Nations.get(nationID);
    if (nation == 0) {
        return OkMsg(false, "Nation not found.");
    }
    Int eligMil = 0;
    real eligCiv = 0;
    nation->EligiblePrisonerCounts(&eligMil, &eligCiv);
    if (eligMil == 0 && eligCiv <= 0.01) {
        Int heldMil = 0;
        real heldCiv = 0;
        nation->HeldPrisonerCounts(&heldMil, &heldCiv);
        if (heldMil > 0 || heldCiv > 0.01) {
            return OkMsg(false, sfmt("None of your held prisoners have completed the required %ld years of detention; captives cannot be immediately admitted to the citizenry.", MinPrisonerFreeYears));
        }
        return OkMsg(false, "You hold no prisoners to free.");
    }
    Int mil = 0;
    real civK = 0;
    real stabHit = 0;
    world->FreeEligiblePrisoners(nationID, &mil, &civK, &stabHit);
    real freedK = RoundTo((real)mil / 1000.0 + civK, 2);
    return OkMsg(true, sfmt(
                           "Freed and resettled %.2fk long-held prisoners among the citizenry (+%.2fk farmers and townsfolk; assimilation friction -%.1f Stability, now %.0f).",
                           freedK, freedK, stabHit, nation->Stability));
}

OkMsg ManumitForeignSlavesAction(WorldState *world, Str nationID) {
    Nation *nation = world->Nations.get(nationID);
    if (nation == 0) {
        return OkMsg(false, "Nation not found.");
    }
    if (!seq(nation->Policy.SlaveryPolicy, "restrict_manumit")) {
        return OkMsg(false, "Change Slavery Policy to 'Restrict & Manumit' first before freeing foreign slaves into citizens.");
    }
    real totalF = 0;
    real restiveF = 0; // Go: _ (the second result is not used)
    real eligF = 0;
    nation->ForeignSlaveCounts(&totalF, &restiveF, &eligF);
    if (eligF <= 0.01) {
        if (totalF > 0.01) {
            return OkMsg(false, sfmt("None of your %.1fk foreign slaves have served the required %ld years in bondage; captives cannot be immediately admitted to the citizenry.", totalF, MinSlaveManumitYears));
        }
        return OkMsg(false, "You have no foreign slaves eligible for manumission.");
    }
    real freedK = 0;
    real stabHit = 0;
    world->ManumitEligibleForeignSlaves(nationID, 1.0, &freedK, &stabHit);
    return OkMsg(true, sfmt(
                           "Manumitted %.2fk long-held foreign slaves into free citizens (Slaves now %.1fk; assimilation friction -%.1f Stability, now %.0f).",
                           freedK, nation->Slaves, stabHit, nation->Stability));
}

// GrainPrice is what a thousand measures of imported grain cost a realm: less with two trade partners
// or more, less with strong harbors and market halls, and more when its coin is debased.
real GrainPrice(Nation *nation, WorldState *world) {
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    real basePrice = 1.6;
    if (world->TradePartnersOf(nation->ID).len() >= 2) {
        basePrice = 1.4;
    }
    real harborDisc = 1.0 - fmin2(0.15, g.Harbors * 0.005);
    real sev = 0;
    Str blockaderID = ""; // Go: _
    NavalBlockadeSeverity(nation, world, &sev, &blockaderID);
    return ((basePrice * harborDisc) / fmax2(0.55, nation->CoinPurity)) * (1.0 + sev * 1.10);
}

OkMsg BuyGrain(Nation *nation, WorldState *world, real amountK) {
    StrList partners = world->TradePartnersOf(nation->ID);
    if (!nation->IsCoastal && partners.len() == 0) {
        return OkMsg(false, "No coastal ports or trade pacts available to import grain.");
    }
    if (!(amountK > 0)) { // also refuses NaN, which the terminal would read from "nan"
        return OkMsg(false, "Grain amount must be positive.");
    }
    bool isPlayer = world != 0 && seq(nation->ID, world->PlayerID);
    real sev = 0;
    Str blockaderID = "";
    NavalBlockadeSeverity(nation, world, &sev, &blockaderID);
    bool tightIslandBlockade = nation->IsIsland && sev >= 0.55;
    if (tightIslandBlockade) {
        Str bName = "enemy warships";
        if (world != 0 && world->Nations.get(blockaderID) != 0) {
            bName = scat(world->Nations.get(blockaderID)->ShortName, "'s warships");
        }
        if (amountK > 25.0) {
            return OkMsg(false, sfmt(
                                    "Under tight naval blockade by %s (%.0f%%), blockade-runners can slip at most 25k grain past the patrols at once.",
                                    bName, sev * 100.0));
        }
        if (isPlayer && simTurnActionUsed(world, "blockade_grain")) {
            return OkMsg(false, sfmt(
                                    "Blockade-runners have already slipped one grain cargo past %s this year; no second convoy can get through.",
                                    bName));
        }
    }
    real room = fmax2(0.0, nation->GranaryCapacity() - nation->GrainStores);
    if (room < 1.0) {
        return OkMsg(false, sfmt("Granaries are already full (%.0f/%.0fk).", nation->GrainStores, nation->GranaryCapacity()));
    }
    real buyAmt = fmin2(amountK, room);
    real pricePerK = GrainPrice(nation, world);
    real cost = RoundTo(buyAmt * pricePerK, 1);
    if (nation->Treasury < cost) {
        return OkMsg(false, sfmt(
                                "Need %.0f %s to buy %.0fk grain (at %.2f/k; have %.0f).",
                                cost, nation->CurrencyName, buyAmt, pricePerK, nation->Treasury));
    }
    nation->Treasury -= cost;
    nation->GrainStores += buyAmt;
    if (tightIslandBlockade && isPlayer) {
        world->TurnActionsUsed.push("blockade_grain");
    }
    return OkMsg(true, sfmt(
                           "Imported %.0fk grain for %.0f %s (granaries now %.0f/%.0fk).",
                           buyAmt, cost, nation->CurrencyName, nation->GrainStores, nation->GranaryCapacity()));
}

// grainMarketDepth returns the annual volume (in k grain) a realm's accessible markets can absorb
// before grain prices slump sharply.
real grainMarketDepth(Nation *nation, WorldState *world) {
    if (nation == 0) {
        return 45.0;
    }
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    Int partners = 0;
    if (world != 0) {
        partners = world->TradePartnersOf(nation->ID).len();
    }
    return 45.0 + (real)partners * 25.0 + g.Harbors * 1.5 + g.Roads * 0.8;
}

// baseGrainSellPrice returns the pre-saturation price per 1k grain sold on the open market,
// strictly below GrainPrice to prevent buy-then-sell arbitrage.
real baseGrainSellPrice(Nation *nation, WorldState *world) {
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    Int partners = 0;
    real avgFill = 0;
    Int fillCount = 0;
    if (world != 0) {
        StrList pList = world->TradePartnersOf(nation->ID);
        partners = pList.len();
        for (int i = 0; i < pList.len(); i++) {
            Str pid = pList[i];
            Nation *o = world->Nations.get(pid);
            if (o != 0 && o->Alive) {
                avgFill += Clamp(o->GrainStores / fmax2(1.0, o->GranaryCapacity()), 0.0, 1.0);
                fillCount++;
            }
        }
        if (fillCount == 0) {
            StrList nbs = OrderedNeighbors(nation->ID);
            for (int i = 0; i < nbs.len(); i++) {
                Str nb = nbs[i];
                Nation *o = world->Nations.get(nb);
                if (o != 0 && o->Alive && !world->AtWar(nation->ID, nb)) {
                    avgFill += Clamp(o->GrainStores / fmax2(1.0, o->GranaryCapacity()), 0.0, 1.0);
                    fillCount++;
                }
            }
        }
    }
    real base = 0.78 + fmin2(0.24, (real)partners * 0.08) + fmin2(0.10, g.Harbors * 0.004 + g.Roads * 0.002);
    if (fillCount > 0) {
        real meanFill = avgFill / (real)fillCount;
        // Hungry neighbors lift export prices; glutted neighbors soften them
        base *= Clamp(1.0 + (0.55 - meanFill) * 0.22, 0.88, 1.14);
    }
    real sev = 0.0;
    if (world != 0) {
        Str blockaderID = ""; // Go: _
        NavalBlockadeSeverity(nation, world, &sev, &blockaderID);
    }
    real price = base * (0.70 + 0.30 * nation->CoinPurity) * (1.0 - sev * 0.65);
    if (world != 0) {
        real buyP = GrainPrice(nation, world);
        if (price > buyP * 0.85) {
            price = buyP * 0.85;
        }
    }
    return fmax2(0.20, price);
}

// QuoteGrainSale calculates the exact coin proceeds for selling amountK grain along a smooth,
// path-independent downward-sloping demand curve (so splitting sales yields no extra coin).
void QuoteGrainSale(Nation *nation, WorldState *world, real amountK, real *sellAmt, real *proceeds, real *avgPrice, real *endFactor) {
    if (nation == 0 || !(amountK > 0) || goIsInf(amountK, 0) || nation->GrainStores < 1.0) {
        *sellAmt = 0;
        *proceeds = 0;
        *avgPrice = 0;
        *endFactor = 1.0;
        return;
    }
    *sellAmt = fmin2(amountK, nation->GrainStores);
    real depth = fmax2(10.0, grainMarketDepth(nation, world));
    real base = baseGrainSellPrice(nation, world);

    real q0 = fmax2(0.0, nation->GrainSoldThisYear);
    real q1 = q0 + *sellAmt;
    real qFloor = 3.0 * depth; // marginal factor hits 0.25 floor here

    real integral = 0.0;
    if (q0 < qFloor) {
        real hi = fmin2(q1, qFloor);
        integral += depth * goLog((depth + hi) / (depth + q0));
    }
    if (q1 > qFloor) {
        real lo = fmax2(q0, qFloor);
        integral += 0.25 * (q1 - lo);
    }
    *proceeds = RoundTo(base * integral, 1);
    *avgPrice = RoundTo(*proceeds / *sellAmt, 2);
    *endFactor = fmax2(0.25, 1.0 / (1.0 + q1 / depth));
}

// GrainMarketNote describes whether heavy sales this year have depressed open-market grain prices.
Str GrainMarketNote(Nation *nation, WorldState *world) {
    if (nation == 0 || nation->GrainSoldThisYear <= 0) {
        return "";
    }
    real depth = fmax2(10.0, grainMarketDepth(nation, world));
    real factor = fmax2(0.25, 1.0 / (1.0 + nation->GrainSoldThisYear / depth));
    if (factor < 0.45) {
        return sfmt("After unloading %.0fk grain this year, the market is glutted and prices are steeply depressed.", nation->GrainSoldThisYear);
    } else if (factor < 0.72) {
        return sfmt("Having sold %.0fk grain this year, heavy supply has softened market prices.", nation->GrainSoldThisYear);
    }
    return sfmt("You have sold %.0fk grain so far this year; market prices remain steady.", nation->GrainSoldThisYear);
}

// SellGrain unloads excess grain from the granaries onto the market for coin, depressing prices as volume mounts.
OkMsg SellGrain(Nation *nation, WorldState *world, real amountK) {
    Int partners = 0;
    if (world != 0) {
        partners = world->TradePartnersOf(nation->ID).len();
    }
    if (!nation->IsCoastal && partners == 0) {
        return OkMsg(false, "No coastal ports or trade pacts available to export grain.");
    }
    if (!(amountK > 0) || goIsInf(amountK, 0)) {
        return OkMsg(false, "Grain amount must be positive.");
    }
    if (world != 0) {
        real sev = 0;
        Str blockaderID = "";
        NavalBlockadeSeverity(nation, world, &sev, &blockaderID);
        if (nation->IsIsland && sev >= 0.55) {
            Str bName = "enemy warships";
            if (world->Nations.get(blockaderID) != 0) {
                bName = scat(world->Nations.get(blockaderID)->ShortName, "'s warships");
            }
            return OkMsg(false, sfmt("Under tight naval blockade by %s (%.0f%%), grain transports cannot put to sea to sell surplus cargoes.", bName, sev * 100.0));
        }
    }
    if (nation->GrainStores < 1.0) {
        return OkMsg(false, "Your granaries hold no grain to sell.");
    }
    real sellAmt = 0;
    real proceeds = 0;
    real avgPrice = 0;
    real endFactor = 0;
    QuoteGrainSale(nation, world, amountK, &sellAmt, &proceeds, &avgPrice, &endFactor);
    if (sellAmt < 1.0) {
        return OkMsg(false, "Your granaries hold too little grain to ship.");
    }
    nation->GrainStores = fmax2(0.0, nation->GrainStores - sellAmt);
    nation->Treasury += proceeds;
    nation->GrainSoldThisYear += sellAmt;

    Str glutNote = "";
    if (endFactor < 0.48) {
        glutNote = " Heavy grain shipments have glutted the market and steeply depressed prices for the rest of the year.";
    } else if (endFactor < 0.72) {
        glutNote = " Such volume has softened grain prices on the market for the rest of the year.";
    }
    return OkMsg(true, sfmt(
                           "Sold %.0fk grain on the market for %.0f %s (avg %.2f/k; granaries now %.0f/%.0fk).%s",
                           sellAmt, proceeds, nation->CurrencyName, avgPrice, nation->GrainStores, nation->GranaryCapacity(), glutNote));
}

// BuildGranaries constructs dedicated public storehouses apart from other public works to expand grain capacity.
OkMsg BuildGranaries(Nation *nation, WorldState *world) {
    bool isPlayer = world != 0 && seq(nation->ID, world->PlayerID);
    if (isPlayer && simTurnActionUsed(world, "build_granaries")) {
        return OkMsg(false, "Your builders have already raised new public granaries this year.");
    }
    if (nation->Granaries >= MaxDedicatedGranaries) {
        return OkMsg(false, sfmt("Your realm's public granaries have reached their fullest extent (%ld storehouse complexes).", MaxDedicatedGranaries));
    }
    real coinCost = GranaryBuildCoin;
    real timberCost = GranaryBuildTimber;
    bool importedTimber = false;
    if (nation->Greer.Forests < 14.0 + timberCost) {
        real extraGrain = 0;
        real extraCoin = 0;
        bool hasTimberPartner = false;
        bool hasOrePartner = false;
        TradeEndowmentBonuses(nation, world, &extraGrain, &extraCoin, &hasTimberPartner, &hasOrePartner);
        importedTimber = true;
        if (hasTimberPartner) {
            coinCost += 10.0;
        } else {
            coinCost += 25.0;
        }
        timberCost = 0;
    }
    if (nation->Treasury < coinCost) {
        return OkMsg(false, sfmt("Building public granaries requires %.0f %s (treasury holds %.0f).", coinCost, nation->CurrencyName, nation->Treasury));
    }
    nation->Treasury -= coinCost;
    if (timberCost > 0) {
        nation->Greer.Forests = fmax2(12.0, nation->Greer.Forests - timberCost);
    }
    nation->Granaries++;
    if (isPlayer) {
        world->TurnActionsUsed.push("build_granaries");
    }
    Str costDesc = sfmt("-%.0f %s, -%.1f timber", coinCost, nation->CurrencyName, timberCost);
    if (importedTimber) {
        costDesc = sfmt("-%.0f %s, timber imported", coinCost, nation->CurrencyName);
    }
    return OkMsg(true, sfmt(
                           "Built new public granaries (%s): storage capacity rose by +%.0fk to %.0fk (modest yearly upkeep).",
                           costDesc, GranaryStoragePerComplex, nation->GranaryCapacity()));
}

OkMsg InvestInAgriculture(Nation *nation, WorldState *world) {
    if (world != 0 && simTurnActionUsed(world, "ag_invest")) {
        return OkMsg(false, "You have already funded a farmland & irrigation project this year.");
    }
    if (nation->Greer.SoilFertility >= 110.0 && nation->Smallholders >= nation->UrbanFree) {
        return OkMsg(false, "Your farmlands are already richly cultivated and well-staffed.");
    }
    real costCoin = 50.0;
    real timberCost = 2.0;
    bool importedTimber = false;
    if (nation->Greer.Forests < 14.0 + timberCost) {
        real extraGrain = 0;
        real extraCoin = 0;
        bool hasTimberPartner = false;
        bool hasOrePartner = false;
        TradeEndowmentBonuses(nation, world, &extraGrain, &extraCoin, &hasTimberPartner, &hasOrePartner);
        importedTimber = true;
        if (hasTimberPartner) {
            costCoin += 12.0;
        } else {
            costCoin += 30.0;
        }
        timberCost = 0;
    }
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.0f %s for irrigation, plows, and land reclamation.", costCoin, nation->CurrencyName));
    }

    nation->Treasury -= costCoin;
    if (timberCost > 0) {
        nation->Greer.Forests = fmax2(12.0, nation->Greer.Forests - timberCost);
    }
    nation->Greer.SoilFertility = Clamp(nation->Greer.SoilFertility + 6.0, 15.0, 120.0);
    nation->Greer.VirginLand = Clamp(nation->Greer.VirginLand + 3.0, 0.0, 100.0);
    nation->Greer.SyncWorks(nation->ID);
    nation->Greer.AdjustWork("canals", 1.0);

    Str resettledMsg = "";
    if (nation->UrbanFree > nation->Smallholders) {
        real settled = fmin2(40.0, (nation->UrbanFree - nation->Smallholders) * 0.18);
        if (settled >= 0.5) {
            nation->UrbanFree -= settled;
            nation->Smallholders += settled;
            resettledMsg = sfmt(", resettling %.1fk urban families upon new smallholdings", settled);
        }
    }

    if (world != 0) {
        world->TurnActionsUsed.push("ag_invest");
    }
    Str timberDesc = sfmt("-%.1f forests", timberCost);
    if (importedTimber) {
        timberDesc = "timber imported";
    }
    return OkMsg(true, sfmt(
                           "Cut irrigation channels and terraced hillside plots (-%.0f %s, %s): soil fertility rose to %.0f/120%s.",
                           costCoin, nation->CurrencyName, timberDesc, nation->Greer.SoilFertility, resettledMsg));
}

OkMsg HoldCivicFestival(Nation *nation, WorldState *world) {
    if (world != 0 && simTurnActionUsed(world, "festival")) {
        return OkMsg(false, "You have already held public festivals and debt relief this year.");
    }
    real costCoin = 55.0;
    real costGrain = 12.0;
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.0f %s for public festivals and relief.", costCoin, nation->CurrencyName));
    }
    if (nation->GrainStores < costGrain) {
        return OkMsg(false, sfmt("Need %.0fk grain for civic distributions (have %.0fk).", costGrain, nation->GrainStores));
    }
    nation->Treasury -= costCoin;
    nation->GrainStores -= costGrain;
    nation->Stability = Clamp(nation->Stability + 8.0, 0.0, 100.0);
    nation->SlaveUnrest = Clamp(nation->SlaveUnrest - 4.0, 0.0, 100.0);
    nation->Prestige = Clamp(nation->Prestige + 1.5, 0.0, 100.0);
    if (world != 0) {
        world->TurnActionsUsed.push("festival");
    }
    return OkMsg(true, sfmt(
                           "Held public games and grain distributions (-%.0f %s, -%.0fk grain): Stability rose to %.0f and Slave Unrest eased to %.0f.",
                           costCoin, nation->CurrencyName, costGrain, nation->Stability, nation->SlaveUnrest));
}

// PORT-NOTE: Go's variadic `world ...*WorldState` is the defaulted last parameter (0 when the
// caller gives none); see api.h.
OkMsg BuildWarships(Nation *nation, Int count, WorldState *world) {
    if (!nation->IsCoastal) {
        return OkMsg(false, "Landlocked realms cannot construct a war fleet.");
    }
    if (count <= 0) {
        return OkMsg(false, "Ship count must be positive.");
    }
    WorldState *w = 0;
    if (world != 0) {
        w = world;
    }
    real extraGrain = 0;
    real extraCoin = 0;
    bool hasTimberPartner = false;
    bool hasOrePartner = false;
    TradeEndowmentBonuses(nation, w, &extraGrain, &extraCoin, &hasTimberPartner, &hasOrePartner);
    real costCoin = (real)count * 16.0;
    real timberCost = (real)count * 0.55;
    real minForests = 16.0;
    if (hasTimberPartner) {
        timberCost *= 0.75;
        minForests = 13.0;
    }
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.0f %s to build %ld %s.", costCoin, nation->CurrencyName, count, Pluralize(count, "warship", "warships")));
    }
    if (nation->Greer.Forests < minForests + timberCost) {
        return OkMsg(false, "Your forests are too depleted to fell enough ship timber!");
    }
    nation->Treasury -= costCoin;
    nation->Greer.Forests = fmax2(12.0, nation->Greer.Forests - timberCost);
    nation->Fleet += count;
    return OkMsg(true, sfmt("Laid down and launched %ld %s (-%.0f %s, -%.1f forests).", count, Pluralize(count, "warship", "warships"), costCoin, nation->CurrencyName, timberCost));
}

OkMsg StrengthenFortifications(Nation *nation, WorldState *world) {
    if (world != 0 && simTurnActionUsed(world, "fortify")) {
        return OkMsg(false, "Your engineers have already completed a fortification project this year.");
    }
    if (nation->Fortifications >= 95.0) {
        return OkMsg(false, "Your walls and border forts are already formidable.");
    }
    real costCoin = 45.0;
    if (nation->Treasury < costCoin) {
        return OkMsg(false, sfmt("Need %.0f %s.", costCoin, nation->CurrencyName));
    }
    nation->Treasury -= costCoin;
    nation->Fortifications = Clamp(nation->Fortifications + 10.0, 10.0, 100.0);
    nation->Greer.Capital = Clamp(nation->Greer.Capital + 1.5, 12.0, 160.0);
    nation->Greer.SyncWorks(nation->ID);
    if (world != 0) {
        world->TurnActionsUsed.push("fortify");
    }
    return OkMsg(true, sfmt("Reinforced city walls and frontier forts to %.0f/100 (adding modest ongoing upkeep).", nation->Fortifications));
}

OkMsg DrillArmy(Nation *nation, WorldState *world) {
    if (world != 0 && simTurnActionUsed(world, "drill")) {
        return OkMsg(false, "Your army has already completed seasonal maneuvers this year.");
    }
    if (nation->StandingTroops <= 0) {
        return OkMsg(false, "You have no standing troops to drill.");
    }
    if (nation->Treasury < drillCost) {
        return OkMsg(false, sfmt("Need %.0f %s for maneuvers and drill.", drillCost, nation->CurrencyName));
    }
    real capTrain = DrillCeiling(nation);
    if (nation->ArmyTraining >= capTrain) {
        return OkMsg(false, sfmt("Army training is already near doctrinal peak (%.0f).", capTrain));
    }
    real gain = 0;
    Int deployed = 0;
    applyDrill(nation, world, &gain, &deployed);
    if (world != 0) {
        world->TurnActionsUsed.push("drill");
    }
    if (deployed > 0) {
        return OkMsg(true, sfmt("Put the home garrisons through field maneuvers (%s deployed on campaign, +%.1f gain); army training rose to %.0f/100.", FormatComma(deployed), gain, nation->ArmyTraining));
    }
    return OkMsg(true, sfmt("Held seasonal field maneuvers; army training rose to %.0f/100.", nation->ArmyTraining));
}

// reformUpfront is the share of a military reform's price paid when it begins. (consts.h)

OkMsg StartMilitaryReform(Nation *nation, Str targetDoctrineID) {
    bool ok = HasDoctrine(targetDoctrineID);
    if (!ok) {
        return OkMsg(false, "Unknown military doctrine.");
    }
    const MilitaryDoctrine &doc = Doctrines(targetDoctrineID);
    if (seq(targetDoctrineID, nation->DoctrineID)) {
        return OkMsg(false, "Your army already follows that doctrine.");
    }
    if (!sempty(nation->ReformTargetID)) {
        return OkMsg(false, sfmt("Already reforming toward %s (%ld yrs left).", Doctrines(nation->ReformTargetID).Name, nation->ReformYearsLeft));
    }
    real upfront = doc.ReformCostCoin * reformUpfront;
    if (nation->Treasury < upfront) {
        return OkMsg(false, sfmt("Need %.0f %s upfront to begin reforms (total %.0f over %ld years).",
                                 upfront, nation->CurrencyName, doc.ReformCostCoin, doc.ReformYears));
    }
    nation->Treasury -= upfront;
    nation->ReformTargetID = keep(targetDoctrineID);
    nation->ReformYearsLeft = doc.ReformYears;
    nation->Stability = Clamp(nation->Stability - 4.0, 0.0, 100.0);
    return OkMsg(true, sfmt(
                           "Began a sweeping reorganization of the army toward %s (%ld years, %.0f total coin); veteran officers grumble at the new drill (-4 Stability).",
                           doc.Name, doc.ReformYears, doc.ReformCostCoin));
}

// OfficerCandidate represents an appointable deputy or general. (types.h)

// PORT-NOTE: builds one row of the candidate tables below, which are filled on call because
// OfficerCandidate has a constructor and so cannot take a brace initialiser.
LOCAL OfficerCandidate officerCandidate(Str name, Str roleTrait, Int competence) {
    OfficerCandidate c;
    c.Name = name;
    c.RoleTrait = roleTrait; // personality for deputy, trait for general
    c.Competence = competence;
    return c;
}

List<OfficerCandidate> DeputyCandidatePool() {
    List<OfficerCandidate> pool;
    pool.push(officerCandidate("Diodoros", "Cautious Steward", 8));
    pool.push(officerCandidate("Praxiteles", "Scholarly Patron", 7));
    pool.push(officerCandidate("Kriton", "Populist Reformer", 7));
    pool.push(officerCandidate("Kleon", "Warhawk", 7));
    pool.push(officerCandidate("Megakles", "Ambitious Oligarch", 6));
    pool.push(officerCandidate("Sostratos", "Cautious Steward", 6));
    return pool;
}

List<OfficerCandidate> GeneralCandidatePool() {
    List<OfficerCandidate> pool;
    pool.push(officerCandidate("Thrasyboulos", "Tactician", 8));
    pool.push(officerCandidate("Brasidas", "Aggressive", 8));
    pool.push(officerCandidate("Fabius Kalyros", "Cautious", 8));
    pool.push(officerCandidate("Demetrios", "Siegecraft", 7));
    pool.push(officerCandidate("Xanthippos", "Inspirational", 7));
    pool.push(officerCandidate("Gylippos", "Tactician", 7));
    return pool;
}

OkMsg AppointNewDeputy(Nation *nation, Int idx) {
    List<OfficerCandidate> pool = DeputyCandidatePool();
    if (idx < 0 || idx >= pool.len()) {
        return OkMsg(false, "Invalid candidate.");
    }
    real cost = 30.0;
    if (nation->Treasury < cost) {
        return OkMsg(false, sfmt("Need %.0f %s for transition and patronage.", cost, nation->CurrencyName));
    }
    OfficerCandidate cand = pool[(int)idx];
    nation->Treasury -= cost;
    Deputy newDeputy;
    newDeputy.Name = cand.Name;
    newDeputy.Title = nation->Deputy.Title;
    newDeputy.Competence = cand.Competence;
    newDeputy.Personality = cand.RoleTrait;
    newDeputy.Loyalty = 75.0;
    nation->Deputy = newDeputy;
    return OkMsg(true, sfmt("Appointed %s (%s, Skill %ld/10).", nation->Deputy.Titled(), cand.RoleTrait, cand.Competence));
}

OkMsg AppointNewGeneral(Nation *nation, Int idx) {
    List<OfficerCandidate> pool = GeneralCandidatePool();
    if (idx < 0 || idx >= pool.len()) {
        return OkMsg(false, "Invalid candidate.");
    }
    real cost = 35.0;
    if (nation->Treasury < cost) {
        return OkMsg(false, sfmt("Need %.0f %s to commission a new commander.", cost, nation->CurrencyName));
    }
    OfficerCandidate cand = pool[(int)idx];
    Str grumbleNote = "";
    if (nation->General.BattlesWon >= 3 && nation->General.Loyalty < 55.0) {
        nation->Stability = Clamp(nation->Stability - 3.5, 0.0, 100.0);
        grumbleNote = sfmt(" Veteran soldiers grumbled at the dismissal of their victorious commander Gen. %s (-3.5 Stability).", nation->General.Name);
    }
    nation->Treasury -= cost;
    General newGeneral;
    newGeneral.Name = cand.Name;
    newGeneral.Competence = cand.Competence;
    newGeneral.Trait = cand.RoleTrait;
    newGeneral.Loyalty = 75.0;
    nation->General = newGeneral;
    return OkMsg(true, sfmt("Commissioned General %s (%s, Skill %ld/10).%s", cand.Name, cand.RoleTrait, cand.Competence, grumbleNote));
}
