// economy2.cpp - the second half of the translation of internal/game/economy.go: the annual
// economy. (The Go file is one; its translation is two because of the 16-bit build, set aside
// on the git branch retro-dos16, where a file's code had to fit in 64K.)
#include "api.h"

LOCAL void runAnnualEconomyPart2(Nation *nation, WorldState *world, RNG *rng, real weatherMult, Str weatherName,
                                 Int activeWars, Int deployedTroops, bool famine, real famineDeathsK,
                                 real capLimit, real preOverflowNet, real popNeed, StrList &notes);

// RunAnnualEconomy executes one year of Greer resource/capital flows, agriculture, coin, society, and tech.
StrList RunAnnualEconomy(Nation *nation, WorldState *world, RNG *rng, real weatherMult, Str weatherName) {
    StrList notes;
    if (!nation->Alive) {
        return notes;
    }
    if (sempty(weatherName)) {
        weatherName = "Normal";
    }

    nation->LastWeather = keep(weatherName);
    GreerState *g = &nation->Greer;
    g->SyncWorks(nation->ID);
    PolicyState *p = &nation->Policy;
    TechState *t = &nation->Tech;
    MilitaryDoctrine doc = Doctrines(nation->DoctrineID);

    Int activeWars = world->EnemiesOf(nation->ID).len();
    real warDisruption;
    Int deployedTroops;
    computeWarDisruption(nation, world, &warDisruption, &deployedTroops);

    // 1. ECOLOGICAL DEPLETION & REGENERATION
    real estateErosion = nation->EstateShare * 2.4;
    real popPressure = (nation->TotalPopulation() / fmax2(1.0, (real)nation->Provinces * 420.0)) * 1.45;
    real punitiveDrain = 0.0;
    if (seq(p->TaxLevel, "punitive")) {
        punitiveDrain = 0.6;
    }
    real soilDrain = estateErosion + popPressure + punitiveDrain;
    real soilRegen = 1.85 + (real)t->Agronomy * 0.38 + (g->VirginLand / 100.0) * 1.15 +
#if defined(KALYRIA_COMPACT)
        (real)world->ProvinceKindCount(nation->ID, PK_BREADBASKET) * 0.25;
#else
        (real)world->ProvinceCountsByKind(nation->ID).get("breadbasket") * 0.25;
#endif
    if (seq(p->LandPolicy, "fallow_restoration")) {
        soilRegen += 2.2;
        soilDrain *= 0.72;
    } else if (seq(p->LandPolicy, "favor_smallholders")) {
        soilRegen += 0.6;
        soilDrain *= 0.90;
    } else if (seq(p->LandPolicy, "urban_crafts")) {
        soilDrain *= 0.94;
    } else if (seq(p->LandPolicy, "favor_estates")) {
        soilDrain *= 1.18;
    }
    g->SoilFertility = Clamp(g->SoilFertility + soilRegen - soilDrain, 15.0, 120.0);

    if (soilDrain > soilRegen * 0.85 && g->VirginLand > 0) {
        g->VirginLand = Clamp(g->VirginLand - (soilDrain - soilRegen * 0.7) * 0.55, 0.0, 100.0);
    }

    wearResources(nation, world, activeWars);

    // 2. GREER PRODUCTION vs MAINTENANCE & CATABOLIC COLLAPSE LOOP
    real prod, maint;
    CalculateProductionAndMaintenance(nation, world, weatherMult, warDisruption, &prod, &maint);
    real surplus = prod - maint;
    nation->RepairFund = 0; // spent
    g->LastProduction = prod;
    g->LastMaintenance = maint;
    g->LastSurplus = RoundTo(surplus, 2);

    real avgEco = 0.45 * g->SoilFertility + 0.30 * g->Forests + 0.25 * g->MineReserves;

    if (surplus >= 0) {
        g->CrisisStreak = 0;
        g->CrisisType = "none";
        if (surplus < maint * thinMargin) {
            g->CollapseStage = imax(0, imin(g->CollapseStage, 1));
            if (g->CollapseStage == 0) {
                g->CollapseStage = 1;
            }
        } else if (g->CollapseStage > 0 && surplus > maint * comfortableMargin) {
            g->CollapseStage--;
        }

        real change = worksChange(*g, p->CapitalStance, surplus, maint);
        real actual = applyWorksChange(g, nation->ID, p->WorksFocus, change);
        if (seq(p->CapitalStance, "expand") && actual > 0) {
            nation->Prestige = Clamp(nation->Prestige + 0.8, 0.0, 100.0);
        } else if (seq(p->CapitalStance, "retrench")) {
            g->Waste += fmax2(0.0, -actual) * 0.5;
            nation->Prestige = Clamp(nation->Prestige - 0.9, 0.0, 100.0);
            notes.push("As ordered, some of the public works were let go, easing the burden of upkeep.");
        } else {
            g->Waste = fmax2(0.0, g->Waste - fmax2(0.0, actual)); // ruins mended
        }
    } else {
        real deficit = goAbs(surplus);
        g->CrisisStreak++;
        bool isDepletion = avgEco < 56.0 || g->CrisisStreak >= 2;

        if (!isDepletion) {
            g->CrisisType = "maintenance";
            g->CollapseStage = imax(g->CollapseStage, 2);
            real decay = fmin2(g->Capital * 0.10, fmax2(2.2, deficit * 0.55));
            if (seq(p->CapitalStance, "retrench")) {
                decay = fmax2(decay * 0.75, -worksChange(*g, "retrench", surplus, maint)); // never less than was meant to go
                applyWorksChange(g, nation->ID, p->WorksFocus, -decay);
            } else {
                g->Capital = Clamp(g->Capital - decay, 12.0, 160.0);
                g->SyncWorks(nation->ID);
            }
            g->Waste += decay;
            nation->Stability = Clamp(nation->Stability - 3.5, 0.0, 100.0);
            nation->Fortifications = Clamp(nation->Fortifications - 2.0, 10.0, 100.0);
            notes.push(sfmt(
                "MAINTENANCE CRISIS: Output (%.1f) fell short of maintenance (%.1f); %.1f of roads, canals, and public works decayed into ruin.",
                prod, maint, decay));
        } else {
            g->CrisisType = "depletion";
            if (g->CollapseStage < 3) {
                g->CollapseStage = 3;
            } else if (g->CrisisStreak >= 3 && g->CollapseStage < 5) {
                g->CollapseStage++;
            }

            real stepLoss = fmin2(g->Capital * 0.15, fmax2(3.5, deficit * 0.78));
            real stabHit = 6.5;
            if (seq(p->CapitalStance, "retrench")) {
                stepLoss = fmax2(stepLoss * 0.80, -worksChange(*g, "retrench", surplus, maint));
                stabHit = 3.5;
                applyWorksChange(g, nation->ID, p->WorksFocus, -stepLoss);
            } else {
                g->Capital = Clamp(g->Capital - stepLoss, 12.0, 160.0);
                g->SyncWorks(nation->ID);
            }
            g->Waste += stepLoss;
            nation->Stability = Clamp(nation->Stability - stabHit, 0.0, 100.0);
            nation->Fortifications = Clamp(nation->Fortifications - 3.5, 10.0, 100.0);
            nation->Prestige = Clamp(nation->Prestige - 2.5, 0.0, 100.0);
            Str infraOwner = "your infrastructure";
            if (!seq(nation->ID, world->PlayerID)) {
                infraOwner = scat(nation->ShortName, "'s infrastructure");
            }
            notes.push(sfmt(
                "SEVERE DECLINE (Stage %ld): Depleted lands can no longer sustain %s (Output %.1f < Maint %.1f); %.1f of infrastructure fell into ruin!",
                g->CollapseStage, infraOwner, prod, maint, stepLoss));
        }
    }

    // 3. AGRICULTURE & GRAIN BALANCE
    GrainBalance grainEst = EstimateGrainBalance(nation, world, weatherMult, warDisruption);
    real grainNet = grainEst.Harvest + grainEst.TradeInflow - grainEst.TotalNeed;

    // 4. MONETIZED TREASURY, TAXES, COIN DEBASEMENT & UPKEEP
    SMap<real, 4> taxRates;
    taxRates.set("low", 0.72);
    taxRates.set("moderate", 1.00);
    taxRates.set("heavy", 1.28);
    taxRates.set("punitive", 1.52);
    real taxMult = taxRates.get(p->TaxLevel);
    bool ok = taxRates.has(p->TaxLevel);
    if (!ok) {
        taxMult = 1.0;
    }

    real roadBonus = fmin2(0.26, g->Roads * 0.009);
    real harborBonus = fmin2(0.24, g->Harbors * 0.008);
    real indMult = 1.0 + (real)(nation->Industriousness - 6) * 0.025;

    real urbanCraftMult = 1.0;
    if (seq(p->LandPolicy, "urban_crafts")) {
        urbanCraftMult = 1.12;
    }
    real ruralCoin = nation->Smallholders * 0.065 * (0.25 + 0.75 * nation->Monetization) * (1.0 + roadBonus);
    real urbanCoin = nation->UrbanFree * (0.175 + 0.022 * (real)t->Mechanics) * (0.45 + 0.55 * nation->Monetization) * indMult * (1.0 + harborBonus) * urbanCraftMult;
    real estateCoin = nation->Slaves * nation->EstateShare * 0.115 * (0.35 + 0.65 * nation->Monetization);
    real mineCoin = (g->MineReserves / 75.0) * 42.0 * (0.5 + 0.5 * nation->Monetization) * (1.0 + roadBonus) +
            #if defined(KALYRIA_COMPACT)
        (real)world->ProvinceKindCount(nation->ID, PK_MINING) * 3.5;
#else
        (real)world->ProvinceCountsByKind(nation->ID).get("mining") * 3.5;
#endif
    NationTradeFlow tradeFlow = nationTradeFlow(nation, world, weatherMult);
    real tradeCoin = tradeFlow.TotalCoin;
    real lostTradeCoin = tradeFlow.LostCoin;
    real blockadeSev;
    Str blockaderID;
    NavalBlockadeSeverity(nation, world, &blockadeSev, &blockaderID);
    if (blockadeSev > 0 && !sempty(blockaderID)) {
        Nation *blockader = world->Nations.get(blockaderID);
        if (blockader != 0 && blockader->Alive) {
            real prizeCoin = RoundTo(lostTradeCoin * 0.30, 1);
            if (prizeCoin >= 3.0) {
                blockader->Treasury += prizeCoin;
            }
            if (blockadeSev >= 0.15) {
                if (prizeCoin >= 3.0) {
                    notes.push(sfmt(
                        "NAVAL BLOCKADE: Warships of %s harassed %s's ports and sea lanes (%.0f%% blockade), cutting maritime trade and seizing %.0f %s in merchant prizes.",
                        blockader->ShortName, nation->ShortName, blockadeSev * 100, prizeCoin, blockader->CurrencyName));
                } else {
                    notes.push(sfmt(
                        "NAVAL BLOCKADE: Warships of %s harassed %s's ports and sea lanes (%.0f%% blockade), choking maritime trade and fisheries.",
                        blockader->ShortName, nation->ShortName, blockadeSev * 100));
                }
            }
        }
    }

    real domesticGrossCoin = (ruralCoin + urbanCoin + estateCoin + mineCoin) * taxMult * (0.85 + 0.15 * nation->CoinPurity) + tradeCoin;

    // Tribute flows (iterate sorted keys for determinism)
    real tributeIn = 0.0;
    real tributeOut = 0.0;
    StrList tribIDs;
    for (int i = 0; i < NATION_COUNT; i++) {
        if (!world->Tributes.hasAt(i)) {
            continue;
        }
        Str tid = NationOrder[i];
        tribIDs.push(tid);
    }
    sortStrs(tribIDs);
    for (int i = 0; i < tribIDs.len(); i++) {
        Str tribID = tribIDs[i];
        Tribute info = world->Tributes.get(tribID);
        Str overlordID = info.Overlord;
        if (world->Nations.get(tribID) == 0 || !world->Nations.get(tribID)->Alive ||
            world->Nations.get(overlordID) == 0 || !world->Nations.get(overlordID)->Alive ||
            world->AtWar(tribID, overlordID)) {
            world->Tributes.del(tribID);
            continue;
        }
        if (seq(overlordID, nation->ID)) {
            tributeIn += world->settleTribute(tribID, info.Amount, world->Nations.get(tribID)->Treasury);
        } else if (seq(tribID, nation->ID)) {
            tributeOut += world->settleTribute(tribID, info.Amount, nation->Treasury + domesticGrossCoin);
        }
    }

    real grossCoin = domesticGrossCoin + tributeIn;

    // Coinage policy
    real debaseBonus = 0.0;
    real recoinCoin = 0.0;
    if (seq(p->CoinPolicy, "mild_debase")) {
        debaseBonus = fmax2(0.0, domesticGrossCoin) * 0.18;
        nation->CoinPurity = Clamp(nation->CoinPurity - 0.04, 0.40, 1.00);
        nation->Stability = Clamp(nation->Stability - 1.2, 0.0, 100.0);
        notes.push(sfmt("Mild coin debasement raised %.0f %s (purity now %.0f%%).", debaseBonus, nation->CurrencyName, nation->CoinPurity * 100));
    } else if (seq(p->CoinPolicy, "heavy_debase")) {
        debaseBonus = fmax2(0.0, domesticGrossCoin) * 0.36;
        nation->CoinPurity = Clamp(nation->CoinPurity - 0.09, 0.40, 1.00);
        nation->Stability = Clamp(nation->Stability - 3.5, 0.0, 100.0);
        notes.push(sfmt("Heavy coin debasement flooded the markets with base metal (+%.0f, purity %.0f%%), provoking anger among merchants.", debaseBonus, nation->CoinPurity * 100));
    } else {
        if (nation->CoinPurity < 0.98) {
            real recoinCost = 18.0;
            if (nation->Treasury > recoinCost * 2) {
                recoinCoin = recoinCost;
                nation->CoinPurity = Clamp(nation->CoinPurity + 0.03, 0.40, 1.00);
            }
        }
    }

    // Expenditures
    real campGrainUnused, campCoin;
    campaignFieldUpkeep(nation->ID, world, &campGrainUnused, &campCoin);
    real mountedCoin, mountedGrainUnused, mountedGreerUnused;
    MountedUpkeep(nation, &mountedCoin, &mountedGrainUnused, &mountedGreerUnused);
    real armyCoin = ((real)nation->StandingTroops / 1000.0) * doc.UpkeepCoinPerK + campCoin + mountedCoin;
    real fleetCoin = (real)nation->Fleet * 0.70;
    real capStanceMult = 1.0;
    if (seq(p->CapitalStance, "expand")) {
        capStanceMult = 1.25;
    } else if (seq(p->CapitalStance, "retrench")) {
        capStanceMult = 0.72;
    }
    real nonAqCapital = fmax2(0.0, g->Capital - g->Aqueducts);
    real capitalCoin = (nonAqCapital * 0.44 + g->Aqueducts * 0.68) * capStanceMult + (real)imax(0, nation->Granaries) * GranaryUpkeepCoin;
    real patronageCoin = patronageCost(nation);

    real reformCoin = reformInstalment(nation);

    real prisonerCoin, prisonerGrain;
    nation->PrisonerUpkeep(&prisonerCoin, &prisonerGrain);
    if (prisonerCoin >= 2.0 || prisonerGrain >= 0.5) {
        Int heldMil;
        real heldCiv;
        nation->HeldPrisonerCounts(&heldMil, &heldCiv);
        if (heldMil > 0 || heldCiv > 0.01) {
            notes.push(sfmt(
                "Prisoner camp upkeep: guarding and feeding %s soldiers and %.1fk civilians cost %.0f %s and %.1fk grain.",
                FormatComma(heldMil), heldCiv, prisonerCoin, nation->CurrencyName, prisonerGrain));
        }
    }

    real totalExpenses = armyCoin + fleetCoin + capitalCoin + patronageCoin + reformCoin + prisonerCoin + tributeOut + recoinCoin;
    real coinNet = grossCoin + debaseBonus - totalExpenses;
    nation->Treasury += coinNet;

    // Emergency grain import using this year's coin
    if (grainNet < 0 && (nation->GrainStores + grainNet) < 15.0) {
        StrList partners = world->TradePartnersOf(nation->ID);
        if ((partners.len() > 0 || nation->IsCoastal) && nation->Treasury > 15.0) {
            real needed = fmin2(75.0, goAbs(grainNet) + 15.0 - fmax2(0.0, nation->GrainStores));
            if (nation->IsIsland && blockadeSev >= 0.55) {
                needed = fmin2(needed, 25.0);
            }
            real importPrice = (1.8 / fmax2(0.55, nation->CoinPurity)) * (1.0 + blockadeSev * 1.10);
            real canBuy = fmin2(needed, (nation->Treasury * 0.70) / importPrice);
            if (canBuy > 2.0) {
                real cost = canBuy * importPrice;
                nation->Treasury -= cost;
                coinNet -= cost;
                grainNet += canBuy;
                notes.push(sfmt(
                    "Merchants imported %.0fk grain by sea and caravan for %.0f %s to stave off hunger.",
                    canBuy, cost, nation->CurrencyName));
            }
        }
    }

    real preOverflowNet = grainNet;
    nation->GrainStores += grainNet;
    nation->LastGrainNet = RoundTo(grainNet, 1);

    // Excess grain above granary capacity spoils unless trade shipping and harbors carry it to market
    real capLimit = nation->GranaryCapacity();
    if (nation->GrainStores > capLimit) {
        real overflow = nation->GrainStores - capLimit;
        real partners = (real)world->TradePartnersOf(nation->ID).len();
        real exportShare = Clamp(0.12 + partners * 0.18 + (g->Harbors * 0.010 + g->Roads * 0.005), 0.12, 0.78);
        if (world->EnemiesOf(nation->ID).len() > 0 && partners == 0) {
            exportShare *= 0.5;
        }
        real exported = overflow * exportShare;
        real spoiled = overflow - exported;
        // Account for depressed prices if the ruler already unloaded heavy grain on the market this year
        real satDepth = grainMarketDepth(nation, world);
        real satMult = fmax2(0.30, 1.0 / (1.0 + nation->GrainSoldThisYear / fmax2(1.0, satDepth)));
        real marketSale = exported * nation->Monetization * 1.10 * nation->CoinPurity * satMult;
        nation->Treasury += marketSale;
        coinNet += marketSale;
        nation->GrainStores = capLimit;
        if (spoiled >= 12.0 && seq(nation->ID, world->PlayerID)) {
            notes.push(sfmt(
                "Granary overflow: %.0fk surplus grain spoiled for want of storehouses and shipping (%.0fk sold abroad for %.0f %s). Build more granaries, sell excess on the market, or trade with grain-hungry realms.",
                spoiled, exported, marketSale, nation->CurrencyName));
        }
    }
    nation->GrainSoldThisYear = 0.0;

    nation->LastCoinNet = RoundTo(coinNet, 1);

    // Famine check
    bool famine = false;
    real famineDeathsK = 0.0;
    if (nation->GrainStores < 0) {
        famine = true;
        real shortfall = goAbs(nation->GrainStores);
        nation->GrainStores = 0.0;
        real mortality = fmin2(0.11, 0.025 + shortfall / fmax2(80.0, nation->TotalPopulation() * 0.25));
        real lostSmall = nation->Smallholders * (mortality * 0.95);
        real lostUrban = nation->UrbanFree * (mortality * 1.15);
        real lostSlaves = nation->Slaves * (mortality * 1.10);
        nation->Smallholders -= lostSmall;
        nation->UrbanFree -= lostUrban;
        nation->Slaves -= lostSlaves;
        famineDeathsK = lostSmall + lostUrban + lostSlaves;
        nation->ScaleCaptives("", 1.0 - mortality);
        world->SyncCaptiveMaps();
        nation->Stability = Clamp(nation->Stability - (6.0 + mortality * 65.0), 0.0, 100.0);
        nation->SlaveUnrest = Clamp(nation->SlaveUnrest + 7.5, 0.0, 100.0);
        notes.push(sfmt(
            "FAMINE! With the granaries empty, roughly %.1f%% of the people perished or fled, kindling bitter unrest. (Consult the Food & Grain ledger: import grain, seek Trade Pacts, improve farmlands, or reduce military rations.)",
            mortality * 100));
    }

    // Treasury insolvency & mercenary mutiny risk
    bool insolvent = false;
    if (nation->Treasury < 0) {
        insolvent = true;
        // PORT-NOTE: Go's local is named short, which is a C++ keyword; it is shortBy here.
        real shortBy = goAbs(nation->Treasury);
        nation->Treasury = 0.0;
        nation->Stability = Clamp(nation->Stability - 4.5, 0.0, 100.0);
        nation->ArmyTraining = Clamp(nation->ArmyTraining - 4.0, 20.0, 100.0);
        if (doc.MercenaryReliance >= 0.4 && nation->StandingTroops > 0) {
            Int deserted = imin(nation->StandingTroops, imax(100, realToInt((real)nation->StandingTroops * 0.14)));
            nation->StandingTroops = imax(0, nation->StandingTroops - deserted);
            nation->RemoveTroopsProportionally(deserted);
            notes.push(sfmt(
                "TREASURY EMPTY! Unpaid mercenaries deserted the standards (%s lost) and pillaged the border towns!",
                FormatComma(deserted)));
        } else {
            notes.push(sfmt(
                "TREASURY DEFICIT (%.0f %s unpaid): Magistrates and garrisons went unpaid, sapping civic order and readiness.",
                shortBy, nation->CurrencyName));
        }
    }

    // Horses perish or go unshod during famine or treasury insolvency
    if ((famine || insolvent) && (nation->FastCavalry > 0 || nation->Chariots > 0)) {
        Int lostCav = 0;
        if (nation->FastCavalry > 0) {
            lostCav = imin(nation->FastCavalry, imax(1, realToInt(goRound((real)nation->FastCavalry * 0.12))));
            nation->FastCavalry -= lostCav;
        }
        Int lostCh = 0;
        if (nation->Chariots > 0) {
            lostCh = imin(nation->Chariots, imax(1, realToInt(goRound((real)nation->Chariots * 0.15))));
            nation->Chariots -= lostCh;
        }
        world->ReconcileCampaignForces();
        StrList horseParts;
        if (lostCav > 0) {
            horseParts.push(sfmt("%s fast horsemen", FormatComma(lostCav)));
        }
        if (lostCh > 0) {
            horseParts.push(sfmt("%ld %s", lostCh, Pluralize(lostCh, "war-chariot", "war-chariots")));
        }
        if (horseParts.len() > 0) {
            Str cause = "empty coffers";
            if (famine) {
                cause = "want of fodder";
            }
            notes.push(sfmt(
                "STABLES THINNED: Through %s, mounts perished or went unshod (%s lost).",
                cause, sjoin(horseParts, " and ")));
        }
    }

    runAnnualEconomyPart2(nation, world, rng, weatherMult, weatherName, activeWars, deployedTroops,
                          famine, famineDeathsK, capLimit, preOverflowNet, grainEst.PopNeed, notes);
    return notes;
}

