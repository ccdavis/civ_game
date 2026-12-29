package game

import (
	"strings"
	"testing"
)

func TestDepotVsForageUpkeepDisruptionAndSoilDamage(t *testing.T) {
	wDepot := mustNewWorld(t, "orestia", "roman", 201, 50)
	wForage := mustNewWorld(t, "orestia", "roman", 201, 50)

	for _, w := range []*WorldState{wDepot, wForage} {
		w.Wars = append(w.Wars, MakePair("orestia", "kratos"))
		w.Nations["orestia"].StandingTroops = 10000
		w.Nations["orestia"].GrainStores = 120.0
		w.Nations["orestia"].Treasury = 300.0
		w.Nations["kratos"].GrainStores = 80.0
		w.Campaigns = append(w.Campaigns, &Campaign{
			ID:              "C1",
			AttackerID:      "orestia",
			DefenderID:      "kratos",
			Objective:       "conquer_border",
			TroopsCommitted: 6000,
			DistanceYears:   1,
			Terrain:         "hills",
			GeneralName:     w.Nations["orestia"].General.Name,
			SupplyLevel:     100.0,
			SupplyMode:      "depot",
		})
	}

	ok, msg := SetCampaignSupplyMode(wForage, "C1", "forage")
	if !ok {
		t.Fatalf("SetCampaignSupplyMode(forage) failed: %s", msg)
	}
	if wForage.Campaigns[0].SupplyMode != "forage" {
		t.Fatalf("expected SupplyMode=forage, got %q", wForage.Campaigns[0].SupplyMode)
	}
	if okBad, _ := SetCampaignSupplyMode(wForage, "C1", "pillage"); okBad {
		t.Fatalf("invalid supply mode should fail")
	}

	// 1. Depot draws more grain & coin from home than Forage
	gbDepot := EstimateGrainBalance(wDepot.Nations["orestia"], wDepot, 1.0, 0.0)
	gbForage := EstimateGrainBalance(wForage.Nations["orestia"], wForage, 1.0, 0.0)
	if !(gbDepot.ArmyNeed > gbForage.ArmyNeed+5.0) {
		t.Fatalf("depot campaign should draw far more home grain than forage: depot=%.1f vs forage=%.1f",
			gbDepot.ArmyNeed, gbForage.ArmyNeed)
	}

	budDepot := EstimateArmyCoinBudget(wDepot.Nations["orestia"], wDepot)
	budForage := EstimateArmyCoinBudget(wForage.Nations["orestia"], wForage)
	if !(budForage > budDepot+15.0) {
		t.Fatalf("forage campaign should leave higher home coin budget than depot: forage=%.1f vs depot=%.1f",
			budForage, budDepot)
	}

	// RunAnnualEconomy confirms actual coin spend difference
	RunAnnualEconomy(wDepot.Nations["orestia"], wDepot, NewRNG(201), 1.0, "Normal")
	RunAnnualEconomy(wForage.Nations["orestia"], wForage, NewRNG(201), 1.0, "Normal")
	if !(wForage.Nations["orestia"].LastCoinNet > wDepot.Nations["orestia"].LastCoinNet+15.0) {
		t.Fatalf("forage should save home coin in RunAnnualEconomy: forage=%.1f vs depot=%.1f",
			wForage.Nations["orestia"].LastCoinNet, wDepot.Nations["orestia"].LastCoinNet)
	}

	// 2. Foraging inflicts extra war harvest disruption on defender
	disDepot, _ := computeWarDisruption(wDepot.Nations["kratos"], wDepot)
	disForage, _ := computeWarDisruption(wForage.Nations["kratos"], wForage)
	if !(disForage > disDepot+0.03) {
		t.Fatalf("foraging invader should inflict +0.035 extra harvest disruption on defender: forage=%.3f vs depot=%.3f",
			disForage, disDepot)
	}

	// 3. Seasonal supply update ravages defender soil & plunders grain under forage
	soilBefore := wForage.Nations["kratos"].Greer.SoilFertility
	grainBefore := wForage.Nations["kratos"].GrainStores
	wDepot.updateCampaignSupplies(NewRNG(202))
	wForage.updateCampaignSupplies(NewRNG(202))
	if !(wForage.Nations["kratos"].Greer.SoilFertility < soilBefore-1.0) {
		t.Fatalf("foraging should degrade enemy soil fertility: %.2f -> %.2f",
			soilBefore, wForage.Nations["kratos"].Greer.SoilFertility)
	}
	if !(wForage.Nations["kratos"].GrainStores < grainBefore-1.0) {
		t.Fatalf("foraging should plunder enemy grain stores: %.2f -> %.2f",
			grainBefore, wForage.Nations["kratos"].GrainStores)
	}
	if wDepot.Nations["kratos"].Greer.SoilFertility != soilBefore {
		t.Fatalf("depot supply should not pillage enemy soil: %.2f -> %.2f",
			soilBefore, wDepot.Nations["kratos"].Greer.SoilFertility)
	}

	// 4. Foraging slows conquest progress relative to depot
	wDepot.Campaigns[0].Progress = 0
	wForage.Campaigns[0].Progress = 0
	winRes := BattleResult{
		AttackerID:     "orestia",
		DefenderID:     "kratos",
		Terrain:        "hills",
		WinnerSide:     "attacker",
		AttackerLosses: 300,
		DefenderLosses: 800,
	}
	ApplyBattleAndCampaignOutcome(wDepot, wDepot.Campaigns[0], winRes, NewRNG(203))
	ApplyBattleAndCampaignOutcome(wForage, wForage.Campaigns[0], winRes, NewRNG(203))
	if !(wForage.Campaigns[0].Progress < wDepot.Campaigns[0].Progress-5.0) {
		t.Fatalf("foraging should slow conquest progress: forage=%.1f vs depot=%.1f",
			wForage.Campaigns[0].Progress, wDepot.Campaigns[0].Progress)
	}

	// 5. Legacy save Normalize defaults SupplyMode="depot" and SupplyLevel=100
	legacy := mustNewWorld(t, "orestia", "roman", 204, 50)
	legacy.Campaigns = append(legacy.Campaigns, &Campaign{
		ID: "C99", AttackerID: "orestia", DefenderID: "kratos", Objective: "raid", TroopsCommitted: 2000,
	})
	legacy.Normalize()
	if legacy.Campaigns[0].SupplyMode != "depot" || legacy.Campaigns[0].SupplyLevel != 100.0 {
		t.Fatalf("Normalize should default legacy campaign supply to depot/100, got %q/%.1f",
			legacy.Campaigns[0].SupplyMode, legacy.Campaigns[0].SupplyLevel)
	}
}

