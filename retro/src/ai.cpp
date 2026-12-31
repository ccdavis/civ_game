// ai.cpp - translation of internal/game/ai.go.
#include "api.h"

// TransitPromptFn asks the player whether to allow an AI nation military passage across their realm.
// (The type is declared in types.h.)

// RunAIDomesticPolicy chooses yearly domestic policy for an AI civilization.
StrList RunAIDomesticPolicy(Nation *nation, WorldState *world, RNG *rng) {
    StrList notes;
    PolicyState *p = &nation->Policy;
    GreerState *g = &nation->Greer;
    MilitaryDoctrine doc = Doctrines(nation->DoctrineID);

    // 1. Capital stance
    if (g->CollapseStage >= 3) {
        if (nation->Industriousness >= 7 || rng->Float64() < 0.65) {
            p->CapitalStance = "retrench";
        } else {
            p->CapitalStance = "maintain";
        }
    } else if (g->LastSurplus < 2.0) {
        if (g->CollapseStage >= 2) {
            p->CapitalStance = "retrench";
        } else {
            p->CapitalStance = "maintain";
        }
    } else if (g->LastSurplus > 10.0 && g->SoilFertility > 65.0 && g->Forests > 55.0) {
        p->CapitalStance = "expand";
    } else {
        p->CapitalStance = "maintain";
    }

    // 1b. Choose a sensible public works priority (built first when expanding, spared first when retrenching).
    g->SyncWorks(nation->ID);
    real cov = AqueductCoverage(nation);
    if (cov < 0.75 && nation->UrbanFree >= 350.0) {
        p->WorksFocus = "aqueducts";
    } else if (g->SoilFertility < 70.0 || seq(world->ClimatePhase, "Arid Drift")) {
        p->WorksFocus = "canals";
    } else if ((nation->IsCoastal && world->TradePartnersOf(nation->ID).len() >= 1) || nation->GrainStores >= nation->GranaryCapacity() * 0.90) {
        p->WorksFocus = "harbors";
    } else if (g->Roads < 18.0) {
        p->WorksFocus = "roads";
    } else {
        p->WorksFocus = "balanced";
    }

    // 1c. A rich realm pays for repairs when its upkeep falls short, or commissions a needed public work.
    if (nation->Treasury > 400.0 && margin(nation, world) < 0) {
        fundRepairs(nation, world);
    } else if (nation->Treasury > 260.0 && g->LastSurplus > 8.0 && g->CollapseStage == 0 && !seq(p->CapitalStance, "retrench") && (world->Year + nation->Industriousness) % 3 == 0) {
        Str kind = "";
        if (cov < 0.75 && nation->UrbanFree >= 350.0) {
            kind = "aqueducts";
        } else if (g->SoilFertility < 75.0 || seq(world->ClimatePhase, "Arid Drift")) {
            kind = "canals";
        } else if (nation->GrainStores >= nation->GranaryCapacity() * 0.85 || (nation->IsCoastal && g->Harbors < 16.0)) {
            kind = "harbors";
        } else if (g->Roads < 18.0) {
            kind = "roads";
        }
        if (!seq(kind, "")) {
            CommissionPublicWork(nation, 0, kind);
        }
    }

    // 1d. Dedicated granaries, grain purchases, or market sales.
    GrainBalance gb = EstimateGrainBalance(nation, world, 1.0, -1.0);
    if (gb.Net < 0 && nation->GrainStores + gb.Net < 35.0 && nation->Treasury > 65.0) {
        real buyAmt = 40.0;
        real sev;
        Str sevBlockaderID;
        NavalBlockadeSeverity(nation, world, &sev, &sevBlockaderID);
        if (nation->IsIsland && sev >= 0.55) {
            buyAmt = 20.0;
        } else if (nation->Treasury < 120.0) {
            buyAmt = 20.0;
        }
        BuyGrain(nation, world, buyAmt);
        gb = EstimateGrainBalance(nation, world, 1.0, -1.0);
    } else if (nation->GrainStores >= nation->GranaryCapacity() * 0.90) {
        if (nation->Treasury > 140.0 && nation->Granaries < 4 && g->Forests > 30.0) {
            BuildGranaries(nation, 0);
        } else if (gb.Net > 20.0) {
            real excess = fmin2(60.0, fmax2(15.0, (nation->GrainStores + gb.Net) - nation->GranaryCapacity()));
            SellGrain(nation, world, excess);
        }
    }

    // 2. Land & Soil stewardship
    if (g->SoilFertility < 58.0 && nation->GrainStores > 55.0) {
        p->LandPolicy = "fallow_restoration";
    } else if (nation->GrainStores >= nation->GranaryCapacity() * 0.88 && gb.Net > 18.0 && g->SoilFertility < 95.0) {
        p->LandPolicy = "fallow_restoration";
    } else if (nation->GrainStores >= nation->GranaryCapacity() * 0.88 && gb.Net > 22.0 && cov >= 0.70 && nation->Smallholders > nation->UrbanFree * 1.15) {
        p->LandPolicy = "urban_crafts";
    } else if ((seq(nation->ID, "kratos") || seq(nation->ID, "qart_melqart")) && nation->GrainStores < 70.0) {
        p->LandPolicy = "favor_estates";
    } else if ((seq(nation->ID, "veldria") || seq(nation->ID, "orestia")) && nation->EstateShare > 0.42) {
        p->LandPolicy = "favor_smallholders";
    } else {
        p->LandPolicy = "balanced";
    }

    // 3. Taxation & Coinage
    if (nation->Treasury < 50.0) {
        p->TaxLevel = "heavy";
        if (nation->Treasury < 20.0 && doc.MercenaryReliance >= 0.4) {
            p->CoinPolicy = "mild_debase";
        }
    } else if (nation->Stability < 48.0) {
        p->TaxLevel = "low";
        p->CoinPolicy = "sound_coin";
    } else {
        p->TaxLevel = "moderate";
        p->CoinPolicy = "sound_coin";
    }

    // 4. Slavery, captive policy & tech patronage
    if (nation->SlaveUnrest > 48.0 || nation->SlaveRatio() > 0.42) {
        p->SlaveryPolicy = "restrict_manumit";
        p->CaptivePolicy = "hold_prisoners";
    } else if (nation->Warlikeness >= 8 && nation->SlaveUnrest < 30.0 && nation->SlaveRatio() < 0.35) {
        p->SlaveryPolicy = "expand_slavery";
        p->CaptivePolicy = "enslave";
    } else {
        p->SlaveryPolicy = "status_quo";
        if (nation->SlaveUnrest < 35.0 && nation->SlaveRatio() < 0.32 && !seq(nation->ID, "veldria")) {
            p->CaptivePolicy = "enslave";
        } else {
            p->CaptivePolicy = "hold_prisoners";
        }
    }

    // Manage long-held prisoners so AI realms don't pay camp upkeep indefinitely
    Int heldMil;
    real heldCiv;
    nation->HeldPrisonerCounts(&heldMil, &heldCiv);
    if (heldMil > 0 || heldCiv > 0.01) {
        real pCoin, pGrain;
        nation->PrisonerUpkeep(&pCoin, &pGrain);
        Int eligMil;
        real eligCiv;
        nation->EligiblePrisonerCounts(&eligMil, &eligCiv);
        if ((eligMil > 0 || eligCiv > 0.01) && (nation->Treasury < 140.0 || pCoin >= 12.0) && nation->Stability >= 56.0) {
            Int freed1;
            real freed2, freed3;
            world->FreeEligiblePrisoners(nation->ID, &freed1, &freed2, &freed3);
        } else if (nation->Treasury < 80.0 && pCoin >= 8.0 && nation->SlaveUnrest < 32.0 && nation->SlaveRatio() < 0.28) {
            Int enslaved1;
            real enslaved2;
            world->EnslaveHeldPrisoners(nation->ID, &enslaved1, &enslaved2);
        }
    }

    // 4b. Temples & priesthood policy
    RunAIReligionPolicy(nation, world, rng);

    if (nation->Treasury > 180.0 && nation->Industriousness >= 7) {
        if (nation->SlaveRatio() < 0.32) {
            p->TechPatronage = "generous";
        } else {
            p->TechPatronage = "modest";
        }
    } else if (nation->Treasury < 60.0) {
        p->TechPatronage = "none";
    } else {
        p->TechPatronage = "modest";
    }

    // 5. Army recruitment & fleet building (draws from civilian populace & respects sustainable ceiling)
    Int maxPool = nation->MaxLevyPool(doc);
    Int sustCap = nation->SustainableTroops(world);
    Int effCap = imin(maxPool, imax(sustCap, 2500));
    Int desiredTroops = realToInt(fmin2((real)effCap * 0.75, (real)(3500 + nation->Warlikeness * 800 + (Int)world->EnemiesOf(nation->ID).len() * 2500)));
    if (nation->IsChastened(world)) {
        // Beaten three times running by someone: build a larger army before trying again.
        desiredTroops = realToInt(fmin2((real)effCap * 0.9, (real)(desiredTroops + 3000)));
    }
    if (nation->StandingTroops < desiredTroops && nation->Treasury > 95.0 && nation->GrainStores > 45.0) {
        Int recruit = imin(1500, desiredTroops - nation->StandingTroops);
        while (recruit >= 400) {
            real costCoin, costGrain;
            nation->QuoteRecruitCost(recruit, nation->ServiceTerm, &costCoin, &costGrain);
            if (nation->Treasury > costCoin + 45.0 && nation->GrainStores > costGrain + 20.0) {
                OkMsg okR = RecruitTroops(nation, recruit);
                if (okR.ok) {
                    break;
                }
            }
            recruit -= 300;
        }
    }

    // 5b. Drill. Recruits dilute training, so a realm that never drills sinks to a raw rabble.
    runAIDrill(nation, world);

    // 5c. Mounted wings (fast horsemen & war-chariots) when prosperous.
    if (nation->Treasury > 170.0 && nation->GrainStores > 75.0 && g->LastSurplus > 6.0) {
        Int maxCav = MaxFastCavalry(nation, world);
        real cavRatio = 0.45;
        if (doc.Cavalry >= 1.10 || seq(nation->ID, "ardasha") || seq(nation->ID, "qart_melqart")) {
            cavRatio = 0.72;
        }
        Int desiredCav = realToInt((real)maxCav * cavRatio);
        if (nation->FastCavalry + 150 <= desiredCav) {
            Int addCav = imin(300, desiredCav - nation->FastCavalry);
            real costC, costG;
            QuoteFastCavalryCost(nation, world, addCav, &costC, &costG);
            if (nation->Treasury > costC + 110.0 && nation->GrainStores > costG + 50.0) {
                RecruitFastCavalry(nation, world, addCav);
            }
        }
        if (seq(nation->ID, "ardasha") || seq(nation->ID, "solyma") || seq(nation->ID, "veldria")) {
            Int maxCh = MaxChariots(nation);
            Int desiredCh = realToInt((real)maxCh * 0.65);
            if (nation->Chariots + 3 <= desiredCh && g->Forests > 30.0 && g->MineReserves > 20.0) {
                Int addCh = imin(5, desiredCh - nation->Chariots);
                if (nation->Treasury > (real)addCh * ChariotBuildCoin + 110.0 && nation->GrainStores > (real)addCh * ChariotBuildGrain + 50.0) {
                    BuildChariots(nation, world, addCh);
                }
            }
        }
    }

    real extraGrain, extraCoin;
    bool hasTimberPartner, hasOrePartner;
    TradeEndowmentBonuses(nation, world, &extraGrain, &extraCoin, &hasTimberPartner, &hasOrePartner);
    real minShipForests = 40.0;
    if (hasTimberPartner) {
        minShipForests = 25.0;
    }
    real blockadeSev;
    Str blockaderID;
    NavalBlockadeSeverity(nation, world, &blockadeSev, &blockaderID);
    bool underBlockade = blockadeSev >= 0.20;
    if (nation->IsCoastal && g->Forests > minShipForests) {
        if (underBlockade && nation->Fleet < 30 && nation->Treasury > 80.0) {
            Int ships = imin(6, realToInt((nation->Treasury - 40.0) / 16.0));
            if (ships > 0) {
                BuildWarships(nation, ships, world);
            }
        } else if (doc.Naval >= 1.2 && nation->Fleet < 40 && nation->Treasury > 140.0) {
            Int ships = imin(6, realToInt((nation->Treasury - 100.0) / 16.0));
            if (ships > 0) {
                BuildWarships(nation, ships, world);
            }
        }
    }

    // Adjust supply stance for active campaigns when home granaries run low.
    for (int ci = 0; ci < world->Campaigns.len(); ci++) {
        Campaign *c = world->Campaigns[ci];
        if (!seq(c->AttackerID, nation->ID)) {
            continue;
        }
        if (nation->GrainStores < 22.0) {
            c->SupplyMode = "forage";
        } else if (nation->GrainStores >= 45.0 && seq(c->SupplyMode, "forage")) {
            c->SupplyMode = "depot";
        }
    }

    // Occasional AI military reform if rich and lagging
    // PORT-NOTE: ReformTargetID is a Str here ("" for Go's nil *string).
    if (seq(nation->ReformTargetID, "") && world->Year >= 12 && nation->Treasury > 360.0 && rng->Float64() < 0.04) {
        if (seq(nation->DoctrineID, "frontier")) {
            StartMilitaryReform(nation, "roman"); // on the same terms as the player
            notes.push(sfmt("%s began sweeping military reforms toward Manipular Citizen-Levy cohorts.", nation->ShortName));
        }
    }

    return notes;
}

