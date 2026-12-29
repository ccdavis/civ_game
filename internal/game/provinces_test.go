package game

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"
)

func TestProvinceOwnershipInitializationTransferAndSVGShading(t *testing.T) {
	w := mustNewWorld(t, "orestia", "roman", 42, 50)

	// Verify all 31 provinces match initial nation counts
	counts := make(map[string]int)
	for _, p := range KalyriaProvinces {
		owner := w.ProvinceOwners[p.ID]
		if owner != p.InitialOwner {
			t.Fatalf("province %s owner=%q want %q", p.ID, owner, p.InitialOwner)
		}
		counts[owner]++
	}
	for nid, n := range w.Nations {
		if counts[nid] != n.Provinces {
			t.Fatalf("nation %s map province count %d != Nation.Provinces %d", nid, counts[nid], n.Provinces)
		}
	}

	// Transfer a border province from Ardasha to Orestia
	moved := w.TransferBorderProvince("orestia", "ardasha")
	if moved == "" {
		t.Fatalf("expected border province to transfer from ardasha to orestia")
	}
	w.Nations["orestia"].Provinces++
	w.Nations["ardasha"].Provinces--

	// Render SVG and verify valid XML + province polygons + country colors + transferred owner
	svg := RenderSVGMap(w)
	var root struct {
		XMLName xml.Name
	}
	if err := xml.Unmarshal([]byte(svg), &root); err != nil {
		t.Fatalf("RenderSVGMap produced invalid XML: %v", err)
	}
	if !strings.Contains(svg, `id="kalyria-provinces"`) || !strings.Contains(svg, `PROVINCE CONTROL`) {
		t.Fatalf("expected province shading group and legend in SVG")
	}
	if !strings.Contains(svg, `formerly Ardasha`) {
		t.Fatalf("expected conquered province tooltip to reflect transfer from Ardasha")
	}
	for _, nid := range NationOrder {
		col := GetNationMapColor(nid)
		if !strings.Contains(svg, col.Fill) {
			t.Fatalf("SVG missing country fill color %s for %s", col.Fill, nid)
		}
	}
	if !strings.Contains(svg, `data-province-kind="`) {
		t.Fatalf("expected data-province-kind attributes on province polygons in SVG")
	}
}