func TestOverlandSupplyStrainAndRoadRelief(t *testing.T) {
	wPoor := mustNewWorld(t, "orestia", "roman", 210, 50)
	wGood := mustNewWorld(t, "orestia", "roman", 210, 50)

	for _, w := range []*WorldState{wPoor, wGood} {
		w.Wars = append(w.Wars, MakePair("orestia", "solyma"))
		n := w.Nations["orestia"]
		n.StandingTroops = 14000
		n.GrainStores = 150.0
		n.Treasury = 300.0
		n.Tech.Civic = 0
		w.Campaigns = append(w.Campaigns, &Campaign{
			ID:              "C1",
			AttackerID:      "orestia",
			DefenderID:      "solyma",
			Objective:       "conquer_border",
			TroopsCommitted: 12000,
			DistanceYears:   2,
			MarchYearsLeft:  1,
			Terrain:         "pass",
			GeneralName:     n.General.Name,
			SupplyLevel:     100.0,
			SupplyMode:      "depot",
		})
	}

	pPoor := wPoor.Nations["orestia"]
	pPoor.Greer.Roads = 2.0
	pPoor.Greer.Capital = 12.0 + pPoor.Greer.Roads + pPoor.Greer.Canals + pPoor.Greer.Aqueducts + pPoor.Greer.Harbors

	pGood := wGood.Nations["orestia"]
	pGood.Greer.Roads = 26.0
	pGood.Tech.Civic = 2
	pGood.Greer.Capital = 12.0 + pGood.Greer.Roads + pGood.Greer.Canals + pGood.Greer.Aqueducts + pGood.Greer.Harbors

	wPoor.updateCampaignSupplies(NewRNG(210))
	wGood.updateCampaignSupplies(NewRNG(210))

	if !(wPoor.Campaigns[0].SupplyLevel < 75.0) {
		t.Fatalf("large army in distant pass with poor roads should suffer heavy supply drop, got %.1f",
			wPoor.Campaigns[0].SupplyLevel)
	}
	if !(wGood.Campaigns[0].SupplyLevel > wPoor.Campaigns[0].SupplyLevel+10.0) {
		t.Fatalf("strong paved roads & civic tech should relieve overland supply strain: good=%.1f vs poor=%.1f",
			wGood.Campaigns[0].SupplyLevel, wPoor.Campaigns[0].SupplyLevel)
	}

	// CampaignCounsel warns about poor roads / pass strain
	counsel := CampaignCounsel(wPoor, "solyma", "conquer_border", "ardasha", 12000, 0, false)
	if !strings.Contains(strings.ToLower(counsel.Text), "supplied") {
		t.Fatalf("expected CampaignCounsel logistics warning for huge distant army on poor roads, got: %s", counsel.Text)
	}
}

