package game

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func checkWorldInvariants(t *testing.T, world *WorldState, ctx string) {
	t.Helper()
	for _, nid := range NationOrder {
		n := world.Nations[nid]
		if n == nil {
			t.Fatalf("%s: missing nation %s", ctx, nid)
		}
		floats := []struct {
			name string
			val  float64
		}{
			{"Treasury", n.Treasury},
			{"GrainStores", n.GrainStores},
			{"Smallholders", n.Smallholders},
			{"UrbanFree", n.UrbanFree},
			{"Slaves", n.Slaves},
			{"Stability", n.Stability},
			{"Prestige", n.Prestige},
			{"CoinPurity", n.CoinPurity},
			{"Greer.Capital", n.Greer.Capital},
			{"Greer.SoilFertility", n.Greer.SoilFertility},
			{"Greer.Forests", n.Greer.Forests},
			{"Greer.MineReserves", n.Greer.MineReserves},
			{"Greer.Roads", n.Greer.Roads},
			{"Greer.Canals", n.Greer.Canals},
			{"Greer.Aqueducts", n.Greer.Aqueducts},
			{"Greer.Harbors", n.Greer.Harbors},
			{"General.Loyalty", n.General.Loyalty},
			{"Deputy.Loyalty", n.Deputy.Loyalty},
		}
		for _, f := range floats {
			if math.IsNaN(f.val) || math.IsInf(f.val, 0) {
				t.Fatalf("%s: %s.%s is NaN/Inf (%v)", ctx, nid, f.name, f.val)
			}
		}
		if n.Treasury < -0.01 || n.GrainStores < -0.01 {
			t.Fatalf("%s: %s negative treasury/grain: %.2f / %.2f", ctx, nid, n.Treasury, n.GrainStores)
		}
		if n.Smallholders < -0.01 || n.UrbanFree < -0.01 || n.Slaves < -0.01 {
			t.Fatalf("%s: %s negative population: %.2f / %.2f / %.2f", ctx, nid, n.Smallholders, n.UrbanFree, n.Slaves)
		}
		if n.StandingTroops < 0 || n.FastCavalry < 0 || n.Chariots < 0 || n.Fleet < 0 {
			t.Fatalf("%s: %s negative forces: troops=%d cav=%d ch=%d fleet=%d", ctx, nid, n.StandingTroops, n.FastCavalry, n.Chariots, n.Fleet)
		}
		if n.Greer.Roads < -0.01 || n.Greer.Canals < -0.01 || n.Greer.Aqueducts < -0.01 || n.Greer.Harbors < -0.01 {
			t.Fatalf("%s: %s negative works: R=%.2f C=%.2f A=%.2f H=%.2f",
				ctx, nid, n.Greer.Roads, n.Greer.Canals, n.Greer.Aqueducts, n.Greer.Harbors)
		}
		worksSum := 12.0 + n.Greer.Roads + n.Greer.Canals + n.Greer.Aqueducts + n.Greer.Harbors
		if math.Abs(worksSum-n.Greer.Capital) > 0.05 {
			t.Fatalf("%s: %s SyncWorks drift: 12+works=%.2f != Capital=%.2f (R=%.2f C=%.2f A=%.2f H=%.2f)",
				ctx, nid, worksSum, n.Greer.Capital, n.Greer.Roads, n.Greer.Canals, n.Greer.Aqueducts, n.Greer.Harbors)
		}
		if n.Alive {
			cohortSum := 0
			for _, c := range n.TroopCohorts {
				if c.Count < 0 {
					t.Fatalf("%s: %s negative cohort count %d", ctx, nid, c.Count)
				}
				cohortSum += c.Count
			}
			if cohortSum != n.StandingTroops {
				t.Fatalf("%s: %s cohort sum %d != StandingTroops %d", ctx, nid, cohortSum, n.StandingTroops)
			}
			held := len(world.ProvincesControlledBy(nid))
			if held != n.Provinces {
				t.Fatalf("%s: %s province map count %d != n.Provinces %d", ctx, nid, held, n.Provinces)
			}
		}
	}
}

