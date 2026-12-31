// economy.cpp - translation of internal/game/economy.go.
#include "api.h"

// PORT-NOTE: where Go takes a copy of a doctrine only to read it (doc := Doctrines[id]), the
// functions here bind a const reference to the table entry instead: the table never changes, so
// the values read are the same, and the copy (about 200 bytes) is kept off the DOS stack.
// RunAnnualEconomy, which changes the realm's doctrine while it runs, takes a real copy as Go does.

// PatronageCosts maps technology patronage levels to annual coin expenditure.
real PatronageCosts(Str level) {
    if (seq(level, "none")) {
        return 0.0;
    }
    if (seq(level, "modest")) {
        return 16.0;
    }
    if (seq(level, "generous")) {
        return 38.0;
    }
    return 0.0;
}

// HasPatronageCosts reports whether level is a key of PatronageCosts.
bool HasPatronageCosts(Str level) { return seq(level, "none") || seq(level, "modest") || seq(level, "generous"); }

void computeWarDisruption(Nation *nation, WorldState *world, real *out1, Int *out2) {
    const MilitaryDoctrine &doc = Doctrines(nation->DoctrineID);
    Int activeWars = world->EnemiesOf(nation->ID).len();
    Int activeCampaigns = 0;
    Int deployedTroops = 0;
    real forageHarass = 0.0;
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (seq(c->AttackerID, nation->ID) || seq(c->DefenderID, nation->ID)) {
            activeCampaigns++;
        }
        if (seq(c->AttackerID, nation->ID)) {
            deployedTroops += c->TroopsCommitted;
        }
        if (seq(c->DefenderID, nation->ID) && c->MarchYearsLeft == 0 &&
            (seq(c->SupplyMode, "forage") || (c->SupplyLevel > 0 && c->SupplyLevel < 55.0))) {
            forageHarass += 0.035;
        }
    }
    real militiaHarvestHit = 0.0;
    if (deployedTroops > 0 && doc.StandingRatio < 0.6) {
        militiaHarvestHit = fmin2(
            0.16,
            ((real)deployedTroops / fmax2(1.0, nation->Smallholders * 100.0)) * (1.0 - doc.StandingRatio) * 0.45);
    }
    real emergencyMilitiaHit = 0.0;
    if (nation->MilitiaInitialThisYear > 0) {
        real totalFreeBefore = nation->FreePopulation() + (real)nation->MilitiaInitialThisYear / 1000.0;
        emergencyMilitiaHit = fmin2(0.22, ((real)nation->MilitiaInitialThisYear / fmax2(1.0, totalFreeBefore * 100.0)) * 0.65);
    }
    real capDisrupt = 0.28;
    if (emergencyMilitiaHit > 0) {
        capDisrupt = 0.38;
    }
    real warDisruption = fmin2(capDisrupt, (real)activeWars * 0.045 + (real)activeCampaigns * 0.03 + militiaHarvestHit + emergencyMilitiaHit + forageHarass);
    *out1 = warDisruption;
    *out2 = deployedTroops;
}

// TradeEndowmentBonuses computes complementary resource bonuses from active trade partners.
// Iterates NationOrder for strict determinism.
void TradeEndowmentBonuses(Nation *nation, WorldState *world, real *extraGrain, real *extraCoin, bool *hasTimberPartner, bool *hasOrePartner) {
    *extraGrain = 0;
    *extraCoin = 0;
    *hasTimberPartner = false;
    *hasOrePartner = false;
    if (world == 0 || nation == 0) {
        return;
    }
    for (int i = 0; i < NATION_COUNT; i++) {
        Str pid = NationOrder[i];
        if (seq(pid, nation->ID) || !world->HasTradePact(nation->ID, pid)) {
            continue;
        }
        Nation *partner = world->Nations.get(pid);
        if (partner == 0 || !partner->Alive) {
            continue;
        }
        if (partner->Greer.SoilFertility >= 82.0) {
            if (nation->IsCoastal && partner->IsCoastal) {
                *extraGrain += 7.0;
            } else {
                *extraGrain += 4.5;
            }
        }
        if (partner->Greer.Forests >= 80.0) {
            *hasTimberPartner = true;
            *extraCoin += 4.0;
        }
        if (partner->Greer.MineReserves >= 80.0) {
            *hasOrePartner = true;
            *extraCoin += 8.0;
        }
    }
}

real effectiveWeather(real weatherMult, real canals) {
    if (weatherMult < 0.98) {
        return weatherMult + (0.98 - weatherMult) * fmin2(0.45, canals * 0.016);
    }
    return weatherMult;
}

