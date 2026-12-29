package game

import (
	"fmt"
	"math"
	"slices"
)

// SetCampaignSupplyMode switches an active player campaign between home depot supply trains ("depot")
// and foraging off the enemy countryside ("forage").
func SetCampaignSupplyMode(world *WorldState, campaignID, mode string) (bool, string) {
	if world == nil {
		return false, "No active world."
	}
	if mode != "depot" && mode != "forage" {
		return false, "Supply stance must be depot or forage."
	}
	var camp *Campaign
	for _, c := range world.Campaigns {
		if c.ID == campaignID && c.AttackerID == world.PlayerID {
			camp = c
			break
		}
	}
	if camp == nil {
		return false, "Campaign not found."
	}
	dfn := world.Nations[camp.DefenderID]
	dfnName := camp.DefenderID
	if dfn != nil {
		dfnName = dfn.ShortName
	}
	camp.SupplyMode = mode
	if mode == "forage" {
		return true, fmt.Sprintf(
			"Ordered our host against %s to live off the enemy countryside: foraging eases home grain and silver outlays, though it slows sieges, raises camp sickness, and ravages enemy fields.",
			dfnName,
		)
	}
	return true, fmt.Sprintf(
		"Ordered supply trains and transport ships from our home magazines to provision our host against %s.",
		dfnName,
	)
}

// campaignFieldUpkeep returns the annual home grain (in thousands) and coin required to sustain a
// realm's active campaigns and armies on the homeward march.
func campaignFieldUpkeep(nationID string, world *WorldState) (grain, coin float64) {
	if world == nil {
		return 0, 0
	}
	for _, c := range world.Campaigns {
		if c.AttackerID != nationID || c.TroopsCommitted <= 0 {
			continue
		}
		k := float64(c.TroopsCommitted) / 1000.0
		if c.SupplyMode == "forage" {
			grain += k * 0.4
			coin += k * 1.6
		} else {
			grain += k * 1.4
			coin += k * 4.8
		}
	}
	for _, r := range world.ReturningArmies {
		if r.NationID != nationID || r.Troops <= 0 {
			continue
		}
		k := float64(r.Troops) / 1000.0
		grain += k * 1.0
		coin += k * 3.5
	}
	return grain, coin
}

func campaignBySea(c *Campaign, atk, dfn *Nation) bool {
	return c.FleetCommitted > 0 ||
		c.Terrain == "coastal" ||
		c.Objective == "naval_raid" ||
		(atk != nil && atk.IsIsland) ||
		(dfn != nil && dfn.IsIsland)
}

func defenderHasSeaLifeline(world *WorldState, camp *Campaign, atk, dfn *Nation) bool {
	if world == nil || camp == nil || atk == nil || dfn == nil || !dfn.IsCoastal {
		return false
	}
	defHomeFleet := world.FleetAtHome(dfn.ID)
	if defHomeFleet < 8 {
		return false
	}
	defSea := float64(defHomeFleet) * Doctrines[dfn.DoctrineID].Naval
	atkSea := float64(camp.FleetCommitted) * Doctrines[atk.DoctrineID].Naval
	return defSea >= atkSea*0.95
}

