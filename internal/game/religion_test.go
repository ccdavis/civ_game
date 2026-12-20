package game

import (
	"math"
	"strings"
	"testing"
)

func TestEveryCountryHasDistinctTemplesSharedBranchesAndMultiFaiths(t *testing.T) {
	w := mustNewWorld(t, "orestia", "", 42, 50)
	for nid, n := range w.AllNations() {
		spec, ok := Religions[n.Religion.StateReligionID]
		if !ok {
			t.Fatalf("%s has invalid StateReligionID %q", nid, n.Religion.StateReligionID)
		}
		if n.Religion.PriesthoodName == "" {
			t.Fatalf("%s missing priesthood name", nid)
		}
		sum := 0.0
		for _, sh := range n.Religion.FaithShares {
			sum += sh
		}
		if math.Abs(sum-1.0) > 0.002 {
			t.Fatalf("%s faith shares sum %.4f != 1.0", nid, sum)
		}
		if len(n.Religion.FaithShares) < 2 {
			t.Fatalf("%s should host more than one faith, got %+v", nid, n.Religion.FaithShares)
		}
		_ = spec
	}

	// Shared Saronian parent across Thalassos, Orestia, and Kratos with distinct branches
	if !ReligionsShareParent(w.Nations["thalassos"].Religion.StateReligionID, w.Nations["orestia"].Religion.StateReligionID) ||
		!ReligionsShareParent(w.Nations["orestia"].Religion.StateReligionID, w.Nations["kratos"].Religion.StateReligionID) {
		t.Fatalf("Thalassos, Orestia, and Kratos should share the Saronian parent religion")
	}
	if w.Nations["thalassos"].Religion.StateReligionID == w.Nations["kratos"].Religion.StateReligionID {
		t.Fatalf("Thalassos and Kratos should have distinct Saronian branches")
	}

	// Contrast low-influence tolerant Veldria with high-influence monotheistic intolerant Solyma & Ardasha
	vRel := Religions[w.Nations["veldria"].Religion.StateReligionID]
	sRel := Religions[w.Nations["solyma"].Religion.StateReligionID]
	aRel := Religions[w.Nations["ardasha"].Religion.StateReligionID]
	if vRel.Intolerant || vRel.Monotheistic || !(w.Nations["veldria"].Religion.PriesthoodInfluence < 40.0) {
		t.Fatalf("Veldria should be low-influence tolerant polytheistic")
	}
	if !sRel.Monotheistic || !sRel.Intolerant || sRel.ScholarRelation != "unified" {
		t.Fatalf("Solyma should be monotheistic, intolerant, with unified priest-scholars")
	}
	if !aRel.Monotheistic || !aRel.Intolerant || !aRel.OpposesMedicine || !aRel.UrgesConquest {
		t.Fatalf("Ardasha should be monotheistic, intolerant, conquest-urging, and opposing secular medicine")
	}
}

func TestPopularTempleSelfFundingAndScholarPriestDynamics(t *testing.T) {
	// 1. Ardasha opposes secular medicine (Philosophy) & clinics measurably cut popular offerings
	w := mustNewWorld(t, "ardasha", "", 19, 50)
	ard := w.Nations["ardasha"]
	ard.Tech.Focus = "philosophy"
	ard.Policy.TechPatronage = "generous"
	ard.Tech.Philosophy = 0

	mult0, note0 := ReligiousTechModifier(ard, "philosophy")
	if !(mult0 < 0.85) || !strings.Contains(note0, "secular medicine") {
		t.Fatalf("Ardasha priests should oppose secular philosophy/medicine: mult=%.2f note=%q", mult0, note0)
	}

	RunAnnualReligion(ard, w, NewRNG(1), "Normal", 1.0)
	offeringsNoClinics := ard.Religion.LastPopularOfferings
	if offeringsNoClinics <= 0 {
		t.Fatalf("expected positive popular temple offerings, got %.2f", offeringsNoClinics)
	}

	ard.Tech.Philosophy = 3
	RunAnnualReligion(ard, w, NewRNG(2), "Normal", 1.0)
	offeringsWithClinics := ard.Religion.LastPopularOfferings
	if !(offeringsWithClinics < offeringsNoClinics) {
		t.Fatalf("secular medicine clinics should reduce temple healing offerings: %.1f -> %.1f", offeringsNoClinics, offeringsWithClinics)
	}

	// Self-funding sanctuary expansion when TempleWealth >= 85
	ard.Religion.TempleWealth = 100.0
	netBefore := ard.Religion.TempleNetwork
	RunAnnualReligion(ard, w, NewRNG(3), "Normal", 1.0)
	if !(ard.Religion.TempleNetwork > netBefore) {
		t.Fatalf("wealthy temples should self-fund sanctuary expansion: %.1f -> %.1f", netBefore, ard.Religion.TempleNetwork)
	}

	// 2. Solyma unites priests & scholars -> high satisfaction boosts Philosophy research!
	w2 := mustNewWorld(t, "solyma", "", 21, 50)
	sol := w2.Nations["solyma"]
	sol.Religion.PriesthoodSatisfaction = 85.0
	multSol, _ := ReligiousTechModifier(sol, "philosophy")
	if !(multSol > 1.12) {
		t.Fatalf("Solyma's unified priest-scholars should boost Philosophy research, got mult=%.2f", multSol)
	}
}

