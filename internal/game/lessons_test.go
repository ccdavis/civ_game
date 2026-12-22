package game

import (
	"strings"
	"testing"
)

func TestRealmHoldsBackAfterThreeFailedAttacks(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 42, 50)
	thal, ore := w.Nations["thalassos"], w.Nations["orestia"]
	ore.ArmyTraining = 95
	thal.ArmyTraining = 40
	thal.StandingTroops = 12000
	ore.StandingTroops = 5000

	// The first two failures teach nothing yet: a realm attacks on hope.
	for i := 1; i <= 2; i++ {
		if note := RecordAttackOutcome(w, "thalassos", "orestia", false, true); note != "" {
			t.Fatalf("no lesson expected after %d failures, got %q", i, note)
		}
		if !ReadyToAttack(w, thal, ore, 9000) {
			t.Fatalf("after %d failures the realm should still attack freely", i)
		}
	}
	// The third does.
	note := RecordAttackOutcome(w, "thalassos", "orestia", false, true)
	if !strings.Contains(note, "failed three times running against Orestia") {
		t.Fatalf("expected a lesson line on the third failure, got %q", note)
	}
	if ReadyToAttack(w, thal, ore, 9000) {
		t.Fatal("badly out-drilled after three failures: the realm should hold back")
	}
	if !thal.IsChastened(w) {
		t.Fatal("the realm should count as chastened")
	}

	// Drilled to near parity and clearly more numerous, it may try again.
	thal.ArmyTraining = 88
	if !ReadyToAttack(w, thal, ore, 9000) {
		t.Fatal("near parity in drill and well ahead in numbers: the realm should attack again")
	}
	if ReadyToAttack(w, thal, ore, 5500) {
		t.Fatal("too few soldiers for a chastened realm")
	}
	// A fourth failure makes it warier still.
	RecordAttackOutcome(w, "thalassos", "orestia", false, true)
	if ReadyToAttack(w, thal, ore, 6500) {
		t.Fatal("after a fourth failure the realm should want a wider margin")
	}
	// A victory wipes the slate.
	RecordAttackOutcome(w, "thalassos", "orestia", true, false)
	thal.ArmyTraining = 40
	if !ReadyToAttack(w, thal, ore, 3000) || thal.FailedAttacksOn("orestia") != 0 {
		t.Fatal("a won attack should clear the run of failures")
	}
}

func TestChastenedRealmSendsNoArmyAndDrills(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 42, 50)
	thal, ore := w.Nations["thalassos"], w.Nations["orestia"]
	ore.ArmyTraining = 95
	ore.StandingTroops = 9000
	thal.ArmyTraining = 30
	thal.StandingTroops = 9000
	thal.Treasury = 400
	w.Wars = append(w.Wars, MakePair("thalassos", "orestia"))
	for range 3 {
		RecordAttackOutcome(w, "thalassos", "orestia", false, true)
	}

	// However the dice fall, no army marches on the realm that beat it three times.
	for seed := int64(1); seed <= 40; seed++ {
		RunAIDiplomacyAndCampaigns(w, NewRNG(seed), nil, nil)
		for _, c := range w.Campaigns {
			if c.AttackerID == "thalassos" && c.DefenderID == "orestia" {
				t.Fatalf("seed %d: a chastened, out-drilled realm sent an army anyway", seed)
			}
		}
	}

	// And it spends on drill instead. (Each year a realm sees to its army before its envoys.)
	thal.Treasury = 400
	before, coin := thal.ArmyTraining, thal.Treasury
	RunAIDomesticPolicy(thal, w, NewRNG(1))
	if thal.ArmyTraining <= before {
		t.Fatalf("expected the realm to drill: training %.1f -> %.1f", before, thal.ArmyTraining)
	}
	if thal.Treasury > coin-drillCost+0.01 {
		t.Fatalf("drill should cost coin: %.1f -> %.1f", coin, thal.Treasury)
	}

	// Its envoys are readier to make peace than those of a realm that has not been beaten.
	withLesson := EvaluatePeaceWillingness(w, "orestia", "thalassos", 0).WhiteScore
	thal.FailedAttacks = nil
	without := EvaluatePeaceWillingness(w, "orestia", "thalassos", 0).WhiteScore
	if withLesson <= without {
		t.Fatalf("a beaten realm should be readier for peace: %.1f vs %.1f", withLesson, without)
	}
}

func TestRealmAtPeaceKeepsItsSoldiersDrilled(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 42, 50)
	vel := w.Nations["veldria"]
	base := Doctrines[vel.DoctrineID].TrainingBase
	vel.ArmyTraining = base - 20
	vel.Treasury = 300
	RunAIDomesticPolicy(vel, w, NewRNG(1))
	if vel.ArmyTraining <= base-20 {
		t.Fatal("a realm at peace should drill soldiers that have fallen below its ordinary standard")
	}
	// At its ordinary standard and at peace, it saves its coin.
	vel.ArmyTraining = base
	vel.Treasury = 300
	vel.StandingTroops = 20000 // no recruiting, so any change in training would be drill
	RunAIDomesticPolicy(vel, w, NewRNG(1))
	if vel.ArmyTraining != base {
		t.Fatalf("no drill expected at the ordinary standard in peacetime: %.1f", vel.ArmyTraining)
	}
}