func TestOverseasSupplyCollapseSicknessDesertionAndBattlePenalty(t *testing.T) {
	// 1. Overseas interdiction collapses supply and triggers starvation desertion
	w := mustNewWorld(t, "orestia", "roman", 220, 50)
	w.Wars = append(w.Wars, MakePair("orestia", "thalassos"))
	atk := w.Nations["orestia"]
	dfn := w.Nations["thalassos"]
	atk.StandingTroops = 6000
	atk.Fleet = 4
	atk.GrainStores = 2.0 // short at home too
	atk.Treasury = 10.0
	dfn.Fleet = 45 // overwhelming naval superiority

	camp := &Campaign{
		ID:              "C1",
		AttackerID:      "orestia",
		DefenderID:      "thalassos",
		Objective:       "conquer_border",
		TroopsCommitted: 5000,
		FleetCommitted:  4,
		DistanceYears:   1,
		Terrain:         "coastal",
		GeneralName:     atk.General.Name,
		SupplyLevel:     45.0,
		SupplyMode:      "depot",
	}
	w.Campaigns = append(w.Campaigns, camp)

	troopsBefore := camp.TroopsCommitted
	pNotes, _ := w.updateCampaignSupplies(NewRNG(220))
	if !(camp.SupplyLevel < 36.0) {
		t.Fatalf("interdicted overseas campaign with thin home stores should fall into starvation (<36), got %.1f", camp.SupplyLevel)
	}
	if !(camp.TroopsCommitted < troopsBefore) {
		t.Fatalf("starvation (<36 supply) should cause desertion: before=%d after=%d", troopsBefore, camp.TroopsCommitted)
	}
	if !strings.Contains(strings.Join(pNotes, "\n"), "SHORTAGE IN CAMP") {
		t.Fatalf("expected SHORTAGE IN CAMP player note on desertion, got: %v", pNotes)
	}

	// 2. Hungry camps sicken far faster in campaignSickness
	deadFed, deadStarv := 0, 0
	for seed := int64(1); seed <= 40; seed++ {
		wFed := mustNewWorld(t, "orestia", "roman", seed, 50)
		wStrv := mustNewWorld(t, "orestia", "roman", seed, 50)
		for _, ww := range []*WorldState{wFed, wStrv} {
			ww.Wars = append(ww.Wars, MakePair("orestia", "kratos"))
			ww.Nations["orestia"].StandingTroops = 6000
			ww.Campaigns = append(ww.Campaigns, &Campaign{
				ID: "C1", AttackerID: "orestia", DefenderID: "kratos",
				Objective: "conquer_border", TroopsCommitted: 6000, Terrain: "hills",
				SupplyLevel: 100.0, SupplyMode: "depot",
			})
		}
		wStrv.Campaigns[0].SupplyLevel = 25.0
		wFed.campaignSickness()
		wStrv.campaignSickness()
		deadFed += wFed.Campaigns[0].DeadOfSickness
		deadStarv += wStrv.Campaigns[0].DeadOfSickness
	}
	if !(deadStarv > int(float64(deadFed)*1.45)) {
		t.Fatalf("starving camps should lose far more men to sickness: starving=%d vs well-fed=%d", deadStarv, deadFed)
	}

	// 3. Low supply lowers battle effectiveness and appears in modifiers summary
	fedWins, starvWins := 0, 0
	sawSupplySummary := false
	for seed := int64(1); seed <= 40; seed++ {
		wB := mustNewWorld(t, "orestia", "roman", seed, 50)
		wB.Nations["orestia"].ArmyTraining = 75
		wB.Nations["kratos"].ArmyTraining = 70
		wB.Nations["kratos"].Fortifications = 10

		evFed := BattleEvent{
			AttackerID: "orestia", DefenderID: "kratos", Terrain: "plain",
			AttackerTroops: 6500, DefenderTroops: 5000,
			AttackerSupply: 100.0, DefenderSupply: 100.0,
		}
		evStarv := evFed
		evStarv.AttackerSupply = 22.0

		resFed := ResolveBattle(wB, evFed, NewRNG(seed), false, nil, nil)
		resStarv := ResolveBattle(wB, evStarv, NewRNG(seed), false, nil, nil)
		if resFed.WinnerSide == "attacker" {
			fedWins++
		}
		if resStarv.WinnerSide == "attacker" {
			starvWins++
		}
		if strings.Contains(resStarv.ModifiersSummary, "Supply:") {
			sawSupplySummary = true
		}
	}
	if !sawSupplySummary {
		t.Fatalf("expected Supply in ModifiersSummary when supply < 80")
	}
	if !(fedWins > starvWins+5) {
		t.Fatalf("well-supplied attacker should win markedly more often than starving attacker: fed=%d vs starving=%d", fedWins, starvWins)
	}
}

