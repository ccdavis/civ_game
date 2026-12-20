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

// AdvanceClimate ticks multi-year climate cycles; returns a chronicle announcement on phase change.
func AdvanceClimate(world *WorldState, rng *RNG) string {
	world.ClimateYearsLeft--
	if world.ClimateYearsLeft > 0 {
		return ""
	}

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

	blurbs := map[string]string{
		"Temperate":      "Climate settles into mild, temperate seasons across Kalyria.",
		"Bountiful Wet":  "Gentle rains and warm springs usher in a Bountiful Wet spell across the continent.",
		"Arid Drift":     "Hot southern winds dry the rivers—an Arid Drift settles over Kalyria!",
		"Cool & Stormy":  "Bitter gales and short summers mark a Cool & Stormy turn across the Gulf of Saron.",
		"Volcanic Chill": "Distant volcanic ash dims the sun! A harsh Volcanic Chill grips Kalyria.",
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
			note := fmt.Sprintf("Autumn gales wrecked %d warships off the coast of %s.", lost, nation.ShortName)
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
			note := fmt.Sprintf("Sudden squalls sank %d ships of %s.", lost, nation.ShortName)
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
	plagueChance := 0.012 + urbanShare*0.028 + tradeCnt*0.006 + atWarBonus - float64(nation.Tech.Philosophy)*0.009
	if nation.PlagueCooldown == 0 && rng.Float64() < math.Max(0.005, plagueChance) {
		medMitigation := 1.0 - float64(nation.Tech.Philosophy)*0.12
		loss := rng.Uniform(0.05, 0.12) * medMitigation
		nation.UrbanFree *= 1.0 - loss*1.25
		nation.Smallholders *= 1.0 - loss*0.75
		nation.Slaves *= 1.0 - loss*1.15
		nation.StandingTroops = max(0, int(float64(nation.StandingTroops)*(1.0-loss*0.7)))
		nation.Stability = Clamp(nation.Stability-8.0*medMitigation, 0.0, 100.0)
		nation.PlagueCooldown = 3
		notes = append(notes, fmt.Sprintf(
			"PLAGUE in %s! Pestilence swept crowded quarters, claiming ~%.1f%% of the populace and shaking civic morale.",
			nation.Capital, loss*100,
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
	garrisonThin := float64(deployed) > float64(nation.StandingTroops)*0.55
	revoltChance := 0.0
	if nation.SlaveUnrest > 40.0 && nation.SlaveRatio() > 0.22 {
		revoltChance = (nation.SlaveUnrest - 36.0) / 170.0
		if garrisonThin {
			revoltChance += 0.12
		}
	}
	if rng.Float64() < revoltChance {
		troopLoss := min(nation.StandingTroops, max(0, int(nation.Slaves*28.0)))
		nation.StandingTroops = max(0, nation.StandingTroops-troopLoss)
		nation.Slaves *= 0.90
		nation.GrainStores = math.Max(0.0, nation.GrainStores-28.0)
		capLoss := math.Min(3.5, math.Max(0.0, nation.Greer.Capital-12.0))
		nation.Greer.Capital -= capLoss
		nation.Greer.Waste += capLoss
		nation.Stability = Clamp(nation.Stability-10.0, 0.0, 100.0)
		nation.SlaveUnrest = Clamp(nation.SlaveUnrest-16.0, 5.0, 100.0)
		notes = append(notes, fmt.Sprintf(
			"SLAVE UPRISING! Bound laborers burned estates across %s; putting down the rising cost %s soldiers and ravaged granaries.",
			nation.ShortName, FormatComma(troopLoss),
		))
		return notes
	}

	// 3. Natural Disasters
	disasterRoll := rng.Float64()
	if disasterRoll < 0.045 {
		dmgCap := math.Min(math.Max(0.0, nation.Greer.Capital-12.0), rng.Uniform(3.0, 7.5))
		nation.Greer.Capital -= dmgCap
		nation.Greer.Waste += dmgCap
		nation.Fortifications = math.Max(10.0, nation.Fortifications-rng.Uniform(6.0, 14.0))
		nation.Stability = Clamp(nation.Stability-5.0, 0.0, 100.0)
		notes = append(notes, fmt.Sprintf(
			"EARTHQUAKE shook %s! City walls cracked and %.1f infrastructure collapsed into rubble.",
			nation.ShortName, dmgCap,
		))
		return notes
	} else if disasterRoll < 0.090 {
		lostGrain := math.Min(nation.GrainStores*0.35, rng.Uniform(18.0, 42.0))
		nation.GrainStores = math.Max(0.0, nation.GrainStores-lostGrain)
		nation.Greer.SoilFertility = math.Max(15.0, nation.Greer.SoilFertility-3.0)
		notes = append(notes, fmt.Sprintf(
			"CROP BLIGHT & LOCUSTS struck %s, devouring %.0fk of grain reserves!",
			nation.ShortName, lostGrain,
		))
		return notes
	} else if disasterRoll < 0.130 && !nation.IsIsland {
		nation.GrainStores = math.Max(0.0, nation.GrainStores-15.0)
		floodLoss := math.Min(2.0, math.Max(0.0, nation.Greer.Capital-12.0))
		nation.Greer.Capital -= floodLoss
		nation.Greer.Waste += floodLoss
		nation.Greer.SoilFertility = Clamp(nation.Greer.SoilFertility+8.5, 15.0, 120.0)
		notes = append(notes, fmt.Sprintf(
			"GREAT FLOOD inundated %s's valleys—damaging dikes and stores, yet depositing rich silt (+8.5 soil fertility)!",
			nation.ShortName,
		))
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
			"NEW ORE VEIN struck in %s's hills! (+%.0f mine reserves, +%.0f %s).",
			nation.ShortName, seam, bonusCoin, nation.CurrencyName,
		))
	} else if windfallRoll < 0.085 && nation.Attractiveness >= 7 {
		migrants := rng.Uniform(2.5, 6.0)
		nation.UrbanFree += migrants
		nation.Prestige = Clamp(nation.Prestige+2.0, 0.0, 100.0)
		notes = append(notes, fmt.Sprintf(
			"Artisans and scholars migrated to renowned %s (+%.1fk urban craftsmen).",
			nation.Capital, migrants,
		))
	}

	return notes
}
