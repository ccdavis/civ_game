package game

import (
	"fmt"
	"math"
)

const (
	FastCavalryCoinPerK     = 56.0
	FastCavalryGrainPerK    = 8.5
	FastCavalryUpkeepCoinK  = 13.5
	FastCavalryUpkeepGrainK = 3.6
	FastCavalryUpkeepGreerK = 0.85
	ChariotBuildCoin        = 4.5
	ChariotBuildTimber      = 0.32
	ChariotBuildOre         = 0.22
	ChariotBuildGrain       = 0.25
	ChariotUpkeepCoin       = 0.80
	ChariotUpkeepGrain      = 0.15
	ChariotUpkeepGreer      = 0.06
)

// HasHorseTradePartner reports whether nation holds a trade pact with an alive horse-breeding realm.
// Iterates NationOrder for strict determinism.
func HasHorseTradePartner(nation *Nation, world *WorldState) bool {
	if world == nil || nation == nil {
		return false
	}
	for _, pid := range NationOrder {
		if pid == nation.ID || !world.HasTradePact(nation.ID, pid) {
			continue
		}
		partner := world.Nations[pid]
		if partner == nil || !partner.Alive {
			continue
		}
		if pid == "ardasha" || pid == "orestia" || pid == "veldria" || Doctrines[partner.DoctrineID].Cavalry >= 1.25 {
			return true
		}
	}
	return false
}

// MaxFastCavalry returns the maximum fast cavalry headcount supported by pasture, steppe provinces, doctrine, and horse trade.
func MaxFastCavalry(nation *Nation, world *WorldState) int {
	if nation == nil {
		return 0
	}
	var perProv float64
	switch nation.ID {
	case "ardasha":
		perProv = 320.0
	case "orestia", "veldria", "solyma":
		perProv = 250.0
	case "qart_melqart":
		perProv = 240.0
	case "thalassos", "kratos":
		perProv = 120.0
	default:
		perProv = 220.0
	}
	docMult := Clamp(Doctrines[nation.DoctrineID].Cavalry, 0.70, 1.45)
	steppeBonus := world.ProvinceCountsByKind(nation.ID)["steppe"] * 180
	capVal := int(math.Round(perProv*float64(max(1, nation.Provinces))*docMult)) + steppeBonus
	if HasHorseTradePartner(nation, world) {
		capVal += 450
	}
	return Clamp(capVal, 250, 3500)
}

// MaxChariots returns the maximum war-chariot teams a realm can field.
// Realms outside a chariot tradition must first master Mechanics Lv.1.
func MaxChariots(nation *Nation) int {
	if nation == nil {
		return 0
	}
	hasTradition := nation.ID == "ardasha" || nation.ID == "solyma" || nation.ID == "veldria" ||
		nation.DoctrineID == "persian" || nation.Tech.Mechanics >= 1
	if !hasTradition {
		return 0
	}
	maxCh := 16 + max(1, nation.Provinces)*10 + nation.Tech.Mechanics*10
	if nation.ID == "ardasha" || nation.ID == "solyma" {
		maxCh += 12
	}
	return Clamp(maxCh, 0, 100)
}

// MountedUpkeep returns annual (coin, grainK, greerMaint) upkeep for a nation's fast cavalry and war-chariots.
func MountedUpkeep(nation *Nation) (coin, grain, greerMaint float64) {
	if nation == nil {
		return 0, 0, 0
	}
	cavK := float64(max(0, nation.FastCavalry)) / 1000.0
	ch := float64(max(0, nation.Chariots))
	coin = cavK*FastCavalryUpkeepCoinK + ch*ChariotUpkeepCoin
	grain = cavK*FastCavalryUpkeepGrainK + ch*ChariotUpkeepGrain
	greerMaint = cavK*FastCavalryUpkeepGreerK + ch*ChariotUpkeepGreer
	return coin, grain, greerMaint
}

