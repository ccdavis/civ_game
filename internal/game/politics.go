package game

import (
	"fmt"
	"math"
	"slices"
)

const OfficerRewardCoin = 30.0

var generalSuccessionRoster = map[string][]string{
	"thalassos":    {"Timotheos of Kyme", "Chabrias", "Iphikrates", "Phokion", "Alkibiades", "Konon"},
	"orestia":      {"Lucius Aemilius", "Gaius Claudius", "Publius Scipio", "Tiberius Sempronius", "Quintus Fabius", "Marcus Marcellus"},
	"kratos":       {"Agesilaos", "Kallikratidas", "Gylippos of Lakedor", "Kleomenes", "Brasidas the Younger", "Nikomachos"},
	"ardasha":      {"Megabyzos", "Gobryas", "Pharnabazos", "Mithradates", "Ariobarzanes", "Bagoas"},
	"qart_melqart": {"Mago Barqa", "Himilco", "Bomilcar", "Adherbal", "Carthalo", "Hanno the Navigator"},
	"veldria":      {"Cadoc of the Ford", "Gareth Ash-Spear", "Taranis", "Brynjar", "Ronan of Twin Rivers", "Maelgwyn"},
	"solyma":       {"Khnumhotep", "Merneptah", "Ahmose", "Psamtik", "Nekau", "Khaemwaset"},
}

var deputySuccessionRoster = map[string][]string{
	"thalassos":    {"Aristeides", "Themistokles", "Euboulos", "Lycurgos", "Hyperides", "Demades"},
	"orestia":      {"Appius Claudius", "Marcus Porcius", "Titus Manlius", "Servius Sulpicius", "Aulus Postumius", "Gnaeus Domitius"},
	"kratos":       {"Chilon", "Sthenelaidas", "Endios", "Antalkidas", "Epitadeus", "Agis"},
	"ardasha":      {"Otanes", "Artaxerxes the Scribe", "Bardiya", "Tissaphernes", "Orontes", "Autophradates"},
	"qart_melqart": {"Bostar", "Gisgo the Elder", "Malchus", "Hasdrubal the Fair", "Hamilcar the Wise", "Hannibal the Scribe"},
	"veldria":      {"Oswin", "Eadric of Branford", "Bram", "Cedric", "Torvald", "Dunstan"},
	"solyma":       {"Imhotep", "Hemiunu", "Ptahhotep", "Rekhmire", "Senenmut", "Amenhotep"},
}

var successionGeneralTraits = []string{"Tactician", "Aggressive", "Cautious", "Siegecraft", "Inspirational"}
var successionDeputyPersonalities = []string{"Cautious Steward", "Scholarly Patron", "Populist Reformer", "Warhawk", "Ambitious Oligarch"}

// RewardOfficer bestows triumphal or civic honors and silver donatives on the realm's General or Deputy (1/yr per role).
func RewardOfficer(nation *Nation, world *WorldState, role string) (bool, string) {
	if nation == nil {
		return false, "Realm not found."
	}
	if role != "general" && role != "deputy" {
		return false, "Choose either the general or the deputy to honor."
	}
	key := "reward_" + role
	if world != nil && slices.Contains(world.TurnActionsUsed, key) {
		if role == "general" {
			return false, "You have already bestowed triumphal honors upon your general this year."
		}
		return false, "You have already bestowed civic honors upon your deputy this year."
	}
	if nation.Treasury < OfficerRewardCoin {
		return false, fmt.Sprintf("Bestowing honors and silver donatives requires %.0f %s (treasury holds %.0f).",
			OfficerRewardCoin, nation.CurrencyName, nation.Treasury)
	}
	nation.Treasury -= OfficerRewardCoin
	nation.Prestige = Clamp(nation.Prestige+0.8, 0.0, 100.0)
	if world != nil {
		world.TurnActionsUsed = append(world.TurnActionsUsed, key)
	}
	if role == "general" {
		nation.General.Loyalty = RoundTo(Clamp(nation.General.Loyalty+16.0, 5.0, 100.0), 1)
		return true, fmt.Sprintf(
			"Bestowed triumphal honors and a silver donative upon Gen. %s (-%.0f %s; Loyalty now %.0f, +0.8 Prestige).",
			nation.General.Name, OfficerRewardCoin, nation.CurrencyName, nation.General.Loyalty,
		)
	}
	nation.Deputy.Loyalty = RoundTo(Clamp(nation.Deputy.Loyalty+16.0, 5.0, 100.0), 1)
	return true, fmt.Sprintf(
		"Bestowed civic honors and a magistrate's stipend upon %s (-%.0f %s; Loyalty now %.0f, +0.8 Prestige).",
		nation.Deputy.Titled(), OfficerRewardCoin, nation.CurrencyName, nation.Deputy.Loyalty,
	)
}

