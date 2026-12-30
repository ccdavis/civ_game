// cli_menus2.cpp - translation of the middle part of internal/cli/cli.go (menuMilitary through
// covertOpsFlow): the military council, mounted arms, campaigns and their supply, doctrine
// reform, officers, diplomacy, prisoner exchange and covert operations.
#include "cli.h"

// PORT-NOTE: slices.Contains(w.TurnActionsUsed, key). A FixedVec<Str, N> has no text search,
// so this loops with seq.
LOCAL bool menus2_turnActionUsed(WorldState *w, Str key) {
    for (int i = 0; i < w->TurnActionsUsed.len(); i++) {
        if (seq(w->TurnActionsUsed[i], key)) {
            return true;
        }
    }
    return false;
}

LOCAL Str withShips(Int ships);
LOCAL Str routeWords(WorldState *w, Nation *p, Nation *t);

void CLI::menuMilitary(WorldState *w, Nation *p) {
    for (;;) {
        TmpScope scope;
        const MilitaryDoctrine &doc = Doctrines(p->DoctrineID);
        Int maxPool = p->MaxLevyPool(doc);
        Int deployed = 0;
        List<Campaign *> myCamps, incoming;
        int i;
        for (i = 0; i < w->Campaigns.len(); i++) {
            Campaign *cp = w->Campaigns[i];
            if (seq(cp->AttackerID, p->ID)) {
                deployed += cp->TroopsCommitted;
                myCamps.push(cp);
            }
            if (seq(cp->DefenderID, p->ID)) {
                incoming.push(cp);
            }
        }
        deployed += w->TroopsOnRoadHome(p->ID); // soldiers marching home from a distant campaign are not at home either
        real recruitCoinK = 0, recruitGrainK = 0;
        p->QuoteRecruitCost(1000, p->ServiceTerm, &recruitCoinK, &recruitGrainK);
        Str recruitCoinStr = sfmt("%.0f", recruitCoinK);
        if (goAbs(recruitCoinK - goRound(recruitCoinK)) > 0.05) {
            recruitCoinStr = sfmt("%.1f", recruitCoinK);
        }
        Str mercMaxNote = "";
        if (doc.MercenaryReliance > 0) {
            mercMaxNote = " (incl. mercs)";
        }
        Str svcLabel = "Short-Term (4-yr levy; price rises with volume)";
        if (seq(p->ServiceTerm, "career")) {
            svcLabel = "Career (25-yr professional; costly, builds skilled veterans)";
        }
        Int sustTroops = p->SustainableTroops(w);
        outln(scat("\n  ", Style.Gold("MILITARY, FLEET, CAMPAIGNS & REFORM")));
        outf("  Treasury: %s | Grain: %.0fk | Forests: %.0f | Doctrine: %s\n",
             Style.Gold(sfmt("%.0f %s", p->Treasury, p->CurrencyName)), p->GrainStores, p->Greer.Forests, Style.Bold(doc.Name));
        outf("  Troops: %s / %s max%s (Sustainable ~%s | %s on campaign, %s at home) | Train: %.0f | Fleet: %ld %s (%ld at home) | Forts: %.0f\n",
             FormatComma(p->StandingTroops), FormatComma(maxPool), mercMaxNote, FormatComma(sustTroops), FormatComma(deployed),
             FormatComma(imax(0, p->StandingTroops - deployed)), p->ArmyTraining, p->Fleet, Pluralize(p->Fleet, "ship", "ships"), w->FleetAtHome(p->ID), p->Fortifications);
        Int maxCh = MaxChariots(p);
        if (p->Chariots > 0 || maxCh > 0) {
            outf("  Fast Cavalry: %s / %s max (%s at home) | War Chariots: %ld / %ld max (%ld at home)\n",
                 FormatComma(p->FastCavalry), FormatComma(MaxFastCavalry(p, w)), FormatComma(w->HomeCavalry(p->ID)),
                 p->Chariots, maxCh, w->HomeChariots(p->ID));
        } else {
            outf("  Fast Cavalry: %s / %s max (%s at home)\n",
                 FormatComma(p->FastCavalry), FormatComma(MaxFastCavalry(p, w)), FormatComma(w->HomeCavalry(p->ID)));
        }
        outf("  Service: %s | Cohorts: %s short-term, %s career (Avg %.1f yrs, Vet +%.0f%%)\n",
             Style.Bold(svcLabel), FormatComma(p->ShortTermTroopCount()), FormatComma(p->CareerTroopCount()),
             p->AverageServiceYears(), p->VeteranCombatBonus() * 100);
        MilitiaCapability provMil = p->EstimateMilitiaCapability("conquer_border");
        MilitiaCapability capMil = p->EstimateMilitiaCapability("besiege_capital");
        Str milActiveStr = "";
        if (p->MilitiaTroops > 0) {
            milActiveStr = Style.Green(sfmt(" [ACTIVE THIS YEAR: %s]", FormatComma(p->MilitiaTroops)));
        }
        outln(Style.Dim(sfmt(
            "  Home Militia (1-yr defense): Province max %s / Capital max %s (%.0f%% cap | Train %.0f, Eff %.0f%%)%s",
            FormatComma(provMil.MaxTroops), FormatComma(capMil.MaxTroops), provMil.MaxPopFraction * 100, provMil.Training, provMil.Effectiveness * 100, milActiveStr)));
        outln(Style.Dim(sfmt(
            "  Recruit 1,000 (from civilians): %s coin & %.1fk grain | Upkeep: %.1f coin & %.1fk grain per 1,000/yr",
            recruitCoinStr, recruitGrainK, doc.UpkeepCoinPerK, doc.UpkeepGrainPerK)));
        Str genTenure = "";
        if (p->General.YearsInPost > 0) {
            genTenure = sfmt(", %ld %s in post", p->General.YearsInPost, Pluralize(p->General.YearsInPost, "yr", "yrs"));
        }
        Str depTenure = "";
        if (p->Deputy.YearsInPost > 0) {
            depTenure = sfmt(", %ld %s in post", p->Deputy.YearsInPost, Pluralize(p->Deputy.YearsInPost, "yr", "yrs"));
        }
        outf("  General: %s (%s, Skill %ld/10, Loyalty %.0f%s, W:%ld/L:%ld)\n",
             p->General.Name, p->General.Trait, p->General.Competence, p->General.Loyalty, genTenure,
             p->General.BattlesWon, p->General.BattlesLost);
        outf("  Deputy:  %s (%s, Skill %ld/10, Loyalty %.0f%s)\n",
             p->Deputy.Titled(), p->Deputy.Personality, p->Deputy.Competence, p->Deputy.Loyalty, depTenure);
        // PORT-NOTE: ReformTargetID is a Str here ("" for Go's nil *string).
        if (!sempty(p->ReformTargetID)) {
            outln(Style.Cyan(sfmt("  Active Reform -> %s (%ld yrs left)", Doctrines(p->ReformTargetID).Name, p->ReformYearsLeft)));
        }
        NavalBlockadeInfo blockInfo = GetNavalBlockadeInfo(p, w);
        if (blockInfo.Severity >= 0.15 && !seq(blockInfo.BlockaderName, "")) {
            outln(Style.Red(sfmt(
                "  *** NAVAL BLOCKADE: Warships of %s (%ld ships) are blockading our ports (%.0f%% blockade) — build ~%ld more warships at home, sally out [b], or make peace to relieve it! ***",
                blockInfo.BlockaderName, blockInfo.BlockaderFleet, blockInfo.Severity * 100, blockInfo.ShipsNeededToLift)));
        }
        if (myCamps.len() > 0) {
            outln("  Your Active Campaigns:");
            for (i = 0; i < myCamps.len(); i++) {
                Campaign *cp = myCamps[i];
                Str leaderTxt = scat(cp->GeneralName, " leading");
                if (cp->RulerPresent) {
                    leaderTxt = "Ruler leading";
                }
                real supLevel = cp->SupplyLevel;
                if (supLevel <= 0) {
                    supLevel = 100.0;
                }
                Str supMode = cp->SupplyMode;
                if (!seq(supMode, "depot") && !seq(supMode, "forage")) {
                    supMode = "depot";
                }
                Str where = "";
                if (cp->DeadOfSickness > 0) {
                    where = sfmt(", %s dead of sickness", FormatComma(cp->DeadOfSickness));
                }
                if (cp->MarchYearsLeft > 0) {
                    where = scat(where, ", still on the road: arrives next year");
                }
                Str mountedCamp = "";
                if (cp->CavalryCommitted > 0) {
                    mountedCamp = scat(mountedCamp, sfmt(", %s cav", FormatComma(cp->CavalryCommitted)));
                }
                if (cp->ChariotsCommitted > 0) {
                    mountedCamp = scat(mountedCamp, sfmt(", %ld %s", cp->ChariotsCommitted, Pluralize(cp->ChariotsCommitted, "chariot", "chariots")));
                }
                outf("    - %s: vs %s (%s, %s troops%s%s, progress %.0f%%, Supply %.0f%% [%s], %s%s)\n",
                     cp->ID, w->Nations.get(cp->DefenderID)->ShortName, FormatObjective(cp->Objective),
                     FormatComma(cp->TroopsCommitted), mountedCamp, withShips(cp->FleetCommitted), cp->Progress, supLevel, supMode, leaderTxt, where);
            }
        }
        for (i = 0; i < w->ReturningArmies.len(); i++) {
            const ReturningArmy &r = w->ReturningArmies[i];
            if (seq(r.NationID, p->ID)) {
                outf("  Marching home from %s: %s troops%s (not home until next spring; cannot fight this year)\n",
                     w->Nations.get(r.From)->ShortName, FormatComma(r.Troops), withShips(r.Fleet));
            }
        }
        if (incoming.len() > 0) {
            outln(Style.Red("  Incoming Enemy Campaigns:"));
            for (i = 0; i < incoming.len(); i++) {
                Campaign *cp = incoming[i];
                outln(Style.Red(sfmt(
                    "    ! %s (%s troops, %s, progress %.0f%%)",
                    w->Nations.get(cp->AttackerID)->ShortName, FormatComma(cp->TroopsCommitted),
                    FormatObjective(cp->Objective), cp->Progress)));
            }
        }

        Str militiaThreatObj = MilitiaThreat(w, p->ID);
        Str mountedLabel = "Fast Cavalry";
        if (p->Chariots > 0 || maxCh > 0) {
            mountedLabel = "Fast Cavalry & War Chariots";
        }
        Str extraOpts = scat("\n  [10] Muster / Dismiss ", mountedLabel);
        if (myCamps.len() > 0) {
            extraOpts = scat(extraOpts, "\n  [s] Set Campaign Supply Stance (Depot Wagons vs Forage Countryside)");
        }
        if (!seq(militiaThreatObj, "") && !p->MilitiaRaisedThisYear) {
            extraOpts = scat(extraOpts, "\n  [m] Raise Emergency Home Militia (1-yr defense against incoming invasion)");
        }
        if (blockInfo.Severity >= 0.15 && !seq(blockInfo.BlockaderName, "")) {
            Str bTag = "";
            if (menus2_turnActionUsed(w, "break_blockade")) {
                bTag = " [done]";
            }
            extraOpts = scat(extraOpts, sfmt("\n  [b] Challenge the Naval Blockade (%ld home ships vs %s's %ld; odds: %s)%s",
                                             blockInfo.HomeFleet, blockInfo.BlockaderName, blockInfo.BlockaderFleet, blockInfo.SortieOdds, bTag));
        }
        outln(scat(
            "  [1] Recruit Troops          [5] Launch Military Campaign (with or without Ruler)\n"
            "  [2] Disband Troops          [6] Initiate Military Doctrine Reform\n"
            "  [3] Build Warships          [7] Appoint New Deputy or General\n"
            "  [4] Drill Army / Fortify    [8] Recall Active Campaign\n"
            "  [9] Change Service Term     [0] Back to Council",
            extraOpts));
        Str choice = slower(Ask("Military order: "));
        if (seq(choice, "0") || seq(choice, "") || seq(choice, "q")) {
            return;
        } else if (seq(choice, "1")) {
            Int n = 0;
            if (atoiStrict(Ask("Recruit how many troops (e.g. 1000, 2000)? "), &n)) {
                OkMsg res = RecruitTroops(p, n);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "2")) {
            Int n = 0;
            if (atoiStrict(Ask("Disband how many troops (e.g. 1000)? "), &n)) {
                OkMsg res = DisbandTroops(p, w, n);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "3")) {
            Int n = 0;
            if (atoiStrict(Ask("Build how many warships (16 coin & 0.55 timber each; one carries 100 soldiers)? "), &n)) {
                OkMsg res = BuildWarships(p, n, w);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "4")) {
            Str drillTag = "", fortTag = "";
            if (menus2_turnActionUsed(w, "drill")) {
                drillTag = " [done]";
            }
            if (menus2_turnActionUsed(w, "fortify")) {
                fortTag = " [done]";
            }
            Str sub = Ask(sfmt("  [1] Drill Army (35 coin, 1/yr)%s  [2] Strengthen Fortifications (45 coin, 1/yr)%s: ", drillTag, fortTag));
            if (seq(sub, "1")) {
                OkMsg res = DrillArmy(p, w);
                printResult(res.ok, res.msg);
            } else if (seq(sub, "2")) {
                OkMsg res = StrengthenFortifications(p, w);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "5")) {
            launchCampaignFlow(w, p, 0);
        } else if (seq(choice, "6")) {
            reformDoctrineFlow(p);
        } else if (seq(choice, "7")) {
            appointOfficialFlow(w, p);
        } else if (seq(choice, "8")) {
            recallCampaignFlow(w, p);
        } else if (seq(choice, "9")) {
            List<optionChoice> options;
            options.push(optionChoice("short_term", "Short-Term Service (4 years) — cheaper levies whose cost rises with heavy mobilization; discharged after four years."));
            options.push(optionChoice("career", "Career Service (25 years) — costlier to raise and maintain under arms, yet surviving soldiers harden into seasoned veterans."));
            Str chosen = pickOption("Military Service Term", options, p->ServiceTerm);
            if (!seq(chosen, p->ServiceTerm)) {
                OkMsg res = SetServiceTerm(p, w, chosen);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "m")) {
            if (seq(militiaThreatObj, "") || p->MilitiaRaisedThisYear) {
                continue;
            }
            MilitiaCapability mCap = p->EstimateMilitiaCapability(militiaThreatObj);
            Str raw = Ask(sfmt("Raise how many home militia (200 to %s; Enter for max, 0 to cancel)? ", FormatComma(mCap.MaxTroops)));
            Int amt = mCap.MaxTroops;
            if (!seq(raw, "")) {
                Int n = 0;
                if (!atoiStrict(raw, &n) || n <= 0) {
                    continue;
                }
                amt = n;
            }
            OkMsg res = RaiseMilitia(p, w, militiaThreatObj, amt);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "b")) {
            OkMsg res = BreakNavalBlockade(p, w);
            printResult(res.ok, res.msg);
        } else if (seq(choice, "s")) {
            campaignSupplyFlow(w, p);
        } else if (seq(choice, "10")) {
            menuMountedArms(w, p);
        }
    }
}

