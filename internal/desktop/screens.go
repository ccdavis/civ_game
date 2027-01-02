package desktop

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"kalyria/internal/chronicle"
	"kalyria/internal/game"
	"kalyria/internal/web"
)

// Screen builds the complete declarative Screen for the current phase, door, subpage, or overlay.
func (a *App) Screen() Screen {
	sc := Screen{
		WindowTitle: "Kalyria — Classical Civilization Chronicle",
		World:       a.World(),
		InGame:      a.state.Player != nil,
		CanSave:     a.state.Player != nil && a.state.Phase != "prompt",
	}
	if a.state.Feedback != nil {
		sc.FeedbackOK = a.state.Feedback.OK
		sc.FeedbackMsg = a.state.Feedback.Message
	}
	if a.lastInfoBanner != "" {
		sc.FeedbackOK = !strings.HasPrefix(a.lastInfoBanner, "Error:")
		sc.FeedbackMsg = a.lastInfoBanner
	}
	if a.state.Player != nil && a.state.WorldMeta != nil {
		p := a.state.Player
		m := a.state.WorldMeta
		sc.WindowTitle = fmt.Sprintf("Kalyria — %s (Year %d)", p.ShortName, m.Year)
		sc.StatusBar = fmt.Sprintf(
			"Year %d/%d (%s) | Treasury: %.0f %s | Grain: %.0f/%.0fK | Pop: %s | Stability: %.0f%% | Army: %s",
			m.Year, m.MaxYears, m.ClimatePhase,
			p.Treasury, p.CurrencyName,
			p.GrainStores, p.GranaryCapacity,
			game.FormatPopK(p.TotalPop), p.Stability,
			game.FormatComma(p.StandingTroops),
		)
	} else {
		sc.StatusBar = "Choose a realm of Kalyria or load a saved chronicle."
	}

	// Immediate battle aftermath dispatches appear before the next prompt or summary.
	if len(a.pendingDispatches) > 0 {
		return a.buildBattleDispatchScreen(sc, a.pendingDispatches[0])
	}

	// Overlays take priority when open
	if a.overlay != "" {
		return a.buildOverlay(sc)
	}

	switch a.state.Phase {
	case "title":
		return a.buildTitleScreen(sc)
	case "council":
		return a.buildCouncilScreen(sc)
	case "field_camp":
		return a.buildFieldCampScreen(sc)
	case "prompt":
		return a.buildPromptScreen(sc)
	case "summary":
		return a.buildSummaryScreen(sc)
	case "gameover":
		return a.buildGameOverScreen(sc)
	default:
		return a.buildTitleScreen(sc)
	}
}

// ---------------------------------------------------------------------------
// Title / New Game / Load Save
// ---------------------------------------------------------------------------

func (a *App) buildTitleScreen(sc Screen) Screen {
	sc.Title = "Kalyria — Chronicle of an Ancient Sea"
	sc.Subtitle = "Select a realm, military doctrine, and ruler name to begin, or load a saved chronicle."
	sc.ShowMap = true
	sc.MapCaption = "Click a realm on the map or choose from the radio buttons below."
	sc.PictureSVG = CrestSVG()
	sc.PictureAlt = "Kalyria bronze laurel crest over classical Aegean waters."
	sc.PrimaryLabel = "&Begin Reign"
	sc.PrimaryAction = "start_game"
	sc.PrimaryDefault = false

	if a.catalogs != nil && a.catalogs.WorldOverview != "" {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind: WidgetText,
			Text: reflowOverviewProse(a.catalogs.WorldOverview),
		})
	}

	// Nation selector radio group
	if a.catalogs != nil && len(a.catalogs.SetupNations) > 0 {
		opts := make([]RadioOption, 0, len(a.catalogs.SetupNations))
		var selected *web.SetupNationDTO
		for i := range a.catalogs.SetupNations {
			n := &a.catalogs.SetupNations[i]
			sel := n.ID == a.setupNation
			if sel {
				selected = n
			}
			opts = append(opts, RadioOption{
				Value:    n.ID,
				Label:    fmt.Sprintf("%s (%s — %d provinces, %s pop)", n.Name, n.Capital, n.Provinces, game.FormatPopK(n.TotalPop)),
				Note:     n.RegionDesc,
				Selected: sel,
			})
		}
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:    WidgetRadioGroup,
			ID:      "setup_nation",
			Label:   "Choose Your Realm",
			Action:  "setup_nation",
			Options: opts,
		})

		if selected != nil {
			dossier := fmt.Sprintf(
				"%s — Capital: %s | Faith: %s (%.0f%% sway) | Native Doctrine: %s\nPopulation: %s (%.0f%% slave) | Soil: %.0f | Civic Works: %.0f\n%s",
				selected.Name, selected.Capital, selected.FaithName, selected.FaithInfluence,
				selected.DoctrineName, game.FormatPopK(selected.TotalPop), selected.SlavePct,
				selected.Soil, selected.CapitalLevel, selected.SocietyDesc,
			)
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Label: selected.ShortName + " Dossier",
				Text:  dossier,
			})
		}

		// Doctrine selector radio group
		docOpts := make([]RadioOption, 0, len(a.catalogs.Doctrines))
		var selectedDoc *game.MilitaryDoctrine
		for i := range a.catalogs.Doctrines {
			d := &a.catalogs.Doctrines[i]
			tag := ""
			if selected != nil && d.ID == selected.NativeDoctrine {
				tag = " [Native]"
			}
			sel := d.ID == a.setupDoctrine
			if sel {
				selectedDoc = d
			}
			docOpts = append(docOpts, RadioOption{
				Value:    d.ID,
				Label:    d.Name + tag,
				Selected: sel,
			})
		}
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:    WidgetRadioGroup,
			ID:      "setup_doctrine",
			Label:   "Military Doctrine",
			Action:  "setup_doctrine",
			Options: docOpts,
		})
		if selectedDoc != nil {
			docText := selectedDoc.Description
			if selectedDoc.Strengths != "" {
				docText += "\nStrengths: " + selectedDoc.Strengths
			}
			if selectedDoc.Weaknesses != "" {
				docText += "\nWeaknesses: " + selectedDoc.Weaknesses
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Label: selectedDoc.Name,
				Text:  docText,
			})
		}
	}

	sc.Widgets = append(sc.Widgets, Widget{
		Kind:   WidgetTextInput,
		ID:     "setup_ruler",
		Label:  "Ruler's &Name (optional)",
		Text:   a.setupRuler,
		Action: "setup_ruler",
	})

	// Saved chronicles in saves/
	saves := a.ListSaveFiles()
	if len(saves) > 0 {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Resume a Saved Chronicle"})
		for _, path := range saves {
			base := filepath.Base(path)
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:   WidgetButton,
				Label:  "Load " + base,
				Text:   path,
				Action: "load_save",
				Arg:    path,
			})
		}
	}

	return sc
}

// ---------------------------------------------------------------------------
// Council Hall & 5 Doors
// ---------------------------------------------------------------------------

func (a *App) buildCouncilScreen(sc Screen) Screen {
	p := a.state.Player
	switch a.door {
	case "steward":
		return a.buildStewardScreen(sc, p)
	case "scholars":
		return a.buildScholarsScreen(sc, p)
	case "marshal":
		return a.buildMarshalScreen(sc, p)
	case "envoys":
		return a.buildEnvoysScreen(sc, p)
	case "temple":
		return a.buildTempleScreen(sc, p)
	}

	// Main Council Hall
	sc.Title = fmt.Sprintf("The Council Hall of %s", p.Capital)
	sc.Subtitle = fmt.Sprintf("Year %d — %s | Weather: %s | %s", a.state.WorldMeta.Year, a.state.WorldMeta.ClimatePhase, p.LastWeather, fmtRulerLocation(p))
	sc.ShowMap = true
	sc.MapCaption = fmt.Sprintf("Kalyria in Year %d — click any realm to meet its envoys, or click %s for realm overview.", a.state.WorldMeta.Year, p.ShortName)
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("city")
	sc.PrimaryLabel = "&End the Year"
	sc.PrimaryAction = "end_year"

	// Spring Briefing
	if len(a.state.Briefing) > 0 {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Spring Briefing"})
		shown := 0
		hiddenCount := 0
		for _, b := range a.state.Briefing {
			urgent := b.Tone == "bad" || b.Tone == "warn"
			if !urgent && !a.briefAll && shown >= 3 {
				hiddenCount++
				continue
			}
			shown++
			prefix := tonePrefix(b.Tone)
			if b.Door != "" {
				tag := strings.ToUpper(b.Door)
				if prefix != "" {
					tag = prefix + " — " + tag
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     fmt.Sprintf("[%s] %s", tag, b.Text),
					Tone:      b.Tone,
					Action:    "door",
					Arg:       b.Door,
					Secondary: b.Page,
				})
			} else {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:  WidgetAlert,
					Label: prefix,
					Text:  b.Text,
					Tone:  b.Tone,
				})
			}
		}
		if hiddenCount > 0 || a.briefAll {
			lbl := fmt.Sprintf("Show lesser matters (%d more)", hiddenCount)
			if a.briefAll {
				lbl = "Showing all briefing matters (uncheck to hide lesser matters)"
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:    WidgetCheckBox,
				ID:      "brief_all",
				Label:   lbl,
				Checked: a.briefAll,
				Action:  "toggle_brief_all",
			})
		}
	}

	// 5 Council Doors
	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Council Doors"})
	marshalAway := ""
	if p.ReturningTroops > 0 {
		marshalAway = fmt.Sprintf(", %s returning", game.FormatComma(p.ReturningTroops))
	}
	sc.Widgets = append(sc.Widgets,
		Widget{
			Kind:   WidgetButton,
			Label:  "&1. The Steward — Treasury, Land, Public Works, Slavery & Granaries",
			Text:   fmt.Sprintf("Treasury %.0f %s (%+.0f/yr) | Grain %.0f/%.0fK (%+.0fK est) | Works: %s", p.Treasury, p.CurrencyName, p.LastCoinNet, p.GrainStores, p.GranaryCapacity, p.GrainEstNet, p.Works.State),
			Action: "door",
			Arg:    "steward",
		},
		Widget{
			Kind:   WidgetButton,
			Label:  "&2. The Scholars — Research & Patronage",
			Text:   fmt.Sprintf("Focus: %s | Patronage: %s | Agr %d, Mech %d, Civic %d, Phil %d", fmtTechFocus(p.Tech.Focus), fmtPatronage(p.Policy.TechPatronage), p.Tech.Agronomy, p.Tech.Mechanics, p.Tech.Civic, p.Tech.Philosophy),
			Action: "door",
			Arg:    "scholars",
		},
		Widget{
			Kind:   WidgetButton,
			Label:  "&3. The Marshal — Army, Fleet, Campaigns & Commanders",
			Text:   fmt.Sprintf("Army %s (%s at home%s) | Fleet %d ships | Training %.0f%% | Campaigns: %d out, %d incoming", game.FormatComma(p.StandingTroops), game.FormatComma(p.HomeTroops), marshalAway, p.Fleet, p.ArmyTraining, len(p.MyCampaigns), len(p.IncomingCampaigns)),
			Action: "door",
			Arg:    "marshal",
		},
		Widget{
			Kind:   WidgetButton,
			Label:  "&4. The Envoys — Foreign Realms, Treaties, Captives & Spies",
			Text:   a.envoysSummaryLine(),
			Action: "door",
			Arg:    "envoys",
		},
		Widget{
			Kind:   WidgetButton,
			Label:  "&5. The Temple — Priesthood, Faith & Sacred Rites",
			Text:   fmt.Sprintf("%s | Influence %.0f%%, Satisfaction %.0f%% | Stance: %s", p.StateReligionName, p.PriesthoodInfluence, p.PriesthoodSatisfaction, fmtRelPolicy(p.ReligiousPolicy)),
			Action: "door",
			Arg:    "temple",
		},
	)

	// Quick Overview / Chronicle / Save buttons (avoid &C which collides with &Council menu)
	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Records & Realm"})
	sc.Widgets = append(sc.Widgets,
		Widget{Kind: WidgetButton, Label: "&Overview of the Realm", Action: "overlay", Arg: "overview"},
		Widget{Kind: WidgetButton, Label: "&Annals & Chronicle", Action: "overlay", Arg: "chronicle"},
		Widget{Kind: WidgetButton, Label: "&Save Copy to Disk...", Action: "overlay", Arg: "save"},
	)

	return sc
}

func (a *App) envoysSummaryLine() string {
	wars, allies, trades, priestHolders := 0, 0, 0, 0
	for _, n := range a.state.Nations {
		if n.IsPlayer || !n.Alive {
			continue
		}
		if n.AtWar {
			wars++
		}
		if n.IsAllied {
			allies++
		}
		if n.HasTrade {
			trades++
		}
		if n.TargetHoldsPriests > 0 {
			priestHolders++
		}
	}
	line := fmt.Sprintf("At war: %d | Alliances: %d | Trade pacts: %d", wars, allies, trades)
	if priestHolders > 0 {
		line += fmt.Sprintf(" | %d realm(s) hold our priests!", priestHolders)
	}
	return line
}

// ---------------------------------------------------------------------------
// 1. Steward
// ---------------------------------------------------------------------------

