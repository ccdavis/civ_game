package game

import (
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestVisitingBattlefieldMissesRoundOneThenCommandsRoundTwo(t *testing.T) {
	world := mustNewWorld(t, "orestia", "roman", 42, 50)
	ok, msg := LaunchPlayerCampaign(world, "kratos", "conquer_border", 5000, 0, false, "", false)
	if !ok {
		t.Fatalf("LaunchPlayerCampaign failed: %s", msg)
	}
	if world.Nations["orestia"].RulerLocation != "capital" {
		t.Fatalf("expected ruler in capital, got %s", world.Nations["orestia"].RulerLocation)
	}

	events := BuildBattleEvents(world)
	if len(events) != 1 {
		t.Fatalf("expected 1 battle event, got %d", len(events))
	}
	ev := events[0].Event
	if !ev.IsPlayerInvolved || ev.PlayerAlreadyPresent || !ev.Complicated {
		t.Fatalf("unexpected event flags: %+v", ev)
	}

	var roundsCommanded []int
	chooser := func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		roundsCommanded = append(roundsCommanded, rnd)
		return "shield_wall"
	}

	res := ResolveBattle(world, ev, NewRNG(42), true, chooser, nil)
	if !res.PlayerVisitedLate || res.RoundsFought < 2 {
		t.Fatalf("expected late visit with >=2 rounds, got visited=%v rounds=%d", res.PlayerVisitedLate, res.RoundsFought)
	}
	if slices.Contains(roundsCommanded, 1) {
		t.Fatalf("visiting battlefield must miss Round 1, got rounds=%v", roundsCommanded)
	}
	if !slices.Contains(roundsCommanded, 2) {
		t.Fatalf("player should command starting Round 2, got rounds=%v", roundsCommanded)
	}
	if res.RoundReports[0].CommanderControlledPlayer {
		t.Fatalf("round 1 report should not be player controlled")
	}
	if !res.RoundReports[1].CommanderControlledPlayer {
		t.Fatalf("round 2 report should be player controlled")
	}
}

// distantWarWorld puts the player in Kratos with Orestia as an ally that will let its armies cross to
// Ardasha: a march overland through another realm, the only kind that takes a year each way.
func distantWarWorld(t *testing.T, seed int64) *WorldState {
	t.Helper()
	w := mustNewWorld(t, "kratos", "roman", seed, 50)
	w.Alliances = append(w.Alliances, MakePair("kratos", "orestia"))
	w.Nations["kratos"].StandingTroops = max(w.Nations["kratos"].StandingTroops, 6000)
	return w
}

func TestMarchingWithArmyCommandsRoundOneAndTriggersDeputyNextYear(t *testing.T) {
	world := distantWarWorld(t, 88)
	ok, msg := LaunchPlayerCampaign(world, "ardasha", "conquer_border", 5000, 0, true, "orestia", false)
	if !ok {
		t.Fatalf("LaunchPlayerCampaign failed: %s", msg)
	}
	if world.Nations["kratos"].RulerLocation == "capital" {
		t.Fatalf("expected ruler away from capital")
	}

	// Ardasha is a year's march away: no battle until the army has spent a year on the road.
	if got := len(BuildBattleEvents(world)); got != 0 {
		t.Fatalf("an army still on the road should fight no battle, got %d", got)
	}
	world.Campaigns[0].MarchYearsLeft = 0 // the year's march is done
	ev := BuildBattleEvents(world)[0].Event
	if !ev.PlayerAlreadyPresent {
		t.Fatalf("expected PlayerAlreadyPresent=true")
	}

	var roundsCommanded []int
	chooser := func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		roundsCommanded = append(roundsCommanded, rnd)
		return "phalanx_push"
	}
	ResolveBattle(world, ev, NewRNG(88), false, chooser, nil)
	if !slices.Contains(roundsCommanded, 1) {
		t.Fatalf("marching with army must command Round 1, got %v", roundsCommanded)
	}

	world2 := distantWarWorld(t, 99)
	LaunchPlayerCampaign(world2, "ardasha", "besiege_capital", 5000, 0, true, "orestia", false)
	s1 := SimulateYear(world2, SimulateOptions{DeputyAlreadyRan: true})
	if s1.Year != 1 || world2.Nations["kratos"].RulerLocation == "capital" {
		t.Fatalf("expected ruler still away after year 1, loc=%s", world2.Nations["kratos"].RulerLocation)
	}

	s2 := SimulateYear(world2, SimulateOptions{DeputyAlreadyRan: false})
	if len(s2.DeputyReport) < 2 || !strings.Contains(s2.DeputyReport[0], "DISPATCH FROM LAKEDOR") {
		t.Fatalf("expected deputy report in year 2, got %v", s2.DeputyReport)
	}
}

func TestGeneralHandlesBattleWhenPlayerStaysInCapital(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "athenian", 17, 50)
	LaunchPlayerCampaign(world, "orestia", "raid", 3500, 35, false, "", false)
	ev := BuildBattleEvents(world)[0].Event

	called := false
	chooser := func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		called = true
		return "phalanx_push"
	}
	res := ResolveBattle(world, ev, NewRNG(17), false, chooser, nil)
	if called {
		t.Fatalf("general should handle all rounds when player neither marches nor visits")
	}
	if res.RoundsFought < 1 {
		t.Fatalf("expected at least 1 round fought")
	}
}

func TestMilitaryDoctrineReformIsSlowAndExpensive(t *testing.T) {
	world := mustNewWorld(t, "veldria", "frontier", 23, 50)
	p := world.Nations["veldria"]
	p.Treasury = 500.0
	ok, msg := StartMilitaryReform(p, "roman")
	if !ok {
		t.Fatalf("StartMilitaryReform failed: %s", msg)
	}
	if p.ReformTargetID == nil || *p.ReformTargetID != "roman" || p.ReformYearsLeft != 6 || !(p.Treasury < 500.0) {
		t.Fatalf("unexpected reform state: target=%v yrs=%d treasury=%.1f", p.ReformTargetID, p.ReformYearsLeft, p.Treasury)
	}

	rng := NewRNG(23)
	for range 5 {
		RunAnnualEconomy(p, world, rng, 1.0, "Normal")
	}
	if p.DoctrineID != "frontier" {
		t.Fatalf("reform should not finish early, got %s", p.DoctrineID)
	}
	notes := RunAnnualEconomy(p, world, rng, 1.0, "Normal")
	if p.DoctrineID != "roman" {
		t.Fatalf("reform should complete after 6 years, got %s", p.DoctrineID)
	}
	found := false
	for _, line := range notes {
		if strings.Contains(line, "MILITARY REFORM COMPLETE") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected MILITARY REFORM COMPLETE note")
	}
}

func TestDeputyPersonalitiesApplyDistinctPolicies(t *testing.T) {
	world := mustNewWorld(t, "orestia", "", 5, 50)
	n := world.Nations["orestia"]
	n.Deputy.Personality = "Ambitious Oligarch"
	report := RunDeputyCapitalTurn(n, world, NewRNG(5))
	if n.Policy.LandPolicy != "favor_estates" {
		t.Fatalf("expected favor_estates, got %s", n.Policy.LandPolicy)
	}
	found := false
	for _, line := range report {
		if strings.Contains(strings.ToLower(line), "estates") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected estates mention in deputy report")
	}
}

func TestCannotMarchWithTwoArmiesAndCannotVisitWhileAway(t *testing.T) {
	world := mustNewWorld(t, "orestia", "roman", 41, 50)
	p := world.Nations["orestia"]
	p.StandingTroops = 8000
	ok1, _ := LaunchPlayerCampaign(world, "kratos", "raid", 3500, 0, true, "", false)
	if !ok1 {
		t.Fatalf("first campaign should succeed")
	}
	ok2, msg2 := LaunchPlayerCampaign(world, "ardasha", "raid", 3500, 0, true, "", false)
	if ok2 || !strings.Contains(strings.ToLower(msg2), "already committed") {
		t.Fatalf("second campaign with ruler should fail, got ok=%v msg=%q", ok2, msg2)
	}

	world.Wars = append(world.Wars, MakePair("orestia", "ardasha"))
	world.Campaigns = append(world.Campaigns, &Campaign{
		ID:              "C99",
		AttackerID:      "ardasha",
		DefenderID:      "orestia",
		Objective:       "raid",
		TroopsCommitted: 4000,
		DistanceYears:   1,
		Terrain:         "plain",
		GeneralName:     "Artaphernes",
	})
	visitAsked := false
	SimulateYear(world, SimulateOptions{
		DeputyAlreadyRan: true,
		VisitPrompt: func(ev BattleEvent, camp *Campaign) bool {
			visitAsked = true
			return true
		},
	})
	if visitAsked {
		t.Fatalf("ruler already away on campaign must not be offered to visit from capital")
	}
}

func TestWarhawkDeputyRespectsManpowerCeiling(t *testing.T) {
	world := mustNewWorld(t, "kratos", "", 19, 50)
	n := world.Nations["kratos"]
	capPool := n.MaxLevyPool(Doctrines[n.DoctrineID])
	n.StandingTroops = capPool
	n.Treasury = 500.0
	n.Deputy.Personality = "Warhawk"
	RunDeputyCapitalTurn(n, world, NewRNG(19))
	if n.StandingTroops > capPool {
		t.Fatalf("standing troops %d exceeded manpower ceiling %d", n.StandingTroops, capPool)
	}
}

func TestNoPhantomTroopsWhenStandingArmyIsLowOrZero(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "athenian", 51, 50)
	player := world.Nations["thalassos"]
	player.StandingTroops = 400
	world.Wars = append(world.Wars, MakePair("thalassos", "veldria"))
	world.Campaigns = append(world.Campaigns, &Campaign{
		ID:              "C50",
		AttackerID:      "veldria",
		DefenderID:      "thalassos",
		Objective:       "raid",
		TroopsCommitted: 3000,
		DistanceYears:   1,
		Terrain:         "hills",
		GeneralName:     "Brenn",
	})

	ev := BuildBattleEvents(world)[0].Event
	if ev.DefenderTroops > 400 {
		t.Fatalf("defender got phantom troops: %d", ev.DefenderTroops)
	}
	res := ResolveBattle(world, ev, NewRNG(51), false, nil, nil)
	if res.DefenderLosses > 400 {
		t.Fatalf("defender losses %d exceeded 400", res.DefenderLosses)
	}

	player.StandingTroops = 0
	ev0 := BuildBattleEvents(world)[0].Event
	if ev0.DefenderTroops != 0 || ev0.Complicated {
		t.Fatalf("expected 0 troops & non-complicated, got %+v", ev0)
	}
	res0 := ResolveBattle(world, ev0, NewRNG(51), false, nil, nil)
	if res0.WinnerSide != "attacker" || res0.DefenderLosses != 0 || !strings.Contains(strings.ToLower(res0.RoundReports[0].Narrative), "no standing troops") {
		t.Fatalf("unexpected 0-troop battle result: %+v", res0)
	}
}

