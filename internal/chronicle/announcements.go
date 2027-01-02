package chronicle

import (
	"fmt"
	"slices"
	"strings"

	"kalyria/internal/game"
)

// Announcement is a prominent, dramatic realm event highlighted in the year-end chronicle
// (such as a breakthrough, plague, famine, military reform, treachery, or climate shift).
type Announcement struct {
	Kind  string `json:"kind"`  // conquest, victory, defeat, treachery, breakthrough, reform, calamity, blockade, war, peace, climate, petition, mutiny, fallen_general
	Tone  string `json:"tone"`  // good, warn, bad
	Title string `json:"title"` // short heraldic heading
	Text  string `json:"text"`  // clean narrative sentence
}

// WarningItem is an urgent pre-end-year warning shown before the council rises when a critical
// crisis remains unaddressed.
type WarningItem struct {
	Tone        string `json:"tone"` // bad, warn
	Title       string `json:"title"`
	Text        string `json:"text"`
	Door        string `json:"door"`
	Page        string `json:"page,omitempty"`
	ActionLabel string `json:"action_label,omitempty"`
}

// buildAnnouncements extracts the year's highest-impact dramatic events as structured herald cards.
func buildAnnouncements(w *game.WorldState, p *game.Nation, sum game.YearSummary, st *Story) []Announcement {
	var out []Announcement
	seen := map[string]bool{}
	add := func(kind, tone, title, text string) {
		key := kind + "|" + title
		if seen[key] || strings.TrimSpace(text) == "" || len(out) >= 5 {
			return
		}
		seen[key] = true
		out = append(out, Announcement{Kind: kind, Tone: tone, Title: title, Text: text})
	}

	notes := append(slices.Clone(sum.BattleNotes), sum.PlayerNotes...)

	// 1. Player battle outcomes (overwhelming victories/defeats first, then regular victories/defeats).
	for _, br := range sum.BattleResults {
		if br.AttackerID != p.ID && br.DefenderID != p.ID {
			continue
		}
		playerAtk := br.AttackerID == p.ID
		won := (playerAtk && br.WinnerSide == "attacker") || (!playerAtk && br.WinnerSide == "defender")
		foeID := br.DefenderID
		if !playerAtk {
			foeID = br.AttackerID
		}
		foe := foeID
		if n := w.Nations[foeID]; n != nil {
			foe = n.ShortName
		}
		if br.OverwhelmingVictory {
			if won {
				add("victory", "good", "Overwhelming Victory",
					fmt.Sprintf("Our host shattered the army of %s %s in a decisive rout.", foe, TerrainPhrase(br.Terrain)))
			} else {
				add("defeat", "bad", "Crushing Defeat",
					fmt.Sprintf("Our army suffered a devastating rout against %s %s.", foe, TerrainPhrase(br.Terrain)))
			}
		} else if br.WinnerSide == "attacker" || br.WinnerSide == "defender" {
			if won {
				add("victory", "good", "Victory Against "+foe,
					fmt.Sprintf("Our host prevailed against %s %s.", foe, TerrainPhrase(br.Terrain)))
			} else {
				add("defeat", "bad", "Defeat Against "+foe,
					fmt.Sprintf("Our forces were beaten back by %s %s.", foe, TerrainPhrase(br.Terrain)))
			}
		}
	}

	// 2. Scan player & battle notes for major milestones, diplomacy, weather, and calamities.
	for _, raw := range notes {
		clean := firstPerson(CleanNote(raw), p.ShortName)
		if plain, ok := plainDecline(raw, ""); ok {
			clean = plain
		}
		switch {
		case strings.Contains(raw, "REALM CONQUERED"):
			if strings.Contains(raw, p.Name+" has fallen") || !p.Alive {
				add("conquest", "bad", "The Realm Has Fallen", clean)
			} else {
				add("conquest", "good", "Realm Conquered", clean)
			}
		case strings.Contains(raw, "PROVINCE CONQUERED"):
			if strings.HasPrefix(CleanNote(raw), p.ShortName) || strings.HasPrefix(CleanNote(raw), p.Name) {
				add("conquest", "good", "Province Annexed", clean)
			} else {
				add("conquest", "bad", "Province Lost", clean)
			}
		case strings.Contains(raw, "FIFTH COLUMN"):
			if strings.Contains(raw, "inside "+p.ShortName) {
				add("treachery", "bad", "Treachery at the Gates", clean)
			} else {
				add("treachery", "good", "Gates Opened From Within", clean)
			}
		case strings.Contains(raw, "GENERAL FALLEN"):
			add("fallen_general", "bad", "Commander Fallen in Battle", clean)
		case strings.Contains(raw, "MILITARY MUTINY"):
			add("mutiny", "bad", "Military Mutiny", clean)
		case strings.Contains(raw, "PALACE COUP"):
			add("mutiny", "bad", "Palace Coup", clean)
		case strings.Contains(raw, "BREAKTHROUGH"):
			add("breakthrough", "good", "Technological Breakthrough", clean)
		case strings.Contains(raw, "REFORM COMPLETE"):
			add("reform", "good", "Military Reform Complete", clean)
		case strings.Contains(raw, "FAMINE"):
			add("calamity", "bad", "Famine Strikes the Realm", clean)
		case containsAny(raw, "PLAGUE", "Plague", "pestilence"):
			add("calamity", "bad", "Pestilence in the Realm", clean)
		case strings.Contains(raw, "SLAVE UPRISING"):
			add("calamity", "bad", "Servile Uprising", clean)
		case strings.Contains(raw, "EARTHQUAKE"):
			add("calamity", "bad", "Earthquake", clean)
		case strings.Contains(raw, "SEVERE DECLINE"):
			add("calamity", "bad", "Severe Decline", clean)
		case strings.Contains(raw, "MAINTENANCE CRISIS"):
			add("calamity", "bad", "Civic Maintenance Crisis", clean)
		case strings.Contains(raw, "VETERAN LAND CRISIS"):
			add("calamity", "bad", "Veteran Land Crisis", clean)
		case strings.Contains(raw, "RELIGIOUS STRIFE"):
			add("calamity", "bad", "Religious Strife", clean)
		case strings.Contains(raw, "NAVAL BLOCKADE") && !strings.Contains(raw, "Warships of "+p.ShortName):
			add("blockade", "bad", "Ports Blockaded", clean)
		case strings.Contains(raw, "SURPRISE ATTACK"):
			add("war", "bad", "Surprise Attack", clean)
		case strings.Contains(raw, "WAR DECLARED"):
			add("war", "bad", "War Declared", clean)
		case strings.HasPrefix(raw, "SABOTAGE:"):
			add("treachery", "bad", "Foreign Sabotage", clean)
		case strings.Contains(raw, "CAPTIVE PRIESTS"):
			add("petition", "bad", "Priests Taken Captive", clean)
		case strings.Contains(raw, "ALLIANCE BROKEN") || strings.Contains(raw, "ALLIANCE SHATTERED"):
			add("war", "bad", "Alliance Broken", clean)
		case strings.Contains(raw, "ALLIANCE HONORED"):
			add("peace", "good", "Alliance Honored", clean)
		case strings.Contains(raw, "PEACE") || strings.Contains(raw, "swore a defensive alliance") || strings.Contains(raw, "signed a trade pact"):
			add("peace", "good", "Diplomatic Accord", clean)
		case strings.Contains(raw, "RELIGIOUS REVIVAL"):
			add("peace", "good", "Religious Revival", clean)
		case strings.Contains(raw, "PRIESTHOOD APPEAL"):
			add("petition", "warn", "Petition from the Temple", clean)
		case strings.HasPrefix(raw, "MISSION:"):
			add("petition", "warn", "Foreign Missionaries", clean)
		case containsAny(raw, "Drought", "drought", "crop failure", "locust", "Locust", "frost"):
			add("climate", "warn", "Harsh Season", clean)
		case containsAny(raw, "Bountiful", "bountiful", "bumper harvest", "good rains", "abundant"):
			add("climate", "good", "Bountiful Harvest", clean)
		}
	}

	// 3. Climate phase shifts.
	if st.Climate != "" {
		add("climate", "warn", "Shift of the Seasons", st.Climate)
	}

	return out
}

