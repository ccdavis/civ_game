package game

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

// TransitPromptFn asks the player whether to allow an AI nation military passage across their realm.
type TransitPromptFn func(attackerID, targetID string, troops int, canGoAround bool) bool

// RunAIDomesticPolicy chooses yearly domestic policy for an AI civilization.
func RunAIDomesticPolicy(nation *Nation, world *WorldState, rng *RNG) []string {
	var notes []string
	p := &nation.Policy
	g := &nation.Greer
	doc := Doctrines[nation.DoctrineID]

	// 1. Capital stance
	if g.CollapseStage >= 3 {
		if nation.Industriousness >= 7 || rng.Float64() < 0.65 {
			p.CapitalStance = "retrench"
		} else {
			p.CapitalStance = "maintain"
		}
	} else if g.LastSurplus < 2.0 {
		if g.CollapseStage >= 2 {
			p.CapitalStance = "retrench"
		} else {
			p.CapitalStance = "maintain"
		}
	} else if g.LastSurplus > 10.0 && g.SoilFertility > 65.0 && g.Forests > 55.0 {
		p.CapitalStance = "expand"
	} else {
		p.CapitalStance = "maintain"
	}

	// 1b. Choose a sensible public works priority (built first when expanding, spared first when retrenching).
	g.SyncWorks(nation.ID)
	cov := AqueductCoverage(nation)
	switch {
	case cov < 0.75 && nation.UrbanFree >= 350.0:
		p.WorksFocus = "aqueducts"
	case g.SoilFertility < 70.0 || world.ClimatePhase == "Arid Drift":
		p.WorksFocus = "canals"
	case (nation.IsCoastal && len(world.TradePartnersOf(nation.ID)) >= 1) || nation.GrainStores >= nation.GranaryCapacity()*0.90:
		p.WorksFocus = "harbors"
	case g.Roads < 18.0:
		p.WorksFocus = "roads"
	default:
		p.WorksFocus = "balanced"
	}

	// 1c. A rich realm pays for repairs when its upkeep falls short, or commissions a needed public work.
	if nation.Treasury > 400.0 && margin(nation, world) < 0 {
		fundRepairs(nation, world)
	} else if nation.Treasury > 260.0 && g.LastSurplus > 8.0 && g.CollapseStage == 0 && p.CapitalStance != "retrench" && (world.Year+nation.Industriousness)%3 == 0 {
		kind := ""
		switch {
		case cov < 0.75 && nation.UrbanFree >= 350.0:
			kind = "aqueducts"
		case g.SoilFertility < 75.0 || world.ClimatePhase == "Arid Drift":
			kind = "canals"
		case nation.GrainStores >= nation.GranaryCapacity()*0.85 || (nation.IsCoastal && g.Harbors < 16.0):
			kind = "harbors"
		case g.Roads < 18.0:
			kind = "roads"
		}
		if kind != "" {
			CommissionPublicWork(nation, nil, kind)
		}
	}

	// 1d. Dedicated granaries, grain purchases, or market sales.
	gb := EstimateGrainBalance(nation, world, 1.0, -1.0)
	if gb.Net < 0 && nation.GrainStores+gb.Net < 35.0 && nation.Treasury > 65.0 {
		buyAmt := 40.0
		sev, _ := NavalBlockadeSeverity(nation, world)
		if nation.IsIsland && sev >= 0.55 {
			buyAmt = 20.0
		} else if nation.Treasury < 120.0 {
			buyAmt = 20.0
		}
		BuyGrain(nation, world, buyAmt)
		gb = EstimateGrainBalance(nation, world, 1.0, -1.0)
	} else if nation.GrainStores >= nation.GranaryCapacity()*0.90 {
		if nation.Treasury > 140.0 && nation.Granaries < 4 && g.Forests > 30.0 {
			BuildGranaries(nation, nil)
		} else if gb.Net > 20.0 {
			excess := math.Min(60.0, math.Max(15.0, (nation.GrainStores+gb.Net)-nation.GranaryCapacity()))
			SellGrain(nation, world, excess)
		}
	}

	// 2. Land & Soil stewardship
	if g.SoilFertility < 58.0 && nation.GrainStores > 55.0 {
		p.LandPolicy = "fallow_restoration"
	} else if nation.GrainStores >= nation.GranaryCapacity()*0.88 && gb.Net > 18.0 && g.SoilFertility < 95.0 {
		p.LandPolicy = "fallow_restoration"
	} else if nation.GrainStores >= nation.GranaryCapacity()*0.88 && gb.Net > 22.0 && cov >= 0.70 && nation.Smallholders > nation.UrbanFree*1.15 {
		p.LandPolicy = "urban_crafts"
	} else if (nation.ID == "kratos" || nation.ID == "qart_melqart") && nation.GrainStores < 70.0 {
		p.LandPolicy = "favor_estates"
	} else if (nation.ID == "veldria" || nation.ID == "orestia") && nation.EstateShare > 0.42 {
		p.LandPolicy = "favor_smallholders"
	} else {
		p.LandPolicy = "balanced"
	}

	// 3. Taxation & Coinage
	if nation.Treasury < 50.0 {
		p.TaxLevel = "heavy"
		if nation.Treasury < 20.0 && doc.MercenaryReliance >= 0.4 {
			p.CoinPolicy = "mild_debase"
		}
	} else if nation.Stability < 48.0 {
		p.TaxLevel = "low"
		p.CoinPolicy = "sound_coin"
	} else {
		p.TaxLevel = "moderate"
		p.CoinPolicy = "sound_coin"
	}

	// 4. Slavery, captive policy & tech patronage
	if nation.SlaveUnrest > 48.0 || nation.SlaveRatio() > 0.42 {
		p.SlaveryPolicy = "restrict_manumit"
		p.CaptivePolicy = "hold_prisoners"
	} else if nation.Warlikeness >= 8 && nation.SlaveUnrest < 30.0 && nation.SlaveRatio() < 0.35 {
		p.SlaveryPolicy = "expand_slavery"
		p.CaptivePolicy = "enslave"
	} else {
		p.SlaveryPolicy = "status_quo"
		if nation.SlaveUnrest < 35.0 && nation.SlaveRatio() < 0.32 && nation.ID != "veldria" {
			p.CaptivePolicy = "enslave"
		} else {
			p.CaptivePolicy = "hold_prisoners"
		}
	}

	// Manage long-held prisoners so AI realms don't pay camp upkeep indefinitely
	heldMil, heldCiv := nation.HeldPrisonerCounts()
	if heldMil > 0 || heldCiv > 0.01 {
		pCoin, _ := nation.PrisonerUpkeep()
		eligMil, eligCiv := nation.EligiblePrisonerCounts()
		if (eligMil > 0 || eligCiv > 0.01) && (nation.Treasury < 140.0 || pCoin >= 12.0) && nation.Stability >= 56.0 {
			world.FreeEligiblePrisoners(nation.ID)
		} else if nation.Treasury < 80.0 && pCoin >= 8.0 && nation.SlaveUnrest < 32.0 && nation.SlaveRatio() < 0.28 {
			world.EnslaveHeldPrisoners(nation.ID)
		}
	}

	// 4b. Temples & priesthood policy
	RunAIReligionPolicy(nation, world, rng)

	if nation.Treasury > 180.0 && nation.Industriousness >= 7 {
		if nation.SlaveRatio() < 0.32 {
			p.TechPatronage = "generous"
		} else {
			p.TechPatronage = "modest"
		}
	} else if nation.Treasury < 60.0 {
		p.TechPatronage = "none"
	} else {
		p.TechPatronage = "modest"
	}

	// 5. Army recruitment & fleet building (draws from civilian populace & respects sustainable ceiling)
	maxPool := nation.MaxLevyPool(doc)
	sustCap := nation.SustainableTroops(world)
	effCap := min(maxPool, max(sustCap, 2500))
	desiredTroops := int(math.Min(float64(effCap)*0.75, float64(3500+nation.Warlikeness*800+len(world.EnemiesOf(nation.ID))*2500)))
	if nation.IsChastened(world) {
		// Beaten three times running by someone: build a larger army before trying again.
		desiredTroops = int(math.Min(float64(effCap)*0.9, float64(desiredTroops+3000)))
	}
	if nation.StandingTroops < desiredTroops && nation.Treasury > 95.0 && nation.GrainStores > 45.0 {
		recruit := min(1500, desiredTroops-nation.StandingTroops)
		for recruit >= 400 {
			costCoin, costGrain := nation.QuoteRecruitCost(recruit, nation.ServiceTerm)
			if nation.Treasury > costCoin+45.0 && nation.GrainStores > costGrain+20.0 {
				if okR, _ := RecruitTroops(nation, recruit); okR {
					break
				}
			}
			recruit -= 300
		}
	}

	// 5b. Drill. Recruits dilute training, so a realm that never drills sinks to a raw rabble.
	runAIDrill(nation, world)

	// 5c. Mounted wings (fast horsemen & war-chariots) when prosperous.
	if nation.Treasury > 170.0 && nation.GrainStores > 75.0 && g.LastSurplus > 6.0 {
		maxCav := MaxFastCavalry(nation, world)
		cavRatio := 0.45
		if doc.Cavalry >= 1.10 || nation.ID == "ardasha" || nation.ID == "qart_melqart" {
			cavRatio = 0.72
		}
		desiredCav := int(float64(maxCav) * cavRatio)
		if nation.FastCavalry+150 <= desiredCav {
			addCav := min(300, desiredCav-nation.FastCavalry)
			costC, costG := QuoteFastCavalryCost(nation, world, addCav)
			if nation.Treasury > costC+110.0 && nation.GrainStores > costG+50.0 {
				RecruitFastCavalry(nation, world, addCav)
			}
		}
		if nation.ID == "ardasha" || nation.ID == "solyma" || nation.ID == "veldria" {
			maxCh := MaxChariots(nation)
			desiredCh := int(float64(maxCh) * 0.65)
			if nation.Chariots+3 <= desiredCh && g.Forests > 30.0 && g.MineReserves > 20.0 {
				addCh := min(5, desiredCh-nation.Chariots)
				if nation.Treasury > float64(addCh)*ChariotBuildCoin+110.0 && nation.GrainStores > float64(addCh)*ChariotBuildGrain+50.0 {
					BuildChariots(nation, world, addCh)
				}
			}
		}
	}

	_, _, hasTimberPartner, _ := TradeEndowmentBonuses(nation, world)
	minShipForests := 40.0
	if hasTimberPartner {
		minShipForests = 25.0
	}
	blockadeSev, _ := NavalBlockadeSeverity(nation, world)
	underBlockade := blockadeSev >= 0.20
	if nation.IsCoastal && g.Forests > minShipForests {
		if underBlockade && nation.Fleet < 30 && nation.Treasury > 80.0 {
			ships := min(6, int((nation.Treasury-40.0)/16.0))
			if ships > 0 {
				BuildWarships(nation, ships, world)
			}
		} else if doc.Naval >= 1.2 && nation.Fleet < 40 && nation.Treasury > 140.0 {
			ships := min(6, int((nation.Treasury-100.0)/16.0))
			if ships > 0 {
				BuildWarships(nation, ships, world)
			}
		}
	}

	// Adjust supply stance for active campaigns when home granaries run low.
	for _, c := range world.Campaigns {
		if c.AttackerID != nation.ID {
			continue
		}
		if nation.GrainStores < 22.0 {
			c.SupplyMode = "forage"
		} else if nation.GrainStores >= 45.0 && c.SupplyMode == "forage" {
			c.SupplyMode = "depot"
		}
	}

	// Occasional AI military reform if rich and lagging
	if nation.ReformTargetID == nil && world.Year >= 12 && nation.Treasury > 360.0 && rng.Float64() < 0.04 {
		if nation.DoctrineID == "frontier" {
			StartMilitaryReform(nation, "roman") // on the same terms as the player
			notes = append(notes, fmt.Sprintf("%s began sweeping military reforms toward Manipular Citizen-Levy cohorts.", nation.ShortName))
		}
	}

	return notes
}

