// events.cpp - translation of internal/game/events.go.
#include "api.h"

// PORT-NOTE: climatePhases is a file-local table filled on first use (climatePhaseSpec has a
// constructor, so it takes no brace initialiser). The struct itself is in types.h.
enum { climatePhases_COUNT = 5 };

LOCAL const climatePhaseSpec *climatePhases() {
    // PORT-NOTE: a RawArr, not an array (see RawArr in core.h).
    static RawArr<climatePhaseSpec, climatePhases_COUNT> table;
    static bool filled = false;
    if (filled) {
        return table.ptr();
    }
    filled = true;
    for (int z = 0; z < climatePhases_COUNT; z++) table[z] = climatePhaseSpec();
    table[0].Name = "Temperate";
    table[0].Mult = 1.00;
    table[0].Weight = 0.42;
    table[1].Name = "Bountiful Wet";
    table[1].Mult = 1.12;
    table[1].Weight = 0.20;
    table[2].Name = "Arid Drift";
    table[2].Mult = 0.86;
    table[2].Weight = 0.20;
    table[3].Name = "Cool & Stormy";
    table[3].Mult = 0.91;
    table[3].Weight = 0.13;
    table[4].Name = "Volcanic Chill";
    table[4].Mult = 0.78;
    table[4].Weight = 0.05;
    return table.ptr();
}

// Pluralize returns singular when n == 1, otherwise plural.
Str Pluralize(Int n, Str singular, Str plural) {
    if (n == 1) {
        return singular;
    }
    return plural;
}

// AdvanceClimate ticks multi-year climate cycles; returns a chronicle announcement on phase change or renewal.
Str AdvanceClimate(WorldState *world, RNG *rng) {
    world->ClimateYearsLeft--;
    if (world->ClimateYearsLeft > 0) {
        return "";
    }

    Str oldPhase = world->ClimatePhase;
    const climatePhaseSpec *phases = climatePhases();
    StrList names;
    names.resize(climatePhases_COUNT);
    List<real> weights;
    weights.resize(climatePhases_COUNT);
    for (int i = 0; i < climatePhases_COUNT; i++) {
        const climatePhaseSpec &c = phases[i];
        names[i] = c.Name;
        weights[i] = c.Weight;
    }
    Str newPhase = rngWeightedPick(rng, names, weights);
    world->ClimatePhase = newPhase; // a name from the table, so it lasts
    if (!seq(newPhase, "Volcanic Chill")) {
        world->ClimateYearsLeft = rng->Range(3, 6);
    } else {
        world->ClimateYearsLeft = rng->Range(2, 3);
    }

    if (seq(newPhase, oldPhase)) {
        SMap<Str, 5> contBlurbs;
        contBlurbs.set("Temperate", "Mild, temperate seasons continue unbroken across Kalyria.");
        contBlurbs.set("Bountiful Wet", "The Bountiful Wet spell holds, bringing another stretch of generous rains to Kalyria.");
        contBlurbs.set("Arid Drift", "The Arid Drift shows no sign of breaking, parching Kalyria for another stretch of years.");
        contBlurbs.set("Cool & Stormy", "Bleak Cool & Stormy seasons linger over the Gulf of Saron.");
        contBlurbs.set("Volcanic Chill", "Ash-veiled skies still dim the sun; the harsh Volcanic Chill endures across Kalyria!");
        // PORT-NOTE: SMap::get would give a null Str for a missing key where Go gives "".
        if (!contBlurbs.has(newPhase)) {
            return "";
        }
        return contBlurbs.get(newPhase);
    }

    SMap<Str, 5> blurbs;
    blurbs.set("Temperate", "The skies clear into mild, temperate seasons across Kalyria.");
    blurbs.set("Bountiful Wet", "Soft rains and early springs usher in a Bountiful Wet cycle across the continent.");
    blurbs.set("Arid Drift", "Scorching southern winds shrink the rivers as an Arid Drift settles over Kalyria!");
    blurbs.set("Cool & Stormy", "Fierce gales and brief summers herald a Cool & Stormy age upon the Gulf of Saron.");
    blurbs.set("Volcanic Chill", "Ash from a distant eruption dims the sun, plunging Kalyria into a bitter Volcanic Chill!");
    // PORT-NOTE: as above, "" for a missing key.
    if (!blurbs.has(newPhase)) {
        return "";
    }
    return blurbs.get(newPhase);
}

