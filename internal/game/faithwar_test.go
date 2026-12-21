package game

import (
	"strings"
	"testing"
)

func TestTempleStrikesOnlyWorkWhereTheStateLeansOnItsTemples(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 1, 50)
	if ok, why := CovertOpAvailable(w, "orestia", "veldria", "strike_temples"); ok || !strings.Contains(why, "too little sway") {
		t.Fatalf("Veldria's priests hold little sway, so striking its temples should not be offered: %v %q", ok, why)
	}
	for _, id := range []string{"ardasha", "solyma", "qart_melqart"} {
		if ok, why := CovertOpAvailable(w, "orestia", id, "strike_temples"); !ok {
			t.Fatalf("%s leans on its temples and should be open to this: %s", id, why)
		}
	}
	// A realm of our own faith cannot be preached to.
	w.Nations["veldria"].Religion.StateReligionID = w.Nations["orestia"].Religion.StateReligionID
	if ok, _ := CovertOpAvailable(w, "orestia", "veldria", "spread_faith"); ok {
		t.Fatal("missionaries have nothing to do in a realm that already holds to our faith")
	}

	// The blow lands harder the more the state leans on its temples.
	hit := func(sway float64) float64 {
		w := mustNewWorld(t, "orestia", "", 1, 50)
		sol := w.Nations["solyma"]
		sol.Religion.PriesthoodInfluence = sway
		before := sol.Stability
		res := RunCovertOperationBy(w, "orestia", "solyma", "strike_temples", NewFixedRNG(0.01, 0.99, 0.5, 0.5, 0.5), "")
		if !res.Succeeded {
			t.Fatalf("expected the raid to succeed: %+v", res)
		}
		if w.GetCapturedPriests("orestia", "solyma") < 2 {
			t.Fatal("the raiders should carry priests off")
		}
		return before - sol.Stability
	}
	if strong, weak := hit(85), hit(45); strong <= weak+2 {
		t.Fatalf("a state close to its temples should be shaken more: %.1f vs %.1f", strong, weak)
	}
}

func TestMissionariesFareWorseWhereThroneAndTempleAreClose(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 1, 50)
	open := EstimateCovertOdds(w, "orestia", "veldria", "spread_faith")
	closed := EstimateCovertOdds(w, "orestia", "ardasha", "spread_faith")
	if closed.SuccessChance >= open.SuccessChance-0.15 || closed.DetectOnSuccess <= open.DetectOnSuccess+0.20 {
		t.Fatalf("preaching in Ardasha should be much harder and riskier than in Veldria: %+v vs %+v", closed, open)
	}

	gain := func(target string) float64 {
		w := mustNewWorld(t, "orestia", "", 1, 50)
		faith := w.Nations["orestia"].Religion.StateReligionID
		before := w.Nations[target].Religion.FaithShares[faith]
		got, _ := spreadFaith(w.Nations["orestia"], w.Nations[target], NewFixedRNG(0.5))
		if after := w.Nations[target].Religion.FaithShares[faith]; after <= before {
			t.Fatalf("%s: the faith should have spread", target)
		}
		return got
	}
	if veldria, ardasha := gain("veldria"), gain("ardasha"); ardasha >= veldria*0.7 {
		t.Fatalf("converts should come more slowly in Ardasha than in Veldria: %.3f vs %.3f", ardasha, veldria)
	}
}

func TestFifthColumnDependsOnShareAndZealAndIsNeverCertain(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 1, 50)
	ore, ard, vel := w.Nations["orestia"], w.Nations["ardasha"], w.Nations["veldria"]
	flame := ard.Religion.StateReligionID
	hearth := vel.Religion.StateReligionID

	setShare := func(faith string, share float64) {
		ore.Religion.FaithShares = map[string]float64{ore.Religion.StateReligionID: 1 - share, faith: share}
	}
	setShare(flame, 0.05)
	if FifthColumnChance(ard, ore) != 0 {
		t.Fatal("a handful of co-religionists is no fifth column")
	}
	setShare(flame, 0.20)
	zealous := FifthColumnChance(ard, ore)
	setShare(hearth, 0.20)
	placid := FifthColumnChance(vel, ore)
	if zealous < 0.25 || zealous > 0.55 || placid > zealous/4 {
		t.Fatalf("the Eternal Flame should breed a fifth column far more readily than Hearth & River: %.2f vs %.2f", zealous, placid)
	}
	setShare(flame, 0.45)
	if c := FifthColumnChance(ard, ore); c > 0.55 {
		t.Fatalf("it should never be close to certain: %.2f", c)
	}

	// When it does happen, the walls count for less but never much worse than no walls, and
	// reprisals follow.
	setShare(flame, 0.30)
	happened := 0
	for seed := int64(1); seed <= 400; seed++ {
		w := mustNewWorld(t, "orestia", "", 1, 50)
		ore, ard := w.Nations["orestia"], w.Nations["ardasha"]
		ore.Religion.FaithShares = map[string]float64{ore.Religion.StateReligionID: 0.70, flame: 0.30}
		stab, regs := ore.Stability, 3000
		factor, note := fifthColumn(w, ard, ore, &regs, NewRNG(seed))
		if note == "" {
			if factor != 1.0 {
				t.Fatal("no fifth column, so the walls should count in full")
			}
			continue
		}
		happened++
		if factor > 0.75 || factor < -0.21 {
			t.Fatalf("the walls' value should fall to between a little below nothing and three quarters: %.2f", factor)
		}
		if ore.Religion.FaithShares[flame] >= 0.30 || ore.Stability >= stab {
			t.Fatal("reprisals should thin that faith and unsettle the realm")
		}
		if regs < 2700 {
			t.Fatalf("a barracks fire should cost only a few in every hundred soldiers: %d left of 3000", regs)
		}
		if !strings.Contains(note, "FIFTH COLUMN") || !strings.Contains(note, "reprisals") {
			t.Fatalf("the account should tell of the act and the reprisals: %q", note)
		}
	}
	if happened < 150 || happened > 260 {
		t.Fatalf("with three in ten of the people following a zealous faith it should happen about half the time: %d of 400", happened)
	}
}