domesticGrainPos computeDomesticGrain(Nation *nation, WorldState *world, real weatherMult, real warDisruption) {
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    PolicyState p = nation->Policy;
    TechState t = nation->Tech;
    const MilitaryDoctrine &doc = Doctrines(nation->DoctrineID);

    if (warDisruption < 0) {
        if (world != 0) {
            Int deployedUnused;
            computeWarDisruption(nation, world, &warDisruption, &deployedUnused);
        } else {
            warDisruption = 0;
        }
    }

    real fallowMult = 1.0;
    if (seq(p.LandPolicy, "fallow_restoration")) {
        fallowMult = 0.85;
    } else if (seq(p.LandPolicy, "urban_crafts")) {
        fallowMult = 0.94;
    }
    real estateYieldMult = 1.0 + nation->EstateShare * 0.10;
    real canalYield = 1.0 + fmin2(0.16, g.Canals * 0.0055);
    real effWeather = effectiveWeather(weatherMult, g.Canals);

    // Finite arable land per province: excess rural hands beyond 270k/province till marginal plots
    real ruralWorkers = nation->Smallholders + nation->Slaves;
    real arableCap = fmax2(270.0, (real)imax(1, nation->Provinces) * 270.0);
    real crowdMult = 1.0;
    if (ruralWorkers > arableCap) {
        real effWorkers = arableCap + goPow(ruralWorkers - arableCap, 0.65) * goPow(10.0, 0.35);
        crowdMult = effWorkers / ruralWorkers;
    }

    real soilMult = 0.42 + 0.58 * (g.SoilFertility / 80.0);
    real grainHarvest = (nation->Smallholders * 0.143 + nation->Slaves * (0.122 + 0.030 * nation->EstateShare)) *
                        soilMult *
                        (1.0 + (real)t.Agronomy * 0.055) *
                        canalYield *
                        effWeather *
                        fallowMult *
                        estateYieldMult *
                        (1.0 - warDisruption * 0.8) *
                        crowdMult;

    real blockadeSev = 0.0;
    real coastalFisheries = 0.0;
    real campGrain = 0.0;
    if (world != 0) {
        Str blockaderUnused;
        NavalBlockadeSeverity(nation, world, &blockadeSev, &blockaderUnused);
        if (nation->IsCoastal) {
    #if defined(KALYRIA_COMPACT)
        Int portCount = world->ProvinceKindCount(nation->ID, PK_PORT);
#else
        Int portCount = world->ProvinceCountsByKind(nation->ID).get("port");
#endif
            coastalFisheries = (6.0 + (real)portCount * 1.8) * (1.0 - blockadeSev * 0.85);
        }
        real campCoinUnused;
        campaignFieldUpkeep(nation->ID, world, &campGrain, &campCoinUnused);
    } else if (nation->IsCoastal) {
        coastalFisheries = 6.0;
    }

    real mountedCoinUnused, mountedGrain, mountedGreerUnused;
    MountedUpkeep(nation, &mountedCoinUnused, &mountedGrain, &mountedGreerUnused);
    real armyGrain = ((real)nation->StandingTroops / 1000.0) * doc.UpkeepGrainPerK + campGrain + mountedGrain;
    real popGrainNeed = nation->Smallholders * 0.098 + nation->UrbanFree * 0.115 + nation->Slaves * 0.090;
    real prisonerCoinUnused, prisonerGrain;
    nation->PrisonerUpkeep(&prisonerCoinUnused, &prisonerGrain);
    real totalNeed = popGrainNeed + armyGrain + prisonerGrain;

    domesticGrainPos r;
    r.Harvest = grainHarvest;
    r.Fisheries = coastalFisheries;
    r.PopNeed = popGrainNeed;
    r.ArmyNeed = armyGrain;
    r.PrisonerNeed = prisonerGrain;
    r.TotalNeed = totalNeed;
    r.WarDisruptionPct = warDisruption * 80.0;
    r.DomesticNet = grainHarvest + coastalFisheries - totalNeed;
    r.BlockadeSev = blockadeSev;
    return r;
}

StrList partnerResources(Nation *partner) {
    StrList res;
    if (partner->Greer.Forests >= 80.0) {
        res.push("timber");
    }
    if (partner->Greer.MineReserves >= 80.0) {
        res.push("ore");
    }
    if (seq(partner->ID, "ardasha") || seq(partner->ID, "qart_melqart") || seq(partner->ID, "solyma")) {
        res.push("horses");
    }
    return res;
}

void pairMerchCoin(Nation *n, Nation *partner, GreerState g, real severity, real *merchCoin, real *lostCoin) {
    real roadBonus = fmin2(0.26, g.Roads * 0.009);
    real harborBonus = fmin2(0.24, g.Harbors * 0.008);
    real amt = 22.0 + n->UrbanFree * 0.030;
    if (!n->IsIsland && !partner->IsIsland) {
        amt *= 1.0 + roadBonus * 0.6;
    }
    real extra = 0.0;
    if (partner->Greer.Forests >= 80.0) {
        extra += 4.0;
    }
    if (partner->Greer.MineReserves >= 80.0) {
        extra += 8.0;
    }
    real full = (amt + extra) * n->CoinPurity * (1.0 + harborBonus);
    real mult = 1.0;
    if (severity > 0) {
        if (n->IsIsland || partner->IsIsland) {
            mult = 1.0 - severity;
        } else if (n->IsCoastal) {
            mult = 1.0 - severity * 0.40;
        }
    }
    *merchCoin = full * mult;
    *lostCoin = full * (1.0 - mult);
}

// PORT-NOTE: nationPos and provGrain are local types of ComputeWorldTradeFlows in Go; they stand
// at file scope here because a type used as a template argument must.
struct nationPos {
    domesticGrainPos dom;
    GreerState g;
    real fill;
    real abundance;
    real exportSupply;
    real needPull;
    real maxImportCap;

    nationPos() : fill(0), abundance(0), exportSupply(0), needPull(0), maxImportCap(0) {}
};

struct provGrain {
    Str expID, impID;
    real want;
    real unitPrice;
    real lostGrainVal;

    provGrain() : expID(""), impID(""), want(0), unitPrice(0), lostGrainVal(0) {}
};