func TestYear1BalanceAudit(t *testing.T) {
	world := mustNewWorld(t, "orestia", "", 42, 50)
	checkWorldInvariants(t, world, "Year 1 init")

	var sb strings.Builder
	sb.WriteString("\nYear 1 Balance Table (All 7 Realms):\n")
	sb.WriteString(fmt.Sprintf("%-13s | %6s %6s %6s | %6s %6s %6s | %7s/%-7s | %5s | %4s/%-4s | %2s/%-3s | Stage\n",
		"Nation", "Prod", "Maint", "Surp", "Harv", "Need", "GrNet", "Troops", "Sustain", "AqCov", "Cav", "MaxC", "Ch", "MxC"))
	sb.WriteString(strings.Repeat("-", 105) + "\n")

	for _, nid := range NationOrder {
		n := world.Nations[nid]
		bd := EstimateGreerBreakdown(n, world, 1.0, 0.0)
		gb := EstimateGrainBalance(n, world, 1.0, 0.0)
		sust := n.SustainableTroops(world)
		aqCov := AqueductCoverage(n)
		maxCav := MaxFastCavalry(n, world)
		maxCh := MaxChariots(n)

		sb.WriteString(fmt.Sprintf("%-13s | %6.2f %6.2f %+6.2f | %6.1f %6.1f %+6.1f | %7d/%-7d | %4.0f%% | %4d/%-4d | %2d/%-3d | %d\n",
			n.ShortName, bd.Production, bd.Maintenance, bd.Surplus,
			gb.Harvest, gb.TotalNeed, gb.Net,
			n.StandingTroops, sust, aqCov*100,
			n.FastCavalry, maxCav, n.Chariots, maxCh, n.Greer.CollapseStage))

		if n.Greer.CollapseStage != 0 {
			t.Errorf("%s starts at CollapseStage %d, want 0", nid, n.Greer.CollapseStage)
		}
		if bd.Surplus < 0.5 {
			t.Errorf("%s Year-1 Greer surplus is %.2f (< 0.5): Prod=%.2f Maint=%.2f (Mil=%.2f)",
				nid, bd.Surplus, bd.Production, bd.Maintenance, bd.MaintMilitary)
		}
		if n.GrainStores+gb.Net < 15.0 {
			t.Errorf("%s faces Year-1 famine risk: stores=%.1f net=%.1f", nid, n.GrainStores, gb.Net)
		}
		if gb.Net < -15.0 {
			t.Errorf("%s has severe Year-1 grain deficit: net=%.1f (harv=%.1f trade=%.1f need=%.1f)",
				nid, gb.Net, gb.Harvest, gb.TradeInflow, gb.TotalNeed)
		}
		if n.FastCavalry > maxCav {
			t.Errorf("%s starting FastCavalry %d exceeds MaxFastCavalry %d", nid, n.FastCavalry, maxCav)
		}
		if n.Chariots > maxCh {
			t.Errorf("%s starting Chariots %d exceeds MaxChariots %d", nid, n.Chariots, maxCh)
		}
	}
	t.Log(sb.String())
}