// QuoteFastCavalryCost returns the (coin, grainK) cost to muster amount fast horsemen.
func QuoteFastCavalryCost(nation *Nation, world *WorldState, amount int) (float64, float64) {
	if nation == nil || amount <= 0 {
		return 0, 0
	}
	coinPerK := FastCavalryCoinPerK
	if (nation.IsIsland || nation.ID == "kratos") && !HasHorseTradePartner(nation, world) {
		coinPerK *= 1.22
	}
	k := float64(amount) / 1000.0
	return RoundTo(k*coinPerK, 1), RoundTo(k*FastCavalryGrainPerK, 1)
}

// RecruitFastCavalry raises fast outriders and horse-skirmishers within pasture and remount limits.
func RecruitFastCavalry(nation *Nation, world *WorldState, amount int) (bool, string) {
	if nation == nil {
		return false, "Nation not found."
	}
	if amount <= 0 {
		return false, "The number of horsemen must be greater than zero."
	}
	capCav := MaxFastCavalry(nation, world)
	room := capCav - nation.FastCavalry
	if room <= 0 || amount > room {
		hint := ""
		if !HasHorseTradePartner(nation, world) {
			hint = " Signing a trade pact with a horse-breeding realm would add 450 remounts of capacity."
		}
		return false, fmt.Sprintf("Our pastures and remount stables can support at most %s fast horsemen (%s already under arms).%s",
			FormatComma(capCav), FormatComma(nation.FastCavalry), hint)
	}
	costCoin, costGrain := QuoteFastCavalryCost(nation, world, amount)
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.1f %s to mount and equip %s horsemen (have %.0f).",
			costCoin, nation.CurrencyName, FormatComma(amount), nation.Treasury)
	}
	if nation.GrainStores < costGrain {
		return false, fmt.Sprintf("Need %.1fk fodder grain to provision %s horsemen (have %.1fk).",
			costGrain, FormatComma(amount), nation.GrainStores)
	}
	citizenDraw := int(math.Round(float64(amount) * (1.0 - Doctrines[nation.DoctrineID].MercenaryReliance*0.5)))
	if citizenDraw > 0 {
		if okPop, popMsg := nation.DrawCiviliansForTroops(citizenDraw); !okPop {
			return false, popMsg
		}
	}
	nation.Treasury -= costCoin
	nation.GrainStores -= costGrain
	nation.FastCavalry += amount
	return true, fmt.Sprintf(
		"Mustered %s fast horsemen at a cost of %.1f %s and %.1fk fodder grain (now %s / %s max).",
		FormatComma(amount), costCoin, nation.CurrencyName, costGrain, FormatComma(nation.FastCavalry), FormatComma(capCav),
	)
}

// DisbandFastCavalry dismisses fast horsemen at home, returning the citizen share to civil life.
func DisbandFastCavalry(nation *Nation, world *WorldState, amount int) (bool, string) {
	if nation == nil {
		return false, "Nation not found."
	}
	away := 0
	if world != nil {
		for _, c := range world.Campaigns {
			if c.AttackerID == nation.ID {
				away += c.CavalryCommitted
			}
		}
		away += world.CavalryOnRoadHome(nation.ID)
	}
	if amount <= 0 || nation.FastCavalry-amount < away {
		return false, fmt.Sprintf("Must retain at least %s fast horsemen to cover riders now on campaign or marching home.", FormatComma(away))
	}
	nation.FastCavalry -= amount
	citizenRet := int(math.Round(float64(amount) * (1.0 - Doctrines[nation.DoctrineID].MercenaryReliance*0.5)))
	nation.ReturnSoldiersToCivilians(citizenRet)
	return true, fmt.Sprintf("Dismissed %s fast horsemen to their estates and pastures, easing fodder and silver upkeep.", FormatComma(amount))
}