// ComputeWorldTradeFlows calculates bilateral grain-for-coin and merchandise flows across all active
// trade pacts in the world, balancing relative grain surpluses and granary levels between partners.
void ComputeWorldTradeFlows(WorldState *world, const NationMap<real> &weatherOverrides, NationMap<NationTradeFlow> *out) {
    NationMap<NationTradeFlow> &flows = *out;
    flows.make();
    if (world == 0) {
        return;
    }

    NationMap<nationPos> *posPtr = new NationMap<nationPos>;
    if (!posPtr) fatal("out of memory");
    NationMap<nationPos> &pos = *posPtr;
    pos.make();

    for (int i = 0; i < NATION_COUNT; i++) {
        Str id = NationOrder[i];
        Nation *n = world->Nations.get(id);
        if (n == 0 || !n->Alive) {
            continue;
        }
        real wm = 1.0;
        if (!weatherOverrides.isNil()) {
            if (weatherOverrides.has(id)) {
                real ov = weatherOverrides.get(id);
                if (ov > 0) {
                    wm = ov;
                }
            }
        }
        GreerState g = n->Greer;
        g.SyncWorks(id);
        domesticGrainPos dom = computeDomesticGrain(n, world, wm, -1.0);
        real capK = fmax2(40.0, n->GranaryCapacity());
        real fill = Clamp(n->GrainStores / capK, 0.0, 1.15);
        real abundance = dom.DomesticNet + (fill - 0.50) * 90.0;

        // Exportable grain: only what the realm can spare without threatening hunger at home
        real exportSupply = fmax2(0.0, dom.DomesticNet * 0.48 + fmax2(0.0, fill - 0.35) * 55.0);
        real safeExport = fmax2(0.0, n->GrainStores + dom.DomesticNet - 25.0);
        exportSupply = fmin2(exportSupply, safeExport);

        // Import demand: strong when domestic deficit or low granaries; zero if already overflowing
        real room = fmax2(0.0, capK - n->GrainStores);
        real needPull = 0.0;
        real maxImportCap = 0.0;
        if (!(fill >= 0.92 && dom.DomesticNet >= 10.0)) {
            needPull = fmax2(0.0, -dom.DomesticNet * 0.85) + fmax2(0.0, 0.58 - fill) * 28.0;
            real totalRoomCap = fmax2(0.0, -dom.DomesticNet * 1.05) + fmax2(0.0, 0.75 - fill) * capK * 0.18 + 8.0;
            maxImportCap = fmin2(fmax2(0.0, room + fmax2(0.0, -dom.DomesticNet)), totalRoomCap);
        }

        nationPos np;
        np.dom = dom;
        np.g = g;
        np.fill = fill;
        np.abundance = abundance;
        np.exportSupply = exportSupply;
        np.needPull = needPull;
        np.maxImportCap = maxImportCap;
        pos.set(id, np);
        NationTradeFlow ntf;
        ntf.Pairs.make();
        flows.set(id, ntf);
    }

    // Deterministic list of active living trade pact pairs
    List<NationPair> activePairs;
    for (int i = 0; i < NATION_COUNT; i++) {
        Str a = NationOrder[i];
        if (!pos.has(a)) {
            continue;
        }
        for (int j = i + 1; j < NATION_COUNT; j++) {
            Str b = NationOrder[j];
            if (!pos.has(b)) {
                continue;
            }
            if (world->HasTradePact(a, b)) {
                activePairs.push(MakePair(a, b));
            }
        }
    }

    // PORT-NOTE: in the passes below Go copies a realm's NationTradeFlow out of the map, changes
    // the copy (whose Pairs map is shared with the original) and stores it back; here the entry
    // is changed in place through a reference, which comes to the same. The nationPos entries,
    // which Go copies and only reads, are likewise read through const references.

    // First pass: baseline merchandise coin and provisional bilateral grain shipments
    List<provGrain> provisional;
    for (int k = 0; k < activePairs.len(); k++) {
        NationPair pair = activePairs[k];
        Str a = pair[0];
        Str b = pair[1];
        Nation *na = world->Nations.get(a);
        Nation *nb = world->Nations.get(b);
        const nationPos &pa = pos.at(a);
        const nationPos &pb = pos.at(b);

        real mcA, lcA;
        pairMerchCoin(na, nb, pa.g, pa.dom.BlockadeSev, &mcA, &lcA);
        real mcB, lcB;
        pairMerchCoin(nb, na, pb.g, pb.dom.BlockadeSev, &mcB, &lcB);

        NationTradeFlow &fa = flows.at(a);
        {
            PairTradeFlow ptf;
            ptf.PartnerID = b;
            ptf.PartnerName = nb->ShortName;
            ptf.MerchCoin = mcA;
            ptf.NetCoin = mcA;
            ptf.LostCoin = lcA;
            ptf.Resources = partnerResources(nb);
            fa.Pairs.set(b, ptf);
        }
        fa.MerchCoin += mcA;
        fa.LostCoin += lcA;

        NationTradeFlow &fb = flows.at(b);
        {
            PairTradeFlow ptf;
            ptf.PartnerID = a;
            ptf.PartnerName = na->ShortName;
            ptf.MerchCoin = mcB;
            ptf.NetCoin = mcB;
            ptf.LostCoin = lcB;
            ptf.Resources = partnerResources(na);
            fb.Pairs.set(a, ptf);
        }
        fb.MerchCoin += mcB;
        fb.LostCoin += lcB;

        // Determine grain direction from relative surplus & granary fullness
        Str expID = a;
        Str impID = b;
        if (pb.abundance > pa.abundance) {
            expID = b;
            impID = a;
        }
        const nationPos &pExp = pos.at(expID);
        const nationPos &pImp = pos.at(impID);
        Nation *nExp = world->Nations.get(expID);
        Nation *nImp = world->Nations.get(impID);
        real diff = pExp.abundance - pImp.abundance;
        if (diff <= 6.0 || pExp.exportSupply <= 0.5 || pImp.maxImportCap <= 0.5) {
            continue;
        }

        real pricePull = fmax2(0.0, (diff - 30.0) * 0.12) * Clamp((0.88 - pImp.fill) / 0.45, 0.0, 1.0);
        real pairDemand = fmin2(pImp.maxImportCap, pImp.needPull + pricePull);
        if (pairDemand <= 0.5) {
            continue;
        }

        // Route transport capacity (harbors carry sea grain, roads carry overland grain)
        real baseCap;
        if (nExp->IsCoastal && nImp->IsCoastal) {
            baseCap = 24.0 * (1.0 + fmin2(0.28, (pExp.g.Harbors + pImp.g.Harbors) * 0.006));
            if (!nExp->IsIsland && !nImp->IsIsland) {
                baseCap *= 1.0 + fmin2(0.16, (pExp.g.Roads + pImp.g.Roads) * 0.004);
            }
        } else {
            baseCap = 18.0 * (1.0 + fmin2(0.32, (pExp.g.Roads + pImp.g.Roads) * 0.008));
        }
        if (nExp->Greer.SoilFertility >= 82.0) {
            baseCap *= 1.12;
        }

        real unblockedWant = fmin2(baseCap, fmin2(pExp.exportSupply, fmin2(pairDemand, diff * 0.32)));
        real blockMult = 1.0;
        real maxSev = fmax2(pExp.dom.BlockadeSev, pImp.dom.BlockadeSev);
        if (maxSev > 0) {
            if (nExp->IsIsland || nImp->IsIsland) {
                blockMult = 1.0 - maxSev;
            } else {
                blockMult = 1.0 - maxSev * 0.30;
            }
        }
        real want = unblockedWant * blockMult;
        if (want <= 0.5) {
            continue;
        }

        // Bilateral grain price driven by relative scarcity & coin soundness
        real scarcity = Clamp(1.0 + (0.45 - pImp.fill) * 0.55 - (pExp.fill - 0.55) * 0.40, 0.55, 1.55);
        if (pImp.dom.DomesticNet < 0) {
            scarcity += fmin2(0.25, -pImp.dom.DomesticNet * 0.008);
        }
        real unitPrice = RoundTo(1.00 * scarcity * (0.75 + 0.25 * fmin2(nExp->CoinPurity, nImp->CoinPurity)), 2);

        // Importer can pay from bilateral merchandise earnings + up to 25% of treasury
        real impMerch = flows.at(impID).Pairs.get(expID).MerchCoin;
        real maxPay = impMerch + fmax2(0.0, nImp->Treasury * 0.25);
        if (unitPrice > 0 && want * unitPrice > maxPay) {
            want = maxPay / unitPrice;
        }
        if (want <= 0.5) {
            continue;
        }

        real lostGrainVal = fmax2(0.0, unblockedWant - want) * unitPrice;
        provGrain pg;
        pg.expID = expID;
        pg.impID = impID;
        pg.want = want;
        pg.unitPrice = unitPrice;
        pg.lostGrainVal = lostGrainVal;
        provisional.push(pg);
    }

    // Second pass: proportionally scale so no exporter ships more than exportSupply and no importer overflows
    NationMap<real> sumOut;
    sumOut.make();
    NationMap<real> sumIn;
    sumIn.make();
    for (int k = 0; k < provisional.len(); k++) {
        const provGrain &pg = provisional[k];
        sumOut.at(pg.expID) += pg.want;
        sumIn.at(pg.impID) += pg.want;
    }

    for (int k = 0; k < provisional.len(); k++) {
        const provGrain &pg = provisional[k];
        real scale = 1.0;
        {
            real totOut = sumOut.get(pg.expID);
            if (totOut > pos.at(pg.expID).exportSupply && totOut > 0) {
                scale = fmin2(scale, pos.at(pg.expID).exportSupply / totOut);
            }
        }
        {
            real totIn = sumIn.get(pg.impID);
            if (totIn > pos.at(pg.impID).maxImportCap && totIn > 0) {
                scale = fmin2(scale, pos.at(pg.impID).maxImportCap / totIn);
            }
        }
        real moved = RoundTo(pg.want * scale, 1);
        if (moved < 0.5) {
            continue;
        }
        real coinXfer = RoundTo(moved * pg.unitPrice, 1);

        NationTradeFlow &fExp = flows.at(pg.expID);
        PairTradeFlow pe = fExp.Pairs.get(pg.impID);
        pe.GrainFlow = -moved;
        pe.GrainPrice = pg.unitPrice;
        pe.GrainCoin = coinXfer;
        pe.NetCoin = pe.MerchCoin + coinXfer;
        fExp.Pairs.set(pg.impID, pe);
        fExp.NetGrain -= moved;
        fExp.GrainCoin += coinXfer;

        NationTradeFlow &fImp = flows.at(pg.impID);
        PairTradeFlow pi = fImp.Pairs.get(pg.expID);
        pi.GrainFlow = moved;
        pi.GrainPrice = pg.unitPrice;
        pi.GrainCoin = -coinXfer;
        pi.NetCoin = pi.MerchCoin - coinXfer;
        if (pos.at(pg.impID).dom.BlockadeSev > 0 && pg.lostGrainVal > 0) {
            pi.LostCoin += pg.lostGrainVal;
            fImp.LostCoin += pg.lostGrainVal;
        }
        fImp.Pairs.set(pg.expID, pi);
        fImp.NetGrain += moved;
        fImp.GrainCoin -= coinXfer;
    }

    // Third pass: add coastal port commerce and finalize TotalCoin
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!flows.hasAt(i)) {
            continue;
        }
        Str id = NationOrder[i];
        NationTradeFlow &f = flows.vals[i];
        Nation *n = world->Nations.get(id);
        const nationPos &p = pos.at(id);
        if (n->IsCoastal) {
    #if defined(KALYRIA_COMPACT)
        Int portCount = world->ProvinceKindCount(id, PK_PORT);
#else
        Int portCount = world->ProvinceCountsByKind(id).get("port");
#endif
            if (portCount > 0) {
                real harborBonus = fmin2(0.24, p.g.Harbors * 0.008);
                real fullPort = (real)portCount * 3.0 * n->CoinPurity * (1.0 + harborBonus);
                real mult = 1.0;
                if (p.dom.BlockadeSev > 0) {
                    if (n->IsIsland) {
                        mult = 1.0 - p.dom.BlockadeSev;
                    } else {
                        mult = 1.0 - p.dom.BlockadeSev * 0.40;
                    }
                }
                f.MerchCoin += fullPort * mult;
                f.LostCoin += fullPort * (1.0 - mult);
            }
        }
        f.TotalCoin = f.MerchCoin + f.GrainCoin;
    }
    delete posPtr;
}

