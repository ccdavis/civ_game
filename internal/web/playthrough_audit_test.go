package web

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"kalyria/internal/game"
)

type auditFindings struct {
	invariants   []string
	uiAnomalies  []string
	actionCounts map[string]int
	actionFails  map[string]int
	failSamples  map[string]string
	promptCounts map[string]int
	battles      int
	wins         int
	losses       int
	draws        int
	famines      int
	plagues      int
	revolts      int
	blockades    int
	crises       int
	minForests   float64
	minSoil      float64
	minMines     float64
	maxPop       float64
	minStability float64
	maxUnrest    float64
	maxProvinces int
}

func newAuditFindings() *auditFindings {
	return &auditFindings{
		actionCounts: map[string]int{},
		actionFails:  map[string]int{},
		failSamples:  map[string]string{},
		promptCounts: map[string]int{},
		minForests:   999,
		minSoil:      999,
		minMines:     999,
		minStability: 999,
	}
}

func (f *auditFindings) addInv(msg string) {
	if len(f.invariants) < 40 && !slices.Contains(f.invariants, msg) {
		f.invariants = append(f.invariants, msg)
	}
}

func (f *auditFindings) addUI(msg string) {
	if len(f.uiAnomalies) < 40 && !slices.Contains(f.uiAnomalies, msg) {
		f.uiAnomalies = append(f.uiAnomalies, msg)
	}
}

func (f *auditFindings) track(name string, st UIState) UIState {
	f.actionCounts[name]++
	if st.Feedback != nil && !st.Feedback.OK {
		f.actionFails[name]++
		if _, exists := f.failSamples[name]; !exists {
			f.failSamples[name] = st.Feedback.Message
		}
	}
	return st
}

func checkStateInvariants(tag string, s *GameSession, st UIState, f *auditFindings) {
	w := s.World
	if w == nil {
		f.addInv(tag + ": nil world")
		return
	}
	// JSON round-trip check on UIState
	if _, err := json.Marshal(st); err != nil {
		f.addUI(fmt.Sprintf("%s: UIState marshal error: %v", tag, err))
	}

	validPages := map[string]bool{
		"": true, "taxes": true, "land": true, "works": true, "works_projects": true,
		"slavery": true, "granary": true, "muster": true, "mounted": true,
		"readiness": true, "militia": true, "campaign": true, "field": true,
		"officers": true, "audience": true, "stance": true,
	}
	validDoors := map[string]bool{
		"": true, "steward": true, "scholars": true, "marshal": true, "envoys": true, "temple": true,
	}
	for _, b := range st.Briefing {
		if !validDoors[b.Door] {
			f.addUI(fmt.Sprintf("%s: briefing invalid door %q in %q", tag, b.Door, b.Text))
		}
		if !validPages[b.Page] {
			f.addUI(fmt.Sprintf("%s: briefing invalid page %q in %q", tag, b.Page, b.Text))
		}
		if strings.Contains(b.Text, "NaN") || strings.Contains(b.Text, "Inf") || strings.Contains(b.Text, "[4]") || strings.Contains(b.Text, "[8]") {
			f.addUI(fmt.Sprintf("%s: briefing dirty text: %q", tag, b.Text))
		}
		if strings.Contains(b.Text, "  ") {
			f.addUI(fmt.Sprintf("%s: briefing double space: %q", tag, b.Text))
		}
	}

	if st.Player != nil {
		p := st.Player
		if p.HomeTroops < 0 || p.DeployedTroops < 0 || p.ReturningTroops < 0 {
			f.addInv(fmt.Sprintf("%s: negative troop breakdown home=%d dep=%d ret=%d", tag, p.HomeTroops, p.DeployedTroops, p.ReturningTroops))
		}
		if p.HomeTroops+p.DeployedTroops+p.ReturningTroops != p.StandingTroops {
			f.addInv(fmt.Sprintf("%s: troop sum mismatch: home(%d)+dep(%d)+ret(%d) != standing(%d)",
				tag, p.HomeTroops, p.DeployedTroops, p.ReturningTroops, p.StandingTroops))
		}
		if p.HomeFleet < 0 || p.HomeFleet > p.Fleet {
			f.addInv(fmt.Sprintf("%s: HomeFleet=%d out of [0,%d]", tag, p.HomeFleet, p.Fleet))
		}
		if p.HomeCavalry < 0 || p.HomeCavalry > p.FastCavalry {
			f.addInv(fmt.Sprintf("%s: HomeCavalry=%d out of [0,%d]", tag, p.HomeCavalry, p.FastCavalry))
		}
		if p.HomeChariots < 0 || p.HomeChariots > p.Chariots {
			f.addInv(fmt.Sprintf("%s: HomeChariots=%d out of [0,%d]", tag, p.HomeChariots, p.Chariots))
		}
		if p.BlockadeSeverityPct >= 15 && p.BlockaderName == "" {
			f.addUI(fmt.Sprintf("%s: blockade pct=%.0f with empty blockader name", tag, p.BlockadeSeverityPct))
		}
	}

	for _, nid := range game.NationOrder {
		n := w.Nations[nid]
		if n == nil {
			continue
		}
		for name, v := range map[string]float64{
			"Smallholders": n.Smallholders, "UrbanFree": n.UrbanFree, "Slaves": n.Slaves,
			"Treasury": n.Treasury, "GrainStores": n.GrainStores, "Stability": n.Stability,
			"SlaveUnrest": n.SlaveUnrest, "Capital": n.Greer.Capital, "Soil": n.Greer.SoilFertility,
			"Forests": n.Greer.Forests, "Mines": n.Greer.MineReserves,
		} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				f.addInv(fmt.Sprintf("%s: %s.%s is NaN/Inf", tag, nid, name))
			}
		}
		if n.Treasury < -0.01 || n.GrainStores < -0.01 || n.StandingTroops < 0 || n.Fleet < 0 || n.FastCavalry < 0 || n.Chariots < 0 {
			f.addInv(fmt.Sprintf("%s: %s negative resource treas=%.1f grain=%.1f troops=%d fleet=%d cav=%d ch=%d",
				tag, nid, n.Treasury, n.GrainStores, n.StandingTroops, n.Fleet, n.FastCavalry, n.Chariots))
		}
		sum := game.RoundTo(12.0+n.Greer.Roads+n.Greer.Canals+n.Greer.Aqueducts+n.Greer.Harbors, 2)
		if math.Abs(sum-n.Greer.Capital) > 0.03 {
			f.addInv(fmt.Sprintf("%s: %s works sum %.2f != Capital %.2f", tag, nid, sum, n.Greer.Capital))
		}
		cohortSum := 0
		for _, tc := range n.TroopCohorts {
			if tc.Count <= 0 {
				f.addInv(fmt.Sprintf("%s: %s non-positive cohort %+v", tag, nid, tc))
			}
			cohortSum += tc.Count
		}
		if cohortSum != n.StandingTroops {
			f.addInv(fmt.Sprintf("%s: %s cohort sum %d != standing %d", tag, nid, cohortSum, n.StandingTroops))
		}
		if n.Alive {
			provCount := len(w.ProvincesControlledBy(nid))
			if provCount != n.Provinces {
				f.addInv(fmt.Sprintf("%s: %s province map count %d != n.Provinces %d", tag, nid, provCount, n.Provinces))
			}
		}
		if n.RulerLocation != "capital" && n.RulerLocation != "returning" {
			found := false
			for _, cp := range w.Campaigns {
				if cp.ID == n.RulerLocation && cp.AttackerID == nid {
					found = true
					break
				}
			}
			if !found {
				f.addInv(fmt.Sprintf("%s: %s RulerLocation=%q orphaned", tag, nid, n.RulerLocation))
			}
		}
		faithSum := 0.0
		for _, sh := range n.Religion.FaithShares {
			if sh < -0.001 {
				f.addInv(fmt.Sprintf("%s: %s negative faith share %.4f", tag, nid, sh))
			}
			faithSum += sh
		}
		if math.Abs(faithSum-1.0) > 0.01 {
			f.addInv(fmt.Sprintf("%s: %s faith shares sum %.4f != 1.0", tag, nid, faithSum))
		}
	}

	// Check campaigns are sane
	for _, cp := range w.Campaigns {
		atk := w.Nations[cp.AttackerID]
		dfn := w.Nations[cp.DefenderID]
		if atk == nil || dfn == nil || !atk.Alive || !dfn.Alive {
			f.addInv(fmt.Sprintf("%s: campaign %s involves dead/nil nation (%s->%s)", tag, cp.ID, cp.AttackerID, cp.DefenderID))
		}
		if !w.AtWar(cp.AttackerID, cp.DefenderID) {
			f.addInv(fmt.Sprintf("%s: campaign %s (%s->%s) active while not at war", tag, cp.ID, cp.AttackerID, cp.DefenderID))
		}
		if cp.TroopsCommitted < 0 || cp.FleetCommitted < 0 || cp.CavalryCommitted < 0 || cp.ChariotsCommitted < 0 {
			f.addInv(fmt.Sprintf("%s: campaign %s has negative committed forces: %+v", tag, cp.ID, cp))
		}
	}

	// Check treaties vs wars
	for _, wp := range w.Wars {
		if w.HasTradePact(wp[0], wp[1]) || w.IsAllied(wp[0], wp[1]) {
			f.addInv(fmt.Sprintf("%s: war pair %v also has trade/alliance", tag, wp))
		}
	}
}