func replaceFallenOrRetiredGeneral(nation *Nation, rng *RNG, baseLoyalty float64) General {
	roster := generalSuccessionRoster[nation.ID]
	var choices []string
	for _, name := range roster {
		if name != nation.General.Name {
			choices = append(choices, name)
		}
	}
	pickedName := "Kalyros"
	if len(choices) > 0 {
		if rng != nil {
			pickedName = rng.Pick(choices)
		} else {
			pickedName = choices[0]
		}
	}
	trait := successionGeneralTraits[0]
	comp := 6
	if rng != nil {
		trait = rng.Pick(successionGeneralTraits)
		comp = rng.Range(5, 8)
	}
	return General{
		Officer: Officer{
			Name:        pickedName,
			Competence:  comp,
			Loyalty:     RoundTo(Clamp(baseLoyalty, 5.0, 100.0), 1),
			YearsInPost: 0,
		},
		Trait: trait,
	}
}

func replaceRetiredOrOustedDeputy(nation *Nation, rng *RNG, baseLoyalty float64) Deputy {
	roster := deputySuccessionRoster[nation.ID]
	var choices []string
	for _, name := range roster {
		if name != nation.Deputy.Name {
			choices = append(choices, name)
		}
	}
	pickedName := "Diodoros"
	if len(choices) > 0 {
		if rng != nil {
			pickedName = rng.Pick(choices)
		} else {
			pickedName = choices[0]
		}
	}
	pers := successionDeputyPersonalities[0]
	comp := 6
	if rng != nil {
		pers = rng.Pick(successionDeputyPersonalities)
		comp = rng.Range(5, 8)
	}
	return Deputy{
		Officer: Officer{
			Name:        pickedName,
			Competence:  comp,
			Loyalty:     RoundTo(Clamp(baseLoyalty, 5.0, 100.0), 1),
			YearsInPost: 0,
		},
		Title:       nation.Deputy.Title,
		Personality: pers,
	}
}

// applyPostBattleGeneralPolitics adjusts the victorious primary general's loyalty when fighting without the ruler
// and checks battlefield mortality when the defeated primary general suffers an overwhelming rout.
func applyPostBattleGeneralPolitics(
	winner, loser *Nation,
	winnerRulerPresent, loserRulerPresent bool,
	winnerGeneralName, loserGeneralName string,
	overwhelming bool,
	rng *RNG,
) []string {
	var notes []string
	if winner != nil && !winnerRulerPresent && winnerGeneralName == winner.General.Name {
		if winner.ServiceTerm == "career" {
			if winner.General.BattlesWon >= 2 {
				winner.General.Loyalty = RoundTo(Clamp(winner.General.Loyalty-2.0, 5.0, 100.0), 1)
			}
		} else {
			winner.General.Loyalty = RoundTo(Clamp(winner.General.Loyalty+1.0, 5.0, 100.0), 1)
		}
	}
	if loser != nil && overwhelming && !loserRulerPresent && loserGeneralName == loser.General.Name && rng != nil && rng.Float64() < 0.05 {
		fallenName := loser.General.Name
		loser.General = replaceFallenOrRetiredGeneral(loser, rng, 75.0)
		notes = append(notes, fmt.Sprintf(
			"GENERAL FALLEN! Gen. %s was cut down in the rout of %s's army; Gen. %s stepped forward to rally the survivors.",
			fallenName, loser.ShortName, loser.General.Name,
		))
	}
	return notes
}