void CLI::menuMountedArms(WorldState *w, Nation *p) {
    for (;;) {
        TmpScope scope;
        Int maxCav = MaxFastCavalry(p, w);
        Int maxCh = MaxChariots(p);
        bool hasChariots = maxCh > 0 || p->Chariots > 0;
        real cavCoin = 0, cavGrain = 0;
        QuoteFastCavalryCost(p, w, 1000, &cavCoin, &cavGrain);
        Str horseTradeNote = "no horse-trade pact";
        if (HasHorseTradePartner(p, w)) {
            horseTradeNote = "+450 remounts from horse-trade pact";
        }
        Str hdr = "MOUNTED ARMS — FAST CAVALRY";
        if (hasChariots) {
            hdr = "MOUNTED ARMS — FAST CAVALRY & WAR CHARIOTS";
        }
        outln(scat("\n  ", Style.Gold(hdr)));
        outf("  Fast Cavalry: %s / %s max (%s at home; %s)\n",
             FormatComma(p->FastCavalry), FormatComma(maxCav), FormatComma(w->HomeCavalry(p->ID)), horseTradeNote);
        outln(Style.Dim(sfmt("    Muster 1,000 horsemen: %.1f %s & %.1fk fodder | Upkeep: %.1f coin & %.1fk fodder/yr",
                             cavCoin, p->CurrencyName, cavGrain, FastCavalryUpkeepCoinK, FastCavalryUpkeepGrainK)));
        if (hasChariots) {
            outf("  War Chariots: %ld / %ld max (%ld at home)\n", p->Chariots, maxCh, w->HomeChariots(p->ID));
            outln(Style.Dim(sfmt("    Build 1 chariot: %.1f %s, %.2f timber, %.2f ore & %.2fk fodder | Upkeep: %.2f coin & %.2fk fodder/yr",
                                 ChariotBuildCoin, p->CurrencyName, ChariotBuildTimber, ChariotBuildOre, ChariotBuildGrain,
                                 ChariotUpkeepCoin, ChariotUpkeepGrain)));
        } else {
            outln(Style.Dim("  War Chariots: master Mechanics Lv.1 or adopt an eastern chariot tradition to unlock."));
        }
        outln("  [1] Muster Fast Cavalry");
        outln("  [2] Dismiss Fast Cavalry");
        if (hasChariots) {
            outln("  [3] Build War Chariots");
            outln("  [4] Retire War Chariots");
        }
        outln("  [0] Back");

        Str choice = slower(Ask("Mounted arms order: "));
        if (seq(choice, "0") || seq(choice, "") || seq(choice, "q")) {
            return;
        } else if (seq(choice, "1")) {
            Int n = 0;
            if (atoiStrict(Ask("Muster how many fast horsemen (e.g. 250, 500)? "), &n)) {
                OkMsg res = RecruitFastCavalry(p, w, n);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "2")) {
            Int n = 0;
            if (atoiStrict(Ask("Dismiss how many fast horsemen (e.g. 250)? "), &n)) {
                OkMsg res = DisbandFastCavalry(p, w, n);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "3")) {
            if (!hasChariots) {
                continue;
            }
            Int n = 0;
            if (atoiStrict(Ask("Build how many war-chariots (e.g. 5, 10)? "), &n)) {
                OkMsg res = BuildChariots(p, w, n);
                printResult(res.ok, res.msg);
            }
        } else if (seq(choice, "4")) {
            if (!hasChariots) {
                continue;
            }
            Int n = 0;
            if (atoiStrict(Ask("Retire how many war-chariots (e.g. 5)? "), &n)) {
                OkMsg res = DisbandChariots(p, w, n);
                printResult(res.ok, res.msg);
            }
        }
    }
}

