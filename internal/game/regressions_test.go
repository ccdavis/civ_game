package game

import (
	"strings"
	"testing"
)

// What an exposed plot leads to between two computer-run realms must reach the year's news.
func TestExposedPlotFalloutIsTold(t *testing.T) {
	// A torn alliance.
	w := mustNewWorld(t, "thalassos", "", 3, 50)
	qart, ard := w.Nations["qart_melqart"], w.Nations["ardasha"]
	qart.Treasury = 600
	w.Alliances = append(w.Alliances, MakePair("qart_melqart", "ardasha"))
	told, did := aiCovert(w, qart, ard, "foment_unrest", "", NewFixedRNG(0.99, 0.01, 0.99, 0.99))
	if !did || w.IsAllied("qart_melqart", "ardasha") {
		t.Fatalf("a caught plot against an ally should end the alliance: did=%v told=%q", did, told)
	}
	if !strings.Contains(strings.Join(told, "\n"), "Ardasha tore up its alliance with Qart-Melqart over the plot.") {
		t.Fatalf("the torn alliance should be told: %q", told)
	}

	// A war declared in answer.
	w = mustNewWorld(t, "thalassos", "", 3, 50)
	qart, kratos := w.Nations["qart_melqart"], w.Nations["kratos"]
	qart.Treasury = 600
	w.RemoveTradePact("qart_melqart", "kratos")
	w.SetRelation("qart_melqart", "kratos", -30)
	told, did = aiCovert(w, qart, kratos, "foment_unrest", "", NewFixedRNG(0.99, 0.01, 0.01, 0.01, 0.01, 0.01))
	if !did || !w.AtWar("qart_melqart", "kratos") {
		t.Fatalf("a warlike realm that catches the plotters should declare war: did=%v told=%q", did, told)
	}
	if !strings.Contains(strings.Join(told, "\n"), "WAR DECLARED! Enraged by the plot,") {
		t.Fatalf("the war should be told: %q", told)
	}
}

// The account of an undermining says what actually came of it.
func TestUnderminingSaysWhatCameOfIt(t *testing.T) {
	setup := func() (*WorldState, *Nation) {
		w := mustNewWorld(t, "thalassos", "", 3, 50)
		w.Nations["qart_melqart"].Treasury = 600
		w.RemoveTradePact("ardasha", "solyma")
		w.RemoveAlliance("ardasha", "solyma")
		w.Nations["ardasha"].Stability = 95
		return w, w.Nations["qart_melqart"]
	}
	run := func(w *WorldState) CovertResult {
		res := RunCovertOperationBy(w, "qart_melqart", "ardasha", "undermine_alliance", NewFixedRNG(0.01, 0.99, 0.99, 0.99, 0.99, 0.99), "solyma")
		if !res.Attempted || !res.Succeeded {
			t.Fatalf("the plot should succeed: %+v", res)
		}
		return res
	}

	w, _ := setup()
	w.Alliances = append(w.Alliances, MakePair("ardasha", "solyma"))
	w.SetRelation("ardasha", "solyma", 20)
	if res := run(w); w.IsAllied("ardasha", "solyma") || !strings.Contains(res.Effect, "broke the alliance") {
		t.Fatalf("a cold alliance should break and be told so: allied=%v effect=%q", w.IsAllied("ardasha", "solyma"), res.Effect)
	}

	w, _ = setup()
	w.Alliances = append(w.Alliances, MakePair("ardasha", "solyma"))
	w.SetRelation("ardasha", "solyma", 95)
	if res := run(w); !w.IsAllied("ardasha", "solyma") || strings.Contains(res.Effect, "broke the alliance") || !strings.Contains(res.Effect, "neither is likely to come to the other's aid") {
		t.Fatalf("a warm alliance should survive, strained, and be told so: allied=%v effect=%q", w.IsAllied("ardasha", "solyma"), res.Effect)
	}

	w, _ = setup()
	w.TradePacts = append(w.TradePacts, MakePair("ardasha", "solyma"))
	w.SetRelation("ardasha", "solyma", 10)
	if res := run(w); w.HasTradePact("ardasha", "solyma") || !strings.Contains(res.Effect, "ended their trade pact") {
		t.Fatalf("a lukewarm trade pact should end and be told so: pact=%v effect=%q", w.HasTradePact("ardasha", "solyma"), res.Effect)
	}

	w, _ = setup()
	w.SetRelation("ardasha", "solyma", 60)
	if res := run(w); strings.Contains(res.Effect, "alliance") || strings.Contains(res.Effect, "trade pact") || !strings.Contains(res.Effect, "against each other") {
		t.Fatalf("mere friends should only be set against each other: effect=%q", res.Effect)
	}
}