// RollRegionalWeather rolls yearly weather for a nation.
// Returns (weatherName, harvestMultiplier, optionalEventNote).
void RollRegionalWeather(Nation *nation, WorldState *world, RNG *rng, Str *out1, real *out2, Str *out3) {
    real climateBase = 1.0;
    const climatePhaseSpec *phases = climatePhases();
    for (int i = 0; i < climatePhases_COUNT; i++) {
        const climatePhaseSpec &c = phases[i];
        if (seq(c.Name, world->ClimatePhase)) {
            climateBase = c.Mult;
            break;
        }
    }
    real r = rng->Float64();

    if (seq(world->ClimatePhase, "Arid Drift")) {
        if (r < 0.30) {
            *out1 = "Severe Drought";
            *out2 = 0.68 * climateBase;
            *out3 = sfmt("Severe drought parched the fields of %s.", nation->ShortName);
            return;
        }
        if (r < 0.62) {
            *out1 = "Dry Spell";
            *out2 = 0.85 * climateBase;
            *out3 = "";
            return;
        }
        *out1 = "Normal";
        *out2 = 0.98 * climateBase;
        *out3 = "";
        return;

    } else if (seq(world->ClimatePhase, "Cool & Stormy")) {
        if (r < 0.22 && nation->IsCoastal && nation->Fleet > 4) {
            Int lost = imax(1, realToInt((real)nation->Fleet * rng->Uniform(0.08, 0.18)));
            nation->Fleet = imax(0, nation->Fleet - lost);
            Str note = sfmt("Autumn gales wrecked %ld %s off the coast of %s.", lost, Pluralize(lost, "warship", "warships"), nation->ShortName);
            *out1 = "Tempestuous Seas";
            *out2 = 0.88 * climateBase;
            *out3 = note;
            return;
        }
        if (r < 0.45) {
            *out1 = "Early Frost";
            *out2 = 0.78 * climateBase;
            *out3 = sfmt("Early frost cut short the autumn harvest in %s.", nation->ShortName);
            return;
        }
        *out1 = "Cool & Damp";
        *out2 = 0.94 * climateBase;
        *out3 = "";
        return;

    } else if (seq(world->ClimatePhase, "Volcanic Chill")) {
        if (r < 0.45) {
            *out1 = "Ash Summer";
            *out2 = 0.70;
            *out3 = sfmt("Pale ash-veiled skies caused widespread crop failure in %s.", nation->ShortName);
            return;
        }
        *out1 = "Bitter Chill";
        *out2 = 0.82;
        *out3 = "";
        return;

    } else if (seq(world->ClimatePhase, "Bountiful Wet")) {
        if (r < 0.48) {
            *out1 = "Bountiful Rains";
            *out2 = 1.18;
            *out3 = "";
            return;
        }
        if (r < 0.60) {
            *out1 = "Heavy Floods";
            *out2 = 0.92;
            *out3 = "";
            return;
        }
        *out1 = "Mild & Fair";
        *out2 = 1.08;
        *out3 = "";
        return;

    } else { // Temperate
        if (r < 0.12) {
            *out1 = "Drought";
            *out2 = 0.78;
            *out3 = sfmt("A dry summer shrank grain yields in %s.", nation->ShortName);
            return;
        }
        if (r < 0.24) {
            *out1 = "Bountiful Rains";
            *out2 = 1.15;
            *out3 = "";
            return;
        }
        if (r < 0.32 && nation->IsCoastal && nation->Fleet > 6) {
            Int lost = imax(1, realToInt((real)nation->Fleet * 0.10));
            nation->Fleet = imax(0, nation->Fleet - lost);
            Str note = sfmt("Sudden squalls sank %ld %s of %s.", lost, Pluralize(lost, "ship", "ships"), nation->ShortName);
            *out1 = "Stormy";
            *out2 = 0.93;
            *out3 = note;
            return;
        }
        *out1 = "Normal";
        *out2 = 1.00;
        *out3 = "";
        return;
    }
}