func (a *App) buildStewardScreen(sc Screen, p *web.PlayerSnapshot) Screen {
	sc.CanBack = true
	sc.BackLabel = "&Back"
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("city")
	sc.ShowMap = false
	sc.PrimaryLabel = "&End the Year"
	sc.PrimaryAction = "end_year"

	switch a.sub {
	case "taxes":
		sc.Title = "The Steward — Taxes & Coinage"
		sc.Subtitle = fmt.Sprintf("Treasury: %.0f %s (last year %+.0f) | Coin Purity: %.0f%% | Monetization: %.0f%%", p.Treasury, p.CurrencyName, p.LastCoinNet, p.CoinPurity, p.MonetizationPct)
		if p.Policy.TaxLevel == "punitive" {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "bad",
				Label: "Punitive Taxation Active",
				Text:  "Punitive taxes wring emergency silver at heavy cost to civic order, smallholders, and soil fertility.",
			})
		}
		if p.Policy.CoinPolicy == "heavy_debase" {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "bad",
				Label: "Heavy Debasement Active",
				Text:  "Flooding the mint with base alloy rapidly erodes coin purity, inflates grain prices, and strains trade and troop morale.",
			})
		}
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "tax_level",
				Label:  "Taxation Level",
				Action: "policy",
				Arg:    "tax_level",
				Options: []RadioOption{
					{Value: "low", Label: "Low — Light tribute; eases unrest and encourages growth", Selected: p.Policy.TaxLevel == "low"},
					{Value: "moderate", Label: "Moderate — Balanced revenue and civic calm", Selected: p.Policy.TaxLevel == "moderate"},
					{Value: "heavy", Label: "Heavy — High coin income; weighs on stability", Selected: p.Policy.TaxLevel == "heavy"},
					{Value: "punitive", Label: "Punitive — Maximum extraction; risks unrest and emigration", Selected: p.Policy.TaxLevel == "punitive"},
				},
			},
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "coin_policy",
				Label:  "Coinage Standard",
				Action: "policy",
				Arg:    "coin_policy",
				Options: []RadioOption{
					{Value: "sound_coin", Label: "Sound Coin — Preserves purity and trade trust", Selected: p.Policy.CoinPolicy == "sound_coin"},
					{Value: "mild_debase", Label: "Mild Debasement — Modest mint profit; slowly erodes purity", Selected: p.Policy.CoinPolicy == "mild_debase"},
					{Value: "heavy_debase", Label: "Heavy Debasement — Emergency silver stretch; hurts trade & prices", Selected: p.Policy.CoinPolicy == "heavy_debase"},
				},
			},
		)
		return sc

	case "land":
		sc.Title = "The Steward — Land & Farms"
		sc.Subtitle = fmt.Sprintf("Soil Fertility: %.0f | Forests: %.0f | Virgin Land: %.0f | Estates: %.0f%% | Smallholders: %s", p.SoilFertility, p.Forests, p.VirginLand, p.EstateSharePct, game.FormatPopK(p.Smallholders))
		agMax := p.SoilFertility >= 110 && p.Smallholders >= p.UrbanFree
		agCost := 50.0
		agCostLbl := "50 coin, 2 timber"
		if p.Forests < 16 {
			if a.hasTimberPartner() {
				agCost += 12.0
			} else {
				agCost += 30.0
			}
			agCostLbl = fmt.Sprintf("%.0f coin (incl. imported timber)", agCost)
		}
		agNote := "Cuts irrigation channels, terraces plots, and restores tired soil."
		if a.hasActionUsed("ag_invest") {
			agNote = "Already funded a farmland improvement project this year."
		} else if agMax {
			agNote = "Your farmlands are already richly cultivated and well-staffed."
		}
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "land_policy",
				Label:  "Land & Agriculture Policy",
				Action: "policy",
				Arg:    "land_policy",
				Options: []RadioOption{
					{Value: "favor_smallholders", Label: "Favor Smallholders — Stronger free peasantry & troop levy; steadier soil", Selected: p.Policy.LandPolicy == "favor_smallholders"},
					{Value: "balanced", Label: "Balanced — Even hand between estates and freeholders", Selected: p.Policy.LandPolicy == "balanced"},
					{Value: "favor_estates", Label: "Favor Great Estates — Higher grain yield and coin; erodes soil & smallholders", Selected: p.Policy.LandPolicy == "favor_estates"},
					{Value: "fallow_restoration", Label: "Fallow Restoration — Rests exhausted soil & forests at lower harvest (-15%)", Selected: p.Policy.LandPolicy == "fallow_restoration"},
					{Value: "urban_crafts", Label: "Urban Crafts & Guilds — Shifts excess farm hands into workshops, coin & production", Selected: p.Policy.LandPolicy == "urban_crafts"},
				},
			},
			Widget{
				Kind:     WidgetButton,
				Label:    fmt.Sprintf("&Improve Farmland (%s, once per year)", agCostLbl),
				Text:     agNote,
				Disabled: a.hasActionUsed("ag_invest") || agMax || a.rawTreasury() < agCost,
				Action:   "domestic",
				Arg:      "ag_invest",
			},
		)
		return sc

	case "works":
		sc.Title = "The Steward — Public Works & Civic Maintenance"
		sc.Subtitle = fmt.Sprintf("Production %.1f | Maintenance %.1f | Surplus %+.1f | Depletion Overhead: %.0f%%", p.EstProduction, p.EstMaintenance, p.EstSurplus, p.DepletionOverheadPc)
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetAlert,
			Label: p.Works.State,
			Text:  strings.TrimSpace(p.Works.Weighs + "\n" + p.Works.Breakdown),
			Tone:  p.Works.Tone,
		})
		if p.Works.Tone == "bad" && p.Policy.CapitalStance == "expand" {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "bad",
				Label: "Overextension Warning",
				Text:  "Civic upkeep already exceeds production while policy is set to Expand. Switch to Maintain or Retrench, or pay for repairs to arrest decline.",
			})
		}
		aqLow := p.UrbanFree > 350 && p.AqueductCoveragePct < 55
		if aqLow {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Label: "Urban Waterworks Warning",
				Text:  fmt.Sprintf("Crowded quarters in %s are outgrowing aqueducts and sewers (%.0f%% coverage). Commission Aqueducts or set them as Priority Network to guard against pestilence.", p.Capital, p.AqueductCoveragePct),
				Tone:  "warn",
			})
		} else if p.Works.Highlight != "" {
			tone := ""
			if strings.Contains(strings.ToLower(p.Works.Highlight), "pestilence") {
				tone = "warn"
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Text: p.Works.Highlight, Tone: tone})
		}
		if len(p.Works.Help) > 0 {
			var helpLines []string
			for _, h := range p.Works.Help {
				helpLines = append(helpLines, fmt.Sprintf("• %s (Helps %s)", h.Text, h.Size))
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Label: "What Would Help Most",
				Text:  strings.Join(helpLines, "\n"),
				Tone:  "good",
			})
		}
		if len(p.Works.Networks) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Public Works Networks"})
			for _, net := range p.Works.Networks {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind: WidgetText,
					Text: fmt.Sprintf("%s (extent %.1f): %s", net.Name, net.Extent, net.Note),
				})
			}
		}
		harborFocusLbl := "Harbors & Granaries"
		if !p.IsCoastal {
			harborFocusLbl = "Granaries & Markets"
		}
		priorityExplain := "When expanding, routine building concentrates on your priority network; under Retrench, this network is spared first."
		if p.Policy.CapitalStance == "retrench" {
			priorityExplain = fmt.Sprintf("Under Retrench, %s is spared while other networks shrink. Commission a major work below to expand directly.", fmtWorksFocus(p.Policy.WorksFocus, p.IsCoastal))
		} else if p.Policy.CapitalStance == "maintain" {
			priorityExplain = "Under Maintain, existing works are kept in repair without routine expansion. Switch to Expand or commission a major work below."
		}
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "capital_stance",
				Label:  "Overall Civic Stance",
				Action: "policy",
				Arg:    "capital_stance",
				Options: []RadioOption{
					{Value: "expand", Label: "Expand — Build new works from surplus", Note: p.Works.Stances["expand"], Selected: p.Policy.CapitalStance == "expand"},
					{Value: "maintain", Label: "Maintain — Keep existing works in repair", Note: p.Works.Stances["maintain"], Selected: p.Policy.CapitalStance == "maintain"},
					{Value: "retrench", Label: "Retrench — Cut upkeep by letting less-vital works shrink", Note: p.Works.Stances["retrench"], Selected: p.Policy.CapitalStance == "retrench"},
				},
			},
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "works_focus",
				Label:  "Priority Network",
				Action: "policy",
				Arg:    "works_focus",
				Options: []RadioOption{
					{Value: "balanced", Label: "Balanced — Treat all four networks evenly", Selected: p.Policy.WorksFocus == "" || p.Policy.WorksFocus == "balanced"},
					{Value: "roads", Label: "Roads & Bridges", Selected: p.Policy.WorksFocus == "roads"},
					{Value: "canals", Label: "Irrigation Canals & Dikes", Selected: p.Policy.WorksFocus == "canals"},
					{Value: "aqueducts", Label: "Aqueducts & Sewers", Selected: p.Policy.WorksFocus == "aqueducts"},
					{Value: "harbors", Label: harborFocusLbl, Selected: p.Policy.WorksFocus == "harbors"},
				},
			},
			Widget{Kind: WidgetText, Text: priorityExplain},
		)
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Commission & Repair Works (Once per Year)"})
		repairText := p.Works.RepairNote
		if a.hasActionUsed("repairs") {
			repairText = "Repairs already paid for this year."
		}
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:     WidgetButton,
			Label:    fmt.Sprintf("&Pay for Repairs (%.0f coin)", p.Works.RepairCoin),
			Text:     repairText,
			Disabled: a.hasActionUsed("repairs") || a.rawTreasury() < p.Works.RepairCoin,
			Action:   "domestic",
			Arg:      "repairs",
		})
		atCap := p.CapitalLevel >= 160
		for _, net := range p.Works.Networks {
			lbl := fmt.Sprintf("Commission %s (%s)", net.Name, net.CommissionCost)
			if net.ID == "aqueducts" && aqLow && !a.hasActionUsed("commission_work") {
				lbl += " [NEEDED]"
			}
			note := net.Note
			if a.hasActionUsed("commission_work") {
				note = "A major public work was already commissioned this year."
			} else if atCap {
				note += " (At overall works ceiling: shifts lesser works into this network.)"
			}
			cantAffordWork := false
			if w := a.World(); w != nil {
				if pn := w.Nations[w.PlayerID]; pn != nil {
					if q, ok := game.QuoteCommissionPublicWork(pn, w, net.ID); ok && pn.Treasury < q.CoinCost {
						cantAffordWork = true
					}
				}
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Label:     lbl,
				Text:      note,
				Disabled:  a.hasActionUsed("commission_work") || (atCap && net.Extent >= 90) || cantAffordWork,
				Action:    "domestic",
				Arg:       "commission_work",
				Secondary: net.ID,
			})
		}
		return sc

	case "slavery":
		sc.Title = "The Steward — Slavery & Captives"
		sc.Subtitle = fmt.Sprintf("Slaves: %s (%.0f%% of pop) | Slave Unrest: %.0f%% | Foreign Slaves: %s (restive %s)", game.FormatPopK(p.Slaves), p.SlaveRatioPct, p.SlaveUnrest, game.FormatPopK(p.ForeignSlavesK), game.FormatPopK(p.RestiveSlavesK))
		if p.SlaveUnrest >= 45 {
			tone := "warn"
			if p.SlaveUnrest >= 60 {
				tone = "bad"
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  tone,
				Label: "Servile Unrest Warning",
				Text:  fmt.Sprintf("Slave unrest is high (%.0f/100); expanding bondage or enslaving war captives risks an armed slave uprising.", p.SlaveUnrest),
			})
		}
		enslaveLbl := "E&nslave Held Prisoners" // avoid &E collision with &End the Year
		enslaveTone := ""
		if a.armedAction == "domestic:enslave_prisoners" {
			enslaveLbl = "CONFIRM E&NSLAVE PRISONERS (Irreversible)"
			enslaveTone = "bad"
		}
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "slavery_policy",
				Label:  "Slavery Law",
				Action: "policy",
				Arg:    "slavery_policy",
				Options: []RadioOption{
					{Value: "expand_slavery", Label: "Expand Slavery — More coerced labor; raises unrest and slows tech", Selected: p.Policy.SlaveryPolicy == "expand_slavery"},
					{Value: "status_quo", Label: "Customary Law — Maintain current bondage statutes", Selected: p.Policy.SlaveryPolicy == "status_quo"},
					{Value: "restrict_manumit", Label: "Restrict & Manumit — Gradually frees slaves into urban/free ranks", Selected: p.Policy.SlaveryPolicy == "restrict_manumit"},
				},
			},
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "captive_policy",
				Label:  "War Captives Disposition",
				Action: "policy",
				Arg:    "captive_policy",
				Options: []RadioOption{
					{Value: "enslave", Label: "Enslave Captives — Immediate labor, raises foreign slave restiveness", Selected: p.Policy.CaptivePolicy == "enslave"},
					{Value: "hold_prisoners", Label: "Hold as Prisoners — Costs upkeep, allows ransom & prisoner exchange", Selected: p.Policy.CaptivePolicy == "hold_prisoners"},
				},
			},
			Widget{
				Kind: WidgetText,
				Text: fmt.Sprintf("Held Prisoners: %s military, %.1fK civilian (upkeep %.1f coin, %.1fK grain/yr). Eligible to free: %s mil, %.1fK civ, %.1fK foreign slaves.",
					game.FormatComma(p.HeldMilPrisoners), p.HeldCivPrisonersK, p.PrisonerCoinUpkeep, p.PrisonerGrainUpk,
					game.FormatComma(p.EligMilPrisoners), p.EligCivPrisonersK, p.EligSlavesFreeK),
			},
			Widget{
				Kind:     WidgetButton,
				Label:    enslaveLbl,
				Text:     "Irreversible: ends camp upkeep, forfeits ransom/exchange, and raises foreign-slave unrest for years.",
				Tone:     enslaveTone,
				Disabled: p.HeldMilPrisoners == 0 && p.HeldCivPrisonersK < 0.05,
				Action:   "domestic",
				Arg:      "enslave_prisoners",
			},
			Widget{
				Kind:     WidgetButton,
				Label:    "&Free Eligible Prisoners",
				Disabled: p.EligMilPrisoners == 0 && p.EligCivPrisonersK < 0.05,
				Action:   "domestic",
				Arg:      "free_prisoners",
			},
			Widget{
				Kind:     WidgetButton,
				Label:    "&Manumit Eligible Foreign Slaves",
				Disabled: p.EligSlavesFreeK < 0.05,
				Action:   "domestic",
				Arg:      "manumit_slaves",
			},
		)
		return sc

	case "granary":
		sc.Title = "The Steward — Granaries, Grain Market & Festivals"
		sc.Subtitle = fmt.Sprintf("Stores: %.0f / %.0fK (%d/%d granaries) | Est. Annual Balance: %+.0fK | Market Price: %.2f %s/K", p.GrainStores, p.GranaryCapacity, p.Granaries, p.MaxGranaries, p.GrainEstNet, p.GrainPriceK, p.CurrencyName)
		sc.Widgets = append(sc.Widgets, Widget{
			Kind: WidgetText,
			Text: fmt.Sprintf("Income: Harvest %.0fK + Fisheries %.0fK + Sea Trade %+.0fK + Pacts %+.0fK\nNeed: Population %.0fK + Army %.0fK + Prisoners %.1fK = %.0fK total",
				p.GrainHarvest, p.GrainFisheries, p.GrainTradeSea, p.GrainTradePacts,
				p.GrainPopNeed, p.GrainArmyNeed, p.GrainPrisNeed, p.GrainTotalNeed),
		})
		tightBlockade := p.IsIsland && p.BlockadeSeverityPct >= 55
		ranBlockade := a.hasActionUsed("blockade_grain")
		if tightBlockade {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "bad",
				Label: "Tight Naval Blockade",
				Text:  fmt.Sprintf("Warships of %s tightly blockade our ports (%.0f%% severity). Grain exports cannot sail, and blockade-runners can slip at most one 20K cargo past the patrols this year. See the Marshal to challenge the blockade.", p.BlockaderName, p.BlockadeSeverityPct),
			})
		} else if p.BlockadeSeverityPct >= 15 {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "warn",
				Label: "Naval Blockade",
				Text:  fmt.Sprintf("Naval blockade by %s (%.0f%% severity) is choking sea trade and raising import prices. See the Marshal to challenge the blockade.", p.BlockaderName, p.BlockadeSeverityPct),
			})
		}
		if p.GrainStores >= p.GranaryCapacity*0.90 && p.GrainEstNet >= 15 {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "warn",
				Label: "Granaries Nearly Full",
				Text:  "Surplus grain will spoil at year's end unless you sell excess, build granaries, sign trade pacts with grain-hungry realms, hold festivals, or shift labor under Land & Farms (rest fields or charter urban crafts).",
			})
		}
		if p.GrainMarketNote != "" {
			tone := ""
			if strings.Contains(strings.ToLower(p.GrainMarketNote), "glutted") {
				tone = "warn"
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: tone, Text: p.GrainMarketNote})
		}
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Granaries & Civic Festival"})
		granNote := fmt.Sprintf("%.0f %s and 1.5 timber. Adds +%.0fK storage with modest upkeep.", p.GranaryBuildCoin, p.CurrencyName, p.GranaryBuildGain)
		if p.Forests < 16 {
			granNote = fmt.Sprintf("%.0f %s plus imported timber surcharge. Adds +%.0fK storage with modest upkeep.", p.GranaryBuildCoin, p.CurrencyName, p.GranaryBuildGain)
		}
		if a.hasActionUsed("build_granaries") {
			granNote = "New granaries were already built this year."
		} else if p.Granaries >= p.MaxGranaries {
			granNote = "Public granaries have reached their fullest extent."
		}
		festNote := "Restores civic spirit (+8 Stability), eases slave unrest (-4), and lifts prestige."
		if a.hasActionUsed("festival") {
			festNote = "Festival already held this year."
		}
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:     WidgetButton,
				Label:    fmt.Sprintf("Build &Granaries (+%.0fK cap for %.0f coin)", p.GranaryBuildGain, p.GranaryBuildCoin), // avoid &B collision with &Back
				Text:     granNote,
				Disabled: p.Granaries >= p.MaxGranaries || a.rawTreasury() < p.GranaryBuildCoin || a.hasActionUsed("build_granaries"),
				Action:   "domestic",
				Arg:      "build_granaries",
			},
			Widget{
				Kind:     WidgetButton,
				Label:    "Hold Civic &Festival (55 coin, 12K grain)",
				Text:     festNote,
				Disabled: a.hasActionUsed("festival") || a.rawTreasury() < 55 || a.rawGrain() < 12,
				Action:   "domestic",
				Arg:      "festival",
			},
		)
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Sell Excess Grain"})
		sellNote := func(amt, coin float64) string {
			if tightBlockade {
				return "Blocked by enemy warships patrolling our ports."
			}
			if p.GrainStores < 1 {
				return "Granaries are empty."
			}
			actual := math.Min(amt, p.GrainStores)
			if actual < amt {
				return fmt.Sprintf("Sells remaining %.0fK grain for ~%.0f %s.", actual, coin, p.CurrencyName)
			}
			return ""
		}
		sellBtn := func(amt, coin, minStores float64) Widget {
			disabled := tightBlockade || p.GrainStores < minStores || coin <= 0
			projected := p.GrainStores - math.Min(amt, p.GrainStores) + math.Min(0, p.GrainEstNet)
			famineRisk := !disabled && projected < 15
			arg := fmt.Sprintf("%.0f", amt)
			lbl := fmt.Sprintf("Sell %.0fK Grain (+%.0f coin)", amt, coin)
			tone := ""
			note := sellNote(amt, coin)
			if famineRisk {
				tone = "warn"
				if a.armedAction == "sell_grain:"+arg {
					lbl = fmt.Sprintf("CONFIRM SELL %.0fK GRAIN (Famine Risk!)", amt)
					tone = "bad"
				} else {
					lbl += " [Famine Risk]"
				}
				if note != "" {
					note += " "
				}
				note += "Warning: leaves granaries dangerously thin before winter!"
			}
			return Widget{Kind: WidgetButton, Label: lbl, Text: note, Tone: tone, Disabled: disabled, Action: "sell_grain", Arg: arg}
		}
		sc.Widgets = append(sc.Widgets,
			sellBtn(20, p.GrainSell20Coin, 1),
			sellBtn(40, p.GrainSell40Coin, 20),
			sellBtn(80, p.GrainSell80Coin, 40),
		)
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Buy Emergency Grain"})
		buy20Note := ""
		if tightBlockade && ranBlockade {
			buy20Note = "Blockade-runners already brought one cargo this year."
		} else if tightBlockade {
			buy20Note = "Blockade-runners can slip one small cargo past patrols this year."
		}
		blockConvoyNote := ""
		if tightBlockade {
			blockConvoyNote = "Too large a convoy to slip past the naval blockade."
		}
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Buy 20K Grain (%.0f coin)", p.GrainPriceK*20), Text: buy20Note, Disabled: (tightBlockade && ranBlockade) || a.rawTreasury() < p.GrainPriceK*20, Action: "buy_grain", Arg: "20"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Buy 40K Grain (%.0f coin)", p.GrainPriceK*40), Text: blockConvoyNote, Disabled: tightBlockade || a.rawTreasury() < p.GrainPriceK*40, Action: "buy_grain", Arg: "40"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Buy 80K Grain (%.0f coin)", p.GrainPriceK*80), Text: blockConvoyNote, Disabled: tightBlockade || a.rawTreasury() < p.GrainPriceK*80, Action: "buy_grain", Arg: "80"},
		)
		return sc
	}

	// Steward Hub
	sc.Title = "The Steward's Chamber"
	sc.Subtitle = fmt.Sprintf("Treasury %.0f %s (%+.0f/yr) | Grain %.0f/%.0fK (%+.0fK/yr) | Stability %.0f%%", p.Treasury, p.CurrencyName, p.LastCoinNet, p.GrainStores, p.GranaryCapacity, p.GrainEstNet, p.Stability)
	if p.UrbanFree > 350 && p.AqueductCoveragePct < 55 {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetAlert,
			Tone:  "warn",
			Label: "Waterworks Low",
			Text:  fmt.Sprintf("Aqueduct coverage in %s is only %.0f%%; pestilence threatens crowded wards. Open Public Works to expand waterworks.", p.Capital, p.AqueductCoveragePct),
		})
	} else if p.Works.Highlight != "" {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Text: p.Works.Highlight, Tone: p.Works.Tone})
	}
	sc.Widgets = append(sc.Widgets,
		Widget{Kind: WidgetButton, Label: "&1. Taxes & Coinage", Text: fmt.Sprintf("Tax: %s | Coinage: %s | Purity: %.0f%%", fmtTax(p.Policy.TaxLevel), fmtCoin(p.Policy.CoinPolicy), p.CoinPurity), Action: "sub", Arg: "taxes"},
		Widget{Kind: WidgetButton, Label: "&2. Land & Farms", Text: fmt.Sprintf("Policy: %s | Soil %.0f | Forests %.0f | Smallholders %s", fmtLand(p.Policy.LandPolicy), p.SoilFertility, p.Forests, game.FormatPopK(p.Smallholders)), Action: "sub", Arg: "land"},
		Widget{Kind: WidgetButton, Label: "&3. Public Works & Civic Maintenance", Text: fmt.Sprintf("%s | Stance: %s | Focus: %s | Aqueduct coverage %.0f%%", p.Works.State, fmtCapitalStance(p.Policy.CapitalStance), fmtWorksFocus(p.Policy.WorksFocus, p.IsCoastal), p.AqueductCoveragePct), Action: "sub", Arg: "works"},
		Widget{Kind: WidgetButton, Label: "&4. Slavery & Captives", Text: fmt.Sprintf("Law: %s | Captives: %s | Slaves %s (unrest %.0f%%)", fmtSlavery(p.Policy.SlaveryPolicy), fmtCaptive(p.Policy.CaptivePolicy), game.FormatPopK(p.Slaves), p.SlaveUnrest), Action: "sub", Arg: "slavery"},
		Widget{Kind: WidgetButton, Label: "&5. Granaries, Grain Market & Festivals", Text: fmt.Sprintf("Stores %.0f/%.0fK | Net %+.0fK/yr | Price %.2f coin/K", p.GrainStores, p.GranaryCapacity, p.GrainEstNet, p.GrainPriceK), Action: "sub", Arg: "granary"},
	)
	return sc
}