// updateCampaignSupplies updates each active campaign's seasonal SupplyLevel, applies foraging
// pillage on enemy soil/stores, and handles starvation desertion before camp sickness and battles.
func (w *WorldState) updateCampaignSupplies(rng *RNG) (playerNotes, worldNews []string) {
	_ = rng
	for _, c := range w.Campaigns {
		atk := w.Nations[c.AttackerID]
		dfn := w.Nations[c.DefenderID]
		if atk == nil || dfn == nil || !atk.Alive || !dfn.Alive || !w.AtWar(atk.ID, dfn.ID) || c.TroopsCommitted <= 0 {
			continue
		}
		if c.SupplyMode != "depot" && c.SupplyMode != "forage" {
			c.SupplyMode = "depot"
		}
		if c.SupplyLevel <= 0 {
			c.SupplyLevel = 100.0
		}

		atkG := atk.Greer
		atkG.SyncWorks(atk.ID)
		atkDoc := Doctrines[atk.DoctrineID]

		target := 94.0

		// 1. Home depot backing vs. foraging off enemy fields
		needGrain := (float64(c.TroopsCommitted) / 1000.0) * 2.5
		shortFrac := 0.0
		if atk.GrainStores < needGrain {
			shortFrac = 1.0 - Clamp(atk.GrainStores/math.Max(1.0, needGrain), 0.0, 1.0)
		}
		if c.SupplyMode == "depot" {
			target -= shortFrac * 34.0
			if atk.Treasury < 15.0 {
				target -= 12.0
			}
		} else {
			foragePen := 14.0
			if atkDoc.LightInfantry >= 1.20 || atk.DoctrineID == "frontier" {
				foragePen -= 6.0
			}
			target -= foragePen
			target -= shortFrac * 10.0
			if c.MarchYearsLeft == 0 && dfn.Alive {
				dfn.Greer.SoilFertility = Clamp(dfn.Greer.SoilFertility-1.2, 15.0, 120.0)
				if dfn.GrainStores > 10.0 {
					plunder := math.Min(dfn.GrainStores*0.04, 5.0)
					dfn.GrainStores = math.Max(0.0, dfn.GrainStores-plunder)
					atk.GrainStores = math.Min(atk.GranaryCapacity(), atk.GrainStores+plunder)
				}
			}
		}

		// 2. Army size, distance, terrain & Road/Civic relief
		rawStrain := math.Max(0.0, float64(c.TroopsCommitted-5500)/1000.0) * 2.2
		effTerrain := c.Terrain
		if c.Objective == "besiege_capital" && c.Progress >= 35.0 {
			effTerrain = "siege"
		}
		switch effTerrain {
		case "pass":
			rawStrain += 13.0
		case "hills":
			rawStrain += 6.0
		case "siege":
			rawStrain += 7.0 + float64(c.TurnsActive)*4.5
		}
		if c.DistanceYears >= 2 {
			rawStrain += 12.0
			if c.MarchYearsLeft > 0 {
				rawStrain += 7.0
			}
		}

		bySea := campaignBySea(c, atk, dfn)
		roadRelief := math.Min(18.0, atkG.Roads*0.60+float64(atk.Tech.Civic)*2.2)
		netOverlandStrain := math.Max(0.0, rawStrain-roadRelief)
		target -= netOverlandStrain

		if w.ClimatePhase == "Arid Drift" || w.ClimatePhase == "Volcanic Chill" {
			if c.SupplyMode == "forage" {
				target -= 16.0
			} else {
				target -= 7.0
			}
		}

		// 3. Sea supply & enemy fleet interdiction
		if bySea {
			target += math.Min(8.0, atkG.Harbors*0.30)
			mySea := float64(c.FleetCommitted) * atkDoc.Naval
			foeHomeFleet := w.FleetAtHome(dfn.ID)
			foeSea := float64(foeHomeFleet) * Doctrines[dfn.DoctrineID].Naval
			if foeHomeFleet >= 6 && foeSea > mySea*1.10 {
				ratio := foeSea / math.Max(2.0, mySea)
				target -= Clamp((ratio-1.0)*18.0, 10.0, 38.0)
			}
		}

		// 3b. Defender fast cavalry harassment of foragers and baggage trains
		if c.MarchYearsLeft == 0 {
			dfnCav := w.HomeCavalry(dfn.ID)
			openGround := c.Terrain == "plain" || c.Terrain == "hills" || c.Terrain == "river"
			if dfnCav > c.CavalryCommitted+150 && (openGround || c.SupplyMode == "forage") {
				cavHarass := Clamp(float64(dfnCav-c.CavalryCommitted)/90.0, 3.0, 16.0)
				if c.SupplyMode == "forage" {
					cavHarass *= 1.35
				}
				target -= cavHarass
			}
		}

		c.SupplyLevel = RoundTo(Clamp(c.SupplyLevel*0.30+target*0.70, 15.0, 100.0), 1)

		// 4. Starvation desertion
		if c.SupplyLevel < 36.0 {
			desRate := (36.0 - c.SupplyLevel) * 0.0018
			if atkDoc.MercenaryReliance >= 0.40 {
				desRate *= 1.6
			}
			deserted := min(c.TroopsCommitted/3, int(math.Round(float64(c.TroopsCommitted)*desRate)))
			if deserted >= 50 {
				c.TroopsCommitted = max(0, c.TroopsCommitted-deserted)
				removed := min(atk.StandingTroops, deserted)
				atk.StandingTroops = max(0, atk.StandingTroops-removed)
				atk.RemoveTroopsProportionally(removed)
				atk.ReturnSoldiersToCivilians(removed / 2)
				if atk.ID == w.PlayerID {
					playerNotes = append(playerNotes, fmt.Sprintf(
						"SHORTAGE IN CAMP: Want of provisions thinned our host against %s (supply %.0f%%); %s soldiers deserted the standards.",
						dfn.ShortName, c.SupplyLevel, FormatComma(deserted),
					))
				} else {
					worldNews = append(worldNews, fmt.Sprintf(
						"SHORTAGE IN CAMP: Want of provisions thinned %s's host against %s (supply %.0f%%); %s soldiers deserted.",
						atk.ShortName, dfn.ShortName, c.SupplyLevel, FormatComma(deserted),
					))
				}
			}
		}
	}
	return playerNotes, worldNews
}