func declareAIWar(world *WorldState, attackerID, targetID string) []string {
	world.RemoveTradePact(attackerID, targetID)
	world.RemoveAlliance(attackerID, targetID)
	for _, tid := range []string{attackerID, targetID} {
		if info, ok := world.Tributes[tid]; ok && (info.Overlord == attackerID || info.Overlord == targetID) {
			delete(world.Tributes, tid)
		}
	}
	if !world.AtWar(attackerID, targetID) {
		world.Wars = append(world.Wars, MakePair(attackerID, targetID))
	}
	world.SetRelation(attackerID, targetID, min(-40, world.Relations[attackerID][targetID]-60))
	return CallDefensiveAllies(world, attackerID, targetID)
}

// ResolveAITransit negotiates transit permission for a non-adjacent AI campaign.
// Returns (effectiveTargetID, chosenRoute, notes).
func ResolveAITransit(
	world *WorldState,
	nid, enemyID string,
	commit, availShips int,
	rng *RNG,
	transitPrompt TransitPromptFn,
) (string, *RouteInfo, []string) {
	nation := world.Nations[nid]
	enemy := world.Nations[enemyID]
	routes := FindTransitRoutes(nid, enemyID, canCarryInvasion(availShips))
	if len(routes) == 0 {
		return "", nil, nil
	}

	playerID := world.PlayerID
	player := world.Nations[playerID]

	var aiOnlyRoutes, playerRoutes []RouteInfo
	for _, r := range routes {
		if slices.Contains(r.TransitIDs, playerID) {
			playerRoutes = append(playerRoutes, r)
		} else {
			aiOnlyRoutes = append(aiOnlyRoutes, r)
		}
	}

	// How many soldiers go by a route: by sea, no more than the ships can carry.
	going := func(r RouteInfo) int {
		if r.NeedsSea {
			carried, _ := loadShips(commit, availShips)
			return carried
		}
		return commit
	}

	routeWillingAI := func(r RouteInfo) bool {
		for _, m := range r.TransitIDs {
			if ok, _ := EvaluateTransitPermission(world, nid, enemyID, m); !ok {
				return false
			}
		}
		return true
	}

	routeMinRel := func(r RouteInfo) int {
		minRel := 100
		hasAlive := false
		for _, m := range r.TransitIDs {
			if world.Nations[m].Alive {
				hasAlive = true
				if rel := world.Relations[nid][m]; rel < minRel {
					minRel = rel
				}
			}
		}
		if !hasAlive {
			return 100
		}
		return minRel
	}

	var willingAI []RouteInfo
	for _, r := range aiOnlyRoutes {
		if routeWillingAI(r) {
			willingAI = append(willingAI, r)
		}
	}
	slices.SortFunc(willingAI, func(a, b RouteInfo) int {
		if a.NeedsSea != b.NeedsSea {
			if !a.NeedsSea {
				return -1
			}
			return 1
		}
		return cmp.Compare(routeMinRel(b), routeMinRel(a))
	})

	var bestWillingAI *RouteInfo
	if len(willingAI) > 0 {
		bestWillingAI = &willingAI[0]
	}

	if bestWillingAI != nil {
		allPlayerSea := true
		for _, r := range playerRoutes {
			if !r.NeedsSea {
				allPlayerSea = false
				break
			}
		}
		preferAIRoute := len(playerRoutes) == 0 ||
			!player.Alive ||
			world.AtWar(nid, playerID) ||
			(!bestWillingAI.NeedsSea && allPlayerSea)
		if !preferAIRoute {
			aiMid := bestWillingAI.TransitIDs[0]
			if world.IsAllied(nid, aiMid) || world.Relations[nid][aiMid] >= world.Relations[nid][playerID]+10 {
				preferAIRoute = true
			}
		}
		if preferAIRoute {
			var livingMids []string
			for _, m := range bestWillingAI.TransitIDs {
				if world.Nations[m].Alive {
					livingMids = append(livingMids, world.Nations[m].ShortName)
				}
			}
			viaStr := ""
			if len(livingMids) > 0 {
				viaStr = " through " + strings.Join(livingMids, ", ")
			}
			return enemyID, bestWillingAI, []string{
				fmt.Sprintf("%s secured passage%s to march %s troops against %s.", nation.ShortName, viaStr, FormatComma(going(*bestWillingAI)), enemy.ShortName),
			}
		}
	}

	if len(playerRoutes) > 0 && player.Alive && !world.AtWar(nid, playerID) {
		pRoute := playerRoutes[0]
		otherOK := true
		for _, m := range pRoute.TransitIDs {
			if m == playerID {
				continue
			}
			if ok, _ := EvaluateTransitPermission(world, nid, enemyID, m); !ok {
				otherOK = false
				break
			}
		}
		if otherOK {
			canGoAround := bestWillingAI != nil
			var granted bool
			if transitPrompt != nil {
				granted = transitPrompt(nid, enemyID, going(pRoute), canGoAround)
			} else {
				granted, _ = EvaluateTransitPermission(world, nid, enemyID, playerID)
			}

			if granted {
				world.AdjustRelation(playerID, nid, 8)
				world.AdjustRelation(playerID, enemyID, -12)
				return enemyID, &pRoute, []string{
					fmt.Sprintf("PASSAGE GRANTED: %s marched %s troops through %s toward %s (relations: %s +8, %s -12).",
						nation.ShortName, FormatComma(going(pRoute)), player.ShortName, enemy.ShortName, nation.ShortName, enemy.ShortName),
				}
			}

			// Player denied passage
			world.AdjustRelation(playerID, nid, -10)
			world.AdjustRelation(playerID, enemyID, 6)

			if bestWillingAI != nil {
				var altNames []string
				for _, m := range bestWillingAI.TransitIDs {
					if world.Nations[m].Alive {
						altNames = append(altNames, world.Nations[m].ShortName)
					}
				}
				return enemyID, bestWillingAI, []string{
					fmt.Sprintf("PASSAGE DENIED: Barred from %s, %s marched around through %s to reach %s (relations: %s -10, %s +6).",
						player.ShortName, nation.ShortName, strings.Join(altNames, ", "), enemy.ShortName, nation.ShortName, enemy.ShortName),
				}
			}

			playerHome := world.HomeTroops(playerID)
			directToPlayer := IsDirectNeighbor(nid, playerID)
			var directRoute *RouteInfo
			if directToPlayer {
				r := GetRouteInfo(nid, playerID)
				directRoute = &r
			}
			canReachPlayer := directRoute != nil && (directRoute.Route != "sea" || availShips >= ShipsNeeded(commit))
			canForce := canReachPlayer &&
				world.TruceYears(nid, playerID) == 0 &&
				!world.IsAllied(nid, playerID) &&
				nation.Warlikeness >= 7 &&
				world.Relations[nid][playerID] <= -5 &&
				len(world.EnemiesOf(nid)) <= 2 &&
				commit >= max(2000, int(float64(playerHome)*0.90))
			forceProb := 0.30
			if world.Relations[nid][playerID] <= -25 {
				forceProb = 0.55
			}
			if canForce && rng.Float64() < forceProb {
				allyNotes := declareAIWar(world, nid, playerID)
				notes := append([]string{
					fmt.Sprintf("PASSAGE FORCED! Defying %s's refusal, %s crossed your frontier in arms with %s troops under %s, kindling open war!",
						player.ShortName, nation.Name, FormatComma(commit), nation.General.Name),
				}, allyNotes...)
				return playerID, directRoute, notes
			}

			return "", nil, []string{
				fmt.Sprintf("PASSAGE BLOCKED: Respecting %s's refusal, %s called off its march against %s (relations: %s -10, %s +6).",
					player.ShortName, nation.ShortName, enemy.ShortName, nation.ShortName, enemy.ShortName),
			}
		}
	}

	if len(aiOnlyRoutes) > 0 && nation.Warlikeness >= 8 && len(world.EnemiesOf(nid)) <= 1 {
		for _, r := range aiOnlyRoutes {
			blockerID := r.TransitIDs[0]
			blocker := world.Nations[blockerID]
			if blocker.Alive &&
				IsDirectNeighbor(nid, blockerID) &&
				!world.IsAllied(nid, blockerID) &&
				world.TruceYears(nid, blockerID) == 0 &&
				world.Relations[nid][blockerID] <= -15 &&
				commit >= max(2500, int(float64(blocker.StandingTroops)*1.25)) {
				bRoute := GetRouteInfo(nid, blockerID)
				if (bRoute.Route != "sea" || availShips >= ShipsNeeded(commit)) && rng.Float64() < 0.20 {
					allyNotes := declareAIWar(world, nid, blockerID)
					notes := append([]string{
						fmt.Sprintf("PASSAGE FORCED: Denied transit by %s, %s marched across their border with %s troops, sparking war!",
							blocker.ShortName, nation.ShortName, FormatComma(commit)),
					}, allyNotes...)
					return blockerID, &bRoute, notes
				}
			}
		}
	}

	return "", nil, nil
}