// PrepareAnnualTrade settles bilateral trade flows once for all nations before SimulateYear's economy pass.
// PORT-NOTE: Go's guard against a nil receiver (if w == nil) is dropped here and in
// ClearAnnualTrade: a C++ member function is never called on a null object.
void WorldState::PrepareAnnualTrade(const NationMap<real> &weatherMap) {
    WorldState *w = this;
    if (!w->annualTrade) {
        w->annualTrade = new NationMap<NationTradeFlow>;
        if (!w->annualTrade) fatal("out of memory");
    }
    ComputeWorldTradeFlows(w, weatherMap, w->annualTrade);
}

// ClearAnnualTrade clears the per-year trade settlement cache after SimulateYear's economy pass.
void WorldState::ClearAnnualTrade() {
    WorldState *w = this;
    delete w->annualTrade;
    w->annualTrade = 0;
}

NationTradeFlow nationTradeFlow(Nation *nation, WorldState *world, real weatherMult) {
    if (world == 0 || nation == 0) {
        return NationTradeFlow();
    }
    if (world->annualTrade && !world->annualTrade->isNil()) {
        if (world->annualTrade->has(nation->ID)) {
            return world->annualTrade->get(nation->ID);
        }
    }
    NationMap<real> overrides;
    if (weatherMult > 0 && goAbs(weatherMult - 1.0) > 0.001) {
        overrides.set(nation->ID, weatherMult);
    }
    NationMap<NationTradeFlow> *flows = new NationMap<NationTradeFlow>;
    if (!flows) fatal("out of memory");
    ComputeWorldTradeFlows(world, overrides, flows);
    NationTradeFlow res = flows->get(nation->ID);
    delete flows;
    return res;
}