// ---------------------------------------------------------------------------
// 2. Scholars
// ---------------------------------------------------------------------------

func (a *App) buildScholarsScreen(sc Screen, p *web.PlayerSnapshot) Screen {
	sc.CanBack = true
	sc.BackLabel = "&Back"
	sc.Title = "The Hall of Scholars"
	sc.Subtitle = fmt.Sprintf("Agronomy %d (%.0f%%) | Mechanics %d (%.0f%%) | Civic %d (%.0f%%) | Philosophy %d (%.0f%%)",
		p.Tech.Agronomy, p.Tech.AgronomyProgress,
		p.Tech.Mechanics, p.Tech.MechanicsProgress,
		p.Tech.Civic, p.Tech.CivicProgress,
		p.Tech.Philosophy, p.Tech.PhilosophyProgress)
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("scholars")
	sc.PrimaryLabel = "&End the Year"
	sc.PrimaryAction = "end_year"

	note := fmt.Sprintf("Religion & scholarship: %s (%.0f%% speed). Slave labor drag on innovation: %.0f%%.", p.RelTechNote, p.RelTechMult*100, p.SlaveTechDragPct)
	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: note})

	modestCost, generousCost := 16.0, 38.0
	if a.catalogs != nil && len(a.catalogs.PatronageCosts) > 0 {
		if v, ok := a.catalogs.PatronageCosts["modest"]; ok {
			modestCost = v
		}
		if v, ok := a.catalogs.PatronageCosts["generous"]; ok {
			generousCost = v
		}
	}

	sc.Widgets = append(sc.Widgets,
		Widget{
			Kind:   WidgetRadioGroup,
			ID:     "tech_focus",
			Label:  "Research Focus",
			Action: "tech_focus",
			Options: []RadioOption{
				{Value: "agronomy", Label: fmt.Sprintf("Agronomy (Lvl %d, %.0f%%) — Harvests, soil care, granary yield", p.Tech.Agronomy, p.Tech.AgronomyProgress), Selected: p.Tech.Focus == "agronomy"},
				{Value: "mechanics", Label: fmt.Sprintf("Mechanics (Lvl %d, %.0f%%) — Engineering, siegecraft, ships & chariots", p.Tech.Mechanics, p.Tech.MechanicsProgress), Selected: p.Tech.Focus == "mechanics"},
				{Value: "civic", Label: fmt.Sprintf("Civic Administration (Lvl %d, %.0f%%) — Lowers upkeep & improves commerce", p.Tech.Civic, p.Tech.CivicProgress), Selected: p.Tech.Focus == "civic"},
				{Value: "philosophy", Label: fmt.Sprintf("Natural Philosophy (Lvl %d, %.0f%%) — Medicine, camp health & learning", p.Tech.Philosophy, p.Tech.PhilosophyProgress), Selected: p.Tech.Focus == "philosophy"},
				{Value: "none", Label: "No Directed Focus — Spread modest effort across all branches", Selected: p.Tech.Focus == "none" || p.Tech.Focus == ""},
			},
		},
		Widget{
			Kind:   WidgetRadioGroup,
			ID:     "tech_patronage",
			Label:  "Royal Patronage",
			Action: "tech_patronage",
			Options: []RadioOption{
				{Value: "none", Label: "None (0 coin/yr) — Scholars subsist on private means; slow progress", Selected: p.Policy.TechPatronage == "none"},
				{Value: "modest", Label: fmt.Sprintf("Modest (%.0f %s/yr) — Steady library stipends", modestCost, p.CurrencyName), Selected: p.Policy.TechPatronage == "modest"},
				{Value: "generous", Label: fmt.Sprintf("Generous (%.0f %s/yr) — Royal academy & swift discovery", generousCost, p.CurrencyName), Selected: p.Policy.TechPatronage == "generous"},
			},
		},
	)
	return sc
}

// ---------------------------------------------------------------------------
// 3. Marshal
// ---------------------------------------------------------------------------