func TestFortificationsShipsAndTrainingFactorIntoBattles(t *testing.T) {
	runBorder := func(fortLevel, trainLevel float64, defFleet int, terrain string) (int, string, string) {
		wins := 0
		lastNaval, lastMod := "", ""
		for s := range 30 {
			w := mustNewWorld(t, "orestia", "roman", int64(100+s), 50)
			atk := w.Nations["kratos"]
			dfn := w.Nations["orestia"]
			atk.StandingTroops = 6000
			dfn.StandingTroops = 4000
			atk.ArmyTraining = 70.0
			dfn.ArmyTraining = trainLevel
			dfn.Fortifications = fortLevel
			if terrain == "coastal" {
				atk.Fleet = 10
			} else {
				atk.Fleet = 0
			}
			dfn.Fleet = defFleet
			w.Wars = append(w.Wars, MakePair("kratos", "orestia"))
			fleetCommit := 0
			if terrain == "coastal" {
				fleetCommit = 8
			}
			w.Campaigns = append(w.Campaigns, &Campaign{
				ID:              "C1",
				AttackerID:      "kratos",
				DefenderID:      "orestia",
				Objective:       "conquer_border",
				TroopsCommitted: 5500,
				FleetCommitted:  fleetCommit,
				DistanceYears:   1,
				Terrain:         terrain,
				GeneralName:     atk.General.Name,
			})
			ev := BuildBattleEvents(w)[0].Event
			res := ResolveBattle(w, ev, NewRNG(int64(200+s)), false, nil, nil)
			lastNaval = res.NavalReport
			lastMod = res.ModifiersSummary
			if res.WinnerSide == "defender" {
				wins++
			}
		}
		return wins, lastNaval, lastMod
	}

	lowFortWins, _, _ := runBorder(10.0, 70.0, 0, "hills")
	highFortWins, _, modHigh := runBorder(95.0, 70.0, 0, "hills")
	if !(highFortWins > lowFortWins) {
		t.Fatalf("border fortifications must help defender: high=%d low=%d", highFortWins, lowFortWins)
	}
	if !strings.Contains(modHigh, "Forts 95") || !strings.Contains(modHigh, "Training:") {
		t.Fatalf("unexpected modifiers summary: %s", modHigh)
	}

	lowTrainWins, _, _ := runBorder(50.0, 45.0, 0, "hills")
	highTrainWins, _, _ := runBorder(50.0, 95.0, 0, "hills")
	if !(highTrainWins > lowTrainWins) {
		t.Fatalf("training must improve battle results: high=%d low=%d", highTrainWins, lowTrainWins)
	}

	weakFleetWins, _, _ := runBorder(50.0, 70.0, 4, "coastal")
	strongFleetWins, navalStrong, _ := runBorder(50.0, 70.0, 60, "coastal")
	if !(strongFleetWins > weakFleetWins) {
		t.Fatalf("dominant fleet must help coastal defense: strong=%d weak=%d", strongFleetWins, weakFleetWins)
	}
	if !strings.Contains(navalStrong, "NAVAL CLASH:") || !strings.Contains(navalStrong, "sank transports") {
		t.Fatalf("unexpected naval report: %s", navalStrong)
	}
}

func TestSurpriseAttackAnnouncesBeforeVisitPrompt(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "athenian", 71, 50)
	world.Wars = append(world.Wars, MakePair("thalassos", "kratos"))
	world.Campaigns = append(world.Campaigns, &Campaign{
		ID:              "C77",
		AttackerID:      "kratos",
		DefenderID:      "thalassos",
		Objective:       "raid",
		TroopsCommitted: 4000,
		FleetCommitted:  10,
		DistanceYears:   2,
		Terrain:         "coastal",
		GeneralName:     "Leonydas",
		SurpriseAttack:  true,
	})
	var order []string
	SimulateYear(world, SimulateOptions{
		DeputyAlreadyRan: true,
		BattleAnnounce: func(ev BattleEvent, camp *Campaign) {
			if !ev.IsSurpriseAttack {
				t.Fatalf("expected IsSurpriseAttack=true")
			}
			order = append(order, "announce")
		},
		VisitPrompt: func(ev BattleEvent, camp *Campaign) bool {
			order = append(order, "visit")
			return false
		},
	})
	if !slices.Equal(order, []string{"announce", "visit"}) {
		t.Fatalf("expected [announce visit], got %v", order)
	}
}

func TestHomeDefenseDoesNotDoubleCountDeployedTroopsOrShips(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "athenian", 82, 50)
	p := world.Nations["thalassos"]
	p.StandingTroops = 5000
	p.Fleet = 55
	ok, msg := LaunchPlayerCampaign(world, "kratos", "raid", 4000, 40, false, "", false)
	if !ok {
		t.Fatalf("LaunchPlayerCampaign failed: %s", msg)
	}
	world.Campaigns = append(world.Campaigns, &Campaign{
		ID:              "C90",
		AttackerID:      "kratos",
		DefenderID:      "thalassos",
		Objective:       "naval_raid",
		TroopsCommitted: 3000,
		FleetCommitted:  8,
		DistanceYears:   2,
		Terrain:         "coastal",
		GeneralName:     "Leonydas",
	})

	events := BuildBattleEvents(world)
	var homeEv *BattleEvent
	for i := range events {
		if events[i].Event.CampaignID == "C90" {
			homeEv = &events[i].Event
			break
		}
	}
	if homeEv == nil {
		t.Fatalf("missing C90 event")
	}
	if homeEv.DefenderTroops != 1000 || homeEv.DefenderFleet != 15 {
		t.Fatalf("expected 1000 troops & 15 ships at home, got %d / %d", homeEv.DefenderTroops, homeEv.DefenderFleet)
	}
}

func TestOverwhelmingFleetTakesMinimalLossesAndBriefsBeforeTactics(t *testing.T) {
	world := mustNewWorld(t, "thalassos", "athenian", 93, 50)
	world.Wars = append(world.Wars, MakePair("thalassos", "kratos"))
	world.Nations["thalassos"].Fleet = 48
	world.Nations["kratos"].Fleet = 8
	world.Campaigns = append(world.Campaigns, &Campaign{
		ID:              "C91",
		AttackerID:      "kratos",
		DefenderID:      "thalassos",
		Objective:       "naval_raid",
		TroopsCommitted: 4000,
		FleetCommitted:  8,
		DistanceYears:   2,
		Terrain:         "coastal",
		GeneralName:     "Leonydas",
	})
	ev := BuildBattleEvents(world)[0].Event
	ev.PlayerAlreadyPresent = true

	var sequence []string
	brief := func(modStr, navStr string) {
		if !strings.Contains(navStr, "NAVAL CLASH:") {
			t.Fatalf("expected NAVAL CLASH in brief, got %q", navStr)
		}
		sequence = append(sequence, "brief")
	}
	chooser := func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		sequence = append(sequence, "round")
		return "shield_wall"
	}

	res := ResolveBattle(world, ev, NewRNG(93), false, chooser, brief)
	if len(sequence) < 2 || sequence[0] != "brief" || sequence[1] != "round" {
		t.Fatalf("expected brief before round 1, got %v", sequence)
	}
	if res.DefenderFleetLosses > 1 {
		t.Fatalf("48 Athenian triremes lost too many ships: %d", res.DefenderFleetLosses)
	}
	if res.AttackerFleetLosses < 3 {
		t.Fatalf("8 outclassed ships lost too few: %d", res.AttackerFleetLosses)
	}
}

func TestSkilledRomanGeneralPrefersInfantryTacticsOnPlainsNotCavalry(t *testing.T) {
	rng := NewRNG(101)
	roman := BattleSideState{
		NationID:       "orestia",
		Name:           "Orestia",
		DoctrineID:     "roman",
		Troops:         6000,
		InitialTroops:  6000,
		Morale:         70.0,
		Training:       90.0,
		CommanderSkill: 8,
		CommanderTrait: "Siegecraft",
		CommanderName:  "Marcus Valerios",
		Fortifications: 85.0,
	}
	persian := BattleSideState{
		NationID:       "ardasha",
		Name:           "Ardasha",
		DoctrineID:     "persian",
		Troops:         7500,
		InitialTroops:  7500,
		Morale:         62.0,
		Training:       60.0,
		CommanderSkill: 7,
		CommanderTrait: "Aggressive",
		CommanderName:  "Artaphernes",
	}

	infantryCnt, cavCnt := 0, 0
	for range 300 {
		pick := ChooseGeneralTactic(roman, persian, "plain", 1, rng, nil)
		if pick == "shield_wall" || pick == "phalanx_push" {
			infantryCnt++
		}
		if pick == "flank_cavalry" {
			cavCnt++
		}
	}
	if float64(infantryCnt)/300.0 < 0.75 {
		t.Fatalf("Roman general should favor infantry tactics on plains, got %.2f", float64(infantryCnt)/300.0)
	}
	if float64(cavCnt)/300.0 > 0.10 {
		t.Fatalf("Roman general should not spam flank_cavalry, got %.2f", float64(cavCnt)/300.0)
	}

	pFlank, pPhalanx, pFeigned := 0, 0, 0
	for range 300 {
		pick := ChooseGeneralTactic(persian, roman, "plain", 1, rng, nil)
		switch pick {
		case "flank_cavalry":
			pFlank++
		case "phalanx_push":
			pPhalanx++
		case "feigned_retreat":
			pFeigned++
		}
	}
	if pFlank <= pPhalanx || float64(pFeigned)/300.0 > 0.15 {
		t.Fatalf("unexpected Persian picks: flank=%d phalanx=%d feigned=%d", pFlank, pPhalanx, pFeigned)
	}
}

func TestFortifiedWellTrainedRomanGeneralHoldsAgainstArdashaInvasion(t *testing.T) {
	defWins := 0
	for s := range 40 {
		w := mustNewWorld(t, "orestia", "roman", int64(300+s), 50)
		atk := w.Nations["ardasha"]
		dfn := w.Nations["orestia"]
		atk.StandingTroops = 7500
		atk.ArmyTraining = 60.0
		dfn.StandingTroops = 5500
		dfn.ArmyTraining = 90.0
		dfn.Fortifications = 88.0
		w.Wars = append(w.Wars, MakePair("ardasha", "orestia"))
		w.Campaigns = append(w.Campaigns, &Campaign{
			ID:              "C1",
			AttackerID:      "ardasha",
			DefenderID:      "orestia",
			Objective:       "conquer_border",
			TroopsCommitted: 7500,
			DistanceYears:   1,
			Terrain:         "plain",
			GeneralName:     atk.General.Name,
		})
		ev := BuildBattleEvents(w)[0].Event
		res := ResolveBattle(w, ev, NewRNG(int64(400+s)), false, nil, nil)
		if res.WinnerSide == "defender" {
			defWins++
		}
	}
	if defWins < 24 {
		t.Fatalf("expected fortified well-trained Roman general to win >=24/40, won %d", defWins)
	}
}