func TestPriesthoodMoraleStabilityRequestsConversionAndAdoption(t *testing.T) {
	w := mustNewWorld(t, "ardasha", "", 55, 50)
	ard := w.Nations["ardasha"]
	ore := w.Nations["orestia"]

	// 1. Happy pious priesthood + Sacred Rites boosts battle morale; furious priesthood hurts it
	ard.Religion.PriesthoodSatisfaction = 85.0
	ard.Religion.RitesHeldThisYear = true
	posMorale := ReligiousBattleMoraleBonus(ard, ore)
	ard.Religion.PriesthoodSatisfaction = 15.0
	ard.Religion.RitesHeldThisYear = false
	negMorale := ReligiousBattleMoraleBonus(ard, ore)
	if !(posMorale >= 5.0) || !(negMorale <= -3.0) {
		t.Fatalf("expected strong positive (%.1f) and negative (%.1f) religious battle morale", posMorale, negMorale)
	}

	// 2. Fulfilling donation & temple project requests
	ard.Treasury = 300.0
	ard.Religion.PriesthoodSatisfaction = 50.0
	ard.Religion.PendingRequest = &ReligiousRequest{Kind: "donation", Title: "Offering", CoinCost: 40.0, YearsLeft: 2}
	okD, msgD := AnswerReligiousRequestAction(ard, w, true)
	if !okD || ard.Religion.PendingRequest != nil || !(ard.Religion.PriesthoodSatisfaction > 50.0) {
		t.Fatalf("donation request accept failed: ok=%v msg=%q", okD, msgD)
	}

	// 3. Conquest urge fulfilled on border conquest + conquered population blends foreign faith
	ard.Religion.PendingRequest = &ReligiousRequest{Kind: "conquest_urge", Title: "Conquer Orestia", TargetNationID: "orestia", YearsLeft: 3}
	oreShareBefore := ard.Religion.FaithShares[ore.Religion.StateReligionID]
	ard.Religion.BlendForeignPopulation(ore.Religion.StateReligionID, 12.0, ard.TotalPopulation()+12.0)
	if !(ard.Religion.FaithShares[ore.Religion.StateReligionID] > oreShareBefore) {
		t.Fatalf("conquered foreign population should raise minority faith share")
	}
	urgeMsg := CheckConquestUrgeFulfilled(w, ard, ore)
	if !strings.Contains(urgeMsg, "SACRED MANDATE FULFILLED") || ard.Religion.PendingRequest != nil {
		t.Fatalf("expected conquest mandate fulfillment, got %q", urgeMsg)
	}

	// 4. Slow missionary conversion & rare state religion adoption (blocked < 30%, allowed >= 30%)
	stateBefore := ard.Religion.StateFaithShare()
	okM, msgM := MissionaryEffortAction(ard, w, NewRNG(7))
	if !okM || !(ard.Religion.StateFaithShare() > stateBefore) {
		t.Fatalf("missionary effort failed: ok=%v msg=%q", okM, msgM)
	}
	if okA, _ := AdoptStateReligionAction(ard, w, "saronian_augury"); okA {
		t.Fatalf("must not adopt minority faith below 30%%")
	}
	ard.Religion.FaithShares["saronian_augury"] = 0.35
	ard.Religion.FaithShares["flame_ardasha"] = 0.55
	ard.Religion.FaithShares["solymic_solar"] = 0.10
	ard.Religion.NormalizeShares()
	stabPreAdopt := ard.Stability
	okAdopt, msgAdopt := AdoptStateReligionAction(ard, w, "saronian_augury")
	if !okAdopt || ard.Religion.StateReligionID != "saronian_augury" || !(ard.Stability < stabPreAdopt-10.0) {
		t.Fatalf("expected state religion adoption with heavy stability hit: ok=%v msg=%q", okAdopt, msgAdopt)
	}
}