// An army recalled from a distant land marches home at full strength: its soldiers are not
// counted once in the field and once on the road.
func TestRecalledDistantArmyKeepsItsNumbers(t *testing.T) {
	for _, how := range []string{"recall", "peace"} {
		w := mustNewWorld(t, "orestia", "roman", 5, 50)
		ore := w.Nations["orestia"]
		ore.StandingTroops = 10000
		ore.Fleet = 20
		w.Wars = append(w.Wars, MakePair("orestia", "solyma"))
		c := &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "solyma", Objective: "raid", TroopsCommitted: 6000, FleetCommitted: 12, DistanceYears: 2, YearsAway: 1, Terrain: "plain", GeneralName: "Marcus"}
		w.Campaigns = append(w.Campaigns, c)
		if how == "recall" {
			w.RecallCampaign(c)
		} else {
			concludePeace(w, ore, w.Nations["solyma"])
		}
		if len(w.Campaigns) != 0 {
			t.Fatalf("%s: the campaign should be over", how)
		}
		if got := w.TroopsOnRoadHome("orestia"); got != 6000 {
			t.Fatalf("%s: 6,000 soldiers should be on the road home, got %d", how, got)
		}
		if got := w.FleetOnRoadHome("orestia"); got != 12 {
			t.Fatalf("%s: 12 warships should be sailing home, got %d", how, got)
		}
		if got := w.HomeTroops("orestia"); got != 4000 {
			t.Fatalf("%s: 4,000 soldiers should be at home, got %d", how, got)
		}
	}
}

// When one computer-run realm conquers another, the player hears of it.
func TestConquestBetweenOtherRealmsIsNews(t *testing.T) {
	conquests := 0
	for seed := int64(1); seed <= 12; seed++ {
		w := mustNewWorld(t, "thalassos", "", seed, 50)
		orestia, veldria := w.Nations["orestia"], w.Nations["veldria"]
		orestia.StandingTroops = 9000
		veldria.StandingTroops = 300
		veldria.Fortifications = 20.0
		veldria.MilitiaRaisedThisYear = true // no last-minute levy: the city is taken or it is not
		w.Nations["kratos"].Provinces += veldria.Provinces - 1
		veldria.Provinces = 1
		w.NormalizeProvinces()
		w.Wars = append(w.Wars, MakePair("orestia", "veldria"))
		w.Campaigns = append(w.Campaigns, &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "veldria", Objective: "besiege_capital", TroopsCommitted: 9000, DistanceYears: 1, Terrain: "river", GeneralName: "Marcus Valerios", SupplyLevel: 100})

		summary := SimulateYear(w, SimulateOptions{})
		if veldria.Alive {
			continue // peace was made first, or the siege failed
		}
		conquests++
		if !strings.Contains(strings.Join(summary.WorldNews, "\n"), "REALM CONQUERED") {
			t.Fatalf("seed %d: the fall of Veldria should be in the year's news: %q", seed, summary.WorldNews)
		}
	}
	if conquests == 0 {
		t.Fatal("Veldria never fell in twelve tries, so the news of a conquest was never checked")
	}
}

// Every battle the player has a side in is opened with BattleStart, including those the player
// began, so that nothing said about an earlier battle is carried into it.
func TestBattleStartOpensThePlayersOwnAttack(t *testing.T) {
	w := mustNewWorld(t, "orestia", "roman", 42, 50)
	w.Nations["orestia"].StandingTroops = 9000
	w.Wars = append(w.Wars, MakePair("orestia", "ardasha"))
	c := &Campaign{ID: "C1", AttackerID: "orestia", DefenderID: "ardasha", Objective: "raid", TroopsCommitted: 5000, DistanceYears: 1, Terrain: "plain", GeneralName: "Marcus Valerios", RulerPresent: true, SupplyLevel: 100}
	w.Nations["orestia"].RulerLocation = "C1"
	w.Campaigns = append(w.Campaigns, c)

	var order []string
	SimulateYear(w, SimulateOptions{
		BattleStart: func(ev BattleEvent) {
			if ev.AttackerID == "orestia" {
				order = append(order, "start")
			}
		},
		BattleAnnounce: func(ev BattleEvent, _ *Campaign) {
			if ev.AttackerID == "orestia" {
				order = append(order, "announce")
			}
		},
		TacticChooser: func(_, enemy BattleSideState, _ string, round int, _ []BattleRoundReport) string {
			if enemy.NationID == "ardasha" && round == 1 {
				order = append(order, "tactic")
			}
			return "phalanx_push"
		},
	})
	if len(order) < 2 || order[0] != "start" || order[len(order)-1] != "tactic" {
		t.Fatalf("the player's own attack should open with BattleStart and then ask for tactics: %v", order)
	}
}