// EvaluateTradeWith gives an envoy's assessment of active or prospective trade between nationID and partnerID.
EnvoyTradeReport EvaluateTradeWith(WorldState *world, Str nationID, Str partnerID) {
    if (world == 0) {
        return EnvoyTradeReport();
    }
    Nation *me = world->Nations.get(nationID);
    Nation *them = world->Nations.get(partnerID);
    if (me == 0 || them == 0 || !me->Alive || !them->Alive) {
        return EnvoyTradeReport();
    }

    bool active = world->HasTradePact(nationID, partnerID);
    PairTradeFlow flow;
    NationMap<NationTradeFlow> *flows = new NationMap<NationTradeFlow>;
    if (!flows) fatal("out of memory");
    NationMap<real> emptyOverrides;
    if (active) {
        ComputeWorldTradeFlows(world, emptyOverrides, flows);
        const NationTradeFlow *nf = flows->findPtr(nationID);
        if (nf) flow = nf->Pairs.get(partnerID);
    } else {
        // Preview with a shallow copy adding this pact
        // PORT-NOTE: Go previews on a shallow copy of the world (sim := *world) whose annualTrade
        // is nil and whose TradePacts is a clone with this pact appended. A WorldState cannot be
        // copied here, so the pact is appended to the world's own list for the length of the call
        // and taken off again. ComputeWorldTradeFlows and what it calls never read annualTrade
        // (only nationTradeFlow does), so the cache is left as it is.
        world->TradePacts.push(MakePair(nationID, partnerID));
        ComputeWorldTradeFlows(world, emptyOverrides, flows);
        const NationTradeFlow *nf = flows->findPtr(nationID);
        if (nf) flow = nf->Pairs.get(partnerID);
        world->TradePacts.removeAt(world->TradePacts.len() - 1);
    }
    delete flows;

    domesticGrainPos domThem = computeDomesticGrain(them, world, 1.0, -1.0);
    real themFill = Clamp(them->GrainStores / fmax2(1.0, them->GranaryCapacity()), 0.0, 1.15);
    Str grainSit;
    if (domThem.DomesticNet < -5.0 && themFill < 0.35) {
        grainSit = "their granaries are running low and their fields fall short of feeding their people";
    } else if (domThem.DomesticNet < -2.0) {
        grainSit = "their fields fall short of their needs and they look abroad for grain";
    } else if (themFill < 0.35) {
        grainSit = "their granaries stand low and they are eager buyers of grain";
    } else if (themFill >= 0.85 && domThem.DomesticNet >= 25.0) {
        grainSit = "their granaries are full and their harvests yield a heavy surplus";
    } else if (domThem.DomesticNet >= 40.0) {
        grainSit = "their fields yield a large grain surplus";
    } else if (domThem.DomesticNet >= 10.0) {
        grainSit = "their harvests comfortably feed their realm";
    } else {
        grainSit = "their grain supply is closely balanced";
    }

    Str resClause = "";
    if (flow.Resources.len() > 0) {
        resClause = scat3(" Their merchants also supply ", sjoin(flow.Resources, " and "), ".");
    }

    Str summary = "";
    Str shortTag = "";
    if (active) {
        if (flow.GrainFlow <= -2.0) {
            shortTag = sfmt("buying %.0fk of our grain", -flow.GrainFlow);
            summary = sfmt(
                "Our merchants ship roughly %.0fk of our surplus grain to %s each year for %.0f %s (about %.0f %s/yr in all with general commerce).%s",
                -flow.GrainFlow, them->ShortName, flow.GrainCoin, me->CurrencyName, flow.NetCoin, me->CurrencyName, resClause);
        } else if (flow.GrainFlow >= 2.0) {
            shortTag = sfmt("selling us %.0fk grain", flow.GrainFlow);
            if (flow.NetCoin >= 0) {
                summary = sfmt(
                    "Merchants bring roughly %.0fk grain from %s into our granaries each year; paying %.0f %s for those cargoes leaves about +%.0f %s/yr in net trade coin.%s",
                    flow.GrainFlow, them->ShortName, -flow.GrainCoin, me->CurrencyName, flow.NetCoin, me->CurrencyName, resClause);
            } else {
                summary = sfmt(
                    "Merchants bring roughly %.0fk grain from %s into our granaries each year, costing about %.0f %s/yr net after general commerce.%s",
                    flow.GrainFlow, them->ShortName, -flow.NetCoin, me->CurrencyName, resClause);
            }
        } else {
            shortTag = "goods & coin";
            summary = sfmt(
                "With %s, little grain changes hands; merchants exchange crafts and wares for roughly %.0f %s/yr.%s",
                grainSit, flow.NetCoin, me->CurrencyName, resClause);
        }
    } else {
        if (flow.GrainFlow <= -2.0) {
            shortTag = sfmt("would buy %.0fk of our grain", -flow.GrainFlow);
            summary = sfmt(
                "Envoys report %s: a trade pact would unload roughly %.0fk of our surplus grain there each year for coin (about %.0f %s/yr total).%s",
                grainSit, -flow.GrainFlow, flow.NetCoin, me->CurrencyName, resClause);
        } else if (flow.GrainFlow >= 2.0) {
            shortTag = sfmt("would send us %.0fk grain", flow.GrainFlow);
            if (flow.NetCoin >= 0) {
                summary = sfmt(
                    "Envoys report %s: a trade pact would draw roughly %.0fk grain into our granaries each year, yielding about +%.0f %s/yr net after paying for the grain.%s",
                    grainSit, flow.GrainFlow, flow.NetCoin, me->CurrencyName, resClause);
            } else {
                summary = sfmt(
                    "Envoys report %s: a trade pact would draw roughly %.0fk grain into our granaries each year, at a net coin outflow of about %.0f %s/yr.%s",
                    grainSit, flow.GrainFlow, -flow.NetCoin, me->CurrencyName, resClause);
            }
        } else {
            shortTag = "goods & coin only";
            summary = sfmt(
                "Envoys report %s: little grain would move between us, though general trade would bring roughly %.0f %s/yr.%s",
                grainSit, flow.NetCoin, me->CurrencyName, resClause);
        }
    }

    EnvoyTradeReport r;
    r.Active = active;
    r.GrainFlow = RoundTo(flow.GrainFlow, 1);
    r.MerchCoin = RoundTo(flow.MerchCoin, 1);
    r.GrainCoin = RoundTo(flow.GrainCoin, 1);
    r.NetCoin = RoundTo(flow.NetCoin, 1);
    r.GrainPrice = flow.GrainPrice;
    r.Resources = flow.Resources;
    r.GrainSituation = grainSit;
    r.Summary = summary;
    r.ShortTag = shortTag;
    return r;
}