func (a *App) buildMarshalScreen(sc Screen, p *web.PlayerSnapshot) Screen {
	sc.CanBack = true
	sc.BackLabel = "&Back"
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("muster")
	sc.PrimaryLabel = "&End the Year"
	sc.PrimaryAction = "end_year"

	blockaded := p.BlockadeSeverityPct >= 15 && p.BlockaderName != ""
	sortieUsed := a.hasActionUsed("break_blockade")
	sortieDisabled := sortieUsed || p.HomeFleet < 4
	sortieText := fmt.Sprintf("Send %d home warships against %s's %d blockading ships (odds: %s). Building ~%d more warships at home deters them without battle.",
		p.HomeFleet, p.BlockaderName, p.BlockaderFleet, fmtSortieOdds(p.BlockadeSortieOdds), p.BlockadeShipsNeeded)
	if sortieUsed {
		sortieText = "Our home fleet has already sallied out against the blockade this year."
	} else if p.HomeFleet < 4 {
		sortieText = fmt.Sprintf("Need at least 4 warships at home to sally out (currently %d at home; build warships or recall fleets first).", p.HomeFleet)
	}

	switch a.sub {
	case "forces":
		sc.Title = "The Marshal — Soldiers, Ships & Horsemen"
		sc.Subtitle = fmt.Sprintf("Standing Army: %s / %s max (sustainable %s) | Fleet: %d ships | Cavalry: %d/%d | Chariots: %d/%d",
			game.FormatComma(p.StandingTroops), game.FormatComma(p.MaxLevyPool), game.FormatComma(p.SustainableTroops),
			p.Fleet, p.FastCavalry, p.MaxFastCavalry, p.Chariots, p.MaxChariots)
		if blockaded {
			sc.Widgets = append(sc.Widgets,
				Widget{
					Kind:  WidgetAlert,
					Tone:  "bad",
					Label: "Naval Blockade",
					Text:  fmt.Sprintf("Enemy Blockade: %s (%d ships) blockades our ports (%.0f%% severity). %s", p.BlockaderName, p.BlockaderFleet, p.BlockadeSeverityPct, sortieText),
				},
				Widget{
					Kind:     WidgetButton,
					Label:    "&Challenge Naval Blockade (Sortie)",
					Text:     sortieText,
					Disabled: sortieDisabled,
					Action:   "military",
					Arg:      "break_blockade",
				},
			)
		}
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Infantry & Regulars"})
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetText, Text: fmt.Sprintf("Recruit cost: %.0f %s + %.1fK grain per 1,000 | Annual upkeep: %.1f coin + %.1fK grain per 1,000", p.RecruitCoinPer1K, p.CurrencyName, p.RecruitGrainPer1K, p.UpkeepCoinPer1K, p.UpkeepGrainPer1K)},
			Widget{Kind: WidgetButton, Label: "Recruit &1,000 Soldiers", Action: "military", Arg: "recruit", Secondary: "1000"},
			Widget{Kind: WidgetButton, Label: "Recruit &2,000 Soldiers", Action: "military", Arg: "recruit", Secondary: "2000"},
			Widget{Kind: WidgetButton, Label: "Recruit &5,000 Soldiers", Action: "military", Arg: "recruit", Secondary: "5000"},
			Widget{Kind: WidgetButton, Label: "Disband 1,000 Soldiers", Disabled: p.HomeTroops < 1000, Action: "military", Arg: "disband", Secondary: "1000"},
			Widget{Kind: WidgetButton, Label: "Disband 2,000 Soldiers", Disabled: p.HomeTroops < 2000, Action: "military", Arg: "disband", Secondary: "2000"},
		)
		if p.IsCoastal {
			perShip := max(1, p.SoldiersPerShip)
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Warships"})
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetText, Text: fmt.Sprintf("Cost: 16 %s and timber per warship. Each warship carries %d soldiers across the sea.", p.CurrencyName, perShip)},
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Build 5 &Warships (80 %s + timber)", p.CurrencyName), Action: "military", Arg: "build_ships", Secondary: "5"},
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Build 10 Warships (160 %s + timber)", p.CurrencyName), Action: "military", Arg: "build_ships", Secondary: "10"},
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Build 25 Warships (400 %s + timber)", p.CurrencyName), Action: "military", Arg: "build_ships", Secondary: "25"},
			)
		}
		if p.MaxFastCavalry > 0 || p.MaxChariots > 0 || p.Chariots > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Horsemen & War-Chariots"})
			if p.MaxFastCavalry > 0 {
				cavRoom := max(0, p.MaxFastCavalry-p.FastCavalry)
				horseNote := "Trade with a horse-breeding realm adds +450 pasture capacity."
				if p.HasHorseTrade {
					horseNote = "Horse trade pact adds +450 remounts to pasture capacity."
				}
				sc.Widgets = append(sc.Widgets,
					Widget{Kind: WidgetText, Text: fmt.Sprintf("Fast Cavalry: %d (%d at home) / %d max. Cost: %.0f %s + %.1fK fodder per 1,000. %s", p.FastCavalry, p.HomeCavalry, p.MaxFastCavalry, p.CavalryCoinPer1K, p.CurrencyName, p.CavalryGrainPer1K, horseNote)},
					Widget{Kind: WidgetButton, Label: "Muster 250 Fast &Cavalry", Disabled: cavRoom < 250, Action: "military", Arg: "recruit_cavalry", Secondary: "250"},
					Widget{Kind: WidgetButton, Label: "Muster 500 Fast Cavalry", Disabled: cavRoom < 500, Action: "military", Arg: "recruit_cavalry", Secondary: "500"},
					Widget{Kind: WidgetButton, Label: "Dismiss 250 Fast Cavalry", Disabled: p.HomeCavalry < 250, Action: "military", Arg: "disband_cavalry", Secondary: "250"},
				)
			}
			if p.MaxChariots > 0 || p.Chariots > 0 {
				chRoom := max(0, p.MaxChariots-p.Chariots)
				noOre5 := p.MineReserves < 2+5*0.2
				noTim5 := p.Forests < 13+5*0.25
				noOre10 := p.MineReserves < 2+10*0.2
				noTim10 := p.Forests < 13+10*0.25
				chNote := func(n int, noOre, noTim bool) string {
					if chRoom < n {
						return "Chariot stables full."
					}
					if noOre {
						return "Too little bronze and iron ore in our mines."
					}
					if noTim {
						return "Forests too thin for seasoned chariot timber."
					}
					return fmt.Sprintf("Costs %.1f %s, timber, ore & fodder; shatters heavy infantry on dry plains.", float64(n)*4.5, p.CurrencyName)
				}
				sc.Widgets = append(sc.Widgets,
					Widget{Kind: WidgetText, Text: fmt.Sprintf("War-Chariots: %d (%d at home) / %d max. Cost: 4.5 %s, timber, ore & 0.25K fodder each.", p.Chariots, p.HomeChariots, p.MaxChariots, p.CurrencyName)},
					Widget{Kind: WidgetButton, Label: "Build 5 War-Chariots", Text: chNote(5, noOre5, noTim5), Disabled: chRoom < 5 || noOre5 || noTim5, Action: "military", Arg: "build_chariots", Secondary: "5"},
					Widget{Kind: WidgetButton, Label: "Build 10 War-Chariots", Text: chNote(10, noOre10, noTim10), Disabled: chRoom < 10 || noOre10 || noTim10, Action: "military", Arg: "build_chariots", Secondary: "10"},
					Widget{Kind: WidgetButton, Label: "Retire 5 War-Chariots", Disabled: p.HomeChariots < 5, Action: "military", Arg: "disband_chariots", Secondary: "5"},
				)
			}
		}
		return sc

	case "readiness":
		sc.Title = "The Marshal — Drill, Walls, Service & Militia"
		sc.Subtitle = fmt.Sprintf("Training: %.0f%% (ceiling %.0f%%) | Fortifications: %.0f | Service: %s (avg %.1f yrs, +%.0f%% vet)", p.ArmyTraining, p.DrillCeiling, p.Fortifications, fmtServiceTerm(p.ServiceTerm), p.AvgServiceYears, p.VeteranBonusPct)
		drillNote := fmt.Sprintf("35 %s (once per year). Raises army discipline toward doctrine ceiling (%.0f%%).", p.CurrencyName, p.DrillCeiling)
		if a.hasActionUsed("drill") {
			drillNote = "Already drilled the army this year."
		} else if p.ArmyTraining >= p.DrillCeiling {
			drillNote = fmt.Sprintf("Training is already at our doctrine's peak (%.0f%%).", p.DrillCeiling)
		} else if p.StandingTroops <= 0 {
			drillNote = "No standing troops to drill."
		}
		fortNote := fmt.Sprintf("45 %s (once per year). Strengthens walls and border fortresses.", p.CurrencyName)
		if a.hasActionUsed("fortify") {
			fortNote = "Already strengthened fortifications this year."
		} else if p.Fortifications >= 95 {
			fortNote = "Fortifications are already formidable (95+)."
		}
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:     WidgetButton,
				Label:    fmt.Sprintf("&Drill the Army (35 %s)", p.CurrencyName),
				Text:     drillNote,
				Disabled: a.hasActionUsed("drill") || p.ArmyTraining >= p.DrillCeiling || p.StandingTroops <= 0 || a.rawTreasury() < 35,
				Action:   "military",
				Arg:      "drill",
			},
			Widget{
				Kind:     WidgetButton,
				Label:    fmt.Sprintf("&Strengthen Fortifications (45 %s)", p.CurrencyName),
				Text:     fortNote,
				Disabled: a.hasActionUsed("fortify") || p.Fortifications >= 95 || a.rawTreasury() < 45,
				Action:   "military",
				Arg:      "fortify",
			},
			Widget{
				Kind:     WidgetRadioGroup,
				ID:       "service_term",
				Label:    "Terms of Military Service (change once per year)",
				Disabled: a.hasActionUsed("service_term"),
				Action:   "military",
				Arg:      "service_term",
				Options: []RadioOption{
					{Value: "short_term", Label: "4-Year Short-Term Levy — Cheaper & larger muster, return home after 4 years", Selected: p.ServiceTerm == "short_term"},
					{Value: "career", Label: "25-Year Career Soldiers — Higher upkeep, harden into seasoned veterans", Selected: p.ServiceTerm == "career"},
				},
			},
			Widget{
				Kind: WidgetText,
				Text: fmt.Sprintf("Current ranks: %s short-term levies and %s career soldiers.", game.FormatComma(p.ShortTermTroops), game.FormatComma(p.CareerTroops)),
			},
		)
		if p.MilitiaThreatObj != "" && !p.MilitiaRaised {
			cap := p.MilitiaCapProvince
			if p.MilitiaThreatObj == "besiege_capital" {
				cap = p.MilitiaCapCapital
			}
			half := (cap.MaxTroops / 200) * 100
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetAlert, Tone: "bad", Label: "Emergency Home Defense", Text: fmt.Sprintf("Incoming threat (%s): up to %s citizens may be called out as militia. %s", game.FormatObjective(p.MilitiaThreatObj), game.FormatComma(cap.MaxTroops), cap.Summary)},
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Call Out %s &Militia (Half)", game.FormatComma(half)), Disabled: half < 200, Action: "military", Arg: "raise_militia", Secondary: fmt.Sprintf("%d", half)},
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Call Out &All %s Militia (Full)", game.FormatComma(cap.MaxTroops)), Disabled: cap.MaxTroops < 200, Action: "military", Arg: "raise_militia", Secondary: fmt.Sprintf("%d", cap.MaxTroops)},
			)
		} else if p.MilitiaRaised {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind: WidgetAlert,
				Tone: "good",
				Text: fmt.Sprintf("%s citizen militia are already called out for home defense this season.", game.FormatComma(p.MilitiaTroops)),
			})
		}
		return sc

	case "campaigns":
		sc.Title = "The Marshal — Plan a Campaign & Armies in the Field"
		sc.Subtitle = fmt.Sprintf("Available at Home: %s soldiers, %d ships (%d soldiers/ship)", game.FormatComma(p.HomeTroops), p.HomeFleet, max(1, p.SoldiersPerShip))
		sc.ShowMap = true
		sc.MapCaption = "Active campaign routes and territories across Kalyria."

		// Incoming invasions
		if len(p.IncomingCampaigns) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Incoming Enemy Invasions"})
			for _, ic := range p.IncomingCampaigns {
				prog := ""
				if ic.Progress > 0 {
					prog = fmt.Sprintf(" | Progress %.0f%%", ic.Progress)
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:  WidgetAlert,
					Tone:  "bad",
					Label: "Invasion Alert",
					Text:  fmt.Sprintf("%s marches %s soldiers against us (%s)%s.", ic.AttackerName, game.FormatComma(ic.TroopsCommitted), ic.ObjectiveLabel, prog),
				})
			}
		}

		// Active outgoing campaigns
		if len(p.MyCampaigns) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Armies in the Field"})
			for _, cp := range p.MyCampaigns {
				mounted := formatMountedParts(cp.CavalryCommitted, cp.ChariotsCommitted)
				if mounted != "" {
					mounted = " (" + mounted + ")"
				}
				marchNote := ""
				if cp.MarchYearsLeft > 0 {
					marchNote = " | Still on the road (arrives next year)"
				}
				sickNote := ""
				if cp.DeadOfSickness > 0 {
					sickNote = fmt.Sprintf(" | %s lost to camp sickness", game.FormatComma(cp.DeadOfSickness))
				}
				supTone := ""
				supWarn := ""
				if cp.SupplyLevel > 0 && cp.SupplyLevel < 38 {
					supTone = "bad"
					supWarn = "\nSTARVING: Soldiers are deserting unless supply lines are secured or the army forages off the land!"
				} else if cp.SupplyLevel > 0 && cp.SupplyLevel < 65 {
					supTone = "warn"
					supWarn = "\nSHORT OF PROVISIONS: Consider switching to Forage or relieving sea lanes."
				}
				cmdr := "Gen. " + cp.GeneralName
				if cp.RulerPresent {
					cmdr = "Your own command"
				}
				sc.Widgets = append(sc.Widgets,
					Widget{
						Kind:  WidgetAlert,
						Tone:  supTone,
						Label: fmt.Sprintf("Campaign against %s (%s)", cp.DefenderName, cp.ObjectiveLabel),
						Text: fmt.Sprintf("%s soldiers%s, %d ships | Supply %.0f%% (%s) | Progress %.0f%% | Led by %s%s%s%s",
							game.FormatComma(cp.TroopsCommitted), mounted, cp.FleetCommitted, cp.SupplyLevel, cp.SupplyMode, cp.Progress, cmdr, marchNote, sickNote, supWarn),
					},
					Widget{
						Kind:   WidgetRadioGroup,
						ID:     "supply_" + cp.ID,
						Label:  "Supply Order for " + cp.DefenderName + " Campaign",
						Action: "military",
						Arg:    "campaign_supply",
						Options: []RadioOption{
							{Value: cp.ID + ":depot", Label: "Supply from Depots (costs grain/coin, preserves discipline)", Selected: cp.SupplyMode == "depot"},
							{Value: cp.ID + ":forage", Label: "Forage off the Land (saves grain, slows march & raises sickness)", Selected: cp.SupplyMode == "forage"},
						},
					},
				)
				recallLbl := "Recall Army from " + cp.DefenderName
				recallTone := ""
				if a.armedAction == "recall_campaign:"+cp.ID {
					recallLbl = "CONFIRM RECALL from " + cp.DefenderName
					recallTone = "bad"
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     recallLbl,
					Tone:      recallTone,
					Action:    "military",
					Arg:       "recall_campaign",
					Secondary: cp.ID,
				})
			}
		}

		// Returning armies on the road home
		if len(p.ReturningArmies) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Armies on the Road Home"})
			for _, r := range p.ReturningArmies {
				extra := formatMountedParts(r.Cavalry, r.Chariots)
				if r.Fleet > 0 {
					if extra != "" {
						extra += ", "
					}
					extra += fmt.Sprintf("%d warships", r.Fleet)
				}
				if extra != "" {
					extra = " (" + extra + ")"
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind: WidgetText,
					Text: fmt.Sprintf("%s soldiers%s returning from %s — due home in spring (%d yr left; cannot fight this year).", game.FormatComma(r.Troops), extra, r.From, max(1, r.YearsLeft)),
				})
			}
		}

		// New Campaign Planner
		targets := a.aliveForeignNations()
		if len(targets) > 0 && p.HomeTroops >= 1000 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Launch a New Campaign"})
			tOpts := make([]RadioOption, 0, len(targets))
			var selTarget *web.NationReport
			for i := range targets {
				n := &targets[i]
				sel := n.ID == a.camp.TargetID
				if sel {
					selTarget = n
				}
				lbl := fmt.Sprintf("%s — Army %s, Fleet %d", n.ShortName, game.FormatComma(n.StandingTroops), n.Fleet)
				if n.AtWar {
					lbl += " [AT WAR]"
				} else if n.IsAllied {
					lbl += " [Ally]"
				}
				if n.TruceYears > 0 {
					lbl += fmt.Sprintf(" [Truce %d yr]", n.TruceYears)
				}
				tOpts = append(tOpts, RadioOption{
					Value:    n.ID,
					Label:    lbl,
					Selected: sel,
					Disabled: n.TruceYears > 0,
				})
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:    WidgetRadioGroup,
				ID:      "camp_target",
				Label:   "Target Realm",
				Action:  "camp_target",
				Options: tOpts,
			})

			if selTarget != nil {
				routeNote := fmt.Sprintf("Route to %s: %s.", selTarget.ShortName, selTarget.RouteDesc)
				if selTarget.FrontierProvince != "" {
					routeNote += fmt.Sprintf(" They hold %s on our frontier, reachable overland this year for a raid or border conquest.", selTarget.FrontierProvince)
				}
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: routeNote})
			}

			if selTarget != nil && !selTarget.IsDirectNeighbor && len(selTarget.TransitOptions) > 0 {
				trOpts := make([]RadioOption, 0, len(selTarget.TransitOptions))
				for _, tr := range selTarget.TransitOptions {
					allowTag := "will grant passage"
					if !tr.WillAllow {
						allowTag = "will refuse: " + tr.Reason
					}
					trOpts = append(trOpts, RadioOption{
						Value:    tr.TransitID,
						Label:    fmt.Sprintf("Via %s (%s, %d yr) — %s", tr.TransitName, tr.Terrain, tr.Distance, allowTag),
						Selected: tr.TransitID == a.camp.TransitID,
					})
				}
				sc.Widgets = append(sc.Widgets,
					Widget{Kind: WidgetRadioGroup, ID: "camp_transit", Label: "March Route", Action: "camp_transit", Options: trOpts},
					Widget{Kind: WidgetCheckBox, ID: "camp_force", Label: "Force passage if transit realm refuses (triggers war with transit realm)", Checked: a.camp.ForcePassage, Action: "camp_force"},
				)
			}

			canNavalRaid := p.IsCoastal && selTarget != nil && selTarget.IsCoastal && p.HomeFleet >= a.shipsNeededFor(1000)
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:   WidgetRadioGroup,
				ID:     "camp_objective",
				Label:  "Campaign Objective",
				Action: "camp_objective",
				Options: []RadioOption{
					{Value: "raid", Label: "Border Raid — Plunder grain, coin & captives without taking territory", Selected: a.camp.Objective == "raid"},
					{Value: "conquer_border", Label: "Seize a Border Province — Annex one enemy province", Selected: a.camp.Objective == "conquer_border"},
					{Value: "besiege_capital", Label: "Besiege the Capital — Compel annual tribute (or conquer if 1 province left)", Selected: a.camp.Objective == "besiege_capital"},
					{Value: "naval_raid", Label: "Coastal Naval Raid — Strike enemy harbors by sea (requires warships)", Selected: a.camp.Objective == "naval_raid", Disabled: !canNavalRaid},
				},
			})

			bySea, dist, transitOpt := a.campaignRouteInfo(selTarget, a.camp.Objective, a.camp.TransitID)
			maxTroops := p.HomeTroops
			if bySea {
				maxTroops = min(p.HomeTroops, p.HomeFleet*max(1, p.SoldiersPerShip))
			}

			if transitOpt != nil && !transitOpt.WillAllow && !a.camp.ForcePassage {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:  WidgetAlert,
					Tone:  "warn",
					Label: "Transit Refusal",
					Text:  fmt.Sprintf("%s will refuse passage (%s). Choose another route or check 'Force passage' above (which sparks war with %s).", transitOpt.TransitName, transitOpt.Reason, transitOpt.TransitName),
				})
			}

			if bySea && maxTroops < 1000 {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:  WidgetAlert,
					Tone:  "bad",
					Label: "Insufficient Warships",
					Text:  fmt.Sprintf("An overseas expedition of at least 1,000 soldiers requires %d warships (%d soldiers/ship), but only %d lie at home. Build warships first.", a.shipsNeededFor(1000), max(1, p.SoldiersPerShip), p.HomeFleet),
				})
			} else {
				if dist >= 2 {
					sc.Widgets = append(sc.Widgets, Widget{
						Kind: WidgetText,
						Text: "Distant overland march: the army spends this year on the road and joins battle next year.",
					})
				}
				troopChoices := uniqueInts([]int{
					min(maxTroops, max(1000, (maxTroops/4/500)*500)),
					min(maxTroops, max(1000, (maxTroops/2/500)*500)),
					min(maxTroops, max(1000, (maxTroops*3/4/500)*500)),
					maxTroops,
				})
				trpOpts := make([]RadioOption, 0, len(troopChoices))
				for _, tc := range troopChoices {
					if tc < 1000 || tc > maxTroops {
						continue
					}
					trpOpts = append(trpOpts, RadioOption{
						Value:    fmt.Sprintf("%d", tc),
						Label:    fmt.Sprintf("%s soldiers (leave %s in garrison)", game.FormatComma(tc), game.FormatComma(p.HomeTroops-tc)),
						Selected: a.camp.Troops == tc,
					})
				}
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetRadioGroup, ID: "camp_troops", Label: "Troops to Commit", Action: "camp_troops", Options: trpOpts})

				if bySea && p.HomeFleet > 0 {
					need := a.shipsNeededFor(a.camp.Troops)
					fleetChoices := uniqueInts([]int{need, max(need, p.HomeFleet/2), p.HomeFleet})
					fOpts := make([]RadioOption, 0, len(fleetChoices))
					for _, fc := range fleetChoices {
						if fc < need || fc > p.HomeFleet {
							continue
						}
						lbl := fmt.Sprintf("%d warships", fc)
						if fc == need {
							lbl += " (minimum transport)"
						} else if fc == p.HomeFleet {
							lbl += " (entire home fleet)"
						}
						fOpts = append(fOpts, RadioOption{
							Value:    fmt.Sprintf("%d", fc),
							Label:    lbl,
							Selected: a.camp.Fleet == fc,
						})
					}
					sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetRadioGroup, ID: "camp_fleet", Label: fmt.Sprintf("Warships to Escort (need at least %d)", need), Action: "camp_fleet", Options: fOpts})
				}

				sc.Widgets = append(sc.Widgets, Widget{
					Kind:    WidgetCheckBox,
					ID:      "camp_ruler",
					Label:   "Lead the campaign in person (boosts morale; Deputy governs the capital)",
					Checked: a.camp.RulerLeads,
					Action:  "camp_ruler",
				})

				// Live Campaign Counsel from the General
				if a.camp.TargetID != "" && a.camp.Troops >= 1000 {
					counsel := a.Session.CampaignCounsel(a.camp.TargetID, a.camp.Objective, a.camp.TransitID, a.camp.Troops, a.camp.Fleet, a.camp.RulerLeads)
					if counsel.Verdict != "" {
						tone := "good"
						if counsel.Level == 1 {
							tone = "warn"
						} else if counsel.Level >= 2 {
							tone = "bad"
						}
						sc.Widgets = append(sc.Widgets, Widget{
							Kind:  WidgetAlert,
							Label: counsel.Verdict,
							Text:  counsel.Text,
							Tone:  tone,
						})
					}
				}

				// Contextual campaign warnings (betrayal, trade loss, allies, exposed homeland, distant march)
				if selTarget != nil {
					if selTarget.IsAllied {
						sc.Widgets = append(sc.Widgets, Widget{
							Kind:  WidgetAlert,
							Tone:  "bad",
							Label: "Ally Betrayal Warning",
							Text:  fmt.Sprintf("%s is our sworn ally! Attacking breaks the alliance and costs 10 Prestige.", selTarget.ShortName),
						})
					}
					if selTarget.HasTrade {
						sc.Widgets = append(sc.Widgets, Widget{
							Kind:  WidgetAlert,
							Tone:  "warn",
							Label: "Trade Pact Severed",
							Text:  fmt.Sprintf("Launching war immediately ends our trade pact with %s.", selTarget.ShortName),
						})
					}
					if !selTarget.AtWar && len(selTarget.AlliesWith) > 0 {
						sc.Widgets = append(sc.Widgets, Widget{
							Kind:  WidgetAlert,
							Tone:  "warn",
							Label: "Enemy Defensive Allies",
							Text:  fmt.Sprintf("%s is allied with %s, who may join the war against us.", selTarget.ShortName, strings.Join(selTarget.AlliesWith, ", ")),
						})
					}
					if p.HomeTroops-a.camp.Troops < 1000 {
						sc.Widgets = append(sc.Widgets, Widget{
							Kind:  WidgetAlert,
							Tone:  "warn",
							Label: "Homeland Exposed",
							Text:  fmt.Sprintf("Only %s soldiers will remain at home to defend our borders this season.", game.FormatComma(max(0, p.HomeTroops-a.camp.Troops))),
						})
					}
					if a.camp.RulerLeads && dist >= 2 {
						sc.Widgets = append(sc.Widgets, Widget{
							Kind:  WidgetAlert,
							Tone:  "warn",
							Label: "Distant March Regency",
							Text:  fmt.Sprintf("Leading a two-year march leaves %s governing %s next spring.", p.Deputy.Titled(), p.Capital),
						})
					}
				}

				needShips := 0
				if bySea {
					needShips = a.shipsNeededFor(a.camp.Troops)
				}
				launchLbl := "&Launch Campaign"
				launchTone := ""
				if a.armedAction == "launch_campaign:"+a.camp.TargetID {
					launchLbl = "CONFIRM &LAUNCH CAMPAIGN"
					launchTone = "bad"
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:     WidgetButton,
					Label:    launchLbl,
					Tone:     launchTone,
					Disabled: selTarget == nil || selTarget.TruceYears > 0 || a.camp.Troops < 1000 || (bySea && a.camp.Fleet < needShips),
					Action:   "launch_campaign",
				})
			}
		} else if p.HomeTroops < 1000 {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind: WidgetAlert,
				Tone: "warn",
				Text: fmt.Sprintf("Launching a campaign requires at least 1,000 soldiers at home (currently %s). Muster more soldiers under Forces first.", game.FormatComma(p.HomeTroops)),
			})
		}
		return sc

	case "officers":
		sc.Title = "The Marshal — Commanders & Military Reform"
		sc.Subtitle = fmt.Sprintf("Doctrine: %s | Gen. %s (Skill %d/10, Loyalty %.0f, %dW-%dL, %s) | %s (Skill %d/10, Loyalty %.0f, %s)",
			p.DoctrineName, p.General.Name, p.General.Competence, p.General.Loyalty, p.General.BattlesWon, p.General.BattlesLost, p.General.Trait,
			p.Deputy.Titled(), p.Deputy.Competence, p.Deputy.Loyalty, p.Deputy.Personality)
		if p.General.Loyalty < 45 {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "bad",
				Label: "Disaffected General",
				Text:  fmt.Sprintf("Gen. %s's loyalty is dangerously low (%.0f/100). Bestow honors (30 %s) or appoint a new commander to prevent mutiny.", p.General.Name, p.General.Loyalty, p.CurrencyName),
			})
		}
		if p.Deputy.Loyalty < 45 {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "warn",
				Label: "Restive Deputy",
				Text:  fmt.Sprintf("%s's loyalty is low (%.0f/100). Leaving the capital unguarded invites intrigue; bestow honors (30 %s) or replace them.", p.Deputy.Titled(), p.Deputy.Loyalty, p.CurrencyName),
			})
		}
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("&Reward Gen. %s (30 %s)", p.General.Name, p.CurrencyName), Text: fmt.Sprintf("%d yrs in post | +16 Loyalty, +0.8 Prestige", p.General.YearsInPost), Disabled: a.rawTreasury() < 30 || a.hasActionUsed("reward_general"), Action: "military", Arg: "reward_general"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Reward &Deputy %s (30 %s)", p.Deputy.Name, p.CurrencyName), Text: fmt.Sprintf("%d yrs in post | +16 Loyalty, +0.8 Prestige", p.Deputy.YearsInPost), Disabled: a.rawTreasury() < 30 || a.hasActionUsed("reward_deputy"), Action: "military", Arg: "reward_deputy"},
		)
		if a.catalogs != nil {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: fmt.Sprintf("Appoint a New General (35 %s)", p.CurrencyName)})
			if p.General.BattlesWon >= 3 && p.General.Loyalty < 55 {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:  WidgetAlert,
					Tone:  "warn",
					Label: "Veteran Grumbling Warning",
					Text:  fmt.Sprintf("Dismissing victorious Gen. %s (%d battles won) while loyalty is strained will anger veteran troops (-3.5 Stability).", p.General.Name, p.General.BattlesWon),
				})
			}
			for i, cand := range a.catalogs.GeneralPool {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     fmt.Sprintf("Appoint %s (Skill %d/10, Trait: %s — 35 %s)", cand.Name, cand.Competence, cand.RoleTrait, p.CurrencyName),
					Disabled:  a.rawTreasury() < 35,
					Action:    "military",
					Arg:       "appoint_general",
					Secondary: fmt.Sprintf("%d", i),
				})
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: fmt.Sprintf("Appoint a New Deputy (30 %s)", p.CurrencyName)})
			for i, cand := range a.catalogs.DeputyPool {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     fmt.Sprintf("Appoint %s (Skill %d/10, Trait: %s — 30 %s)", cand.Name, cand.Competence, cand.RoleTrait, p.CurrencyName),
					Disabled:  a.rawTreasury() < 30,
					Action:    "military",
					Arg:       "appoint_deputy",
					Secondary: fmt.Sprintf("%d", i),
				})
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Reform Military Doctrine"})
			if p.ReformYearsLeft > 0 {
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Text: fmt.Sprintf("Reforming to %s (%d years remaining).", p.ReformTargetName, p.ReformYearsLeft)})
			} else {
				for _, d := range a.catalogs.Doctrines {
					if d.ID == p.DoctrineID {
						continue
					}
					lbl := fmt.Sprintf("Begin Reform to %s (%d yrs, %.0f %s)", d.Name, d.ReformYears, d.ReformCostCoin, p.CurrencyName)
					tone := ""
					if a.armedAction == "reform:"+d.ID {
						lbl = fmt.Sprintf("CONFIRM MILITARY REFORM to %s (%d yrs, %.0f %s)", d.Name, d.ReformYears, d.ReformCostCoin, p.CurrencyName)
						tone = "bad"
					}
					sc.Widgets = append(sc.Widgets, Widget{
						Kind:      WidgetButton,
						Label:     lbl,
						Text:      d.Description,
						Tone:      tone,
						Disabled:  a.rawTreasury() < d.ReformCostCoin,
						Action:    "military",
						Arg:       "reform",
						Secondary: d.ID,
					})
				}
			}
		}
		return sc
	}

	// Marshal Hub
	sc.Title = "The Marshal's War Room"
	sc.Subtitle = fmt.Sprintf("Army: %s (%s at home) | Fleet: %d | Training: %.0f%% | Walls: %.0f | Doctrine: %s",
		game.FormatComma(p.StandingTroops), game.FormatComma(p.HomeTroops), p.Fleet, p.ArmyTraining, p.Fortifications, p.DoctrineName)
	if p.MilitiaThreatObj != "" && !p.MilitiaRaised {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:   WidgetButton,
			Tone:   "bad",
			Label:  fmt.Sprintf("INVASION THREAT (%s) — Call Out Home Militia", game.FormatObjective(p.MilitiaThreatObj)),
			Text:   "An enemy marches to seize our territory. Click to open Readiness & call out citizen militia.",
			Action: "sub",
			Arg:    "readiness",
		})
	}
	if blockaded {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:     WidgetButton,
			Tone:     "bad",
			Label:    fmt.Sprintf("BLOCKADED by %s (%.0f%%) — Challenge Blockade (Sortie)", p.BlockaderName, p.BlockadeSeverityPct),
			Text:     sortieText,
			Disabled: sortieDisabled,
			Action:   "military",
			Arg:      "break_blockade",
		})
	}
	if len(p.IncomingCampaigns) > 0 {
		for _, ic := range p.IncomingCampaigns {
			prog := ""
			if ic.Progress > 0 {
				prog = fmt.Sprintf(" (%.0f%% progress)", ic.Progress)
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "bad",
				Label: "Incoming Invasion",
				Text:  fmt.Sprintf("%s marches %s soldiers against us (%s)%s!", ic.AttackerName, game.FormatComma(ic.TroopsCommitted), ic.ObjectiveLabel, prog),
			})
		}
	}
	retNote := ""
	if p.ReturningTroops > 0 {
		retNote = fmt.Sprintf(" | %s returning home", game.FormatComma(p.ReturningTroops))
	}
	sc.Widgets = append(sc.Widgets,
		Widget{Kind: WidgetButton, Label: "&1. Soldiers, Ships & Horsemen", Text: fmt.Sprintf("Recruit/disband infantry, warships (%d), cavalry (%d), chariots (%d).", p.Fleet, p.FastCavalry, p.Chariots), Action: "sub", Arg: "forces"},
		Widget{Kind: WidgetButton, Label: "&2. Drill, Walls, Service & Militia", Text: fmt.Sprintf("Training %.0f%%/%.0f%% | Walls %.0f | Service: %s", p.ArmyTraining, p.DrillCeiling, p.Fortifications, fmtServiceTerm(p.ServiceTerm)), Action: "sub", Arg: "readiness"},
		Widget{Kind: WidgetButton, Label: "&3. Plan a Campaign & Armies in the Field", Text: fmt.Sprintf("%d active campaign(s) | %s soldiers ready at home%s", len(p.MyCampaigns), game.FormatComma(p.HomeTroops), retNote), Action: "sub", Arg: "campaigns"},
		Widget{Kind: WidgetButton, Label: "&4. Commanders & Military Reform", Text: fmt.Sprintf("Gen. %s (Loyalty %.0f) | Deputy %s (Loyalty %.0f) | Doctrine: %s", p.General.Name, p.General.Loyalty, p.Deputy.Name, p.Deputy.Loyalty, p.DoctrineName), Action: "sub", Arg: "officers"},
	)
	return sc
}