func TestGeneralBattleAdviceExplainsDoctrineTerrainForces(t *testing.T) {
	orestia := BattleSideState{
		NationID:        "orestia",
		Name:            "Orestia",
		DoctrineID:      "roman",
		Troops:          5500,
		InitialTroops:   5500,
		Morale:          65.0,
		Training:        90.0,
		CommanderSkill:  8,
		CommanderTrait:  "Siegecraft",
		CommanderName:   "Marcus Valerios",
		RulerCommanding: true,
		Fortifications:  88.0,
	}
	ardasha := BattleSideState{
		NationID:       "ardasha",
		Name:           "Ardasha",
		DoctrineID:     "persian",
		Troops:         7500,
		InitialTroops:  7500,
		Morale:         61.0,
		Training:       60.0,
		CommanderSkill: 7,
		CommanderTrait: "Aggressive",
		CommanderName:  "Artaphernes",
	}

	rec, advice := AdviseBattleTactic(orestia, ardasha, "plain", 1, nil)
	if rec != "shield_wall" {
		t.Fatalf("expected shield_wall, got %s", rec)
	}
	for _, want := range []string{"Persian doctrine", "open plains", "lacks strong cavalry", "outnumbered", "fortifications"} {
		if !strings.Contains(advice, want) {
			t.Fatalf("advice missing %q: %s", want, advice)
		}
	}

	broken := orestia
	broken.Troops = 1500
	broken.Morale = 22.0
	recW, adviceW := AdviseBattleTactic(broken, ardasha, "plain", 2, nil)
	if recW != "orderly_withdraw" || !strings.Contains(adviceW, "Orderly Withdrawal") {
		t.Fatalf("expected orderly_withdraw advice, got %s: %s", recW, adviceW)
	}
}

func TestOverwhelmingForceShattersTinyAttackerAndFinishesSieges(t *testing.T) {
	w := mustNewWorld(t, "orestia", "roman", 42, 50)
	w.Nations["orestia"].StandingTroops = 1000
	w.Nations["ardasha"].StandingTroops = 8000
	w.Wars = append(w.Wars, MakePair("orestia", "ardasha"))
	c := &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "ardasha", Objective: "raid", TroopsCommitted: 1000, DistanceYears: 1, Terrain: "plain", GeneralName: "Marcus Valerios", RulerPresent: true}
	w.Nations["orestia"].RulerLocation = "C1"
	w.Campaigns = append(w.Campaigns, c)
	ev := BuildBattleEvents(w)[0].Event
	res := ResolveBattle(w, ev, NewRNG(15), false, func(BattleSideState, BattleSideState, string, int, []BattleRoundReport) string { return "phalanx_push" }, nil)
	if res.WinnerSide != "defender" || !res.OverwhelmingVictory || res.RoundsFought != 1 || res.AttackerLosses < 750 || res.DefenderLosses > 240 {
		t.Fatalf("unexpected overwhelming battle result: %+v", res)
	}
	ApplyBattleAndCampaignOutcome(w, c, res, NewRNG(15))
	if w.Nations["orestia"].StandingTroops > 250 {
		t.Fatalf("expected <=250 remaining troops, got %d", w.Nations["orestia"].StandingTroops)
	}

	tiny := BattleSideState{NationID: "orestia", Name: "Orestia", DoctrineID: "roman", Troops: 1000, InitialTroops: 1000, Morale: 70.0, Training: 85.0, CommanderSkill: 8, CommanderTrait: "Siegecraft", CommanderName: "Marcus Valerios", RulerCommanding: true}
	huge := BattleSideState{NationID: "ardasha", Name: "Ardasha", DoctrineID: "persian", Troops: 8000, InitialTroops: 8000, Morale: 65.0, Training: 65.0, CommanderSkill: 7, CommanderTrait: "Aggressive", CommanderName: "Artaphernes", Fortifications: 65.0}
	rec, advice := AdviseBattleTactic(tiny, huge, "plain", 1, nil)
	if rec != "orderly_withdraw" || !strings.Contains(strings.ToLower(advice), "hopelessly outnumbered") {
		t.Fatalf("expected hopeless withdrawal advice, got %s: %s", rec, advice)
	}

	w2 := mustNewWorld(t, "orestia", "roman", 42, 50)
	w2.Nations["orestia"].StandingTroops = 8000
	w2.Nations["veldria"].StandingTroops = 600
	w2.Nations["veldria"].Fortifications = 48.0
	w2.Wars = append(w2.Wars, MakePair("orestia", "veldria"))
	c2 := &Campaign{ID: "C2", AttackerID: "orestia", DefenderID: "veldria", Objective: "besiege_capital", TroopsCommitted: 8000, DistanceYears: 1, Terrain: "river", GeneralName: "Marcus Valerios", RulerPresent: true}
	w2.Nations["orestia"].RulerLocation = "C2"
	w2.Campaigns = append(w2.Campaigns, c2)
	ev2 := BuildBattleEvents(w2)[0].Event
	res2 := ResolveBattle(w2, ev2, NewRNG(16), false, func(BattleSideState, BattleSideState, string, int, []BattleRoundReport) string { return "phalanx_push" }, nil)
	if res2.WinnerSide != "attacker" || !res2.OverwhelmingVictory || res2.AttackerLosses > 180 {
		t.Fatalf("unexpected siege collapse battle result: %+v", res2)
	}
	notes2 := ApplyBattleAndCampaignOutcome(w2, c2, res2, NewRNG(16))
	joined := strings.Join(notes2, "\n")
	if !strings.Contains(joined, "DECISIVE COLLAPSE") || !strings.Contains(joined, "HUMBLED") || slices.Contains(w2.Campaigns, c2) {
		t.Fatalf("expected decisive collapse & humbled capital, notes=%v", notes2)
	}
}

func TestNarrowFrontageInPassAndSiegeHelpsOutnumberedDefenders(t *testing.T) {
	defenderWinsOn := func(terrain string) int {
		wins := 0
		for s := range 40 {
			w := mustNewWorld(t, "orestia", "roman", int64(600+s), 50)
			w.Nations["orestia"].ArmyTraining = 75.0
			w.Nations["orestia"].Fortifications = 70.0
			w.Nations["ardasha"].DoctrineID = "roman"
			w.Nations["ardasha"].ArmyTraining = 75.0
			ev := BattleEvent{
				CampaignID:     "C1",
				AttackerID:     "ardasha",
				DefenderID:     "orestia",
				Terrain:        terrain,
				AttackerTroops: 6800,
				DefenderTroops: 4000,
				Complicated:    true,
			}
			res := ResolveBattle(w, ev, NewRNG(int64(700+s)), false, nil, nil)
			if res.WinnerSide == "defender" {
				wins++
			}
		}
		return wins
	}

	plainWins := defenderWinsOn("plain")
	passWins := defenderWinsOn("pass")
	siegeWins := defenderWinsOn("siege")
	if !(passWins > plainWins) || !(siegeWins > plainWins) {
		t.Fatalf("expected pass (%d) and siege (%d) > plain (%d)", passWins, siegeWins, plainWins)
	}
}

func TestPlayerTransitPermissionAllowDenyAndForcePassage(t *testing.T) {
	if !IsDirectNeighbor("orestia", "kratos") || len(FindTransitRoutes("orestia", "kratos", true)) != 0 {
		t.Fatalf("orestia->kratos should be direct neighbor")
	}
	if IsDirectNeighbor("veldria", "kratos") {
		t.Fatalf("veldria->kratos should not be direct neighbor")
	}
	routes := FindTransitRoutes("veldria", "kratos", true)
	foundOrestiaLand := false
	for _, r := range routes {
		if slices.Equal(r.TransitIDs, []string{"orestia"}) && !r.NeedsSea {
			foundOrestiaLand = true
		}
	}
	if !foundOrestiaLand {
		t.Fatalf("expected land transit route via orestia, got %+v", routes)
	}

	w := mustNewWorld(t, "veldria", "", 42, 50)
	w.Nations["veldria"].StandingTroops = 4000
	w.SetRelation("orestia", "veldria", -20)
	okDeny, msgDeny := LaunchPlayerCampaign(w, "kratos", "raid", 3000, 0, false, "orestia", false)
	if okDeny || !strings.Contains(msgDeny, "TRANSIT DENIED") || len(w.Campaigns) != 0 {
		t.Fatalf("expected TRANSIT DENIED, got ok=%v msg=%q", okDeny, msgDeny)
	}

	w.SetTruce("veldria", "orestia", 3)
	chronLen := len(w.Chronicle)
	okTruce, msgTruce := LaunchPlayerCampaign(w, "kratos", "raid", 3000, 0, false, "orestia", true)
	if okTruce || !strings.Contains(msgTruce, "Peace Truce") || len(w.Chronicle) != chronLen {
		t.Fatalf("expected truce block without mutating chronicle, got ok=%v msg=%q", okTruce, msgTruce)
	}
	clear(w.Truces)

	okForce, msgForce := LaunchPlayerCampaign(w, "kratos", "raid", 3000, 0, false, "orestia", true)
	if !okForce || !strings.Contains(msgForce, "PASSAGE FORCED") || !w.AtWar("veldria", "orestia") || w.Campaigns[0].DefenderID != "orestia" {
		t.Fatalf("expected forced passage war vs orestia, got ok=%v msg=%q", okForce, msgForce)
	}

	w2 := mustNewWorld(t, "veldria", "", 42, 50)
	w2.Nations["veldria"].StandingTroops = 4000
	w2.SetRelation("orestia", "veldria", 45)
	okAllow, msgAllow := LaunchPlayerCampaign(w2, "kratos", "raid", 3000, 0, false, "orestia", false)
	if !okAllow || !strings.Contains(msgAllow, "Granted military passage through Orestia") || w2.Campaigns[0].DefenderID != "kratos" {
		t.Fatalf("expected granted passage to kratos, got ok=%v msg=%q", okAllow, msgAllow)
	}
}