// A betrayed wall is worth no more to the defender than no wall, and not much less.
func TestBetrayedWallsCancelWhatWallsGive(t *testing.T) {
	wins := func(forts, betrayed float64) int {
		n := 0
		for seed := int64(1); seed <= 300; seed++ {
			w := mustNewWorld(t, "orestia", "", seed, 50)
			w.Wars = append(w.Wars, MakePair("ardasha", "orestia"))
			w.Nations["orestia"].Fortifications = forts
			c := &Campaign{ID: "E1", AttackerID: "ardasha", DefenderID: "orestia", Objective: "conquer_border", TroopsCommitted: 7000, DistanceYears: 1, Terrain: "plain", GeneralName: "Artaphernes", SupplyLevel: 100}
			w.Campaigns = append(w.Campaigns, c)
			ev := BuildBattleEvents(w)[0].Event
			ev.WallsBetrayed = betrayed
			if ResolveBattle(w, ev, NewRNG(seed), false, nil, nil).WinnerSide == "attacker" {
				n++
			}
		}
		return n
	}
	walls, betrayedWalls, noWalls := wins(80, 0), wins(80, 1.0), wins(10, 0)
	if betrayedWalls <= walls {
		t.Fatalf("betrayal should help the attacker: %d wins with sound walls, %d with betrayed ones", walls, betrayedWalls)
	}
	if betrayedWalls > noWalls+25 {
		t.Fatalf("betrayed walls should be worth about as much as almost none: %d attacker wins against %d with ruined walls", betrayedWalls, noWalls)
	}
}

func TestZealousForeignFaithBreedsStrifeEvenWhereTheStateIsIndifferent(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 1, 50)
	vel := w.Nations["veldria"] // priests of little sway, a tolerant faith
	state := vel.Religion.StateReligionID
	vel.Religion.FaithShares = map[string]float64{state: 0.72, "flame_ardasha": 0.28}
	zealous, worst := religiousStrife(vel)
	if zealous < 1.0 || worst != "flame_ardasha" {
		t.Fatalf("a zealous foreign faith held by more than a quarter should cause real strife: %.2f %q", zealous, worst)
	}
	vel.Religion.FaithShares = map[string]float64{state: 0.72, "saronian_civic": 0.28}
	if placid, _ := religiousStrife(vel); placid > zealous/3 {
		t.Fatalf("an easy-going foreign faith should cause little: %.2f", placid)
	}
}

func TestMissionaryFaithsSendPreachersAbroad(t *testing.T) {
	missions := map[string]int{}
	strikes := 0
	envoyTrace = func(kind, actor, target string) {
		if kind == "covert:spread_faith" {
			missions[actor]++
		}
		if kind == "covert:strike_temples" {
			strikes++
		}
	}
	defer func() { envoyTrace = nil }()
	for seed := int64(1); seed <= 10; seed++ {
		w := mustNewWorld(t, "orestia", "", seed, 50)
		for w.Year <= 50 && !w.GameOver {
			SimulateYear(w, SimulateOptions{})
		}
	}
	if missions["ardasha"] == 0 || missions["solyma"] == 0 || missions["qart_melqart"] == 0 {
		t.Fatalf("realms with strong priests and a travelling faith should send missions: %v", missions)
	}
	if missions["veldria"]+missions["thalassos"] > (missions["ardasha"]+missions["solyma"])/4 {
		t.Fatalf("easy-going faiths should rarely send missions: %v", missions)
	}
	if strikes == 0 {
		t.Fatal("somebody should strike at temples in ten games")
	}
}

func TestFifthColumnDoesNotBurnAnEmptyBarracks(t *testing.T) {
	for seed := int64(1); seed <= 300; seed++ {
		w := mustNewWorld(t, "orestia", "", 1, 50)
		ore, ard := w.Nations["orestia"], w.Nations["ardasha"]
		ore.Religion.FaithShares = map[string]float64{ore.Religion.StateReligionID: 0.65, ard.Religion.StateReligionID: 0.35}
		none := 0
		if _, note := fifthColumn(w, ard, ore, &none, NewRNG(seed)); strings.Contains(note, "barracks") {
			t.Fatalf("with no soldiers at home there is no barracks fire to report: %q", note)
		}
	}
}
