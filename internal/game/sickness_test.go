package game

import (
	"strings"
	"testing"
)

// sickArmy puts 4,000 of Kratos's soldiers in the field against Orestia for the given purpose.
func sickArmy(t *testing.T, seed int64, objective string, turns int) (*WorldState, *Campaign) {
	t.Helper()
	w := mustNewWorld(t, "kratos", "", seed, 50)
	k := w.Nations["kratos"]
	k.StandingTroops, k.TroopCohorts = 8000, nil
	k.InitTroopCohorts()
	w.Wars = append(w.Wars, MakePair("kratos", "orestia"))
	c := &Campaign{ID: "C1", AttackerID: "kratos", DefenderID: "orestia", Objective: objective, TroopsCommitted: 4000, DistanceYears: 1, TurnsActive: turns}
	w.Campaigns = []*Campaign{c}
	return w, c
}

// averageToll is the share of an army lost to disease in a year, and how often an epidemic strikes.
func averageToll(t *testing.T, objective string, turns int, prepare func(k *Nation)) (share, epidemics float64) {
	const tries = 1500
	for seed := int64(1); seed <= tries; seed++ {
		w, c := sickArmy(t, seed, objective, turns)
		if prepare != nil {
			prepare(w.Nations["kratos"])
		}
		w.campaignSickness()
		share += float64(c.DeadOfSickness) / 4000 / tries
		if c.SickThisYear > 0 {
			epidemics += 1.0 / tries
		}
	}
	return share, epidemics
}

// Raids are healthy, conquests lose a few in a hundred, and sieges are the great killers, more so the
// longer they last. Medicine and orderly camps save lives.
func TestSicknessFollowsTheKindOfCampaign(t *testing.T) {
	raid, _ := averageToll(t, "raid", 0, nil)
	conquest, _ := averageToll(t, "conquer_border", 0, nil)
	siege, early := averageToll(t, "besiege_capital", 0, nil)
	_, late := averageToll(t, "besiege_capital", 2, nil)
	if raid > 0.025 || conquest < 0.02 || conquest > 0.05 || siege < 0.045 || siege > 0.09 {
		t.Errorf("a year's toll is out of keeping with the history: raid %.3f, conquest %.3f, siege %.3f", raid, conquest, siege)
	}
	if late < early*1.4 {
		t.Errorf("epidemics should grow likelier as a siege drags on: %.3f then %.3f", early, late)
	}
	tended, _ := averageToll(t, "besiege_capital", 0, func(k *Nation) { k.Tech.Philosophy, k.DoctrineID = 4, "roman" })
	if tended > siege*0.6 {
		t.Errorf("physicians and orderly camps should save many: %.3f against %.3f", tended, siege)
	}
}

// The dead leave the campaign, the realm's strength and its ranks alike, and no one at home is lost.
func TestCampDeadAreCountedOnce(t *testing.T) {
	for seed := int64(1); seed <= 40; seed++ {
		w, c := sickArmy(t, seed, "besiege_capital", 1)
		k, home := w.Nations["kratos"], w.HomeTroops("kratos")
		player, _ := w.campaignSickness()
		ranks := 0
		for _, co := range k.TroopCohorts {
			ranks += co.Count
		}
		if c.TroopsCommitted+c.DeadOfSickness != 4000 || k.StandingTroops != 8000-c.DeadOfSickness || ranks != k.StandingTroops || w.HomeTroops("kratos") != home {
			t.Fatalf("seed %d: campaign %d, dead %d, standing %d, ranks %d, home %d", seed, c.TroopsCommitted, c.DeadOfSickness, k.StandingTroops, ranks, w.HomeTroops("kratos"))
		}
		if len(player) != 1 || !strings.Contains(player[0], "before the walls of Orestium") {
			t.Fatalf("the player should hear of it: %q", player)
		}
	}
}

// A plague takes the same share of the soldiers as of the people, wherever the soldiers are.
func TestPlagueStrikesTheArmyInProportion(t *testing.T) {
	struck := 0
	for seed := int64(1); seed <= 3000 && struck < 20; seed++ {
		w, c := sickArmy(t, seed, "raid", 0)
		k := w.Nations["kratos"]
		w.ReturningArmies = []ReturningArmy{{NationID: "kratos", From: "solyma", Troops: 2000, YearsLeft: 1}}
		people := k.Smallholders + k.UrbanFree + k.Slaves
		notes := strings.Join(RollRandomEvents(k, w, NewRNG(seed)), "\n")
		if !strings.Contains(notes, "PLAGUE") {
			continue
		}
		struck++
		share := 1 - (k.Smallholders+k.UrbanFree+k.Slaves)/people
		for name, left := range map[string]float64{
			"army": float64(k.StandingTroops) / 8000, "campaign": float64(c.TroopsCommitted) / 4000,
			"road home": float64(w.ReturningArmies[0].Troops) / 2000, "home": float64(w.HomeTroops("kratos")) / 2000,
		} {
			if d := (1 - left) - share; d > 0.002 || d < -0.002 {
				t.Fatalf("seed %d: the plague took %.1f%% of the people but %.1f%% of the soldiers (%s)", seed, share*100, (1-left)*100, name)
			}
		}
		if !strings.Contains(notes, FormatComma(8000-k.StandingTroops)+" soldiers") {
			t.Fatalf("the news should count the soldiers: %s", notes)
		}
	}
	if struck < 20 {
		t.Fatalf("only %d plagues to judge by", struck)
	}
}