func TestFiftyYearMultiSeedBalance(t *testing.T) {
	seeds := []int64{101, 202, 303, 404, 505, 606, 707, 808, 909, 1010}
	totalAliveAt50 := 0
	totalWarsSeen := 0
	totalBattles := 0
	totalProvinceFlips := 0
	totalMountedLossBattles := 0
	totalPoliticsEvents := 0
	totalLogisticsEvents := 0
	totalCrisisRealms := 0
	totalWorksChanges := 0

	for i, seed := range seeds {
		playerID := NationOrder[i%len(NationOrder)]
		world := mustNewWorld(t, playerID, "", seed, 55)

		warsSeen := make(map[NationPair]bool)
		crisisRealms := make(map[string]bool)
		provinceFlips := 0
		battles := 0
		mountedLossBattles := 0
		politicsEvents := 0
		logisticsEvents := 0

		initCap := make(map[string]float64, len(NationOrder))
		for _, nid := range NationOrder {
			initCap[nid] = world.Nations[nid].Greer.Capital
		}
		prevOwners := make(map[string]string, len(KalyriaProvinces))
		for _, p := range KalyriaProvinces {
			prevOwners[p.ID] = world.ProvinceOwners[p.ID]
		}

		for yr := 1; yr <= 50; yr++ {
			if world.GameOver {
				break
			}
			// Give the player realm basic AI domestic stewardship so it isn't AFK-annexed early,
			// allowing all 7 realms to run a full 50-year chronicle.
			pNation := world.Nations[playerID]
			if pNation != nil && pNation.Alive && pNation.RulerLocation == "capital" {
				RunAIDomesticPolicy(pNation, world, NewRNG(seed*31+int64(yr)*97))
			}
			summary := SimulateYear(world, SimulateOptions{
				MilitiaPrompt: func(ev BattleEvent, camp *Campaign, cap MilitiaCapability) int {
					return ShouldAIRaiseMilitia(world, world.Nations[playerID], camp, ev)
				},
			})
			checkWorldInvariants(t, world, fmt.Sprintf("seed=%d yr=%d", seed, yr))

			for _, p := range KalyriaProvinces {
				if cur := world.ProvinceOwners[p.ID]; cur != prevOwners[p.ID] {
					provinceFlips++
					prevOwners[p.ID] = cur
				}
			}
			for _, nid := range NationOrder {
				if world.Nations[nid].Greer.CollapseStage >= 2 {
					crisisRealms[nid] = true
				}
			}
			for _, wp := range world.Wars {
				warsSeen[wp] = true
			}
			battles += len(summary.BattleResults)
			for _, br := range summary.BattleResults {
				if br.AttackerCavalryLosses > 0 || br.DefenderCavalryLosses > 0 || br.AttackerChariotLosses > 0 || br.DefenderChariotLosses > 0 {
					mountedLossBattles++
				}
			}
			allNotes := make([]string, 0, len(summary.PlayerNotes)+len(summary.WorldNews)+len(summary.BattleNotes))
			allNotes = append(allNotes, summary.PlayerNotes...)
			allNotes = append(allNotes, summary.WorldNews...)
			allNotes = append(allNotes, summary.BattleNotes...)
			for _, note := range allNotes {
				lower := strings.ToLower(note)
				if strings.Contains(lower, "mutiny") || strings.Contains(lower, "veteran") || strings.Contains(lower, "coup") || strings.Contains(lower, "intrigue") || strings.Contains(lower, "succession") || strings.Contains(lower, "general fallen") {
					politicsEvents++
				}
				if strings.Contains(lower, "blockade") || strings.Contains(lower, "forag") || strings.Contains(lower, "supply") || strings.Contains(lower, "starv") {
					logisticsEvents++
				}
			}
		}

		alive := 0
		worksChanged := 0
		for _, nid := range NationOrder {
			n := world.Nations[nid]
			if n.Alive {
				alive++
			}
			if math.Abs(n.Greer.Capital-initCap[nid]) >= 1.0 {
				worksChanged++
			}
		}
		totalAliveAt50 += alive
		totalWarsSeen += len(warsSeen)
		totalBattles += battles
		totalProvinceFlips += provinceFlips
		totalMountedLossBattles += mountedLossBattles
		totalPoliticsEvents += politicsEvents
		totalLogisticsEvents += logisticsEvents
		totalCrisisRealms += len(crisisRealms)
		totalWorksChanges += worksChanged

		t.Logf("seed=%4d player=%-12s endYr=%2d alive=%d/7 wars=%2d battles=%2d mntLoss=%2d provFlips=%2d crises=%d politics=%2d logistics=%2d worksChg=%d",
			seed, playerID, world.Year, alive, len(warsSeen), battles, mountedLossBattles, provinceFlips, len(crisisRealms), politicsEvents, logisticsEvents, worksChanged)
	}

	avgAlive := float64(totalAliveAt50) / float64(len(seeds))
	t.Logf("10-Seed 50-Year Summary: avgAlive=%.2f/7 totalWars=%d totalBattles=%d mountedActionBattles=%d provinceFlips=%d crisisRealms=%d politicsEvents=%d logisticsEvents=%d worksChanged=%d",
		avgAlive, totalWarsSeen, totalBattles, totalMountedLossBattles, totalProvinceFlips, totalCrisisRealms, totalPoliticsEvents, totalLogisticsEvents, totalWorksChanges)

	if avgAlive < 4.0 {
		t.Errorf("universal collapse risk: average survivors %.2f/7 < 4.0 across %d seeds", avgAlive, len(seeds))
	}
	if totalWarsSeen < len(seeds) {
		t.Errorf("world too stagnant: only %d wars across %d seeds", totalWarsSeen, len(seeds))
	}
	if totalBattles == 0 || totalMountedLossBattles == 0 {
		t.Errorf("expected active mounted battles across 10 50-year simulations, got battles=%d mounted=%d", totalBattles, totalMountedLossBattles)
	}
	if totalProvinceFlips == 0 {
		t.Errorf("expected province conquests across 10 50-year simulations, got 0")
	}
	if totalWorksChanges < len(seeds)*3 {
		t.Errorf("expected active public works evolution across seeds, got %d", totalWorksChanges)
	}
	if totalLogisticsEvents == 0 || totalPoliticsEvents == 0 {
		t.Errorf("expected logistics & politics mechanics to fire naturally: logistics=%d politics=%d", totalLogisticsEvents, totalPoliticsEvents)
	}
}