// RunAIDiplomacyAndCampaigns handles AI trade pacts, alliances, war declarations, campaigns, and peace treaties.
func RunAIDiplomacyAndCampaigns(world *WorldState, rng *RNG, transitPrompt TransitPromptFn, envoyPrompt EnvoyPromptFn) []string {
	var chronicleNotes []string
	newlyDeclared := make(map[NationPair]bool)
	newlyLaunched := make(map[NationPair]bool)
	// What each beaten realm has decided this year about each foe that beat it: true means it
	// believes it can now win and will march again; false means it holds back.
	willReengage := make(map[[2]string]bool) // who, against whom

	for nid, nation := range world.AliveNations() {
		if nid == world.PlayerID {
			continue
		}
		var neighbors []string
		for _, nb := range OrderedNeighbors(nid) {
			if n, ok := world.Nations[nb]; ok && n.Alive {
				neighbors = append(neighbors, nb)
			}
		}
		if len(neighbors) == 0 {
			continue
		}

		// 0. Envoys and agents: gifts, proposals, ransom, and covert work (see envoys.go).
		warsBefore := slices.Clone(world.Wars)
		chronicleNotes = append(chronicleNotes, runAIEnvoys(world, nation, neighbors, rng, envoyPrompt)...)
		for _, pair := range world.Wars {
			if !slices.Contains(warsBefore, pair) {
				newlyDeclared[pair] = true // a plot exposed this year led to war: no march or peace until next year
			}
		}

		// 1. Trade pacts with friendly neighbors
		if len(world.TradePartnersOf(nid)) < 3 && rng.Float64() < 0.18 {
			var candidates []string
			for _, nb := range neighbors {
				if !world.AtWar(nid, nb) && !world.HasTradePact(nid, nb) && world.Relations[nid][nb] >= 12 && nb != world.PlayerID {
					candidates = append(candidates, nb)
				}
			}
			if len(candidates) > 0 {
				partner := rng.Pick(candidates)
				world.TradePacts = append(world.TradePacts, MakePair(nid, partner))
				world.AdjustRelation(nid, partner, 8)
				chronicleNotes = append(chronicleNotes, fmt.Sprintf("%s and %s concluded a trade pact.", nation.ShortName, world.Nations[partner].ShortName))
			}
		}

		// 1b. Defensive alliances with very friendly neighbors
		if len(world.AlliesOf(nid)) < 2 && rng.Float64() < 0.14 {
			var allyCandidates []string
			for _, nb := range neighbors {
				if nb != world.PlayerID && !world.AtWar(nid, nb) && !world.IsAllied(nid, nb) &&
					world.Relations[nid][nb] >= 22 && world.AllianceStrain(nid, nb) == 0 && len(world.AlliesOf(nb)) < 2 {
					allyCandidates = append(allyCandidates, nb)
				}
			}
			if len(allyCandidates) > 0 {
				partner := rng.Pick(allyCandidates)
				world.Alliances = append(world.Alliances, MakePair(nid, partner))
				world.AdjustRelation(nid, partner, 10)
				chronicleNotes = append(chronicleNotes, fmt.Sprintf("ALLIANCE FORGED: %s and %s swore a Defensive Alliance!", nation.ShortName, world.Nations[partner].ShortName))
			}
		}

		// 1c. Intolerant monotheistic friction with rival-faith neighbors
		myRelSpec := Religions[nation.Religion.StateReligionID]
		if myRelSpec.Intolerant && nation.Religion.PriesthoodInfluence >= 55.0 && rng.Float64() < 0.14 {
			for _, nb := range neighbors {
				if other := world.Nations[nb]; other != nil && other.Alive &&
					!world.AtWar(nid, nb) && !world.IsAllied(nid, nb) &&
					!ReligionsShareParent(nation.Religion.StateReligionID, other.Religion.StateReligionID) {
					world.AdjustRelation(nid, nb, -2)
					break
				}
			}
		}

		// 1d. AI realms pay ransom to recover their captured priests from other AI realms
		for _, holderID := range world.OrderedNationIDs() {
			if holderID == nid || holderID == world.PlayerID {
				continue
			}
			heldP := world.GetCapturedPriests(holderID, nid)
			if heldP <= 0 {
				continue
			}
			holder := world.Nations[holderID]
			if holder == nil || !holder.Alive {
				continue
			}
			cost := RoundTo(float64(heldP)*PriestRansomCoin, 1)
			avail := nation.Treasury*0.50 + nation.Religion.TempleWealth*0.60
			if avail >= cost && rng.Float64() < 0.65 {
				fromT := math.Min(nation.Religion.TempleWealth*0.60, cost)
				nation.Religion.TempleWealth -= fromT
				fromTreas := math.Min(nation.Treasury, cost-fromT)
				nation.Treasury -= fromTreas
				holder.Treasury += fromT + fromTreas
				world.ReleaseCapturedPriests(holderID, nid, heldP)
				chronicleNotes = append(chronicleNotes, fmt.Sprintf(
					"%s ransomed %d captured %s home from %s for %.0f coin.",
					nation.ShortName, heldP, Pluralize(heldP, "priest", "priests"), holder.ShortName, fromT+fromTreas,
				))
			}
		}

		// 1e. Tributary defiance / rebellion against a weakened or overstretched overlord once truce expires
		if trib, isTrib := world.Tributes[nid]; isTrib {
			overlord := world.Nations[trib.Overlord]
			if overlord != nil && overlord.Alive && world.TruceYears(nid, overlord.ID) == 0 && !world.AtWar(nid, overlord.ID) {
				overlordWeak := overlord.Greer.CollapseStage >= 2 ||
					overlord.Prestige < 42.0 ||
					len(world.EnemiesOf(overlord.ID)) >= 2 ||
					float64(overlord.StandingTroops) < float64(nation.StandingTroops)*1.10
				if overlordWeak && nation.StandingTroops >= 2500 && nation.Stability >= 42.0 {
					defyChance := Clamp(0.18+float64(nation.Warlikeness)*0.025+float64(overlord.Greer.CollapseStage)*0.07, 0.15, 0.60)
					if rng.Float64() < defyChance {
						delete(world.Tributes, nid)
						if overlord.ID == world.PlayerID {
							accepted := askEnvoy(envoyPrompt, EnvoyProposal{
								Kind:   "tribute",
								FromID: nid,
								Title:  "Tribute refused",
								Text:   fmt.Sprintf("Envoys from %s declare that their chests will yield no further tribute to %s. Letting the tribute lapse costs renown; enforcing it means immediate war.", nation.Name, overlord.ShortName),
								Accept: "Let the tribute lapse",
								Refuse: "Enforce tribute by war",
							})
							if accepted {
								overlord.Prestige = Clamp(overlord.Prestige-6.0, 0.0, 100.0)
								world.AdjustRelation(nid, overlord.ID, -6)
								chronicleNotes = append(chronicleNotes, fmt.Sprintf(
									"ENVOYS: %s refused further tribute to %s; %s let the obligation lapse.",
									nation.ShortName, overlord.ShortName, overlord.ShortName,
								))
							} else {
								allyNotes := declareAIWar(world, overlord.ID, nid)
								newlyDeclared[MakePair(overlord.ID, nid)] = true
								for _, allyID := range world.AlliesOf(nid) {
									newlyDeclared[MakePair(overlord.ID, allyID)] = true
								}
								chronicleNotes = append(chronicleNotes, fmt.Sprintf(
									"WAR DECLARED! When %s defied %s and withheld tribute, %s took up arms to enforce submission!",
									nation.ShortName, overlord.ShortName, overlord.Name,
								))
								chronicleNotes = append(chronicleNotes, allyNotes...)
							}
						} else {
							overlord.Prestige = Clamp(overlord.Prestige-5.0, 0.0, 100.0)
							if overlord.Warlikeness >= 6 && float64(overlord.StandingTroops) >= float64(nation.StandingTroops)*0.85 && len(world.EnemiesOf(overlord.ID)) <= 1 {
								allyNotes := declareAIWar(world, overlord.ID, nid)
								newlyDeclared[MakePair(overlord.ID, nid)] = true
								for _, allyID := range world.AlliesOf(nid) {
									newlyDeclared[MakePair(overlord.ID, allyID)] = true
								}
								chronicleNotes = append(chronicleNotes, fmt.Sprintf(
									"WAR DECLARED! %s defied %s and withheld tribute, sparking a punitive war!",
									nation.ShortName, overlord.ShortName,
								))
								chronicleNotes = append(chronicleNotes, allyNotes...)
							} else {
								world.AdjustRelation(nid, overlord.ID, -8)
								chronicleNotes = append(chronicleNotes, fmt.Sprintf(
									"TRIBUTARY DEFIANCE: %s refused further tribute to weakened %s, who lacked the strength to enforce it.",
									nation.ShortName, overlord.ShortName,
								))
							}
						}
					}
				}
			}
		}

		// 2. Consider declaring war
		if len(world.EnemiesOf(nid)) == 0 && nation.Stability > 46.0 && nation.StandingTroops >= 4000 && nation.GrainStores > 35.0 {
			warDrive := (float64(nation.Warlikeness) / 10.0) * 0.18
			if (nation.Greer.CollapseStage == 1 || nation.Greer.CollapseStage == 2) && nation.Warlikeness >= 6 {
				warDrive += 0.06
			}
			if myRelSpec.UrgesConquest && nation.Religion.PriesthoodInfluence >= 55.0 {
				warDrive += 0.04
			}
			if nation.Design != nil || rng.Float64() < warDrive {
				type scoredTarget struct {
					score            float64
					id               string
					religiousPretext bool
				}
				var targets []scoredTarget
				for _, nb := range neighbors {
					if world.IsAllied(nid, nb) || world.TruceYears(nid, nb) > 0 {
						continue
					}
					// No war of choice against a realm it lacks the ships to reach.
					if world.CampaignRoute(nid, nb, "conquer_border", "").NeedsSea && !canCarryInvasion(nation.Fleet) {
						continue
					}
					rel := world.Relations[nid][nb]
					targetN := world.Nations[nb]
					// Beaten three times running by this neighbour: no new war until the army can face it.
					if !ReadyToAttack(world, nation, targetN, world.canLand(nid, nb, int(float64(nation.StandingTroops)*0.8), nation.Fleet)) {
						continue
					}
					allyTroops := 0
					for _, a := range world.AlliesOf(nb) {
						if a != nid && !world.IsAllied(a, nid) && world.AllianceStrain(nb, a) == 0 {
							allyTroops += world.Nations[a].StandingTroops
						}
					}
					score := float64(-rel) + float64(nation.StandingTroops-targetN.StandingTroops)/300.0 - float64(allyTroops)/450.0
					if targetN.Greer.CollapseStage >= 2 {
						score += 18.0
					}
					// A neighbour whose people follow our faith in numbers is easier prey.
					if share, faith := FaithFollowing(targetN, nation); share >= 0.08 {
						score += share * 40.0 * Religions[faith].Zeal
					}
					relPretext := false
					if myRelSpec.UrgesConquest && nation.Religion.PriesthoodInfluence >= 55.0 &&
						!ReligionsShareParent(nation.Religion.StateReligionID, targetN.Religion.StateReligionID) {
						score += 14.0
						relPretext = true
					}
					if score > 6.0 {
						targets = append(targets, scoredTarget{score: score, id: nb, religiousPretext: relPretext})
					}
				}
				if len(targets) > 0 {
					slices.SortFunc(targets, func(a, b scoredTarget) int {
						return cmp.Compare(b.score, a.score)
					})
					// A cunning realm does not declare at once. It settles on its victim, prepares in
					// secret for a year or two (see envoys.go), and declares when ready. A realm with a
					// design in hand goes through with it only if the victim still looks worth attacking.
					pick := targets[0]
					proceed := true
					if d := nation.Design; d != nil {
						found := false
						for _, t := range targets {
							if t.id == d.TargetID {
								pick, found = t, true
							}
						}
						due := world.Year >= d.Since+d.ReadyIn
						switch {
						case !found:
							proceed = false
							if due {
								nation.Design = nil // the chance has passed
							}
						case !due:
							proceed = false
						default:
							nation.Design = nil
						}
					} else if rng.Float64() < float64(nation.Guile)/12.0 && canSpend(nation, 60.0) {
						trace("design", nid, pick.id)
						nation.Design = &WarDesign{TargetID: pick.id, Since: world.Year, ReadyIn: 1}
						if nation.Guile >= 7 && rng.Float64() < 0.5 {
							nation.Design.ReadyIn = 2
						}
						proceed = false
					}
					if proceed {
						trace("declare", nid, pick.id)
						targetID := pick.id
						isReligiousPretext := pick.religiousPretext
						world.RemoveTradePact(nid, targetID)
						for _, tid := range []string{nid, targetID} {
							if info, ok := world.Tributes[tid]; ok && (info.Overlord == nid || info.Overlord == targetID) {
								delete(world.Tributes, tid)
							}
						}
						pair := MakePair(nid, targetID)
						world.Wars = append(world.Wars, pair)
						world.SetRelation(nid, targetID, min(-40, world.Relations[nid][targetID]-60))
						newlyDeclared[pair] = true

						alreadyTroops := 0
						alreadyShips := 0
						for _, c := range world.Campaigns {
							if c.AttackerID == nid {
								alreadyTroops += c.TroopsCommitted
								alreadyShips += c.FleetCommitted
							}
						}
						alreadyTroops += world.TroopsOnRoadHome(nid)
						alreadyShips += world.FleetOnRoadHome(nid)
						availTroops := max(0, nation.StandingTroops-alreadyTroops)
						availShips := max(0, nation.Fleet-alreadyShips)
						route := world.CampaignRoute(nid, targetID, "conquer_border", "")
						_, _, byFrontier := world.FrontierRoute(nid, targetID)
						canStrikeNow := availTroops >= 2500 && nation.GrainStores > 30.0 && !(route.Route == "sea" && !canCarryInvasion(availShips))
						surpriseChance := 0.0
						if nation.Warlikeness >= 7 {
							surpriseChance = 0.25
						} else if nation.Warlikeness >= 5 {
							surpriseChance = 0.12
						}
						if canStrikeNow && rng.Float64() < surpriseChance {
							commit := int(float64(availTroops) * rng.Uniform(0.55, 0.78))
							fleetCommit := 0
							if route.Route == "sea" {
								commit, fleetCommit = loadShips(commit, availShips)
							}
							fleetCommit = min(fleetCommit, availShips)
							objective := rng.Pick([]string{"raid", "conquer_border"})
							if route.Route == "sea" && rng.Float64() < 0.5 {
								objective = "naval_raid"
							}
							terrain := route.Terrain
							if objective == "naval_raid" && world.Nations[targetID].IsCoastal {
								terrain = "coastal"
							}
							cmdName := PickCampaignCommander(world, nation)
							supMode := "depot"
							if nation.GrainStores < 22.0 {
								supMode = "forage"
							}
							cavCommit, chCommit := attachMountedToCampaign(world, nation, objective, commit, availTroops)
							camp := &Campaign{
								ID:                fmt.Sprintf("C%d", world.NextCampaignNum),
								AttackerID:        nid,
								DefenderID:        targetID,
								Objective:         objective,
								TroopsCommitted:   commit,
								CavalryCommitted:  cavCommit,
								ChariotsCommitted: chCommit,
								FleetCommitted:    fleetCommit,
								DistanceYears:     route.Distance,
								MarchYearsLeft:    max(0, route.Distance-1),
								Terrain:           terrain,
								Frontier:          byFrontier,
								GeneralName:       cmdName,
								SupplyLevel:       100.0,
								SupplyMode:        supMode,
								SurpriseAttack:    route.Distance <= 1, // an army a year on the road surprises no one
								TransitPath:       []string{nid, targetID},
							}
							world.NextCampaignNum++
							world.Campaigns = append(world.Campaigns, camp)
							newlyLaunched[pair] = true
							chronicleNotes = append(chronicleNotes, fmt.Sprintf(
								"SURPRISE ATTACK! %s broke the peace without warning and struck %s with %s troops under %s (%s)!",
								nation.Name, world.Nations[targetID].Name, FormatComma(commit), cmdName, FormatObjective(objective),
							))
						} else if isReligiousPretext {
							nation.Religion.PriesthoodSatisfaction = Clamp(nation.Religion.PriesthoodSatisfaction+8.0, 0.0, 100.0)
							chronicleNotes = append(chronicleNotes, fmt.Sprintf(
								"WAR DECLARED! At the urging of %s to spread %s and win new provinces, %s declared war upon %s!",
								nation.Religion.PriesthoodName, myRelSpec.ShortName, nation.Name, world.Nations[targetID].Name,
							))
						} else {
							chronicleNotes = append(chronicleNotes, fmt.Sprintf(
								"WAR DECLARED! %s declared war upon %s and began mustering its host!",
								nation.Name, world.Nations[targetID].Name,
							))
						}

						allyNotes := CallDefensiveAllies(world, nid, targetID)
						chronicleNotes = append(chronicleNotes, allyNotes...)
						for _, allyID := range world.AlliesOf(targetID) {
							newlyDeclared[MakePair(nid, allyID)] = true
						}
					}
				} else if d := nation.Design; d != nil && world.Year >= d.Since+d.ReadyIn {
					nation.Design = nil // nothing left worth attacking
				}
			}
		} else if d := nation.Design; d != nil && world.Year-d.Since >= 4 {
			nation.Design = nil // overtaken by events: at war elsewhere, or too weak to go through with it
		}

		// 3. Consider suing for peace BEFORE dispatching new campaigns (avoids same-turn dispatch+peace)
		for _, enemyID := range world.EnemiesOf(nid) {
			pair := MakePair(nid, enemyID)
			if newlyDeclared[pair] || newlyLaunched[pair] {
				continue
			}
			enemy := world.Nations[enemyID]

			// 3a. A realm beaten three times running by this enemy weighs its choices each year:
			// march again if it believes it can now win, sue for peace, or wait and keep drilling.
			// Its judgement is imperfect and its patience varies, so the outcome differs from year
			// to year and from realm to realm.
			if failed := nation.FailedAttacksOn(enemyID); failed >= ChastenedAfter {
				marching := false
				for _, c := range world.Campaigns {
					if c.AttackerID == nid && c.DefenderID == enemyID {
						marching = true
					}
				}
				strike := world.canLand(nid, enemyID, int(float64(world.HomeTroops(nid))*0.85), world.FleetAtHome(nid))
				thinksItCanWin := strike >= 2500 && BelievesReadyToAttack(world, nation, enemy, strike, rng)
				willReengage[[2]string{nid, enemyID}] = thinksItCanWin
				if !thinksItCanWin && !marching && world.Year >= nation.PeaceRefusedUntil[enemyID] && rng.Float64() < peaceChance(nation, failed) {
					if enemyID == world.PlayerID {
						offer := EnvoyProposal{
							Kind: "peace", FromID: nid,
							Title: "An offer of peace",
							Text: fmt.Sprintf("%s sues for peace. Its last %d attacks on us have failed. Peace would end the war under a four-year truce with all captives restored on both sides; if we refuse, hostilities continue until they can rebuild their host and try our borders anew.",
								nation.Name, failed),
							Accept: "Accept the peace",
							Refuse: "Refuse and fight on",
						}
						if askEnvoy(envoyPrompt, offer) {
							prisonerNote := concludePeace(world, enemy, nation)
							msg := fmt.Sprintf("PEACE TREATY: After %d failed attacks, %s sued for peace and %s accepted (4-yr truce).%s",
								failed, nation.ShortName, enemy.ShortName, prisonerNote)
							chronicleNotes = append(chronicleNotes, msg)
							continue
						}
						if nation.PeaceRefusedUntil == nil {
							nation.PeaceRefusedUntil = make(map[string]int)
						}
						nation.PeaceRefusedUntil[enemyID] = world.Year + rng.Range(2, 4)
						chronicleNotes = append(chronicleNotes, fmt.Sprintf(
							"%s sued for peace after %d failed attacks, though %s refused and the war continues.",
							nation.ShortName, failed, enemy.ShortName))
						continue
					}
					world.RemoveWar(nid, enemyID)
					world.SetTruce(nid, enemyID, 4)
					world.endCampaignsBetween(nid, enemyID, nil)
					world.ReturnAllPrisonersBetween(nid, enemyID)
					chronicleNotes = append(chronicleNotes, fmt.Sprintf(
						"PEACE TREATY: After %d failed attacks, %s sued for peace with %s; both agreed to lay down arms and return all prisoners (4-yr truce).",
						failed, nation.ShortName, enemy.ShortName))
					continue
				}
			}
			if enemyID == world.PlayerID {
				continue
			}
			exhausted := nation.Stability < 42.0 || nation.GrainStores < 20.0 || nation.StandingTroops < 2500 || nation.Greer.CollapseStage >= 3
			blockedDistant := false
			if _, _, near := world.FrontierRoute(nid, enemyID); !near && !IsDirectNeighbor(nid, enemyID) {
				candRoutes := FindTransitRoutes(nid, enemyID, canCarryInvasion(nation.Fleet))
				hasOpen := false
				for _, r := range candRoutes {
					okRoute := true
					for _, m := range r.TransitIDs {
						if m == world.PlayerID {
							okRoute = false
							break
						}
						if allowed, _ := EvaluateTransitPermission(world, nid, enemyID, m); !allowed {
							okRoute = false
							break
						}
					}
					if okRoute {
						hasOpen = true
						break
					}
				}
				blockedDistant = !hasOpen
			} else if !near && GetRouteInfo(nid, enemyID).NeedsSea {
				blockedDistant = !canCarryInvasion(nation.Fleet) && !canCarryInvasion(enemy.Fleet)
			}
			if (exhausted && rng.Float64() < 0.40) || (blockedDistant && rng.Float64() < 0.35) {
				world.RemoveWar(nid, enemyID)
				world.SetTruce(nid, enemyID, 4)
				world.endCampaignsBetween(nid, enemyID, nil)
				world.ReturnAllPrisonersBetween(nid, enemyID)
				reasonTxt := "Exhausted by strife"
				if blockedDistant && !exhausted {
					reasonTxt = "Unable to reach each other"
				}
				chronicleNotes = append(chronicleNotes, fmt.Sprintf(
					"PEACE TREATY: %s, %s and %s agreed to lay down arms and return all prisoners (4-yr truce).",
					reasonTxt, nation.ShortName, enemy.ShortName,
				))
			}
		}

		// 4. Launch campaigns against existing enemies if none active
		for _, enemyID := range world.EnemiesOf(nid) {
			if newlyDeclared[MakePair(nid, enemyID)] {
				continue
			}
			alreadyMarching := false
			alreadyTroops := 0
			alreadyShips := 0
			for _, c := range world.Campaigns {
				if c.AttackerID == nid {
					alreadyTroops += c.TroopsCommitted
					alreadyShips += c.FleetCommitted
					if c.DefenderID == enemyID {
						alreadyMarching = true
					}
				}
			}
			alreadyTroops += world.TroopsOnRoadHome(nid)
			alreadyShips += world.FleetOnRoadHome(nid)
			availTroops := max(0, nation.StandingTroops-alreadyTroops)
			if !alreadyMarching && availTroops >= 2500 && nation.GrainStores > 30.0 {
				if rng.Float64() >= 0.65 {
					continue
				}
				availShips := max(0, nation.Fleet-alreadyShips)
				commit := int(float64(availTroops) * rng.Uniform(0.55, 0.78))
				// A realm that has failed three times running against this enemy holds back until its
				// soldiers are nearly as well drilled and clearly outnumber the enemy's home army; then
				// it comes in strength.
				if nation.FailedAttacksOn(enemyID) >= ChastenedAfter {
					if !willReengage[[2]string{nid, enemyID}] {
						continue
					}
					commit = int(float64(availTroops) * 0.85)
				}

				effTargetID := enemyID
				var route RouteInfo
				var transitNotes []string
				frontier, _, byFrontier := world.FrontierRoute(nid, enemyID)
				if byFrontier {
					route = frontier // they hold land we can walk to: go there, not to their homeland
				} else if IsDirectNeighbor(nid, enemyID) {
					route = GetRouteInfo(nid, enemyID)
					if route.Route == "sea" && !canCarryInvasion(availShips) {
						continue
					}
				} else {
					var chosenRoute *RouteInfo
					effTargetID, chosenRoute, transitNotes = ResolveAITransit(world, nid, enemyID, commit, availShips, rng, transitPrompt)
					chronicleNotes = append(chronicleNotes, transitNotes...)
					if effTargetID == "" || chosenRoute == nil {
						continue
					}
					route = *chosenRoute
					if effTargetID != enemyID {
						dup := false
						for _, c := range world.Campaigns {
							if c.AttackerID == nid && c.DefenderID == effTargetID {
								dup = true
								break
							}
						}
						if dup {
							continue
						}
					}
				}

				needsSea := route.NeedsSea || route.Route == "sea"
				fleetCommit := 0
				if needsSea {
					commit, fleetCommit = loadShips(commit, availShips)
				}
				fleetCommit = min(fleetCommit, availShips)
				objective := rng.Pick([]string{"raid", "conquer_border", "conquer_border", "besiege_capital"})
				if byFrontier && !AimsAtFrontier(objective) {
					objective = "conquer_border"
				}
				cmdName := PickCampaignCommander(world, nation)
				pathNodes := slices.Clone(route.Path)
				if len(pathNodes) < 2 {
					pathNodes = []string{nid, effTargetID}
				}
				supMode := "depot"
				if nation.GrainStores < 22.0 {
					supMode = "forage"
				}
				cavCommit, chCommit := attachMountedToCampaign(world, nation, objective, commit, availTroops)
				camp := &Campaign{
					ID:                fmt.Sprintf("C%d", world.NextCampaignNum),
					AttackerID:        nid,
					DefenderID:        effTargetID,
					Objective:         objective,
					TroopsCommitted:   commit,
					CavalryCommitted:  cavCommit,
					ChariotsCommitted: chCommit,
					FleetCommitted:    fleetCommit,
					DistanceYears:     route.Distance,
					MarchYearsLeft:    max(0, route.Distance-1),
					Terrain:           route.Terrain,
					Frontier:          byFrontier,
					GeneralName:       cmdName,
					SupplyLevel:       100.0,
					SupplyMode:        supMode,
					TransitPath:       pathNodes,
				}
				world.NextCampaignNum++
				world.Campaigns = append(world.Campaigns, camp)
				newlyLaunched[MakePair(nid, effTargetID)] = true
				if len(transitNotes) == 0 {
					chronicleNotes = append(chronicleNotes, fmt.Sprintf(
						"%s dispatched %s troops under %s to %s against %s.",
						nation.ShortName, FormatComma(commit), cmdName, FormatObjective(objective), world.Nations[effTargetID].ShortName,
					))
				}
			}
		}
	}

	return chronicleNotes
}
