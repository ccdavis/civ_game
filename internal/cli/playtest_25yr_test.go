package cli

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"kalyria/internal/game"
)

func checkWorldInvariants(t *testing.T, context string, w *game.WorldState) {
	t.Helper()
	checkFloat := func(name string, v float64) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Errorf("[%s] %s is NaN/Inf: %v", context, name, v)
		}
	}

	for nid, n := range w.AllNations() {
		checkFloat(nid+".Smallholders", n.Smallholders)
		checkFloat(nid+".UrbanFree", n.UrbanFree)
		checkFloat(nid+".Slaves", n.Slaves)
		checkFloat(nid+".EstateShare", n.EstateShare)
		checkFloat(nid+".Monetization", n.Monetization)
		checkFloat(nid+".Treasury", n.Treasury)
		checkFloat(nid+".CoinPurity", n.CoinPurity)
		checkFloat(nid+".GrainStores", n.GrainStores)
		checkFloat(nid+".ArmyTraining", n.ArmyTraining)
		checkFloat(nid+".Fortifications", n.Fortifications)
		checkFloat(nid+".Stability", n.Stability)
		checkFloat(nid+".SlaveUnrest", n.SlaveUnrest)
		checkFloat(nid+".Prestige", n.Prestige)
		checkFloat(nid+".General.Loyalty", n.General.Loyalty)
		checkFloat(nid+".Deputy.Loyalty", n.Deputy.Loyalty)
		if n.General.Loyalty < -0.001 || n.General.Loyalty > 100.001 {
			t.Errorf("[%s] %s general loyalty out of range: %.2f", context, nid, n.General.Loyalty)
		}
		if n.Deputy.Loyalty < -0.001 || n.Deputy.Loyalty > 100.001 {
			t.Errorf("[%s] %s deputy loyalty out of range: %.2f", context, nid, n.Deputy.Loyalty)
		}
		if n.General.YearsInPost < 0 || n.Deputy.YearsInPost < 0 {
			t.Errorf("[%s] %s negative officer YearsInPost: gen=%d dep=%d", context, nid, n.General.YearsInPost, n.Deputy.YearsInPost)
		}
		checkFloat(nid+".Greer.Capital", n.Greer.Capital)
		checkFloat(nid+".Greer.Waste", n.Greer.Waste)
		checkFloat(nid+".Greer.SoilFertility", n.Greer.SoilFertility)
		checkFloat(nid+".Greer.Forests", n.Greer.Forests)
		checkFloat(nid+".Greer.MineReserves", n.Greer.MineReserves)
		checkFloat(nid+".Greer.VirginLand", n.Greer.VirginLand)

		if n.Treasury < -0.001 {
			t.Errorf("[%s] %s negative treasury: %.2f", context, nid, n.Treasury)
		}
		if n.GrainStores < -0.001 {
			t.Errorf("[%s] %s negative grain_stores: %.2f", context, nid, n.GrainStores)
		}
		if n.StandingTroops < 0 {
			t.Errorf("[%s] %s negative standing_troops: %d", context, nid, n.StandingTroops)
		}
		if n.MilitiaTroops < 0 {
			t.Errorf("[%s] %s negative militia_troops: %d", context, nid, n.MilitiaTroops)
		}
		cohortSum := 0
		for _, tc := range n.TroopCohorts {
			if tc.Count <= 0 {
				t.Errorf("[%s] %s non-positive troop cohort count: %+v", context, nid, tc)
			}
			cohortSum += tc.Count
		}
		if cohortSum != n.StandingTroops {
			t.Errorf("[%s] %s troop cohorts sum (%d) != standing_troops (%d)", context, nid, cohortSum, n.StandingTroops)
		}
		if n.AssimilationUnrest < -0.001 || n.LastBirthsK < -0.001 || n.LastDeathsK < -0.001 {
			t.Errorf("[%s] %s negative demographics/assimilation: assim=%.2f births=%.2f deaths=%.2f", context, nid, n.AssimilationUnrest, n.LastBirthsK, n.LastDeathsK)
		}
		if _, ok := game.Religions[n.Religion.StateReligionID]; !ok {
			t.Errorf("[%s] %s invalid state religion: %q", context, nid, n.Religion.StateReligionID)
		}
		faithSum := 0.0
		for _, sh := range n.Religion.FaithShares {
			faithSum += sh
		}
		if math.Abs(faithSum-1.0) > 0.005 {
			t.Errorf("[%s] %s faith shares sum %.4f != 1.0", context, nid, faithSum)
		}
		if n.Religion.PriesthoodInfluence < 4.9 || n.Religion.PriesthoodInfluence > 100.1 ||
			n.Religion.PriesthoodSatisfaction < -0.1 || n.Religion.PriesthoodSatisfaction > 100.1 {
			t.Errorf("[%s] %s priesthood metrics out of bounds: inf=%.1f sat=%.1f", context, nid, n.Religion.PriesthoodInfluence, n.Religion.PriesthoodSatisfaction)
		}
		if n.Fleet < 0 {
			t.Errorf("[%s] %s negative fleet: %d", context, nid, n.Fleet)
		}
		if n.FastCavalry < 0 {
			t.Errorf("[%s] %s negative fast_cavalry: %d", context, nid, n.FastCavalry)
		}
		if n.Chariots < 0 {
			t.Errorf("[%s] %s negative chariots: %d", context, nid, n.Chariots)
		}
		if n.Alive && n.Provinces <= 0 {
			t.Errorf("[%s] %s alive with %d provinces", context, nid, n.Provinces)
		}
		if n.CoinPurity < 0.399 || n.CoinPurity > 1.001 {
			t.Errorf("[%s] %s coin_purity out of range: %.3f", context, nid, n.CoinPurity)
		}
		if n.Stability < -0.001 || n.Stability > 100.001 {
			t.Errorf("[%s] %s stability out of range: %.2f", context, nid, n.Stability)
		}
		if n.SlaveUnrest < -0.001 || n.SlaveUnrest > 100.001 {
			t.Errorf("[%s] %s slave_unrest out of range: %.2f", context, nid, n.SlaveUnrest)
		}
		if n.Greer.CollapseStage < 0 || n.Greer.CollapseStage > 5 {
			t.Errorf("[%s] %s collapse_stage out of range: %d", context, nid, n.Greer.CollapseStage)
		}
		if n.RulerLocation != "capital" && n.RulerLocation != "returning" {
			found := false
			for _, c := range w.Campaigns {
				if c.ID == n.RulerLocation && c.AttackerID == nid {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("[%s] %s RulerLocation=%q does not match any active campaign", context, nid, n.RulerLocation)
			}
		}
	}

	// Relations symmetry and range
	for _, a := range game.NationOrder {
		for _, b := range game.NationOrder {
			if a == b {
				continue
			}
			rab := w.Relations[a][b]
			rba := w.Relations[b][a]
			if rab != rba {
				t.Errorf("[%s] asymmetric relations %s<->%s: %d vs %d", context, a, b, rab, rba)
			}
			if rab < -100 || rab > 100 {
				t.Errorf("[%s] relation %s<->%s out of bounds: %d", context, a, b, rab)
			}
		}
	}

	// No duplicate pairs, no simultaneous war + trade/alliance, no treaties with dead nations
	checkPairs := func(label string, pairs []game.NationPair) {
		seen := make(map[game.NationPair]bool, len(pairs))
		for _, p := range pairs {
			if p[0] >= p[1] {
				t.Errorf("[%s] %s pair not canonical: %v", context, label, p)
			}
			if seen[p] {
				t.Errorf("[%s] duplicate pair in %s: %v", context, label, p)
			}
			seen[p] = true
			if !w.Nations[p[0]].Alive || !w.Nations[p[1]].Alive {
				t.Errorf("[%s] %s contains dead nation: %v", context, label, p)
			}
		}
	}
	checkPairs("Wars", w.Wars)
	checkPairs("TradePacts", w.TradePacts)
	checkPairs("Alliances", w.Alliances)

	for _, wp := range w.Wars {
		if w.HasTradePact(wp[0], wp[1]) {
			t.Errorf("[%s] nations at war still have trade pact: %v", context, wp)
		}
		if w.IsAllied(wp[0], wp[1]) {
			t.Errorf("[%s] nations at war still allied: %v", context, wp)
		}
	}

	// Campaign sanity
	committedTroops := make(map[string]int)
	committedFleet := make(map[string]int)
	committedCav := make(map[string]int)
	committedCh := make(map[string]int)
	for _, c := range w.Campaigns {
		committedTroops[c.AttackerID] += c.TroopsCommitted
		committedFleet[c.AttackerID] += c.FleetCommitted
		committedCav[c.AttackerID] += c.CavalryCommitted
		committedCh[c.AttackerID] += c.ChariotsCommitted
		if c.TroopsCommitted < 0 || c.FleetCommitted < 0 || c.CavalryCommitted < 0 || c.ChariotsCommitted < 0 {
			t.Errorf("[%s] campaign %s negative force: troops=%d fleet=%d cav=%d ch=%d", context, c.ID, c.TroopsCommitted, c.FleetCommitted, c.CavalryCommitted, c.ChariotsCommitted)
		}
		if !w.Nations[c.AttackerID].Alive || !w.Nations[c.DefenderID].Alive {
			t.Errorf("[%s] campaign %s involves dead nation: %s->%s", context, c.ID, c.AttackerID, c.DefenderID)
		}
		if !w.AtWar(c.AttackerID, c.DefenderID) {
			t.Errorf("[%s] campaign %s active between nations not at war: %s->%s", context, c.ID, c.AttackerID, c.DefenderID)
		}
	}
	for nid, tr := range committedTroops {
		if tr > w.Nations[nid].StandingTroops {
			t.Errorf("[%s] %s committed troops (%d) > standing (%d)", context, nid, tr, w.Nations[nid].StandingTroops)
		}
	}
	for nid, fl := range committedFleet {
		if fl > w.Nations[nid].Fleet {
			t.Errorf("[%s] %s committed fleet (%d) > fleet (%d)", context, nid, fl, w.Nations[nid].Fleet)
		}
	}
	for nid, n := range w.AllNations() {
		if cavTot := committedCav[nid] + w.CavalryOnRoadHome(nid); cavTot > n.FastCavalry {
			t.Errorf("[%s] %s committed+returning cavalry (%d) > fast_cavalry (%d)", context, nid, cavTot, n.FastCavalry)
		}
		if chTot := committedCh[nid] + w.ChariotsOnRoadHome(nid); chTot > n.Chariots {
			t.Errorf("[%s] %s committed+returning chariots (%d) > chariots (%d)", context, nid, chTot, n.Chariots)
		}
	}

	// Prisoner ledgers
	for holder, inner := range w.MilitaryPrisoners {
		if len(inner) == 0 {
			t.Errorf("[%s] empty MilitaryPrisoners bucket for %s", context, holder)
		}
		for origin, cnt := range inner {
			if holder == origin || cnt <= 0 {
				t.Errorf("[%s] invalid MilitaryPrisoners[%s][%s]=%d", context, holder, origin, cnt)
			}
		}
	}
	for holder, inner := range w.CivilianCaptives {
		if len(inner) == 0 {
			t.Errorf("[%s] empty CivilianCaptives bucket for %s", context, holder)
		}
		for origin, amt := range inner {
			if holder == origin || amt <= 0 {
				t.Errorf("[%s] invalid CivilianCaptives[%s][%s]=%.3f", context, holder, origin, amt)
			}
		}
	}
	for holder, inner := range w.CapturedPriests {
		if len(inner) == 0 {
			t.Errorf("[%s] empty CapturedPriests bucket for %s", context, holder)
		}
		for origin, cnt := range inner {
			if holder == origin || cnt <= 0 {
				t.Errorf("[%s] invalid CapturedPriests[%s][%s]=%d", context, holder, origin, cnt)
			}
		}
	}
}