func TestAITransitThroughPlayerGrantDetourBlockAndForce(t *testing.T) {
	setupWorld := func() *WorldState {
		w := mustNewWorld(t, "orestia", "", 55, 50)
		w.Wars = append(w.Wars, MakePair("kratos", "ardasha"))
		w.SetRelation("solyma", "kratos", -40)
		w.SetRelation("orestia", "kratos", -15)
		w.Nations["kratos"].StandingTroops = 8000
		w.Nations["kratos"].Fleet = 0
		w.Nations["orestia"].StandingTroops = 3000
		return w
	}

	// 1. Grant
	w1 := setupWorld()
	prompted := false
	eff, route, notes := ResolveAITransit(w1, "kratos", "ardasha", 5000, 0, NewRNG(1), func(a, tg string, tr int, detour bool) bool {
		prompted = a == "kratos" && tg == "ardasha" && tr == 5000 && !detour
		return true
	})
	if !prompted || eff != "ardasha" || route == nil || !strings.Contains(strings.Join(notes, " "), "PASSAGE GRANTED") {
		t.Fatalf("grant failed: prompted=%v eff=%q notes=%v", prompted, eff, notes)
	}
	if w1.Relations["orestia"]["kratos"] != -7 || w1.Relations["orestia"]["ardasha"] != -34 {
		t.Fatalf("unexpected relations after grant: kratos=%d ardasha=%d", w1.Relations["orestia"]["kratos"], w1.Relations["orestia"]["ardasha"])
	}

	// 2. Deny with detour via Solyma
	w2 := setupWorld()
	w2.SetRelation("solyma", "kratos", 10)
	w2.SetRelation("solyma", "ardasha", -50)
	w2.SetRelation("orestia", "kratos", 8)
	eff2, route2, notes2 := ResolveAITransit(w2, "kratos", "ardasha", 5000, 0, NewRNG(1), func(string, string, int, bool) bool { return false })
	if eff2 != "ardasha" || route2 == nil || !slices.Equal(route2.TransitIDs, []string{"solyma"}) || !strings.Contains(strings.Join(notes2, " "), "marched around through Solyma") {
		t.Fatalf("detour failed: eff=%q route=%+v notes=%v", eff2, route2, notes2)
	}

	// 3. Deny, no detour, peaceful Veldria backs down
	w3 := mustNewWorld(t, "orestia", "", 55, 50)
	w3.Wars = append(w3.Wars, MakePair("veldria", "kratos"))
	w3.Nations["veldria"].Fleet = 0
	w3.Nations["orestia"].StandingTroops = 7000
	eff3, route3, notes3 := ResolveAITransit(w3, "veldria", "kratos", 3000, 0, NewRNG(1), func(string, string, int, bool) bool { return false })
	if eff3 != "" || route3 != nil || !strings.Contains(strings.Join(notes3, " "), "PASSAGE BLOCKED") || w3.AtWar("veldria", "orestia") {
		t.Fatalf("block failed: eff=%q notes=%v", eff3, notes3)
	}

	// 4. Deny, no detour, hostile strong warlike Kratos forces passage
	forcedHappened := false
	for seed := range 20 {
		w4 := setupWorld()
		w4.SetRelation("orestia", "kratos", -40)
		eff4, _, notes4 := ResolveAITransit(w4, "kratos", "ardasha", 6000, 0, NewRNG(int64(seed)), func(string, string, int, bool) bool { return false })
		if eff4 == "orestia" {
			forcedHappened = true
			if !w4.AtWar("kratos", "orestia") || !strings.Contains(strings.Join(notes4, " "), "PASSAGE FORCED!") {
				t.Fatalf("expected war & PASSAGE FORCED!, notes=%v", notes4)
			}
			break
		}
	}
	if !forcedHappened {
		t.Fatalf("hostile strong Kratos with no detour should sometimes force passage")
	}
}

func TestBattleCapturesScaleWithTrainingMoraleAndOutnumberedSurrender(t *testing.T) {
	avgCaptured := func(defTrain, defStab float64, atkTroops, defTroops int) float64 {
		const trials = 100
		total := 0
		for s := range trials {
			w := mustNewWorld(t, "orestia", "roman", int64(800+s), 50)
			w.Nations["orestia"].ArmyTraining = 90.0
			w.Nations["orestia"].Stability = 85.0
			w.Nations["ardasha"].ArmyTraining = defTrain
			w.Nations["ardasha"].Stability = defStab
			ev := BattleEvent{CampaignID: "C1", AttackerID: "orestia", DefenderID: "ardasha", Terrain: "plain", AttackerTroops: atkTroops, DefenderTroops: defTroops, Complicated: true}
			res := ResolveBattle(w, ev, NewRNG(int64(900+s)), false, nil, nil)
			total += res.DefenderCaptured
		}
		return float64(total) / trials
	}

	capWeak := avgCaptured(42.0, 20.0, 6500, 4000)
	capStrong := avgCaptured(88.0, 85.0, 6500, 4000)
	if !(capWeak > capStrong*1.30) {
		t.Fatalf("expected weak host captures (%.1f) > 1.30x strong (%.1f)", capWeak, capStrong)
	}

	w := mustNewWorld(t, "orestia", "roman", 42, 50)
	w.Nations["orestia"].StandingTroops = 7000
	w.Nations["orestia"].ArmyTraining = 88.0
	w.Nations["ardasha"].StandingTroops = 2500
	w.Nations["ardasha"].ArmyTraining = 45.0
	w.Nations["ardasha"].Stability = 15.0
	w.Wars = append(w.Wars, MakePair("orestia", "ardasha"))
	camp := &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "ardasha", Objective: "raid", TroopsCommitted: 7000, DistanceYears: 1, Terrain: "plain", GeneralName: "Marcus Valerios", RulerPresent: true}
	w.Nations["orestia"].RulerLocation = "C1"
	w.Campaigns = append(w.Campaigns, camp)
	ev := BuildBattleEvents(w)[0].Event
	res := ResolveBattle(w, ev, NewRNG(77), false, func(BattleSideState, BattleSideState, string, int, []BattleRoundReport) string { return "shield_wall" }, nil)
	if res.DefenderCaptured <= 200 {
		t.Fatalf("expected >200 captured, got %d", res.DefenderCaptured)
	}
	ApplyBattleAndCampaignOutcome(w, camp, res, NewRNG(77))
	if w.GetMilitaryPrisoners("orestia", "ardasha") != res.DefenderCaptured {
		t.Fatalf("military prisoners mismatch")
	}
	if !(w.GetCivilianCaptives("orestia", "ardasha") > 0.0) {
		t.Fatalf("raid should record civilian captives")
	}
}

func TestPrisonerExchangeModesPeaceReturnAndSiegeLiberation(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 42, 50)
	w.Wars = append(w.Wars, MakePair("orestia", "ardasha"))
	w.AddMilitaryPrisoners("orestia", "ardasha", 300)
	w.AddMilitaryPrisoners("ardasha", "orestia", 900)
	w.AddCivilianCaptives("orestia", "ardasha", 4.0)
	w.AddCivilianCaptives("ardasha", "orestia", 2.0)

	oBefore := w.Nations["orestia"].StandingTroops
	aBefore := w.Nations["ardasha"].StandingTroops
	okEM, msgEM := PrisonerExchangeAction(w, "ardasha", "equal_military", NewRNG(1))
	if !okEM {
		t.Fatalf("equal_military failed: %s", msgEM)
	}
	if w.Nations["orestia"].StandingTroops != oBefore+300 || w.Nations["ardasha"].StandingTroops != aBefore+300 {
		t.Fatalf("troop counts mismatch after equal_military")
	}
	if w.GetMilitaryPrisoners("orestia", "ardasha") != 0 || w.GetMilitaryPrisoners("ardasha", "orestia") != 600 {
		t.Fatalf("remaining military prisoners mismatch")
	}

	w.TurnActionsUsed = nil
	oSmall := w.Nations["orestia"].Smallholders
	aSmall := w.Nations["ardasha"].Smallholders
	okEC, msgEC := PrisonerExchangeAction(w, "ardasha", "equal_civilian", NewRNG(1))
	if !okEC {
		t.Fatalf("equal_civilian failed: %s", msgEC)
	}
	if RoundTo(w.Nations["orestia"].Smallholders-oSmall, 2) != 2.0 || RoundTo(w.Nations["ardasha"].Smallholders-aSmall, 2) != 2.0 {
		t.Fatalf("smallholder return mismatch after equal_civilian")
	}
	if RoundTo(w.GetCivilianCaptives("orestia", "ardasha"), 2) != 2.0 || w.GetCivilianCaptives("ardasha", "orestia") != 0.0 {
		t.Fatalf("remaining civilian captives mismatch")
	}

	// Lopsided all_military refused without locking out follow-up all_both
	w.TurnActionsUsed = nil
	okAM, msgAM := PrisonerExchangeAction(w, "ardasha", "all_military", NewRNG(1))
	if okAM || !strings.Contains(strings.ToLower(msgAM), "declined") {
		t.Fatalf("expected declined all_military, got ok=%v msg=%q", okAM, msgAM)
	}
	okAB, msgAB := PrisonerExchangeAction(w, "ardasha", "all_both", NewRNG(1))
	if !okAB {
		t.Fatalf("all_both failed: %s", msgAB)
	}
	if w.GetMilitaryPrisoners("ardasha", "orestia") != 0 || w.GetCivilianCaptives("orestia", "ardasha") != 0.0 {
		t.Fatalf("expected all prisoners cleared after all_both")
	}

	// Peace returns all prisoners + JSON v2 roundtrip check
	w2 := mustNewWorld(t, "orestia", "", 42, 50)
	w2.Wars = append(w2.Wars, MakePair("orestia", "veldria"))
	w2.SetRelation("orestia", "veldria", 10)
	w2.Nations["orestia"].StandingTroops = 9000
	w2.Nations["veldria"].StandingTroops = 2000
	w2.AddMilitaryPrisoners("orestia", "veldria", 450)
	w2.AddMilitaryPrisoners("veldria", "orestia", 250)
	w2.AddCivilianCaptives("orestia", "veldria", 1.5)
	w2.AddCivilianCaptives("veldria", "orestia", 3.0)

	savePath := filepath.Join(t.TempDir(), "prisoners_test.json")
	if _, err := SaveWorld(w2, savePath); err != nil {
		t.Fatalf("SaveWorld failed: %v", err)
	}
	loaded, err := LoadWorld(savePath)
	if err != nil {
		t.Fatalf("LoadWorld failed: %v", err)
	}
	w2 = loaded
	if w2.GetMilitaryPrisoners("veldria", "orestia") != 250 || w2.GetCivilianCaptives("veldria", "orestia") != 3.0 {
		t.Fatalf("prisoners not preserved across SaveWorld/LoadWorld")
	}

	oTr, vTr := w2.Nations["orestia"].StandingTroops, w2.Nations["veldria"].StandingTroops
	oSm, vSm := w2.Nations["orestia"].Smallholders, w2.Nations["veldria"].Smallholders
	okP, msgP := DiplomacyAction(w2, "veldria", "peace", NewRNG(1))
	if !okP || !strings.Contains(msgP, "All prisoners returned") {
		t.Fatalf("peace failed: ok=%v msg=%q", okP, msgP)
	}
	if w2.Nations["orestia"].StandingTroops != oTr+250 || w2.Nations["veldria"].StandingTroops != vTr+450 {
		t.Fatalf("military prisoner return on peace mismatch")
	}
	if RoundTo(w2.Nations["orestia"].Smallholders-oSm, 2) != 3.0 || RoundTo(w2.Nations["veldria"].Smallholders-vSm, 2) != 1.5 {
		t.Fatalf("civilian prisoner return on peace mismatch")
	}

	// Siege & tribute liberates winner's captives while keeping winner's own prisoners
	w3 := mustNewWorld(t, "orestia", "", 42, 50)
	w3.Wars = append(w3.Wars, MakePair("orestia", "ardasha"))
	w3.AddMilitaryPrisoners("ardasha", "orestia", 500)
	w3.AddCivilianCaptives("ardasha", "orestia", 3.5)
	w3.AddMilitaryPrisoners("orestia", "ardasha", 200)
	oTr3 := w3.Nations["orestia"].StandingTroops
	oSm3 := w3.Nations["orestia"].Smallholders
	aSl3 := w3.Nations["ardasha"].Slaves
	camp := &Campaign{ID: "C9", AttackerID: "orestia", DefenderID: "ardasha", Objective: "besiege_capital", TroopsCommitted: 6000, DistanceYears: 1, Terrain: "siege", GeneralName: "Marcus Valerios", Progress: 50.0}
	w3.Campaigns = append(w3.Campaigns, camp)
	fakeRes := BattleResult{AttackerID: "orestia", DefenderID: "ardasha", Terrain: "siege", WinnerSide: "attacker", RoundsFought: 1}
	notes := ApplyBattleAndCampaignOutcome(w3, camp, fakeRes, NewRNG(1))
	if !strings.Contains(strings.Join(notes, "\n"), "CAPTIVES LIBERATED!") {
		t.Fatalf("expected CAPTIVES LIBERATED!, got %v", notes)
	}
	if w3.Nations["orestia"].StandingTroops != oTr3+500 ||
		RoundTo(w3.Nations["orestia"].Smallholders-oSm3, 2) != 3.5 ||
		RoundTo(aSl3-w3.Nations["ardasha"].Slaves, 2) != 3.5 ||
		w3.GetMilitaryPrisoners("ardasha", "orestia") != 0 ||
		w3.GetCivilianCaptives("ardasha", "orestia") != 0.0 ||
		w3.GetMilitaryPrisoners("orestia", "ardasha") != 200 {
		t.Fatalf("siege liberation state mismatch")
	}
}

