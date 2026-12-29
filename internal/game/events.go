package game

import (
	"fmt"
	"math"
)

type climatePhaseSpec struct {
	Name   string
	Mult   float64
	Weight float64
}

var climatePhases = []climatePhaseSpec{
	{Name: "Temperate", Mult: 1.00, Weight: 0.42},
	{Name: "Bountiful Wet", Mult: 1.12, Weight: 0.20},
	{Name: "Arid Drift", Mult: 0.86, Weight: 0.20},
	{Name: "Cool & Stormy", Mult: 0.91, Weight: 0.13},
	{Name: "Volcanic Chill", Mult: 0.78, Weight: 0.05},
}

// Pluralize returns singular when n == 1, otherwise plural.
func Pluralize(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

// AdvanceClimate ticks multi-year climate cycles; returns a chronicle announcement on phase change or renewal.
func AdvanceClimate(world *WorldState, rng *RNG) string {
	world.ClimateYearsLeft--
	if world.ClimateYearsLeft > 0 {
		return ""
	}

	oldPhase := world.ClimatePhase
	names := make([]string, len(climatePhases))
	weights := make([]float64, len(climatePhases))
	for i, c := range climatePhases {
		names[i] = c.Name
		weights[i] = c.Weight
	}
	newPhase := rng.WeightedPick(names, weights)
	world.ClimatePhase = newPhase
	if newPhase != "Volcanic Chill" {
		world.ClimateYearsLeft = rng.Range(3, 6)
	} else {
		world.ClimateYearsLeft = rng.Range(2, 3)
	}

	if newPhase == oldPhase {
		contBlurbs := map[string]string{
			"Temperate":      "Mild, temperate seasons continue unbroken across Kalyria.",
			"Bountiful Wet":  "The Bountiful Wet spell holds, bringing another stretch of generous rains to Kalyria.",
			"Arid Drift":     "The Arid Drift shows no sign of breaking, parching Kalyria for another stretch of years.",
			"Cool & Stormy":  "Bleak Cool & Stormy seasons linger over the Gulf of Saron.",
			"Volcanic Chill": "Ash-veiled skies still dim the sun; the harsh Volcanic Chill endures across Kalyria!",
		}
		return contBlurbs[newPhase]
	}

	blurbs := map[string]string{
		"Temperate":      "The skies clear into mild, temperate seasons across Kalyria.",
		"Bountiful Wet":  "Soft rains and early springs usher in a Bountiful Wet cycle across the continent.",
		"Arid Drift":     "Scorching southern winds shrink the rivers as an Arid Drift settles over Kalyria!",
		"Cool & Stormy":  "Fierce gales and brief summers herald a Cool & Stormy age upon the Gulf of Saron.",
		"Volcanic Chill": "Ash from a distant eruption dims the sun, plunging Kalyria into a bitter Volcanic Chill!",
	}
	return blurbs[newPhase]
}

// RollRegionalWeather rolls yearly weather for a nation.
// Returns (weatherName, harvestMultiplier, optionalEventNote).
func RollRegionalWeather(nation *Nation, world *WorldState, rng *RNG) (string, float64, string) {
	climateBase := 1.0
	for _, c := range climatePhases {
		if c.Name == world.ClimatePhase {
			climateBase = c.Mult
			break
		}
	}
	r := rng.Float64()

	switch world.ClimatePhase {
	case "Arid Drift":
		if r < 0.30 {
			return "Severe Drought", 0.68 * climateBase, fmt.Sprintf("Severe drought parched the fields of %s.", nation.ShortName)
		}
		if r < 0.62 {
			return "Dry Spell", 0.85 * climateBase, ""
		}
		return "Normal", 0.98 * climateBase, ""

	case "Cool & Stormy":
		if r < 0.22 && nation.IsCoastal && nation.Fleet > 4 {
			lost := max(1, int(float64(nation.Fleet)*rng.Uniform(0.08, 0.18)))
			nation.Fleet = max(0, nation.Fleet-lost)
			note := fmt.Sprintf("Autumn gales wrecked %d %s off the coast of %s.", lost, Pluralize(lost, "warship", "warships"), nation.ShortName)
			return "Tempestuous Seas", 0.88 * climateBase, note
		}
		if r < 0.45 {
			return "Early Frost", 0.78 * climateBase, fmt.Sprintf("Early frost cut short the autumn harvest in %s.", nation.ShortName)
		}
		return "Cool & Damp", 0.94 * climateBase, ""

	case "Volcanic Chill":
		if r < 0.45 {
			return "Ash Summer", 0.70, fmt.Sprintf("Pale ash-veiled skies caused widespread crop failure in %s.", nation.ShortName)
		}
		return "Bitter Chill", 0.82, ""

	case "Bountiful Wet":
		if r < 0.48 {
			return "Bountiful Rains", 1.18, ""
		}
		if r < 0.60 {
			return "Heavy Floods", 0.92, ""
		}
		return "Mild & Fair", 1.08, ""

	default: // Temperate
		if r < 0.12 {
			return "Drought", 0.78, fmt.Sprintf("A dry summer shrank grain yields in %s.", nation.ShortName)
		}
		if r < 0.24 {
			return "Bountiful Rains", 1.15, ""
		}
		if r < 0.32 && nation.IsCoastal && nation.Fleet > 6 {
			lost := max(1, int(float64(nation.Fleet)*0.10))
			nation.Fleet = max(0, nation.Fleet-lost)
			note := fmt.Sprintf("Sudden squalls sank %d %s of %s.", lost, Pluralize(lost, "ship", "ships"), nation.ShortName)
			return "Stormy", 0.93, note
		}
		return "Normal", 1.00, ""
	}
}

// RollRandomEvents triggers stochastic historical shocks: plagues, revolts, disasters, and windfalls.
func RollRandomEvents(nation *Nation, world *WorldState, rng *RNG) []string {
	var notes []string
	if !nation.Alive {
		return notes
	}

	if nation.PlagueCooldown > 0 {
		nation.PlagueCooldown--
	}

	// 1. Plague risk
	urbanShare := nation.UrbanFree / math.Max(1.0, nation.TotalPopulation())
	tradeCnt := float64(len(world.TradePartnersOf(nation.ID)))
	atWarBonus := 0.0
	if len(world.EnemiesOf(nation.ID)) > 0 {
		atWarBonus = 0.018
	}
	cov := AqueductCoverage(nation)
	plagueChance := 0.012 + urbanShare*0.028 + tradeCnt*0.006 + atWarBonus - float64(nation.Tech.Philosophy)*0.009 - 0.016*math.Min(1.25, cov)
	if nation.UrbanFree > 350.0 && cov < 0.55 {
		plagueChance += (0.55 - cov) * 0.024
	}
	if nation.PlagueCooldown == 0 && rng.Float64() < math.Max(0.005, plagueChance) {
		medMitigation := (1.0 - float64(nation.Tech.Philosophy)*0.12) * (1.05 - 0.28*math.Min(1.2, cov))
		relSpec := Religions[nation.Religion.StateReligionID]
		if relSpec.ScholarRelation == "unified" && nation.Religion.PriesthoodSatisfaction >= 60.0 {
			// Unified temple-physicians (e.g. Sun-Scribes) aid plague care
			medMitigation *= 0.88
		}
		loss := rng.Uniform(0.05, 0.12) * medMitigation
		civiliansBefore := nation.UrbanFree + nation.Smallholders + nation.Slaves
		lostUrban := nation.UrbanFree * (loss * 1.25)
		lostSmall := nation.Smallholders * (loss * 0.75)
		lostSlaves := nation.Slaves * (loss * 1.15)
		nation.UrbanFree -= lostUrban
		nation.Smallholders -= lostSmall
		nation.Slaves -= lostSlaves
		// The army is struck as hard as the people it is drawn from.
		share := (lostUrban + lostSmall + lostSlaves) / math.Max(1.0, civiliansBefore)
		troopsLost := world.plagueInTheRanks(nation, share)
		nation.ScaleCaptives("", 1.0-loss)
		world.SyncCaptiveMaps()
		nation.LastDeathsK = RoundTo(nation.LastDeathsK+lostUrban+lostSmall+lostSlaves+float64(troopsLost)/1000.0, 2)
		stabLoss := 8.0 * medMitigation
		aqPlagueNote := ""
		if cov >= 0.90 {
			aqPlagueNote = " Clean aqueduct water and covered sewers spared many wards from the worst of the contagion."
		} else if nation.UrbanFree > 35.0 && cov < 0.55 {
			aqPlagueNote = " Foul alleys and dry cisterns worsened the pestilence across the overcrowded quarters."
		}
		relPlagueNote := ""
		if relSpec.SeasonalBelief >= 0.50 && nation.Religion.PriesthoodInfluence >= 40.0 {
			nation.Religion.TempleWealth += 18.0
			nation.Religion.PriesthoodInfluence = Clamp(nation.Religion.PriesthoodInfluence+1.5, 5.0, 100.0)
			if nation.Religion.RitesHeldThisYear {
				stabLoss = math.Max(2.0, stabLoss-2.0)
				relPlagueNote = fmt.Sprintf(" Purification rites of %s steadied the stricken citizens.", relSpec.ShortName)
			} else if nation.Religion.PriesthoodSatisfaction < 45.0 {
				stabLoss += 2.0
				relPlagueNote = fmt.Sprintf(" Priests of %s laid the pestilence to royal impiety, deepening the panic!", nation.Religion.PriesthoodName)
			} else {
				relPlagueNote = fmt.Sprintf(" Terrified townsfolk crowded the precincts of %s with votive offerings.", nation.Religion.PriesthoodName)
			}
		}
		nation.Stability = Clamp(nation.Stability-stabLoss, 0.0, 100.0)
		nation.PlagueCooldown = 3
		notes = append(notes, fmt.Sprintf(
			"PLAGUE in %s! Pestilence swept the crowded wards, carrying off ~%.1f%% of the people along with %s soldiers and shaking public order.%s%s",
			nation.Capital, share*100, FormatComma(troopsLost), aqPlagueNote, relPlagueNote,
		))
		return notes
	}

	// 2. Slave / Helot Uprising
	deployed := 0
	for _, c := range world.Campaigns {
		if c.AttackerID == nation.ID {
			deployed += c.TroopsCommitted
		}
	}
	deployed += world.TroopsOnRoadHome(nation.ID)
	garrisonThin := float64(deployed) > float64(nation.StandingTroops)*0.55
	revoltChance := 0.0
	if nation.SlaveUnrest > 40.0 && nation.SlaveRatio() > 0.22 {
		revoltChance = (nation.SlaveUnrest - 36.0) / 170.0
		if garrisonThin {
			revoltChance += 0.12
		}
	}
	if rng.Float64() < revoltChance {
		troopLoss := min(nation.StandingTroops, max(0, int(nation.Slaves*2.8)))
		nation.StandingTroops = max(0, nation.StandingTroops-troopLoss)
		nation.RemoveTroopsProportionally(troopLoss)
		lostSlaves := nation.Slaves * 0.10
		nation.Slaves -= lostSlaves
		nation.ScaleCaptives("slave", 0.90)
		world.SyncCaptiveMaps()
		nation.LastDeathsK = RoundTo(nation.LastDeathsK+lostSlaves+float64(troopLoss)/1000.0, 2)
		nation.GrainStores = math.Max(0.0, nation.GrainStores-28.0)
		capLoss := math.Min(3.5, math.Max(0.0, nation.Greer.Capital-12.0))
		nation.Greer.Capital -= capLoss
		nation.Greer.SyncWorks(nation.ID)
		nation.Greer.Waste += capLoss
		nation.Stability = Clamp(nation.Stability-10.0, 0.0, 100.0)
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest-16.0, 5.0, 100.0)
		notes = append(notes, fmt.Sprintf(
			"SLAVE UPRISING! Rising bondmen put the great estates of %s to the torch; crushing the revolt cost %s soldiers and gutted provincial granaries.",
			nation.ShortName, FormatComma(troopLoss),
		))
		return notes
	}

	// 3. Natural Disasters
	disasterRoll := rng.Float64()
	if disasterRoll < 0.045 {
		dmgCap := math.Min(math.Max(0.0, nation.Greer.Capital-12.0), rng.Uniform(3.0, 7.5))
		nation.Greer.Capital -= dmgCap
		nation.Greer.SyncWorks(nation.ID)
		nation.Greer.Waste += dmgCap
		nation.Fortifications = math.Max(10.0, nation.Fortifications-rng.Uniform(6.0, 14.0))
		nation.Stability = Clamp(nation.Stability-5.0, 0.0, 100.0)
		spilledNote := ""
		if capNow := nation.GranaryCapacity(); nation.GrainStores > capNow {
			spilled := nation.GrainStores - capNow
			nation.GrainStores = capNow
			spilledNote = fmt.Sprintf(" Cracked granaries spilled %.0fk grain.", spilled)
		}
		relQuakeNote := ""
		if relSpec := Religions[nation.Religion.StateReligionID]; relSpec.SeasonalBelief >= 0.50 && nation.Religion.PriesthoodInfluence >= 40.0 {
			nation.Religion.TempleWealth += 14.0
			if nation.Religion.RitesHeldThisYear {
				relQuakeNote = fmt.Sprintf(" The faithful took heart from your Sacred Rites of %s.", relSpec.ShortName)
			} else if nation.Religion.PriesthoodSatisfaction < 45.0 {
				nation.Stability = Clamp(nation.Stability-2.0, 0.0, 100.0)
				relQuakeNote = fmt.Sprintf(" Priests of %s pronounced the tremor an omen of royal impiety (-2 Stability).", nation.Religion.PriesthoodName)
			} else {
				relQuakeNote = fmt.Sprintf(" Shaken townsfolk bore propitiatory offerings to %s.", thePriesthood(nation.Religion.PriesthoodName))
			}
		}
		notes = append(notes, fmt.Sprintf(
			"EARTHQUAKE shook %s! City walls cracked and %.1f of public works collapsed into rubble.%s%s",
			nation.ShortName, dmgCap, spilledNote, relQuakeNote,
		))
		return notes
	} else if disasterRoll < 0.090 {
		lostGrain := math.Min(nation.GrainStores*0.35, rng.Uniform(18.0, 42.0))
		nation.GrainStores = math.Max(0.0, nation.GrainStores-lostGrain)
		nation.Greer.SoilFertility = math.Max(15.0, nation.Greer.SoilFertility-3.0)
		notes = append(notes, fmt.Sprintf(
			"CROP BLIGHT & LOCUSTS descended upon %s, devouring %.0fk of stored grain!",
			nation.ShortName, lostGrain,
		))
		return notes
	} else if disasterRoll < 0.130 && !nation.IsIsland {
		nation.Greer.SyncWorks(nation.ID)
		dikesHeld := nation.Greer.Canals >= 14.0
		grainLoss := 15.0
		maxFloodCapLoss := 2.0
		if dikesHeld {
			grainLoss = 3.0
			maxFloodCapLoss = 0.4
		}
		nation.GrainStores = math.Max(0.0, nation.GrainStores-grainLoss)
		floodLoss := math.Min(maxFloodCapLoss, math.Max(0.0, nation.Greer.Capital-12.0))
		nation.Greer.Capital -= floodLoss
		nation.Greer.SyncWorks(nation.ID)
		nation.Greer.Waste += floodLoss
		nation.Greer.SoilFertility = Clamp(nation.Greer.SoilFertility+8.5, 15.0, 120.0)
		relFloodNote := ""
		if relSpec := Religions[nation.Religion.StateReligionID]; relSpec.SeasonalBelief >= 0.55 && nation.Religion.PriesthoodInfluence >= 40.0 {
			nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+2.5, 0.0, 100.0)
			relFloodNote = fmt.Sprintf(" Priests hailed the dark river-silt as a blessing of %s.", relSpec.ShortName)
		}
		if dikesHeld {
			notes = append(notes, fmt.Sprintf(
				"GREAT FLOOD swelled %s's valleys, yet stout flood-dikes and irrigation sluices held the waters in check, sparing the granaries while leaving a rich coat of river silt behind (+8.5 soil fertility)!%s",
				nation.ShortName, relFloodNote,
			))
		} else {
			notes = append(notes, fmt.Sprintf(
				"GREAT FLOOD inundated %s's valleys, breaching dikes and wetting grain stores while leaving a rich coat of river silt behind (+8.5 soil fertility)!%s",
				nation.ShortName, relFloodNote,
			))
		}
		return notes
	}

	// 4. Positive Windfalls
	windfallRoll := rng.Float64()
	if windfallRoll < 0.045 {
		seam := rng.Uniform(12.0, 22.0)
		nation.Greer.MineReserves = Clamp(nation.Greer.MineReserves+seam, 0.0, 120.0)
		bonusCoin := rng.Uniform(35.0, 70.0)
		nation.Treasury += bonusCoin
		notes = append(notes, fmt.Sprintf(
			"NEW ORE VEIN discovered in the hills of %s! (+%.0f mine reserves, +%.0f %s).",
			nation.ShortName, seam, bonusCoin, nation.CurrencyName,
		))
	} else if windfallRoll < 0.085 && nation.Attractiveness >= 7 && nation.Prestige >= 45.0 {
		migrants := rng.Uniform(12.0, 30.0)
		if nation.Prestige >= 75.0 {
			migrants *= 1.25
		}
		nation.UrbanFree += migrants
		nation.Prestige = Clamp(nation.Prestige+2.0, 0.0, 100.0)
		notes = append(notes, fmt.Sprintf(
			"Skilled artisans and scholars settled in renowned %s (+%.1fk urban craftsmen).",
			nation.Capital, migrants,
		))
	} else if windfallRoll < 0.110 {
		// Rare organic religious revival or foreign missionary conversion (2-5% of populace)
		if rng.Float64() < 0.55 {
			// Domestic religious revival
			shifted := nation.Religion.ConvertToward(nation.Religion.StateReligionID, rng.Uniform(0.02, 0.045))
			nation.Religion.TempleWealth += 20.0
			nation.Religion.PriesthoodInfluence = Clamp(nation.Religion.PriesthoodInfluence+2.5, 5.0, 100.0)
			if shifted >= 0.01 {
				notes = append(notes, fmt.Sprintf(
					"RELIGIOUS REVIVAL! Inspired preachers of %s won over %.1f%% of %s's people and swelled the temple treasuries.",
					Religions[nation.Religion.StateReligionID].ShortName, shifted*100, nation.ShortName,
				))
			}
		} else {
			// Rare spread of a prestigious neighbor's faith into border towns / ports
			var cands []string
			for _, nb := range OrderedNeighbors(nation.ID) {
				if other := world.Nations[nb]; other != nil && other.Alive &&
					other.Religion.StateReligionID != nation.Religion.StateReligionID &&
					other.Prestige >= 55.0 {
					cands = append(cands, nb)
				}
			}
			if len(cands) > 0 {
				src := world.Nations[rng.Pick(cands)]
				srcFaith := src.Religion.StateReligionID
				shift := rng.Uniform(0.02, 0.045)
				if Religions[nation.Religion.StateReligionID].Intolerant {
					shift *= 0.65
				}
				nation.Religion.BlendForeignPopulation(srcFaith, nation.TotalPopulation()*shift, nation.TotalPopulation()*(1.0+shift))
				notes = append(notes, fmt.Sprintf(
					"FOREIGN FAITH SPREADS: Wandering mystics from %s drew ~%.1f%% of %s's townsfolk toward %s.",
					src.ShortName, shift*100, nation.ShortName, Religions[srcFaith].ShortName,
				))
			}
		}
	}

	return notes
}