// ---------------------------------------------------------------------------
// 4. Envoys
// ---------------------------------------------------------------------------

func (a *App) buildEnvoysScreen(sc Screen, p *web.PlayerSnapshot) Screen {
	sc.CanBack = true
	sc.BackLabel = "&Back"
	sc.PrimaryLabel = "&End the Year"
	sc.PrimaryAction = "end_year"

	if a.envoyID == "" {
		sc.Title = "The Hall of Envoys"
		sc.Subtitle = "Select a foreign realm to conduct diplomacy, exchange captives, or dispatch spies."
		sc.ShowMap = true
		sc.MapCaption = "Click a realm on the map or choose one below."
		sc.PictureSVG, sc.PictureAlt = a.currentPicture("city")

		for _, n := range a.state.Nations {
			if n.IsPlayer {
				continue
			}
			status := fmt.Sprintf("Relation %+d", n.Relation)
			if !n.Alive {
				status = "Conquered by " + n.ConqueredBy
			} else {
				var tags []string
				if n.AtWar {
					tags = append(tags, "AT WAR")
				}
				if n.IsAllied {
					tags = append(tags, "Allied")
				}
				if n.HasTrade {
					if n.TradeShortTag != "" {
						tags = append(tags, "Trade: "+n.TradeShortTag)
					} else {
						tags = append(tags, "Trade Pact")
					}
				}
				if n.IsTributary {
					tags = append(tags, fmt.Sprintf("Tributary %.0f/yr", n.TributeAmount))
				}
				if n.TruceYears > 0 {
					tags = append(tags, fmt.Sprintf("Truce %dy", n.TruceYears))
				}
				if n.TargetHoldsPriests > 0 {
					tags = append(tags, fmt.Sprintf("HOLDS %d PRIESTS", n.TargetHoldsPriests))
				} else if n.HasCaptives {
					tags = append(tags, "Captives")
				}
				if len(tags) > 0 {
					status += " [" + strings.Join(tags, ", ") + "]"
				}
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:     WidgetButton,
				Label:    fmt.Sprintf("%s — %s", n.Name, status),
				Text:     fmt.Sprintf("%d provs | Pop %s | Army %s | Fleet %d | %s", n.Provinces, game.FormatPopK(n.TotalPop), game.FormatComma(n.StandingTroops), n.Fleet, n.GrainSituation),
				Disabled: !n.Alive,
				Action:   "envoy_select",
				Arg:      n.ID,
			})
		}
		return sc
	}

	tgt := a.nationByID(a.envoyID)
	if tgt == nil || !tgt.Alive {
		a.envoyID = ""
		return a.buildEnvoysScreen(sc, p)
	}

	sc.PictureSVG, sc.PictureAlt = a.currentPicture("city-" + tgt.ID)
	sc.Title = fmt.Sprintf("Envoys — %s", tgt.Name)
	sc.Subtitle = fmt.Sprintf("Capital: %s | Relation: %+d | Army: %s (Drill %.0f%%) | Fleet: %d | Walls: %.0f | Faith: %s (%s)",
		tgt.Capital, tgt.Relation, game.FormatComma(tgt.StandingTroops), tgt.ArmyTraining, tgt.Fleet, tgt.Fortifications, tgt.FaithShortName, tgt.FaithRelation)

	// Subpage switcher
	sc.Widgets = append(sc.Widgets, Widget{
		Kind:   WidgetRadioGroup,
		ID:     "envoy_tab",
		Label:  "Embassy Business",
		Action: "sub",
		Options: []RadioOption{
			{Value: "audience", Label: "Audience & Treaties", Selected: a.sub == "" || a.sub == "audience"},
			{Value: "captives", Label: "Ransom & Prisoner Exchange", Selected: a.sub == "captives"},
			{Value: "spies", Label: "Spies & Covert Operations", Selected: a.sub == "spies"},
		},
	})

	switch a.sub {
	case "captives":
		sc.Widgets = append(sc.Widgets, Widget{
			Kind: WidgetText,
			Text: fmt.Sprintf("We hold: %s soldiers, %.1fK civilians, %d priests of %s.\nThey hold: %s soldiers, %.1fK civilians, %d priests of ours.",
				game.FormatComma(tgt.PlayerHoldsMil), tgt.PlayerHoldsCiv, tgt.PlayerHoldsPriests, tgt.ShortName,
				game.FormatComma(tgt.TargetHoldsMil), tgt.TargetHoldsCiv, tgt.TargetHoldsPriests),
		})
		possibleCount := 0
		for _, pm := range tgt.PrisonerModes {
			if !pm.Possible {
				continue
			}
			possibleCount++
			var parts []string
			if pm.RansomCoin > 0 {
				parts = append(parts, fmt.Sprintf("we receive %.0f coin", pm.RansomCoin))
			}
			if pm.PlayerPaysCoin > 0 {
				parts = append(parts, fmt.Sprintf("we pay %.0f coin", pm.PlayerPaysCoin))
			}
			if pm.PriestsToPlayer > 0 {
				parts = append(parts, fmt.Sprintf("%d priests return", pm.PriestsToPlayer))
			}
			if pm.MilToPlayer > 0 {
				parts = append(parts, fmt.Sprintf("%s soldiers return", game.FormatComma(pm.MilToPlayer)))
			}
			if pm.CivToPlayer >= 0.05 {
				parts = append(parts, fmt.Sprintf("%.1fK civilians return", pm.CivToPlayer))
			}
			if pm.PriestsToTarget > 0 || pm.MilToTarget > 0 || pm.CivToTarget >= 0.05 {
				parts = append(parts, "we release theirs")
			}
			note := pm.Desc
			if len(parts) > 0 {
				note = strings.Join(parts, ", ") + "."
			}
			if pm.Accepted {
				note += " (Expected to accept)"
			} else {
				note += " (Likely to refuse)"
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Label:     pm.Name,
				Text:      note,
				Disabled:  tgt.ExchangeUsed,
				Action:    "prisoner_exchange",
				Arg:       tgt.ID,
				Secondary: pm.ID,
			})
		}
		if possibleCount == 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: "No captive exchange or ransom is possible at present."})
		}

	case "spies":
		sc.Widgets = append(sc.Widgets, Widget{
			Kind: WidgetText,
			Text: fmt.Sprintf("Faith & temple intel: %.0f%% of %s follow our faith | Temple sway: %.0f%%. (One covert operation per realm each year.)",
				tgt.OurFaithThere, tgt.ShortName, tgt.TempleSway),
		})
		if len(tgt.ThirdParties) > 0 {
			tpOpts := make([]RadioOption, 0, len(tgt.ThirdParties))
			if a.thirdPartyID == "" {
				a.thirdPartyID = tgt.ThirdParties[0].NationID
			}
			for _, tp := range tgt.ThirdParties {
				tpOpts = append(tpOpts, RadioOption{
					Value:    tp.NationID,
					Label:    fmt.Sprintf("%s (%s, relation %+d)", tp.NationName, tp.TieLabel, tp.MutualRel),
					Selected: tp.NationID == a.thirdPartyID,
				})
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:    WidgetRadioGroup,
				ID:      "third_party",
				Label:   "Third Party (for Undermine Alliance)",
				Action:  "third_party",
				Options: tpOpts,
			})
		}
		for _, op := range tgt.CovertOps {
			lbl := op.Name
			if op.Available && !tgt.CovertUsed && op.DetectFailPct >= 60 {
				lbl += " [High Exposure Risk]"
			}
			note := fmt.Sprintf("%s — Cost: %.0f %s | Success: %.0f%% | Exposure: %.0f%% (win) / %.0f%% (fail)", op.Desc, op.Cost, p.CurrencyName, op.SuccessPct, op.DetectSuccessPc, op.DetectFailPct)
			if len(op.Factors) > 0 {
				note += " | Factors: " + strings.Join(op.Factors, "; ")
			}
			if !op.Available && op.UnavailableNote != "" {
				note = op.UnavailableNote
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Label:     lbl,
				Text:      note,
				Disabled:  !op.Available || tgt.CovertUsed,
				Action:    "covert",
				Arg:       tgt.ID,
				Secondary: op.ID,
			})
		}

	default: // audience
		// Rich diplomatic intelligence dossier
		var intel []string
		intel = append(intel, fmt.Sprintf("Provinces (%d): %s. Route: %s.", tgt.Provinces, strings.Join(tgt.ProvinceNames, ", "), tgt.RouteDesc))
		if len(tgt.WarsWith) > 0 {
			intel = append(intel, "At war with: "+strings.Join(tgt.WarsWith, ", ")+".")
		}
		if len(tgt.AlliesWith) > 0 {
			intel = append(intel, "Allied with: "+strings.Join(tgt.AlliesWith, ", ")+".")
		}
		if tgt.IsTributary {
			intel = append(intel, fmt.Sprintf("Pays us %.0f %s/yr tribute.", tgt.TributeAmount, p.CurrencyName))
		}
		if tgt.CollapseStage > 0 {
			intel = append(intel, "Domestic strain: "+tgt.CollapseLabel+".")
		}
		if tgt.OurFaithThere >= 5 || tgt.TheirFaithHere >= 5 {
			intel = append(intel, fmt.Sprintf("Faith crossover: %.0f%% of theirs follow our faith; %.0f%% of ours follow theirs (temple sway %.0f%%).", tgt.OurFaithThere, tgt.TheirFaithHere, tgt.TempleSway))
		}
		if tgt.AtWar && tgt.FailedAttacksOnUs >= 3 {
			intel = append(intel, fmt.Sprintf("Chastened: their last %d attacks on us failed; they are rebuilding.", tgt.FailedAttacksOnUs))
		}
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: strings.Join(intel, " ")})

		if !tgt.AtWar && tgt.TradeSummary != "" {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Text: tgt.TradeSummary})
		}
		if tgt.AtWar {
			payAmt := 60.0
			canDemand := false
			if tgt.PeaceEval != nil {
				payAmt = math.Max(60.0, tgt.PeaceEval.RequiredIndemnity)
				canDemand = tgt.PeaceEval.WhiteScore >= 12.0
				reasons := ""
				if len(tgt.PeaceEval.Reasons) > 0 {
					reasons = "\nAssessment: " + strings.Join(tgt.PeaceEval.Reasons, "; ") + "."
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:  WidgetAlert,
					Tone:  "warn",
					Label: fmt.Sprintf("At War with %s", tgt.ShortName),
					Text:  fmt.Sprintf("Peace score: %+.0f (need >= 0 for white peace, >= +12 to dictate terms). Indemnity to buy peace: %.0f %s; victor's demand: %.0f %s.%s", tgt.PeaceEval.WhiteScore, payAmt, p.CurrencyName, tgt.PeaceEval.DemandIndemnity, p.CurrencyName, reasons),
				})
			}
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Send Wartime &Gift (40 %s)", p.CurrencyName), Text: "Softens hostility slightly; peace still rests on arms or indemnity.", Disabled: tgt.GiftUsed || a.rawTreasury() < 40, Action: "diplomacy", Arg: tgt.ID, Secondary: "gift"},
				Widget{Kind: WidgetButton, Label: "&Propose White Peace", Action: "diplomacy", Arg: tgt.ID, Secondary: "peace"},
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Offer Peace with &Indemnity (%.0f %s)", payAmt, p.CurrencyName), Disabled: a.rawTreasury() < payAmt, Action: "diplomacy", Arg: tgt.ID, Secondary: "peace_indemnity"},
				Widget{Kind: WidgetButton, Label: "&Demand Victor's Peace & Tribute", Text: "Requires peace score >= +12.", Disabled: !canDemand, Action: "diplomacy", Arg: tgt.ID, Secondary: "peace_demand"},
			)
		} else {
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Send Diplomatic &Gift (40 %s)", p.CurrencyName), Disabled: tgt.GiftUsed || a.rawTreasury() < 40, Action: "diplomacy", Arg: tgt.ID, Secondary: "gift"},
			)
			if tgt.HasTrade {
				cancelLbl := "End &Trade Pact with " + tgt.ShortName
				cancelTone := ""
				if a.armedAction == "cancel_trade:"+tgt.ID {
					cancelLbl = "CONFIRM END TRADE PACT with " + tgt.ShortName
					cancelTone = "bad"
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     cancelLbl,
					Text:      "Halts bilateral grain and merchant convoys and cools relations (-12).",
					Tone:      cancelTone,
					Action:    "diplomacy",
					Arg:       tgt.ID,
					Secondary: "cancel_trade",
				})
			} else {
				tradeNote := "Exchanges surplus grain and goods for coin."
				if tgt.TradeShortTag != "" {
					tradeNote = fmt.Sprintf("%s (%+.0f %s/yr est.).", tgt.TradeShortTag, tgt.TradeNetCoin, p.CurrencyName)
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     "Propose &Trade Pact",
					Text:      tradeNote,
					Action:    "diplomacy",
					Arg:       tgt.ID,
					Secondary: "trade",
				})
			}
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetButton, Label: "Propose &Alliance", Disabled: tgt.IsAllied, Action: "diplomacy", Arg: tgt.ID, Secondary: "alliance"},
			)
			warLbl := "Declare &War on " + tgt.ShortName
			if tgt.IsAllied {
				warLbl = "Betray Ally & Declare &War on " + tgt.ShortName
			}
			if a.armedAction == "war:"+tgt.ID || a.armedAction == "declare_war:"+tgt.ID {
				warLbl = "CONFIRM DECLARATION OF WAR on " + tgt.ShortName
			}
			var warNotes []string
			if tgt.IsAllied {
				warNotes = append(warNotes, "BETRAYAL: breaks our alliance (-10 Prestige)!")
			}
			if tgt.HasTrade {
				warNotes = append(warNotes, "Severs our active trade pact.")
			}
			if len(tgt.AlliesWith) > 0 {
				warNotes = append(warNotes, "Their allies ("+strings.Join(tgt.AlliesWith, ", ")+") may join them.")
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Label:     warLbl,
				Text:      strings.Join(warNotes, " "),
				Tone:      "bad",
				Disabled:  tgt.TruceYears > 0,
				Action:    "diplomacy",
				Arg:       tgt.ID,
				Secondary: "declare_war",
			})
		}
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:     WidgetButton,
			Label:    "&March Against " + tgt.ShortName + " (Open Campaign Planner)",
			Disabled: p.HomeTroops < 1000 || tgt.TruceYears > 0,
			Action:   "march_against",
			Arg:      tgt.ID,
		})
	}

	return sc
}