func TestLegacySavesAdvanceThreeYearsCleanly(t *testing.T) {
	saves := []string{
		filepath.Join("..", "..", "saves", "orestia_yr22.json"),
		filepath.Join("..", "..", "saves", "thalassos_yr12.json"),
		filepath.Join("..", "..", "saves", "veldria_yr28.json"),
	}
	for _, path := range saves {
		world, err := LoadWorld(path)
		if err != nil {
			t.Fatalf("LoadWorld(%s) failed: %v", path, err)
		}
		checkWorldInvariants(t, world, path+" loaded")
		startYear := world.Year
		for step := 1; step <= 3; step++ {
			if world.GameOver {
				break
			}
			SimulateYear(world, SimulateOptions{})
			checkWorldInvariants(t, world, fmt.Sprintf("%s +%dyr", path, step))
		}
		if !world.GameOver && world.Year != startYear+3 {
			t.Fatalf("%s expected year %d, got %d", path, startYear+3, world.Year)
		}
	}
}

func TestRealisticPopulationScaleArmyRatioAndMapScale(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 42, 50)
	totalPopK := 0.0
	for _, nid := range NationOrder {
		n := w.Nations[nid]
		popK := n.TotalPopulation()
		totalPopK += popK
		if popK < 1000.0 || popK > 3000.0 {
			t.Errorf("%s Year-1 population %.0fk outside realistic 1M-3M realm range", nid, popK)
		}
		armyPct := (float64(n.StandingTroops) / (popK * 1000.0)) * 100.0
		if armyPct < 0.20 || armyPct > 0.85 {
			t.Errorf("%s Year-1 standing army %.2f%% of population (%d / %s) outside classical peacetime range 0.20%%-0.85%%",
				nid, armyPct, n.StandingTroops, FormatPopK(popK))
		}
	}
	if totalPopK < 10000.0 {
		t.Errorf("total continent population %.0fk should exceed 10M", totalPopK)
	}
	svg := RenderSVGMap(w)
	if !strings.Contains(svg, ">50</text>") || !strings.Contains(svg, ">25</text>") {
		t.Errorf("expected 50-league map scale bar in SVG")
	}
	if strings.Contains(svg, ">200</text>") {
		t.Errorf("old 200-league scale bar should be replaced by 50 leagues")
	}
	if !strings.Contains(svg, "1.76M") {
		t.Errorf("expected million-formatted population (1.76M) on SVG map")
	}
}