func TestSiegeHungerLandlockedVsCoastalSeaLifeline(t *testing.T) {
	// 1. Landlocked / unescorted low-grain capital suffers siege hunger & accelerated siege progress
	wLand := mustNewWorld(t, "orestia", "roman", 230, 50)
	wLand.Wars = append(wLand.Wars, MakePair("orestia", "kratos"))
	wLand.Nations["kratos"].IsCoastal = false
	wLand.Nations["kratos"].GrainStores = 6.0
	campLand := &Campaign{
		ID:              "C1",
		AttackerID:      "orestia",
		DefenderID:      "kratos",
		Objective:       "besiege_capital",
		TroopsCommitted: 6000,
		DistanceYears:   1,
		Terrain:         "hills",
		Progress:        40.0,
		SupplyLevel:     90.0,
		SupplyMode:      "depot",
	}
	wLand.Campaigns = append(wLand.Campaigns, campLand)
	pairLand := buildSingleCampaignBattlePair(wLand, campLand)
	if !(pairLand.Event.DefenderSupply < 55.0) {
		t.Fatalf("landlocked starving capital under siege should have low DefenderSupply (<55), got %.1f",
			pairLand.Event.DefenderSupply)
	}

	// 2. Coastal capital with superior home fleet retains sea lifeline (DefenderSupply = 82)
	wSea := mustNewWorld(t, "orestia", "roman", 230, 50)
	wSea.Wars = append(wSea.Wars, MakePair("orestia", "thalassos"))
	wSea.Nations["thalassos"].GrainStores = 6.0
	wSea.Nations["thalassos"].Fleet = 35
	campSea := &Campaign{
		ID:              "C2",
		AttackerID:      "orestia",
		DefenderID:      "thalassos",
		Objective:       "besiege_capital",
		TroopsCommitted: 6000,
		FleetCommitted:  10,
		DistanceYears:   1,
		Terrain:         "coastal",
		Progress:        40.0,
		SupplyLevel:     90.0,
		SupplyMode:      "depot",
	}
	wSea.Campaigns = append(wSea.Campaigns, campSea)
	pairSea := buildSingleCampaignBattlePair(wSea, campSea)
	if pairSea.Event.DefenderSupply != 82.0 {
		t.Fatalf("coastal besieged capital with naval superiority should keep sea lifeline (82.0), got %.1f",
			pairSea.Event.DefenderSupply)
	}

	// If attacker blockades the coastal port with overwhelming fleet, sea lifeline breaks!
	campSea.FleetCommitted = 80
	wSea.Nations["orestia"].Fleet = 80
	pairBlockaded := buildSingleCampaignBattlePair(wSea, campSea)
	if !(pairBlockaded.Event.DefenderSupply < 55.0) {
		t.Fatalf("blockaded coastal capital with low granaries should suffer siege hunger (<55), got %.1f",
			pairBlockaded.Event.DefenderSupply)
	}

	// 3. Besieged starving capital without sea lifeline gives +12 progress gain on attacker win
	wLand.Nations["kratos"].Provinces = 3 // prevent instant conquest so we can inspect progress
	campLand.Progress = 20.0
	winRes := BattleResult{
		AttackerID: "orestia", DefenderID: "kratos", Terrain: "siege",
		WinnerSide: "attacker", AttackerLosses: 200, DefenderLosses: 500,
	}
	notes := ApplyBattleAndCampaignOutcome(wLand, campLand, winRes, NewRNG(231))
	// Normal base gain is 48 -> 20 + 48 = 68; with +12 siege hunger -> 80!
	if campLand.Progress != 80.0 {
		t.Fatalf("expected siege hunger bonus (+12) to bring progress from 20 to 80, got %.1f (notes=%v)",
			campLand.Progress, notes)
	}
}