func checkStoryAndSummary(tag string, st UIState, f *auditFindings) {
	if st.LastSummary == nil {
		return
	}
	for _, n := range st.LastSummary.PlayerNotes {
		if strings.Contains(n, "FAMINE") {
			f.famines++
		}
		if strings.Contains(n, "PLAGUE") || strings.Contains(n, "pestilence") {
			f.plagues++
		}
		if strings.Contains(n, "SLAVE UPRISING") || strings.Contains(n, "REVOLT") {
			f.revolts++
		}
		if strings.Contains(n, "NAVAL BLOCKADE") {
			f.blockades++
		}
		if strings.Contains(n, "MAINTENANCE CRISIS") || strings.Contains(n, "SEVERE DECLINE") {
			f.crises++
		}
		if strings.Contains(n, "Foreign slave restiveness") && strings.Contains(n, "now 0/100") {
			f.addUI(fmt.Sprintf("%s: zero-unrest foreign restiveness note: %q", tag, n))
		}
	}
	story := st.LastSummary.Story
	if story == nil {
		f.addUI(tag + ": missing Story in LastSummary")
		return
	}
	checkLine := func(where, txt string) {
		if strings.Contains(txt, "NaN") || strings.Contains(txt, "Inf") {
			f.addUI(fmt.Sprintf("%s %s: NaN/Inf in %q", tag, where, txt))
		}
		if strings.Contains(txt, "[4]") || strings.Contains(txt, "[8]") || strings.Contains(txt, "[1]") {
			f.addUI(fmt.Sprintf("%s %s: leaked CLI menu ref in %q", tag, where, txt))
		}
	}
	checkLine("headline", story.Headline)
	for _, r := range story.Realm {
		checkLine("realm", r.Text)
	}
	for _, m := range story.Minor {
		checkLine("minor", m)
	}
	for _, wl := range story.World {
		checkLine("world", wl.Text)
	}
	for _, b := range story.Battles {
		f.battles++
		switch b.Outcome {
		case "won":
			f.wins++
		case "lost":
			f.losses++
		default:
			f.draws++
		}
		if b.Chart != nil {
			for _, side := range []struct {
				label string
				h     struct{ Began, Now, Fallen, Captured int }
			}{
				{"ours", struct{ Began, Now, Fallen, Captured int }{b.Chart.Ours.Began, b.Chart.Ours.Now, b.Chart.Ours.Fallen, b.Chart.Ours.Captured}},
				{"theirs", struct{ Began, Now, Fallen, Captured int }{b.Chart.Theirs.Began, b.Chart.Theirs.Now, b.Chart.Theirs.Fallen, b.Chart.Theirs.Captured}},
			} {
				if side.h.Now < 0 || side.h.Fallen < 0 || side.h.Captured < 0 {
					f.addUI(fmt.Sprintf("%s battle %q %s negative chart counts: %+v", tag, b.Title, side.label, side.h))
				}
			}
		}
	}
}