// withShips adds a fleet to a count of soldiers, when there is one.
LOCAL Str withShips(Int ships) {
    if (ships <= 0) {
        return "";
    }
    return sfmt(" & %ld %s", ships, Pluralize(ships, "ship", "ships"));
}

// routeWords says how our armies would reach a realm and how long it takes, naming the realms to
// cross and any province of theirs that can be reached by land.
LOCAL Str routeWords(WorldState *w, Nation *p, Nation *t) {
    RouteInfo route = GetRouteInfo(p->ID, t->ID);
    Str desc = sfmt("%s (%s, %s)", route.Route, MarchWords(route), route.Terrain);
    if (!IsDirectNeighbor(p->ID, t->ID)) {
        StrList via;
        List<RouteInfo> routes = FindTransitRoutes(p->ID, t->ID, true);
        for (int i = 0; i < routes.len(); i++) {
            const RouteInfo &r = routes[i];
            if (r.TransitIDs.len() > 0) {
                via.push(sfmt("%s (%s)", w->Nations.get(r.TransitIDs[0])->ShortName, MarchWords(r)));
            }
        }
        desc = scat("via ", sjoin(via, " or "));
    }
    // PORT-NOTE: Go's local is named near, which is a keyword in Open Watcom; it is nearBy
    // here.
    RouteInfo nearRoute;
    Str province = "";
    bool nearBy = false;
    w->FrontierRoute(p->ID, t->ID, &nearRoute, &province, &nearBy);
    if (nearBy) {
        desc = scat(desc, sfmt("; they hold %s, within reach by land", province));
    }
    return desc;
}