// handleCareerVeteranRetirement settles silver donatives or frontier land allotments for retiring 25-year veterans,
// or sparks civic unrest and military disaffection when neither silver nor public land is available.
func handleCareerVeteranRetirement(nation *Nation, careerOut int) []string {
	if nation == nil || careerOut < 120 {
		return nil
	}
	vetBounty := RoundTo((float64(careerOut)/1000.0)*26.0, 1)
	if nation.Treasury >= vetBounty+15.0 {
		nation.Treasury -= vetBounty
		nation.LastCoinNet = RoundTo(nation.LastCoinNet-vetBounty, 1)
		nation.General.Loyalty = RoundTo(Clamp(nation.General.Loyalty+1.5, 5.0, 100.0), 1)
		return []string{fmt.Sprintf(
			"Veteran discharge bonus: Paid %.0f %s in silver donatives to %s retiring 25-year veterans.",
			vetBounty, nation.CurrencyName, FormatComma(careerOut),
		)}
	}
	if nation.Greer.VirginLand >= 6.0 && nation.EstateShare <= 0.58 {
		landUsed := RoundTo(math.Min(4.0, float64(careerOut)/250.0), 1)
		nation.Greer.VirginLand = Clamp(nation.Greer.VirginLand-landUsed, 0.0, 100.0)
		return []string{fmt.Sprintf(
			"Veteran land allotments: Settled %s retiring 25-year veterans upon frontier public lands (-%.1f virgin land).",
			FormatComma(careerOut), landUsed,
		)}
	}
	nation.Stability = Clamp(nation.Stability-3.5, 0.0, 100.0)
	nation.General.Loyalty = RoundTo(Clamp(nation.General.Loyalty-5.0, 5.0, 100.0), 1)
	return []string{fmt.Sprintf(
		"VETERAN LAND CRISIS! With treasury coffers thin and great estates hoarding the public land, %s discharged career veterans agitated in the streets of %s (-3.5 Stability, General Loyalty -5).",
		FormatComma(careerOut), nation.Capital,
	)}
}