func respondPrompts(tag string, s *GameSession, st UIState, aggressive bool, f *auditFindings) UIState {
	for guard := 0; st.Phase == "prompt" && guard < 250; guard++ {
		pr := st.PendingPrompt
		if pr == nil {
			f.addInv(tag + ": phase=prompt with nil PendingPrompt")
			break
		}
		f.promptCounts[pr.Kind]++
		if strings.TrimSpace(pr.Title) == "" {
			f.addUI(fmt.Sprintf("%s: prompt %q has empty title", tag, pr.Kind))
		}
		switch pr.Kind {
		case "envoy":
			accept := false
			switch pr.EnvoyKind {
			case "trade":
				accept = true
			case "alliance":
				accept = !aggressive || s.World.Year <= 4
			case "peace":
				accept = !aggressive
			case "ransom":
				accept = true
			case "tribute":
				accept = !aggressive && st.Player != nil && st.Player.StandingTroops < 2000
			default:
				accept = !aggressive
			}
			st = s.RespondPrompt(accept, 0, "")
		case "militia":
			if pr.MilitiaMax < 0 {
				f.addUI(fmt.Sprintf("%s: negative MilitiaMax=%d", tag, pr.MilitiaMax))
			}
			st = s.RespondPrompt(false, pr.MilitiaMax, "")
		case "visit":
			// Conquest leaders sometimes lead in person to exercise field camp & post_visit!
			visit := aggressive && (s.World.Year%7 == 0)
			st = s.RespondPrompt(visit, 0, "")
		case "post_visit":
			// Stay one year on first visit, then ride home so we also exercise council
			stay := aggressive && (s.World.Year%14 == 0)
			st = s.RespondPrompt(stay, 0, "")
		case "transit":
			st = s.RespondPrompt(!aggressive, 0, "")
		case "tactic":
			if len(pr.Tactics) == 0 {
				f.addUI(fmt.Sprintf("%s: tactic prompt has 0 tactics", tag))
				st = s.RespondPrompt(false, 0, "")
				continue
			}
			chosen := pr.AdvisedTactic
			found := false
			for _, tc := range pr.Tactics {
				if tc.ID == chosen {
					found = true
					break
				}
			}
			if !found {
				f.addUI(fmt.Sprintf("%s: AdvisedTactic %q not in tactics list", tag, chosen))
				chosen = pr.Tactics[0].ID
			}
			st = s.RespondPrompt(false, 0, chosen)
		default:
			f.addUI(fmt.Sprintf("%s: unknown prompt kind %q", tag, pr.Kind))
			st = s.RespondPrompt(false, 0, "")
		}
	}
	if st.Phase == "prompt" {
		f.addInv(tag + ": stuck in prompt loop >250 iterations")
	}
	return st
}