func TestNavalBlockadeFisheriesTradeGrainPricePrizeCoinAndAIResponse(t *testing.T) {
	wPeace := mustNewWorld(t, "thalassos", "athenian", 240, 50)
	wBlock := mustNewWorld(t, "thalassos", "athenian", 240, 50)

	for _, w := range []*WorldState{wPeace, wBlock} {
		w.TradePacts = []NationPair{MakePair("thalassos", "orestia"), MakePair("thalassos", "solyma")}
		w.Nations["thalassos"].Fleet = 4
		w.Nations["qart_melqart"].Fleet = 45
	}
	wBlock.Wars = append(wBlock.Wars, MakePair("thalassos", "qart_melqart"))

	sevPeace, bPeace := NavalBlockadeSeverity(wPeace.Nations["thalassos"], wPeace)
	if sevPeace != 0 || bPeace != "" {
		t.Fatalf("peacetime blockade should be 0, got %.3f/%q", sevPeace, bPeace)
	}

	sev, blockader := NavalBlockadeSeverity(wBlock.Nations["thalassos"], wBlock)
	if blockader != "qart_melqart" || !(sev >= 0.55) {
		t.Fatalf("expected severe island blockade (>=0.55) by qart_melqart, got sev=%.3f by %q", sev, blockader)
	}

	// 1. Fisheries and island trade grain cut sharply
	gbPeace := EstimateGrainBalance(wPeace.Nations["thalassos"], wPeace, 1.0, 0.0)
	gbBlock := EstimateGrainBalance(wBlock.Nations["thalassos"], wBlock, 1.0, 0.0)
	if !(gbBlock.Fisheries < gbPeace.Fisheries*0.55) {
		t.Fatalf("blockade should slash coastal fisheries: blocked=%.1f vs peace=%.1f", gbBlock.Fisheries, gbPeace.Fisheries)
	}
	if !(gbBlock.TradePactsGrain < gbPeace.TradePactsGrain*0.45) {
		t.Fatalf("island blockade should slash maritime trade grain: blocked=%.1f vs peace=%.1f",
			gbBlock.TradePactsGrain, gbPeace.TradePactsGrain)
	}

	// 2. GrainPrice rises by blockade-running surcharge & BuyGrain caps tight island blockade to 25k
	pricePeace := GrainPrice(wPeace.Nations["thalassos"], wPeace)
	priceBlock := GrainPrice(wBlock.Nations["thalassos"], wBlock)
	if !(priceBlock > pricePeace*1.50) {
		t.Fatalf("blockade should raise GrainPrice markedly: blocked=%.2f vs peace=%.2f", priceBlock, pricePeace)
	}
	wBlock.Nations["thalassos"].Treasury = 500.0
	wBlock.Nations["thalassos"].GrainStores = 20.0
	if okBig, msgBig := BuyGrain(wBlock.Nations["thalassos"], wBlock, 40.0); okBig {
		t.Fatalf("tight island blockade (>=55%%) should refuse >25k grain shipment, got ok=true (%s)", msgBig)
	}
	if okSmall, msgSmall := BuyGrain(wBlock.Nations["thalassos"], wBlock, 20.0); !okSmall {
		t.Fatalf("blockade-runners should allow <=25k grain shipment once per year, got err: %s", msgSmall)
	}
	if okSecond, _ := BuyGrain(wBlock.Nations["thalassos"], wBlock, 10.0); okSecond {
		t.Fatalf("tight island blockade should allow only one blockade-running grain purchase per year")
	}

	// 3. RunAnnualEconomy awards captured merchant prize coin to blockader and emits blockade note
	blockaderTreasBefore := wBlock.Nations["qart_melqart"].Treasury
	econNotes := RunAnnualEconomy(wBlock.Nations["thalassos"], wBlock, NewRNG(240), 1.0, "Normal")
	if !(wBlock.Nations["qart_melqart"].Treasury > blockaderTreasBefore+5.0) {
		t.Fatalf("blockader should receive prize coin from interdicted maritime trade: %.1f -> %.1f",
			blockaderTreasBefore, wBlock.Nations["qart_melqart"].Treasury)
	}
	if !strings.Contains(strings.Join(econNotes, "\n"), "NAVAL BLOCKADE") {
		t.Fatalf("expected NAVAL BLOCKADE note in RunAnnualEconomy, got: %v", econNotes)
	}

	// 4. AI coastal realm under blockade builds warships even if doc.Naval < 1.2, and switches campaign to forage when grain < 22
	wAI := mustNewWorld(t, "kratos", "spartan", 241, 50)
	wAI.Wars = append(wAI.Wars, MakePair("orestia", "thalassos"))
	orestia := wAI.Nations["orestia"] // coastal, roman doctrine (Naval < 1.2)
	orestia.Fleet = 2
	orestia.Treasury = 200.0
	orestia.Greer.Forests = 70.0
	orestia.GrainStores = 15.0
	wAI.Nations["thalassos"].Fleet = 40
	wAI.Campaigns = append(wAI.Campaigns, &Campaign{
		ID: "C5", AttackerID: "orestia", DefenderID: "kratos",
		Objective: "raid", TroopsCommitted: 3000, Terrain: "hills",
		SupplyLevel: 100.0, SupplyMode: "depot",
	})
	fleetBefore := orestia.Fleet
	RunAIDomesticPolicy(orestia, wAI, NewRNG(241))
	if !(orestia.Fleet > fleetBefore) {
		t.Fatalf("AI coastal realm under blockade should build warships even with Naval<1.2: %d -> %d",
			fleetBefore, orestia.Fleet)
	}
	if wAI.Campaigns[0].SupplyMode != "forage" {
		t.Fatalf("AI with GrainStores<22 should switch active campaign to forage, got %q", wAI.Campaigns[0].SupplyMode)
	}
}