// BuildChariots constructs scythed or noble war-chariot teams from silver, timber, ore, and fodder.
func BuildChariots(nation *Nation, world *WorldState, count int) (bool, string) {
	_ = world
	if nation == nil {
		return false, "Nation not found."
	}
	if count <= 0 {
		return false, "The number of war-chariots must be greater than zero."
	}
	maxCh := MaxChariots(nation)
	if maxCh == 0 {
		return false, "Our wheelwrights lack the craft to build scythed war-chariots; master Mechanics Lv.1 or adopt an eastern chariot tradition first."
	}
	if count > maxCh-nation.Chariots {
		return false, fmt.Sprintf("Our chariot stables and workshops can maintain at most %d war-chariots (%d already in service).", maxCh, nation.Chariots)
	}
	costCoin := RoundTo(float64(count)*ChariotBuildCoin, 1)
	timberCost := RoundTo(float64(count)*ChariotBuildTimber, 2)
	oreCost := RoundTo(float64(count)*ChariotBuildOre, 2)
	grainCost := RoundTo(float64(count)*ChariotBuildGrain, 2)
	if nation.Treasury < costCoin {
		return false, fmt.Sprintf("Need %.1f %s to build %d %s (have %.0f).",
			costCoin, nation.CurrencyName, count, Pluralize(count, "war-chariot", "war-chariots"), nation.Treasury)
	}
	if nation.Greer.Forests < 13.0+timberCost {
		return false, "Our forests are too depleted to supply seasoned ash and elm for chariot wheels and poles."
	}
	if nation.Greer.MineReserves < 2.0+oreCost {
		return false, "Our mines hold too little bronze and iron ore for chariot rims, axles, and scythe-blades."
	}
	if nation.GrainStores < grainCost {
		return false, fmt.Sprintf("Need %.1fk fodder grain to outfit chariot teams (have %.1fk).", grainCost, nation.GrainStores)
	}
	nation.Treasury -= costCoin
	nation.Greer.Forests = math.Max(12.0, nation.Greer.Forests-timberCost)
	nation.Greer.MineReserves = math.Max(0.0, nation.Greer.MineReserves-oreCost)
	nation.GrainStores -= grainCost
	nation.Chariots += count
	return true, fmt.Sprintf(
		"Built and harnessed %d %s (-%.1f %s, -%.1f timber, -%.1f ore, -%.1fk fodder; now %d / %d max).",
		count, Pluralize(count, "war-chariot", "war-chariots"), costCoin, nation.CurrencyName, timberCost, oreCost, grainCost, nation.Chariots, maxCh,
	)
}

// DisbandChariots retires war-chariot teams currently at home, freeing stables and fodder.
func DisbandChariots(nation *Nation, world *WorldState, count int) (bool, string) {
	if nation == nil {
		return false, "Nation not found."
	}
	away := 0
	if world != nil {
		for _, c := range world.Campaigns {
			if c.AttackerID == nation.ID {
				away += c.ChariotsCommitted
			}
		}
		away += world.ChariotsOnRoadHome(nation.ID)
	}
	if count <= 0 || nation.Chariots-count < away {
		return false, fmt.Sprintf("Must retain at least %d war-chariots to cover teams now on campaign or returning home.", away)
	}
	nation.Chariots -= count
	return true, fmt.Sprintf("Retired %d %s from active service, easing stable and fodder upkeep.",
		count, Pluralize(count, "war-chariot", "war-chariots"))
}

// attachMountedToCampaign computes the proportional fast cavalry and war-chariot wing attached
// automatically to a newly launched campaign.
func attachMountedToCampaign(world *WorldState, nation *Nation, objective string, troops, availTroops int) (cavCommit, chCommit int) {
	if world == nil || nation == nil || troops <= 0 {
		return 0, 0
	}
	availCav := world.HomeCavalry(nation.ID)
	availCh := world.HomeChariots(nation.ID)
	frac := Clamp(float64(troops)/float64(max(1, availTroops)), 0.25, 0.85)
	if objective == "raid" {
		cavCommit = min(availCav, max(int(math.Round(float64(availCav)*frac)), min(availCav, 500)))
	} else {
		cavCommit = min(availCav, int(math.Round(float64(availCav)*frac)))
	}
	if objective == "naval_raid" {
		chCommit = 0
	} else {
		chCommit = min(availCh, int(math.Round(float64(availCh)*frac)))
	}
	return cavCommit, chCommit
}