func runConquestYear(s *GameSession, st UIState, f *auditFindings) UIState {
	p := st.Player
	yr := st.WorldMeta.Year

	// 1. Steward basics: fund army, avoid collapse, manage captives
	if p.Treasury < 120 {
		st = f.track("policy:tax_heavy", s.SetDomesticPolicy("tax_level", "heavy"))
	} else if p.Stability < 45 {
		st = f.track("policy:tax_low", s.SetDomesticPolicy("tax_level", "low"))
	} else {
		st = f.track("policy:tax_moderate", s.SetDomesticPolicy("tax_level", "moderate"))
	}
	p = st.Player

	if p.Treasury < 40 && p.CoinPurity > 0.72 {
		st = f.track("policy:mild_debase", s.SetDomesticPolicy("coin_policy", "mild_debase"))
	} else {
		st = f.track("policy:sound_coin", s.SetDomesticPolicy("coin_policy", "sound_coin"))
	}
	p = st.Player

	// Works stance: protect aqueducts if crowded, retrench if bad, else maintain/expand
	if p.UrbanFree > 350 && p.AqueductCoveragePct < 55 {
		st = f.track("policy:focus_aqueducts", s.SetDomesticPolicy("works_focus", "aqueducts"))
	} else if p.IsCoastal {
		st = f.track("policy:focus_harbors", s.SetDomesticPolicy("works_focus", "harbors"))
	} else {
		st = f.track("policy:focus_roads", s.SetDomesticPolicy("works_focus", "roads"))
	}
	if p.Works.Tone == "bad" {
		st = f.track("policy:works_retrench", s.SetDomesticPolicy("capital_stance", "retrench"))
		if p.Treasury > p.Works.RepairCoin+120 {
			st = f.track("domestic:repairs", s.DomesticAction("repairs"))
		}
	} else if p.Works.Tone == "good" && p.Treasury > 300 && p.Forests > 35 {
		st = f.track("policy:works_expand", s.SetDomesticPolicy("capital_stance", "expand"))
	} else {
		st = f.track("policy:works_maintain", s.SetDomesticPolicy("capital_stance", "maintain"))
	}
	p = st.Player

	// Commission aqueducts if low, else roads/harbors when wealthy
	if p.UrbanFree > 350 && p.AqueductCoveragePct < 55 && p.Treasury > 220 {
		st = f.track("domestic:commission_aqueducts", s.DomesticAction("commission_work", "aqueducts"))
	} else if yr%8 == 0 && p.Treasury > 320 {
		kind := "roads"
		if p.IsCoastal && yr%16 == 0 {
			kind = "harbors"
		}
		st = f.track("domestic:commission_"+kind, s.DomesticAction("commission_work", kind))
	}
	p = st.Player

	// Granaries, grain buy/sell, festival
	if p.GrainStores < 25 && p.GrainEstNet < 0 && p.Treasury > 100 {
		amt := 40.0
		if p.IsIsland && p.BlockadeSeverityPct >= 55 {
			amt = 20.0
		}
		st = f.track("domestic:buy_grain", s.BuyGrain(amt))
	} else if p.GrainStores >= p.GranaryCapacity*0.88 && p.GrainEstNet > 15 {
		if p.Granaries < 4 && p.Treasury > 140 {
			st = f.track("domestic:build_granaries", s.DomesticAction("build_granaries"))
		} else if !(p.IsIsland && p.BlockadeSeverityPct >= 55) {
			st = f.track("domestic:sell_grain", s.SellGrain(40))
		}
	}
	p = st.Player
	if (p.Stability < 50 || p.SlaveUnrest > 45) && p.Treasury > 110 && p.GrainStores > 35 {
		st = f.track("domestic:festival", s.DomesticAction("festival"))
	}
	p = st.Player

	// Captives & slavery: alternate holding and enslaving to exercise both paths!
	if yr%6 == 1 {
		st = f.track("policy:captive_hold", s.SetDomesticPolicy("captive_policy", "hold_prisoners"))
	} else {
		st = f.track("policy:captive_enslave", s.SetDomesticPolicy("captive_policy", "enslave"))
	}
	p = st.Player
	if p.SlaveUnrest > 42 {
		st = f.track("policy:slavery_restrict", s.SetDomesticPolicy("slavery_policy", "restrict_manumit"))
	} else if yr <= 3 {
		st = f.track("policy:slavery_status_quo", s.SetDomesticPolicy("slavery_policy", "status_quo"))
	}
	p = st.Player
	if p.EligMilPrisoners > 0 || p.EligCivPrisonersK >= 0.05 {
		st = f.track("domestic:free_prisoners", s.DomesticAction("free_prisoners"))
	} else if (p.HeldMilPrisoners >= 600 || p.HeldCivPrisonersK >= 1.0) && yr%3 == 0 {
		st = f.track("domestic:enslave_prisoners", s.DomesticAction("enslave_prisoners"))
	}
	if p.EligSlavesFreeK >= 0.5 && p.Policy.SlaveryPolicy == "restrict_manumit" {
		st = f.track("domestic:manumit_slaves", s.DomesticAction("manumit_slaves"))
	}
	p = st.Player

	// 2. Scholars: focus mechanics early (unlock chariots + siege), then civic/philosophy
	techTarget := "mechanics"
	if p.Tech.Mechanics >= 2 {
		techTarget = "civic"
	}
	if p.Tech.Civic >= 2 {
		techTarget = "philosophy"
	}
	patron := "modest"
	if p.Treasury > 260 {
		patron = "generous"
	} else if p.Treasury < 80 {
		patron = "none"
	}
	st = f.track("tech", s.SetTech(techTarget, patron))
	p = st.Player

	// 3. Temple: answer requests, hold sacred rites before war
	if p.PendingRequest != nil && !p.PendingRequest.Accepted {
		st = f.track("religion:answer", s.ReligionAction("answer_request", "", p.Treasury > 100))
	}
	p = st.Player
	if yr%5 == 0 && p.Treasury > 140 && p.GrainStores > 35 && !p.RitesHeldThisYear {
		st = f.track("religion:rites", s.ReligionAction("rites", "", false))
	}
	p = st.Player

	// 4. Marshal: blockade relief, muster, cavalry, chariots, ships, drill, fortify, officers, reform
	if p.BlockadeSeverityPct >= 15 && p.BlockaderName != "" {
		if p.IsCoastal && p.Treasury > 140 && p.Forests > 19 && (p.BlockadeSortieOdds == "desperate" || p.BlockadeSortieOdds == "too_few") {
			st = f.track("military:build_ships_blockade", s.MilitaryAction("build_ships", 5, ""))
			p = st.Player
		}
		if p.HomeFleet >= 4 && p.BlockadeSortieOdds != "desperate" && !slices.Contains(p.TurnActionsUsed, "break_blockade") {
			st = f.track("military:break_blockade", s.MilitaryAction("break_blockade", 0, ""))
			p = st.Player
		}
	}

	// Exercise career vs short_term service terms
	if yr == 1 && p.ID == "orestia" {
		st = f.track("military:service_career", s.MilitaryAction("service_term", 0, "career"))
		p = st.Player
	}
	// Exercise doctrine reform on one nation (year 4 on veldria)
	if yr == 4 && p.ID == "veldria" && p.ReformTargetName == "" && p.Treasury > 240 {
		st = f.track("military:reform", s.MilitaryAction("reform", 0, "roman"))
		p = st.Player
	}

	// Recruit troops aggressively toward sustainable cap for conquest!
	wantTroops := min(p.MaxLevyPool, max(5000, int(float64(p.SustainableTroops)*1.10)))
	for rec := 0; rec < 2 && p.StandingTroops < wantTroops-800 && p.Treasury > 140 && p.GrainStores > 35; rec++ {
		amt := 1000
		if wantTroops-p.StandingTroops >= 2000 && p.Treasury > 260 && p.GrainStores > 60 {
			amt = 2000
		}
		st = f.track("military:recruit", s.MilitaryAction("recruit", amt, ""))
		p = st.Player
		if st.Feedback != nil && !st.Feedback.OK {
			break
		}
	}
	// Muster fast cavalry & chariots
	if p.FastCavalry+250 <= p.MaxFastCavalry && p.Treasury > 140 && p.GrainStores > 35 {
		st = f.track("military:recruit_cavalry", s.MilitaryAction("recruit_cavalry", 250, ""))
		p = st.Player
	}
	if p.MaxChariots > 0 && p.Chariots+5 <= p.MaxChariots && p.Treasury > 160 && p.Forests > 16 && p.MineReserves > 3.5 {
		st = f.track("military:build_chariots", s.MilitaryAction("build_chariots", 5, ""))
		p = st.Player
	}
	// Build warships for coastal realms (especially Thalassos / Qart / Solyma)
	wantShips := 22
	if p.IsIsland {
		wantShips = 36
	}
	if p.IsCoastal && p.Fleet < wantShips && p.Treasury > 160 && p.Forests > 21 {
		st = f.track("military:build_ships", s.MilitaryAction("build_ships", 5, ""))
		p = st.Player
	}
	// Drill & fortify (respecting ceilings!)
	if p.ArmyTraining < p.DrillCeiling && p.Treasury > 110 {
		st = f.track("military:drill", s.MilitaryAction("drill", 0, ""))
		p = st.Player
	}
	if p.Fortifications < 75 && p.Treasury > 150 && yr%3 == 0 {
		st = f.track("military:fortify", s.MilitaryAction("fortify", 0, ""))
		p = st.Player
	}
	// Reward loyal/wavering officers; test appointing once
	if p.General.Loyalty < 65 && p.Treasury > 90 {
		st = f.track("military:reward_general", s.MilitaryAction("reward_general", 0, ""))
		p = st.Player
	}
	if p.Deputy.Loyalty < 65 && p.Treasury > 90 {
		st = f.track("military:reward_deputy", s.MilitaryAction("reward_deputy", 0, ""))
		p = st.Player
	}
	if yr == 10 && p.General.Competence <= 5 && p.Treasury > 120 {
		st = f.track("military:appoint_general", s.MilitaryAction("appoint_general", 0, ""))
		p = st.Player
	}

	// Manage active campaigns: toggle forage when grain/supply is tight, recall tiny doomed hosts
	for _, cp := range p.MyCampaigns {
		if cp.SupplyLevel > 0 && cp.SupplyLevel < 65 && cp.SupplyMode != "forage" {
			st = f.track("military:supply_forage", s.MilitaryAction("campaign_supply", 0, cp.ID+":forage"))
			p = st.Player
		} else if cp.SupplyLevel >= 80 && p.GrainStores > 80 && cp.SupplyMode == "forage" && yr%4 == 0 {
			st = f.track("military:supply_depot", s.MilitaryAction("campaign_supply", 0, cp.ID+":depot"))
			p = st.Player
		}
		if cp.TroopsCommitted < 1200 && cp.Progress < 40 && cp.MarchYearsLeft == 0 {
			st = f.track("military:recall", s.MilitaryAction("recall_campaign", 0, cp.ID))
			p = st.Player
		}
	}

	// 5. Envoys: covert mischief, captive exchanges, victor's peace, war & campaigns
	others := make([]NationReport, 0, len(st.Nations))
	for _, n := range st.Nations {
		if !n.IsPlayer && n.Alive {
			others = append(others, n)
		}
	}

	// Captive exchange / ransom when holding enemy captives or enemy holds our priests
	for _, t := range others {
		if t.HasCaptives && !t.ExchangeUsed {
			for _, m := range t.PrisonerModes {
				if m.Possible && m.Accepted && (m.PriestsToPlayer > 0 || m.RansomCoin > 30 || m.MilToPlayer > 0) {
					st = f.track("diplomacy:prisoners_"+m.ID, s.PrisonerExchange(t.ID, m.ID))
					p = st.Player
					break
				}
			}
		}
	}

	// Exercise ALL covert ops across rivals and enemies!
	if p.Treasury > 140 {
		opIdx := yr % len(game.CovertOpOrder)
		for _, t := range others {
			if t.CovertUsed || t.IsAllied {
				continue
			}
			// Pick an available covert op, rotating through CovertOpOrder
			for off := 0; off < len(game.CovertOpOrder); off++ {
				opID := game.CovertOpOrder[(opIdx+off)%len(game.CovertOpOrder)]
				var chosenOp *CovertOpEvalDTO
				for i := range t.CovertOps {
					if t.CovertOps[i].ID == opID && t.CovertOps[i].Available {
						chosenOp = &t.CovertOps[i]
						break
					}
				}
				if chosenOp == nil || p.Treasury < chosenOp.Cost+60 {
					continue
				}
				third := ""
				if opID == "undermine_alliance" && len(t.ThirdParties) > 0 {
					third = t.ThirdParties[0].NationID
				}
				st = f.track("covert:"+opID, s.CovertAction(t.ID, opID, third))
				p = st.Player
				break
			}
			break // one covert target per year to keep treasury healthy
		}
	}

	// Dictate victor's peace if we crushed an enemy and want to pivot, or keep conquering!
	for _, t := range others {
		if t.AtWar && t.PeaceEval != nil && t.PeaceEval.WhiteScore >= 18 && yr%9 == 0 {
			st = f.track("diplomacy:peace_demand", s.DiplomacyAction(t.ID, "peace_demand"))
			p = st.Player
			break
		}
	}

	// Refresh others after diplomacy
	others = others[:0]
	for _, n := range st.Nations {
		if !n.IsPlayer && n.Alive {
			others = append(others, n)
		}
	}

	// Launch one concentrated conquest campaign at a time when strong enough!
	if len(p.MyCampaigns) == 0 && p.HomeTroops >= 4000 && len(p.IncomingCampaigns) == 0 {
		// Prefer existing enemy, otherwise weakest direct neighbor without truce
		var target *NationReport
		for i := range others {
			n := &others[i]
			if n.AtWar {
				if target == nil || n.StandingTroops < target.StandingTroops {
					target = n
				}
			}
		}
		if target == nil {
			for i := range others {
				n := &others[i]
				if n.TruceYears > 0 || n.IsAllied {
					continue
				}
				if n.IsDirectNeighbor || n.FrontierProvince != "" || len(n.TransitOptions) > 0 {
					if target == nil || (n.IsDirectNeighbor && !target.IsDirectNeighbor) || n.StandingTroops < target.StandingTroops {
						target = n
					}
				}
			}
		}
		if target != nil {
			// Focus on border conquest to seize territory & population, while also exercising raid, naval_raid, besiege_capital!
			obj := "conquer_border"
			switch yr % 6 {
			case 2:
				obj = "raid"
			case 5:
				if p.IsCoastal && target.IsCoastal && p.HomeFleet >= 15 {
					obj = "naval_raid"
				}
			case 0:
				if target.StandingTroops < p.HomeTroops/2 {
					obj = "besiege_capital"
				}
			}
			if target.Provinces <= 1 {
				obj = "besiege_capital"
			}
			transitID := ""
			forceTransit := false
			needsSea := obj == "naval_raid" || target.RouteNeedsSea || target.RouteKind == "sea"
			if target.FrontierProvince != "" && (obj == "raid" || obj == "conquer_border") {
				needsSea = false
			} else if !target.IsDirectNeighbor && obj != "naval_raid" && len(target.TransitOptions) > 0 {
				chosen := target.TransitOptions[0]
				for _, opt := range target.TransitOptions {
					if opt.WillAllow {
						chosen = opt
						break
					}
				}
				transitID = chosen.TransitID
				needsSea = chosen.NeedsSea
				forceTransit = !chosen.WillAllow
			}

			sendTroops := int(float64(p.HomeTroops) * 0.80)
			sendTroops = (sendTroops / 500) * 500
			if sendTroops < 2500 {
				sendTroops = p.HomeTroops
			}
			sendFleet := 0
			if needsSea {
				maxCarry := p.HomeFleet * max(1, p.SoldiersPerShip)
				if maxCarry < 1500 {
					sendTroops = 0
				} else {
					if sendTroops > maxCarry {
						sendTroops = maxCarry
					}
					needShips := int(math.Ceil(float64(sendTroops) / float64(max(1, p.SoldiersPerShip))))
					sendFleet = max(needShips, min(p.HomeFleet, needShips+6))
				}
			}
			if sendTroops >= 1500 {
				counsel := s.CampaignCounsel(target.ID, obj, transitID, sendTroops, sendFleet, false)
				if counsel.Verdict == "" || counsel.Text == "" {
					f.addUI(fmt.Sprintf("yr %d counsel empty for %s->%s (%s)", yr, p.ID, target.ID, obj))
				}
				// Only launch if the general doesn't rate it hopeless (Level 2) unless already at war or raiding
				if counsel.Level < 2 || target.AtWar || obj == "raid" || obj == "naval_raid" {
					rulerLeads := (yr%11 == 0) && p.RulerLocation == "capital"
					st = f.track("military:campaign_"+obj, s.LaunchCampaign(target.ID, obj, sendTroops, sendFleet, rulerLeads, transitID, forceTransit))
					p = st.Player
				}
			}
		}
	}

	return st
}