// NavalBlockadeInfo summarizes an active naval blockade and what is needed to relieve it.
type NavalBlockadeInfo struct {
	Severity          float64
	BlockaderID       string
	BlockaderName     string
	BlockaderFleet    int
	HomeFleet         int
	AwayFleet         int
	ShipsNeededToLift int
	SortieOdds        string // "too_few", "favorable", "even", "hard", "desperate"
}

// NavalBlockadeSeverity calculates how severely hostile coastal fleets are interdicting nation's
// ports and sea lanes, returning (severity in 0..maxSev, strongest blockaderID).
// Iterates NationOrder for strict determinism.
func NavalBlockadeSeverity(nation *Nation, world *WorldState) (severity float64, blockaderID string) {
	if world == nil || nation == nil || !nation.IsCoastal || len(world.EnemiesOf(nation.ID)) == 0 {
		return 0, ""
	}
	g := nation.Greer
	g.SyncWorks(nation.ID)
	mySea := float64(world.FleetAtHome(nation.ID))*Doctrines[nation.DoctrineID].Naval + g.Harbors*0.30

	bestFoeSea := 0.0
	bestID := ""
	for _, eid := range NationOrder {
		if eid == nation.ID || !world.AtWar(nation.ID, eid) {
			continue
		}
		if slices.Contains(world.TurnActionsUsed, "blockade_broken:"+nation.ID+":"+eid) {
			continue
		}
		enemy := world.Nations[eid]
		if enemy == nil || !enemy.Alive || !enemy.IsCoastal {
			continue
		}
		foeFleet := world.FleetAtHome(eid)
		if foeFleet < 10 {
			continue
		}
		foeSea := float64(foeFleet) * Doctrines[enemy.DoctrineID].Naval
		if foeSea > mySea*1.25 && foeSea > bestFoeSea {
			bestFoeSea = foeSea
			bestID = eid
		}
	}
	if bestID == "" {
		return 0, ""
	}

	ratio := bestFoeSea / math.Max(4.0, mySea)
	maxSev := 0.45
	if nation.IsIsland {
		maxSev = 0.68
	}
	sev := RoundTo(Clamp((ratio-1.25)*0.26, 0.0, maxSev), 3)
	if slices.Contains(world.TurnActionsUsed, "blockade_harassed:"+nation.ID+":"+bestID) {
		sev = RoundTo(sev*0.5, 3)
	}
	if sev <= 0 {
		return 0, ""
	}
	return sev, bestID
}