// The sick miss the first round only: they add nothing to it and lose nothing in it, and every one is
// accounted for at the end.
func TestTheSickSitOutOneRound(t *testing.T) {
	const ourArmy = 4200 // Kratos fights better, so this is an even match
	event := func(sickA, sickD int) BattleEvent {
		return BattleEvent{AttackerID: "kratos", DefenderID: "orestia", Terrain: "plain", AttackerTroops: ourArmy, DefenderTroops: 6000,
			AttackerSick: sickA, DefenderSick: sickD, IsPlayerInvolved: true, PlayerSide: "attacker", PlayerAlreadyPresent: true}
	}
	wins := map[string]int{}
	for seed := int64(1); seed <= 400; seed++ {
		for name, ev := range map[string]BattleEvent{"well": event(0, 0), "ours sick": event(1200, 0), "theirs sick": event(0, 1700)} {
			w := mustNewWorld(t, "kratos", "", seed, 50)
			var ours, theirs []int
			res := ResolveBattle(w, ev, NewRNG(seed), false, func(me, enemy BattleSideState, terrain string, rnd int, prev []BattleRoundReport) string {
				ours, theirs = append(ours, me.Troops), append(theirs, enemy.Troops)
				if rnd > 1 && (me.Sick != 0 || enemy.Sick != 0) {
					t.Fatalf("no one should still be sick in round %d", rnd)
				}
				return "phalanx_push"
			}, nil)
			if ours[0] != ourArmy-ev.AttackerSick || theirs[0] != 6000-ev.DefenderSick {
				t.Fatalf("%s: round 1 should be fought without the sick: %d against %d", name, ours[0], theirs[0])
			}
			if first := res.RoundReports[0]; len(ours) > 1 {
				lost := ourArmy - ours[1]
				if lost < first.AttackerCasualties || lost > ourArmy-ev.AttackerSick {
					t.Fatalf("%s: in round 2 the sick should be back: %d there, %d fell", name, ours[1], first.AttackerCasualties)
				}
			}
			if res.WinnerSide == "attacker" {
				wins[name]++
			}
		}
	}
	if !(wins["ours sick"] < wins["well"] && wins["well"] < wins["theirs sick"]) {
		t.Fatalf("sickness should tell on the field: %v", wins)
	}
}

// Now and then men are laid up when battle comes, on either side, and it is told; more often in a siege
// than on a raid, and never most of an army.
func TestSicknessBeforeBattleIsOccasional(t *testing.T) {
	const tries = 2000
	laid := map[string]int{}
	for _, objective := range []string{"raid", "conquer_border", "besiege_capital"} {
		for seed := int64(1); seed <= tries; seed++ {
			w, c := sickArmy(t, seed, objective, 0)
			w.campaignSickness()
			ev := buildSingleCampaignBattlePair(w, c).Event
			if ev.AttackerSick > 0 {
				laid[objective]++
			}
			if ev.DefenderSick > 0 {
				laid["defending a "+objective]++
			}
			if ev.AttackerSick*2 > ev.AttackerTroops || ev.DefenderSick*5 > ev.DefenderTroops {
				t.Fatalf("too many sick: %d of %d, and %d of %d", ev.AttackerSick, ev.AttackerTroops, ev.DefenderSick, ev.DefenderTroops)
			}
			if (ev.AttackerSick > 0) != strings.Contains(ev.SickWords(), "of our soldiers are sick") {
				t.Fatalf("the player should be told: %+v %q", ev, ev.SickWords())
			}
			w.battleFought(c)
			if again := buildSingleCampaignBattlePair(w, c).Event; again.AttackerSick+again.DefenderSick != 0 {
				t.Fatal("the sick are back on duty after one battle")
			}
		}
	}
	if laid["raid"] < tries/20 || laid["raid"] > tries/5 || laid["besiege_capital"] < laid["raid"]*2 || laid["besiege_capital"] > tries/2 || laid["defending a besiege_capital"] < tries/20 {
		t.Fatalf("sickness before battle should be occasional: %v of %d", laid, tries)
	}
	t.Logf("%v of %d", laid, tries)
}