func runPeacefulYear(s *GameSession, st UIState, f *auditFindings) UIState {
	p := st.Player
	yr := st.WorldMeta.Year

	// 1. Steward: low/moderate taxes, sound coin, smallholders/fallow, farmland improvement
	if p.Treasury > 260 && p.LastCoinNet > 15 {
		st = f.track("policy:tax_low", s.SetDomesticPolicy("tax_level", "low"))
	} else if p.Treasury < 90 {
		st = f.track("policy:tax_heavy", s.SetDomesticPolicy("tax_level", "heavy"))
	} else {
		st = f.track("policy:tax_moderate", s.SetDomesticPolicy("tax_level", "moderate"))
	}
	st = f.track("policy:sound_coin", s.SetDomesticPolicy("coin_policy", "sound_coin"))
	p = st.Player

	if p.SoilFertility < 82 {
		st = f.track("policy:land_fallow", s.SetDomesticPolicy("land_policy", "fallow_restoration"))
	} else if p.GrainStores >= p.GranaryCapacity*0.85 && p.GrainEstNet > 18 && p.AqueductCoveragePct >= 70 && p.Smallholders > p.UrbanFree {
		st = f.track("policy:land_urban_crafts", s.SetDomesticPolicy("land_policy", "urban_crafts"))
	} else {
		st = f.track("policy:land_smallholders", s.SetDomesticPolicy("land_policy", "favor_smallholders"))
	}
	if p.SoilFertility < 105 && p.Treasury > 150 && p.Forests > 22 && yr%4 == 0 {
		st = f.track("domestic:ag_invest", s.DomesticAction("ag_invest"))
	}
	p = st.Player

	// Slavery: restrict & manumit, hold prisoners humanely
	st = f.track("policy:slavery_restrict", s.SetDomesticPolicy("slavery_policy", "restrict_manumit"))
	st = f.track("policy:captive_hold", s.SetDomesticPolicy("captive_policy", "hold_prisoners"))
	p = st.Player
	if p.EligMilPrisoners > 0 || p.EligCivPrisonersK >= 0.05 {
		st = f.track("domestic:free_prisoners", s.DomesticAction("free_prisoners"))
	}
	if p.EligSlavesFreeK >= 0.05 {
		st = f.track("domestic:manumit_slaves", s.DomesticAction("manumit_slaves"))
	}
	p = st.Player

	// Public works: prioritize aqueducts when urban quarters grow, else canals/harbors/roads
	focus := "balanced"
	switch {
	case p.UrbanFree > 350 && p.AqueductCoveragePct < 85:
		focus = "aqueducts"
	case p.SoilFertility < 90 || st.WorldMeta.ClimatePhase == "Arid Drift":
		focus = "canals"
	case p.IsCoastal && p.Harbors < 20:
		focus = "harbors"
	case p.Roads < 20:
		focus = "roads"
	}
	st = f.track("policy:focus_"+focus, s.SetDomesticPolicy("works_focus", focus))
	if p.Works.Tone == "bad" {
		st = f.track("policy:works_retrench", s.SetDomesticPolicy("capital_stance", "retrench"))
		if p.Treasury > p.Works.RepairCoin+80 {
			st = f.track("domestic:repairs", s.DomesticAction("repairs"))
		}
	} else if p.Works.Tone == "warn" {
		st = f.track("policy:works_maintain", s.SetDomesticPolicy("capital_stance", "maintain"))
		if p.Treasury > p.Works.RepairCoin+150 {
			st = f.track("domestic:repairs", s.DomesticAction("repairs"))
		}
	} else if p.Treasury > 240 && p.Forests > 30 {
		st = f.track("policy:works_expand", s.SetDomesticPolicy("capital_stance", "expand"))
	} else {
		st = f.track("policy:works_maintain", s.SetDomesticPolicy("capital_stance", "maintain"))
	}
	p = st.Player

	// Commission major works proactively to grow aqueducts, canals, harbors, roads!
	if p.UrbanFree > 350 && p.AqueductCoveragePct < 80 && p.Treasury > 190 {
		st = f.track("domestic:commission_aqueducts", s.DomesticAction("commission_work", "aqueducts"))
	} else if p.Treasury > 280 && p.Works.Tone == "good" && yr%3 == 0 {
		kinds := []string{"canals", "roads", "harbors", "aqueducts"}
		k := kinds[(yr/3)%len(kinds)]
		st = f.track("domestic:commission_"+k, s.DomesticAction("commission_work", k))
	}
	p = st.Player

	// Granaries, grain market, festivals
	if p.GrainEstNet < 0 && p.GrainStores+p.GrainEstNet < 45 && p.Treasury > 80 {
		amt := 40.0
		if p.IsIsland && p.BlockadeSeverityPct >= 55 {
			amt = 20.0
		} else if p.GrainStores+p.GrainEstNet < 15 && p.Treasury > 180 {
			amt = 80.0
		}
		st = f.track("domestic:buy_grain", s.BuyGrain(amt))
	} else if p.GrainStores >= p.GranaryCapacity*0.85 && p.GrainEstNet > 10 {
		if p.Granaries < p.MaxGranaries && p.Treasury > 120 {
			st = f.track("domestic:build_granaries", s.DomesticAction("build_granaries"))
		} else if !(p.IsIsland && p.BlockadeSeverityPct >= 55) {
			st = f.track("domestic:sell_grain", s.SellGrain(40))
		}
	}
	p = st.Player
	if p.Stability < 70 && p.Treasury > 120 && p.GrainStores > 40 {
		st = f.track("domestic:festival", s.DomesticAction("festival"))
	}
	p = st.Player

	// 2. Scholars: maximize all 4 techs with generous patronage!
	// Pick lowest-level tech (preferring agronomy/philosophy early for pop & plague defense)
	levels := []struct {
		id string
		lv int
	}{
		{"agronomy", p.Tech.Agronomy},
		{"philosophy", p.Tech.Philosophy},
		{"civic", p.Tech.Civic},
		{"mechanics", p.Tech.Mechanics},
	}
	bestTech := levels[0]
	for _, lv := range levels[1:] {
		if lv.lv < bestTech.lv {
			bestTech = lv
		}
	}
	patron := "generous"
	if p.Treasury < 90 {
		patron = "modest"
	}
	if p.Treasury < 40 {
		patron = "none"
	}
	st = f.track("tech", s.SetTech(bestTech.id, patron))
	p = st.Player

	// 3. Temple: keep priests happy, answer mandates, build a great temple once
	if p.PendingRequest != nil && !p.PendingRequest.Accepted {
		st = f.track("religion:answer", s.ReligionAction("answer_request", "", true))
	}
	p = st.Player
	if p.PriesthoodSatisfaction < 65 && p.Treasury > 140 {
		st = f.track("religion:donate", s.ReligionAction("donate", "", false))
	}
	if yr == 12 && p.Treasury > 240 && p.Forests > 25 {
		st = f.track("religion:project", s.ReligionAction("project", "", false))
	}
	p = st.Player

	// 4. Defensive military only: modest garrison, break blockades, never launch offensive wars
	if p.BlockadeSeverityPct >= 15 && p.BlockaderName != "" {
		if p.IsCoastal && p.Treasury > 150 && p.Forests > 20 && (p.BlockadeSortieOdds == "desperate" || p.BlockadeSortieOdds == "too_few") {
			st = f.track("military:build_ships_def", s.MilitaryAction("build_ships", 5, ""))
			p = st.Player
		}
		if p.HomeFleet >= 4 && p.BlockadeSortieOdds != "desperate" && !slices.Contains(p.TurnActionsUsed, "break_blockade") {
			st = f.track("military:break_blockade", s.MilitaryAction("break_blockade", 0, ""))
			p = st.Player
		}
	}
	minDef := max(2000, int(float64(p.SustainableTroops)*0.45))
	if len(p.IncomingCampaigns) > 0 {
		minDef = max(3500, int(float64(p.SustainableTroops)*0.75))
	}
	if p.StandingTroops < minDef-500 && p.Treasury > 140 && p.GrainStores > 40 {
		st = f.track("military:recruit_def", s.MilitaryAction("recruit", 1000, ""))
		p = st.Player
	}
	if p.Fortifications < 75 && p.Treasury > 180 && yr%5 == 0 {
		st = f.track("military:fortify", s.MilitaryAction("fortify", 0, ""))
		p = st.Player
	}
	if p.ArmyTraining < 75 && p.Treasury > 180 && yr%4 == 0 {
		st = f.track("military:drill", s.MilitaryAction("drill", 0, ""))
		p = st.Player
	}

	// 5. Peaceful diplomacy: trade pacts, alliances, gifts, prompt peace if attacked
	for _, n := range st.Nations {
		if n.IsPlayer || !n.Alive {
			continue
		}
		if n.AtWar {
			if n.PeaceEval != nil && n.PeaceEval.Score >= 0 {
				st = f.track("diplomacy:peace", s.DiplomacyAction(n.ID, "peace"))
			} else if n.PeaceEval != nil && p.Treasury > n.PeaceEval.RequiredIndemnity+100 && yr%2 == 0 {
				st = f.track("diplomacy:peace_indemnity", s.DiplomacyAction(n.ID, "peace_indemnity"))
			}
			p = st.Player
			continue
		}
		if !n.HasTrade && n.Relation >= -20 {
			st = f.track("diplomacy:trade", s.DiplomacyAction(n.ID, "trade"))
			p = st.Player
		} else if !n.IsAllied && n.Relation >= 30 {
			st = f.track("diplomacy:alliance", s.DiplomacyAction(n.ID, "alliance"))
			p = st.Player
		} else if !n.GiftUsed && n.Relation < 35 && n.Relation > -50 && p.Treasury > 240 && yr%3 == 0 {
			st = f.track("diplomacy:gift", s.DiplomacyAction(n.ID, "gift"))
			p = st.Player
		}
		if n.HasCaptives && !n.ExchangeUsed {
			for _, m := range n.PrisonerModes {
				if m.Possible && m.Accepted {
					st = f.track("diplomacy:prisoners_"+m.ID, s.PrisonerExchange(n.ID, m.ID))
					p = st.Player
					break
				}
			}
		}
	}

	return st
}