// ---------------------------------------------------------------------------
// 5. Temple
// ---------------------------------------------------------------------------

func (a *App) buildTempleScreen(sc Screen, p *web.PlayerSnapshot) Screen {
	sc.CanBack = true
	sc.BackLabel = "&Back"
	sc.Title = "The Temple & Priesthood"
	sc.Subtitle = fmt.Sprintf("%s (%s) | Influence %.0f%% | Satisfaction %.0f%% | Temples %.0f | Battle Fervor +%.0f%%",
		p.StateReligionName, p.PriesthoodName, p.PriesthoodInfluence, p.PriesthoodSatisfaction, p.TempleNetwork, p.BattleFervorPct)
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("city")
	sc.PrimaryLabel = "&End the Year"
	sc.PrimaryAction = "end_year"

	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: p.StateReligionDesc})

	if p.PendingRequest != nil {
		req := p.PendingRequest
		if !req.Accepted {
			reqCoin := a.pendingRequestCoinCost(req)
			grantLbl := "&Grant Priesthood Petition"
			grantNote := ""
			grantDisabled := false
			if reqCoin > 0 {
				grantLbl = fmt.Sprintf("&Grant Priesthood Petition (%.0f %s)", reqCoin, p.CurrencyName)
				if a.rawTreasury() < reqCoin {
					grantDisabled = true
					grantNote = fmt.Sprintf("Requires %.0f %s in the treasury (have %.0f).", reqCoin, p.CurrencyName, math.Floor(a.rawTreasury()))
				}
			}
			if req.Kind == "conquest_urge" && req.TargetNationID != "" {
				if tgt := a.nationByID(req.TargetNationID); tgt != nil && tgt.Alive && !tgt.AtWar && tgt.TruceYears > 0 {
					grantDisabled = true
					grantNote = fmt.Sprintf("Blocked by Peace Truce with %s (%d yr left); refuse or wait until the truce expires.", tgt.ShortName, tgt.TruceYears)
				}
			}
			reqDesc := req.Description
			if req.Kind == "conquest_urge" {
				reqDesc += "\nWarning: Granting swears a binding holy vow to strike them within the deadline; breaking it brings severe priestly wrath."
			}
			refuseLbl := "Re&fuse Petition"
			refuseTone := ""
			if a.armedAction == "religion:refuse" {
				refuseLbl = "CONFIRM RE&FUSE PETITION"
				refuseTone = "bad"
			}
			refuseNote := ""
			if p.PriesthoodSatisfaction < 55 || p.PriesthoodInfluence >= 60 {
				refuseNote = "Warning: Refusing sharply angers the priesthood and risks religious discord."
			}
			sc.Widgets = append(sc.Widgets,
				Widget{
					Kind:  WidgetAlert,
					Tone:  "warn",
					Label: fmt.Sprintf("Petition from %s: %s (%d yr left to answer)", p.PriesthoodName, req.Title, req.YearsLeft),
					Text:  reqDesc,
				},
				Widget{Kind: WidgetButton, Label: grantLbl, Text: grantNote, Disabled: grantDisabled, Action: "religion", Arg: "answer_request", Secondary: "accept"},
				Widget{Kind: WidgetButton, Label: refuseLbl, Text: refuseNote, Tone: refuseTone, Action: "religion", Arg: "answer_request", Secondary: "refuse"},
			)
		} else {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "good",
				Label: fmt.Sprintf("Sworn Mandate: %s (%d yr remaining)", req.Title, req.YearsLeft),
				Text:  req.Description,
			})
		}
	}

	if p.CaptivePriestsTotal > 0 {
		for _, h := range p.CaptivePriestsHolders {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Tone:      "bad",
				Label:     fmt.Sprintf("%s holds %d of our priests — Meet Envoys to Ransom", h.NationName, h.Count),
				Text:      "Every year priests remain unransomed deepens the anger of the priesthood.",
				Action:    "door",
				Arg:       "envoys",
				Secondary: h.NationID,
			})
		}
	}

	if p.PriesthoodInfluence >= 60 && p.PriesthoodSatisfaction < 55 {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetAlert,
			Tone:  "warn",
			Label: "Restless Priesthood Warning",
			Text:  "The priesthood holds strong sway over the populace and is already uneasy; restraining them risks religious discord or strife.",
		})
	}
	sc.Widgets = append(sc.Widgets, Widget{
		Kind:   WidgetRadioGroup,
		ID:     "rel_policy",
		Label:  "Religious Stance",
		Action: "religion",
		Arg:    "policy",
		Options: []RadioOption{
			{Value: "patronize", Label: fmt.Sprintf("Patronize (%.0f %s/yr) — Pleases priests, spreads faith", p.PatronizeCost, p.CurrencyName), Selected: p.ReligiousPolicy == "patronize"},
			{Value: "balanced", Label: "Balanced Stewardship — Respectful distance without royal stipends", Selected: p.ReligiousPolicy == "balanced"},
			{Value: "restrain", Label: "Restrain — Curbs clerical power & speeds scholars, angers priests", Selected: p.ReligiousPolicy == "restrain"},
		},
	})

	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Temple Actions (Once per Year)"})
	ritesUsed := p.RitesHeldThisYear || a.hasActionUsed("sacred_rites")
	stateShare := 100.0
	for _, f := range p.FaithShares {
		if f.IsState {
			stateShare = f.SharePct
			break
		}
	}
	alreadyUnified := stateShare >= 98.0
	projCost := 85.0
	projCostLbl := fmt.Sprintf("85 %s + timber", p.CurrencyName)
	if p.Forests < 17 {
		if a.hasTimberPartner() {
			projCost += 18.0
		} else {
			projCost += 40.0
		}
		projCostLbl = fmt.Sprintf("%.0f %s (incl. imported timber)", projCost, p.CurrencyName)
	}
	missNote := "Converts minority faiths toward " + p.StateReligionShort + "."
	if alreadyUnified {
		missNote = "Your populace is already unified in the state religion."
	}
	sc.Widgets = append(sc.Widgets,
		Widget{Kind: WidgetButton, Label: fmt.Sprintf("&Donate to Temples (35 %s)", p.CurrencyName), Text: "Pleases the priesthood (+10 Satisfaction) and steadies the people (+3 Stability).", Disabled: a.rawTreasury() < 35 || a.hasActionUsed("temple_donate"), Action: "religion", Arg: "donate"},
		Widget{Kind: WidgetButton, Label: fmt.Sprintf("Sponsor Temple &Project (%s)", projCostLbl), Text: "Builds a grand sanctuary (+10 Temples, +12 Satisfaction, +4 Stability, +2 Works).", Disabled: a.rawTreasury() < projCost || a.hasActionUsed("temple_project"), Action: "religion", Arg: "project"},
		Widget{Kind: WidgetButton, Label: fmt.Sprintf("Hold Sacred &Rites (25 %s, 6K grain)", p.CurrencyName), Text: "Heartens soldiers in battle and steadies the people against bad seasons and plague.", Disabled: a.rawTreasury() < 25 || a.rawGrain() < 6 || ritesUsed, Action: "religion", Arg: "rites"},
		Widget{Kind: WidgetButton, Label: fmt.Sprintf("Dispatch &Missionaries (45 %s)", p.CurrencyName), Text: missNote, Disabled: a.rawTreasury() < 45 || a.hasActionUsed("missionary") || alreadyUnified, Action: "religion", Arg: "missionary"},
	)

	if len(p.FaithShares) > 0 {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Faiths in the Realm"})
		for _, f := range p.FaithShares {
			line := fmt.Sprintf("%s: %.1f%%", f.Name, f.SharePct)
			if f.IsState {
				line += " [State Faith]"
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: line})
			if f.Adoptable && !f.IsState {
				lbl := "Adopt " + f.ShortName + " as State Faith"
				tone := ""
				if a.armedAction == "adopt:"+f.ReligionID {
					lbl = "CONFIRM ADOPT STATE FAITH: " + f.ShortName
					tone = "bad"
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     lbl,
					Text:      "Major religious upheaval; replaces the state priesthood.",
					Tone:      tone,
					Action:    "religion",
					Arg:       "adopt",
					Secondary: f.ReligionID,
				})
			}
		}
	}

	return sc
}

// ---------------------------------------------------------------------------
// Field Camp
// ---------------------------------------------------------------------------

func (a *App) buildFieldCampScreen(sc Screen) Screen {
	p := a.state.Player
	sc.Title = fmt.Sprintf("In the Field — Year %d", a.state.WorldMeta.Year)
	sc.Subtitle = fmtRulerLocation(p)
	sc.ShowMap = true
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("camp")

	if len(a.state.DeputyReport) > 0 {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetReadOnlyBox,
			Label: fmt.Sprintf("Dispatches from %s in %s", p.Deputy.Titled(), p.Capital),
			Text:  strings.Join(a.state.DeputyReport, "\n"),
		})
	}

	if p.RulerCampaign != nil {
		cp := p.RulerCampaign
		mounted := formatMountedParts(cp.CavalryCommitted, cp.ChariotsCommitted)
		if mounted != "" {
			mounted = " (" + mounted + ")"
		}
		supTone := ""
		supNote := ""
		if cp.SupplyLevel > 0 && cp.SupplyLevel < 38 {
			supTone = "bad"
			supNote = "\nCRITICAL: Provisions are nearly exhausted; soldiers risk starvation and desertion unless supply lines are secured or the host forages."
		} else if cp.SupplyLevel > 0 && cp.SupplyLevel < 65 {
			supTone = "warn"
			supNote = "\nProvisions are running thin."
		}
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:  WidgetAlert,
				Tone:  supTone,
				Label: fmt.Sprintf("Field Army against %s (%s)", cp.DefenderName, cp.ObjectiveLabel),
				Text: fmt.Sprintf("%s soldiers%s | Supply %.0f%% (%s) | Progress %.0f%%%s",
					game.FormatComma(cp.TroopsCommitted), mounted, cp.SupplyLevel, cp.SupplyMode, cp.Progress, supNote),
			},
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "camp_supply",
				Label:  "Field Supply Order",
				Action: "military",
				Arg:    "campaign_supply",
				Options: []RadioOption{
					{Value: cp.ID + ":depot", Label: "Draw from Depots (costs grain/coin, preserves discipline)", Selected: cp.SupplyMode == "depot"},
					{Value: cp.ID + ":forage", Label: "Forage off the Countryside (saves grain, slows march & raises sickness)", Selected: cp.SupplyMode == "forage"},
				},
			},
			Widget{Kind: WidgetButton, Label: "&Remain with the Army and Press the Campaign", Action: "field_camp", Arg: "stay"},
			Widget{
				Kind:   WidgetButton,
				Label:  ternaryStr(a.armedAction == "field_camp:ride_home", "CONFIRM RIDE &HOME to "+p.Capital, "Ride &Home to "+p.Capital+" (leave General in command)"),
				Tone:   ternaryStr(a.armedAction == "field_camp:ride_home", "bad", ""),
				Action: "field_camp",
				Arg:    "ride_home",
			},
			Widget{
				Kind:   WidgetButton,
				Label:  ternaryStr(a.armedAction == "field_camp:recall", "CONFIRM SOUND RE&CALL (Abandon Campaign)", "Sound the Re&call (bring the whole host home)"),
				Tone:   ternaryStr(a.armedAction == "field_camp:recall", "bad", ""),
				Action: "field_camp",
				Arg:    "recall",
			},
		)
	} else {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:   WidgetButton,
			Label:  "&Continue the Homeward March",
			Action: "field_camp",
			Arg:    "continue_return",
		})
	}
	return sc
}