var (
	badFmtRe    = regexp.MustCompile(`%!|NaN|\+Inf|-Inf|<nil>|ruler_present=|\b1 ships\b|\b1 warships\b|-0%`)
	negZeroRe   = regexp.MustCompile(`\(-0(?:\.0+)?/yr\)|\(-0\.0\)|(?:^|[\s])\-0\.0(?:[\s,)]|$)`)
	plusSpaceRe = regexp.MustCompile(`(?:Harvest:|Sea Food:|Estimated Net:)\s+\+\s+\d`)
	advisedRe   = regexp.MustCompile(`advises \[(\d+)\]`)
)

func checkOutputQuality(t *testing.T, nationID, out string) {
	t.Helper()
	if m := badFmtRe.FindString(out); m != "" {
		for line := range strings.SplitSeq(out, "\n") {
			if badFmtRe.MatchString(line) {
				t.Errorf("[%s] bad formatting token %q in CLI output: %q", nationID, m, strings.TrimSpace(line))
				break
			}
		}
	}
	for line := range strings.SplitSeq(out, "\n") {
		if negZeroRe.MatchString(line) {
			t.Errorf("[%s] ugly negative-zero display in output: %q", nationID, strings.TrimSpace(line))
			break
		}
		if plusSpaceRe.MatchString(line) {
			t.Errorf("[%s] space after '+' sign in output: %q", nationID, strings.TrimSpace(line))
			break
		}
	}
}