// GetNavalBlockadeInfo returns detailed blockade status, the warships needed at home to lift
// it passively, and the marshal's estimate of a harbor sortie's odds.
func GetNavalBlockadeInfo(nation *Nation, world *WorldState) NavalBlockadeInfo {
	sev, bID := NavalBlockadeSeverity(nation, world)
	if sev <= 0 || bID == "" || world == nil || nation == nil {
		return NavalBlockadeInfo{}
	}
	foe := world.Nations[bID]
	if foe == nil {
		return NavalBlockadeInfo{}
	}
	g := nation.Greer
	g.SyncWorks(nation.ID)
	myDoc := Doctrines[nation.DoctrineID]
	foeDoc := Doctrines[foe.DoctrineID]
	homeFleet := world.FleetAtHome(nation.ID)
	awayFleet := max(0, nation.Fleet-homeFleet)
	foeFleet := world.FleetAtHome(bID)
	foeSea := float64(foeFleet) * foeDoc.Naval
	needSea := foeSea / 1.25
	needTotalFleet := int(math.Ceil(math.Max(0.0, (needSea-g.Harbors*0.30)/math.Max(0.5, myDoc.Naval))))
	shipsNeeded := max(0, needTotalFleet-homeFleet)

	odds := "too_few"
	if homeFleet >= 4 {
		homeEdge := 1.25 + math.Min(0.20, g.Harbors*0.008)
		myBase := (float64(homeFleet)*myDoc.Naval + g.Harbors*0.40) * (1.0 + (float64(nation.General.Competence)-5.0)*0.03) * homeEdge
		// A blockading screen patrolling off enemy ports brings roughly three-quarters of its fleet power to bear at once.
		foeBase := float64(foeFleet) * foeDoc.Naval * 0.75 * (1.0 + (float64(foe.General.Competence)-5.0)*0.02)
		ratio := myBase / math.Max(1.0, foeBase)
		switch {
		case ratio >= 1.08:
			odds = "favorable"
		case ratio >= 0.85:
			odds = "even"
		case ratio >= 0.62:
			odds = "hard"
		default:
			odds = "desperate"
		}
	}

	return NavalBlockadeInfo{
		Severity:          sev,
		BlockaderID:       bID,
		BlockaderName:     foe.ShortName,
		BlockaderFleet:    foeFleet,
		HomeFleet:         homeFleet,
		AwayFleet:         awayFleet,
		ShipsNeededToLift: shipsNeeded,
		SortieOdds:        odds,
	}
}