// RollRandomEvents triggers stochastic historical shocks: plagues, revolts, disasters, and windfalls.
StrList RollRandomEvents(Nation *nation, WorldState *world, RNG *rng) {
    StrList notes;
    if (!nation->Alive) {
        return notes;
    }

    if (nation->PlagueCooldown > 0) {
        nation->PlagueCooldown--;
    }

    // 1. Plague risk
    real urbanShare = nation->UrbanFree / fmax2(1.0, nation->TotalPopulation());
    real tradeCnt = (real)world->TradePartnersOf(nation->ID).len();
    real atWarBonus = 0.0;
    if (world->EnemiesOf(nation->ID).len() > 0) {
        atWarBonus = 0.018;
    }
    real cov = AqueductCoverage(nation);
    real plagueChance = 0.012 + urbanShare * 0.028 + tradeCnt * 0.006 + atWarBonus - (real)nation->Tech.Philosophy * 0.009 - 0.016 * fmin2(1.25, cov);
    if (nation->UrbanFree > 350.0 && cov < 0.55) {
        plagueChance += (0.55 - cov) * 0.024;
    }
    if (nation->PlagueCooldown == 0 && rng->Float64() < fmax2(0.005, plagueChance)) {
        real medMitigation = (1.0 - (real)nation->Tech.Philosophy * 0.12) * (1.05 - 0.28 * fmin2(1.2, cov));
        const ReligionSpec &relSpec = Religions(nation->Religion.StateReligionID);
        if (seq(relSpec.ScholarRelation, "unified") && nation->Religion.PriesthoodSatisfaction >= 60.0) {
            // Unified temple-physicians (e.g. Sun-Scribes) aid plague care
            medMitigation *= 0.88;
        }
        real loss = rng->Uniform(0.05, 0.12) * medMitigation;
        real civiliansBefore = nation->UrbanFree + nation->Smallholders + nation->Slaves;
        real lostUrban = nation->UrbanFree * (loss * 1.25);
        real lostSmall = nation->Smallholders * (loss * 0.75);
        real lostSlaves = nation->Slaves * (loss * 1.15);
        nation->UrbanFree -= lostUrban;
        nation->Smallholders -= lostSmall;
        nation->Slaves -= lostSlaves;
        // The army is struck as hard as the people it is drawn from.
        real share = (lostUrban + lostSmall + lostSlaves) / fmax2(1.0, civiliansBefore);
        Int troopsLost = world->plagueInTheRanks(nation, share);
        nation->ScaleCaptives("", 1.0 - loss);
        world->SyncCaptiveMaps();
        nation->LastDeathsK = RoundTo(nation->LastDeathsK + lostUrban + lostSmall + lostSlaves + (real)troopsLost / 1000.0, 2);
        real stabLoss = 8.0 * medMitigation;
        Str aqPlagueNote = "";
        if (cov >= 0.90) {
            aqPlagueNote = " Clean aqueduct water and covered sewers spared many wards from the worst of the contagion.";
        } else if (nation->UrbanFree > 35.0 && cov < 0.55) {
            aqPlagueNote = " Foul alleys and dry cisterns worsened the pestilence across the overcrowded quarters.";
        }
        Str relPlagueNote = "";
        if (relSpec.SeasonalBelief >= 0.50 && nation->Religion.PriesthoodInfluence >= 40.0) {
            nation->Religion.TempleWealth += 18.0;
            nation->Religion.PriesthoodInfluence = Clamp(nation->Religion.PriesthoodInfluence + 1.5, 5.0, 100.0);
            if (nation->Religion.RitesHeldThisYear) {
                stabLoss = fmax2(2.0, stabLoss - 2.0);
                relPlagueNote = sfmt(" Purification rites of %s steadied the stricken citizens.", relSpec.ShortName);
            } else if (nation->Religion.PriesthoodSatisfaction < 45.0) {
                stabLoss += 2.0;
                relPlagueNote = sfmt(" Priests of %s laid the pestilence to royal impiety, deepening the panic!", nation->Religion.PriesthoodName);
            } else {
                relPlagueNote = sfmt(" Terrified townsfolk crowded the precincts of %s with votive offerings.", nation->Religion.PriesthoodName);
            }
        }
        nation->Stability = Clamp(nation->Stability - stabLoss, 0.0, 100.0);
        nation->PlagueCooldown = 3;
        notes.push(sfmt(
            "PLAGUE in %s! Pestilence swept the crowded wards, carrying off ~%.1f%% of the people along with %s soldiers and shaking public order.%s%s",
            nation->Capital, share * 100, FormatComma(troopsLost), aqPlagueNote, relPlagueNote));
        return notes;
    }

    // 2. Slave / Helot Uprising
    Int deployed = 0;
    for (int i = 0; i < world->Campaigns.len(); i++) {
        Campaign *c = world->Campaigns[i];
        if (seq(c->AttackerID, nation->ID)) {
            deployed += c->TroopsCommitted;
        }
    }
    deployed += world->TroopsOnRoadHome(nation->ID);
    bool garrisonThin = (real)deployed > (real)nation->StandingTroops * 0.55;
    real revoltChance = 0.0;
    if (nation->SlaveUnrest > 40.0 && nation->SlaveRatio() > 0.22) {
        revoltChance = (nation->SlaveUnrest - 36.0) / 170.0;
        if (garrisonThin) {
            revoltChance += 0.12;
        }
    }
    if (rng->Float64() < revoltChance) {
        Int troopLoss = imin(nation->StandingTroops, imax(0, realToInt(nation->Slaves * 2.8)));
        nation->StandingTroops = imax(0, nation->StandingTroops - troopLoss);
        nation->RemoveTroopsProportionally(troopLoss);
        real lostSlaves = nation->Slaves * 0.10;
        nation->Slaves -= lostSlaves;
        nation->ScaleCaptives("slave", 0.90);
        world->SyncCaptiveMaps();
        nation->LastDeathsK = RoundTo(nation->LastDeathsK + lostSlaves + (real)troopLoss / 1000.0, 2);
        nation->GrainStores = fmax2(0.0, nation->GrainStores - 28.0);
        real capLoss = fmin2(3.5, fmax2(0.0, nation->Greer.Capital - 12.0));
        nation->Greer.Capital -= capLoss;
        nation->Greer.SyncWorks(nation->ID);
        nation->Greer.Waste += capLoss;
        nation->Stability = Clamp(nation->Stability - 10.0, 0.0, 100.0);
        nation->SlaveUnrest = Clamp(nation->SlaveUnrest - 16.0, 5.0, 100.0);
        notes.push(sfmt(
            "SLAVE UPRISING! Rising bondmen put the great estates of %s to the torch; crushing the revolt cost %s soldiers and gutted provincial granaries.",
            nation->ShortName, FormatComma(troopLoss)));
        return notes;
    }

    // 3. Natural Disasters
    real disasterRoll = rng->Float64();
    if (disasterRoll < 0.045) {
        real dmgCap = fmin2(fmax2(0.0, nation->Greer.Capital - 12.0), rng->Uniform(3.0, 7.5));
        nation->Greer.Capital -= dmgCap;
        nation->Greer.SyncWorks(nation->ID);
        nation->Greer.Waste += dmgCap;
        nation->Fortifications = fmax2(10.0, nation->Fortifications - rng->Uniform(6.0, 14.0));
        nation->Stability = Clamp(nation->Stability - 5.0, 0.0, 100.0);
        Str spilledNote = "";
        {
            real capNow = nation->GranaryCapacity();
            if (nation->GrainStores > capNow) {
                real spilled = nation->GrainStores - capNow;
                nation->GrainStores = capNow;
                spilledNote = sfmt(" Cracked granaries spilled %.0fk grain.", spilled);
            }
        }
        Str relQuakeNote = "";
        {
            const ReligionSpec &relSpec = Religions(nation->Religion.StateReligionID);
            if (relSpec.SeasonalBelief >= 0.50 && nation->Religion.PriesthoodInfluence >= 40.0) {
                nation->Religion.TempleWealth += 14.0;
                if (nation->Religion.RitesHeldThisYear) {
                    relQuakeNote = sfmt(" The faithful took heart from your Sacred Rites of %s.", relSpec.ShortName);
                } else if (nation->Religion.PriesthoodSatisfaction < 45.0) {
                    nation->Stability = Clamp(nation->Stability - 2.0, 0.0, 100.0);
                    relQuakeNote = sfmt(" Priests of %s pronounced the tremor an omen of royal impiety (-2 Stability).", nation->Religion.PriesthoodName);
                } else {
                    relQuakeNote = sfmt(" Shaken townsfolk bore propitiatory offerings to %s.", thePriesthood(nation->Religion.PriesthoodName));
                }
            }
        }
        notes.push(sfmt(
            "EARTHQUAKE shook %s! City walls cracked and %.1f of public works collapsed into rubble.%s%s",
            nation->ShortName, dmgCap, spilledNote, relQuakeNote));
        return notes;
    } else if (disasterRoll < 0.090) {
        real lostGrain = fmin2(nation->GrainStores * 0.35, rng->Uniform(18.0, 42.0));
        nation->GrainStores = fmax2(0.0, nation->GrainStores - lostGrain);
        nation->Greer.SoilFertility = fmax2(15.0, nation->Greer.SoilFertility - 3.0);
        notes.push(sfmt(
            "CROP BLIGHT & LOCUSTS descended upon %s, devouring %.0fk of stored grain!",
            nation->ShortName, lostGrain));
        return notes;
    } else if (disasterRoll < 0.130 && !nation->IsIsland) {
        nation->Greer.SyncWorks(nation->ID);
        bool dikesHeld = nation->Greer.Canals >= 14.0;
        real grainLoss = 15.0;
        real maxFloodCapLoss = 2.0;
        if (dikesHeld) {
            grainLoss = 3.0;
            maxFloodCapLoss = 0.4;
        }
        nation->GrainStores = fmax2(0.0, nation->GrainStores - grainLoss);
        real floodLoss = fmin2(maxFloodCapLoss, fmax2(0.0, nation->Greer.Capital - 12.0));
        nation->Greer.Capital -= floodLoss;
        nation->Greer.SyncWorks(nation->ID);
        nation->Greer.Waste += floodLoss;
        nation->Greer.SoilFertility = Clamp(nation->Greer.SoilFertility + 8.5, 15.0, 120.0);
        Str relFloodNote = "";
        {
            const ReligionSpec &relSpec = Religions(nation->Religion.StateReligionID);
            if (relSpec.SeasonalBelief >= 0.55 && nation->Religion.PriesthoodInfluence >= 40.0) {
                nation->Religion.PriesthoodSatisfaction = Clamp(nation->Religion.PriesthoodSatisfaction + 2.5, 0.0, 100.0);
                relFloodNote = sfmt(" Priests hailed the dark river-silt as a blessing of %s.", relSpec.ShortName);
            }
        }
        if (dikesHeld) {
            notes.push(sfmt(
                "GREAT FLOOD swelled %s's valleys, yet stout flood-dikes and irrigation sluices held the waters in check, sparing the granaries while leaving a rich coat of river silt behind (+8.5 soil fertility)!%s",
                nation->ShortName, relFloodNote));
        } else {
            notes.push(sfmt(
                "GREAT FLOOD inundated %s's valleys, breaching dikes and wetting grain stores while leaving a rich coat of river silt behind (+8.5 soil fertility)!%s",
                nation->ShortName, relFloodNote));
        }
        return notes;
    }

    // 4. Positive Windfalls
    real windfallRoll = rng->Float64();
    if (windfallRoll < 0.045) {
        real seam = rng->Uniform(12.0, 22.0);
        nation->Greer.MineReserves = Clamp(nation->Greer.MineReserves + seam, 0.0, 120.0);
        real bonusCoin = rng->Uniform(35.0, 70.0);
        nation->Treasury += bonusCoin;
        notes.push(sfmt(
            "NEW ORE VEIN discovered in the hills of %s! (+%.0f mine reserves, +%.0f %s).",
            nation->ShortName, seam, bonusCoin, nation->CurrencyName));
    } else if (windfallRoll < 0.085 && nation->Attractiveness >= 7 && nation->Prestige >= 45.0) {
        real migrants = rng->Uniform(12.0, 30.0);
        if (nation->Prestige >= 75.0) {
            migrants *= 1.25;
        }
        nation->UrbanFree += migrants;
        nation->Prestige = Clamp(nation->Prestige + 2.0, 0.0, 100.0);
        notes.push(sfmt(
            "Skilled artisans and scholars settled in renowned %s (+%.1fk urban craftsmen).",
            nation->Capital, migrants));
    } else if (windfallRoll < 0.110) {
        // Rare organic religious revival or foreign missionary conversion (2-5% of populace)
        if (rng->Float64() < 0.55) {
            // Domestic religious revival
            real shifted = nation->Religion.ConvertToward(nation->Religion.StateReligionID, rng->Uniform(0.02, 0.045));
            nation->Religion.TempleWealth += 20.0;
            nation->Religion.PriesthoodInfluence = Clamp(nation->Religion.PriesthoodInfluence + 2.5, 5.0, 100.0);
            if (shifted >= 0.01) {
                notes.push(sfmt(
                    "RELIGIOUS REVIVAL! Inspired preachers of %s won over %.1f%% of %s's people and swelled the temple treasuries.",
                    Religions(nation->Religion.StateReligionID).ShortName, shifted * 100, nation->ShortName));
            }
        } else {
            // Rare spread of a prestigious neighbor's faith into border towns / ports
            StrList cands;
            StrList neighbors = OrderedNeighbors(nation->ID);
            for (int i = 0; i < neighbors.len(); i++) {
                Str nb = neighbors[i];
                Nation *other = world->Nations.get(nb);
                if (other != 0 && other->Alive &&
                    !seq(other->Religion.StateReligionID, nation->Religion.StateReligionID) &&
                    other->Prestige >= 55.0) {
                    cands.push(nb);
                }
            }
            if (cands.len() > 0) {
                Nation *src = world->Nations.get(rngPick(rng, cands));
                Str srcFaith = src->Religion.StateReligionID;
                real shift = rng->Uniform(0.02, 0.045);
                if (Religions(nation->Religion.StateReligionID).Intolerant) {
                    shift *= 0.65;
                }
                nation->Religion.BlendForeignPopulation(srcFaith, nation->TotalPopulation() * shift, nation->TotalPopulation() * (1.0 + shift));
                notes.push(sfmt(
                    "FOREIGN FAITH SPREADS: Wandering mystics from %s drew ~%.1f%% of %s's townsfolk toward %s.",
                    src->ShortName, shift * 100, nation->ShortName, Religions(srcFaith).ShortName));
            }
        }
    }

    return notes;
}