// EndYearWarnings returns urgent, actionable crises that the council warns the ruler about
// before ending the year. When empty, ending the year proceeds immediately without interruption.
func EndYearWarnings(w *game.WorldState, p *game.Nation) []WarningItem {
	if w == nil || p == nil || !p.Alive {
		return nil
	}
	var out []WarningItem
	used := func(tag string) bool { return slices.Contains(w.TurnActionsUsed, tag) }

	// 1. Enemy marching on us while emergency militia is available and unraised.
	if threatObj := game.MilitiaThreat(w, p.ID); threatObj != "" && !p.MilitiaRaisedThisYear {
		cap := p.EstimateMilitiaCapability(threatObj)
		if cap.MaxTroops >= 200 {
			home := w.HomeTroops(p.ID)
			out = append(out, WarningItem{
				Tone:  "bad",
				Title: "Invasion Approaching — Militia Unraised",
				Text: fmt.Sprintf(
					"An enemy marches %s and only %s regular soldiers stand at home. Up to %s citizens can still be called out before the year ends.",
					ObjectivePhrase(threatObj), game.FormatComma(home), game.FormatComma(cap.MaxTroops),
				),
				Door:        "marshal",
				Page:        "militia",
				ActionLabel: "Call out the militia",
			})
		}
	}

	// 2. At war with zero standing troops.
	var enemies []string
	for _, e := range w.EnemiesOf(p.ID) {
		if n := w.Nations[e]; n != nil && n.Alive {
			enemies = append(enemies, n.ShortName)
		}
	}
	if len(enemies) > 0 && p.StandingTroops == 0 {
		out = append(out, WarningItem{
			Tone:        "bad",
			Title:       "At War Without an Army",
			Text:        fmt.Sprintf("We are at war with %s, yet have no soldiers mustered to defend the realm.", joinNames(enemies)),
			Door:        "marshal",
			Page:        "muster",
			ActionLabel: "Muster soldiers",
		})
	}

	// 3. Imminent famine (granaries will run dry before winter).
	gb := game.EstimateGrainBalance(p, w, 1.0, -1.0)
	if gb.Net < 0 && p.GrainStores+gb.Net < 0 {
		shortfall := -(p.GrainStores + gb.Net)
		price20 := game.GrainPrice(p, w) * 20.0
		advice := "Consider buying emergency grain before winter."
		if p.Treasury < price20 {
			advice = "The treasury is short of silver to buy grain — raise coin, sell assets, or brace for dearth."
		}
		out = append(out, WarningItem{
			Tone:        "bad",
			Title:       "Imminent Famine",
			Text:        fmt.Sprintf("The realm faces a projected grain shortfall of %.0fk this year; granaries will run dry before winter. %s", shortfall, advice),
			Door:        "steward",
			Page:        "granary",
			ActionLabel: "Open the granary",
		})
	}

	// 4. Starving field army still drawing from depots.
	for _, cp := range w.Campaigns {
		if cp.AttackerID == p.ID && cp.SupplyLevel > 0 && cp.SupplyLevel < 40.0 && cp.SupplyMode == "depot" {
			dfn := cp.DefenderID
			if n := w.Nations[cp.DefenderID]; n != nil {
				dfn = n.ShortName
			}
			out = append(out, WarningItem{
				Tone:        "bad",
				Title:       "Army Starving in the Field",
				Text:        fmt.Sprintf("Our host against %s is down to %.0f%% supply and will suffer desertion unless ordered to forage or recalled.", dfn, cp.SupplyLevel),
				Door:        "marshal",
				Page:        "field",
				ActionLabel: "See armies in the field",
			})
			break
		}
	}

	// 5. Maintenance crisis while still expanding public works.
	works := game.ReportOnWorks(w, p)
	if works.Tone == "bad" && p.Policy.CapitalStance == "expand" {
		out = append(out, WarningItem{
			Tone:        "warn",
			Title:       "Civic Upkeep Exceeds Output",
			Text:        "Maintaining existing public works already exceeds what the realm produces, yet policy is still set to Build More — deepening decline.",
			Door:        "steward",
			Page:        "works",
			ActionLabel: "Review public works",
		})
	}

	// 6. Expiring priesthood petition.
	if req := p.Religion.PendingRequest; req != nil && !req.Accepted && req.YearsLeft <= 1 {
		out = append(out, WarningItem{
			Tone:        "warn",
			Title:       "Priesthood Petition Expiring",
			Text:        fmt.Sprintf("The priesthood's appeal (%s) expires at year's end; leaving it unanswered will anger the temples.", req.Title),
			Door:        "temple",
			ActionLabel: "Go to the temple",
		})
	}

	// 7. Disloyal commander risking mutiny or palace coup.
	if p.General.Loyalty < 38.0 && !used("reward_general") {
		out = append(out, WarningItem{
			Tone:        "bad",
			Title:       "General Near Mutiny",
			Text:        fmt.Sprintf("Gen. %s's loyalty has fallen to %.0f/100; bestow honours or replace him before mutiny erupts.", p.General.Name, p.General.Loyalty),
			Door:        "marshal",
			Page:        "officers",
			ActionLabel: "See commanders",
		})
	} else if p.Deputy.Loyalty < 38.0 && !used("reward_deputy") {
		out = append(out, WarningItem{
			Tone:        "bad",
			Title:       "Deputy Plotting Intrigue",
			Text:        fmt.Sprintf("%s's loyalty has fallen to %.0f/100; bestow honours or appoint a new deputy to avert a palace coup.", p.Deputy.Titled(), p.Deputy.Loyalty),
			Door:        "marshal",
			Page:        "officers",
			ActionLabel: "See commanders",
		})
	}

	// 8. Severe naval blockade with home fleet ready to sortie.
	if sev, bID := game.NavalBlockadeSeverity(p, w); (sev >= 0.40 || (p.IsIsland && sev >= 0.25)) && !used("break_blockade") && w.FleetAtHome(p.ID) >= 4 {
		bName := "enemy warships"
		if n := w.Nations[bID]; n != nil {
			bName = n.ShortName
		}
		out = append(out, WarningItem{
			Tone:        "warn",
			Title:       "Ports Under Naval Blockade",
			Text:        fmt.Sprintf("Warships of %s blockade our ports (%.0f%%); our %d home warships can still sally out this year.", bName, sev*100, w.FleetAtHome(p.ID)),
			Door:        "marshal",
			ActionLabel: "Challenge the blockade",
		})
	}

	return out
}