func TestReconcileCampaignForcesAndCollapsedNationCleanup(t *testing.T) {
	w := mustNewWorld(t, "orestia", "roman", 42, 50)
	w.Wars = append(w.Wars, MakePair("orestia", "kratos"), MakePair("orestia", "ardasha"))
	w.Nations["orestia"].StandingTroops = 6000
	w.Nations["orestia"].Fleet = 20
	c1 := &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "kratos", Objective: "raid", TroopsCommitted: 3000, FleetCommitted: 10, DistanceYears: 1, Terrain: "pass", GeneralName: "Marcus"}
	c2 := &Campaign{ID: "C2", AttackerID: "orestia", DefenderID: "ardasha", Objective: "raid", TroopsCommitted: 3000, FleetCommitted: 10, DistanceYears: 1, Terrain: "plain", GeneralName: "Marcus"}
	w.Campaigns = []*Campaign{c1, c2}

	// Simulate plague / desertion shrinking standing troops & fleet below combined campaign totals
	w.Nations["orestia"].StandingTroops = 3000
	w.Nations["orestia"].Fleet = 8
	w.ReconcileCampaignForces()

	if c1.TroopsCommitted+c2.TroopsCommitted > 3000 {
		t.Fatalf("combined troops %d exceeded standing 3000", c1.TroopsCommitted+c2.TroopsCommitted)
	}
	if c1.FleetCommitted+c2.FleetCommitted > 8 {
		t.Fatalf("combined fleet %d exceeded total 8", c1.FleetCommitted+c2.FleetCommitted)
	}

	// Collapsed nation cleans up wars, trade pacts, alliances, tributes, and campaigns
	w.Nations["kratos"].Alive = false
	w.Tributes["kratos"] = Tribute{Overlord: "orestia", Amount: 25.0}
	w.CleanupCollapsedNation("kratos")
	if w.AtWar("orestia", "kratos") {
		t.Fatalf("war with collapsed nation should be cleaned up")
	}
	if _, ok := w.Tributes["kratos"]; ok {
		t.Fatalf("tribute involving collapsed nation should be cleaned up")
	}
	for _, c := range w.Campaigns {
		if c.AttackerID == "kratos" || c.DefenderID == "kratos" {
			t.Fatalf("campaign involving collapsed nation remained: %+v", c)
		}
	}
}

func TestRulerLocationNotOrphanedWhenCapitalHumbled(t *testing.T) {
	w := mustNewWorld(t, "orestia", "roman", 42, 50)
	w.Wars = append(w.Wars, MakePair("orestia", "ardasha"))
	// Player is away marching on Ardasha while Ardasha finishes besieging Orestium
	playerCamp := &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "ardasha", Objective: "conquer_border", TroopsCommitted: 4000, DistanceYears: 1, Terrain: "plain", GeneralName: "Marcus", RulerPresent: true}
	enemySiege := &Campaign{ID: "C2", AttackerID: "ardasha", DefenderID: "orestia", Objective: "besiege_capital", TroopsCommitted: 7000, DistanceYears: 1, Terrain: "siege", GeneralName: "Artaphernes", Progress: 50.0}
	w.Nations["orestia"].RulerLocation = "C1"
	w.Campaigns = []*Campaign{playerCamp, enemySiege}

	fakeRes := BattleResult{AttackerID: "ardasha", DefenderID: "orestia", Terrain: "siege", WinnerSide: "attacker", RoundsFought: 1}
	ApplyBattleAndCampaignOutcome(w, enemySiege, fakeRes, NewRNG(1))

	if w.Nations["orestia"].RulerLocation != "capital" {
		t.Fatalf("expected player ruler_location reset to capital when war ended, got %q", w.Nations["orestia"].RulerLocation)
	}
	if len(w.Campaigns) != 0 {
		t.Fatalf("expected all war campaigns cleared, got %d", len(w.Campaigns))
	}
}

func TestSubordinateCommanderAssignmentAndSkillPenalty(t *testing.T) {
	w := mustNewWorld(t, "orestia", "macedonian", 42, 50)
	p := w.Nations["orestia"]
	p.StandingTroops = 12000
	w.Nations["ardasha"].StandingTroops = 6000

	ok1, _ := LaunchPlayerCampaign(w, "kratos", "raid", 3000, 0, false, "", false)
	if !ok1 {
		t.Fatalf("first campaign failed")
	}
	ok2, _ := LaunchPlayerCampaign(w, "ardasha", "raid", 6000, 0, false, "", false)
	if !ok2 {
		t.Fatalf("second campaign failed")
	}
	if len(w.Campaigns) != 2 {
		t.Fatalf("expected 2 campaigns, got %d", len(w.Campaigns))
	}
	if w.Campaigns[0].GeneralName != p.General.Name {
		t.Fatalf("first campaign should use main general %q, got %q", p.General.Name, w.Campaigns[0].GeneralName)
	}
	if w.Campaigns[1].GeneralName == p.General.Name {
		t.Fatalf("second simultaneous campaign should assign a distinct subordinate commander, got duplicate %q", w.Campaigns[1].GeneralName)
	}

	// Verify subordinate uses reduced skill in ResolveBattle
	events := BuildBattleEvents(w)
	var subEv *BattleEvent
	for i := range events {
		if events[i].Campaign.ID == w.Campaigns[1].ID {
			subEv = &events[i].Event
			break
		}
	}
	if subEv == nil {
		t.Fatalf("missing battle event for subordinate campaign")
	}
	var seenName string
	var seenSkill int
	ResolveBattle(w, *subEv, NewRNG(7), true, func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		seenName = me.CommanderName
		seenSkill = me.CommanderSkill
		return "phalanx_push"
	}, nil)
	if seenName != w.Campaigns[1].GeneralName {
		t.Fatalf("expected subordinate commander %q in battle, got %q", w.Campaigns[1].GeneralName, seenName)
	}
	wantSkill := max(4, p.General.Competence-2)
	if seenSkill != wantSkill {
		t.Fatalf("expected subordinate skill %d, got %d", wantSkill, seenSkill)
	}
}

func TestOffensiveNumericalSuperiorityAdvisesAttackOverShieldWall(t *testing.T) {
	// Reproduces Helium's 8,500 Macedonian Orestia vs 1,943 Ardasha on open plains
	me := BattleSideState{
		NationID:        "orestia",
		Name:            "Orestia",
		DoctrineID:      "macedonian",
		Troops:          8500,
		InitialTroops:   8500,
		Morale:          75.0,
		Training:        82.0,
		CommanderSkill:  8,
		CommanderTrait:  "Siegecraft",
		CommanderName:   "Marcus Valerios",
		RulerCommanding: true,
		Fortifications:  0.0,
	}
	enemy := BattleSideState{
		NationID:       "ardasha",
		Name:           "Ardasha",
		DoctrineID:     "persian",
		Troops:         1943,
		InitialTroops:  1943,
		Morale:         64.0,
		Training:       62.0,
		CommanderSkill: 7,
		CommanderTrait: "Aggressive",
		CommanderName:  "Artaphernes",
	}
	tacticID, adviceText := AdviseBattleTactic(me, enemy, "plain", 1, nil)
	if tacticID == "shield_wall" {
		t.Fatalf("general with 4.4:1 superiority on open plains should not advise shield_wall: %q (%s)", tacticID, adviceText)
	}
	if tacticID != "flank_cavalry" && tacticID != "phalanx_push" {
		t.Fatalf("expected aggressive tactic (flank_cavalry/phalanx_push), got %q (%s)", tacticID, adviceText)
	}
}

func TestPostBattleWoundedRecoveryNoteAndDrillArmyDeployedScaling(t *testing.T) {
	// 1. Post-battle recovery note when >= 100 lightly wounded/scattered player troops rejoin
	w := mustNewWorld(t, "orestia", "roman", 42, 50)
	w.Wars = append(w.Wars, MakePair("orestia", "ardasha"))
	camp := &Campaign{
		ID:              "C1",
		AttackerID:      "orestia",
		DefenderID:      "ardasha",
		Objective:       "raid",
		TroopsCommitted: 5000,
		DistanceYears:   1,
		Terrain:         "plain",
		GeneralName:     "Marcus Valerios",
	}
	w.Campaigns = []*Campaign{camp}
	res := BattleResult{
		AttackerID:     "orestia",
		DefenderID:     "ardasha",
		Terrain:        "plain",
		WinnerSide:     "attacker",
		AttackerLosses: 1200, // ~264 lightly wounded recover (> 100)
		DefenderLosses: 1500,
		RoundsFought:   3,
	}
	notes := ApplyBattleAndCampaignOutcome(w, camp, res, NewRNG(42))
	if !strings.Contains(strings.Join(notes, "\n"), "lightly wounded and scattered") {
		t.Fatalf("expected post-battle wounded recovery note, got: %v", notes)
	}

	// 2. DrillArmy scales gain when troops are deployed on campaign and reports deployed count
	wHome := mustNewWorld(t, "orestia", "roman", 42, 50)
	wAway := mustNewWorld(t, "orestia", "roman", 42, 50)
	wHome.Nations["orestia"].ArmyTraining = 50.0
	wAway.Nations["orestia"].ArmyTraining = 50.0
	wAway.Nations["orestia"].StandingTroops = 6000
	wAway.Campaigns = []*Campaign{{
		ID:              "C1",
		AttackerID:      "orestia",
		DefenderID:      "kratos",
		Objective:       "raid",
		TroopsCommitted: 4500,
		DistanceYears:   1,
		Terrain:         "pass",
		GeneralName:     "Marcus",
	}}

	okH, _ := DrillArmy(wHome.Nations["orestia"], wHome)
	okA, msgA := DrillArmy(wAway.Nations["orestia"], wAway)
	if !okH || !okA {
		t.Fatalf("DrillArmy failed: home=%v away=%v", okH, okA)
	}
	if !(wAway.Nations["orestia"].ArmyTraining < wHome.Nations["orestia"].ArmyTraining) {
		t.Fatalf("expected smaller training gain when 75%% deployed: away=%.2f vs home=%.2f",
			wAway.Nations["orestia"].ArmyTraining, wHome.Nations["orestia"].ArmyTraining)
	}
	if !strings.Contains(msgA, "deployed on campaign") {
		t.Fatalf("expected DrillArmy message to mention deployed troops, got %q", msgA)
	}
}