StrList declareAIWar(WorldState *world, Str attackerID, Str targetID) {
    world->RemoveTradePact(attackerID, targetID);
    world->RemoveAlliance(attackerID, targetID);
    Str tids[2];
    tids[0] = attackerID;
    tids[1] = targetID;
    for (int ti = 0; ti < 2; ti++) {
        Str tid = tids[ti];
        if (world->Tributes.has(tid)) {
            Tribute info = world->Tributes.get(tid);
            if (seq(info.Overlord, attackerID) || seq(info.Overlord, targetID)) {
                world->Tributes.del(tid);
            }
        }
    }
    if (!world->AtWar(attackerID, targetID)) {
        // PORT-NOTE: the ids were passed in, so the stored pair takes the canonical literals.
        world->Wars.push(MakePair(nationKey(attackerID), nationKey(targetID)));
    }
    world->SetRelation(attackerID, targetID, imin(-40, world->Relations.get(attackerID, targetID) - 60));
    return CallDefensiveAllies(world, attackerID, targetID);
}

// PORT-NOTE: Go returns pointers to local RouteInfo values (&pRoute, &r, &bRoute), which Go
// moves to the heap. newRouteInfo copies a route into the tmp arena (as a one-item List) and
// returns its address, so the pointer handed back stays good after the function returns.
LOCAL RouteInfo *newRouteInfo(const RouteInfo &r) {
    List<RouteInfo> hold;
    hold.push(r);
    return &hold[0];
}

// How many soldiers go by a route: by sea, no more than the ships can carry.
LOCAL Int ResolveAITransit_going(const RouteInfo &r, Int commit, Int availShips) {
    if (r.NeedsSea) {
        Int carried, sent;
        loadShips(commit, availShips, &carried, &sent);
        return carried;
    }
    return commit;
}