func TestBreakNavalBlockadeSortieAndReliefInfo(t *testing.T) {
	w := mustNewWorld(t, "solyma", "macedonian", 301, 50)
	w.Wars = append(w.Wars, MakePair("solyma", "ardasha"))
	s := w.Nations["solyma"]
	a := w.Nations["ardasha"]
	s.Fleet = 2
	a.Fleet = 22

	info := GetNavalBlockadeInfo(s, w)
	if info.BlockaderID != "ardasha" || info.Severity < 0.15 || info.ShipsNeededToLift <= 0 || info.SortieOdds != "too_few" {
		t.Fatalf("expected active blockade with ships needed and too_few odds, got %+v", info)
	}
	if ok, msg := BreakNavalBlockade(s, w); ok || !strings.Contains(msg, "At least 4 warships") {
		t.Fatalf("sortie with <4 ships should refuse cleanly, got ok=%v msg=%q", ok, msg)
	}

	// With a credible home fleet and harbor defenses, sallying out can break or loosen the blockade
	s.Fleet = 15
	s.Greer.Harbors = 22.0
	a.Fleet = 36
	info2 := GetNavalBlockadeInfo(s, w)
	if info2.Severity < 0.15 {
		t.Fatalf("expected blockade to still be active before sortie, got %+v", info2)
	}
	ok, msg := BreakNavalBlockade(s, w)
	if !ok {
		t.Fatalf("expected strong harbor sortie to break or loosen blockade, got ok=false msg=%q", msg)
	}
	// Once-per-year guard
	if ok2, _ := BreakNavalBlockade(s, w); ok2 {
		t.Fatalf("second BreakNavalBlockade in the same year must be blocked")
	}
	sevAfter, _ := NavalBlockadeSeverity(s, w)
	if !(sevAfter < info2.Severity) {
		t.Fatalf("successful sortie must lower or eliminate blockade severity: %.3f -> %.3f (%s)", info2.Severity, sevAfter, msg)
	}
}