func TestPlaythroughAuditAllNations(t *testing.T) {
	strategies := []struct {
		name       string
		aggressive bool
		seedOffset int64
	}{
		{"conquest", true, 1000},
		{"peaceful", false, 2000},
	}

	var report strings.Builder
	totalInv := 0
	totalUI := 0

	for _, strat := range strategies {
		fmt.Fprintf(&report, "\n==================== STRATEGY: %s ====================\n", strings.ToUpper(strat.name))
		for idx, nid := range game.NationOrder {
			tmp := t.TempDir()
			s, err := NewGameSession(tmp, tmp, "", nil)
			if err != nil {
				t.Fatalf("NewGameSession: %v", err)
			}
			seed := strat.seedOffset + int64(idx+1)*37
			st := s.StartNewGame(nid, "", &seed)
			f := newAuditFindings()
			startPop := st.Player.TotalPop
			startProvs := st.Player.Provinces

			// Check initial Map SVG validity
			svg := s.RenderMapSVG()
			if svg == "" {
				f.addUI("initial MapSVG empty")
			} else {
				var dummy any
				if err := xml.Unmarshal([]byte(svg), &dummy); err != nil {
					f.addUI(fmt.Sprintf("initial MapSVG invalid XML: %v", err))
				}
			}

			for yearGuard := 0; yearGuard < 55 && st.Phase != "gameover"; yearGuard++ {
				yr := st.WorldMeta.Year
				tag := fmt.Sprintf("%s/%s/Y%d", strat.name, nid, yr)
				checkStateInvariants(tag, s, st, f)

				if st.Player != nil {
					p := st.Player
					f.minForests = math.Min(f.minForests, p.Forests)
					f.minSoil = math.Min(f.minSoil, p.SoilFertility)
					f.minMines = math.Min(f.minMines, p.MineReserves)
					f.maxPop = math.Max(f.maxPop, p.TotalPop)
					f.minStability = math.Min(f.minStability, p.Stability)
					f.maxUnrest = math.Max(f.maxUnrest, p.SlaveUnrest)
					f.maxProvinces = max(f.maxProvinces, p.Provinces)
				}

				switch st.Phase {
				case "council":
					if strat.aggressive {
						st = runConquestYear(s, st, f)
					} else {
						st = runPeacefulYear(s, st, f)
					}
					st = s.EndYear()
				case "field_camp":
					choice := "stay"
					if st.Player != nil && st.Player.RulerCampaign == nil {
						choice = "continue_return"
					} else if yr%2 == 0 {
						choice = "ride_home"
					}
					st = f.track("field_camp:"+choice, s.FieldCampChoice(choice))
				default:
					f.addInv(fmt.Sprintf("%s: unexpected phase %q in main loop", tag, st.Phase))
					break
				}

				if st.Phase == "prompt" {
					st = respondPrompts(tag, s, st, strat.aggressive, f)
				}
				if st.Phase == "summary" {
					checkStoryAndSummary(tag, st, f)
					st = s.ContinueAfterSummary()
				}
			}

			// Final check
			if st.Phase == "gameover" && st.Epitaph == nil {
				f.addUI(fmt.Sprintf("%s/%s: gameover without epitaph", strat.name, nid))
			}
			p := st.Player
			techSum := p.Tech.Agronomy + p.Tech.Mechanics + p.Tech.Civic + p.Tech.Philosophy
			fmt.Fprintf(&report,
				"%-13s Y%02d alive=%-5v prov=%d->%d(max %d) pop=%.0fk->%.0fk(max %.0fk) treas=%.0f grain=%.0f/%.0f tech=%d(%d/%d/%d/%d) works=%.0f(aq=%.0f%%) soil=%.0f(min %.0f) for=%.0f(min %.0f) mine=%.0f stab=%.0f(min %.0f) unr=%.0f(max %.0f) btls=%d(W%d/L%d/D%d) fam=%d plg=%d rev=%d blk=%d cris=%d\n",
				nid, st.WorldMeta.Year, p.Alive, startProvs, p.Provinces, f.maxProvinces,
				startPop, p.TotalPop, f.maxPop, p.Treasury, p.GrainStores, p.GranaryCapacity,
				techSum, p.Tech.Agronomy, p.Tech.Mechanics, p.Tech.Civic, p.Tech.Philosophy,
				p.CapitalLevel, p.AqueductCoveragePct, p.SoilFertility, f.minSoil,
				p.Forests, f.minForests, p.MineReserves, p.Stability, f.minStability,
				p.SlaveUnrest, f.maxUnrest, f.battles, f.wins, f.losses, f.draws,
				f.famines, f.plagues, f.revolts, f.blockades, f.crises,
			)
			if len(f.invariants) > 0 {
				totalInv += len(f.invariants)
				fmt.Fprintf(&report, "  INVARIANTS (%d): %s\n", len(f.invariants), strings.Join(f.invariants[:min(5, len(f.invariants))], " | "))
			}
			if len(f.uiAnomalies) > 0 {
				totalUI += len(f.uiAnomalies)
				fmt.Fprintf(&report, "  UI ANOMALIES (%d): %s\n", len(f.uiAnomalies), strings.Join(f.uiAnomalies[:min(5, len(f.uiAnomalies))], " | "))
			}
			// Show top failing actions (excluding routine diplomatic refusals)
			var fails []string
			for k, cnt := range f.actionFails {
				if cnt > 0 && !strings.HasPrefix(k, "diplomacy:trade") && !strings.HasPrefix(k, "diplomacy:alliance") && !strings.HasPrefix(k, "diplomacy:peace") && !strings.HasPrefix(k, "covert:") {
					fails = append(fails, fmt.Sprintf("%s=%d/%d(%q)", k, cnt, f.actionCounts[k], f.failSamples[k]))
				}
			}
			slices.Sort(fails)
			if len(fails) > 0 {
				fmt.Fprintf(&report, "  NOTABLE FAILS: %s\n", strings.Join(fails, "; "))
			}
		}
	}

	t.Log(report.String())
	if totalInv > 0 || totalUI > 0 {
		t.Fatalf("audit found %d invariant errors and %d UI anomalies (see log above)", totalInv, totalUI)
	}
}