real computeTradePactGrain(Nation *nation, WorldState *world, GreerState g) {
    TmpScope scope;
    (void)g;
    return nationTradeFlow(nation, world, 1.0).NetGrain;
}

void computeTradeCoinDetailed(Nation *nation, WorldState *world, GreerState g, real *tradeCoin, real *lostTradeCoin) {
    TmpScope scope;
    (void)g;
    NationTradeFlow f = nationTradeFlow(nation, world, 1.0);
    *tradeCoin = f.TotalCoin;
    *lostTradeCoin = f.LostCoin;
}

real computeTradeCoin(Nation *nation, WorldState *world, GreerState g) {
    real tc, lostUnused;
    computeTradeCoinDetailed(nation, world, g, &tc, &lostUnused);
    return tc;
}

// EstimateGreerBreakdown returns a detailed breakdown of Greer Production (P) and Maintenance (Mp).
// Pass warDisruption < 0 to auto-compute from current wars/campaigns.
GreerBreakdown EstimateGreerBreakdown(Nation *nation, WorldState *world, real weatherMult, real warDisruption) {
    TmpScope scope;
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    TechState t = nation->Tech;
    const MilitaryDoctrine &doc = Doctrines(nation->DoctrineID);
    if (warDisruption < 0) {
        Int deployedUnused;
        computeWarDisruption(nation, world, &warDisruption, &deployedUnused);
    }

    real soilFactor = goPow(g.SoilFertility / 85.0, 0.75);
    real forestFactor = goPow(g.Forests / 80.0, 0.45);
    real mineFactor = 0.65 + 0.35 * goPow(g.MineReserves / 80.0, 0.6);

    real farmLabor = nation->Smallholders * 0.095 + nation->Slaves * (0.078 + 0.030 * nation->EstateShare);
    real urbanLabor = nation->UrbanFree * (0.115 + 0.018 * (real)t.Mechanics);
    if (seq(nation->Policy.LandPolicy, "urban_crafts")) {
        urbanLabor *= 1.08;
    }
    real capProductivity = goPow(g.Capital, 0.70) * 1.45;

    real techMult = 1.0 + (real)t.Agronomy * 0.06 + (real)t.Mechanics * 0.055 + (real)t.Civic * 0.04;
    real tradePartners = (real)world->TradePartnersOf(nation->ID).len();
    real tradeBonus = tradePartners * (2.6 + nation->Monetization * 3.0) * nation->CoinPurity;
    real provinceScale = 0.55 + (real)nation->Provinces * 0.12;

    real stabMult = 0.72 + 0.28 * (nation->Stability / 80.0);
    real disruptMult = fmax2(0.55, 1.0 - warDisruption);
    real outMult = techMult * stabMult * disruptMult;

    real effWeather = effectiveWeather(weatherMult, g.Canals);
    real indMult = 1.0 + (real)(nation->Industriousness - 6) * 0.025;
    real rawAgrarian = (farmLabor * 0.31) * soilFactor * effWeather;
    real rawCraft = (urbanLabor * 0.34) * forestFactor * mineFactor * (0.85 + 0.28 * nation->Monetization) * indMult;
    real rawCapital = capProductivity * provinceScale;

    real production = (rawAgrarian + rawCraft + rawCapital + tradeBonus) * outMult;

    real nonAqCapital = fmax2(0.0, g.Capital - g.Aqueducts);
    real granaryMaint = (real)imax(0, nation->Granaries) * GranaryUpkeepGreer;
    real baseCapMaint = nonAqCapital * 0.70 + g.Aqueducts * 0.96 + granaryMaint;
    real complexityDrag = goPow(fmax2(0.0, g.Capital - 64.0), 1.24) * 0.25;
    // Growing population above 400k/province puts rising wear on roads, cisterns, and public works
    real popOver = fmax2(0.0, nation->TotalPopulation() - (real)imax(1, nation->Provinces) * 400.0);
#if defined(KALYRIA_FIXED)
    real popWorksStrain = popOver * 0.0045 + (popOver * (g.Capital * 0.08)) / 1000.0;
#else
    real popWorksStrain = popOver * (0.0045 + g.Capital * 0.00008);
#endif
    real mountedCoinUnused, mountedGrainUnused, mountedGreer;
    MountedUpkeep(nation, &mountedCoinUnused, &mountedGrainUnused, &mountedGreer);
    real milMaint = ((real)nation->StandingTroops / 1000.0) * (0.40 + doc.StandingRatio * 0.55) +
                    (real)nation->Fleet * 0.11 +
                    nation->Fortifications * 0.08 +
                    mountedGreer;
    real extraGrainUnused, extraCoinUnused;
    bool hasTimberPartner, hasOrePartner;
    TradeEndowmentBonuses(nation, world, &extraGrainUnused, &extraCoinUnused, &hasTimberPartner, &hasOrePartner);
    real forestScarcity = fmax2(0.0, (55.0 - g.Forests) * 0.004);
    if (hasTimberPartner) {
        forestScarcity *= 0.5;
    }
    real mineScarcity = fmax2(0.0, (45.0 - g.MineReserves) * 0.003);
    if (hasOrePartner) {
        mineScarcity *= 0.5;
    }
    real depletionOverhead = 1.0 + forestScarcity + mineScarcity;
    real maintEfficiency = fmax2(0.80, 1.0 - (real)t.Civic * 0.03 - (real)t.Mechanics * 0.02);
    real maintMult = depletionOverhead * maintEfficiency;

    real maintenance = fmax2(0.0, (baseCapMaint + complexityDrag + popWorksStrain + milMaint) * maintMult - nation->RepairFund);
    GreerBreakdown r;
    r.Production = RoundTo(production, 2);
    r.Maintenance = RoundTo(maintenance, 2);
    r.Surplus = RoundTo(production - maintenance, 2);
    r.OutAgrarian = RoundTo(rawAgrarian * outMult, 1);
    r.OutCraft = RoundTo(rawCraft * outMult, 1);
    r.OutCapital = RoundTo(rawCapital * outMult, 1);
    r.OutTrade = RoundTo(tradeBonus * outMult, 1);
    r.StabMult = RoundTo(stabMult, 2);
    r.MaintBase = RoundTo(baseCapMaint * maintMult, 1);
    r.MaintComplexity = RoundTo(complexityDrag * maintMult, 1);
    r.MaintMilitary = RoundTo(milMaint * maintMult, 1);
    r.MaintPopStrain = RoundTo(popWorksStrain * maintMult, 1);
    r.DepletionOverheadPct = RoundTo((depletionOverhead - 1.0) * 100.0, 1);
    return r;
}