// RunAnnualPolitics advances officer tenure, loyalty drift, mutiny/coup risks, and natural aging succession.
func RunAnnualPolitics(nation *Nation, world *WorldState, rng *RNG) []string {
	var notes []string
	if nation == nil || !nation.Alive {
		return notes
	}

	nation.General.YearsInPost++
	nation.Deputy.YearsInPost++

	// 1. Annual loyalty drift
	if nation.Prestige >= 72.0 && nation.Stability >= 68.0 {
		nation.General.Loyalty += 1.5
		nation.Deputy.Loyalty += 1.5
	}
	if nation.CoinPurity < 0.72 || nation.Greer.CollapseStage >= 3 {
		nation.General.Loyalty -= 3.0
		nation.Deputy.Loyalty -= 2.0
	}
	if nation.Treasury <= 0.5 {
		nation.General.Loyalty -= 4.5
	}
	if nation.RulerLocation != "capital" {
		switch nation.Deputy.Personality {
		case "Ambitious Oligarch", "Corrupt Favorite", "Warhawk":
			nation.Deputy.Loyalty -= 4.5
		default:
			nation.Deputy.Loyalty -= 1.5
		}
	} else if nation.Deputy.Loyalty < 75.0 {
		nation.Deputy.Loyalty = math.Min(75.0, nation.Deputy.Loyalty+2.0)
	}
	nation.General.Loyalty = RoundTo(Clamp(nation.General.Loyalty, 5.0, 100.0), 1)
	nation.Deputy.Loyalty = RoundTo(Clamp(nation.Deputy.Loyalty, 5.0, 100.0), 1)

	// 2. General's mutiny / forced donative
	if nation.General.Loyalty < 24.0 && nation.StandingTroops >= 2500 {
		mutinyChance := 0.24
		if nation.CareerTroopCount() > nation.ShortTermTroopCount() {
			mutinyChance += 0.12
		}
		if rng != nil && rng.Float64() < mutinyChance {
			seized := RoundTo(math.Min(nation.Treasury*0.22, 65.0), 1)
			nation.Treasury = math.Max(0.0, nation.Treasury-seized)
			nation.Stability = Clamp(nation.Stability-8.0, 0.0, 100.0)
			nation.Prestige = Clamp(nation.Prestige-5.0, 0.0, 100.0)
			deserted := min(nation.StandingTroops/10, 400)
			nation.StandingTroops = max(0, nation.StandingTroops-deserted)
			nation.RemoveTroopsProportionally(deserted)
			if world != nil {
				world.ReconcileCampaignForces()
			}
			oldName := nation.General.Name
			nation.General = replaceFallenOrRetiredGeneral(nation, rng, 72.0)
			notes = append(notes, fmt.Sprintf(
				"MILITARY MUTINY! Disaffected cohorts under Gen. %s marched to demand arrears, seizing %.0f %s before %s soldiers scattered; Gen. %s took command.",
				oldName, seized, nation.CurrencyName, FormatComma(deserted), nation.General.Name,
			))
		}
	}

	// 3. Deputy's factional usurpation / skimming when ruler is away
	if nation.RulerLocation != "capital" && nation.Deputy.Loyalty < 32.0 {
		skimmed := RoundTo(math.Min(nation.Treasury*0.10, 25.0), 1)
		nation.Treasury = math.Max(0.0, nation.Treasury-skimmed)
		nation.Stability = Clamp(nation.Stability-2.5, 0.0, 100.0)
		if nation.Deputy.Loyalty < 20.0 && nation.Stability < 48.0 && rng != nil && rng.Float64() < 0.30 {
			oldTitled := nation.Deputy.Titled()
			nation.Stability = Clamp(nation.Stability-8.0, 0.0, 100.0)
			nation.Prestige = Clamp(nation.Prestige-4.0, 0.0, 100.0)
			nation.Deputy = replaceRetiredOrOustedDeputy(nation, rng, 68.0)
			notes = append(notes, fmt.Sprintf(
				"PALACE COUP ATTEMPT! While the ruler remained afar, %s's faction seized the magistracies in %s; loyal senators restored order and installed %s.",
				oldTitled, nation.Capital, nation.Deputy.Titled(),
			))
		} else if skimmed >= 1.0 {
			notes = append(notes, fmt.Sprintf(
				"CAPITAL INTRIGUE: In your absence, %s quietly diverted %.0f %s from the treasury to factional clients.",
				nation.Deputy.Titled(), skimmed, nation.CurrencyName,
			))
		}
	}

	// 4. Natural officer aging & succession
	if nation.General.YearsInPost >= 18 && rng != nil {
		retireChance := 0.04 + float64(nation.General.YearsInPost-18)*0.02
		if rng.Float64() < retireChance {
			oldName := nation.General.Name
			oldYrs := nation.General.YearsInPost
			nation.General = replaceFallenOrRetiredGeneral(nation, rng, 75.0)
			if world != nil && nation.ID == world.PlayerID {
				notes = append(notes, fmt.Sprintf(
					"OFFICER SUCCESSION: After %d years of faithful service, the aged Gen. %s stepped down in honor; Gen. %s (%s) assumed command of the host.",
					oldYrs, oldName, nation.General.Name, nation.General.Trait,
				))
			}
		}
	}
	if nation.Deputy.YearsInPost >= 20 && rng != nil {
		retireChance := 0.04 + float64(nation.Deputy.YearsInPost-20)*0.02
		if rng.Float64() < retireChance {
			oldTitled := nation.Deputy.Titled()
			oldYrs := nation.Deputy.YearsInPost
			nation.Deputy = replaceRetiredOrOustedDeputy(nation, rng, 75.0)
			if world != nil && nation.ID == world.PlayerID {
				notes = append(notes, fmt.Sprintf(
					"OFFICER SUCCESSION: After %d years in office, %s retired from public life; %s (%s) succeeded to the magistracy.",
					oldYrs, oldTitled, nation.Deputy.Titled(), nation.Deputy.Personality,
				))
			}
		}
	}

	return notes
}