func TestProvinceKindsAndOngoingPortfolioEffects(t *testing.T) {
	validKinds := map[string]bool{
		"breadbasket": true,
		"timber":      true,
		"mining":      true,
		"steppe":      true,
		"port":        true,
		"fortress":    true,
	}
	if len(KalyriaProvinces) != 31 {
		t.Fatalf("expected 31 provinces, got %d", len(KalyriaProvinces))
	}
	for _, p := range KalyriaProvinces {
		if !validKinds[p.Kind] {
			t.Fatalf("province %s (%s) has invalid kind %q", p.ID, p.Name, p.Kind)
		}
		if lbl := ProvinceKindLabel(p.Kind); lbl == "" || lbl == "province" {
			t.Fatalf("province %s kind %q missing classical label, got %q", p.ID, p.Kind, lbl)
		}
	}

	// Verify starting nations stay well below MaxFastCavalry and steppe provinces shift cap by +180 each
	w := mustNewWorld(t, "orestia", "roman", 42, 50)
	for nid, n := range w.AllNations() {
		if maxCav := MaxFastCavalry(n, w); maxCav < n.FastCavalry {
			t.Fatalf("nation %s starting FastCavalry %d exceeds MaxFastCavalry %d", nid, n.FastCavalry, maxCav)
		}
	}
	or := w.Nations["orestia"]
	baseCavCap := MaxFastCavalry(or, w)
	w.ProvinceOwners["ard_north"] = "orestia" // steppe province (Provinces count unchanged so only Kind shifts)
	withExtraSteppe := MaxFastCavalry(or, w)
	if withExtraSteppe-baseCavCap != 180 {
		t.Fatalf("expected +180 MaxFastCavalry from an extra steppe province: base=%d after=%d", baseCavCap, withExtraSteppe)
	}
	w.ProvinceOwners["ard_north"] = "ardasha"

	// Timber provinces boost forest regeneration in wearResources
	wTimA := mustNewWorld(t, "veldria", "frontier", 42, 50)
	wTimB := mustNewWorld(t, "veldria", "frontier", 42, 50)
	wTimA.Nations["veldria"].Greer.Forests = 60.0
	wTimB.Nations["veldria"].Greer.Forests = 60.0
	// Remove Veldria's timber provinces in B
	wTimB.ProvinceOwners["vel_west"] = "orestia"
	wTimB.ProvinceOwners["vel_branford"] = "orestia"
	wearResources(wTimA.Nations["veldria"], wTimA, 0)
	wearResources(wTimB.Nations["veldria"], wTimB, 0)
	if !(wTimA.Nations["veldria"].Greer.Forests > wTimB.Nations["veldria"].Greer.Forests+0.5) {
		t.Fatalf("expected timber provinces to lift forest regeneration: withTimber=%.2f without=%.2f",
			wTimA.Nations["veldria"].Greer.Forests, wTimB.Nations["veldria"].Greer.Forests)
	}

	// Mining provinces boost coin budget & annual revenue
	wMine := mustNewWorld(t, "orestia", "roman", 42, 50)
	coinNoMine := EstimateArmyCoinBudget(wMine.Nations["orestia"], wMine)
	wMine.ProvinceOwners["vel_copper"] = "orestia" // mining
	coinWithMine := EstimateArmyCoinBudget(wMine.Nations["orestia"], wMine)
	if !(coinWithMine > coinNoMine+2.5) {
		t.Fatalf("expected mining province to lift EstimateArmyCoinBudget: before=%.2f after=%.2f", coinNoMine, coinWithMine)
	}

	// Port provinces boost fisheries grain and harbor trade coin
	wPort := mustNewWorld(t, "orestia", "roman", 42, 50)
	gbBase := EstimateGrainBalance(wPort.Nations["orestia"], wPort, 1.0, 0.0)
	coinPortBase := EstimateArmyCoinBudget(wPort.Nations["orestia"], wPort)
	wPort.ProvinceOwners["thal_sound"] = "orestia" // port
	gbPort := EstimateGrainBalance(wPort.Nations["orestia"], wPort, 1.0, 0.0)
	coinPortAfter := EstimateArmyCoinBudget(wPort.Nations["orestia"], wPort)
	if !(gbPort.Fisheries > gbBase.Fisheries+1.5) {
		t.Fatalf("expected port province to raise fisheries by +1.8k: before=%.2f after=%.2f", gbBase.Fisheries, gbPort.Fisheries)
	}
	if !(coinPortAfter > coinPortBase+2.5) {
		t.Fatalf("expected port province to raise harbor trade coin: before=%.2f after=%.2f", coinPortBase, coinPortAfter)
	}

	// Breadbasket provinces improve soil regeneration in RunAnnualEconomy
	wSoilA := mustNewWorld(t, "orestia", "roman", 42, 50)
	wSoilB := mustNewWorld(t, "orestia", "roman", 42, 50)
	wSoilA.Nations["orestia"].Greer.SoilFertility = 70.0
	wSoilB.Nations["orestia"].Greer.SoilFertility = 70.0
	wSoilB.ProvinceOwners["ore_north"] = "veldria"
	wSoilB.ProvinceOwners["ore_orestium"] = "veldria"
	wSoilB.ProvinceOwners["ore_halyx"] = "veldria"
	RunAnnualEconomy(wSoilA.Nations["orestia"], wSoilA, NewRNG(7), 1.0, "Normal")
	RunAnnualEconomy(wSoilB.Nations["orestia"], wSoilB, NewRNG(7), 1.0, "Normal")
	if !(wSoilA.Nations["orestia"].Greer.SoilFertility > wSoilB.Nations["orestia"].Greer.SoilFertility+0.5) {
		t.Fatalf("expected breadbasket provinces to lift soil regen: with=%.2f without=%.2f",
			wSoilA.Nations["orestia"].Greer.SoilFertility, wSoilB.Nations["orestia"].Greer.SoilFertility)
	}

	// Fortress provinces add defensive fortBonus in ResolveBattle
	wFortA := mustNewWorld(t, "orestia", "roman", 42, 50)
	wFortB := mustNewWorld(t, "orestia", "roman", 42, 50)
	wFortB.ProvinceOwners["kra_ironpass"] = "orestia"
	wFortB.ProvinceOwners["kra_lakedor"] = "orestia"
	ev := BattleEvent{
		AttackerID:     "orestia",
		DefenderID:     "kratos",
		Terrain:        "pass",
		AttackerTroops: 3000,
		DefenderTroops: 3000,
		Weather:        "Normal",
	}
	resWithForts := ResolveBattle(wFortA, ev, NewRNG(99), false, nil, nil)
	resNoForts := ResolveBattle(wFortB, ev, NewRNG(99), false, nil, nil)
	if resWithForts.ModifiersSummary == resNoForts.ModifiersSummary {
		t.Fatalf("expected fortress provinces to visibly change defensive fort bonus in ModifiersSummary: %q", resWithForts.ModifiersSummary)
	}
}