func TestAIDoesNotLaunchCampaignAndSignPeaceSameTurn(t *testing.T) {
	for seed := int64(1); seed <= 40; seed++ {
		w := mustNewWorld(t, "orestia", "roman", seed, 50)
		// Put several AI realms at war and financially strained to stress both launch & peace logic
		w.Wars = append(w.Wars, MakePair("ardasha", "kratos"), MakePair("solyma", "qart_melqart"))
		w.Nations["kratos"].StandingTroops = 1200
		w.Nations["ardasha"].StandingTroops = 7000
		w.Nations["solyma"].StandingTroops = 3000
		w.Nations["qart_melqart"].StandingTroops = 3000

		news := RunAIDiplomacyAndCampaigns(w, NewRNG(seed), nil, nil)
		// If a pair launched a campaign this turn, it must still be at war (not peaced out same turn)
		for _, line := range news {
			if strings.Contains(line, "dispatched ") && strings.Contains(line, " against ") {
				for _, c := range w.Campaigns {
					if !w.AtWar(c.AttackerID, c.DefenderID) {
						t.Fatalf("seed %d: active campaign for nations not at war", seed)
					}
				}
				// Verify no PEACE TREATY in same turn mentions the same two nations
				for _, pLine := range news {
					if !strings.Contains(pLine, "PEACE TREATY:") {
						continue
					}
					for _, a := range NationOrder {
						for _, b := range NationOrder {
							if a >= b {
								continue
							}
							na, nb := w.Nations[a].ShortName, w.Nations[b].ShortName
							if strings.Contains(line, na) && strings.Contains(line, nb) &&
								strings.Contains(pLine, na) && strings.Contains(pLine, nb) {
								t.Fatalf("seed %d: AI both dispatched campaign (%q) and signed peace (%q) same turn", seed, line, pLine)
							}
						}
					}
				}
			}
		}
	}
}

func TestSustainableTroopCapAndExactPopulationMathOnReturn(t *testing.T) {
	w := mustNewWorld(t, "veldria", "frontier", 42, 50)
	v := w.Nations["veldria"]
	o := w.Nations["orestia"]

	// Suppose Orestia has coin to ransom, is near its sustainable army ceiling, and Veldria enslaved 8,000 Orestian soldiers
	o.Treasury = 2000.0 // plenty of coin to ransom all 8,000
	sust := o.SustainableTroops(w)
	o.StandingTroops = max(1000, sust-1000)
	o.TroopCohorts = nil
	o.InitTroopCohorts()

	v.Policy.CaptivePolicy = "enslave"
	vSlavesBefore := v.Slaves
	w.CaptureMilitary("veldria", "orestia", 8000)
	if RoundTo(v.Slaves-vSlavesBefore, 2) != 8.0 {
		t.Fatalf("expected Veldria Slaves +8.0k on capture, got %.2f -> %.2f", vSlavesBefore, v.Slaves)
	}

	oTroopsBefore := o.StandingTroops
	oFreeBefore := o.FreePopulation()

	ok, msg := PrisonerExchangeAction(w, "orestia", "ransom_to_them", NewRNG(1))
	if !ok {
		t.Fatalf("ransom_to_them failed: %s", msg)
	}
	// Exact conservation on Veldria (slaves returned) and Orestia (capped at sustainable + excess to civilians)
	if RoundTo(v.Slaves-vSlavesBefore, 2) != 0.0 {
		t.Fatalf("Veldria Slaves should return to %.2f after full ransom, got %.2f", vSlavesBefore, v.Slaves)
	}
	addedArmy := o.StandingTroops - oTroopsBefore
	addedCivK := o.FreePopulation() - oFreeBefore
	if o.StandingTroops > sust {
		t.Fatalf("Orestia standing troops %d exceeded sustainable limit %d", o.StandingTroops, sust)
	}
	if addedArmy != 1000 {
		t.Fatalf("expected exactly 1,000 soldiers to rejoin ranks up to sustainable cap, got %d", addedArmy)
	}
	if RoundTo(addedCivK, 2) != 7.0 {
		t.Fatalf("expected 7,000 excess soldiers (7.0k) to become civilians, got %.2fk", addedCivK)
	}
	if !strings.Contains(msg, "demobilized as civilians") {
		t.Fatalf("expected ransom message to note excess soldiers demobilized as civilians, got: %q", msg)
	}
}

func TestOpposingArmiesInterceptInMeetingEngagement(t *testing.T) {
	// Veldria and Orestia marching against each other across the shared river route should intercept most of the time
	intercepts := 0
	const trials = 100
	for s := range trials {
		w := mustNewWorld(t, "veldria", "frontier", int64(500+s), 50)
		w.Wars = append(w.Wars, MakePair("veldria", "orestia"))
		c1 := &Campaign{ID: "C1", AttackerID: "veldria", DefenderID: "orestia", Objective: "conquer_border", TroopsCommitted: 4000, DistanceYears: 1, Terrain: "river", GeneralName: "Brenn"}
		c2 := &Campaign{ID: "C2", AttackerID: "orestia", DefenderID: "veldria", Objective: "conquer_border", TroopsCommitted: 4500, DistanceYears: 1, Terrain: "river", GeneralName: "Marcus"}
		w.Campaigns = []*Campaign{c1, c2}

		pairs := BuildBattleEventsWithInterceptions(w, NewRNG(int64(700+s)))
		if len(pairs) == 1 && pairs[0].Event.IsMeetingEngagement && pairs[0].CounterCampaign == c2 {
			intercepts++
			if pairs[0].Event.AttackerTroops != 4000 || pairs[0].Event.DefenderTroops != 4500 {
				t.Fatalf("meeting engagement troop counts mismatch: %d vs %d", pairs[0].Event.AttackerTroops, pairs[0].Event.DefenderTroops)
			}
		}
	}
	if intercepts < 80 {
		t.Fatalf("expected Veldria/Orestia river invasions to intercept >= 80/100 times, got %d", intercepts)
	}

	// Verify outcome dissolves loser's campaign while victor retains field initiative
	w := mustNewWorld(t, "veldria", "frontier", 99, 50)
	w.Wars = append(w.Wars, MakePair("veldria", "orestia"))
	w.Nations["veldria"].StandingTroops = 8000
	w.Nations["orestia"].StandingTroops = 2500
	c1 := &Campaign{ID: "C1", AttackerID: "veldria", DefenderID: "orestia", Objective: "conquer_border", TroopsCommitted: 7000, DistanceYears: 1, Terrain: "river", GeneralName: "Brenn", RulerPresent: true}
	c2 := &Campaign{ID: "C2", AttackerID: "orestia", DefenderID: "veldria", Objective: "besiege_capital", TroopsCommitted: 2000, DistanceYears: 1, Terrain: "river", GeneralName: "Marcus"}
	w.Nations["veldria"].RulerLocation = "C1"
	w.Campaigns = []*Campaign{c1, c2}

	pair := buildMeetingEngagementPair(w, c1, c2, "river")
	res := ResolveBattle(w, pair.Event, NewRNG(99), false, nil, nil)
	if !res.IsMeetingEngagement || res.WinnerSide != "attacker" {
		t.Fatalf("expected Veldria to win meeting engagement, got %+v", res)
	}
	notes := ApplyMeetingEngagementOutcome(w, c1, c2, res, NewRNG(99))
	if slices.Contains(w.Campaigns, c2) {
		t.Fatalf("defeated Orestia counter-campaign must be repulsed and removed")
	}
	if !slices.Contains(w.Campaigns, c1) || !(c1.Progress > 0) {
		t.Fatalf("victorious Veldria campaign should remain active with progress, got %+v", c1)
	}
	if !strings.Contains(strings.Join(notes, "\n"), "FIELD INTERCEPTION") {
		t.Fatalf("expected FIELD INTERCEPTION note, got %v", notes)
	}
}

func TestVeteranCareerArmyOutperformsGreenRecruits(t *testing.T) {
	vetWins := 0
	for s := range 60 {
		w := mustNewWorld(t, "orestia", "roman", int64(300+s), 50)
		atk := w.Nations["orestia"]
		dfn := w.Nations["ardasha"]
		dfn.DoctrineID = "roman"
		atk.ArmyTraining = 75.0
		dfn.ArmyTraining = 75.0
		atk.General.Competence = 7
		dfn.General.Competence = 7
		atk.General.Trait = "Tactician"
		dfn.General.Trait = "Tactician"
		atk.TroopCohorts = []TroopCohort{{Count: 5000, Term: "career", YearsServed: 15}}
		atk.StandingTroops = 5000
		dfn.TroopCohorts = []TroopCohort{{Count: 5000, Term: "short_term", YearsServed: 0}}
		dfn.StandingTroops = 5000

		ev := BattleEvent{
			CampaignID:          "C1",
			AttackerID:          "orestia",
			DefenderID:          "ardasha",
			Terrain:             "plain",
			AttackerTroops:      5000,
			DefenderTroops:      5000,
			IsMeetingEngagement: true,
		}
		res := ResolveBattle(w, ev, NewRNG(int64(400+s)), false, nil, nil)
		if res.AttackerVeteranBonus <= res.DefenderVeteranBonus+0.10 {
			t.Fatalf("expected strong veteran bonus edge: %.3f vs %.3f", res.AttackerVeteranBonus, res.DefenderVeteranBonus)
		}
		if res.WinnerSide == "attacker" {
			vetWins++
		}
	}
	if vetWins < 38 {
		t.Fatalf("expected 15-year career veterans to defeat equal green recruits >= 38/60 times, got %d", vetWins)
	}
}