// launchCampaignFlow plans a campaign and sends it. target may be nil, to choose from a list.
void CLI::launchCampaignFlow(WorldState *w, Nation *p, Nation *target) {
    int i;
    if (target == 0) {
        List<Nation *> targets;
        StrList ids = w->AliveNationIDs();
        for (i = 0; i < ids.len(); i++) {
            Str nid = ids[i];
            Nation *n = w->Nations.get(nid);
            if (!seq(nid, p->ID)) {
                targets.push(n);
            }
        }
        outln("\n  Select target realm:");
        for (i = 0; i < targets.len(); i++) {
            Nation *t = targets[i];
            StrList statusTags;
            if (w->AtWar(p->ID, t->ID)) {
                statusTags.push(Style.Red("[AT WAR]"));
            } else {
                Int ty = w->TruceYears(p->ID, t->ID);
                if (ty > 0) {
                    statusTags.push(Style.Gold(sfmt("[TRUCE %ldy]", ty)));
                }
            }
            if (w->IsAllied(p->ID, t->ID)) {
                statusTags.push(Style.Green("[ALLY]"));
            }
            Str warTag = "";
            if (statusTags.len() > 0) {
                warTag = scat(" ", sjoin(statusTags, " "));
            }
            outf("  [%d] %-13s | Route: %-34s | Army ~%s | Fleet %ld%s\n",
                 i + 1, t->ShortName, routeWords(w, p, t), FormatComma(t->StandingTroops), t->Fleet, warTag);
        }
        Int idx = PickIndex("Target number (or 0 to cancel): ", targets.len());
        if (idx < 0) {
            return;
        }
        target = targets[(int)idx];
    }

    // PORT-NOTE: Go's askObjective closure is used once, so it is written out in place where it
    // is called, below.
    // The aim decides the road, so it is asked first.
    bool byFrontier = false;
    {
        // PORT-NOTE: Go's local is named near, a keyword in Open Watcom; it is nearBy here.
        RouteInfo nearRoute;
        Str province = "";
        bool nearBy = false;
        w->FrontierRoute(p->ID, target->ID, &nearRoute, &province, &nearBy);
        if (nearBy) {
            outf("\n  %s holds %s, which our army can reach by land this year, without ships. A raid or a conquest will go there.\n", target->ShortName, province);
            byFrontier = true;
        }
    }
    List<optionChoice> objectives;
    objectives.push(optionChoice("raid", "Border Raid — carry off coin, grain, and captives in a single season."));
    objectives.push(optionChoice("conquer_border", "Conquer Border Province — wrest frontier territory from the enemy (often two seasons of war)."));
    objectives.push(optionChoice("besiege_capital", "Besiege Capital — invest the enemy capital and compel annual tribute (long and costly)."));
    objectives.push(optionChoice("naval_raid", "Coastal / Naval Raid — strike harbors and shipping."));
    Str objective = pickOption("Campaign Objective", objectives, "conquer_border");
    byFrontier = byFrontier && AimsAtFrontier(objective);

    Str chosenTransitID = "";
    if (!byFrontier && !seq(objective, "naval_raid") && !IsDirectNeighbor(p->ID, target->ID)) {
        List<RouteInfo> tRoutes = FindTransitRoutes(p->ID, target->ID, true);
        if (tRoutes.len() == 0) {
            outln(Style.Red(sfmt("  No route exists to reach %s.", target->ShortName)));
            return;
        }
        outln(scat("\n  ", Style.Gold(sfmt("MILITARY TRANSIT REQUIRED TO REACH %s", supper(target->ShortName)))));
        outln("  Your forces must cross another realm's territory (permission required):");
        for (i = 0; i < tRoutes.len(); i++) {
            const RouteInfo &r = tRoutes[i];
            Str midID = r.TransitIDs[0];
            Nation *mid = w->Nations.get(midID);
            OkMsg permission = EvaluateTransitPermission(w, p->ID, target->ID, midID);
            bool allowed = permission.ok;
            Str reason = permission.msg;
            Str stance = Style.Red("Will Deny");
            if (allowed) {
                stance = Style.Green("Will Allow");
            }
            Str seaNote = "";
            if (r.NeedsSea) {
                seaNote = sfmt(" [by sea: %ld soldiers per ship]", (long)SoldiersPerShip);
            }
            outf("  [%d] Cross %-13s (%s, %s)%s — %s (%s)\n", i + 1, mid->ShortName, MarchWords(r), r.Terrain, seaNote, stance, reason);
        }
        RouteInfo chosenRoute;
        if (tRoutes.len() == 1) {
            chosenRoute = tRoutes[0];
        } else {
            Int idxR = PickIndex(sfmt("Choose transit route (1-%d, or 0 to cancel): ", tRoutes.len()), tRoutes.len());
            if (idxR < 0) {
                return;
            }
            chosenRoute = tRoutes[(int)idxR];
        }
        chosenTransitID = chosenRoute.TransitIDs[0];
    }

    Int already = 0, alreadyFleet = 0;
    for (i = 0; i < w->Campaigns.len(); i++) {
        Campaign *cp = w->Campaigns[i];
        if (seq(cp->AttackerID, p->ID)) {
            already += cp->TroopsCommitted;
            alreadyFleet += cp->FleetCommitted;
        }
    }
    already += w->TroopsOnRoadHome(p->ID);
    alreadyFleet += w->FleetOnRoadHome(p->ID);
    Int avail = imax(0, p->StandingTroops - already);
    RouteInfo route = w->CampaignRoute(p->ID, target->ID, objective, chosenTransitID);
    Int availFleet = imax(0, p->Fleet - alreadyFleet);
    bool bySea = GoesBySea(route, objective);
    if (bySea) {
        outf("  They must go by sea. Each ship carries %ld soldiers, so your %ld %s at home can take %s.\n",
             (long)SoldiersPerShip, availFleet, Pluralize(availFleet, "ship", "ships"), FormatComma(availFleet * SoldiersPerShip));
    }
    Int troops = 0;
    if (!atoiStrict(Ask(sfmt("Troops to commit (1000 to %s; remaining stay home to defend borders): ", FormatComma(avail))), &troops)) {
        return;
    }

    Int fleet = 0;
    if (availFleet > 0 && bySea) {
        Int fVal = 0;
        if (atoiStrict(Ask(sfmt("Warships to commit (0 to %ld; carrying this army takes %ld): ", availFleet, ShipsNeeded(troops))), &fVal)) {
            fleet = fVal;
        }
    }

    // The general's advice on the plan, the same as the browser gives.
    Counsel advice = CampaignCounsel(w, target->ID, objective, chosenTransitID, troops, fleet, false);
    if (!seq(advice.Verdict, "")) {
        Str line = scat(scat3("  ", advice.Verdict, " "), advice.Text);
        if (advice.Level == 2) {
            outln(Style.Red(line));
        } else if (advice.Level == 1) {
            outln(Style.Gold(line));
        } else {
            outln(Style.Green(line));
        }
    }

    Str marchAns = "n";
    if (seq(p->RulerLocation, "capital")) {
        marchAns = slower(Ask(sfmt(
            "March personally with the army? (y = you command from Round 1, but %s governs if still away next year / n = Gen. %s commands, you may visit later / c = call the campaign off): ",
            p->Deputy.Titled(), p->General.Name)));
    }
    if (seq(marchAns, "c")) {
        outln(Style.Dim("  The campaign is called off."));
        return;
    }
    OkMsg launch = LaunchPlayerCampaign(w, target->ID, objective, troops, fleet, seq(marchAns, "y"), chosenTransitID, false);
    bool okLaunch = launch.ok;
    Str msg = launch.msg;
    if (!okLaunch && shasPrefix(msg, "TRANSIT DENIED") && !seq(chosenTransitID, "")) {
        outln(Style.Red(msg));
        Nation *blocker = w->Nations.get(chosenTransitID);
        Str forceAns = slower(Ask(sfmt("Force passage anyway—declaring war on %s and marching into their realm? (y/n): ", blocker->ShortName)));
        if (!seq(forceAns, "y")) {
            return;
        }
        launch = LaunchPlayerCampaign(w, target->ID, objective, troops, fleet, seq(marchAns, "y"), chosenTransitID, true);
        okLaunch = launch.ok;
        msg = launch.msg;
    }
    printResult(okLaunch, msg);
}

