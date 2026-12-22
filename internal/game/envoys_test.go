package game

import (
	"strings"
	"testing"
)

func TestEveryRealmHasACunningTrait(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 1, 50)
	for id, n := range w.Nations {
		if n.Guile < 1 || n.Guile > 10 {
			t.Errorf("%s: cunning %d out of range", id, n.Guile)
		}
	}
	if w.Nations["qart_melqart"].Guile <= w.Nations["veldria"].Guile {
		t.Error("the plutocrats of Qart-Melqart should be more cunning than the clans of Veldria")
	}
	// A save from before the trait existed gets it on loading.
	w.Nations["kratos"].Guile = 0
	w.Normalize()
	if w.Nations["kratos"].Guile != defaultGuile["kratos"] {
		t.Error("loading should restore a missing cunning trait")
	}
}

// Gifts follow one rule for every realm, including the player.
func TestGiftsFollowOneRule(t *testing.T) {
	a := mustNewWorld(t, "orestia", "", 1, 50)
	b := mustNewWorld(t, "orestia", "", 1, 50)
	if ok, msg := DiplomacyAction(a, "veldria", "gift", NewRNG(1)); !ok {
		t.Fatalf("player gift: %s", msg)
	}
	SendGift(b, b.Nations["orestia"], b.Nations["veldria"])
	if a.Relations["orestia"]["veldria"] != b.Relations["orestia"]["veldria"] ||
		a.Nations["orestia"].Treasury != b.Nations["orestia"].Treasury ||
		a.Nations["veldria"].Treasury != b.Nations["veldria"].Treasury {
		t.Fatal("the player's gift and SendGift should have identical effects")
	}
}

// A computer-run realm's covert operations cost the same, do the same damage and carry the same
// risks as the player's.
func TestCovertOperationsAreTheSameForEveryRealm(t *testing.T) {
	asPlayer := mustNewWorld(t, "qart_melqart", "", 7, 50)
	asRival := mustNewWorld(t, "orestia", "", 7, 50)
	asPlayer.Nations["qart_melqart"].Treasury, asRival.Nations["qart_melqart"].Treasury = 500, 500

	ok, _ := RunCovertOperation(asPlayer, "thalassos", "sabotage_forts", NewFixedRNG(0.01, 0.99, 0.5), "")
	res := RunCovertOperationBy(asRival, "qart_melqart", "thalassos", "sabotage_forts", NewFixedRNG(0.01, 0.99, 0.5), "")
	if !ok || !res.Succeeded || res.Discovered {
		t.Fatalf("both should succeed unseen: player %v, rival %+v", ok, res)
	}
	if asPlayer.Nations["thalassos"].Fortifications != asRival.Nations["thalassos"].Fortifications {
		t.Fatal("the walls should suffer the same damage whoever sent the saboteurs")
	}
	if asPlayer.Nations["qart_melqart"].Treasury != asRival.Nations["qart_melqart"].Treasury {
		t.Fatal("the operation should cost the same whoever pays for it")
	}
	if res.Effect == "" || strings.Contains(res.Effect, "Your") {
		t.Fatalf("the effect should be told from outside: %q", res.Effect)
	}

	// Caught in the act: relations suffer, as they would for the player.
	before := asRival.Relations["qart_melqart"]["thalassos"]
	caught := RunCovertOperationBy(asRival, "qart_melqart", "thalassos", "foment_unrest", NewFixedRNG(0.99, 0.01, 0.5), "")
	if caught.Succeeded || !caught.Discovered {
		t.Fatalf("expected a failed, exposed plot: %+v", caught)
	}
	if asRival.Relations["qart_melqart"]["thalassos"] >= before {
		t.Fatal("an exposed plot should sour relations")
	}
}

func TestSabotageAgainstThePlayerIsReported(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 3, 50)
	qart, ore := w.Nations["qart_melqart"], w.Nations["orestia"]
	qart.Treasury = 600

	// Succeeds unseen: the player learns what happened but not who did it.
	envoyRNG := NewFixedRNG(0.01, 0.99, 0.5)
	told, did := aiCovert(w, qart, ore, "sabotage_forts", "", envoyRNG)
	note := strings.Join(told, " ")
	if !did || !strings.HasPrefix(note, "SABOTAGE:") || !strings.Contains(note, "No one knows who was behind it") || strings.Contains(note, "Qart-Melqart") {
		t.Fatalf("unseen sabotage should be reported without naming the culprit: %q", note)
	}
	// Fails and is caught: the player learns who, and keeps some of their coin.
	coin := ore.Treasury
	told, did = aiCovert(w, qart, ore, "foment_unrest", "", NewFixedRNG(0.99, 0.01, 0.5))
	note = strings.Join(told, " ")
	if !did || !strings.Contains(note, "Agents of Qart-Melqart were caught") {
		t.Fatalf("a caught plot should name the culprit: %q", note)
	}
	if ore.Treasury <= coin {
		t.Fatal("the victim should seize some of the plotters' coin")
	}
	// Fails unseen: nobody notices anything.
	told, did = aiCovert(w, qart, ore, "foment_unrest", "", NewFixedRNG(0.99, 0.99, 0.5))
	if note = strings.Join(told, " "); !did || note != "" {
		t.Fatalf("a plot that fails unseen should leave no report: %q", note)
	}
	// An exposed plot does not drag the player into war automatically.
	if w.AtWar("qart_melqart", "orestia") {
		t.Fatal("whether to answer sabotage with war is the player's decision")
	}
}