func TestConquestTransfersResourcesWorksAndShips(t *testing.T) {
	// 1. Conquering a mining province transfers MineReserves, UrbanFree, and Greer.Capital (with 25% war ruin)
	wMine := mustNewWorld(t, "ardasha", "persian", 42, 50)
	atk := wMine.Nations["ardasha"]
	dfn := wMine.Nations["veldria"]
	// Make vel_copper the only non-capital border province of Veldria adjacent to Ardasha
	wMine.ProvinceOwners["vel_twin"] = "orestia"
	wMine.ProvinceOwners["vel_west"] = "orestia"
	dfn.Provinces = 2
	atk.Greer.MineReserves = 60.0
	dfn.Greer.MineReserves = 100.0
	atkCapBefore := atk.Greer.Capital
	dfnCapBefore := dfn.Greer.Capital
	atkWasteBefore := atk.Greer.Waste
	atkUrbanBefore := atk.UrbanFree
	dfnUrbanBefore := dfn.UrbanFree

	wMine.Wars = append(wMine.Wars, MakePair("ardasha", "veldria"))
	camp := &Campaign{
		ID: "C1", AttackerID: "ardasha", DefenderID: "veldria",
		Objective: "conquer_border", TroopsCommitted: 4000, Progress: 50.0,
		Terrain: "hills", DistanceYears: 1, GeneralName: atk.General.Name,
	}
	wMine.Campaigns = append(wMine.Campaigns, camp)
	res := BattleResult{AttackerID: "ardasha", DefenderID: "veldria", WinnerSide: "attacker", Terrain: "hills"}
	notes := ApplyBattleAndCampaignOutcome(wMine, camp, res, NewRNG(12))

	if wMine.ProvinceOwners["vel_copper"] != "ardasha" {
		t.Fatalf("expected vel_copper to transfer to ardasha, owner=%q", wMine.ProvinceOwners["vel_copper"])
	}
	if !(atk.Greer.MineReserves > 70.0 && dfn.Greer.MineReserves < 90.0) {
		t.Fatalf("expected mining conquest to transfer MineReserves: atk=%.1f dfn=%.1f", atk.Greer.MineReserves, dfn.Greer.MineReserves)
	}
	if !(atk.Greer.Capital > atkCapBefore && dfn.Greer.Capital < dfnCapBefore && atk.Greer.Waste > atkWasteBefore) {
		t.Fatalf("expected provincial works transfer with war waste: atkCap %.1f->%.1f dfnCap %.1f->%.1f waste %.1f->%.1f",
			atkCapBefore, atk.Greer.Capital, dfnCapBefore, dfn.Greer.Capital, atkWasteBefore, atk.Greer.Waste)
	}
	if !(atk.UrbanFree > atkUrbanBefore && dfn.UrbanFree < dfnUrbanBefore) {
		t.Fatalf("expected urban folk transfer on conquest: atk %.2f->%.2f dfn %.2f->%.2f",
			atkUrbanBefore, atk.UrbanFree, dfnUrbanBefore, dfn.UrbanFree)
	}
	joined := strings.Join(notes, "\n")
	if !strings.Contains(joined, "Copper Hills (mining hills)") || !strings.Contains(joined, "ore seams") {
		t.Fatalf("expected conquest note to mention mining specialty and ore seams, got:\n%s", joined)
	}

	// 2. Conquering a timber province transfers Forests
	wTim := mustNewWorld(t, "orestia", "roman", 42, 50)
	atkT := wTim.Nations["orestia"]
	dfnT := wTim.Nations["veldria"]
	wTim.ProvinceOwners["vel_twin"] = "ardasha"
	wTim.ProvinceOwners["vel_copper"] = "ardasha"
	dfnT.Provinces = 2
	atkT.Greer.Forests = 50.0
	dfnT.Greer.Forests = 100.0
	wTim.Wars = append(wTim.Wars, MakePair("orestia", "veldria"))
	campT := &Campaign{
		ID: "C2", AttackerID: "orestia", DefenderID: "veldria",
		Objective: "conquer_border", TroopsCommitted: 4000, Progress: 50.0,
		Terrain: "river", DistanceYears: 1, GeneralName: atkT.General.Name,
	}
	wTim.Campaigns = append(wTim.Campaigns, campT)
	ApplyBattleAndCampaignOutcome(wTim, campT, BattleResult{AttackerID: "orestia", DefenderID: "veldria", WinnerSide: "attacker", Terrain: "river"}, NewRNG(13))
	if wTim.ProvinceOwners["vel_west"] != "orestia" {
		t.Fatalf("expected vel_west to transfer to orestia, owner=%q", wTim.ProvinceOwners["vel_west"])
	}
	if !(atkT.Greer.Forests > 60.0 && dfnT.Greer.Forests < 90.0) {
		t.Fatalf("expected timber conquest to transfer Forests: atk=%.1f dfn=%.1f", atkT.Greer.Forests, dfnT.Greer.Forests)
	}

	// 3. Conquering a port province adds Harbor works and captures moored warships
	wPort := mustNewWorld(t, "orestia", "roman", 42, 50)
	atkP := wPort.Nations["orestia"]
	dfnP := wPort.Nations["thalassos"]
	wPort.ProvinceOwners["thal_ostrakon"] = "veldria"
	wPort.ProvinceOwners["thal_lykos"] = "kratos"
	dfnP.Provinces = 2
	atkFleetBefore := atkP.Fleet
	dfnFleetBefore := dfnP.Fleet
	atkHarborsBefore := atkP.Greer.Harbors
	wPort.Wars = append(wPort.Wars, MakePair("orestia", "thalassos"))
	campP := &Campaign{
		ID: "C3", AttackerID: "orestia", DefenderID: "thalassos",
		Objective: "conquer_border", TroopsCommitted: 4000, Progress: 50.0,
		Terrain: "coastal", DistanceYears: 1, GeneralName: atkP.General.Name,
	}
	wPort.Campaigns = append(wPort.Campaigns, campP)
	notesP := ApplyBattleAndCampaignOutcome(wPort, campP, BattleResult{AttackerID: "orestia", DefenderID: "thalassos", WinnerSide: "attacker", Terrain: "coastal"}, NewRNG(14))
	if wPort.ProvinceOwners["thal_sound"] != "orestia" {
		t.Fatalf("expected thal_sound to transfer to orestia, owner=%q", wPort.ProvinceOwners["thal_sound"])
	}
	if !(atkP.Fleet > atkFleetBefore && dfnP.Fleet < dfnFleetBefore) {
		t.Fatalf("expected port conquest to capture moored ships: atk %d->%d dfn %d->%d",
			atkFleetBefore, atkP.Fleet, dfnFleetBefore, dfnP.Fleet)
	}
	if !(atkP.Greer.Harbors > atkHarborsBefore) {
		t.Fatalf("expected port conquest to add harbor works: %.2f->%.2f", atkHarborsBefore, atkP.Greer.Harbors)
	}
	if !strings.Contains(strings.Join(notesP, "\n"), "harbor coast") {
		t.Fatalf("expected port conquest note to mention harbor coast, got: %v", notesP)
	}
}