void CLI::campaignSupplyFlow(WorldState *w, Nation *p) {
    List<Campaign *> myCamps;
    int i;
    for (i = 0; i < w->Campaigns.len(); i++) {
        Campaign *cp = w->Campaigns[i];
        if (seq(cp->AttackerID, p->ID)) {
            myCamps.push(cp);
        }
    }
    if (myCamps.len() == 0) {
        outln(Style.Dim("  You have no active offensive campaigns in the field."));
        return;
    }
    for (i = 0; i < myCamps.len(); i++) {
        Campaign *cp = myCamps[i];
        real supLevel = cp->SupplyLevel;
        if (supLevel <= 0) {
            supLevel = 100.0;
        }
        Str supMode = cp->SupplyMode;
        if (!seq(supMode, "depot") && !seq(supMode, "forage")) {
            supMode = "depot";
        }
        outf("  [%d] %s: vs %s (%s troops, Supply %.0f%% [%s])\n",
             i + 1, cp->ID, w->Nations.get(cp->DefenderID)->ShortName, FormatComma(cp->TroopsCommitted), supLevel, supMode);
    }
    Int idx = PickIndex("Set supply stance for which campaign (or 0 to cancel)? ", myCamps.len());
    if (idx < 0) {
        return;
    }
    Campaign *camp = myCamps[(int)idx];
    Str curMode = camp->SupplyMode;
    if (!seq(curMode, "depot") && !seq(curMode, "forage")) {
        curMode = "depot";
    }
    List<optionChoice> options;
    options.push(optionChoice("depot", "Depot Wagons & Transports — draw rations and silver from home magazines for steady campaigning and faster sieges."));
    options.push(optionChoice("forage", "Forage Countryside — live off enemy fields to spare home grain and silver, slowing sieges, raising camp sickness, and ravaging enemy soil."));
    Str chosen = pickOption("Campaign Supply Stance", options, curMode);
    OkMsg res = SetCampaignSupplyMode(w, camp->ID, chosen);
    printResult(res.ok, res.msg);
}

void CLI::recallCampaignFlow(WorldState *w, Nation *p) {
    List<Campaign *> myCamps;
    int i;
    for (i = 0; i < w->Campaigns.len(); i++) {
        Campaign *cp = w->Campaigns[i];
        if (seq(cp->AttackerID, p->ID)) {
            myCamps.push(cp);
        }
    }
    if (myCamps.len() == 0) {
        outln(Style.Dim("  You have no active offensive campaigns to recall."));
        return;
    }
    for (i = 0; i < myCamps.len(); i++) {
        Campaign *cp = myCamps[i];
        outf("  [%d] %s: vs %s (%s troops)\n", i + 1, cp->ID, w->Nations.get(cp->DefenderID)->ShortName, FormatComma(cp->TroopsCommitted));
    }
    Int idx = PickIndex("Recall which campaign (or 0 to cancel)? ", myCamps.len());
    if (idx < 0) {
        return;
    }
    Campaign *camp = myCamps[(int)idx];
    bool onTheRoad = camp->IsDistant() && camp->YearsAway >= 1;
    w->RecallCampaign(camp);
    if (seq(p->RulerLocation, camp->ID)) {
        p->RulerLocation = "capital";
    }
    if (onTheRoad) {
        outln(Style.Gold(sfmt("Campaign %s recalled. It is a year's march from home and will be on the road all this year.", camp->ID)));
    } else {
        outln(Style.Gold(sfmt("Campaign %s recalled home.", camp->ID)));
    }
}

void CLI::reformDoctrineFlow(Nation *p) {
    StrList docIDs;
    int i;
    for (i = 0; i < DOCTRINE_COUNT; i++) {
        Str did = DoctrineOrder[i];
        if (!seq(did, p->DoctrineID)) {
            docIDs.push(did);
        }
    }
    outln("\n  Available Military Doctrines to Reform Into:");
    for (i = 0; i < docIDs.len(); i++) {
        Str did = docIDs[i];
        const MilitaryDoctrine &d = Doctrines(did);
        outf("  [%d] %s — %ld years, %.0f total coin (25%% upfront: %.0f)\n      + %s\n",
             i + 1, d.Name, d.ReformYears, d.ReformCostCoin, d.ReformCostCoin * 0.25, d.Strengths);
    }
    Int idx = PickIndex("Select doctrine (or 0 to cancel): ", docIDs.len());
    if (idx >= 0) {
        Str chosen = docIDs[(int)idx];
        OkMsg res = StartMilitaryReform(p, chosen);
        printResult(res.ok, res.msg);
    }
}

void CLI::appointOfficialFlow(WorldState *w, Nation *p) {
    Str genTag = "", depTag = "";
    if (menus2_turnActionUsed(w, "reward_general")) {
        genTag = " [done]";
    }
    if (menus2_turnActionUsed(w, "reward_deputy")) {
        depTag = " [done]";
    }
    outf("  [1] Appoint New Deputy (30 coin)\n"
         "  [2] Commission New General (35 coin)\n"
         "  [3] Bestow Triumphal Honors on General (30 coin -> +16 Loyalty; 1/yr)%s\n"
         "  [4] Bestow Civic Honors on Deputy (30 coin -> +16 Loyalty; 1/yr)%s\n",
         genTag, depTag);
    Str sub = Ask("Officer order (or 0 to cancel): ");
    if (seq(sub, "1")) {
        List<OfficerCandidate> pool = DeputyCandidatePool();
        for (int i = 0; i < pool.len(); i++) {
            const OfficerCandidate &cand = pool[i];
            outf("  [%d] %s — %s (Skill %ld/10)\n", i + 1, cand.Name, cand.RoleTrait, cand.Competence);
        }
        Int idx = 0;
        if (atoiStrict(Ask("Pick deputy (or 0 to cancel): "), &idx) && idx >= 1 && idx <= pool.len()) {
            OkMsg res = AppointNewDeputy(p, idx - 1);
            printResult(res.ok, res.msg);
        }
    } else if (seq(sub, "2")) {
        List<OfficerCandidate> pool = GeneralCandidatePool();
        for (int i = 0; i < pool.len(); i++) {
            const OfficerCandidate &cand = pool[i];
            outf("  [%d] %s — %s (Skill %ld/10)\n", i + 1, cand.Name, cand.RoleTrait, cand.Competence);
        }
        Int idx = 0;
        if (atoiStrict(Ask("Pick general (or 0 to cancel): "), &idx) && idx >= 1 && idx <= pool.len()) {
            OkMsg res = AppointNewGeneral(p, idx - 1);
            printResult(res.ok, res.msg);
        }
    } else if (seq(sub, "3")) {
        OkMsg res = RewardOfficer(p, w, "general");
        printResult(res.ok, res.msg);
    } else if (seq(sub, "4")) {
        OkMsg res = RewardOfficer(p, w, "deputy");
        printResult(res.ok, res.msg);
    }
}

// PORT-NOTE: menuDiplomacy's local map actMap, as a lookup function: the action a key stands
// for, or "" (Go: absent) for a key that stands for none.
LOCAL Str menuDiplomacy_actMap(Str act) {
    if (seq(act, "1")) return "gift";
    if (seq(act, "2")) return "trade";
    if (seq(act, "3")) return "alliance";
    if (seq(act, "4")) return "declare_war";
    if (seq(act, "5")) return "peace";
    if (seq(act, "6")) return "peace_indemnity";
    if (seq(act, "9")) return "peace_demand";
    return "";
}