LOCAL bool ResolveAITransit_routeWillingAI(const RouteInfo &r, WorldState *world, Str nid, Str enemyID) {
    for (int i = 0; i < r.TransitIDs.len(); i++) {
        Str m = r.TransitIDs[i];
        OkMsg ok = EvaluateTransitPermission(world, nid, enemyID, m);
        if (!ok.ok) {
            return false;
        }
    }
    return true;
}

LOCAL Int ResolveAITransit_routeMinRel(const RouteInfo &r, WorldState *world, Str nid) {
    Int minRel = 100;
    bool hasAlive = false;
    for (int i = 0; i < r.TransitIDs.len(); i++) {
        Str m = r.TransitIDs[i];
        if (world->Nations.get(m)->Alive) {
            hasAlive = true;
            Int rel = world->Relations.get(nid, m);
            if (rel < minRel) {
                minRel = rel;
            }
        }
    }
    if (!hasAlive) {
        return 100;
    }
    return minRel;
}

// What the comparison that sorts willingAI captured.
struct ResolveAITransit_sortCtx {
    WorldState *world;
    Str nid;
};

// The comparison that sorts willingAI: true when Go's comparison is negative.
LOCAL bool ResolveAITransit_routeLess(const RouteInfo &a, const RouteInfo &b, void *ctx) {
    ResolveAITransit_sortCtx *c = (ResolveAITransit_sortCtx *)ctx;
    if (a.NeedsSea != b.NeedsSea) {
        if (!a.NeedsSea) {
            return true;
        }
        return false;
    }
    // cmp.Compare(routeMinRel(b), routeMinRel(a)) < 0
    Int relB = ResolveAITransit_routeMinRel(b, c->world, c->nid);
    Int relA = ResolveAITransit_routeMinRel(a, c->world, c->nid);
    return relB < relA;
}

// ResolveAITransit negotiates transit permission for a non-adjacent AI campaign.
// Returns (effectiveTargetID, chosenRoute, notes).
void ResolveAITransit(WorldState *world, Str nid, Str enemyID, Int commit, Int availShips, RNG *rng, TransitPromptFn transitPrompt, Str *out1, RouteInfo * *out2, StrList *out3) {
    Nation *nation = world->Nations.get(nid);
    Nation *enemy = world->Nations.get(enemyID);
    List<RouteInfo> routes = FindTransitRoutes(nid, enemyID, canCarryInvasion(availShips));
    if (routes.len() == 0) {
        *out1 = "";
        *out2 = 0;
        *out3 = StrList();
        return;
    }

    Str playerID = world->PlayerID;
    Nation *player = world->Nations.get(playerID);

    List<RouteInfo> aiOnlyRoutes, playerRoutes;
    for (int ri = 0; ri < routes.len(); ri++) {
        const RouteInfo &r = routes[ri];
        if (slContains(r.TransitIDs, playerID)) {
            playerRoutes.push(r);
        } else {
            aiOnlyRoutes.push(r);
        }
    }

    List<RouteInfo> willingAI;
    for (int ri = 0; ri < aiOnlyRoutes.len(); ri++) {
        const RouteInfo &r = aiOnlyRoutes[ri];
        if (ResolveAITransit_routeWillingAI(r, world, nid, enemyID)) {
            willingAI.push(r);
        }
    }
    // PORT-NOTE: slices.SortFunc (not stable). Two realms that do not touch have at most five
    // shortest routes between them, so the list never passes 12 items and Go sorts it by
    // insertion, as sortStableCtx does.
    ResolveAITransit_sortCtx sortCtx;
    sortCtx.world = world;
    sortCtx.nid = nid;
    sortStableCtx(willingAI.p, willingAI.len(), ResolveAITransit_routeLess, (void *)&sortCtx);

    RouteInfo *bestWillingAI = 0;
    if (willingAI.len() > 0) {
        bestWillingAI = &willingAI[0];
    }

    if (bestWillingAI != 0) {
        bool allPlayerSea = true;
        for (int ri = 0; ri < playerRoutes.len(); ri++) {
            const RouteInfo &r = playerRoutes[ri];
            if (!r.NeedsSea) {
                allPlayerSea = false;
                break;
            }
        }
        bool preferAIRoute = playerRoutes.len() == 0 ||
            !player->Alive ||
            world->AtWar(nid, playerID) ||
            (!bestWillingAI->NeedsSea && allPlayerSea);
        if (!preferAIRoute) {
            Str aiMid = bestWillingAI->TransitIDs[0];
            if (world->IsAllied(nid, aiMid) || world->Relations.get(nid, aiMid) >= world->Relations.get(nid, playerID) + 10) {
                preferAIRoute = true;
            }
        }
        if (preferAIRoute) {
            StrList livingMids;
            for (int mi = 0; mi < bestWillingAI->TransitIDs.len(); mi++) {
                Str m = bestWillingAI->TransitIDs[mi];
                if (world->Nations.get(m)->Alive) {
                    livingMids.push(world->Nations.get(m)->ShortName);
                }
            }
            Str viaStr = "";
            if (livingMids.len() > 0) {
                viaStr = scat(" through ", sjoin(livingMids, ", "));
            }
            StrList notes;
            notes.push(sfmt("%s secured passage%s to march %s troops against %s.", nation->ShortName, viaStr, FormatComma(ResolveAITransit_going(*bestWillingAI, commit, availShips)), enemy->ShortName));
            *out1 = enemyID;
            *out2 = bestWillingAI;
            *out3 = notes;
            return;
        }
    }

    if (playerRoutes.len() > 0 && player->Alive && !world->AtWar(nid, playerID)) {
        RouteInfo pRoute = playerRoutes[0];
        bool otherOK = true;
        for (int mi = 0; mi < pRoute.TransitIDs.len(); mi++) {
            Str m = pRoute.TransitIDs[mi];
            if (seq(m, playerID)) {
                continue;
            }
            OkMsg ok = EvaluateTransitPermission(world, nid, enemyID, m);
            if (!ok.ok) {
                otherOK = false;
                break;
            }
        }
        if (otherOK) {
            bool canGoAround = bestWillingAI != 0;
            bool granted;
            if (transitPrompt != 0) {
                granted = transitPrompt(nid, enemyID, ResolveAITransit_going(pRoute, commit, availShips), canGoAround);
            } else {
                OkMsg perm = EvaluateTransitPermission(world, nid, enemyID, playerID);
                granted = perm.ok;
            }

            if (granted) {
                world->AdjustRelation(playerID, nid, 8);
                world->AdjustRelation(playerID, enemyID, -12);
                StrList notes;
                notes.push(sfmt("PASSAGE GRANTED: %s marched %s troops through %s toward %s (relations: %s +8, %s -12).",
                    nation->ShortName, FormatComma(ResolveAITransit_going(pRoute, commit, availShips)), player->ShortName, enemy->ShortName, nation->ShortName, enemy->ShortName));
                *out1 = enemyID;
                *out2 = newRouteInfo(pRoute);
                *out3 = notes;
                return;
            }

            // Player denied passage
            world->AdjustRelation(playerID, nid, -10);
            world->AdjustRelation(playerID, enemyID, 6);

            if (bestWillingAI != 0) {
                StrList altNames;
                for (int mi = 0; mi < bestWillingAI->TransitIDs.len(); mi++) {
                    Str m = bestWillingAI->TransitIDs[mi];
                    if (world->Nations.get(m)->Alive) {
                        altNames.push(world->Nations.get(m)->ShortName);
                    }
                }
                StrList notes;
                notes.push(sfmt("PASSAGE DENIED: Barred from %s, %s marched around through %s to reach %s (relations: %s -10, %s +6).",
                    player->ShortName, nation->ShortName, sjoin(altNames, ", "), enemy->ShortName, nation->ShortName, enemy->ShortName));
                *out1 = enemyID;
                *out2 = bestWillingAI;
                *out3 = notes;
                return;
            }

            Int playerHome = world->HomeTroops(playerID);
            bool directToPlayer = IsDirectNeighbor(nid, playerID);
            RouteInfo *directRoute = 0;
            if (directToPlayer) {
                RouteInfo r = GetRouteInfo(nid, playerID);
                directRoute = newRouteInfo(r);
            }
            bool canReachPlayer = directRoute != 0 && (!seq(directRoute->Route, "sea") || availShips >= ShipsNeeded(commit));
            bool canForce = canReachPlayer &&
                world->TruceYears(nid, playerID) == 0 &&
                !world->IsAllied(nid, playerID) &&
                nation->Warlikeness >= 7 &&
                world->Relations.get(nid, playerID) <= -5 &&
                world->EnemiesOf(nid).len() <= 2 &&
                commit >= imax(2000, realToInt((real)playerHome * 0.90));
            real forceProb = 0.30;
            if (world->Relations.get(nid, playerID) <= -25) {
                forceProb = 0.55;
            }
            if (canForce && rng->Float64() < forceProb) {
                StrList allyNotes = declareAIWar(world, nid, playerID);
                StrList notes;
                notes.push(sfmt("PASSAGE FORCED! Defying %s's refusal, %s crossed your frontier in arms with %s troops under %s, kindling open war!",
                    player->ShortName, nation->Name, FormatComma(commit), nation->General.Name));
                notes.append(allyNotes);
                *out1 = playerID;
                *out2 = directRoute;
                *out3 = notes;
                return;
            }

            StrList notes;
            notes.push(sfmt("PASSAGE BLOCKED: Respecting %s's refusal, %s called off its march against %s (relations: %s -10, %s +6).",
                player->ShortName, nation->ShortName, enemy->ShortName, nation->ShortName, enemy->ShortName));
            *out1 = "";
            *out2 = 0;
            *out3 = notes;
            return;
        }
    }

    if (aiOnlyRoutes.len() > 0 && nation->Warlikeness >= 8 && world->EnemiesOf(nid).len() <= 1) {
        for (int ri = 0; ri < aiOnlyRoutes.len(); ri++) {
            const RouteInfo &r = aiOnlyRoutes[ri];
            Str blockerID = r.TransitIDs[0];
            Nation *blocker = world->Nations.get(blockerID);
            if (blocker->Alive &&
                IsDirectNeighbor(nid, blockerID) &&
                !world->IsAllied(nid, blockerID) &&
                world->TruceYears(nid, blockerID) == 0 &&
                world->Relations.get(nid, blockerID) <= -15 &&
                commit >= imax(2500, realToInt((real)blocker->StandingTroops * 1.25))) {
                RouteInfo bRoute = GetRouteInfo(nid, blockerID);
                if ((!seq(bRoute.Route, "sea") || availShips >= ShipsNeeded(commit)) && rng->Float64() < 0.20) {
                    StrList allyNotes = declareAIWar(world, nid, blockerID);
                    StrList notes;
                    notes.push(sfmt("PASSAGE FORCED: Denied transit by %s, %s marched across their border with %s troops, sparking war!",
                        blocker->ShortName, nation->ShortName, FormatComma(commit)));
                    notes.append(allyNotes);
                    *out1 = blockerID;
                    *out2 = newRouteInfo(bRoute);
                    *out3 = notes;
                    return;
                }
            }
        }
    }

    *out1 = "";
    *out2 = 0;
    *out3 = StrList();
}