func TestConquestPopulationConservationSlavesAndProvShare(t *testing.T) {
	// 1. Conquering a border province from slave-heavy Kratos shifts Smallholders, UrbanFree, AND domestic Slaves
	//    with exact headcount conservation and realistic (<=12k) war captives.
	w := mustNewWorld(t, "orestia", "roman", 55, 50)
	atk := w.Nations["orestia"]
	dfn := w.Nations["kratos"] // 320k farmers, 140k urban, 780k helots across 4 provinces
	atk.Policy.CaptivePolicy = "hold_prisoners"
	// Give Kratos 5k foreign slaves so we verify foreign captive cohorts are NOT swept into domestic slave transfer
	dfn.Policy.CaptivePolicy = "enslave"
	w.CaptureCivilians("kratos", "solyma", 5.0)

	totalBefore := atk.TotalPopulation() + dfn.TotalPopulation()
	dfnSlavesBefore := dfn.Slaves
	atkSlavesBefore := atk.Slaves
	dfnSmallBefore := dfn.Smallholders
	atkSmallBefore := atk.Smallholders

	w.Wars = append(w.Wars, MakePair("orestia", "kratos"))
	camp := &Campaign{
		ID: "C10", AttackerID: "orestia", DefenderID: "kratos",
		Objective: "conquer_border", TroopsCommitted: 5000, Progress: 50.0,
		Terrain: "pass", DistanceYears: 1, GeneralName: atk.General.Name,
	}
	w.Campaigns = append(w.Campaigns, camp)
	ApplyBattleAndCampaignOutcome(w, camp, BattleResult{AttackerID: "orestia", DefenderID: "kratos", WinnerSide: "attacker", Terrain: "pass"}, NewRNG(55))

	// Domestic helots transferred proportionally (~21% of 780k ~= 165k)
	slavesTransferred := atk.Slaves - atkSlavesBefore
	if !(slavesTransferred > 100.0 && RoundTo(dfnSlavesBefore-dfn.Slaves, 2) == RoundTo(slavesTransferred, 2)) {
		t.Fatalf("expected domestic helots to shift accurately on border conquest: atk +%.1fk, dfn -%.1fk",
			slavesTransferred, dfnSlavesBefore-dfn.Slaves)
	}
	// War captives stay realistic (<= 12k) and total population + held civilian captives is conserved exactly
	civCaptives := w.GetCivilianCaptives("orestia", "kratos")
	if !(civCaptives > 0 && civCaptives <= 12.0) {
		t.Fatalf("expected realistic border-conquest war captives in (0, 12k], got %.2fk", civCaptives)
	}
	totalAfter := atk.TotalPopulation() + dfn.TotalPopulation() + civCaptives
	if math.Abs(totalAfter-totalBefore) > 0.02 {
		t.Fatalf("population not conserved on border conquest: before=%.3fk after+captives=%.3fk", totalBefore, totalAfter)
	}
	if !(atk.Smallholders > atkSmallBefore+40.0 && dfn.Smallholders < dfnSmallBefore-40.0) {
		t.Fatalf("expected farmers to shift accurately: atk %.1f->%.1f dfn %.1f->%.1f",
			atkSmallBefore, atk.Smallholders, dfnSmallBefore, dfn.Smallholders)
	}

	// 2. provShare scaling: losing 1 of 2 provinces shifts roughly twice the share of farmers as losing 1 of 4
	w2 := mustNewWorld(t, "orestia", "roman", 56, 50)
	w4 := mustNewWorld(t, "orestia", "roman", 56, 50)
	w2.Nations["kratos"].Provinces = 2
	w4.Nations["kratos"].Provinces = 4
	w2.Wars = append(w2.Wars, MakePair("orestia", "kratos"))
	w4.Wars = append(w4.Wars, MakePair("orestia", "kratos"))
	c2 := &Campaign{ID: "C2", AttackerID: "orestia", DefenderID: "kratos", Objective: "conquer_border", TroopsCommitted: 5000, Progress: 50.0, Terrain: "pass", DistanceYears: 1}
	c4 := &Campaign{ID: "C4", AttackerID: "orestia", DefenderID: "kratos", Objective: "conquer_border", TroopsCommitted: 5000, Progress: 50.0, Terrain: "pass", DistanceYears: 1}
	w2.Campaigns, w4.Campaigns = []*Campaign{c2}, []*Campaign{c4}
	f2Before, f4Before := w2.Nations["kratos"].Smallholders, w4.Nations["kratos"].Smallholders
	ApplyBattleAndCampaignOutcome(w2, c2, BattleResult{AttackerID: "orestia", DefenderID: "kratos", WinnerSide: "attacker", Terrain: "pass"}, NewRNG(56))
	ApplyBattleAndCampaignOutcome(w4, c4, BattleResult{AttackerID: "orestia", DefenderID: "kratos", WinnerSide: "attacker", Terrain: "pass"}, NewRNG(56))
	loss2 := f2Before - w2.Nations["kratos"].Smallholders
	loss4 := f4Before - w4.Nations["kratos"].Smallholders
	if !(loss2 > loss4*1.75) {
		t.Fatalf("losing 1 of 2 provinces should shift ~2x as many farmers as losing 1 of 4: loss2=%.1fk vs loss4=%.1fk", loss2, loss4)
	}

	// 3. ConquerRealm also annexes surviving capital public works (with war ruin)
	wFin := mustNewWorld(t, "orestia", "roman", 57, 50)
	atkF, dfnF := wFin.Nations["orestia"], wFin.Nations["kratos"]
	dfnF.Provinces = 1
	capBefore := atkF.Greer.Capital
	wasteBefore := atkF.Greer.Waste
	ConquerRealm(wFin, atkF, dfnF)
	if !(atkF.Greer.Capital > capBefore+5.0 && atkF.Greer.Waste > wasteBefore) {
		t.Fatalf("ConquerRealm should annex surviving capital works with war ruin: cap %.1f->%.1f waste %.1f->%.1f",
			capBefore, atkF.Greer.Capital, wasteBefore, atkF.Greer.Waste)
	}
}