void CLI::menuDiplomacy(WorldState *w, Nation *p) {
    // stages is made before the loop and only read inside it.
    StrList stages = strList("Stable", "Strained", "Maint.Crisis", "Decline I", "Decline II", "Contracted", (Str)0);

    for (;;) {
        TmpScope scope;
        int i;
        List<Nation *> others;
        StrList ids = w->OrderedNationIDs();
        for (i = 0; i < ids.len(); i++) {
            Str nid = ids[i];
            Nation *n = w->Nations.get(nid);
            if (!seq(nid, p->ID)) {
                others.push(n);
            }
        }
        outf("\n  %s  (Treasury: %.0f %s)\n", Style.Gold("DIPLOMACY & COMPETITOR CIVILIZATIONS"), p->Treasury, p->CurrencyName);
        for (i = 0; i < others.len(); i++) {
            Nation *n = others[i];
            Int rel = w->Relations.get(p->ID, n->ID);
            StrList tags;
            if (!n->Alive) {
                tags.push("COLLAPSED");
            }
            if (w->AtWar(p->ID, n->ID)) {
                tags.push(Style.Red("WAR"));
            } else {
                Int ty = w->TruceYears(p->ID, n->ID);
                if (ty > 0) {
                    tags.push(Style.Gold(sfmt("TRUCE %ldy", ty)));
                }
            }
            if (w->HasTradePact(p->ID, n->ID)) {
                tags.push(Style.Cyan("TRADE"));
            }
            if (w->IsAllied(p->ID, n->ID)) {
                tags.push(Style.Green("ALLY"));
            }
            if (w->Tributes.has(n->ID) && seq(w->Tributes.get(n->ID).Overlord, p->ID)) {
                tags.push(Style.Gold("TRIBUTARY"));
            }
            Int themPriests = w->GetCapturedPriests(n->ID, p->ID);
            if (themPriests > 0) {
                tags.push(Style.Red(sfmt("HOLDS %ld %s", themPriests, supper(Pluralize(themPriests, "priest", "priests")))));
            } else {
                Int youPriests = w->GetCapturedPriests(p->ID, n->ID);
                if (youPriests > 0) {
                    tags.push(Style.Gold(sfmt("HOLD %ld %s", youPriests, supper(Pluralize(youPriests, "priest", "priests")))));
                }
            }
            Str tagStr = "";
            if (tags.len() > 0) {
                tagStr = scat3(" [", sjoin(tags, ", "), "]");
            }
            Str st = stages[(int)imin(n->Greer.CollapseStage, stages.len() - 1)];
            outf("  [%d] %-13s | Rel:%+4ld | Prov:%ld | Pop:%6s | Army:%6s | Ships:%2ld | State:%-12s%s\n",
                 i + 1, n->ShortName, rel, n->Provinces, FormatPopK(n->TotalPopulation()), FormatComma(n->StandingTroops), n->Fleet, st, tagStr);
        }

        Int targetIdx = PickIndex("Select nation to engage (or 0 to go back): ", others.len());
        if (targetIdx < 0) {
            return;
        }
        Nation *target = others[(int)targetIdx];
        if (!target->Alive) {
            outln(Style.Dim(sfmt("  %s has collapsed and no longer maintains envoys.", target->Name)));
            continue;
        }

        bool atWarNow = w->AtWar(p->ID, target->ID);
        Int truceLeft = w->TruceYears(p->ID, target->ID);
        StrList tWars, tAllies;
        StrList enemies = w->EnemiesOf(target->ID);
        for (i = 0; i < enemies.len(); i++) {
            Str e = enemies[i];
            tWars.push(w->Nations.get(e)->ShortName);
        }
        StrList allies = w->AlliesOf(target->ID);
        for (i = 0; i < allies.len(); i++) {
            Str a = allies[i];
            Int strain = w->AllianceStrain(target->ID, a);
            if (strain > 0) {
                tAllies.push(sfmt("%s (UNDERMINED %ldy)", w->Nations.get(a)->ShortName, strain));
            } else {
                tAllies.push(w->Nations.get(a)->ShortName);
            }
        }
        StrList intelParts;
        intelParts.push(sfmt("Stability %.0f", target->Stability));
        intelParts.push(sfmt("Forts %.0f", target->Fortifications));
        intelParts.push(sfmt("Train %.0f", target->ArmyTraining));
        intelParts.push(sfmt("Fleet %ld %s", target->Fleet, Pluralize(target->Fleet, "ship", "ships")));
        if (tWars.len() > 0) {
            intelParts.push(scat("At war with: ", sjoin(tWars, ", ")));
        }
        if (tAllies.len() > 0) {
            intelParts.push(scat("Allied with: ", sjoin(tAllies, ", ")));
        }
        if (!seq(target->Religion.StateReligionID, p->Religion.StateReligionID)) {
            Str sway = "their priests hold little sway over the state";
            if (target->Religion.PriesthoodInfluence >= 60) {
                sway = "their state leans heavily on its temples";
            } else if (target->Religion.PriesthoodInfluence >= 40) {
                sway = "their priests have some sway over the state";
            }
            intelParts.push(sfmt("Faith: %.0f%% of their people follow ours, %.0f%% of ours follow theirs; %s",
                                 target->Religion.FaithShares.get(p->Religion.StateReligionID) * 100, p->Religion.FaithShares.get(target->Religion.StateReligionID) * 100, sway));
        }
        const ReligionSpec &targetFaith = Religions(target->Religion.StateReligionID);
        Str faithRelation = "Rival Faith";
        if (seq(target->Religion.StateReligionID, p->Religion.StateReligionID)) {
            faithRelation = "Same Faith";
        } else if (ReligionsShareParent(target->Religion.StateReligionID, p->Religion.StateReligionID)) {
            faithRelation = "Sister Branch";
        }
        outf("\n  %s (%s, %s)\n  %s\n  Doctrine: %s | Faith: %s (%s) | Friendly %ld/10 | Warlike %ld/10 | Cunning %ld/10\n  Intel: %s\n",
             Style.Bold(target->Name), target->Capital, target->CurrencyName, target->SocietyDesc,
             Doctrines(target->DoctrineID).Name, targetFaith.ShortName, faithRelation,
             target->Friendliness, target->Warlikeness, target->Guile, sjoin(intelParts, " | "));
        outf("  Provinces: %s\n  Route: %s\n", sjoin(w->ProvincesControlledBy(target->ID), ", "), routeWords(w, p, target));
        {
            Int failed = target->FailedAttacksOn(p->ID);
            if (atWarNow && failed >= ChastenedAfter) {
                outln(Style.Green(sfmt("  Their last %ld attacks on us failed; chastened, they hold their army back to drill and rebuild.", failed)));
            }
        }
        if (w->Tributes.has(target->ID)) {
            Tribute info = w->Tributes.get(target->ID);
            if (seq(info.Overlord, p->ID)) {
                outln(Style.Gold(sfmt("  They pay us %.0f a year in tribute.", info.Amount)));
            }
        }

        Int pMil = w->GetMilitaryPrisoners(p->ID, target->ID);
        Int tMil = w->GetMilitaryPrisoners(target->ID, p->ID);
        real pCiv = w->GetCivilianCaptives(p->ID, target->ID);
        real tCiv = w->GetCivilianCaptives(target->ID, p->ID);
        Int pPriests = w->GetCapturedPriests(p->ID, target->ID);
        Int tPriests = w->GetCapturedPriests(target->ID, p->ID);
        bool hasPrisoners = (pMil + tMil + pPriests + tPriests) > 0 || (pCiv + tCiv) > 0.01;
        if (hasPrisoners) {
            Str pPriestStr = "", tPriestStr = "";
            if (pPriests > 0 || tPriests > 0) {
                pPriestStr = sfmt(" & %ld %s", pPriests, Pluralize(pPriests, "priest", "priests"));
                tPriestStr = sfmt(" & %ld %s", tPriests, Pluralize(tPriests, "priest", "priests"));
            }
            outln(Style.Cyan(sfmt(
                "  Captives (prisoners & enslaved): You hold %s %s soldiers, %.1fk civ%s | %s holds %s of your soldiers, %.1fk civ%s",
                FormatComma(pMil), target->ShortName, pCiv, pPriestStr, target->ShortName, FormatComma(tMil), tCiv, tPriestStr)));
        }

        Str giftDone = "", covertDone = "", exchDone = "";
        if (menus2_turnActionUsed(w, scat("gift:", target->ID))) {
            giftDone = " (sent this yr)";
        }
        if (menus2_turnActionUsed(w, scat("covert:", target->ID))) {
            covertDone = " (used this yr)";
        }
        if (menus2_turnActionUsed(w, scat("exchange:", target->ID))) {
            exchDone = " (used this yr)";
        }

        if (atWarNow) {
            PeaceEvaluation pinfo = EvaluatePeaceWillingness(w, p->ID, target->ID, 0.0);
            Str outlook = Style.Red("Resistant");
            if (pinfo.Score >= 0) {
                outlook = Style.Green("Favorable");
            }
            Str reasonsTxt = "";
            if (pinfo.Reasons.len() > 0) {
                reasonsTxt = scat3(" (", sjoin(pinfo.Reasons, ", "), ")");
            }
            outf("  %s | White Peace Outlook: %s (score %+.1f, need >= 0)%s\n",
                 Style.Red("STATUS: AT WAR"), outlook, pinfo.Score, reasonsTxt);
            real indem = fmax2(60.0, pinfo.RequiredIndemnity);
            StrList opts;
            opts.push(sfmt("  [1] Send Wartime Appeasement Gifts (40 coin, small +rel)%s", giftDone));
            opts.push("  [5] Sue for White Peace");
            opts.push(sfmt("  [6] Offer Peace with War Indemnity (%.0f %s)", indem, p->CurrencyName));
            opts.push(sfmt("  [7] Covert Operations & Sabotage (harder during war)%s", covertDone));
            if (hasPrisoners) {
                opts.push(sfmt("  [8] Prisoner Exchange / Ransom (military, civilian & priest captives)%s", exchDone));
            }
            if (pinfo.WhiteScore >= 12.0) {
                StrList demandParts;
                if (pinfo.DemandIndemnity > 0) {
                    demandParts.push(sfmt("%.0f coin", pinfo.DemandIndemnity));
                }
                if (pinfo.DemandTribute > 0) {
                    demandParts.push(sfmt("%.0f/yr tribute", pinfo.DemandTribute));
                }
                Str demandDesc = "submission";
                if (demandParts.len() > 0) {
                    demandDesc = sjoin(demandParts, " + ");
                }
                opts.push(Style.Green(sfmt("  [9] Demand Victor's Peace (extract %s)", demandDesc)));
            }
            opts.push("  [m] March Against Them");
            opts.push("  [c] Hear of Their City");
            opts.push("  [0] Back");
            outln(sjoin(opts, "\n"));
        } else {
            EnvoyTradeReport tr = EvaluateTradeWith(w, p->ID, target->ID);
            if (!seq(tr.Summary, "")) {
                outln(Style.Cyan(scat("  Trade Envoys: ", tr.Summary)));
            }
            StrList opts;
            opts.push(sfmt("  [1] Send Diplomatic Gifts (40 coin, 1/yr)%s", giftDone));
            if (!w->HasTradePact(p->ID, target->ID)) {
                opts.push(sfmt("  [2] Propose Trade Pact (%s; %+.0f %s/yr est.)", tr.ShortTag, tr.NetCoin, p->CurrencyName));
            } else {
                opts.push(sfmt("  [2] End Trade Pact (currently %s; cools relations)", tr.ShortTag));
            }
            if (!w->IsAllied(p->ID, target->ID)) {
                opts.push("  [3] Propose Defensive Alliance (need Rel >= 35)");
            }
            if (truceLeft > 0) {
                opts.push(Style.Dim(sfmt("  [4] Declare War (blocked by %ld-yr Peace Truce)", truceLeft)));
            } else {
                opts.push("  [4] Declare War");
            }
            opts.push(sfmt("  [7] Covert Operations & Sabotage (risk of discovery & blow-back)%s", covertDone));
            if (hasPrisoners) {
                opts.push(sfmt("  [8] Prisoner Exchange / Ransom (military, civilian & priest captives)%s", exchDone));
            }
            opts.push("  [m] March Against Them");
            opts.push("  [c] Hear of Their City");
            opts.push("  [0] Back");
            outln(sjoin(opts, "\n"));
        }

        Str act = slower(Ask("Diplomatic action: "));
        if (seq(act, "7")) {
            RNG rngStore = ActionRNG(w, "covert");
            covertOpsFlow(w, p, target, &rngStore);
            continue;
        }
        if (seq(act, "c")) {
            describe(CityWords(w, target));
            continue;
        }
        if (seq(act, "m")) {
            launchCampaignFlow(w, p, target);
            continue;
        }
        if (seq(act, "8") && hasPrisoners) {
            RNG rngStore = ActionRNG(w, "exchange");
            PrisonerExchangeFlow(w, p, target, &rngStore);
            continue;
        }
        Str actionName = menuDiplomacy_actMap(act);
        if (!seq(actionName, "")) {
            if (seq(actionName, "trade") && !atWarNow && w->HasTradePact(p->ID, target->ID)) {
                if (!seq(slower(Ask(sfmt("End your trade pact with %s? This halts bilateral convoys and cools relations. (y/n): ", target->ShortName))), "y")) {
                    continue;
                }
                actionName = "cancel_trade";
            }
            if (seq(actionName, "declare_war") && truceLeft == 0 && !atWarNow &&
                !seq(slower(Ask(sfmt("Declare war on %s? Their allies may join them. (y/n): ", target->ShortName))), "y")) {
                continue;
            }
            RNG rngStore = ActionRNG(w, "diplomacy");
            OkMsg res = DiplomacyAction(w, target->ID, actionName, &rngStore);
            printResult(res.ok, res.msg);
        }
    }
}