// TestPlay25YearsEveryCountry actively plays 25 years through the real CLI as each of the 7 nations,
// exercising domestic policy, tech, military, campaigns, diplomacy, covert ops, prisoners, transit,
// maps, ledger, and save/load while asserting UI and engine invariants throughout.
func TestPlay25YearsEveryCountry(t *testing.T) {
	for nationIdx, nationID := range game.NationOrder {
		t.Run(nationID, func(t *testing.T) {
			tmp := t.TempDir()
			var buf bytes.Buffer
			seed := int64(1000 + nationIdx*137)

			var app *CLI
			promptCount := 0
			lastCheckedYear := 0
			actionQueue := []string{}
			savedMidgame := false
			reformedOnce := false
			appointedDeputy := false
			appointedGeneral := false
			disbandedOnce := false
			recalledOnce := false
			exchangedCount := 0
			covertCount := 0
			battlesCommanded := 0
			transitRequests := 0
			fieldCampTurns := 0

			enqueue := func(cmds ...string) {
				actionQueue = append(actionQueue, cmds...)
			}

			planYearActions := func(w *game.WorldState) {
				p := w.Nations[w.PlayerID]
				yr := w.Year

				checkWorldInvariants(t, fmt.Sprintf("%s/yr%d", nationID, yr), w)

				// 1. Mid-game save & reload test at year 12
				if yr == 12 && !savedMidgame {
					savedMidgame = true
					enqueue("7", "1", "", "7", "2", "1")
					return
				}

				// 2. Domestic & Greer crisis management
				gb := game.EstimateGrainBalance(p, w, 1.0, -1.0)
				var domCmds []string
				if p.Greer.LastSurplus < 2.0 && p.Policy.CapitalStance != "retrench" {
					domCmds = append(domCmds, "3", "3") // retrench
				} else if p.Greer.LastSurplus > 18.0 && p.Greer.Capital < 70.0 && p.Policy.CapitalStance != "expand" {
					domCmds = append(domCmds, "3", "1") // expand
				} else if p.Greer.LastSurplus >= 4.0 && p.Policy.CapitalStance == "retrench" {
					domCmds = append(domCmds, "3", "2") // maintain
				}
				if p.Greer.SoilFertility < 60.0 && p.Policy.LandPolicy != "fallow_restoration" {
					domCmds = append(domCmds, "2", "4")
				} else if p.Greer.SoilFertility > 80.0 && p.Policy.LandPolicy == "fallow_restoration" {
					domCmds = append(domCmds, "2", "1")
				}
				if (gb.Net < 0 || p.GrainStores < 40.0) && p.Treasury > 80.0 {
					domCmds = append(domCmds, "6", "30")
				}
				if p.Treasury > 140.0 && p.Greer.SoilFertility < 100.0 && p.Greer.Forests > 25.0 && yr%4 == 1 {
					domCmds = append(domCmds, "7")
				}
				if p.Stability < 55.0 && p.Treasury > 90.0 && p.GrainStores > 25.0 {
					domCmds = append(domCmds, "8")
				}
				if nationID == "qart_melqart" && yr == 4 {
					domCmds = append(domCmds, "5", "2") // mild_debase
				} else if nationID == "qart_melqart" && yr == 6 {
					domCmds = append(domCmds, "5", "1") // sound_coin
				}
				if nationID == "kratos" && yr == 3 {
					domCmds = append(domCmds, "4", "3") // restrict_manumit
				}
				if yr == 6 {
					// Exercise new Captives & Prisoners submenu (toggle captive policy & inspect)
					domCmds = append(domCmds, "9", "1", "2", "0")
				}
				if len(domCmds) > 0 {
					enqueue("1")
					enqueue(domCmds...)
					enqueue("0")
				}

				// 3. Tech patronage
				if yr%6 == 2 {
					focusChoice := strconv.Itoa(1 + (yr/6)%4)
					patChoice := "2"
					if p.Treasury > 260.0 {
						patChoice = "3"
					}
					enqueue("2", "1", focusChoice, "2", patChoice, "0")
				}

				// 4. Diplomacy, covert ops, and prisoner exchanges
				var others []*game.Nation
				for nid, n := range w.AllNations() {
					if nid != p.ID {
						others = append(others, n)
					}
				}
				var dipCmds []string

				// Deliberately test covert ops on years 5, 11, 17 BEFORE prisoner exchange
				if (yr == 5 || yr == 11 || yr == 17) && p.Treasury > 100.0 {
					for i, other := range others {
						if !other.Alive {
							continue
						}
						idxStr := strconv.Itoa(i + 1)
						if thirds := game.EligibleThirdParties(w, p.ID, other.ID); len(thirds) > 0 && yr == 11 {
							dipCmds = append(dipCmds, idxStr, "7", "6", "1")
							covertCount++
							break
						}
						opChoice := strconv.Itoa(1 + (yr+nationIdx)%5) // exercises forts, fleet, barracks, infra, unrest!
						dipCmds = append(dipCmds, idxStr, "7", opChoice)
						covertCount++
						break
					}
				}
				if len(dipCmds) == 0 {
					for i, other := range others {
						if !other.Alive {
							continue
						}
						idxStr := strconv.Itoa(i + 1)
						pMil := w.GetMilitaryPrisoners(p.ID, other.ID)
						tMil := w.GetMilitaryPrisoners(other.ID, p.ID)
						pCiv := w.GetCivilianCaptives(p.ID, other.ID)
						tCiv := w.GetCivilianCaptives(other.ID, p.ID)
						pPriests := w.GetCapturedPriests(p.ID, other.ID)
						tPriests := w.GetCapturedPriests(other.ID, p.ID)
						if tPriests > 0 && p.Treasury > 80.0 {
							exchangedCount++
							dipCmds = append(dipCmds, idxStr, "8", "7") // ransom_priests_from_them
							break
						} else if pMil > 0 && tMil > 0 {
							exchangedCount++
							dipCmds = append(dipCmds, idxStr, "8", "1") // equal_military
							break
						} else if pCiv > 0.01 && tCiv > 0.01 {
							exchangedCount++
							dipCmds = append(dipCmds, idxStr, "8", "2") // equal_civilian
							break
						} else if (pMil+tMil+pPriests+tPriests) > 0 || (pCiv+tCiv) > 0.01 {
							exchangedCount++
							dipCmds = append(dipCmds, idxStr, "8", "5") // all_both
							break
						}
						if w.AtWar(p.ID, other.ID) && (p.StandingTroops < 2200 || p.Stability < 35.0) {
							pinfo := game.EvaluatePeaceWillingness(w, p.ID, other.ID, 0.0)
							if pinfo.Score >= 0 {
								dipCmds = append(dipCmds, idxStr, "5")
							} else if p.Treasury >= math.Max(60.0, pinfo.RequiredIndemnity) {
								dipCmds = append(dipCmds, idxStr, "6")
							}
							break
						}
					}
				}
				if len(dipCmds) == 0 && yr%3 == 1 && p.Treasury > 120.0 {
					for i, other := range others {
						if !other.Alive || w.AtWar(p.ID, other.ID) {
							continue
						}
						idxStr := strconv.Itoa(i + 1)
						rel := w.Relations[p.ID][other.ID]
						if !w.HasTradePact(p.ID, other.ID) && rel >= 5 {
							dipCmds = append(dipCmds, idxStr, "2")
							break
						}
						if !w.IsAllied(p.ID, other.ID) && rel >= 35 {
							dipCmds = append(dipCmds, idxStr, "3")
							break
						}
						if rel >= -10 && rel < 35 && p.Treasury > 180.0 {
							dipCmds = append(dipCmds, idxStr, "1")
							break
						}
					}
				}
				if len(dipCmds) > 0 {
					enqueue("4")
					enqueue(dipCmds...)
					enqueue("0")
				}

				// 5. Military menu
				var milCmds []string
				doc := game.Doctrines[p.DoctrineID]
				if p.StandingTroops < 5500 && p.StandingTroops+1000 <= p.MaxLevyPool(doc) && p.Treasury > 130.0 && p.GrainStores > 30.0 {
					milCmds = append(milCmds, "1", "1000")
				} else if !disbandedOnce && yr == 8 && p.StandingTroops > 4000 {
					disbandedOnce = true
					milCmds = append(milCmds, "2", "500")
				}
				if p.IsCoastal && p.Fleet < 16 && p.Treasury > 150.0 && p.Greer.Forests > 30.0 {
					milCmds = append(milCmds, "3", "4")
				}
				if yr%5 == 2 && p.Treasury > 120.0 && p.ArmyTraining < doc.TrainingBase+10 {
					milCmds = append(milCmds, "4", "1")
				} else if yr%5 == 4 && p.Treasury > 120.0 && p.Fortifications < 85.0 {
					milCmds = append(milCmds, "4", "2")
				}
				if !reformedOnce && (nationID == "veldria" || nationID == "kratos") && yr >= 4 && p.Treasury > 150.0 {
					reformedOnce = true
					milCmds = append(milCmds, "6", "3")
				}
				if !appointedDeputy && yr == 7 && p.Treasury > 100.0 {
					appointedDeputy = true
					milCmds = append(milCmds, "7", "1", "1")
				} else if !appointedGeneral && yr == 14 && p.Treasury > 100.0 {
					appointedGeneral = true
					milCmds = append(milCmds, "7", "2", "1")
				}
				if yr == 10 && nationID == "orestia" {
					// Exercise switching service term (Short-Term -> Career)
					milCmds = append(milCmds, "9", "2")
				}

				alreadyDeployed, alreadyFleet, myCampCount := 0, 0, 0
				for _, c := range w.Campaigns {
					if c.AttackerID == p.ID {
						alreadyDeployed += c.TroopsCommitted
						alreadyFleet += c.FleetCommitted
						myCampCount++
					}
				}
				availTroops := p.StandingTroops - alreadyDeployed
				availFleet := p.Fleet - alreadyFleet

				if !recalledOnce && myCampCount > 0 && yr >= 10 {
					recalledOnce = true
					milCmds = append(milCmds, "8", "1")
				} else if myCampCount == 0 && availTroops >= 2500 && (len(w.EnemiesOf(p.ID)) > 0 || yr == 3 || yr == 9 || yr == 15) {
					var aliveTargets []*game.Nation
					for nid, n := range w.AliveNations() {
						if nid != p.ID {
							aliveTargets = append(aliveTargets, n)
						}
					}
					commitTroops := max(1500, int(float64(availTroops)*0.6))
					shipsNeeded := game.ShipsNeeded(commitTroops)
					pickedIdx := -1
					var pickedTarget *game.Nation
					for i, cand := range aliveTargets {
						if w.AtWar(p.ID, cand.ID) {
							r := game.GetRouteInfo(p.ID, cand.ID)
							if !(r.NeedsSea && availFleet < shipsNeeded) {
								pickedIdx = i
								pickedTarget = cand
								break
							}
						}
					}
					if pickedTarget == nil {
						for i, cand := range aliveTargets {
							if game.IsDirectNeighbor(p.ID, cand.ID) && !w.IsAllied(p.ID, cand.ID) && w.TruceYears(p.ID, cand.ID) == 0 {
								r := game.GetRouteInfo(p.ID, cand.ID)
								if !(r.Route == "sea" && availFleet < shipsNeeded) {
									pickedIdx = i
									pickedTarget = cand
									break
								}
							}
						}
					}
					if pickedTarget != nil {
						route := game.GetRouteInfo(p.ID, pickedTarget.ID)
						objChoice := "1"
						if yr >= 9 {
							objChoice = "2"
						}
						milCmds = append(milCmds, "5", strconv.Itoa(pickedIdx+1), objChoice)
						if !game.IsDirectNeighbor(p.ID, pickedTarget.ID) {
							tRoutes := game.FindTransitRoutes(p.ID, pickedTarget.ID, true)
							if len(tRoutes) > 1 {
								milCmds = append(milCmds, "1")
							}
						}
						milCmds = append(milCmds, strconv.Itoa(commitTroops))
						needFleetPrompt := availFleet > 0 && (route.NeedsSea || route.Route == "sea" || objChoice == "4")
						if needFleetPrompt {
							sendShips := min(availFleet, max(shipsNeeded, availFleet/2))
							milCmds = append(milCmds, strconv.Itoa(sendShips))
						}
						if p.RulerLocation == "capital" {
							if (yr+nationIdx)%2 == 0 {
								milCmds = append(milCmds, "y")
							} else {
								milCmds = append(milCmds, "n")
							}
						}
					}
				}
				if len(milCmds) > 0 {
					enqueue("3")
					enqueue(milCmds...)
					enqueue("0")
				}

				if yr == 1 || yr == 13 || yr == 25 {
					enqueue("5", "6")
				}
				// 6. Exercise Religion & Temples menu (respond to pending requests, donate, hold sacred rites, missionary)
				if p.Religion.PendingRequest != nil {
					if p.Religion.PendingRequest.Kind == "donation" && p.Treasury > p.Religion.PendingRequest.CoinCost+30 {
						enqueue("8", "2", "y", "0")
					} else if p.Religion.PendingRequest.Kind == "temple_project" && p.Treasury > p.Religion.PendingRequest.CoinCost+30 && p.Greer.Forests > 20 {
						enqueue("8", "2", "y", "0")
					} else {
						enqueue("8", "2", "n", "0")
					}
				} else if yr == 4 && p.Treasury > 80 {
					enqueue("8", "3", "5", "0") // donate + sacred rites
				} else if yr == 11 && p.Treasury > 100 && p.Religion.MinorityFaithShare() >= 0.05 {
					enqueue("8", "6", "0") // missionary effort
				}
				enqueue("0")
			}

			app = New(Config{
				UseColor: false,
				SaveDir:  filepath.Join(tmp, "saves"),
				MapDir:   filepath.Join(tmp, "maps"),
				Out:      &buf,
				PromptFn: func(prompt string) (string, bool) {
					promptCount++
					if promptCount > 4000 {
						t.Fatalf("[%s] runaway prompt loop (>4000 prompts) at prompt %q", nationID, prompt)
					}

					if strings.Contains(prompt, "Select option:") {
						if app.World != nil {
							return "q", true // the chronicle has ended
						}
						return "1", true
					}
					if strings.Contains(prompt, "Pick a civilization") {
						return strconv.Itoa(nationIdx + 1), true
					}
					if strings.Contains(prompt, "Select doctrine") {
						return "", true
					}
					if strings.Contains(prompt, "Press Enter") {
						return "", true
					}
					if strings.Contains(prompt, "Force passage anyway") {
						return "n", true
					}
					if strings.Contains(prompt, "military passage across your realm") {
						transitRequests++
						if transitRequests%2 == 0 {
							return "y", true
						}
						return "n", true
					}
					if strings.Contains(prompt, "Ride out to visit the battlefield") {
						return "y", true
					}
					if strings.Contains(prompt, "Raise emergency home militia") {
						if battlesCommanded%2 == 0 {
							return "y", true
						}
						return "n", true
					}
					if strings.Contains(prompt, "Stay in the field with the army") {
						return "n", true
					}
					if strings.Contains(prompt, "Choose Round") {
						battlesCommanded++
						recent := buf.String()
						if len(recent) > 1200 {
							recent = recent[len(recent)-1200:]
						}
						if matches := advisedRe.FindAllStringSubmatch(recent, -1); len(matches) > 0 {
							return matches[len(matches)-1][1], true
						}
						return "4", true
					}
					if strings.Contains(prompt, "Continue governing in Endless Mode") {
						return "n", true
					}
					if strings.Contains(prompt, "Save before quitting") {
						return "n", true
					}

					if strings.Contains(prompt, "Return march choice:") || strings.Contains(prompt, "Camp choice:") {
						fieldCampTurns++
						if app.World != nil && app.World.Year > 25 {
							return "q", true
						}
						if app.World != nil {
							checkWorldInvariants(t, fmt.Sprintf("%s/camp/yr%d", nationID, app.World.Year), app.World)
							if strings.Contains(prompt, "Return march choice:") || app.World.Nations[app.World.PlayerID].RulerLocation == "returning" {
								return "0", true
							}
						}
						if fieldCampTurns%3 == 0 {
							return "2", true
						}
						return "1", true
					}

					if strings.Contains(prompt, "Council order:") {
						if app.World != nil && app.World.Year > 25 {
							checkWorldInvariants(t, fmt.Sprintf("%s/final/yr%d", nationID, app.World.Year), app.World)
							return "q", true
						}
						if len(actionQueue) == 0 && app.World != nil && app.World.Year != lastCheckedYear {
							lastCheckedYear = app.World.Year
							planYearActions(app.World)
						}
					}

					if len(actionQueue) > 0 {
						cmd := actionQueue[0]
						actionQueue = actionQueue[1:]
						return cmd, true
					}
					return "0", true
				},
			})

			app.Run("", &seed)

			if app.World == nil {
				t.Fatalf("[%s] world was nil after playthrough", nationID)
			}
			p := app.World.Nations[nationID]
			if p.Alive && app.World.Year <= 25 {
				t.Fatalf("[%s] playthrough ended prematurely at Year %d (alive=%v gameOver=%v)", nationID, app.World.Year, p.Alive, app.World.GameOver)
			}

			finalSave := filepath.Join(tmp, "final_25yr.json")
			if _, err := game.SaveWorld(app.World, finalSave); err != nil {
				t.Fatalf("[%s] final SaveWorld failed: %v", nationID, err)
			}
			reloaded, err := game.LoadWorld(finalSave)
			if err != nil {
				t.Fatalf("[%s] final LoadWorld failed: %v", nationID, err)
			}
			checkWorldInvariants(t, fmt.Sprintf("%s/reloaded", nationID), reloaded)

			svgRaw, err := os.ReadFile(filepath.Join(tmp, "maps", "kalyria_map.svg"))
			if err != nil {
				t.Fatalf("[%s] missing SVG map: %v", nationID, err)
			}
			var xmlRoot struct{ XMLName xml.Name }
			if err := xml.Unmarshal(svgRaw, &xmlRoot); err != nil {
				t.Fatalf("[%s] invalid SVG XML after 25 years: %v", nationID, err)
			}

			checkOutputQuality(t, nationID, buf.String())

			t.Logf("[%s] Year %d | alive=%v prov=%d pop=%.0fk treas=%.0f grain=%.0f stage=%d | battles=%d covert=%d exch=%d transit=%d campTurns=%d prompts=%d",
				nationID, app.World.Year, p.Alive, p.Provinces, p.TotalPopulation(), p.Treasury, p.GrainStores,
				p.Greer.CollapseStage, battlesCommanded, covertCount, exchangedCount, transitRequests, fieldCampTurns, promptCount)
		})
	}
}

func TestStressMultiSeed25YearsAllNations(t *testing.T) {
	for _, nationID := range game.NationOrder {
		for seedIdx := range 10 {
			w, err := game.CreateNewWorld(nationID, "", int64(5000+seedIdx*97), 50)
			if err != nil {
				t.Fatal(err)
			}
			for range 25 {
				if w.GameOver {
					break
				}
				game.SimulateYear(w, game.SimulateOptions{})
				checkWorldInvariants(t, fmt.Sprintf("%s/seed%d/yr%d", nationID, seedIdx, w.Year), w)
			}
		}
	}
}