// ---------------------------------------------------------------------------
// Mid-Year Interactive Prompts
// ---------------------------------------------------------------------------

func (a *App) buildPromptScreen(sc Screen) Screen {
	pr := a.state.PendingPrompt
	if pr == nil {
		return sc
	}
	sc.Title = pr.Title
	sc.Subtitle = fmt.Sprintf("Mid-Year Decision — Year %d", a.state.WorldMeta.Year)
	if pr.Kind == "tactic" && pr.Me != nil && pr.Me.Weather != "" && pr.Me.Weather != "Normal" {
		sc.Subtitle += fmt.Sprintf(" | Weather on the field: %s", pr.Me.Weather)
	}
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("prompt")
	sc.ShowMap = pr.Kind == "transit" || pr.Kind == "visit"

	// For tactical battles, show pre-battle alerts and naval clash on Round 1 only to avoid clutter.
	if pr.Kind != "tactic" || pr.RoundNum <= 1 {
		for _, al := range pr.Alerts {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "bad", Text: al})
		}
	}
	if pr.Kind == "tactic" {
		if pr.RoundNum <= 1 {
			for _, br := range pr.Briefing {
				if strings.HasPrefix(br, "NAVAL") {
					sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Label: "Naval Engagement", Text: strings.TrimPrefix(br, "NAVAL CLASH: ")})
				} else {
					sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: strings.TrimPrefix(br, "Battle Factors -> ")})
				}
			}
		}
	} else {
		for _, br := range pr.Briefing {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: br})
		}
	}
	if pr.Description != "" {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: pr.Description})
	}
	if pr.Kind == "tactic" && len(pr.PrevReports) > 0 && pr.Me != nil && pr.Enemy != nil {
		rep := pr.PrevReports[len(pr.PrevReports)-1]
		playerAtk := !pr.Me.IsDefender
		myTacID, foeTacID := rep.DefenderTactic, rep.AttackerTactic
		mySide := "defender"
		if playerAtk {
			myTacID, foeTacID = rep.AttackerTactic, rep.DefenderTactic
			mySide = "attacker"
		}
		myTac, foeTac := tacticDisplayName(myTacID), tacticDisplayName(foeTacID)
		edge := "Momentum: Evenly contested along the line."
		tone := ""
		if pr.Enemy.Morale < 22 || pr.Enemy.Troops <= 0 {
			edge, tone = fmt.Sprintf("%s's line is breaking!", pr.Enemy.Name), "good"
		} else if pr.Me.Morale < 22 || pr.Me.Troops <= 0 {
			edge, tone = "Our line is wavering!", "bad"
		} else if rep.Edge == mySide {
			edge, tone = "Momentum: Our host holds the upper hand.", "good"
		} else if rep.Edge != "" && rep.Edge != mySide {
			edge, tone = fmt.Sprintf("Momentum: %s presses the advantage.", pr.Enemy.Name), "bad"
		}
		hdr := fmt.Sprintf("Field Dispatch — Round %d", rep.RoundNum)
		if rep.CommanderControlledPlayer {
			hdr += " (General Led)"
		}
		body := fmt.Sprintf("Our order: %s | Foe order: %s\n%s\n%s", myTac, foeTac, rep.Narrative, edge)
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetAlert,
			Tone:  tone,
			Label: hdr,
			Text:  strings.TrimSpace(body),
		})
	}
	if pr.Chart != nil {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetReadOnlyBox,
			Label: pr.Chart.Title,
			Text:  formatBattleChart(pr.Chart),
		})
	}

	switch pr.Kind {
	case "transit":
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: "&Grant Military Passage", Action: "prompt_bool", Arg: "true"},
			Widget{Kind: WidgetButton, Label: "&Refuse Passage", Action: "prompt_bool", Arg: "false"},
		)
	case "envoy":
		acc := pr.AcceptLabel
		if acc == "" {
			acc = "Accept Proposal"
		}
		ref := pr.RefuseLabel
		if ref == "" {
			ref = "Refuse Proposal"
		}
		accLbl, refLbl := "&1. "+acc, "&2. "+ref
		if len(acc) > 0 && len(ref) > 0 && strings.ToLower(acc[:1]) != strings.ToLower(ref[:1]) {
			accLbl, refLbl = "&"+acc, "&"+ref
		}
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: accLbl, Action: "prompt_bool", Arg: "true"},
			Widget{Kind: WidgetButton, Label: refLbl, Action: "prompt_bool", Arg: "false"},
		)
	case "militia":
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetText, Text: fmt.Sprintf("Maximum militia: %s | %s", game.FormatComma(pr.MilitiaMax), pr.MilitiaSummary)},
			Widget{Kind: WidgetTextInput, ID: "militia_amt", Label: "Citizens to &Call Out (200 to " + game.FormatComma(pr.MilitiaMax) + ")", Text: a.militiaInput, Action: "prompt_militia_input"},
			Widget{Kind: WidgetButton, Label: "&Mobilize Entered Number", Action: "prompt_militia", Arg: "input"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Call Out &All %s Militia", game.FormatComma(pr.MilitiaMax)), Action: "prompt_militia", Arg: fmt.Sprintf("%d", pr.MilitiaMax)},
			Widget{Kind: WidgetButton, Label: "&Spare the Citizens (0 Militia)", Action: "prompt_militia", Arg: "0"},
		)
	case "visit":
		if pr.DistantWarning != "" {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Label: "Distant Front Warning", Text: pr.DistantWarning})
		}
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: "&Ride Out and Command the Battle", Action: "prompt_bool", Arg: "true"},
			Widget{Kind: WidgetButton, Label: "&Leave Command to the General", Action: "prompt_bool", Arg: "false"},
		)
	case "post_visit":
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: "&Winter in Camp with the Army", Action: "prompt_bool", Arg: "true"},
			Widget{Kind: WidgetButton, Label: "&Return Home to the Capital", Action: "prompt_bool", Arg: "false"},
		)
	case "tactic":
		first := pr.RoundNum <= 1
		if pr.Me != nil {
			if txt := a.formatSideMakeup(pr.Me, "Our army", first, pr.AwayTroops); txt != "" {
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: txt})
			}
		}
		if pr.Enemy != nil {
			if txt := a.formatSideMakeup(pr.Enemy, pr.Enemy.Name, first, 0); txt != "" {
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: txt})
			}
		}
		if pr.IsMilitiaForce {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind: WidgetAlert,
				Tone: "warn",
				Text: "Irregular citizen militia form the bulk of our host; disciplined close-order maneuvers are beyond them.",
			})
		}
		if pr.AdviceHeader != "" {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  "good",
				Label: pr.AdviceHeader,
				Text:  pr.AdviceText,
			})
		}
		for i, t := range pr.Tactics {
			lbl := fmt.Sprintf("&%d. %s", i+1, t.Name)
			if t.Advised {
				lbl += " [Advised]"
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:   WidgetButton,
				Label:  lbl,
				Text:   strings.TrimSpace(t.Desc + " " + t.Hint),
				Action: "prompt_tactic",
				Arg:    t.ID,
			})
		}
	}
	return sc
}

func (a *App) formatSideMakeup(side *game.BattleSideState, name string, first bool, away int) string {
	var bits []string
	if side.MilitiaTroops > 0 {
		bits = append(bits, fmt.Sprintf("%s regulars + %s militia", game.FormatComma(max(0, side.Troops-side.MilitiaTroops)), game.FormatComma(side.MilitiaTroops)))
	}
	if side.FastCavalry > 0 {
		bits = append(bits, fmt.Sprintf("%s fast horsemen", game.FormatComma(side.FastCavalry)))
	}
	if side.Chariots > 0 {
		bits = append(bits, fmt.Sprintf("%d war-chariots", side.Chariots))
	}
	if first {
		docName := side.DoctrineID
		if a.catalogs != nil {
			for _, d := range a.catalogs.Doctrines {
				if d.ID == side.DoctrineID {
					docName = d.Name
					break
				}
			}
		}
		bits = append(bits, fmt.Sprintf("training %.0f%% (%s)", side.Training, docName))
	}
	if first && side.Fortifications > 0 {
		bits = append(bits, fmt.Sprintf("fortifications %.0f", side.Fortifications))
	}
	coh := side.Cohesion
	if coh <= 0 {
		coh = 100
	}
	if coh < 85 {
		state := "ranks shaken"
		if coh < 50 {
			state = "severe disorder"
		} else if coh < 68 {
			state = "ranks disordered"
		}
		bits = append(bits, fmt.Sprintf("%s (cohesion %.0f%%)", state, coh))
	}
	if side.Fatigue >= 25 {
		state := "winded"
		if side.Fatigue >= 55 {
			state = "exhausted"
		} else if side.Fatigue >= 38 {
			state = "growing weary"
		}
		bits = append(bits, fmt.Sprintf("%s (fatigue %.0f%%)", state, side.Fatigue))
	}
	var out string
	if len(bits) > 0 {
		out = fmt.Sprintf("%s: %s.", name, strings.Join(bits, "; "))
	}
	if away > 0 {
		if out != "" {
			out += " "
		}
		out += fmt.Sprintf("Another %s of our soldiers are away on campaign or marching home and cannot reach this field.", game.FormatComma(away))
	}
	return out
}

// ---------------------------------------------------------------------------
// Year-End Summary
// ---------------------------------------------------------------------------

func (a *App) buildSummaryScreen(sc Screen) Screen {
	sum := a.state.LastSummary
	if sum == nil {
		return sc
	}
	sc.Title = fmt.Sprintf("Chronicle of Year %d", sum.Year)
	sc.ShowMap = true
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("city")

	// Count available battle pictures for this year and show the selected one
	battlePics := 0
	for i := 0; i < 12; i++ {
		if _, _, ok := a.Session.Picture(fmt.Sprintf("battle-%d", i)); ok {
			battlePics++
		} else {
			break
		}
	}
	if battlePics > 0 {
		idx := a.battlePicIdx
		if idx < 0 || idx >= battlePics {
			idx = 0
		}
		sc.PictureSVG, sc.PictureAlt = a.currentPicture(fmt.Sprintf("battle-%d", idx))
	}

	over := (a.state.WorldMeta != nil && a.state.WorldMeta.GameOver) || (a.state.Player != nil && !a.state.Player.Alive)
	if over {
		sc.PrimaryLabel = "&See How It Ends"
	} else if a.state.WorldMeta != nil {
		sc.PrimaryLabel = fmt.Sprintf("&Begin Year %d", a.state.WorldMeta.Year)
	} else {
		sc.PrimaryLabel = "&Continue to Next Year"
	}
	sc.PrimaryAction = "continue_summary"
	sc.PrimaryDefault = true

	if sum.Story != nil {
		st := sum.Story
		sc.Subtitle = st.Headline
		if len(st.Announcements) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Major Announcements"})
			for _, ann := range st.Announcements {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:  WidgetAlert,
					Tone:  ann.Tone,
					Label: ann.Title,
					Text:  ann.Text,
				})
			}
		} else if st.Climate != "" {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Label: "Climate Shift", Text: st.Climate})
		}
		if len(st.Deltas) > 0 {
			var lines []string
			for _, d := range st.Deltas {
				lines = append(lines, fmt.Sprintf("%-18s %s -> %s", d.Label+":", d.Before, d.After))
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetReadOnlyBox,
				Label: "Year's Change",
				Text:  strings.Join(lines, "\n"),
			})
		}
		if len(st.Deputy) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetReadOnlyBox,
				Label: "Dispatches from the Capital (Deputy)",
				Text:  strings.Join(st.Deputy, "\n"),
			})
		}
		if len(st.Battles) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Battles of the Year"})
			if battlePics > 1 {
				picOpts := make([]RadioOption, 0, battlePics)
				for i := 0; i < battlePics; i++ {
					title := fmt.Sprintf("Battle %d", i+1)
					if i < len(st.Battles) && st.Battles[i].Title != "" {
						title = st.Battles[i].Title
					}
					picOpts = append(picOpts, RadioOption{
						Value:    fmt.Sprintf("%d", i),
						Label:    title,
						Selected: i == a.battlePicIdx,
					})
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:    WidgetRadioGroup,
					ID:      "summary_battle_pic",
					Label:   "Show Battle Artwork",
					Action:  "summary_battle_pic",
					Options: picOpts,
				})
			}
			for _, b := range st.Battles {
				tone := "warn"
				switch b.Outcome {
				case "won":
					tone = "good"
				case "lost":
					tone = "bad"
				}
				body := b.Text
				if b.Chart != nil {
					body += "\n\n" + formatBattleChart(b.Chart)
				}
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Label: b.Title, Text: body, Tone: tone})
				if len(b.Details) > 0 {
					sc.Widgets = append(sc.Widgets, Widget{
						Kind:  WidgetReadOnlyBox,
						Label: "How the Battle Went (" + b.Title + ")",
						Text:  strings.Join(b.Details, "\n"),
					})
				}
			}
		}
		if len(st.Realm) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Events in the Realm"})
			for _, r := range st.Realm {
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Text: r.Text, Tone: r.Tone})
			}
		}
		if len(st.Minor) > 0 {
			var lines []string
			for _, m := range st.Minor {
				lines = append(lines, "• "+m)
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetReadOnlyBox,
				Label: "Lesser Matters at Home",
				Text:  strings.Join(lines, "\n"),
			})
		}
		if len(st.World) > 0 || len(st.WorldMore) > 0 {
			var lines []string
			for _, wl := range st.World {
				lines = append(lines, "• "+wl.Text)
			}
			if len(st.WorldMore) > 0 {
				if len(lines) > 0 {
					lines = append(lines, "", "Other news:")
				}
				for _, wm := range st.WorldMore {
					lines = append(lines, "• "+wm)
				}
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetReadOnlyBox,
				Label: "Tidings from Abroad",
				Text:  strings.Join(lines, "\n"),
			})
		}
	} else {
		var lines []string
		lines = append(lines, sum.PlayerNotes...)
		lines = append(lines, sum.BattleNotes...)
		lines = append(lines, sum.WorldNews...)
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetReadOnlyBox, Label: "Year Report", Text: strings.Join(lines, "\n")})
	}
	return sc
}

// ---------------------------------------------------------------------------
// Game Over / Epitaph
// ---------------------------------------------------------------------------

func (a *App) buildGameOverScreen(sc Screen) Screen {
	sc.Title = "The Chronicle Closes"
	sc.ShowMap = true
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("city")

	if ep := a.state.Epitaph; ep != nil {
		sc.Title = ep.Title
		sc.Subtitle = fmt.Sprintf("Year %d", ep.Year)
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Text: ep.Verdict})
		var rows []string
		for _, r := range ep.Rows {
			rows = append(rows, fmt.Sprintf("%-20s  Then: %-14s  Now: %s", r.Label, r.Then, r.Now))
		}
		if len(rows) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetReadOnlyBox, Label: "Then and Now", Text: strings.Join(rows, "\n")})
		}
		if len(ep.Moments) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetReadOnlyBox, Label: "Memorable Years", Text: strings.Join(ep.Moments, "\n")})
		}
	}
	if len(a.state.Chronicle) > 0 {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetButton, Label: "&Annals & Full Chronicle", Action: "overlay", Arg: "chronicle"})
	}
	if a.state.Player != nil && a.state.Player.Alive {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetButton, Label: "&Rule On (Endless Mode)", Action: "endless_mode"})
	}
	sc.PrimaryLabel = "&New Chronicle"
	sc.PrimaryAction = "return_title"
	sc.PrimaryDefault = true
	return sc
}

// ---------------------------------------------------------------------------
// Overlays: Overview, Chronicle, Save Copy, Help
// ---------------------------------------------------------------------------