LOCAL void runAnnualEconomyPart2(Nation *nation, WorldState *world, RNG *rng, real weatherMult, Str weatherName,
                                 Int activeWars, Int deployedTroops, bool famine, real famineDeathsK,
                                 real capLimit, real preOverflowNet, real popNeed, StrList &notes) {
    GreerState *g = &nation->Greer;
    PolicyState *p = &nation->Policy;
    TechState *t = &nation->Tech;

    // 5. BASIC DEMOGRAPHICS (BIRTHS & DEATHS), SOCIAL DYNAMICS, SLAVERY & MONETIZATION
    real freeBirthRate = 0.031;
    real freeDeathRate = fmax2(0.014, 0.022 - (real)t->Philosophy * 0.0012);
    if (weatherMult >= 1.05) {
        freeBirthRate += 0.003;
    }
    if (activeWars > 0) {
        freeBirthRate -= 0.004;
        freeDeathRate += 0.004;
    }
    if (g->CollapseStage >= 3) {
        freeBirthRate -= 0.004;
        freeDeathRate += 0.004;
    }
    // Sustained grain surpluses & full granaries encourage larger families and urban growth,
    // which over 10-20 years consume more grain and strain public works.
    real abundanceBirthBoost = 0.0;
    if (!famine) {
        real fillRatio = Clamp(nation->GrainStores / fmax2(1.0, capLimit), 0.0, 1.0);
        real surplusRatio = preOverflowNet / fmax2(20.0, popNeed);
        if (surplusRatio > 0.06 || fillRatio > 0.55) {
            abundanceBirthBoost = Clamp(fmax2(0.0, surplusRatio - 0.06) * 0.028, 0.0, 0.012) +
                                  Clamp(fmax2(0.0, fillRatio - 0.55) * 0.015, 0.0, 0.006);
            real abundanceDeathCut = Clamp(fmax2(0.0, surplusRatio - 0.06) * 0.005 + fmax2(0.0, fillRatio - 0.60) * 0.003, 0.0, 0.0025);
            freeBirthRate += abundanceBirthBoost;
            freeDeathRate = fmax2(0.012, freeDeathRate - abundanceDeathCut);
        }
        if (abundanceBirthBoost >= 0.009 && seq(nation->ID, world->PlayerID) && world->Year % 4 == 0) {
            notes.push("Abundant grain and full granaries encouraged larger families and growing towns, which will consume more grain and weigh harder upon our public works in years to come.");
        }
    }
    // Logistic density moderation: once a realm exceeds ~520k people per province, crowding gently slows
    // further natural increase rather than exploding exponentially into sudden carrying-capacity collapse.
    real popPerProv = nation->TotalPopulation() / fmax2(1.0, (real)imax(1, nation->Provinces));
    if (popPerProv > 520.0) {
#if defined(KALYRIA_FIXED)
        real crowdDrag = Clamp(((popPerProv - 520.0) * 0.038) / 1000.0, 0.0, 0.018);
#else
        real crowdDrag = Clamp((popPerProv - 520.0) * 0.000038, 0.0, 0.018);
#endif
        freeBirthRate = fmax2(0.016, freeBirthRate - crowdDrag);
    }
    if (famine) {
        freeBirthRate *= 0.50;
    }
    real smallBirthBonus = 0.0;
    if (seq(p->LandPolicy, "favor_smallholders")) {
        smallBirthBonus = 0.0025;
    }
    real slaveBirthRate = 0.020 + abundanceBirthBoost * 0.25;
    if (popPerProv > 520.0) {
#if defined(KALYRIA_FIXED)
        slaveBirthRate = fmax2(0.014, slaveBirthRate - Clamp(((popPerProv - 520.0) * 0.015) / 1000.0, 0.0, 0.006));
#else
        slaveBirthRate = fmax2(0.014, slaveBirthRate - Clamp((popPerProv - 520.0) * 0.000015, 0.0, 0.006));
#endif
    }
    real slaveDeathRate = 0.019;
    if (seq(p->SlaveryPolicy, "expand_slavery")) {
        slaveDeathRate += 0.004;
    }
    if (famine) {
        slaveBirthRate *= 0.45;
    }

    real cov = AqueductCoverage(nation);
    real urbanDeathAdj = 0.0025 - 0.0038 * fmin2(1.1, cov);

    real birthsSmall = nation->Smallholders * (freeBirthRate + smallBirthBonus);
    real deathsSmall = nation->Smallholders * freeDeathRate;
    real birthsUrban = nation->UrbanFree * (freeBirthRate + 0.0015);
    real deathsUrban = nation->UrbanFree * fmax2(0.010, freeDeathRate + urbanDeathAdj);
    real birthsSlaves = nation->Slaves * slaveBirthRate;
    real deathsSlaves = nation->Slaves * slaveDeathRate;

    if (!famine) {
        nation->Smallholders = fmax2(40.0, nation->Smallholders + birthsSmall - deathsSmall);
        nation->UrbanFree = fmax2(20.0, nation->UrbanFree + birthsUrban - deathsUrban);
        nation->Slaves = fmax2(0.0, nation->Slaves + birthsSlaves - deathsSlaves);
        // Cheap abundant grain, crowded rural lands, or active town charters draw surplus country folk into the cities
        real ruralDensity = (nation->Smallholders + nation->Slaves) / fmax2(1.0, (real)imax(1, nation->Provinces));
        real migRate = 0.0;
        if (abundanceBirthBoost >= 0.005) {
            migRate += abundanceBirthBoost * 0.65;
        }
        if (ruralDensity > 240.0) {
#if defined(KALYRIA_FIXED)
            migRate += fmin2(0.014, ((ruralDensity - 240.0) * 0.12) / 1000.0);
#else
            migRate += fmin2(0.014, (ruralDensity - 240.0) * 0.00012);
#endif
        }
        if (seq(p->LandPolicy, "urban_crafts")) {
            migRate += 0.022;
        }
        if (migRate > 0 && nation->Smallholders > 120.0) {
            // Healthy, well-watered towns attract rural migrants; pestilent unsewered slums repel them
            real covFloor = 0.15;
            if (seq(p->LandPolicy, "urban_crafts")) {
                covFloor = 0.35;
            }
            migRate *= Clamp(cov, covFloor, 1.15);
            real migrated = fmin2(nation->Smallholders - 120.0, nation->Smallholders * migRate);
            nation->Smallholders -= migrated;
            nation->UrbanFree += migrated;
        }
    }
    real totalBirthsK = 0.0;
    real totalDeathsK = famineDeathsK; // in a famine, its toll is the whole count
    if (!famine) {
        totalBirthsK = birthsSmall + birthsUrban + birthsSlaves;
        totalDeathsK += deathsSmall + deathsUrban + deathsSlaves;
    }

    real estateShift = 0.0;
    if (seq(p->LandPolicy, "favor_estates")) {
        estateShift += 0.018;
    } else if (seq(p->LandPolicy, "favor_smallholders")) {
        estateShift -= 0.016;
        nation->Stability = Clamp(nation->Stability + 0.6, 0.0, 100.0);
    }
    if (nation->SlaveRatio() > 0.35) {
        // Flooding the countryside with massive slave labor crowds out free smallholders
        estateShift += 0.012;
    }
    // Latifundia encroachment: great slave-worked estates gradually displace smallholders into towns
    real latifundiaFrac = 0.0;
    if (seq(p->LandPolicy, "favor_estates")) {
        latifundiaFrac += 0.012;
    }
    if (nation->SlaveRatio() > 0.35) {
        latifundiaFrac += 0.008;
    }
    if (latifundiaFrac > 0) {
        real disp = fmin2(nation->Smallholders * latifundiaFrac, fmax2(0.0, nation->Smallholders - 80.0));
        nation->Smallholders -= disp;
        nation->UrbanFree += disp * 0.92;
    }
    if (seq(p->TaxLevel, "heavy") || seq(p->TaxLevel, "punitive")) {
        if (seq(p->TaxLevel, "heavy")) {
            estateShift += 0.012;
        } else {
            estateShift += 0.024;
        }
        real dispFrac = 0.032;
        real stabDrop = 4.5;
        if (seq(p->TaxLevel, "heavy")) {
            dispFrac = 0.018;
            stabDrop = 1.8;
        }
        real displaced = fmin2(nation->Smallholders * dispFrac, fmax2(0.0, nation->Smallholders - 80.0));
        nation->Smallholders -= displaced;
        nation->UrbanFree += displaced * 0.85;
        nation->Stability = Clamp(nation->Stability - stabDrop, 0.0, 100.0);
    } else if (seq(p->TaxLevel, "low")) {
        nation->Stability = Clamp(nation->Stability + 1.5, 0.0, 100.0);
    }
    nation->EstateShare = Clamp(nation->EstateShare + estateShift, 0.08, 0.78);

    // Slavery policy & foreign slave restiveness
    real foreignSlavesK, restiveHeadcountK, eligibleUnused;
    nation->ForeignSlaveCounts(&foreignSlavesK, &restiveHeadcountK, &eligibleUnused);
    real restiveWeightK = nation->ForeignSlaveRestiveWeight();
    real foreignRestivePressure = 0.0;
    if (restiveWeightK > 0.05) {
        real foreignSlaveShare = restiveWeightK / fmax2(20.0, nation->Slaves);
        real foreignPopShare = restiveWeightK / fmax2(100.0, nation->TotalPopulation());
        foreignRestivePressure = fmin2(36.0, foreignSlaveShare * 110.0 + foreignPopShare * 240.0 + restiveWeightK * 1.25);
    }

    if (seq(p->SlaveryPolicy, "expand_slavery")) {
        nation->Slaves *= 1.028;
        nation->SlaveUnrest = Clamp(nation->SlaveUnrest + 2.4 + foreignRestivePressure * 0.22, 0.0, 100.0);
    } else if (seq(p->SlaveryPolicy, "restrict_manumit")) {
        // Free gradual share of domestic (non-foreign-captive) slaves, plus eligible foreign slaves held >= 3 yrs
        real domesticSlaves = fmax2(0.0, nation->Slaves - foreignSlavesK);
        if (domesticSlaves > 20.0) {
            real freedDom = fmin2(domesticSlaves - 20.0, domesticSlaves * 0.045);
            nation->Slaves = fmax2(0.0, nation->Slaves - freedDom);
            nation->UrbanFree += freedDom * 0.55;
            nation->Smallholders += freedDom * 0.45;
        }
        real freedForeignK, stabHit;
        world->ManumitEligibleForeignSlaves(nation->ID, 0.30, &freedForeignK, &stabHit);
        if (freedForeignK > 0.05) {
            notes.push(sfmt(
                "Manumission admitted %.1fk long-held foreign bondmen into the citizenry (assimilation friction -%.1f Stability).",
                freedForeignK, stabHit));
        }
        // Manumission eases domestic servile unrest, though newly enslaved war captives
        // (who cannot yet be freed) still keep unrest above a restiveness floor.
        if (foreignRestivePressure > 0) {
            real restiveFloor = fmin2(35.0, foreignRestivePressure * 0.75);
            if (nation->SlaveUnrest > restiveFloor) {
                nation->SlaveUnrest = fmax2(restiveFloor, nation->SlaveUnrest - 3.0 + foreignRestivePressure * 0.16);
            } else {
                nation->SlaveUnrest = fmin2(restiveFloor, nation->SlaveUnrest + foreignRestivePressure * 0.22);
            }
        } else {
            nation->SlaveUnrest = nation->SlaveUnrest - 3.0;
        }
        nation->SlaveUnrest = Clamp(nation->SlaveUnrest, 0.0, 100.0);
        if (nation->EstateShare > 0.45) {
            nation->Stability = Clamp(nation->Stability - 1.2, 0.0, 100.0);
        }
    } else {
        real garrisonBonus = 0.0;
        if ((real)deployedTroops > (real)nation->StandingTroops * 0.6) {
            garrisonBonus = 8.0;
        }
        real targetUnrest = nation->SlaveRatio() * 58.0 + garrisonBonus + foreignRestivePressure;
        nation->SlaveUnrest = Clamp(nation->SlaveUnrest + (targetUnrest - nation->SlaveUnrest) * 0.16 + foreignRestivePressure * 0.10, 0.0, 100.0);
    }

    if (restiveHeadcountK >= 1.5 && nation->SlaveUnrest >= 1.0) {
        notes.push(sfmt(
            "Foreign slave restiveness: %.1fk newly enslaved captives of war are stirring servile unrest (Slave Unrest now %.0f/100).",
            restiveHeadcountK, nation->SlaveUnrest));
    }

    // Age captive cohorts (years held & remaining foreign restiveness)
    for (int i = 0; i < nation->Captives.len(); i++) {
        nation->Captives[i].YearsHeld++;
        if (seq(nation->Captives[i].Status, "slave") && nation->Captives[i].ForeignRestiveYears > 0) {
            nation->Captives[i].ForeignRestiveYears--;
        }
    }
    world->SyncCaptiveMaps();

    // Gradual monetization drift
    real craftMonet = 0.0;
    if (seq(p->LandPolicy, "urban_crafts")) {
        craftMonet = 0.04;
    }
    real targetMonet = Clamp(
        0.15 + (nation->UrbanFree / fmax2(1.0, nation->TotalPopulation())) * 0.65 + (real)t->Civic * 0.05 + (real)world->TradePartnersOf(nation->ID).len() * 0.04 + fmin2(0.09, g->Roads * 0.003) + craftMonet,
        0.12,
        0.82);
    if (g->CollapseStage >= 3) {
        targetMonet *= 0.75;
    }
    nation->Monetization = Clamp(nation->Monetization + (targetMonet - nation->Monetization) * 0.08, 0.10, 0.85);

    // 6. SLOW TECHNOLOGY & INVENTION (With Slave-Economy Friction)
    if (!seq(t->Focus, "none") && !sempty(t->Focus)) {
        SMap<real, 3> basePtsMap;
        basePtsMap.set("none", 1.2);
        basePtsMap.set("modest", 6.5);
        basePtsMap.set("generous", 12.5);
        real basePts = basePtsMap.get(p->TechPatronage);
        bool ok = basePtsMap.has(p->TechPatronage);
        if (!ok) {
            basePts = 6.5;
        }
        real urbanBonus = (nation->UrbanFree / fmax2(1.0, nation->TotalPopulation())) * 5.0 + (real)t->Philosophy * 1.5;
        real slaveDrag = 1.0 - Clamp((nation->SlaveRatio() - 0.15) * 0.95, 0.0, 0.52);
        real collapseDrag = 1.0;
        if (g->CollapseStage >= 3) {
            collapseDrag = 0.60;
        }
        real noise = rng->Uniform(0.82, 1.18);
        real relTechMult;
        Str relFrictionNote;
        ReligiousTechModifier(nation, t->Focus, &relTechMult, &relFrictionNote);
        real gainPts = (basePts + urbanBonus) * slaveDrag * collapseDrag * relTechMult * noise;
        if (!sempty(relFrictionNote) && seq(nation->ID, world->PlayerID) && rng->Float64() < 0.45) {
            notes.push(relFrictionNote);
        }

        Int *lvlPtr;
        real *progPtr;
        techFieldPointers(t, t->Focus, &lvlPtr, &progPtr);
        if (lvlPtr != 0 && *lvlPtr < 5) {
            Int curLvl = *lvlPtr;
            real newProg = *progPtr + gainPts;
            if (seq(p->TechPatronage, "generous") && nation->SlaveRatio() > 0.30 && nation->EstateShare > 0.40) {
                if (rng->Float64() < 0.38) {
                    nation->Stability = Clamp(nation->Stability - 2.8, 0.0, 100.0);
                    nation->SlaveUnrest = Clamp(nation->SlaveUnrest + 3.2, 0.0, 100.0);
                    notes.push("Slave-economy friction: Great landowners and displaced laborers protested your patronage of labor-saving workshops.");
                }
            }
            if (newProg >= 100.0) {
                *lvlPtr = curLvl + 1;
                *progPtr = newProg - 100.0;
                nation->Prestige = Clamp(nation->Prestige + 4.0, 0.0, 100.0);
                // PORT-NOTE: Go's local map techNames (focus -> five names) is four arrays here,
                // chosen by focus; a focus that is not a key gives "", as the Go map would.
                static const Str techNames_agronomy[5] = {"Heavy Iron Plows", "Three-Field Fallow", "Terraced Irrigation", "Selective Seed-Breeding", "Water-Lift Canals"};
                static const Str techNames_mechanics[5] = {"Torsion Siege-Arms", "Water-Driven Mills", "Harbor Cranes & Winches", "Bellows Steel-Forging", "Precision Gearing"};
                static const Str techNames_civic[5] = {"Standardized Weights", "Provincial Land Surveys", "Public Grain Banking", "Imperial Post Roads", "Chartered Guild Audits"};
                static const Str techNames_philosophy[5] = {"Hippocratic Clinics", "Celestial Navigation", "Aqueduct Sanitation", "Botanical Treatises", "Natural Academies"};
                const Str *techNames = 0;
                if (seq(t->Focus, "agronomy")) {
                    techNames = techNames_agronomy;
                } else if (seq(t->Focus, "mechanics")) {
                    techNames = techNames_mechanics;
                } else if (seq(t->Focus, "civic")) {
                    techNames = techNames_civic;
                } else if (seq(t->Focus, "philosophy")) {
                    techNames = techNames_philosophy;
                }
                Str discovery = "";
                if (techNames != 0) {
                    discovery = techNames[(int)imin(curLvl, 4)];
                }
                Str focusTitle = scat(supper(ssub(t->Focus, 0, 1)), sfrom(t->Focus, 1));
                notes.push(sfmt("BREAKTHROUGH! Scholars and master craftsmen perfected %s (%s Lv.%ld).", discovery, focusTitle, curLvl + 1));
                if ((seq(t->Focus, "agronomy") || seq(t->Focus, "mechanics")) && nation->SlaveRatio() > 0.32) {
                    nation->SlaveUnrest = Clamp(nation->SlaveUnrest + 5.0, 0.0, 100.0);
                    nation->Stability = Clamp(nation->Stability - 2.5, 0.0, 100.0);
                    notes.push("  -> Where slave labor is cheap and abundant, however, the new methods spread slowly and stirred disquiet on the great estates.");
                }
            } else {
                *progPtr = RoundTo(newProg, 1);
            }
        }
    }

    // 7. MILITARY REFORM PROGRESS
    if (!sempty(nation->ReformTargetID) && nation->ReformYearsLeft > 0) {
        nation->ReformYearsLeft--;
        nation->ArmyTraining = Clamp(nation->ArmyTraining - 1.5, 25.0, 100.0);
        if (nation->ReformYearsLeft <= 0) {
            MilitaryDoctrine newDoc = Doctrines(nation->ReformTargetID);
            nation->DoctrineID = newDoc.ID;
            nation->ReformTargetID = "";
            nation->ArmyTraining = Clamp((nation->ArmyTraining + newDoc.TrainingBase) / 2.0 + 4.0, 35.0, 100.0);
            nation->Prestige = Clamp(nation->Prestige + 5.0, 0.0, 100.0);
            Str forcesOwner = "Your forces";
            if (!seq(nation->ID, world->PlayerID)) {
                forcesOwner = scat(nation->ShortName, "'s forces");
            }
            notes.push(sfmt("MILITARY REFORM COMPLETE! %s now take the field under the %s tradition.", forcesOwner, newDoc.Name));
        }
    }

    // 7b. TEMPLES, PRIESTHOOD & RELIGIOUS DYNAMICS
    StrList relNotes = RunAnnualReligion(nation, world, rng, weatherName, weatherMult);
    notes.append(relNotes);

    // 8. SOLDIER TIME OF SERVICE, NATURAL MILITARY ATTRITION & MUSTERING OUT
    nation->ShortTermRaisedThisYear = 0;
    nation->LastShortTermMustered = 0;
    nation->LastCareerRetired = 0;
    nation->ReconcileTroopCohorts();

    Int shortTermOut = 0;
    Int careerOut = 0;
    Int milDeaths = 0;
    if (nation->TroopCohorts.len() > 0) {
        // PORT-NOTE: Go filters the cohorts in place (surviving := nation.TroopCohorts[:0]); here
        // the survivors are gathered in a temporary list and assigned back, which gives the same list.
        List<TroopCohort> surviving;
        Int remainingTroops = 0;
        for (int i = 0; i < nation->TroopCohorts.len(); i++) {
            TroopCohort c = nation->TroopCohorts[i];
            if (c.Count <= 0) {
                continue;
            }
            c.YearsServed++;
            real mortRate = 0.015;
            if (c.YearsServed >= 18) {
                mortRate = 0.04;
            } else if (c.YearsServed >= 10) {
                mortRate = 0.025;
            }
            Int died = imin(c.Count, realToInt(goRound((real)c.Count * mortRate)));
            c.Count -= died;
            milDeaths += died;
            if (c.Count <= 0) {
                continue;
            }
            if (seq(c.Term, "short_term") && c.YearsServed >= ShortTermServiceYears) {
                shortTermOut += c.Count;
                continue;
            }
            if (seq(c.Term, "career") && c.YearsServed >= CareerServiceYears) {
                careerOut += c.Count;
                continue;
            }
            remainingTroops += c.Count;
            surviving.push(c);
        }
        nation->TroopCohorts.assign(surviving);
        nation->StandingTroops = remainingTroops;
        {
            Int totalOut = shortTermOut + careerOut;
            if (totalOut > 0) {
                nation->ReturnSoldiersToCivilians(totalOut);
            }
        }
        nation->LastShortTermMustered = shortTermOut;
        nation->LastCareerRetired = careerOut;
        totalDeathsK += (real)milDeaths / 1000.0;

        StrList musterParts;
        if (shortTermOut > 0) {
            musterParts.push(sfmt("%s short-term soldiers (4-yr service)", FormatComma(shortTermOut)));
        }
        if (careerOut > 0) {
            musterParts.push(sfmt("%s career veterans (25-yr retirement)", FormatComma(careerOut)));
        }
        if (musterParts.len() > 0) {
            notes.push(sfmt(
                "End-of-year mustering: %s mustered out to civilian life.",
                sjoin(musterParts, " and ")));
        }
        if (careerOut >= 120) {
            notes.append(handleCareerVeteranRetirement(nation, careerOut));
        }
    }

    // Stand down any emergency home-defense militia at year's end (1-year duration; must be re-raised next year if needed)
    {
        Int returnedUnused;
        Str milMsg;
        StandDownMilitia(nation, &returnedUnused, &milMsg);
        if (!sempty(milMsg)) {
            notes.push(milMsg);
        }
    }

    nation->LastBirthsK = RoundTo(totalBirthsK, 2);
    nation->LastDeathsK = RoundTo(totalDeathsK + nation->BattleDeathsThisYearK, 2);
    nation->BattleDeathsThisYearK = 0.0;

    // Gentle stability drift toward baseline (including decaying assimilation unrest from freed captives)
    real lowTaxBonus = 0.0;
    if (seq(p->TaxLevel, "low")) {
        lowTaxBonus = 6.0;
    }
    real aqStab = 2.5 * fmin2(1.0, cov);
    if (nation->UrbanFree > 400.0 && cov < 0.45) {
        aqStab -= 2.5;
    }
    real baseStab = 68.0 - nation->SlaveUnrest * 0.25 - nation->AssimilationUnrest * 0.75 - (real)g->CollapseStage * 4.5 + lowTaxBonus + aqStab;
    nation->Stability = Clamp(nation->Stability + (baseStab - nation->Stability) * 0.10, 5.0, 100.0);
    if (nation->AssimilationUnrest > 0.2) {
        nation->AssimilationUnrest = RoundTo(nation->AssimilationUnrest * 0.65, 2);
    } else {
        nation->AssimilationUnrest = 0.0;
    }

    notes.append(RunAnnualPolitics(nation, world, rng));
}

void techFieldPointers(TechState *t, Str focus, Int **out1, real **out2) {
    if (seq(focus, "agronomy")) {
        *out1 = &t->Agronomy;
        *out2 = &t->AgronomyProgress;
    } else if (seq(focus, "mechanics")) {
        *out1 = &t->Mechanics;
        *out2 = &t->MechanicsProgress;
    } else if (seq(focus, "civic")) {
        *out1 = &t->Civic;
        *out2 = &t->CivicProgress;
    } else if (seq(focus, "philosophy")) {
        *out1 = &t->Philosophy;
        *out2 = &t->PhilosophyProgress;
    } else {
        *out1 = 0;
        *out2 = 0;
    }
}