func TestTempleRaidStealsWealthCapturesPriestsAndPremiumRansom(t *testing.T) {
	// 1. Successful raids can hit temples, steal TempleWealth, capture priests, and anger the defender's priesthood
	w := mustNewWorld(t, "kratos", "", 77, 50)
	atk := w.Nations["kratos"]
	dfn := w.Nations["ardasha"]
	w.Wars = append(w.Wars, MakePair(atk.ID, dfn.ID))
	dfn.Religion.TempleWealth = 160.0
	dfn.Religion.TempleNetwork = 75.0
	dfn.Religion.PriesthoodSatisfaction = 72.0

	var templeRaided bool
	var capturedPriests int
	for seed := int64(1); seed <= 30; seed++ {
		wealthBefore := dfn.Religion.TempleWealth
		netBefore := dfn.Religion.TempleNetwork
		satBefore := dfn.Religion.PriesthoodSatisfaction
		treasBefore := atk.Treasury
		camp := &Campaign{
			ID:              "raid-test",
			AttackerID:      atk.ID,
			DefenderID:      dfn.ID,
			Objective:       "raid",
			TroopsCommitted: 1500,
			Terrain:         "plains",
		}
		res := BattleResult{
			AttackerID:     atk.ID,
			DefenderID:     dfn.ID,
			WinnerSide:     "attacker",
			AttackerLosses: 80,
			DefenderLosses: 200,
		}
		notes := ApplyBattleAndCampaignOutcome(w, camp, res, NewRNG(seed))
		joined := strings.Join(notes, "\n")
		if strings.Contains(joined, "TEMPLE RAIDED!") && w.GetCapturedPriests(atk.ID, dfn.ID) > 0 {
			templeRaided = true
			capturedPriests = w.GetCapturedPriests(atk.ID, dfn.ID)
			if !(dfn.Religion.TempleWealth < wealthBefore) {
				t.Fatalf("expected temple raid to steal TempleWealth: before=%.1f after=%.1f", wealthBefore, dfn.Religion.TempleWealth)
			}
			if !(dfn.Religion.TempleNetwork < netBefore) {
				t.Fatalf("expected temple raid to damage TempleNetwork: before=%.1f after=%.1f", netBefore, dfn.Religion.TempleNetwork)
			}
			if !(atk.Treasury > treasBefore) {
				t.Fatalf("expected raider treasury to increase from raid + temple loot")
			}
			if !(dfn.Religion.PriesthoodSatisfaction < satBefore-5.0) {
				t.Fatalf("expected defender priesthood satisfaction to drop sharply: before=%.1f after=%.1f", satBefore, dfn.Religion.PriesthoodSatisfaction)
			}
			break
		}
	}
	if !templeRaided || capturedPriests <= 0 {
		t.Fatalf("expected a temple raid capturing priests within 30 deterministic seeds")
	}

	// 2. Premium ransom rate: priests ransom for vastly more per person than soldiers, and TempleWealth helps pay!
	// Compare 10 priests vs 10 soldiers
	wRate := mustNewWorld(t, "kratos", "", 88, 50)
	wRate.CapturePriests("kratos", "ardasha", 10)
	wRate.Nations["ardasha"].Treasury = 15.0 // Low treasury, but TempleWealth helps cover priest ransom!
	wRate.Nations["ardasha"].Religion.TempleWealth = 140.0
	evalPriest := EvaluatePrisonerExchange(wRate, "kratos", "ardasha", "ransom_to_them")

	wSol := mustNewWorld(t, "kratos", "", 88, 50)
	wSol.CaptureMilitary("kratos", "ardasha", 10)
	evalSol := EvaluatePrisonerExchange(wSol, "kratos", "ardasha", "ransom_to_them")

	if !evalPriest.Possible || !evalPriest.Accepted || evalPriest.PriestsToTarget != 10 {
		t.Fatalf("expected priest ransom to be possible & accepted: %+v", evalPriest)
	}
	if !(evalPriest.RansomCoin >= 60.0 && evalPriest.RansomCoin > evalSol.RansomCoin*4.0) {
		t.Fatalf("expected priest ransom (%.1f) to be far higher than soldier ransom (%.1f)", evalPriest.RansomCoin, evalSol.RansomCoin)
	}
	kTreasBefore := wRate.Nations["kratos"].Treasury
	aWealthBefore := wRate.Nations["ardasha"].Religion.TempleWealth
	aSatBefore := wRate.Nations["ardasha"].Religion.PriesthoodSatisfaction
	okR, msgR := PrisonerExchangeAction(wRate, "ardasha", "ransom_to_them", NewRNG(5))
	if !okR || wRate.GetCapturedPriests("kratos", "ardasha") != 0 || !(wRate.Nations["kratos"].Treasury > kTreasBefore+50.0) {
		t.Fatalf("ransom_to_them failed: ok=%v msg=%q remaining=%d", okR, msgR, wRate.GetCapturedPriests("kratos", "ardasha"))
	}
	if !(wRate.Nations["ardasha"].Religion.TempleWealth < aWealthBefore) {
		t.Fatalf("expected Ardasha's temples to help pay priest ransom when Treasury is low")
	}
	if !(wRate.Nations["ardasha"].Religion.PriesthoodSatisfaction > aSatBefore) {
		t.Fatalf("expected Ardasha's priesthood satisfaction to rise upon priests returning")
	}

	// 3. Player loses priests -> ongoing annual unhappiness -> player pays to ransom them back
	wP := mustNewWorld(t, "ardasha", "", 91, 50)
	ard := wP.Nations["ardasha"]
	kra := wP.Nations["kratos"]
	wP.CapturePriests(kra.ID, ard.ID, 8)
	ard.Religion.PriesthoodSatisfaction = 60.0
	ard.Stability = 65.0
	relNotes := RunAnnualReligion(ard, wP, NewRNG(11), "Normal", 1.0)
	if !strings.Contains(strings.Join(relNotes, "\n"), "CAPTIVE PRIESTS:") {
		t.Fatalf("expected ongoing CAPTIVE PRIESTS warning while priests are held abroad, got %v", relNotes)
	}
	if !(ard.Religion.PriesthoodSatisfaction < 58.0) {
		t.Fatalf("expected ongoing priesthood unhappiness while priests are held abroad, got %.1f", ard.Religion.PriesthoodSatisfaction)
	}

	ard.Treasury = 250.0
	evalBuy := EvaluatePrisonerExchange(wP, ard.ID, kra.ID, "ransom_priests_from_them")
	if !evalBuy.Possible || !evalBuy.Accepted || evalBuy.PriestsToPlayer != 8 || !(evalBuy.PlayerPaysCoin >= 48.0) {
		t.Fatalf("expected ransom_priests_from_them to be possible & accepted: %+v", evalBuy)
	}
	satPreBuy := ard.Religion.PriesthoodSatisfaction
	stabPreBuy := ard.Stability
	okBuy, msgBuy := PrisonerExchangeAction(wP, kra.ID, "ransom_priests_from_them", NewRNG(12))
	if !okBuy || wP.TotalCapturedPriestsOf(ard.ID) != 0 || !(ard.Religion.PriesthoodSatisfaction > satPreBuy) || !(ard.Stability > stabPreBuy) {
		t.Fatalf("ransom_priests_from_them failed: ok=%v msg=%q remaining=%d sat=%.1f->%.1f",
			okBuy, msgBuy, wP.TotalCapturedPriestsOf(ard.ID), satPreBuy, ard.Religion.PriesthoodSatisfaction)
	}

	// 4. ReturnAllPrisonersBetween & liberateVictorsCaptives also return captured priests
	wP.CapturePriests(kra.ID, ard.ID, 5)
	wP.CapturePriests(ard.ID, kra.ID, 4)
	ret := wP.ReturnAllPrisonersBetween(ard.ID, kra.ID)
	if ret.PriestsToA != 5 || ret.PriestsToB != 4 || wP.TotalCapturedPriestsOf(ard.ID) != 0 || wP.TotalCapturedPriestsOf(kra.ID) != 0 {
		t.Fatalf("ReturnAllPrisonersBetween failed for priests: %+v", ret)
	}
	wP.CapturePriests(kra.ID, ard.ID, 6)
	libNote := liberateVictorsCaptives(wP, ard, kra)
	if !strings.Contains(libNote, "6 captured priests") || wP.GetCapturedPriests(kra.ID, ard.ID) != 0 {
		t.Fatalf("liberateVictorsCaptives failed for priests: note=%q remaining=%d", libNote, wP.GetCapturedPriests(kra.ID, ard.ID))
	}
}