func (a *App) buildOverlay(sc Screen) Screen {
	sc.CanBack = true
	sc.BackLabel = "&Close"
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("city")

	switch a.overlay {
	case "overview":
		p := a.state.Player
		if p == nil {
			a.overlay = ""
			return a.Screen()
		}
		sc.Title = fmt.Sprintf("Overview of %s", p.Name)
		sc.Subtitle = fmt.Sprintf("Capital: %s | %d Provinces | Stage: %s", p.Capital, p.Provinces, p.CollapseStageLabel)
		sc.ShowMap = true

		// Key alert banners at top of Overview
		if p.BlockadeSeverityPct >= 15 && p.BlockaderName != "" {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "bad", Label: "Blockaded", Text: fmt.Sprintf("Warships of %s blockade our ports (%.0f%% severity).", p.BlockaderName, p.BlockadeSeverityPct)})
		}
		if len(p.IncomingCampaigns) > 0 {
			var attackers []string
			for _, ic := range p.IncomingCampaigns {
				attackers = append(attackers, fmt.Sprintf("%s (%s)", ic.AttackerName, game.FormatComma(ic.TroopsCommitted)))
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "bad", Label: "Incoming Invasions", Text: "Marching upon us: " + strings.Join(attackers, ", ") + "."})
		}
		if p.General.Loyalty < 55 || p.Deputy.Loyalty < 55 {
			var warn []string
			if p.General.Loyalty < 55 {
				warn = append(warn, fmt.Sprintf("Gen. %s loyalty is %.0f/100", p.General.Name, p.General.Loyalty))
			}
			if p.Deputy.Loyalty < 55 {
				warn = append(warn, fmt.Sprintf("%s loyalty is %.0f/100", p.Deputy.Titled(), p.Deputy.Loyalty))
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Label: "Officer Loyalty", Text: strings.Join(warn, "; ") + "."})
		}
		if p.CaptivePriestsTotal > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "bad", Label: "Captive Priests", Text: fmt.Sprintf("%d of our priests are held captive abroad.", p.CaptivePriestsTotal)})
		}
		if p.PendingRequest != nil {
			status := "Awaiting answer"
			if p.PendingRequest.Accepted {
				status = "Sworn mandate"
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Label: status, Text: fmt.Sprintf("%s (%d yr remaining).", p.PendingRequest.Title, p.PendingRequest.YearsLeft)})
		}

		var sb strings.Builder
		fmt.Fprintf(&sb, "Population: %s (Smallholders %s, Urban Free %s, Slaves %s [%.0f%%])\n", game.FormatPopK(p.TotalPop), game.FormatPopK(p.Smallholders), game.FormatPopK(p.UrbanFree), game.FormatPopK(p.Slaves), p.SlaveRatioPct)
		fmt.Fprintf(&sb, "Treasury: %.0f %s (net %+.0f/yr) | Coin Purity: %.0f%%\n", p.Treasury, p.CurrencyName, p.LastCoinNet, p.CoinPurity)
		fmt.Fprintf(&sb, "Grain: %.0f / %.0fK (est %+.0fK/yr)\n", p.GrainStores, p.GranaryCapacity, p.GrainEstNet)
		fmt.Fprintf(&sb, "Production %.1f | Maintenance %.1f | Surplus %+.1f | Depletion %.0f%%\n", p.EstProduction, p.EstMaintenance, p.EstSurplus, p.DepletionOverheadPc)
		fmt.Fprintf(&sb, "Public Works: Roads %.1f, Canals %.1f, Aqueducts %.1f (%.0f%% cov), Harbors %.1f\n", p.Roads, p.Canals, p.Aqueducts, p.AqueductCoveragePct, p.Harbors)
		fmt.Fprintf(&sb, "Resources: Soil %.0f | Forests %.0f | Mines %.0f | Virgin Land %.0f\n", p.SoilFertility, p.Forests, p.MineReserves, p.VirginLand)
		fmt.Fprintf(&sb, "Society: Stability %.0f%% | Slave Unrest %.0f%% | Prestige %.0f\n", p.Stability, p.SlaveUnrest, p.Prestige)
		fmt.Fprintf(&sb, "Military: %s soldiers (%s home, %s away, %s returning), %d ships, Training %.0f%%, Walls %.0f\n",
			game.FormatComma(p.StandingTroops), game.FormatComma(p.HomeTroops), game.FormatComma(p.DeployedTroops), game.FormatComma(p.ReturningTroops), p.Fleet, p.ArmyTraining, p.Fortifications)
		if p.FastCavalry > 0 || p.Chariots > 0 {
			fmt.Fprintf(&sb, "Mounted Arms: %d fast horsemen, %d war-chariots\n", p.FastCavalry, p.Chariots)
		}
		fmt.Fprintf(&sb, "Commanders: Gen. %s (Skill %d, Loyalty %.0f) | %s (Skill %d, Loyalty %.0f)\n",
			p.General.Name, p.General.Competence, p.General.Loyalty, p.Deputy.Titled(), p.Deputy.Competence, p.Deputy.Loyalty)
		fmt.Fprintf(&sb, "Faith: %s | %s (Influence %.0f%%, Satisfaction %.0f%%, Temples %.0f)\n",
			p.StateReligionName, p.PriesthoodName, p.PriesthoodInfluence, p.PriesthoodSatisfaction, p.TempleNetwork)
		if len(p.ProvinceDetails) > 0 {
			var provs []string
			for _, pd := range p.ProvinceDetails {
				provs = append(provs, fmt.Sprintf("%s (%s)", pd.Name, pd.KindLabel))
			}
			fmt.Fprintf(&sb, "Provinces: %s\n", strings.Join(provs, ", "))
		} else {
			fmt.Fprintf(&sb, "Provinces: %s\n", strings.Join(p.ProvinceNames, ", "))
		}
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetReadOnlyBox, Label: "Realm Ledger", Text: sb.String()})

	case "chronicle":
		sc.Title = "The Royal Chronicle"
		sc.Subtitle = fmt.Sprintf("%d recorded entries (newest first)", len(a.state.Chronicle))
		body := "No entries recorded yet."
		if len(a.state.Chronicle) > 0 {
			rev := make([]string, len(a.state.Chronicle))
			for i := range a.state.Chronicle {
				rev[i] = a.state.Chronicle[len(a.state.Chronicle)-1-i]
			}
			body = strings.Join(rev, "\n")
		}
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetReadOnlyBox, Label: "Annals", Text: body})

	case "save":
		sc.Title = "Save a Copy of This Chronicle"
		sc.Subtitle = "Saved files are compatible with the Kalyria CLI, Web App, and Desktop App."
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetTextInput, ID: "save_filename", Label: "File &Name (saved inside " + a.SaveDir + "/)", Text: a.saveFilename, Action: "save_filename"},
			Widget{Kind: WidgetButton, Label: "&Save Chronicle", Action: "save_copy"},
		)

	case "end_year_warn":
		yr := 0
		if a.state.WorldMeta != nil {
			yr = a.state.WorldMeta.Year
		}
		sc.Title = fmt.Sprintf("Before the Council Rises — Year %d", yr)
		sc.Subtitle = "Your advisors warn of urgent matters before the year ends."
		sc.BackLabel = "&Stay in Council"
		sc.PrimaryLabel = "&End the Year Anyway"
		sc.PrimaryAction = "confirm_end_year"
		sc.PrimaryDefault = false
		for i, w := range a.state.EndYearWarnings {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:  WidgetAlert,
				Tone:  w.Tone,
				Label: w.Title,
				Text:  w.Text,
			})
			if w.Door != "" {
				lbl := w.ActionLabel
				if lbl == "" {
					lbl = "Attend to this"
				}
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     fmt.Sprintf("&%d. %s", i+1, lbl),
					Tone:      w.Tone,
					Action:    "door",
					Arg:       w.Door,
					Secondary: w.Page,
				})
			}
		}

	case "help":
		sc.Title = "Keyboard & Screen-Reader Guide"
		sc.Subtitle = "Kalyria Native Desktop Edition"
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetReadOnlyBox,
			Label: "Navigation & Accessibility",
			Text: strings.Join([]string{
				"• Tab / Shift+Tab: Move between buttons, radio groups, checkboxes, and text fields.",
				"• Up / Down Arrows: Switch options inside a radio group (e.g., Taxes, Land Policy, Public Works Focus).",
				"• Space / Enter: Activate the focused button or toggle a checkbox.",
				"• Alt + Underlined Letter (Windows): Jump directly to a menu or control mnemonic.",
				"• Escape: Go back one screen or close an overlay.",
				"• Screen Readers (NVDA, JAWS, Narrator, VoiceOver): All controls are true OS-native controls. Every art frieze includes a text description read aloud by your screen reader.",
			}, "\n"),
		})
	}
	return sc
}

func (a *App) buildBattleDispatchScreen(sc Screen, d web.BattleDispatchDTO) Screen {
	sc.Title = d.Title
	sc.Subtitle = fmt.Sprintf("Field Dispatch — %s (%d %s)", d.Terrain, d.RoundsFought, game.Pluralize(d.RoundsFought, "round", "rounds"))
	sc.ShowMap = false
	sc.PictureSVG, sc.PictureAlt = a.currentPicture(d.PictureKey)
	sc.PrimaryLabel = "&Continue"
	sc.PrimaryAction = "next_dispatch"
	sc.PrimaryDefault = true

	tone := "warn"
	switch d.Outcome {
	case "won":
		tone = "good"
	case "lost":
		tone = "bad"
	}
	sc.Widgets = append(sc.Widgets, Widget{
		Kind:  WidgetAlert,
		Tone:  tone,
		Label: d.Title,
		Text:  d.Summary,
	})
	if d.NavalReport != "" {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetAlert,
			Tone:  "warn",
			Label: "Naval Engagement",
			Text:  d.NavalReport,
		})
	}
	if d.Chart != nil {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:  WidgetReadOnlyBox,
			Label: "Field Tally & Morale",
			Text:  formatBattleChart(d.Chart),
		})
	}
	return sc
}

func tacticDisplayName(id string) string {
	if meta, ok := game.Tactics[id]; ok && meta.Name != "" {
		return meta.Name
	}
	return id
}

func ternaryStr(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Formatting Helpers
// ---------------------------------------------------------------------------

func formatBattleChart(c *chronicle.BattleChart) string {
	fmtHost := func(h chronicle.Host) string {
		var sb strings.Builder
		fmt.Fprintf(&sb, "%-20s Began: %s | Standing: %s", h.Name, game.FormatComma(h.Began), game.FormatComma(h.Now))
		if c.Fought {
			fmt.Fprintf(&sb, " | Fallen: %s", game.FormatComma(h.Fallen))
			if h.Captured > 0 {
				fmt.Fprintf(&sb, " | Captured: %s", game.FormatComma(h.Captured))
			}
		}
		if h.Sick > 0 {
			fmt.Fprintf(&sb, " | Sick (out): %s", game.FormatComma(h.Sick))
		}
		if h.Rejoined > 0 {
			fmt.Fprintf(&sb, " | Rejoined: %s", game.FormatComma(h.Rejoined))
		}
		if c.Morale {
			fmt.Fprintf(&sb, " | Morale: %.0f%%", h.Morale)
			if c.Fought && math.Round(h.Morale) != math.Round(h.MoraleWas) {
				fmt.Fprintf(&sb, " (was %.0f%%)", h.MoraleWas)
			}
		}
		return sb.String()
	}
	out := fmtHost(c.Ours) + "\n" + fmtHost(c.Theirs)
	if c.Caption != "" {
		out += "\n" + c.Caption
	}
	return out
}

func formatMountedParts(cav, ch int) string {
	var parts []string
	if cav > 0 {
		parts = append(parts, fmt.Sprintf("%s horsemen", game.FormatComma(cav)))
	}
	if ch > 0 {
		parts = append(parts, fmt.Sprintf("%d war-chariots", ch))
	}
	return strings.Join(parts, ", ")
}

func tonePrefix(tone string) string {
	switch tone {
	case "bad":
		return "URGENT"
	case "warn":
		return "WARNING"
	default:
		return ""
	}
}

func fmtRulerLocation(p *web.PlayerSnapshot) string {
	if p == nil {
		return ""
	}
	if p.RulerLocation == "capital" {
		return fmt.Sprintf("In Capital (%s)", p.Capital)
	}
	if p.RulerLocation == "returning" {
		return fmt.Sprintf("On the Road Home to %s (%s Governing)", p.Capital, p.Deputy.Titled())
	}
	if p.RulerCampaign != nil {
		return fmt.Sprintf("In the Field against %s (%s Governing %s)", p.RulerCampaign.DefenderName, p.Deputy.Titled(), p.Capital)
	}
	return p.RulerLocationLabel
}

func fmtTax(v string) string {
	switch v {
	case "low":
		return "Low"
	case "moderate":
		return "Moderate"
	case "heavy":
		return "Heavy"
	case "punitive":
		return "Punitive"
	}
	return v
}

func fmtCoin(v string) string {
	switch v {
	case "sound_coin":
		return "Sound Coin"
	case "mild_debase":
		return "Mild Debasement"
	case "heavy_debase":
		return "Heavy Debasement"
	}
	return v
}

func fmtLand(v string) string {
	switch v {
	case "favor_smallholders":
		return "Favor Smallholders"
	case "balanced":
		return "Balanced"
	case "favor_estates":
		return "Favor Great Estates"
	case "fallow_restoration":
		return "Rest the Fields"
	case "urban_crafts":
		return "Urban Crafts & Guilds"
	}
	return v
}

func fmtCapitalStance(v string) string {
	switch v {
	case "expand":
		return "Expand"
	case "maintain":
		return "Maintain"
	case "retrench":
		return "Retrench"
	}
	return v
}

func fmtWorksFocus(v string, isCoastal bool) string {
	switch v {
	case "", "balanced":
		return "Balanced"
	case "roads":
		return "Roads & Bridges"
	case "canals":
		return "Irrigation Canals"
	case "aqueducts":
		return "Aqueducts & Sewers"
	case "harbors":
		if isCoastal {
			return "Harbors & Granaries"
		}
		return "Granaries & Markets"
	}
	return v
}

func fmtSlavery(v string) string {
	switch v {
	case "expand_slavery":
		return "Expand Bondage"
	case "status_quo":
		return "Customary Law"
	case "restrict_manumit":
		return "Restrict & Manumit"
	}
	return v
}

func fmtCaptive(v string) string {
	switch v {
	case "enslave":
		return "Enslave"
	case "hold_prisoners":
		return "Hold as Prisoners"
	}
	return v
}

func fmtTechFocus(v string) string {
	switch v {
	case "agronomy":
		return "Agronomy"
	case "mechanics":
		return "Mechanics"
	case "civic":
		return "Civic Administration"
	case "philosophy":
		return "Natural Philosophy"
	case "", "none":
		return "None"
	}
	return v
}

func fmtPatronage(v string) string {
	switch v {
	case "none":
		return "None"
	case "modest":
		return "Modest"
	case "generous":
		return "Generous"
	}
	return v
}

func fmtServiceTerm(v string) string {
	switch v {
	case "short_term":
		return "4-Year Levy"
	case "career":
		return "25-Year Career"
	}
	return v
}

func fmtRelPolicy(v string) string {
	switch v {
	case "patronize":
		return "Patronize"
	case "balanced":
		return "Balanced"
	case "restrain":
		return "Restrain"
	}
	return v
}

func fmtSortieOdds(v string) string {
	switch v {
	case "favorable":
		return "Favorable"
	case "even":
		return "Evenly Matched"
	case "hard":
		return "Uphill"
	case "desperate":
		return "Desperate"
	case "too_few":
		return "Too Few Ships"
	}
	return v
}

func (a *App) rawTreasury() float64 {
	if w := a.World(); w != nil {
		if pn := w.Nations[w.PlayerID]; pn != nil {
			return pn.Treasury
		}
	}
	if a.state.Player != nil {
		return a.state.Player.Treasury
	}
	return 0
}

func (a *App) rawGrain() float64 {
	if w := a.World(); w != nil {
		if pn := w.Nations[w.PlayerID]; pn != nil {
			return pn.GrainStores
		}
	}
	if a.state.Player != nil {
		return a.state.Player.GrainStores
	}
	return 0
}

func (a *App) hasTimberPartner() bool {
	if w := a.World(); w != nil {
		if pn := w.Nations[w.PlayerID]; pn != nil {
			_, _, hasTimber, _ := game.TradeEndowmentBonuses(pn, w)
			return hasTimber
		}
	}
	return false
}

func (a *App) pendingRequestCoinCost(req *game.ReligiousRequest) float64 {
	if req == nil {
		return 0
	}
	switch req.Kind {
	case "donation":
		return req.CoinCost
	case "temple_project":
		coinCost := req.CoinCost
		if w := a.World(); w != nil {
			if pn := w.Nations[w.PlayerID]; pn != nil && pn.Greer.Forests < 14.0+req.TimberCost {
				_, _, hasTimber, _ := game.TradeEndowmentBonuses(pn, w)
				if hasTimber {
					coinCost += math.Round(req.TimberCost * 6.0)
				} else {
					coinCost += math.Round(req.TimberCost * 14.0)
				}
			}
		}
		return coinCost
	}
	return 0
}

func reflowOverviewProse(s string) string {
	blocks := strings.Split(strings.TrimSpace(s), "\n\n")
	for i, blk := range blocks {
		lines := strings.Split(blk, "\n")
		// Keep banner heading lines (with === underline) intact while unwrapping prose paragraphs.
		if len(lines) >= 2 && strings.HasPrefix(strings.TrimSpace(lines[1]), "===") {
			head := lines[0] + "\n" + lines[1]
			if len(lines) > 2 {
				var rest []string
				for _, l := range lines[2:] {
					if t := strings.TrimSpace(l); t != "" {
						rest = append(rest, t)
					}
				}
				blocks[i] = head + "\n" + strings.Join(rest, " ")
			} else {
				blocks[i] = head
			}
			continue
		}
		var parts []string
		for _, l := range lines {
			if t := strings.TrimSpace(l); t != "" {
				parts = append(parts, t)
			}
		}
		blocks[i] = strings.Join(parts, " ")
	}
	return strings.Join(blocks, "\n\n")
}

func uniqueInts(vals []int) []int {
	var out []int
	for _, v := range vals {
		dup := false
		for _, e := range out {
			if e == v {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, v)
		}
	}
	return out
}