// beatenRealm sets up Thalassos at war with the player, three failed attacks behind it.
func beatenRealm(t *testing.T, thalDrill float64, thalTroops int) (*WorldState, *Nation, *Nation) {
	t.Helper()
	w := mustNewWorld(t, "orestia", "", 42, 50)
	thal, ore := w.Nations["thalassos"], w.Nations["orestia"]
	ore.ArmyTraining = 95
	ore.StandingTroops = 5000
	thal.ArmyTraining = thalDrill
	thal.StandingTroops = thalTroops
	thal.Stability = 70
	thal.GrainStores = 120
	w.Wars = append(w.Wars, MakePair("thalassos", "orestia"))
	for range 3 {
		RecordAttackOutcome(w, "thalassos", "orestia", false, true)
	}
	return w, thal, ore
}

func TestBeatenRealmSuesForPeaceAfterAVariableWait(t *testing.T) {
	waits := map[int]int{}
	for seed := int64(1); seed <= 60; seed++ {
		w, _, _ := beatenRealm(t, 30, 6000)
		asked := 0
		for year := 1; year <= 12 && asked == 0; year++ {
			w.Year = year
			RunAIDiplomacyAndCampaigns(w, NewRNG(seed*100+int64(year)), nil, func(pr EnvoyProposal) bool {
				if pr.Kind != "peace" {
					return false // other errands are not what this test is about
				}
				if pr.FromID != "thalassos" || !strings.Contains(pr.Text, "last 3 attacks") {
					t.Fatalf("unexpected offer: %+v", pr)
				}
				asked = year
				return true
			})
		}
		if asked == 0 {
			continue
		}
		waits[asked]++
		if w.AtWar("thalassos", "orestia") || w.TruceYears("thalassos", "orestia") < 4 {
			t.Fatalf("seed %d: accepted peace should end the war with a truce", seed)
		}
	}
	if waits[1] == 0 || len(waits) < 3 {
		t.Fatalf("the wait before suing for peace should vary from one year to several, got %v", waits)
	}
	total := 0
	for _, n := range waits {
		total += n
	}
	if total < 50 {
		t.Fatalf("a hopelessly outmatched realm should nearly always sue within twelve years, got %d of 60", total)
	}
}

func TestRefusedPeaceIsNotAskedAgainForSomeYears(t *testing.T) {
	w, thal, _ := beatenRealm(t, 30, 6000)
	var askedIn []int
	for year := 1; year <= 30; year++ {
		w.Year = year
		RunAIDiplomacyAndCampaigns(w, NewRNG(int64(year)), nil, func(pr EnvoyProposal) bool {
			if pr.Kind == "peace" {
				askedIn = append(askedIn, year)
			}
			return false
		})
	}
	if len(askedIn) < 2 {
		t.Fatalf("expected the realm to ask more than once over thirty years, asked in %v", askedIn)
	}
	for i := 1; i < len(askedIn); i++ {
		if gap := askedIn[i] - askedIn[i-1]; gap < 2 {
			t.Fatalf("asked again after only %d year(s): %v", gap, askedIn)
		}
	}
	if !w.AtWar("thalassos", "orestia") {
		t.Fatal("refusing must keep the war going")
	}
	if thal.PeaceRefusedUntil["orestia"] == 0 {
		t.Fatal("the refusal should be remembered")
	}
}

func TestBeatenRealmSometimesMarchesAgain(t *testing.T) {
	// Drilled to the edge of parity and far more numerous: its commanders may or may not judge
	// themselves ready, so over many tries it sometimes marches and sometimes holds.
	marched, sued := 0, 0
	for seed := int64(1); seed <= 80; seed++ {
		w, thal, _ := beatenRealm(t, 85, 12000)
		thal.Fleet = 110 // enough to carry them all
		RunAIDiplomacyAndCampaigns(w, NewRNG(seed), nil, func(pr EnvoyProposal) bool {
			if pr.Kind == "peace" {
				sued++
			}
			return false
		})
		for _, c := range w.Campaigns {
			if c.AttackerID == "thalassos" && c.DefenderID == "orestia" {
				marched++
				if c.TroopsCommitted < 9000 {
					t.Fatalf("a realm that marches again should come in strength, sent %d", c.TroopsCommitted)
				}
			}
		}
	}
	if marched < 8 || marched > 60 {
		t.Fatalf("expected the realm to march again sometimes but not always: %d of 80", marched)
	}
	if sued == 0 {
		t.Fatal("when it does not believe it can win, it should sometimes sue for peace instead")
	}
}

// A beaten realm judges its chances by the army it can land, not by the one it cannot carry.
func TestBeatenRealmCountsOnlyWhatItsShipsCarry(t *testing.T) {
	for seed := int64(1); seed <= 80; seed++ {
		w, thal, _ := beatenRealm(t, 85, 12000)
		thal.Fleet = 30
		RunAIDiplomacyAndCampaigns(w, NewRNG(seed), nil, func(EnvoyProposal) bool { return false })
		for _, c := range w.Campaigns {
			if c.AttackerID == "thalassos" && c.DefenderID == "orestia" {
				t.Fatalf("seed %d: with ships for 3,000 it should not attack 5,000 better soldiers: sent %d", seed, c.TroopsCommitted)
			}
		}
	}
}