// PORT-NOTE: Go declares scoredTarget inside RunAIDiplomacyAndCampaigns; a type used as a
// template argument must be at file scope.
struct scoredTarget {
    real score;
    Str id;
    bool religiousPretext;

    scoredTarget() : score(0), id(""), religiousPretext(false) {}
};

// The comparison that sorts targets, best score first: true when Go's
// cmp.Compare(b.score, a.score) is negative (cmp.Compare puts NaN below every number).
LOCAL bool RunAIDiplomacyAndCampaigns_targetLess(const scoredTarget &a, const scoredTarget &b) {
    bool aNaN = goIsNaN(a.score);
    bool bNaN = goIsNaN(b.score);
    if (bNaN) {
        return !aNaN;
    }
    if (aNaN) {
        return false;
    }
    return b.score < a.score;
}

// RunAIDiplomacyAndCampaigns handles AI trade pacts, alliances, war declarations, campaigns, and peace treaties.
StrList RunAIDiplomacyAndCampaigns(WorldState *world, RNG *rng, TransitPromptFn transitPrompt, EnvoyPromptFn envoyPrompt) {
    StrList allNotes;
    // PORT-NOTE: Go's map[NationPair]bool and map[[2]string]bool are NationMatrix<bool> scratch
    // tables here: m[pair] is m.get(pair.a, pair.b), and m[{who, whom}] is m.get(who, whom).
    NationMatrix<bool> newlyDeclared;
    newlyDeclared.make();
    NationMatrix<bool> newlyLaunched;
    newlyLaunched.make();
    // What each beaten realm has decided this year about each foe that beat it: true means it
    // believes it can now win and will march again; false means it holds back.
    NationMatrix<bool> willReengage; // who, against whom
    willReengage.make();

    // PORT-NOTE: Go's AliveNations() is a lazy iterator: it takes the ordered ids once and tests
    // each realm's Alive only when it reaches it. The loop below does the same (rather than
    // taking AliveNationIDs() up front), so a realm that falls while an earlier one is acting
    // is passed over exactly as in Go.
    StrList nationIDs = world->OrderedNationIDs();
    for (int ni = 0; ni < nationIDs.len(); ni++) {
        Str nid = nationIDs[ni];
        Nation *nation = world->Nations.get(nid);
        if (!nation->Alive) {
            continue;
        }
        if (seq(nid, world->PlayerID)) {
            continue;
        }
        StrList neighbors;
        StrList orderedNeighbors = OrderedNeighbors(nid);
        for (int i = 0; i < orderedNeighbors.len(); i++) {
            Str nb = orderedNeighbors[i];
            Nation *n = world->Nations.get(nb);
            if (n != 0 && n->Alive) {
                neighbors.push(nb);
            }
        }
        if (neighbors.len() == 0) {
            continue;
        }
        StrList nationNotes;
        {
            TmpCarry carry;
            StrList chronicleNotes;

            // 0. Envoys and agents: gifts, proposals, ransom, and covert work (see envoys.go).
        List<NationPair> warsBefore = world->Wars.toList();
        StrList envoyNotes = runAIEnvoys(world, nation, neighbors, rng, envoyPrompt);
        chronicleNotes.append(envoyNotes);
        for (int i = 0; i < world->Wars.len(); i++) {
            NationPair pair = world->Wars[i];
            if (!warsBefore.contains(pair)) {
                newlyDeclared.set(pair.a, pair.b, true); // a plot exposed this year led to war: no march or peace until next year
            }
        }

        // 1. Trade pacts with friendly neighbors
        if (world->TradePartnersOf(nid).len() < 3 && rng->Float64() < 0.18) {
            StrList candidates;
            for (int i = 0; i < neighbors.len(); i++) {
                Str nb = neighbors[i];
                if (!world->AtWar(nid, nb) && !world->HasTradePact(nid, nb) && world->Relations.get(nid, nb) >= 12 && !seq(nb, world->PlayerID)) {
                    candidates.push(nb);
                }
            }
            if (candidates.len() > 0) {
                Str partner = rngPick(rng, candidates);
                world->TradePacts.push(MakePair(nationKey(nid), nationKey(partner)));
                world->AdjustRelation(nid, partner, 8);
                chronicleNotes.push(sfmt("%s and %s concluded a trade pact.", nation->ShortName, world->Nations.get(partner)->ShortName));
            }
        }

        // 1b. Defensive alliances with very friendly neighbors
        if (world->AlliesOf(nid).len() < 2 && rng->Float64() < 0.14) {
            StrList allyCandidates;
            for (int i = 0; i < neighbors.len(); i++) {
                Str nb = neighbors[i];
                if (!seq(nb, world->PlayerID) && !world->AtWar(nid, nb) && !world->IsAllied(nid, nb) &&
                    world->Relations.get(nid, nb) >= 22 && world->AllianceStrain(nid, nb) == 0 && world->AlliesOf(nb).len() < 2) {
                    allyCandidates.push(nb);
                }
            }
            if (allyCandidates.len() > 0) {
                Str partner = rngPick(rng, allyCandidates);
                world->Alliances.push(MakePair(nationKey(nid), nationKey(partner)));
                world->AdjustRelation(nid, partner, 10);
                chronicleNotes.push(sfmt("ALLIANCE FORGED: %s and %s swore a Defensive Alliance!", nation->ShortName, world->Nations.get(partner)->ShortName));
            }
        }

        // 1c. Intolerant monotheistic friction with rival-faith neighbors
        ReligionSpec myRelSpec = Religions(nation->Religion.StateReligionID);
        if (myRelSpec.Intolerant && nation->Religion.PriesthoodInfluence >= 55.0 && rng->Float64() < 0.14) {
            for (int i = 0; i < neighbors.len(); i++) {
                Str nb = neighbors[i];
                Nation *other = world->Nations.get(nb);
                if (other != 0 && other->Alive &&
                    !world->AtWar(nid, nb) && !world->IsAllied(nid, nb) &&
                    !ReligionsShareParent(nation->Religion.StateReligionID, other->Religion.StateReligionID)) {
                    world->AdjustRelation(nid, nb, -2);
                    break;
                }
            }
        }

        // 1d. AI realms pay ransom to recover their captured priests from other AI realms
        StrList holderIDs = world->OrderedNationIDs();
        for (int hi = 0; hi < holderIDs.len(); hi++) {
            Str holderID = holderIDs[hi];
            if (seq(holderID, nid) || seq(holderID, world->PlayerID)) {
                continue;
            }
            Int heldP = world->GetCapturedPriests(holderID, nid);
            if (heldP <= 0) {
                continue;
            }
            Nation *holder = world->Nations.get(holderID);
            if (holder == 0 || !holder->Alive) {
                continue;
            }
            real cost = RoundTo((real)heldP * PriestRansomCoin, 1);
            real avail = nation->Treasury * 0.50 + nation->Religion.TempleWealth * 0.60;
            if (avail >= cost && rng->Float64() < 0.65) {
                real fromT = fmin2(nation->Religion.TempleWealth * 0.60, cost);
                nation->Religion.TempleWealth -= fromT;
                real fromTreas = fmin2(nation->Treasury, cost - fromT);
                nation->Treasury -= fromTreas;
                holder->Treasury += fromT + fromTreas;
                world->ReleaseCapturedPriests(holderID, nid, heldP);
                chronicleNotes.push(sfmt(
                    "%s ransomed %ld captured %s home from %s for %.0f coin.",
                    nation->ShortName, heldP, Pluralize(heldP, "priest", "priests"), holder->ShortName, fromT + fromTreas));
            }
        }

        // 1e. Tributary defiance / rebellion against a weakened or overstretched overlord once truce expires
        if (world->Tributes.has(nid)) {
            Tribute trib = world->Tributes.get(nid);
            Nation *overlord = world->Nations.get(trib.Overlord);
            if (overlord != 0 && overlord->Alive && world->TruceYears(nid, overlord->ID) == 0 && !world->AtWar(nid, overlord->ID)) {
                bool overlordWeak = overlord->Greer.CollapseStage >= 2 ||
                    overlord->Prestige < 42.0 ||
                    world->EnemiesOf(overlord->ID).len() >= 2 ||
                    (real)overlord->StandingTroops < (real)nation->StandingTroops * 1.10;
                if (overlordWeak && nation->StandingTroops >= 2500 && nation->Stability >= 42.0) {
                    real defyChance = Clamp(0.18 + (real)nation->Warlikeness * 0.025 + (real)overlord->Greer.CollapseStage * 0.07, 0.15, 0.60);
                    if (rng->Float64() < defyChance) {
                        world->Tributes.del(nid);
                        if (seq(overlord->ID, world->PlayerID)) {
                            EnvoyProposal proposal;
                            proposal.Kind = "tribute";
                            proposal.FromID = nid;
                            proposal.Title = "Tribute refused";
                            proposal.Text = sfmt("Envoys from %s declare that their chests will yield no further tribute to %s. Letting the tribute lapse costs renown; enforcing it means immediate war.", nation->Name, overlord->ShortName);
                            proposal.Accept = "Let the tribute lapse";
                            proposal.Refuse = "Enforce tribute by war";
                            bool accepted = askEnvoy(envoyPrompt, proposal);
                            if (accepted) {
                                overlord->Prestige = Clamp(overlord->Prestige - 6.0, 0.0, 100.0);
                                world->AdjustRelation(nid, overlord->ID, -6);
                                chronicleNotes.push(sfmt(
                                    "ENVOYS: %s refused further tribute to %s; %s let the obligation lapse.",
                                    nation->ShortName, overlord->ShortName, overlord->ShortName));
                            } else {
                                StrList allyNotes = declareAIWar(world, overlord->ID, nid);
                                NationPair declared = MakePair(overlord->ID, nid);
                                newlyDeclared.set(declared.a, declared.b, true);
                                StrList allyIDs = world->AlliesOf(nid);
                                for (int ai = 0; ai < allyIDs.len(); ai++) {
                                    Str allyID = allyIDs[ai];
                                    NationPair allyPair = MakePair(overlord->ID, allyID);
                                    newlyDeclared.set(allyPair.a, allyPair.b, true);
                                }
                                chronicleNotes.push(sfmt(
                                    "WAR DECLARED! When %s defied %s and withheld tribute, %s took up arms to enforce submission!",
                                    nation->ShortName, overlord->ShortName, overlord->Name));
                                chronicleNotes.append(allyNotes);
                            }
                        } else {
                            overlord->Prestige = Clamp(overlord->Prestige - 5.0, 0.0, 100.0);
                            if (overlord->Warlikeness >= 6 && (real)overlord->StandingTroops >= (real)nation->StandingTroops * 0.85 && world->EnemiesOf(overlord->ID).len() <= 1) {
                                StrList allyNotes = declareAIWar(world, overlord->ID, nid);
                                NationPair declared = MakePair(overlord->ID, nid);
                                newlyDeclared.set(declared.a, declared.b, true);
                                StrList allyIDs = world->AlliesOf(nid);
                                for (int ai = 0; ai < allyIDs.len(); ai++) {
                                    Str allyID = allyIDs[ai];
                                    NationPair allyPair = MakePair(overlord->ID, allyID);
                                    newlyDeclared.set(allyPair.a, allyPair.b, true);
                                }
                                chronicleNotes.push(sfmt(
                                    "WAR DECLARED! %s defied %s and withheld tribute, sparking a punitive war!",
                                    nation->ShortName, overlord->ShortName));
                                chronicleNotes.append(allyNotes);
                            } else {
                                world->AdjustRelation(nid, overlord->ID, -8);
                                chronicleNotes.push(sfmt(
                                    "TRIBUTARY DEFIANCE: %s refused further tribute to weakened %s, who lacked the strength to enforce it.",
                                    nation->ShortName, overlord->ShortName));
                            }
                        }
                    }
                }
            }
        }

        // 2. Consider declaring war
        if (world->EnemiesOf(nid).len() == 0 && nation->Stability > 46.0 && nation->StandingTroops >= 4000 && nation->GrainStores > 35.0) {
            real warDrive = ((real)nation->Warlikeness / 10.0) * 0.18;
            if ((nation->Greer.CollapseStage == 1 || nation->Greer.CollapseStage == 2) && nation->Warlikeness >= 6) {
                warDrive += 0.06;
            }
            if (myRelSpec.UrgesConquest && nation->Religion.PriesthoodInfluence >= 55.0) {
                warDrive += 0.04;
            }
            if (nation->Design != 0 || rng->Float64() < warDrive) {
                List<scoredTarget> targets;
                for (int i = 0; i < neighbors.len(); i++) {
                    Str nb = neighbors[i];
                    if (world->IsAllied(nid, nb) || world->TruceYears(nid, nb) > 0) {
                        continue;
                    }
                    // No war of choice against a realm it lacks the ships to reach.
                    if (world->CampaignRoute(nid, nb, "conquer_border", "").NeedsSea && !canCarryInvasion(nation->Fleet)) {
                        continue;
                    }
                    Int rel = world->Relations.get(nid, nb);
                    Nation *targetN = world->Nations.get(nb);
                    // Beaten three times running by this neighbour: no new war until the army can face it.
                    Int couldLand = world->canLand(nid, nb, realToInt((real)nation->StandingTroops * 0.8), nation->Fleet);
                    if (!ReadyToAttack(world, nation, targetN, couldLand)) {
                        continue;
                    }
                    Int allyTroops = 0;
                    StrList nbAllies = world->AlliesOf(nb);
                    for (int ai = 0; ai < nbAllies.len(); ai++) {
                        Str a = nbAllies[ai];
                        if (!seq(a, nid) && !world->IsAllied(a, nid) && world->AllianceStrain(nb, a) == 0) {
                            allyTroops += world->Nations.get(a)->StandingTroops;
                        }
                    }
                    real score = (real)(-rel) + (real)(nation->StandingTroops - targetN->StandingTroops) / 300.0 - (real)allyTroops / 450.0;
                    if (targetN->Greer.CollapseStage >= 2) {
                        score += 18.0;
                    }
                    // A neighbour whose people follow our faith in numbers is easier prey.
                    real share;
                    Str faith;
                    FaithFollowing(targetN, nation, &share, &faith);
                    if (share >= 0.08) {
                        score += share * 40.0 * Religions(faith).Zeal;
                    }
                    bool relPretext = false;
                    if (myRelSpec.UrgesConquest && nation->Religion.PriesthoodInfluence >= 55.0 &&
                        !ReligionsShareParent(nation->Religion.StateReligionID, targetN->Religion.StateReligionID)) {
                        score += 14.0;
                        relPretext = true;
                    }
                    if (score > 6.0) {
                        scoredTarget st;
                        st.score = score;
                        st.id = nb;
                        st.religiousPretext = relPretext;
                        targets.push(st);
                    }
                }
                if (targets.len() > 0) {
                    // PORT-NOTE: slices.SortFunc (not stable); a realm has at most six neighbours,
                    // so Go sorts the list by insertion, as sortStable does.
                    sortStable(targets.p, targets.len(), RunAIDiplomacyAndCampaigns_targetLess);
                    // A cunning realm does not declare at once. It settles on its victim, prepares in
                    // secret for a year or two (see envoys.go), and declares when ready. A realm with a
                    // design in hand goes through with it only if the victim still looks worth attacking.
                    scoredTarget pick = targets[0];
                    bool proceed = true;
                    WarDesign *d = nation->Design;
                    if (d != 0) {
                        bool found = false;
                        for (int ti = 0; ti < targets.len(); ti++) {
                            scoredTarget t = targets[ti];
                            if (seq(t.id, d->TargetID)) {
                                pick = t;
                                found = true;
                            }
                        }
                        bool due = world->Year >= d->Since + d->ReadyIn;
                        if (!found) {
                            proceed = false;
                            if (due) {
                                nation->Design = 0; // the chance has passed
                            }
                        } else if (!due) {
                            proceed = false;
                        } else {
                            nation->Design = 0;
                        }
                    } else if (rng->Float64() < (real)nation->Guile / 12.0 && canSpend(nation, 60.0)) {
                        // PORT-NOTE: trace("design", nid, pick.id) is a call to a test hook; dropped.
                        WarDesign design;
                        design.TargetID = nationKey(pick.id);
                        design.Since = world->Year;
                        design.ReadyIn = 1;
                        nation->DesignStore = design;
                        nation->Design = &nation->DesignStore;
                        if (nation->Guile >= 7 && rng->Float64() < 0.5) {
                            nation->Design->ReadyIn = 2;
                        }
                        proceed = false;
                    }
                    if (proceed) {
                        // PORT-NOTE: trace("declare", nid, pick.id) is a call to a test hook; dropped.
                        Str targetID = pick.id;
                        bool isReligiousPretext = pick.religiousPretext;
                        world->RemoveTradePact(nid, targetID);
                        Str tids[2];
                        tids[0] = nid;
                        tids[1] = targetID;
                        for (int ti = 0; ti < 2; ti++) {
                            Str tid = tids[ti];
                            if (world->Tributes.has(tid)) {
                                Tribute info = world->Tributes.get(tid);
                                if (seq(info.Overlord, nid) || seq(info.Overlord, targetID)) {
                                    world->Tributes.del(tid);
                                }
                            }
                        }
                        NationPair pair = MakePair(nationKey(nid), nationKey(targetID));
                        world->Wars.push(pair);
                        world->SetRelation(nid, targetID, imin(-40, world->Relations.get(nid, targetID) - 60));
                        newlyDeclared.set(pair.a, pair.b, true);

                        Int alreadyTroops = 0;
                        Int alreadyShips = 0;
                        for (int ci = 0; ci < world->Campaigns.len(); ci++) {
                            Campaign *c = world->Campaigns[ci];
                            if (seq(c->AttackerID, nid)) {
                                alreadyTroops += c->TroopsCommitted;
                                alreadyShips += c->FleetCommitted;
                            }
                        }
                        alreadyTroops += world->TroopsOnRoadHome(nid);
                        alreadyShips += world->FleetOnRoadHome(nid);
                        Int availTroops = imax(0, nation->StandingTroops - alreadyTroops);
                        Int availShips = imax(0, nation->Fleet - alreadyShips);
                        RouteInfo route = world->CampaignRoute(nid, targetID, "conquer_border", "");
                        RouteInfo frontierRoute;
                        Str frontierProvince;
                        bool byFrontier;
                        world->FrontierRoute(nid, targetID, &frontierRoute, &frontierProvince, &byFrontier);
                        bool canStrikeNow = availTroops >= 2500 && nation->GrainStores > 30.0 && !(seq(route.Route, "sea") && !canCarryInvasion(availShips));
                        real surpriseChance = 0.0;
                        if (nation->Warlikeness >= 7) {
                            surpriseChance = 0.25;
                        } else if (nation->Warlikeness >= 5) {
                            surpriseChance = 0.12;
                        }
                        if (canStrikeNow && rng->Float64() < surpriseChance) {
                            Int commit = realToInt((real)availTroops * rng->Uniform(0.55, 0.78));
                            Int fleetCommit = 0;
                            if (seq(route.Route, "sea")) {
                                Int carried, sent;
                                loadShips(commit, availShips, &carried, &sent);
                                commit = carried;
                                fleetCommit = sent;
                            }
                            fleetCommit = imin(fleetCommit, availShips);
                            Str objective = rngPick(rng, strList("raid", "conquer_border", (Str)0));
                            if (seq(route.Route, "sea") && rng->Float64() < 0.5) {
                                objective = "naval_raid";
                            }
                            Str terrain = route.Terrain;
                            if (seq(objective, "naval_raid") && world->Nations.get(targetID)->IsCoastal) {
                                terrain = "coastal";
                            }
                            Str cmdName = PickCampaignCommander(world, nation);
                            Str supMode = "depot";
                            if (nation->GrainStores < 22.0) {
                                supMode = "forage";
                            }
                            Int cavCommit, chCommit;
                            attachMountedToCampaign(world, nation, objective, commit, availTroops, &cavCommit, &chCommit);
                            Campaign *camp = world->allocCampaign();
                            camp->ID = keep(sfmt("C%ld", world->NextCampaignNum));
                            camp->AttackerID = nationKey(nid);
                            camp->DefenderID = nationKey(targetID);
                            camp->Objective = objective;
                            camp->TroopsCommitted = commit;
                            camp->CavalryCommitted = cavCommit;
                            camp->ChariotsCommitted = chCommit;
                            camp->FleetCommitted = fleetCommit;
                            camp->DistanceYears = route.Distance;
                            camp->MarchYearsLeft = imax(0, route.Distance - 1);
                            camp->Terrain = keep(terrain);
                            camp->Frontier = byFrontier;
                            camp->GeneralName = keep(cmdName);
                            camp->SupplyLevel = 100.0;
                            camp->SupplyMode = supMode;
                            camp->SurpriseAttack = route.Distance <= 1; // an army a year on the road surprises no one
                            camp->TransitPath.push(nationKey(nid));
                            camp->TransitPath.push(nationKey(targetID));
                            world->NextCampaignNum++;
                            world->Campaigns.push(camp);
                            newlyLaunched.set(pair.a, pair.b, true);
                            chronicleNotes.push(sfmt(
                                "SURPRISE ATTACK! %s broke the peace without warning and struck %s with %s troops under %s (%s)!",
                                nation->Name, world->Nations.get(targetID)->Name, FormatComma(commit), cmdName, FormatObjective(objective)));
                        } else if (isReligiousPretext) {
                            nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 8.0, 0.0, 100.0);
                            chronicleNotes.push(sfmt(
                                "WAR DECLARED! At the urging of %s to spread %s and win new provinces, %s declared war upon %s!",
                                nation->Religion.PriesthoodName, myRelSpec.ShortName, nation->Name, world->Nations.get(targetID)->Name));
                        } else {
                            chronicleNotes.push(sfmt(
                                "WAR DECLARED! %s declared war upon %s and began mustering its host!",
                                nation->Name, world->Nations.get(targetID)->Name));
                        }

                        StrList allyNotes = CallDefensiveAllies(world, nid, targetID);
                        chronicleNotes.append(allyNotes);
                        StrList targetAllies = world->AlliesOf(targetID);
                        for (int ai = 0; ai < targetAllies.len(); ai++) {
                            Str allyID = targetAllies[ai];
                            NationPair allyPair = MakePair(nid, allyID);
                            newlyDeclared.set(allyPair.a, allyPair.b, true);
                        }
                    }
                } else {
                    WarDesign *d = nation->Design;
                    if (d != 0 && world->Year >= d->Since + d->ReadyIn) {
                        nation->Design = 0; // nothing left worth attacking
                    }
                }
            }
        } else {
            WarDesign *d = nation->Design;
            if (d != 0 && world->Year - d->Since >= 4) {
                nation->Design = 0; // overtaken by events: at war elsewhere, or too weak to go through with it
            }
        }

        // 3. Consider suing for peace BEFORE dispatching new campaigns (avoids same-turn dispatch+peace)
        StrList peaceEnemies = world->EnemiesOf(nid);
        for (int ei = 0; ei < peaceEnemies.len(); ei++) {
            Str enemyID = peaceEnemies[ei];
            NationPair pair = MakePair(nid, enemyID);
            if (newlyDeclared.get(pair.a, pair.b) || newlyLaunched.get(pair.a, pair.b)) {
                continue;
            }
            Nation *enemy = world->Nations.get(enemyID);

            // 3a. A realm beaten three times running by this enemy weighs its choices each year:
            // march again if it believes it can now win, sue for peace, or wait and keep drilling.
            // Its judgement is imperfect and its patience varies, so the outcome differs from year
            // to year and from realm to realm.
            Int failed = nation->FailedAttacksOn(enemyID);
            if (failed >= ChastenedAfter) {
                bool marching = false;
                for (int ci = 0; ci < world->Campaigns.len(); ci++) {
                    Campaign *c = world->Campaigns[ci];
                    if (seq(c->AttackerID, nid) && seq(c->DefenderID, enemyID)) {
                        marching = true;
                    }
                }
                Int strikeTroops = realToInt((real)world->HomeTroops(nid) * 0.85);
                Int strikeShips = world->FleetAtHome(nid);
                Int strike = world->canLand(nid, enemyID, strikeTroops, strikeShips);
                bool thinksItCanWin = strike >= 2500 && BelievesReadyToAttack(world, nation, enemy, strike, rng);
                willReengage.set(nid, enemyID, thinksItCanWin);
                if (!thinksItCanWin && !marching && world->Year >= nation->PeaceRefusedUntil.get(enemyID) && rng->Float64() < peaceChance(nation, failed)) {
                    if (seq(enemyID, world->PlayerID)) {
                        EnvoyProposal offer;
                        offer.Kind = "peace";
                        offer.FromID = nid;
                        offer.Title = "An offer of peace";
                        offer.Text = sfmt("%s sues for peace. Its last %ld attacks on us have failed. Peace would end the war under a four-year truce with all captives restored on both sides; if we refuse, hostilities continue until they can rebuild their host and try our borders anew.",
                            nation->Name, failed);
                        offer.Accept = "Accept the peace";
                        offer.Refuse = "Refuse and fight on";
                        if (askEnvoy(envoyPrompt, offer)) {
                            Str prisonerNote = concludePeace(world, enemy, nation);
                            Str msg = sfmt("PEACE TREATY: After %ld failed attacks, %s sued for peace and %s accepted (4-yr truce).%s",
                                failed, nation->ShortName, enemy->ShortName, prisonerNote);
                            chronicleNotes.push(msg);
                            continue;
                        }
                        if (nation->PeaceRefusedUntil.isNil()) {
                            nation->PeaceRefusedUntil.make();
                        }
                        Int refusedFor = rng->Range(2, 4);
                        nation->PeaceRefusedUntil.set(enemyID, world->Year + refusedFor);
                        chronicleNotes.push(sfmt(
                            "%s sued for peace after %ld failed attacks, though %s refused and the war continues.",
                            nation->ShortName, failed, enemy->ShortName));
                        continue;
                    }
                    world->RemoveWar(nid, enemyID);
                    world->SetTruce(nid, enemyID, 4);
                    world->endCampaignsBetween(nid, enemyID, 0);
                    world->ReturnAllPrisonersBetween(nid, enemyID);
                    chronicleNotes.push(sfmt(
                        "PEACE TREATY: After %ld failed attacks, %s sued for peace with %s; both agreed to lay down arms and return all prisoners (4-yr truce).",
                        failed, nation->ShortName, enemy->ShortName));
                    continue;
                }
            }
            if (seq(enemyID, world->PlayerID)) {
                continue;
            }
            bool exhausted = nation->Stability < 42.0 || nation->GrainStores < 20.0 || nation->StandingTroops < 2500 || nation->Greer.CollapseStage >= 3;
            bool blockedDistant = false;
            // PORT-NOTE: Go's local is named near, which is a keyword in Open Watcom; it is
            // nearBy here.
            RouteInfo nearRoute;
            Str nearProvince;
            bool nearBy;
            world->FrontierRoute(nid, enemyID, &nearRoute, &nearProvince, &nearBy);
            if (!nearBy && !IsDirectNeighbor(nid, enemyID)) {
                List<RouteInfo> candRoutes = FindTransitRoutes(nid, enemyID, canCarryInvasion(nation->Fleet));
                bool hasOpen = false;
                for (int ri = 0; ri < candRoutes.len(); ri++) {
                    const RouteInfo &r = candRoutes[ri];
                    bool okRoute = true;
                    for (int mi = 0; mi < r.TransitIDs.len(); mi++) {
                        Str m = r.TransitIDs[mi];
                        if (seq(m, world->PlayerID)) {
                            okRoute = false;
                            break;
                        }
                        OkMsg allowed = EvaluateTransitPermission(world, nid, enemyID, m);
                        if (!allowed.ok) {
                            okRoute = false;
                            break;
                        }
                    }
                    if (okRoute) {
                        hasOpen = true;
                        break;
                    }
                }
                blockedDistant = !hasOpen;
            } else if (!nearBy && GetRouteInfo(nid, enemyID).NeedsSea) {
                blockedDistant = !canCarryInvasion(nation->Fleet) && !canCarryInvasion(enemy->Fleet);
            }
            if ((exhausted && rng->Float64() < 0.40) || (blockedDistant && rng->Float64() < 0.35)) {
                world->RemoveWar(nid, enemyID);
                world->SetTruce(nid, enemyID, 4);
                world->endCampaignsBetween(nid, enemyID, 0);
                world->ReturnAllPrisonersBetween(nid, enemyID);
                Str reasonTxt = "Exhausted by strife";
                if (blockedDistant && !exhausted) {
                    reasonTxt = "Unable to reach each other";
                }
                chronicleNotes.push(sfmt(
                    "PEACE TREATY: %s, %s and %s agreed to lay down arms and return all prisoners (4-yr truce).",
                    reasonTxt, nation->ShortName, enemy->ShortName));
            }
        }

        // 4. Launch campaigns against existing enemies if none active
        StrList launchEnemies = world->EnemiesOf(nid);
        for (int ei = 0; ei < launchEnemies.len(); ei++) {
            Str enemyID = launchEnemies[ei];
            NationPair enemyPair = MakePair(nid, enemyID);
            if (newlyDeclared.get(enemyPair.a, enemyPair.b)) {
                continue;
            }
            bool alreadyMarching = false;
            Int alreadyTroops = 0;
            Int alreadyShips = 0;
            for (int ci = 0; ci < world->Campaigns.len(); ci++) {
                Campaign *c = world->Campaigns[ci];
                if (seq(c->AttackerID, nid)) {
                    alreadyTroops += c->TroopsCommitted;
                    alreadyShips += c->FleetCommitted;
                    if (seq(c->DefenderID, enemyID)) {
                        alreadyMarching = true;
                    }
                }
            }
            alreadyTroops += world->TroopsOnRoadHome(nid);
            alreadyShips += world->FleetOnRoadHome(nid);
            Int availTroops = imax(0, nation->StandingTroops - alreadyTroops);
            if (!alreadyMarching && availTroops >= 2500 && nation->GrainStores > 30.0) {
                if (rng->Float64() >= 0.65) {
                    continue;
                }
                Int availShips = imax(0, nation->Fleet - alreadyShips);
                Int commit = realToInt((real)availTroops * rng->Uniform(0.55, 0.78));
                // A realm that has failed three times running against this enemy holds back until its
                // soldiers are nearly as well drilled and clearly outnumber the enemy's home army; then
                // it comes in strength.
                if (nation->FailedAttacksOn(enemyID) >= ChastenedAfter) {
                    if (!willReengage.get(nid, enemyID)) {
                        continue;
                    }
                    commit = realToInt((real)availTroops * 0.85);
                }

                Str effTargetID = enemyID;
                RouteInfo route;
                StrList transitNotes;
                RouteInfo frontier;
                Str frontierProvince;
                bool byFrontier;
                world->FrontierRoute(nid, enemyID, &frontier, &frontierProvince, &byFrontier);
                if (byFrontier) {
                    route = frontier; // they hold land we can walk to: go there, not to their homeland
                } else if (IsDirectNeighbor(nid, enemyID)) {
                    route = GetRouteInfo(nid, enemyID);
                    if (seq(route.Route, "sea") && !canCarryInvasion(availShips)) {
                        continue;
                    }
                } else {
                    RouteInfo *chosenRoute = 0;
                    ResolveAITransit(world, nid, enemyID, commit, availShips, rng, transitPrompt, &effTargetID, &chosenRoute, &transitNotes);
                    chronicleNotes.append(transitNotes);
                    if (seq(effTargetID, "") || chosenRoute == 0) {
                        continue;
                    }
                    route = *chosenRoute;
                    if (!seq(effTargetID, enemyID)) {
                        bool dup = false;
                        for (int ci = 0; ci < world->Campaigns.len(); ci++) {
                            Campaign *c = world->Campaigns[ci];
                            if (seq(c->AttackerID, nid) && seq(c->DefenderID, effTargetID)) {
                                dup = true;
                                break;
                            }
                        }
                        if (dup) {
                            continue;
                        }
                    }
                }

                bool needsSea = route.NeedsSea || seq(route.Route, "sea");
                Int fleetCommit = 0;
                if (needsSea) {
                    Int carried, sent;
                    loadShips(commit, availShips, &carried, &sent);
                    commit = carried;
                    fleetCommit = sent;
                }
                fleetCommit = imin(fleetCommit, availShips);
                Str objective = rngPick(rng, strList("raid", "conquer_border", "conquer_border", "besiege_capital", (Str)0));
                if (byFrontier && !AimsAtFrontier(objective)) {
                    objective = "conquer_border";
                }
                Str cmdName = PickCampaignCommander(world, nation);
                StrList pathNodes = route.Path.clone();
                if (pathNodes.len() < 2) {
                    pathNodes = strList(nid, effTargetID, (Str)0);
                }
                Str supMode = "depot";
                if (nation->GrainStores < 22.0) {
                    supMode = "forage";
                }
                Int cavCommit, chCommit;
                attachMountedToCampaign(world, nation, objective, commit, availTroops, &cavCommit, &chCommit);
                Campaign *camp = world->allocCampaign();
                camp->ID = keep(sfmt("C%ld", world->NextCampaignNum));
                camp->AttackerID = nationKey(nid);
                camp->DefenderID = nationKey(effTargetID);
                camp->Objective = objective;
                camp->TroopsCommitted = commit;
                camp->CavalryCommitted = cavCommit;
                camp->ChariotsCommitted = chCommit;
                camp->FleetCommitted = fleetCommit;
                camp->DistanceYears = route.Distance;
                camp->MarchYearsLeft = imax(0, route.Distance - 1);
                camp->Terrain = keep(route.Terrain);
                camp->Frontier = byFrontier;
                camp->GeneralName = keep(cmdName);
                camp->SupplyLevel = 100.0;
                camp->SupplyMode = supMode;
                // PORT-NOTE: the path's nodes are realm ids; each is stored as its canonical literal.
                for (int pi = 0; pi < pathNodes.len(); pi++) {
                    camp->TransitPath.push(nationKey(pathNodes[pi]));
                }
                world->NextCampaignNum++;
                world->Campaigns.push(camp);
                NationPair launchedPair = MakePair(nid, effTargetID);
                newlyLaunched.set(launchedPair.a, launchedPair.b, true);
                if (transitNotes.len() == 0) {
                    chronicleNotes.push(sfmt(
                        "%s dispatched %s troops under %s to %s against %s.",
                        nation->ShortName, FormatComma(commit), cmdName, FormatObjective(objective), world->Nations.get(effTargetID)->ShortName));
                }
            }
        }
            nationNotes = carry.out(chronicleNotes);
        }
        allNotes.append(nationNotes);
    }

    return allNotes;
}