func TestMilitiaCapabilityVariesByDoctrineAndCountryAndRespectsFortyPercentCap(t *testing.T) {
	w := mustNewWorld(t, "veldria", "frontier", 42, 50)
	v := w.Nations["veldria"]
	vCap := v.EstimateMilitiaCapability("conquer_border")
	if vCap.MaxPopFraction != MaxMilitiaPopFraction {
		t.Fatalf("expected Veldria+Frontier to hit %.1f%% cap, got %.3f", MaxMilitiaPopFraction*100, vCap.MaxPopFraction)
	}

	// Changing doctrine away from Frontier lowers capability on the same country
	v.DoctrineID = "roman"
	vRomCap := v.EstimateMilitiaCapability("conquer_border")
	v.DoctrineID = "carthaginian"
	vCarthCap := v.EstimateMilitiaCapability("conquer_border")
	v.DoctrineID = "frontier"
	if !(vCap.MaxPopFraction > vRomCap.MaxPopFraction && vRomCap.MaxPopFraction > vCarthCap.MaxPopFraction) {
		t.Fatalf("frontier must outclass other doctrines: frontier=%.3f roman=%.3f carth=%.3f",
			vCap.MaxPopFraction, vRomCap.MaxPopFraction, vCarthCap.MaxPopFraction)
	}
	if !(vCap.Effectiveness > vRomCap.Effectiveness && vRomCap.Effectiveness > vCarthCap.Effectiveness) {
		t.Fatalf("frontier effectiveness must be highest: %.2f > %.2f > %.2f",
			vCap.Effectiveness, vRomCap.Effectiveness, vCarthCap.Effectiveness)
	}

	// Non-frontier realms stay around 1.0-2.5% max and lower effectiveness
	for _, nid := range []string{"orestia", "thalassos", "solyma", "ardasha", "qart_melqart", "kratos"} {
		nc := w.Nations[nid].EstimateMilitiaCapability("conquer_border")
		if nc.MaxPopFraction > 0.025 {
			t.Fatalf("%s militia cap %.3f should be <= 0.025", nid, nc.MaxPopFraction)
		}
		if !(nc.Effectiveness < vCap.Effectiveness) {
			t.Fatalf("%s militia effectiveness %.2f should be below Veldria+Frontier %.2f", nid, nc.Effectiveness, vCap.Effectiveness)
		}
	}

	// Absolute 4% ceiling holds even on a 1-province capital last stand
	v.Provinces = 1
	lastStand := v.EstimateMilitiaCapability("besiege_capital")
	maxAllowed := int(v.FreePopulation() * 1000.0 * MaxMilitiaPopFraction)
	if lastStand.MaxPopFraction > MaxMilitiaPopFraction || lastStand.MaxTroops > maxAllowed {
		t.Fatalf("militia exceeded %.1f%% absolute cap: frac=%.4f troops=%d max=%d",
			MaxMilitiaPopFraction*100, lastStand.MaxPopFraction, lastStand.MaxTroops, maxAllowed)
	}

	// Cannot raise militia against a raid (only province conquest or capital siege)
	if ok, _ := RaiseMilitia(v, w, "raid", 1000); ok {
		t.Fatalf("militia must not be raisable for raids")
	}
	if ok, _ := RaiseMilitia(v, w, "naval_raid", 1000); ok {
		t.Fatalf("militia must not be raisable for naval raids")
	}
}

func TestMilitiaOneYearDurationHighMoraleRestrictedTacticsAndPopulationLoss(t *testing.T) {
	w := mustNewWorld(t, "veldria", "frontier", 77, 50)
	v := w.Nations["veldria"]
	k := w.Nations["kratos"] // Spartan elite with very high morale & training
	v.StandingTroops = 0     // pure militia defense!
	v.TroopCohorts = nil
	k.StandingTroops = 6000
	k.ArmyTraining = 95.0
	k.Stability = 95.0
	w.Wars = append(w.Wars, MakePair("kratos", "veldria"))
	camp := &Campaign{
		ID:              "C1",
		AttackerID:      "kratos",
		DefenderID:      "veldria",
		Objective:       "conquer_border",
		TroopsCommitted: 5000,
		DistanceYears:   1,
		Terrain:         "river",
		GeneralName:     k.General.Name,
	}
	w.Campaigns = append(w.Campaigns, camp)

	freeBeforeRaise := v.FreePopulation()
	okRaise, msgRaise := RaiseMilitia(v, w, "conquer_border", 6000)
	if !okRaise {
		t.Fatalf("RaiseMilitia failed: %s", msgRaise)
	}
	if RoundTo(freeBeforeRaise-v.FreePopulation(), 3) != 6.0 {
		t.Fatalf("raising 6,000 militia must draw 6.0k civilians, got -%.3fk", freeBeforeRaise-v.FreePopulation())
	}
	// Cannot raise twice in same year
	if ok2, _ := RaiseMilitia(v, w, "conquer_border", 1000); ok2 {
		t.Fatalf("should not allow raising militia twice in the same year")
	}

	ev := BuildBattleEvents(w)[0].Event
	if ev.DefenderMilitiaTroops != 6000 || ev.DefenderTroops != 0 {
		t.Fatalf("expected 0 regulars + 6000 militia in battle event, got %d + %d", ev.DefenderTroops, ev.DefenderMilitiaTroops)
	}

	// Verify militia side cannot use shield_wall / phalanx_push even if chooser tries, and starts with higher morale than invader
	sawRound1 := false
	res := ResolveBattle(w, ev, NewRNG(77), false, func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
		if rnd == 1 {
			sawRound1 = true
			if !(me.Morale > enemy.Morale) {
				t.Fatalf("militia morale (%.1f) must always be strictly higher than invader morale (%.1f)", me.Morale, enemy.Morale)
			}
			allowed := AllowedTacticsForSide(me)
			for _, forbidden := range []string{"phalanx_push", "shield_wall", "flank_cavalry", "feigned_retreat"} {
				if slices.Contains(allowed, forbidden) {
					t.Fatalf("militia must not be allowed tactic %q, got %v", forbidden, allowed)
				}
			}
		}
		// Deliberately try to pick a disallowed solid-line tactic to confirm ResolveBattle rejects it
		return "shield_wall"
	}, nil)
	_ = sawRound1
	if len(res.RoundReports) == 0 {
		t.Fatalf("expected at least 1 battle round")
	}
	for _, rr := range res.RoundReports {
		if rr.DefenderTactic == "shield_wall" || rr.DefenderTactic == "phalanx_push" ||
			rr.DefenderTactic == "flank_cavalry" || rr.DefenderTactic == "feigned_retreat" {
			t.Fatalf("militia executed forbidden skilled formation %q in round %d", rr.DefenderTactic, rr.RoundNum)
		}
	}
	if res.DefenderMilitiaInitial != 6000 || res.DefenderMilitiaLosses <= 0 {
		t.Fatalf("expected militia casualties recorded, got init=%d loss=%d", res.DefenderMilitiaInitial, res.DefenderMilitiaLosses)
	}

	// Apply battle outcome: militia losses reduce MilitiaTroops (and captured militia become invader's civilian captives)
	vProvBefore := v.Provinces
	vFreePreBattle := v.FreePopulation()
	ApplyBattleAndCampaignOutcome(w, camp, res, NewRNG(77))
	if v.MilitiaTroops >= 6000 {
		t.Fatalf("militia casualties must reduce active MilitiaTroops, still %d", v.MilitiaTroops)
	}
	if res.DefenderMilitiaCaptured > 0 {
		if w.GetCivilianCaptives("kratos", "veldria") <= 0 {
			t.Fatalf("captured militia should be tracked as civilian captives of invader")
		}
	}
	annexedLossK := vFreePreBattle - v.FreePopulation()
	if v.Provinces == vProvBefore && annexedLossK > 0.001 {
		t.Fatalf("without province conquest, battle should not double-subtract from civilian pool (lost %.3fk)", annexedLossK)
	}

	// Stand down at year's end: surviving militia return to civilians, MilitiaTroops resets to 0, must re-raise next year
	surviving := v.MilitiaTroops
	freeBeforeStandDown := v.FreePopulation()
	returned, standMsg := StandDownMilitia(v)
	if returned != surviving || v.MilitiaTroops != 0 || v.MilitiaRaisedThisYear {
		t.Fatalf("StandDownMilitia mismatch: returned=%d surviving=%d active=%d raised=%v", returned, surviving, v.MilitiaTroops, v.MilitiaRaisedThisYear)
	}
	if RoundTo(v.FreePopulation()-freeBeforeStandDown, 3) != RoundTo(float64(surviving)/1000.0, 3) {
		t.Fatalf("returning surviving militia must restore exact civilian headcount")
	}
	if surviving > 0 && !strings.Contains(standMsg, "stood down") {
		t.Fatalf("expected stand-down message, got %q", standMsg)
	}
	// Total civilian population permanently lost (excluding annexed border-province transfer) equals exact militia killed + captured
	permLostK := (freeBeforeRaise - v.FreePopulation()) - annexedLossK
	expectedLostK := float64(6000-surviving) / 1000.0
	if math.Abs(permLostK-expectedLostK) > 0.002 {
		t.Fatalf("militia population loss math mismatch: lost %.3fk vs expected %.3fk", permLostK, expectedLostK)
	}
}

func TestFrontierMilitiaOutperformsWeakNonFrontierMilitia(t *testing.T) {
	runTrials := func(defID, defDoc string) (wins int, avgAtkLoss float64) {
		const trials = 50
		totalAtkLoss := 0
		for s := range trials {
			w := mustNewWorld(t, defID, defDoc, int64(200+s), 50)
			dfn := w.Nations[defID]
			atk := w.Nations["orestia"]
			atk.StandingTroops = 4500
			atk.ArmyTraining = 76.0
			dfn.Fortifications = 30.0
			ev := BattleEvent{
				CampaignID:            "C1",
				AttackerID:            "orestia",
				DefenderID:            defID,
				Terrain:               "hills",
				AttackerTroops:        4500,
				DefenderTroops:        0,
				DefenderMilitiaTroops: 6000,
				Complicated:           true,
			}
			res := ResolveBattle(w, ev, NewRNG(int64(300+s)), false, nil, nil)
			if res.WinnerSide == "defender" {
				wins++
			}
			totalAtkLoss += res.AttackerLosses
		}
		return wins, float64(totalAtkLoss) / trials
	}

	frontierWins, frontierAtkLoss := runTrials("veldria", "frontier")
	carthWins, carthAtkLoss := runTrials("qart_melqart", "carthaginian")
	if !(frontierWins > carthWins || frontierAtkLoss > carthAtkLoss*1.25) {
		t.Fatalf("expected Frontier militia (wins=%d, avgAtkLoss=%.0f) to strongly outperform Carthaginian militia (wins=%d, avgAtkLoss=%.0f)",
			frontierWins, frontierAtkLoss, carthWins, carthAtkLoss)
	}
}