// CalculateProductionAndMaintenance computes Greer's Production (P) and Maintenance Requirements (Mp).
void CalculateProductionAndMaintenance(Nation *nation, WorldState *world, real weatherMult, real warDisruption, real *out1, real *out2) {
    GreerBreakdown bd = EstimateGreerBreakdown(nation, world, weatherMult, warDisruption);
    *out1 = bd.Production;
    *out2 = bd.Maintenance;
}

// EstimateGrainBalance computes a transparent breakdown of annual grain supply, demand, and net balance.
// Pass warDisruption < 0 to auto-compute from current wars/campaigns.
GrainBalance EstimateGrainBalance(Nation *nation, WorldState *world, real weatherMult, real warDisruption) {
    TmpScope scope;
    domesticGrainPos dom = computeDomesticGrain(nation, world, weatherMult, warDisruption);
    NationTradeFlow tf = nationTradeFlow(nation, world, weatherMult);
    real tradeGrainInflow = tf.NetGrain;
    real totalTradeInflow = tradeGrainInflow + dom.Fisheries;
    real net = dom.Harvest + totalTradeInflow - dom.TotalNeed;

    GrainBalance r;
    r.Harvest = RoundTo(dom.Harvest, 1);
    r.TradeInflow = RoundTo(totalTradeInflow, 1);
    r.TradePactsGrain = RoundTo(tradeGrainInflow, 1);
    r.TradePactsCoin = RoundTo(tf.GrainCoin, 1);
    r.Fisheries = RoundTo(dom.Fisheries, 1);
    r.PopNeed = RoundTo(dom.PopNeed, 1);
    r.ArmyNeed = RoundTo(dom.ArmyNeed, 1);
    r.PrisonerNeed = RoundTo(dom.PrisonerNeed, 1);
    r.TotalNeed = RoundTo(dom.TotalNeed, 1);
    r.WarDisruptionPct = RoundTo(dom.WarDisruptionPct, 1);
    r.Net = RoundTo(net, 1);
    return r;
}

// patronageCost is what a realm pays its scholars this year: nothing when they have no field of study
// set, or have learned all there is in it, since the coin would buy no progress.
real patronageCost(Nation *nation) {
    TechState t = nation->Tech;
    {
        Int *level;
        real *progUnused;
        techFieldPointers(&t, t.Focus, &level, &progUnused);
        if (level == 0 || *level >= 5) {
            return 0;
        }
    }
    if (HasPatronageCosts(nation->Policy.TechPatronage)) {
        real cost = PatronageCosts(nation->Policy.TechPatronage);
        return cost;
    }
    return PatronageCosts("modest");
}

// reformInstalment is the yearly cost of a military reform under way: what is left of its price after
// the quarter paid at the start, spread over its years.
real reformInstalment(Nation *nation) {
    if (sempty(nation->ReformTargetID) || nation->ReformYearsLeft <= 0) {
        return 0;
    }
    const MilitaryDoctrine &doc = Doctrines(nation->ReformTargetID);
    // PORT-NOTE: Go folds the constant expression (1 - reformUpfront) exactly, to 0.75.
    return doc.ReformCostCoin * 0.75 / (real)imax(1, doc.ReformYears);
}

// settleTribute returns what a tributary pays this year: the sum agreed, or all it has if that is
// less. The payer and its overlord balance their books one after the other, and whichever comes
// first settles the figure for both, so that no coin is made or lost on the way.
real WorldState::settleTribute(Str tribID, real due, real means) {
    WorldState *w = this;
    if (w->tributePaid.isNil() || w->tributeYear != w->Year) {
        w->tributePaid.make();
        w->tributeYear = w->Year;
    }
    if (w->tributePaid.has(tribID)) {
        real paid = w->tributePaid.get(tribID);
        return paid;
    }
    real paid = fmin2(due, fmax2(0.0, means));
    w->tributePaid.set(tribID, paid);
    return paid;
}