// PrisonerExchangeFlow runs the interactive prisoner exchange dialog with target.
void CLI::PrisonerExchangeFlow(WorldState *w, Nation *p, Nation *target, RNG *rng) {
    if (menus2_turnActionUsed(w, scat("exchange:", target->ID))) {
        outln(Style.Red(sfmt("  You have already negotiated a prisoner exchange with %s this year.", target->ShortName)));
        return;
    }

    Int pMil = w->GetMilitaryPrisoners(p->ID, target->ID);
    Int tMil = w->GetMilitaryPrisoners(target->ID, p->ID);
    real pCiv = w->GetCivilianCaptives(p->ID, target->ID);
    real tCiv = w->GetCivilianCaptives(target->ID, p->ID);
    Int pPriests = w->GetCapturedPriests(p->ID, target->ID);
    Int tPriests = w->GetCapturedPriests(target->ID, p->ID);

    outln(scat("\n  ", Style.Gold(sfmt("PRISONER EXCHANGE WITH %s", supper(target->Name)))));
    Str themLbl = scat(target->ShortName, " holds:");
    outf("  %-20s %s %s soldiers | %.1fk raided civilians | %ld %s\n",
         "You hold:", FormatComma(pMil), target->ShortName, pCiv, pPriests, Pluralize(pPriests, "priest", "priests"));
    outf("  %-20s %s %s soldiers | %.1fk raided civilians | %ld %s\n",
         themLbl, FormatComma(tMil), p->ShortName, tCiv, tPriests, Pluralize(tPriests, "priest", "priests"));
    outln(Style.Dim(sfmt("  (Note: You can sustain ~%s standing troops; returned soldiers above sustainable capacity demobilize into civilians.)",
                         FormatComma(p->SustainableTroops(w)))));

    // PORT-NOTE: Go's local modes is the table PrisonerExchangeOrder, used here directly.
    for (int i = 0; i < PrisonerExchangeOrder_COUNT; i++) {
        Str mID = PrisonerExchangeOrder[i];
        PrisonerExchangeEval info = EvaluatePrisonerExchange(w, p->ID, target->ID, mID);
        const PrisonerExchangeModeMeta &meta = PrisonerExchangeModes(mID);
        Str status = "";
        if (!info.Possible) {
            status = Style.Dim("[unavailable]");
        } else {
            Str outlook = Style.Red("Likely Refused");
            if (info.Accepted) {
                outlook = Style.Green("Will Accept");
            }
            StrList parts;
            if (info.RansomCoin > 0) {
                parts.push(sfmt("+%.0f %s", info.RansomCoin, p->CurrencyName));
            }
            if (info.PlayerPaysCoin > 0) {
                parts.push(sfmt("-%.0f %s", info.PlayerPaysCoin, p->CurrencyName));
            }
            if (info.MilToPlayer > 0 || info.MilToTarget > 0) {
                if (info.RansomCoin > 0) {
                    parts.push(sfmt("release %s soldiers", FormatComma(info.MilToTarget)));
                } else {
                    parts.push(sfmt("soldiers +%s / -%s", FormatComma(info.MilToPlayer), FormatComma(info.MilToTarget)));
                }
            }
            if (info.CivToPlayer > 0 || info.CivToTarget > 0) {
                if (info.RansomCoin > 0) {
                    parts.push(sfmt("release %.1fk civilians", info.CivToTarget));
                } else {
                    parts.push(sfmt("civilians +%.1fk / -%.1fk", info.CivToPlayer, info.CivToTarget));
                }
            }
            if (info.PriestsToPlayer > 0 || info.PriestsToTarget > 0) {
                if (info.PlayerPaysCoin > 0) {
                    parts.push(sfmt("recover %ld %s", info.PriestsToPlayer, Pluralize(info.PriestsToPlayer, "priest", "priests")));
                } else if (info.RansomCoin > 0) {
                    parts.push(sfmt("ransom %ld %s", info.PriestsToTarget, Pluralize(info.PriestsToTarget, "priest", "priests")));
                } else {
                    parts.push(sfmt("priests +%ld / -%ld", info.PriestsToPlayer, info.PriestsToTarget));
                }
            }
            status = sfmt("(%s) — %s", sjoin(parts, "; "), outlook);
        }
        outf("  [%d] %s %s\n      %s\n", i + 1, Style.Bold(meta.Name), status, meta.Desc);
    }
    outln("  [0] Cancel");

    Int idx = PickIndex(sfmt("Select exchange proposal (1-%d, or 0 to cancel): ", PrisonerExchangeOrder_COUNT), PrisonerExchangeOrder_COUNT);
    if (idx >= 0) {
        Str modeID = PrisonerExchangeOrder[(int)idx];
        OkMsg res = PrisonerExchangeAction(w, target->ID, modeID, rng);
        printResult(res.ok, res.msg);
    }
}