func TestProposalsToThePlayerTakeEffect(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 3, 50)
	vel, ore := w.Nations["veldria"], w.Nations["orestia"]

	var asked []EnvoyProposal
	yes := func(pr EnvoyProposal) bool { asked = append(asked, pr); return true }
	no := func(pr EnvoyProposal) bool { asked = append(asked, pr); return false }

	// Trade, accepted.
	notes := proposeTradeToPlayer(w, vel, ore, yes)
	if !w.HasTradePact("veldria", "orestia") || len(notes) != 1 || !strings.HasPrefix(notes[0], "ENVOYS:") {
		t.Fatalf("an accepted trade proposal should make a pact: %v", notes)
	}
	// Alliance, refused: no alliance, cooler relations, and they do not ask again for years.
	rel := w.Relations["veldria"]["orestia"]
	proposeAllianceToPlayer(w, vel, ore, no, "")
	if w.IsAllied("veldria", "orestia") || w.Relations["veldria"]["orestia"] >= rel {
		t.Fatal("a refused alliance should leave no alliance and cooler relations")
	}
	if vel.envoyMayAsk("alliance", w.Year+2) || !vel.envoyMayAsk("alliance", w.Year+5) {
		t.Fatal("after a refusal they should wait some years before asking again")
	}
	for _, pr := range asked {
		if pr.Title == "" || pr.Text == "" || pr.Accept == "" || pr.Refuse == "" || pr.FromID != "veldria" {
			t.Fatalf("a proposal must carry its full wording: %+v", pr)
		}
	}
}

// Over many games, realms use their envoys according to their character.
func TestRealmsUseEnvoysAccordingToTheirCharacter(t *testing.T) {
	counts := map[string]map[string]int{}
	envoyTrace = func(kind, actor, target string) {
		if counts[actor] == nil {
			counts[actor] = map[string]int{}
		}
		if strings.HasPrefix(kind, "covert:") {
			kind = "covert"
		}
		counts[actor][kind]++
	}
	defer func() { envoyTrace = nil }()

	sameYear := 0
	for seed := int64(1); seed <= 60; seed++ {
		w := mustNewWorld(t, "orestia", "", seed, 50)
		for w.Year <= 50 && !w.GameOver {
			designedBefore := map[string]bool{}
			for id, n := range w.Nations {
				designedBefore[id] = n.Design != nil
			}
			declaredBefore := map[string]int{}
			for id := range w.Nations {
				declaredBefore[id] = counts[id]["declare"]
			}
			SimulateYear(w, SimulateOptions{})
			for id, n := range w.Nations {
				// A realm that formed a design this year must not also have declared war this year.
				if !designedBefore[id] && n.Design != nil && counts[id]["declare"] > declaredBefore[id] {
					sameYear++
				}
			}
		}
	}
	if sameYear > 0 {
		t.Errorf("a realm that decides to prepare in secret should not declare war the same year (%d times)", sameYear)
	}

	covert := func(id string) int { return counts[id]["covert"] }
	if covert("qart_melqart") <= 3*covert("veldria") || covert("ardasha") <= 3*covert("kratos") {
		t.Errorf("the cunning should plot far more than the plain-dealing: %v", counts)
	}
	if covert("veldria") == 0 || covert("kratos") == 0 {
		t.Errorf("even plain-dealing realms should use agents now and then: %v", counts)
	}
	planned := func(id string) float64 {
		return float64(counts[id]["design"]) / float64(max(1, counts[id]["declare"]+counts[id]["design"]))
	}
	if planned("qart_melqart") < 2*planned("kratos") {
		t.Errorf("Qart-Melqart should prepare its wars in secret far more often than Kratos: %.2f vs %.2f", planned("qart_melqart"), planned("kratos"))
	}
	if counts["veldria"]["gift"]+counts["solyma"]["gift"] <= counts["kratos"]["gift"] {
		t.Errorf("friendly realms should give more gifts than unfriendly ones: %v", counts)
	}
	if counts["veldria"]["propose:trade"]+counts["solyma"]["propose:trade"]+counts["thalassos"]["propose:trade"] == 0 {
		t.Errorf("trading realms should propose trade to the player sometimes: %v", counts)
	}
}