// EstimateArmyCoinBudget estimates annual coin available for army upkeep at >= moderate tax baseline.
real EstimateArmyCoinBudget(Nation *nation, WorldState *world) {
    TmpScope scope;
    GreerState g = nation->Greer;
    g.SyncWorks(nation->ID);
    PolicyState p = nation->Policy;
    TechState t = nation->Tech;

    SMap<real, 4> taxRates;
    taxRates.set("low", 0.72);
    taxRates.set("moderate", 1.00);
    taxRates.set("heavy", 1.28);
    taxRates.set("punitive", 1.52);
    real taxMult = taxRates.get(p.TaxLevel);
    bool ok = taxRates.has(p.TaxLevel);
    if (!ok) {
        taxMult = 1.0;
    }
    real effTax = fmax2(1.0, taxMult);

    real roadBonus = fmin2(0.26, g.Roads * 0.009);
    real harborBonus = fmin2(0.24, g.Harbors * 0.008);
    real indMult = 1.0 + (real)(nation->Industriousness - 6) * 0.025;

    real urbanCraftMult = 1.0;
    if (seq(p.LandPolicy, "urban_crafts")) {
        urbanCraftMult = 1.12;
    }
    real ruralCoin = nation->Smallholders * 0.065 * (0.25 + 0.75 * nation->Monetization) * (1.0 + roadBonus);
    real urbanCoin = nation->UrbanFree * (0.175 + 0.022 * (real)t.Mechanics) * (0.45 + 0.55 * nation->Monetization) * indMult * (1.0 + harborBonus) * urbanCraftMult;
    real estateCoin = nation->Slaves * nation->EstateShare * 0.115 * (0.35 + 0.65 * nation->Monetization);
    // PORT-NOTE: Go's ProvinceCountsByKind may be called on a nil world (it then counts by first
    // owner), so in Go this function works without a world. The C++ member cannot be called on
    // a null world; the only caller, SustainableTroops, never passes one.
    real mineCoin = (g.MineReserves / 75.0) * 42.0 * (0.5 + 0.5 * nation->Monetization) * (1.0 + roadBonus) +
            #if defined(KALYRIA_COMPACT)
        (real)world->ProvinceKindCount(nation->ID, PK_MINING) * 3.5;
#else
        (real)world->ProvinceCountsByKind(nation->ID).get("mining") * 3.5;
#endif
    real tradeCoin = 0.0;
    real tributeIn = 0.0;
    real tributeOut = 0.0;
    if (world != 0) {
        // Use stable baseline merchandise coin (not standing-army-sensitive grain export windfalls)
        tradeCoin = nationTradeFlow(nation, world, 1.0).MerchCoin;
        for (int i = 0; i < NATION_COUNT; i++) {
            Str tribID = NationOrder[i];
            if (!world->Tributes.has(tribID)) {
                continue;
            }
            Tribute info = world->Tributes.get(tribID);
            if (seq(info.Overlord, nation->ID) && world->Nations.get(tribID) != 0 && world->Nations.get(tribID)->Alive && !world->AtWar(tribID, nation->ID)) {
                tributeIn += info.Amount;
            } else if (seq(tribID, nation->ID) && world->Nations.get(info.Overlord) != 0 && world->Nations.get(info.Overlord)->Alive && !world->AtWar(tribID, info.Overlord)) {
                tributeOut += info.Amount;
            }
        }
    }
    real grossCoin = (ruralCoin + urbanCoin + estateCoin + mineCoin) * effTax * (0.85 + 0.15 * nation->CoinPurity) + tradeCoin + tributeIn;

    real fleetCoin = (real)nation->Fleet * 0.70;
    real capStanceMult = 1.0;
    if (seq(p.CapitalStance, "expand")) {
        capStanceMult = 1.25;
    } else if (seq(p.CapitalStance, "retrench")) {
        capStanceMult = 0.72;
    }
    real nonAqCapital = fmax2(0.0, g.Capital - g.Aqueducts);
    real capitalCoin = (nonAqCapital * 0.44 + g.Aqueducts * 0.68) * capStanceMult + (real)imax(0, nation->Granaries) * GranaryUpkeepCoin;
    real patronageCoin = patronageCost(nation);
    real reformCoin = reformInstalment(nation);
    real prisonerCoin, prisonerGrainUnused;
    nation->PrisonerUpkeep(&prisonerCoin, &prisonerGrainUnused);
    real campGrainUnused, campCoin;
    campaignFieldUpkeep(nation->ID, world, &campGrainUnused, &campCoin);
    real mountedCoin, mountedGrainUnused, mountedGreerUnused;
    MountedUpkeep(nation, &mountedCoin, &mountedGrainUnused, &mountedGreerUnused);
    return grossCoin - (fleetCoin + capitalCoin + patronageCoin + reformCoin + prisonerCoin + tributeOut + campCoin + mountedCoin);
}

// SustainableTroops returns the maximum standing army size the nation can sustain given manpower, grain, and coin.
Int Nation::SustainableTroops(WorldState *world) {
    Nation *n = this;
    const MilitaryDoctrine &doc = Doctrines(n->DoctrineID);
    Int maxPool = n->MaxLevyPool(doc);
    if (world == 0) {
        return maxPool;
    }
    GrainBalance gb = EstimateGrainBalance(n, world, 1.0, 0.0);
    real mountedCoinUnused, mountedGrain, mountedGreerUnused;
    MountedUpkeep(n, &mountedCoinUnused, &mountedGrain, &mountedGreerUnused);
    real grainBuf = fmin2(15.0, n->GrainStores * 0.05);
    // Exporting surplus grain via trade pacts is optional; when calculating levy capacity, count fisheries and any net imports.
    real availGrain = gb.Harvest + fmax2(gb.Fisheries, gb.TradeInflow) - gb.PopNeed - gb.PrisonerNeed - mountedGrain + grainBuf;
    Int grainCap = 0;
    if (availGrain > 0 && doc.UpkeepGrainPerK > 0) {
#if defined(KALYRIA_FIXED)
        grainCap = fxKToHeadcount(availGrain / doc.UpkeepGrainPerK);
#else
        grainCap = (Int)((availGrain / doc.UpkeepGrainPerK) * 1000.0);
#endif
    }
    real coinBuf = fmin2(25.0, n->Treasury * 0.05);
    real availCoin = EstimateArmyCoinBudget(n, world) + coinBuf;
    Int coinCap = 0;
    if (availCoin > 0 && doc.UpkeepCoinPerK > 0) {
#if defined(KALYRIA_FIXED)
        coinCap = fxKToHeadcount(availCoin / doc.UpkeepCoinPerK);
#else
        coinCap = (Int)((availCoin / doc.UpkeepCoinPerK) * 1000.0);
#endif
    }
    // Coastal and trading realms can spend surplus coin to buy sea/caravan grain for their people and garrisons.
    if ((n->IsCoastal || world->TradePartnersOf(n->ID).len() > 0) && availCoin > 0) {
        real gPrice = fmax2(1.0, GrainPrice(n, world));
        real effectiveCoin = availCoin + availGrain * gPrice;
        if (effectiveCoin > 0 && (doc.UpkeepCoinPerK + doc.UpkeepGrainPerK * gPrice) > 0) {
#if defined(KALYRIA_FIXED)
            Int combinedCap = fxKToHeadcount(effectiveCoin / (doc.UpkeepCoinPerK + doc.UpkeepGrainPerK * gPrice));
#else
            Int combinedCap = (Int)((effectiveCoin / (doc.UpkeepCoinPerK + doc.UpkeepGrainPerK * gPrice)) * 1000.0);
#endif
            if (combinedCap > grainCap) {
                grainCap = combinedCap;
            }
        }
    }
    return imax(0, imin(maxPool, imin(grainCap, coinCap)));
}