void CLI::covertOpsFlow(WorldState *w, Nation *p, Nation *target, RNG *rng) {
    if (menus2_turnActionUsed(w, scat("covert:", target->ID))) {
        outln(Style.Red(sfmt("  Your agents have already conducted an operation against %s this year.", target->ShortName)));
        return;
    }

    outf("\n  %s  (Treasury: %.0f %s)\n",
         Style.Gold(sfmt("COVERT OPERATIONS & SABOTAGE vs %s", supper(target->Name))),
         p->Treasury, p->CurrencyName);
    outf("  Target Intel: Forts %.0f | Fleet %ld %s | Army %s (Train %.0f) | Capital %.1f | Stability %.0f | Slave Unrest %.0f\n",
         target->Fortifications, target->Fleet, Pluralize(target->Fleet, "ship", "ships"), FormatComma(target->StandingTroops), target->ArmyTraining,
         target->Greer.Capital, target->Stability, target->SlaveUnrest);

    // PORT-NOTE: Go's local opIDs is the table CovertOpOrder, used here directly.
    List<ThirdPartyTie> thirds = EligibleThirdParties(w, p->ID, target->ID);
    int i;
    for (i = 0; i < CovertOpOrder_COUNT; i++) {
        Str opID = CovertOpOrder[i];
        CovertOdds odds = EstimateCovertOdds(w, p->ID, target->ID, opID);
        const CovertOpSpec &op = CovertOps(opID);
        Str extra = "";
        OkMsg available = CovertOpAvailable(w, p->ID, target->ID, opID);
        if (!available.ok) {
            Str why = available.msg;
            extra = Style.Dim(scat3(" [not possible: ", why, "]"));
        }
        outf("  [%d] %s (%.0f coin | Success %.0f%% | Exposure %.0f%%/%.0f%% on fail)%s\n      %s\n",
             i + 1, Style.Bold(op.Name), odds.Cost, odds.SuccessChance * 100, odds.DetectOnSuccess * 100, odds.DetectOnFail * 100, extra, op.Desc);
    }
    CovertOdds sampleOdds = EstimateCovertOdds(w, p->ID, target->ID, CovertOpOrder[0]);
    if (sampleOdds.Factors.len() > 0) {
        outln(Style.Dim(scat("  Active modifiers: ", sjoin(sampleOdds.Factors, ", "))));
    }
    outln("  [0] Cancel");

    Int opIdx = PickIndex(sfmt("Select covert operation (1-%d, or 0 to cancel): ", CovertOpOrder_COUNT), CovertOpOrder_COUNT);
    if (opIdx < 0) {
        return;
    }
    Str chosenOp = CovertOpOrder[(int)opIdx];

    Str thirdPartyID = "";
    if (seq(chosenOp, "undermine_alliance")) {
        if (thirds.len() == 0) {
            outln(Style.Red(sfmt("  %s has no foreign alliances or warm partnerships to undermine.", target->ShortName)));
            return;
        }
        outf("\n  Choose which foreign tie of %s to undermine:\n", target->ShortName);
        for (i = 0; i < thirds.len(); i++) {
            const ThirdPartyTie &tp = thirds[i];
            Nation *n = w->Nations.get(tp.NationID);
            Str strainTxt = "";
            Int s = w->AllianceStrain(target->ID, tp.NationID);
            if (s > 0) {
                strainTxt = sfmt(" [already strained %ldy]", s);
            }
            outf("  [%d] %-13s (%s, mutual Rel %+ld, Stability %.0f)%s\n",
                 i + 1, n->ShortName, tp.TieLabel, w->Relations.get(target->ID, tp.NationID), n->Stability, strainTxt);
        }
        Int pickedIdx = PickIndex(sfmt("Select third party (1-%d, or 0 to cancel): ", thirds.len()), thirds.len());
        if (pickedIdx < 0) {
            return;
        }
        ThirdPartyTie picked = thirds[(int)pickedIdx];
        thirdPartyID = picked.NationID;
    }

    OkMsg run = RunCovertOperation(w, target->ID, chosenOp, rng, thirdPartyID);
    bool okOp = run.ok;
    Str msg = run.msg;
    if (okOp && (scontains(msg, "EXPOSED!") || scontains(msg, "BLOW-BACK"))) {
        outln(Style.Gold(msg));
    } else if (okOp) {
        outln(Style.Green(msg));
    } else {
        outln(Style.Red(msg));
    }
}