// BreakNavalBlockade orders the home fleet to sally from port and contest an active naval blockade.
// Fighting in home coastal waters aided by harbor defenses gives a defending fleet a chance to
// drive off or bloody a larger enemy squadron for the rest of the year.
func BreakNavalBlockade(nation *Nation, world *WorldState) (bool, string) {
	if world == nil || nation == nil {
		return false, "No active world."
	}
	if slices.Contains(world.TurnActionsUsed, "break_blockade") {
		return false, "Our home fleet has already sallied out against the blockade this year."
	}
	info := GetNavalBlockadeInfo(nation, world)
	if info.Severity < 0.15 || info.BlockaderID == "" {
		return false, "No enemy fleet is currently blockading our ports."
	}
	if info.HomeFleet < 4 {
		awayNote := ""
		if info.AwayFleet > 0 {
			awayNote = fmt.Sprintf(" or recall the %d %s currently at sea", info.AwayFleet, Pluralize(info.AwayFleet, "warship", "warships"))
		}
		return false, fmt.Sprintf(
			"At least 4 warships at home are needed to sally out against %s's blockade (only %d at home; build warships%s first).",
			info.BlockaderName, info.HomeFleet, awayNote,
		)
	}

	foe := world.Nations[info.BlockaderID]
	if foe == nil || !foe.Alive {
		return false, "The blockading realm no longer holds the seas."
	}
	g := nation.Greer
	g.SyncWorks(nation.ID)
	myDoc := Doctrines[nation.DoctrineID]
	foeDoc := Doctrines[foe.DoctrineID]

	rng := NewRNG(world.RNGSeed + int64(world.Year)*3571 + int64(info.HomeFleet)*31 + int64(info.BlockaderFleet)*17)
	homeEdge := 1.25 + math.Min(0.20, g.Harbors*0.008)
	myPower := (float64(info.HomeFleet)*myDoc.Naval + g.Harbors*0.40) *
		(1.0 + (float64(nation.General.Competence)-5.0)*0.03) * homeEdge * rng.Uniform(0.86, 1.16)
	foePower := float64(info.BlockaderFleet) * foeDoc.Naval * 0.75 *
		(1.0 + (float64(foe.General.Competence)-5.0)*0.02) * rng.Uniform(0.86, 1.16)

	world.TurnActionsUsed = append(world.TurnActionsUsed, "break_blockade")

	if myPower >= foePower*1.05 {
		foeLoss := min(foe.Fleet, max(2, int(math.Round(float64(info.BlockaderFleet)*Clamp(0.20+(myPower/math.Max(1.0, foePower)-1.0)*0.15, 0.20, 0.38)))))
		myLoss := min(info.HomeFleet, max(0, int(math.Round(float64(info.HomeFleet)*Clamp(0.06+(foePower/math.Max(1.0, myPower))*0.08, 0.05, 0.18)))))
		foe.Fleet = max(0, foe.Fleet-foeLoss)
		nation.Fleet = max(0, nation.Fleet-myLoss)
		nation.Prestige = Clamp(nation.Prestige+1.5, 0.0, 100.0)
		world.TurnActionsUsed = append(world.TurnActionsUsed, "blockade_broken:"+nation.ID+":"+info.BlockaderID)
		world.Chronicle = append(world.Chronicle, fmt.Sprintf(
			"Year %d: BLOCKADE BROKEN! Warships of %s sallied from port and drove off %s's blockading fleet (lost %d vs %d enemy ships sunk).",
			world.Year, nation.ShortName, foe.ShortName, myLoss, foeLoss,
		))
		return true, fmt.Sprintf(
			"Victory off our coast! Our %d warships sallied from harbor and shattered %s's blockade (we lost %d %s; %s lost %d %s). Our ports and sea lanes are open for the rest of the year.",
			info.HomeFleet, foe.ShortName, myLoss, Pluralize(myLoss, "ship", "ships"), foe.ShortName, foeLoss, Pluralize(foeLoss, "ship", "ships"),
		)
	}

	if myPower >= foePower*0.80 {
		minF := min(info.HomeFleet, info.BlockaderFleet)
		foeLoss := min(foe.Fleet, max(1, int(math.Round(float64(minF)*0.22))))
		myLoss := min(info.HomeFleet, max(1, int(math.Round(float64(minF)*0.18))))
		foe.Fleet = max(0, foe.Fleet-foeLoss)
		nation.Fleet = max(0, nation.Fleet-myLoss)

		if remSev, remID := NavalBlockadeSeverity(nation, world); remSev < 0.15 || remID != info.BlockaderID {
			world.TurnActionsUsed = append(world.TurnActionsUsed, "blockade_broken:"+nation.ID+":"+info.BlockaderID)
			world.Chronicle = append(world.Chronicle, fmt.Sprintf(
				"Year %d: BLOCKADE BROKEN! After a fierce coastal clash, %s's ships forced %s's blockading squadron to withdraw (lost %d vs %d enemy ships).",
				world.Year, nation.ShortName, foe.ShortName, myLoss, foeLoss,
			))
			return true, fmt.Sprintf(
				"Hard-fought breakthrough! Our %d warships bloodied %s's squadron (we lost %d %s; %s lost %d %s), forcing their blockade to lift.",
				info.HomeFleet, foe.ShortName, myLoss, Pluralize(myLoss, "ship", "ships"), foe.ShortName, foeLoss, Pluralize(foeLoss, "ship", "ships"),
			)
		}
		world.TurnActionsUsed = append(world.TurnActionsUsed, "blockade_harassed:"+nation.ID+":"+info.BlockaderID)
		world.Chronicle = append(world.Chronicle, fmt.Sprintf(
			"Year %d: Our fleet sallied against %s's blockade in a fierce coastal clash, loosening their grip on our ports (lost %d vs %d enemy ships).",
			world.Year, foe.ShortName, myLoss, foeLoss,
		))
		return true, fmt.Sprintf(
			"Fierce coastal clash! Our %d warships traded heavy blows with %s (we lost %d %s; %s lost %d %s), loosening their blockade for the rest of the year.",
			info.HomeFleet, foe.ShortName, myLoss, Pluralize(myLoss, "ship", "ships"), foe.ShortName, foeLoss, Pluralize(foeLoss, "ship", "ships"),
		)
	}

	myLoss := min(info.HomeFleet, max(1, int(math.Round(float64(info.HomeFleet)*Clamp(0.22+(foePower/math.Max(1.0, myPower)-1.0)*0.10, 0.22, 0.40)))))
	foeLoss := min(foe.Fleet, max(0, int(math.Round(float64(info.HomeFleet)*0.10))))
	nation.Fleet = max(0, nation.Fleet-myLoss)
	foe.Fleet = max(0, foe.Fleet-foeLoss)
	world.Chronicle = append(world.Chronicle, fmt.Sprintf(
		"Year %d: Our sortie against %s's blockade was driven back to harbor (lost %d vs %d enemy ships).",
		world.Year, foe.ShortName, myLoss, foeLoss,
	))
	return false, fmt.Sprintf(
		"Sally repulsed! %s's stronger fleet drove our %d warships back into harbor (we lost %d %s; %s lost %d %s). Build more warships or seek peace to lift the blockade.",
		foe.ShortName, info.HomeFleet, myLoss, Pluralize(myLoss, "ship", "ships"), foe.ShortName, foeLoss, Pluralize(foeLoss, "ship", "ships"),
	)
}