func TestRealmFallsWhenItsLastProvinceIsTaken(t *testing.T) {
	// A capital siege against a realm that still has provinces only humbles it (covered above).
	// Against a realm down to its last province, the same victory ends the realm.
	w := mustNewWorld(t, "veldria", "", 42, 50)
	orestia, veldria := w.Nations["orestia"], w.Nations["veldria"]
	orestia.StandingTroops = 8000
	veldria.StandingTroops = 600
	veldria.Fortifications = 48.0
	w.Nations["thalassos"].Provinces += veldria.Provinces - 1
	veldria.Provinces = 1
	w.NormalizeProvinces()
	w.Wars = append(w.Wars, MakePair("orestia", "veldria"))
	c := &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "veldria", Objective: "besiege_capital", TroopsCommitted: 8000, DistanceYears: 1, Terrain: "river", GeneralName: "Marcus Valerios"}
	w.Campaigns = append(w.Campaigns, c)
	before := orestia.Provinces

	ev := BuildBattleEvents(w)[0].Event
	res := ResolveBattle(w, ev, NewRNG(16), false, nil, nil)
	if res.WinnerSide != "attacker" {
		t.Fatalf("expected the besiegers to win, got %+v", res)
	}
	notes := strings.Join(ApplyBattleAndCampaignOutcome(w, c, res, NewRNG(16)), "\n")

	if !strings.Contains(notes, "REALM CONQUERED") || strings.Contains(notes, "HUMBLED") {
		t.Fatalf("expected the realm to be conquered, notes=%s", notes)
	}
	if veldria.Alive || veldria.ConqueredBy != "orestia" || veldria.Provinces != 0 {
		t.Fatalf("veldria should be dead and conquered by orestia: alive=%v by=%q provinces=%d", veldria.Alive, veldria.ConqueredBy, veldria.Provinces)
	}
	if !w.GameOver {
		t.Fatal("the player's realm fell, so the game should be over")
	}
	if orestia.Provinces != before+1 {
		t.Fatalf("orestia should gain the last province: %d -> %d", before, orestia.Provinces)
	}
	if left := w.ProvincesControlledBy("veldria"); len(left) != 0 {
		t.Fatalf("no province should still be marked as veldria's on the map, got %v", left)
	}
	if w.AtWar("orestia", "veldria") || slices.Contains(w.Campaigns, c) {
		t.Fatal("the war and the campaign should be over")
	}
	if !strings.Contains(strings.Join(w.Chronicle, "\n"), "has fallen") {
		t.Fatalf("the chronicle should record the fall, got %v", w.Chronicle)
	}

	// The year can still be played out for everyone else without the dead realm causing trouble.
	w2 := mustNewWorld(t, "orestia", "", 7, 50)
	ConquerRealm(w2, w2.Nations["ardasha"], w2.Nations["solyma"])
	for range 12 {
		SimulateYear(w2, SimulateOptions{})
	}
	if w2.Nations["solyma"].Alive {
		t.Fatal("a conquered realm must stay dead")
	}
}

// An army that finishes or abandons a campaign during the year is on the road home until the year
// ends. It must not also fight for the homeland against an invader who arrives later that year.
func TestReturningArmyDoesNotAlsoDefendHomeTheSameYear(t *testing.T) {
	returnedBeforeInvasion := 0
	for seed := int64(1); seed <= 12; seed++ {
		w := mustNewWorld(t, "orestia", "", seed, 50)
		p := w.Nations["orestia"]
		standing := p.StandingTroops
		w.RemoveTradePact("thalassos", "orestia")
		w.Wars = append(w.Wars, MakePair("thalassos", "orestia"))

		// The player's raid is first in the order of battles, so it is over before the invader arrives.
		if ok, msg := LaunchPlayerCampaign(w, "veldria", "raid", 4000, 0, false, "", false); !ok {
			t.Fatalf("launch: %s", msg)
		}
		w.Campaigns = append(w.Campaigns, &Campaign{
			ID: "E1", AttackerID: "thalassos", DefenderID: "orestia", Objective: "conquer_border",
			TroopsCommitted: 3500, DistanceYears: 1, Terrain: "hills", GeneralName: "Nikandros", SupplyLevel: 100,
		})
		homeAtStart := w.HomeTroops("orestia")
		if homeAtStart != standing-4000 {
			t.Fatalf("seed %d: home garrison should exclude the army sent away: %d of %d", seed, homeAtStart, standing)
		}

		invaderMet := -1
		raidOverFirst := false
		SimulateYear(w, SimulateOptions{
			MilitiaPrompt: func(ev BattleEvent, camp *Campaign, cap MilitiaCapability) int {
				if ev.AttackerID == "thalassos" {
					invaderMet = ev.DefenderTroops
					raidOverFirst = true
					for _, c := range w.Campaigns {
						if c.AttackerID == "orestia" {
							raidOverFirst = false
						}
					}
				}
				return 0
			},
		})
		if invaderMet < 0 {
			t.Fatalf("seed %d: the invader never arrived", seed)
		}
		if invaderMet > homeAtStart {
			t.Fatalf("seed %d: the invader met %d defenders, but only %d were at home when the raiders left", seed, invaderMet, homeAtStart)
		}
		if raidOverFirst {
			returnedBeforeInvasion++
		}
		// Next spring the survivors are home again and count as the garrison.
		if w.HomeTroops("orestia") != w.GarrisonAtHome("orestia") {
			t.Fatalf("seed %d: after the year ends, everyone not on campaign is at home", seed)
		}
	}
	if returnedBeforeInvasion == 0 {
		t.Fatal("the test never exercised the case it is about: a raid ending before the invader arrived")
	}
}

// A distant realm is a year's march away each way: no battle in the year the army sets out, and a
// full year on the road home after the campaign ends, during which the army is not at home.
func TestDistantCampaignTakesAYearThereAndAYearBack(t *testing.T) {
	w := distantWarWorld(t, 5)
	p := w.Nations["kratos"]
	p.Treasury, p.GrainStores = 2000, 250
	// Career soldiers, so that four-year levies going home do not empty the army mid-test.
	if ok, msg := SetServiceTerm(p, w, "career"); !ok {
		t.Fatalf("service term: %s", msg)
	}
	p.StandingTroops = 0
	p.TroopCohorts = nil
	if ok, msg := RecruitTroops(p, 6500); !ok {
		t.Fatalf("recruit: %s", msg)
	}
	p.Treasury, p.GrainStores = 2000, 250
	if ok, msg := LaunchPlayerCampaign(w, "ardasha", "raid", 4000, 0, false, "orestia", false); !ok {
		t.Fatalf("launch: %s", msg)
	}
	camp := w.Campaigns[len(w.Campaigns)-1]
	if !camp.IsDistant() || camp.MarchYearsLeft != 1 {
		t.Fatalf("Ardasha should be a year's march away: distance %d, march left %d", camp.DistanceYears, camp.MarchYearsLeft)
	}
	homeAfterLaunch := w.HomeTroops("kratos")

	foughtArdasha := func(s YearSummary) bool {
		for _, br := range s.BattleResults {
			if br.AttackerID == "kratos" && br.DefenderID == "ardasha" {
				return true
			}
		}
		return false
	}
	joined := func(s YearSummary) string { return strings.Join(s.PlayerNotes, "\n") }

	// Year 1: on the road. No battle.
	y1 := SimulateYear(w, SimulateOptions{})
	if foughtArdasha(y1) {
		t.Fatal("the army fought in the year it set out")
	}
	if !strings.Contains(joined(y1), "spent the year on the march toward Ardasha") {
		t.Fatalf("year 1 should report the march, got: %s", joined(y1))
	}
	if !slices.Contains(w.Campaigns, camp) || camp.MarchYearsLeft != 0 {
		t.Fatalf("after a year the army should have arrived: march left %d", camp.MarchYearsLeft)
	}

	// Year 2: it arrives and fights. When the campaign ends, the army turns for home.
	y2 := SimulateYear(w, SimulateOptions{})
	if !foughtArdasha(y2) {
		t.Fatal("the army should fight in its second year")
	}
	// The campaign may run on for a year or two; follow it until it ends.
	for extra := 0; slices.Contains(w.Campaigns, camp) && extra < 6; extra++ {
		y2 = SimulateYear(w, SimulateOptions{})
	}
	if slices.Contains(w.Campaigns, camp) {
		t.Fatal("the campaign never ended")
	}
	onRoad := w.TroopsOnRoadHome("kratos")
	if onRoad <= 0 {
		t.Fatalf("the survivors should be on the road home, notes: %s", joined(y2))
	}
	if !strings.Contains(joined(y2), "begun the long march home") {
		t.Fatalf("the year the campaign ends should report the march home, got: %s", joined(y2))
	}
	if home := w.HomeTroops("kratos"); home > p.StandingTroops-onRoad {
		t.Fatalf("soldiers on the road home must not count as at home: home %d, standing %d, on road %d", home, p.StandingTroops, onRoad)
	}
	if ok, _ := LaunchPlayerCampaign(w, "veldria", "raid", p.StandingTroops, 0, false, "", false); ok {
		t.Fatal("soldiers on the road home cannot be sent on another campaign")
	}
	_ = homeAfterLaunch

	// The following year is spent marching home; the spring after, the army is home.
	y3 := SimulateYear(w, SimulateOptions{})
	if w.TroopsOnRoadHome("kratos") != 0 {
		t.Fatal("after a year on the road the army should be home")
	}
	if !strings.Contains(joined(y3), "has come home from Ardasha") {
		t.Fatalf("year 3 should report the homecoming, got: %s", joined(y3))
	}
	if w.HomeTroops("kratos") != p.StandingTroops {
		t.Fatalf("everyone should be at home again: home %d of %d", w.HomeTroops("kratos"), p.StandingTroops)
	}
}

// A neighbour is a season's march away: the army fights the year it is sent.
func TestNeighbourCampaignFightsTheSameYear(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 5, 50)
	if ok, msg := LaunchPlayerCampaign(w, "veldria", "raid", 4000, 0, false, "", false); !ok {
		t.Fatalf("launch: %s", msg)
	}
	if w.Campaigns[len(w.Campaigns)-1].MarchYearsLeft != 0 {
		t.Fatal("a neighbour should need no year on the road")
	}
	y1 := SimulateYear(w, SimulateOptions{})
	fought := false
	for _, br := range y1.BattleResults {
		if br.AttackerID == "orestia" && br.DefenderID == "veldria" {
			fought = true
		}
	}
	if !fought {
		t.Fatal("an army sent against a neighbour should fight that year")
	}
	if w.TroopsOnRoadHome("orestia") != 0 {
		t.Fatal("an army returning from a neighbour is home by spring, not a year on the road")
	}
}

// A plan that goes by way of a realm that does not exist is refused, whoever it is aimed at.
func TestMarchingThroughNowhereIsRefused(t *testing.T) {
	refused := 0
	for _, from := range NationOrder {
		for _, to := range NationOrder {
			w, err := CreateNewWorld(from, "", 5, 50)
			if err != nil {
				t.Fatal(err)
			}
			CampaignCounsel(w, to, "raid", "nowhere", 1000, 0, false)
			if ok, why := LaunchPlayerCampaign(w, to, "raid", 1000, 0, false, "nowhere", false); !ok && strings.Contains(why, "no such realm") {
				refused++
			}
		}
	}
	if refused == 0 {
		t.Fatal("no plan came to the point of choosing a road")
	}
}

func TestLaunchPlayerCampaignRejectsInvalidObjective(t *testing.T) {
	w, err := CreateNewWorld("orestia", "roman", 42, 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "conquer_province", "conquer_capital", "naval_blockade", "bogus"} {
		if ok, msg := LaunchPlayerCampaign(w, "kratos", bad, 2000, 0, false, "", false); ok {
			t.Fatalf("expected LaunchPlayerCampaign to reject invalid objective %q, got ok=true (%s)", bad, msg)
		}
	}
}
