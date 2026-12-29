package desktop

import (
	"fmt"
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
	}
	if a.state.Feedback != nil {
		sc.FeedbackOK = a.state.Feedback.OK
		sc.FeedbackMsg = a.state.Feedback.Message
	}
	if a.lastInfoBanner != "" {
		sc.FeedbackOK = true
		sc.FeedbackMsg = a.lastInfoBanner
	}
	if a.state.Player != nil && a.state.WorldMeta != nil {
		p := a.state.Player
		m := a.state.WorldMeta
		sc.WindowTitle = fmt.Sprintf("Kalyria — %s (Year %d)", p.ShortName, m.Year)
		sc.StatusBar = fmt.Sprintf(
			"Year %d/%d (%s) | Treasury: %.0f %s | Grain: %.0f/%.0fK | Pop: %.0fK | Stability: %.0f%% | Army: %s",
			m.Year, m.MaxYears, m.ClimatePhase,
			p.Treasury, p.CurrencyName,
			p.GrainStores, p.GranaryCapacity,
			p.TotalPop, p.Stability,
			game.FormatComma(p.StandingTroops),
		)
	} else {
		sc.StatusBar = "Choose a realm of Kalyria or load a saved chronicle."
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

	if a.catalogs != nil && a.catalogs.WorldOverview != "" {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind: WidgetText,
			Text: a.catalogs.WorldOverview,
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
				Label:    fmt.Sprintf("%s (%s — %d provinces, %.0fK pop)", n.Name, n.Capital, n.Provinces, n.TotalPop),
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
				"%s — Capital: %s | Faith: %s (%.0f%% sway) | Native Doctrine: %s\nPopulation: %.0fK (%.0f%% slave) | Soil: %.0f | Civic Works: %.0f\n%s",
				selected.Name, selected.Capital, selected.FaithName, selected.FaithInfluence,
				selected.DoctrineName, selected.TotalPop, selected.SlavePct,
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
		for _, d := range a.catalogs.Doctrines {
			tag := ""
			if selected != nil && d.ID == selected.NativeDoctrine {
				tag = " [Native]"
			}
			docOpts = append(docOpts, RadioOption{
				Value:    d.ID,
				Label:    d.Name + tag,
				Note:     d.Description,
				Selected: d.ID == a.setupDoctrine,
			})
		}
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:    WidgetRadioGroup,
			ID:      "setup_doctrine",
			Label:   "Military Doctrine",
			Action:  "setup_doctrine",
			Options: docOpts,
		})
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
	sc.Subtitle = fmt.Sprintf("Year %d — %s | Weather: %s | %s", a.state.WorldMeta.Year, a.state.WorldMeta.ClimatePhase, p.LastWeather, p.RulerLocationLabel)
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
			if b.Door != "" {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:   WidgetButton,
					Label:  fmt.Sprintf("[%s] %s", strings.ToUpper(b.Door), b.Text),
					Tone:   b.Tone,
					Action: "door",
					Arg:    b.Door,
					Secondary: b.Page,
				})
			} else {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind: WidgetAlert,
					Text: b.Text,
					Tone: b.Tone,
				})
			}
		}
		if hiddenCount > 0 || a.briefAll {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:    WidgetCheckBox,
				ID:      "brief_all",
				Label:   fmt.Sprintf("Show lesser matters (%d more)", hiddenCount),
				Checked: a.briefAll,
				Action:  "toggle_brief_all",
			})
		}
	}

	// 5 Council Doors
	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Council Doors"})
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
			Text:   fmt.Sprintf("Focus: %s | Patronage: %s | Agr %d, Mech %d, Civic %d, Phil %d", p.Tech.Focus, p.Policy.TechPatronage, p.Tech.Agronomy, p.Tech.Mechanics, p.Tech.Civic, p.Tech.Philosophy),
			Action: "door",
			Arg:    "scholars",
		},
		Widget{
			Kind:   WidgetButton,
			Label:  "&3. The Marshal — Army, Fleet, Campaigns & Commanders",
			Text:   fmt.Sprintf("Army %s (%s at home) | Fleet %d ships | Training %.0f%% | Campaigns: %d out, %d incoming", game.FormatComma(p.StandingTroops), game.FormatComma(p.HomeTroops), p.Fleet, p.ArmyTraining, len(p.MyCampaigns), len(p.IncomingCampaigns)),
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
			Text:   fmt.Sprintf("%s | Influence %.0f%%, Satisfaction %.0f%% | Stance: %s", p.StateReligionName, p.PriesthoodInfluence, p.PriesthoodSatisfaction, p.ReligiousPolicy),
			Action: "door",
			Arg:    "temple",
		},
	)

	// Quick Overview / Chronicle / Save buttons
	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Records & Realm"})
	sc.Widgets = append(sc.Widgets,
		Widget{Kind: WidgetButton, Label: "&Overview of the Realm", Action: "overlay", Arg: "overview"},
		Widget{Kind: WidgetButton, Label: "&Chronicle", Action: "overlay", Arg: "chronicle"},
		Widget{Kind: WidgetButton, Label: "&Save Copy to Disk...", Action: "overlay", Arg: "save"},
	)

	return sc
}

func (a *App) envoysSummaryLine() string {
	wars, allies, trades := 0, 0, 0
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
	}
	return fmt.Sprintf("At war: %d | Alliances: %d | Trade pacts: %d", wars, allies, trades)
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
		sc.Subtitle = fmt.Sprintf("Soil Fertility: %.0f | Forests: %.0f | Virgin Land: %.0f | Estates: %.0f%% | Smallholders: %.0fK", p.SoilFertility, p.Forests, p.VirginLand, p.EstateSharePct, p.Smallholders)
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
					{Value: "fallow_restoration", Label: "Fallow Restoration — Rests exhausted soil & forests at lower harvest", Selected: p.Policy.LandPolicy == "fallow_restoration"},
					{Value: "urban_crafts", Label: "Urban Crafts & Guilds — Shifts excess farm hands into workshops, coin & production", Selected: p.Policy.LandPolicy == "urban_crafts"},
				},
			},
			Widget{
				Kind:     WidgetButton,
				Label:    "&Improve Farmland (60 coin, once per year)",
				Text:     "Funds irrigation ditches, terracing, and seed stock to restore soil fertility.",
				Disabled: a.hasActionUsed("ag_invest") || p.Treasury < 60,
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
		if len(p.Works.Networks) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Public Works Networks"})
			for _, net := range p.Works.Networks {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind: WidgetText,
					Text: fmt.Sprintf("%s (extent %.1f): %s", net.Name, net.Extent, net.Note),
				})
			}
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
				Label:  "Priority Network (receives extra expansion, or is spared under Retrench)",
				Action: "policy",
				Arg:    "works_focus",
				Options: []RadioOption{
					{Value: "balanced", Label: "Balanced — Treat all four networks evenly", Selected: p.Policy.WorksFocus == "" || p.Policy.WorksFocus == "balanced"},
					{Value: "roads", Label: "Roads & Way-Stations", Selected: p.Policy.WorksFocus == "roads"},
					{Value: "canals", Label: "Irrigation Canals", Selected: p.Policy.WorksFocus == "canals"},
					{Value: "aqueducts", Label: "Aqueducts & Waterworks", Selected: p.Policy.WorksFocus == "aqueducts"},
					{Value: "harbors", Label: "Harbors & Quays", Selected: p.Policy.WorksFocus == "harbors", Disabled: !p.IsCoastal},
				},
			},
		)
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Commission & Repair Works"})
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:     WidgetButton,
			Label:    fmt.Sprintf("&Pay for Repairs (%.0f coin)", p.Works.RepairCoin),
			Text:     p.Works.RepairNote,
			Disabled: a.hasActionUsed("repairs") || p.Treasury < p.Works.RepairCoin,
			Action:   "domestic",
			Arg:      "repairs",
		})
		for _, net := range p.Works.Networks {
			if net.ID == "harbors" && !p.IsCoastal {
				continue
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:     WidgetButton,
				Label:    fmt.Sprintf("Commission %s (%s)", net.Name, net.CommissionCost),
				Text:     net.Note,
				Disabled: a.hasActionUsed("commission_work"),
				Action:   "domestic",
				Arg:      "commission_work",
				Secondary: net.ID,
			})
		}
		return sc

	case "slavery":
		sc.Title = "The Steward — Slavery & Captives"
		sc.Subtitle = fmt.Sprintf("Slaves: %.0fK (%.0f%% of pop) | Slave Unrest: %.0f%% | Foreign Slaves: %.1fK (restive %.1fK)", p.Slaves, p.SlaveRatioPct, p.SlaveUnrest, p.ForeignSlavesK, p.RestiveSlavesK)
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "slavery_policy",
				Label:  "Slavery Law",
				Action: "policy",
				Arg:    "slavery_policy",
				Options: []RadioOption{
					{Value: "expand_slavery", Label: "Expand Slavery — More coerced labor; raises unrest and slows tech", Selected: p.Policy.SlaveryPolicy == "expand_slavery"},
					{Value: "status_quo", Label: "Status Quo — Maintain current bondage laws", Selected: p.Policy.SlaveryPolicy == "status_quo"},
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
				Label:    "&Enslave Held Prisoners",
				Disabled: p.HeldMilPrisoners == 0 && p.HeldCivPrisonersK < 0.1,
				Action:   "domestic",
				Arg:      "enslave_prisoners",
			},
			Widget{
				Kind:     WidgetButton,
				Label:    "&Free Eligible Prisoners",
				Disabled: p.EligMilPrisoners == 0 && p.EligCivPrisonersK < 0.1,
				Action:   "domestic",
				Arg:      "free_prisoners",
			},
			Widget{
				Kind:     WidgetButton,
				Label:    "&Manumit Eligible Foreign Slaves",
				Disabled: p.EligSlavesFreeK < 0.1,
				Action:   "domestic",
				Arg:      "manumit_slaves",
			},
		)
		return sc

	case "granary":
		sc.Title = "The Steward — Granaries, Grain Market & Festivals"
		sc.Subtitle = fmt.Sprintf("Stores: %.0f / %.0fK (%d/%d granaries) | Est. Annual Balance: %+.0fK | Market Price: %.2f coin/K", p.GrainStores, p.GranaryCapacity, p.Granaries, p.MaxGranaries, p.GrainEstNet, p.GrainPriceK)
		sc.Widgets = append(sc.Widgets, Widget{
			Kind: WidgetText,
			Text: fmt.Sprintf("Income: Harvest %.0fK + Fisheries %.0fK + Sea Trade %+.0fK + Pacts %+.0fK\nNeed: Population %.0fK + Army %.0fK + Prisoners %.1fK = %.0fK total",
				p.GrainHarvest, p.GrainFisheries, p.GrainTradeSea, p.GrainTradePacts,
				p.GrainPopNeed, p.GrainArmyNeed, p.GrainPrisNeed, p.GrainTotalNeed),
		})
		if p.BlockadeSeverityPct > 0 {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind: WidgetAlert,
				Tone: "bad",
				Text: fmt.Sprintf("Naval blockade by %s (%.0f%% severity) is choking sea trade and raising import prices. See the Marshal to challenge the blockade.", p.BlockaderName, p.BlockadeSeverityPct),
			})
		}
		if p.GrainMarketNote != "" {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Text: p.GrainMarketNote})
		}
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Granaries & Civic Festival"})
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:     WidgetButton,
				Label:    fmt.Sprintf("&Build Granaries (+%.0fK cap for %.0f coin)", p.GranaryBuildGain, p.GranaryBuildCoin),
				Disabled: p.Granaries >= p.MaxGranaries || p.Treasury < p.GranaryBuildCoin || a.hasActionUsed("build_granaries"),
				Action:   "domestic",
				Arg:      "build_granaries",
			},
			Widget{
				Kind:     WidgetButton,
				Label:    "Hold Civic &Festival (45 coin, 8K grain — lifts stability)",
				Disabled: a.hasActionUsed("festival") || p.Treasury < 45 || p.GrainStores < 8,
				Action:   "domestic",
				Arg:      "festival",
			},
		)
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Sell Excess Grain"})
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Sell 20K Grain (+%.0f coin)", p.GrainSell20Coin), Disabled: p.GrainStores < 20 || p.GrainSell20Coin <= 0, Action: "sell_grain", Arg: "20"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Sell 40K Grain (+%.0f coin)", p.GrainSell40Coin), Disabled: p.GrainStores < 40 || p.GrainSell40Coin <= 0, Action: "sell_grain", Arg: "40"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Sell 80K Grain (+%.0f coin)", p.GrainSell80Coin), Disabled: p.GrainStores < 80 || p.GrainSell80Coin <= 0, Action: "sell_grain", Arg: "80"},
		)
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Buy Emergency Grain"})
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Buy 20K Grain (%.0f coin)", p.GrainPriceK*20), Disabled: p.Treasury < p.GrainPriceK*20, Action: "buy_grain", Arg: "20"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Buy 40K Grain (%.0f coin)", p.GrainPriceK*40), Disabled: p.Treasury < p.GrainPriceK*40, Action: "buy_grain", Arg: "40"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Buy 80K Grain (%.0f coin)", p.GrainPriceK*80), Disabled: p.Treasury < p.GrainPriceK*80, Action: "buy_grain", Arg: "80"},
		)
		return sc
	}

	// Steward Hub
	sc.Title = "The Steward's Chamber"
	sc.Subtitle = fmt.Sprintf("Treasury %.0f %s (%+.0f/yr) | Grain %.0f/%.0fK (%+.0fK/yr) | Stability %.0f%%", p.Treasury, p.CurrencyName, p.LastCoinNet, p.GrainStores, p.GranaryCapacity, p.GrainEstNet, p.Stability)
	if p.Works.Highlight != "" {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Text: p.Works.Highlight, Tone: p.Works.Tone})
	}
	sc.Widgets = append(sc.Widgets,
		Widget{Kind: WidgetButton, Label: "&1. Taxes & Coinage", Text: fmt.Sprintf("Tax: %s | Coinage: %s | Purity: %.0f%%", p.Policy.TaxLevel, p.Policy.CoinPolicy, p.CoinPurity), Action: "sub", Arg: "taxes"},
		Widget{Kind: WidgetButton, Label: "&2. Land & Farms", Text: fmt.Sprintf("Policy: %s | Soil %.0f | Forests %.0f | Smallholders %.0fK", p.Policy.LandPolicy, p.SoilFertility, p.Forests, p.Smallholders), Action: "sub", Arg: "land"},
		Widget{Kind: WidgetButton, Label: "&3. Public Works & Civic Maintenance", Text: fmt.Sprintf("%s | Stance: %s | Focus: %s | Aqueduct coverage %.0f%%", p.Works.State, p.Policy.CapitalStance, p.Policy.WorksFocus, p.AqueductCoveragePct), Action: "sub", Arg: "works"},
		Widget{Kind: WidgetButton, Label: "&4. Slavery & Captives", Text: fmt.Sprintf("Law: %s | Captives: %s | Slaves %.0fK (unrest %.0f%%)", p.Policy.SlaveryPolicy, p.Policy.CaptivePolicy, p.Slaves, p.SlaveUnrest), Action: "sub", Arg: "slavery"},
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
	sc.Subtitle = fmt.Sprintf("Agronomy %d | Mechanics %d | Civic %d | Philosophy %d", p.Tech.Agronomy, p.Tech.Mechanics, p.Tech.Civic, p.Tech.Philosophy)
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("scholars")
	sc.PrimaryLabel = "&End the Year"
	sc.PrimaryAction = "end_year"

	note := fmt.Sprintf("Religion & scholarship: %s (%.0f%% speed). Slave labor drag on innovation: %.0f%%.", p.RelTechNote, p.RelTechMult*100, p.SlaveTechDragPct)
	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: note})

	sc.Widgets = append(sc.Widgets,
		Widget{
			Kind:   WidgetRadioGroup,
			ID:     "tech_focus",
			Label:  "Research Focus",
			Action: "tech_focus",
			Options: []RadioOption{
				{Value: "agronomy", Label: fmt.Sprintf("Agronomy (Lvl %d) — Harvests, soil care, granary yield", p.Tech.Agronomy), Selected: p.Tech.Focus == "agronomy"},
				{Value: "mechanics", Label: fmt.Sprintf("Mechanics (Lvl %d) — Engineering, siegecraft, ships & workshops", p.Tech.Mechanics), Selected: p.Tech.Focus == "mechanics"},
				{Value: "civic", Label: fmt.Sprintf("Civic Administration (Lvl %d) — Lowers upkeep & improves public works", p.Tech.Civic), Selected: p.Tech.Focus == "civic"},
				{Value: "philosophy", Label: fmt.Sprintf("Natural Philosophy (Lvl %d) — Medicine, stability & learning", p.Tech.Philosophy), Selected: p.Tech.Focus == "philosophy"},
				{Value: "none", Label: "No Directed Focus — Spread modest effort across all branches", Selected: p.Tech.Focus == "none" || p.Tech.Focus == ""},
			},
		},
		Widget{
			Kind:   WidgetRadioGroup,
			ID:     "tech_patronage",
			Label:  "Royal Patronage",
			Action: "tech_patronage",
			Options: []RadioOption{
				{Value: "none", Label: "None (0 coin/yr) — Scholars subsist on private means", Selected: p.Policy.TechPatronage == "none"},
				{Value: "modest", Label: "Modest (30 coin/yr) — Steady library stipends", Selected: p.Policy.TechPatronage == "modest"},
				{Value: "generous", Label: "Generous (75 coin/yr) — Royal academy & swift discovery", Selected: p.Policy.TechPatronage == "generous"},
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

	switch a.sub {
	case "forces":
		sc.Title = "The Marshal — Soldiers, Ships & Horsemen"
		sc.Subtitle = fmt.Sprintf("Standing Army: %s / %s max (sustainable %s) | Fleet: %d ships | Cavalry: %d/%d | Chariots: %d/%d",
			game.FormatComma(p.StandingTroops), game.FormatComma(p.MaxLevyPool), game.FormatComma(p.SustainableTroops),
			p.Fleet, p.FastCavalry, p.MaxFastCavalry, p.Chariots, p.MaxChariots)
		if p.BlockadeSeverityPct > 0 {
			sc.Widgets = append(sc.Widgets,
				Widget{
					Kind: WidgetAlert,
					Tone: "bad",
					Text: fmt.Sprintf("Enemy Blockade: %s (%d ships) blockades our ports (%.0f%% severity). %s", p.BlockaderName, p.BlockaderFleet, p.BlockadeSeverityPct, p.BlockadeSortieOdds),
				},
				Widget{
					Kind:     WidgetButton,
					Label:    "&Challenge Naval Blockade (Sortie)",
					Disabled: p.HomeFleet < p.BlockadeShipsNeeded || a.hasActionUsed("break_blockade"),
					Action:   "military",
					Arg:      "break_blockade",
				},
			)
		}
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Infantry & Regulars"})
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetText, Text: fmt.Sprintf("Recruit cost: %.0f coin + %.1fK grain per 1,000 | Annual upkeep: %.1f coin + %.1fK grain per 1,000", p.RecruitCoinPer1K, p.RecruitGrainPer1K, p.UpkeepCoinPer1K, p.UpkeepGrainPer1K)},
			Widget{Kind: WidgetButton, Label: "Recruit &1,000 Soldiers", Action: "military", Arg: "recruit", Secondary: "1000"},
			Widget{Kind: WidgetButton, Label: "Recruit &2,000 Soldiers", Action: "military", Arg: "recruit", Secondary: "2000"},
			Widget{Kind: WidgetButton, Label: "Recruit &5,000 Soldiers", Action: "military", Arg: "recruit", Secondary: "5000"},
			Widget{Kind: WidgetButton, Label: "Disband 1,000 Soldiers", Disabled: p.HomeTroops < 1000, Action: "military", Arg: "disband", Secondary: "1000"},
			Widget{Kind: WidgetButton, Label: "Disband 2,000 Soldiers", Disabled: p.HomeTroops < 2000, Action: "military", Arg: "disband", Secondary: "2000"},
		)
		if p.IsCoastal {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Warships"})
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetButton, Label: "Build &10 Warships", Action: "military", Arg: "build_ships", Secondary: "10"},
				Widget{Kind: WidgetButton, Label: "Build &25 Warships", Action: "military", Arg: "build_ships", Secondary: "25"},
			)
		}
		if p.MaxFastCavalry > 0 || p.MaxChariots > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Horsemen & War-Chariots"})
			if p.MaxFastCavalry > 0 {
				sc.Widgets = append(sc.Widgets,
					Widget{Kind: WidgetButton, Label: fmt.Sprintf("Recruit 500 Fast Cavalry (%.0f coin/1K)", p.CavalryCoinPer1K), Action: "military", Arg: "recruit_cavalry", Secondary: "500"},
					Widget{Kind: WidgetButton, Label: "Disband 500 Fast Cavalry", Disabled: p.HomeCavalry < 500, Action: "military", Arg: "disband_cavalry", Secondary: "500"},
				)
			}
			if p.MaxChariots > 0 {
				sc.Widgets = append(sc.Widgets,
					Widget{Kind: WidgetButton, Label: "Build 200 War-Chariots", Action: "military", Arg: "build_chariots", Secondary: "200"},
					Widget{Kind: WidgetButton, Label: "Disband 200 War-Chariots", Disabled: p.HomeChariots < 200, Action: "military", Arg: "disband_chariots", Secondary: "200"},
				)
			}
		}
		return sc

	case "readiness":
		sc.Title = "The Marshal — Drill, Walls, Service & Militia"
		sc.Subtitle = fmt.Sprintf("Training: %.0f%% (ceiling %.0f%%) | Fortifications: %.0f | Service: %s (avg %.1f yrs, +%.0f%% vet)", p.ArmyTraining, p.DrillCeiling, p.Fortifications, p.ServiceTerm, p.AvgServiceYears, p.VeteranBonusPct)
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind:     WidgetButton,
				Label:    "&Drill the Army (raises training)",
				Disabled: a.hasActionUsed("drill") || p.ArmyTraining >= p.DrillCeiling,
				Action:   "military",
				Arg:      "drill",
			},
			Widget{
				Kind:     WidgetButton,
				Label:    "&Strengthen Fortifications",
				Disabled: a.hasActionUsed("fortify"),
				Action:   "military",
				Arg:      "fortify",
			},
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "service_term",
				Label:  "Terms of Military Service",
				Action: "military",
				Arg:    "service_term",
				Options: []RadioOption{
					{Value: "short", Label: "Short-Term Levy — Cheaper & larger muster, less seasoned", Selected: p.ServiceTerm == "short"},
					{Value: "career", Label: "Career Soldiers — Higher upkeep, builds veteran combat bonus", Selected: p.ServiceTerm == "career"},
				},
			},
		)
		if p.MilitiaThreatObj != "" && !p.MilitiaRaised {
			cap := p.MilitiaCapProvince
			if p.MilitiaThreatObj == "conquer_capital" {
				cap = p.MilitiaCapCapital
			}
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetAlert, Tone: "warn", Text: fmt.Sprintf("Home defense threat (%s): up to %s citizens may be raised as militia. %s", game.FormatObjective(p.MilitiaThreatObj), game.FormatComma(cap.MaxTroops), cap.Summary)},
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Call Out %s Militia (Half)", game.FormatComma(cap.MaxTroops/2)), Action: "military", Arg: "raise_militia", Secondary: fmt.Sprintf("%d", cap.MaxTroops/2)},
				Widget{Kind: WidgetButton, Label: fmt.Sprintf("Call Out %s Militia (Full)", game.FormatComma(cap.MaxTroops)), Action: "military", Arg: "raise_militia", Secondary: fmt.Sprintf("%d", cap.MaxTroops)},
			)
		}
		return sc

	case "campaigns":
		sc.Title = "The Marshal — Plan a Campaign & Armies in the Field"
		sc.Subtitle = fmt.Sprintf("Available at Home: %s soldiers, %d ships", game.FormatComma(p.HomeTroops), p.HomeFleet)
		sc.ShowMap = true
		sc.MapCaption = "Active campaign routes and territories across Kalyria."

		// Active outgoing campaigns
		if len(p.MyCampaigns) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Armies in the Field"})
			for _, cp := range p.MyCampaigns {
				sc.Widgets = append(sc.Widgets,
					Widget{
						Kind: WidgetText,
						Text: fmt.Sprintf("Against %s (%s): %s soldiers, %d ships | Supply %.0f%% (%s) | Progress %.0f%% | Led by %s",
							cp.DefenderName, cp.ObjectiveLabel, game.FormatComma(cp.TroopsCommitted), cp.FleetCommitted, cp.SupplyLevel, cp.SupplyMode, cp.Progress, cp.GeneralName),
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
					Widget{
						Kind:   WidgetButton,
						Label:  "Recall Army from " + cp.DefenderName,
						Action: "military",
						Arg:    "recall_campaign",
						Secondary: cp.ID,
					},
				)
			}
		}

		// New Campaign Planner
		targets := a.aliveForeignNations()
		if len(targets) > 0 && p.HomeTroops >= 200 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Launch a New Campaign"})
			tOpts := make([]RadioOption, 0, len(targets))
			var selTarget *web.NationReport
			for i := range targets {
				n := &targets[i]
				sel := n.ID == a.camp.TargetID
				if sel {
					selTarget = n
				}
				lbl := fmt.Sprintf("%s — Army %s, Fleet %d (%s)", n.ShortName, game.FormatComma(n.StandingTroops), n.Fleet, n.RouteDesc)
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

			if selTarget != nil && !selTarget.IsDirectNeighbor && len(selTarget.TransitOptions) > 0 {
				trOpts := make([]RadioOption, 0, len(selTarget.TransitOptions))
				for _, tr := range selTarget.TransitOptions {
					trOpts = append(trOpts, RadioOption{
						Value:    tr.TransitID,
						Label:    fmt.Sprintf("Via %s (%s, %d yr) — %s", tr.TransitName, tr.Terrain, tr.Distance, tr.Reason),
						Selected: tr.TransitID == a.camp.TransitID,
					})
				}
				sc.Widgets = append(sc.Widgets,
					Widget{Kind: WidgetRadioGroup, ID: "camp_transit", Label: "March Route", Action: "camp_transit", Options: trOpts},
					Widget{Kind: WidgetCheckBox, ID: "camp_force", Label: "Force passage if transit realm refuses (triggers war)", Checked: a.camp.ForcePassage, Action: "camp_force"},
				)
			}

			sc.Widgets = append(sc.Widgets, Widget{
				Kind:   WidgetRadioGroup,
				ID:     "camp_objective",
				Label:  "Campaign Objective",
				Action: "camp_objective",
				Options: []RadioOption{
					{Value: "raid", Label: "Border Raid — Plunder grain & coin without taking territory", Selected: a.camp.Objective == "raid"},
					{Value: "conquer_province", Label: "Seize a Border Province — Annex one province", Selected: a.camp.Objective == "conquer_province"},
					{Value: "conquer_capital", Label: "March on the Capital — Decisive subjugation", Selected: a.camp.Objective == "conquer_capital"},
					{Value: "naval_blockade", Label: "Naval Blockade — Choke enemy sea trade with warships", Selected: a.camp.Objective == "naval_blockade", Disabled: !p.IsCoastal || p.HomeFleet < 5},
				},
			})

			// Troops radio presets
			troopChoices := uniqueInts([]int{
				min(p.HomeTroops, max(500, (p.HomeTroops/4/100)*100)),
				min(p.HomeTroops, max(500, (p.HomeTroops/2/100)*100)),
				min(p.HomeTroops, max(500, (p.HomeTroops*3/4/100)*100)),
				p.HomeTroops,
			})
			trpOpts := make([]RadioOption, 0, len(troopChoices))
			for _, tc := range troopChoices {
				if tc < 200 {
					continue
				}
				trpOpts = append(trpOpts, RadioOption{
					Value:    fmt.Sprintf("%d", tc),
					Label:    fmt.Sprintf("%s soldiers (leave %s in garrison)", game.FormatComma(tc), game.FormatComma(p.HomeTroops-tc)),
					Selected: a.camp.Troops == tc,
				})
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetRadioGroup, ID: "camp_troops", Label: "Troops to Commit", Action: "camp_troops", Options: trpOpts})

			if p.HomeFleet > 0 {
				fleetChoices := uniqueInts([]int{0, p.HomeFleet / 2, p.HomeFleet})
				fOpts := make([]RadioOption, 0, len(fleetChoices))
				for _, fc := range fleetChoices {
					fOpts = append(fOpts, RadioOption{
						Value:    fmt.Sprintf("%d", fc),
						Label:    fmt.Sprintf("%d warships", fc),
						Selected: a.camp.Fleet == fc,
					})
				}
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetRadioGroup, ID: "camp_fleet", Label: "Warships to Escort", Action: "camp_fleet", Options: fOpts})
			}

			sc.Widgets = append(sc.Widgets, Widget{
				Kind:    WidgetCheckBox,
				ID:      "camp_ruler",
				Label:   "Lead the campaign in person (boosts morale; Deputy governs the capital)",
				Checked: a.camp.RulerLeads,
				Action:  "camp_ruler",
			})

			// Live Campaign Counsel from the General
			if a.camp.TargetID != "" {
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

			sc.Widgets = append(sc.Widgets, Widget{
				Kind:     WidgetButton,
				Label:    "&Launch Campaign",
				Disabled: selTarget == nil || selTarget.TruceYears > 0 || (a.camp.Objective != "naval_blockade" && a.camp.Troops < 200),
				Action:   "launch_campaign",
			})
		}
		return sc

	case "officers":
		sc.Title = "The Marshal — Commanders & Military Reform"
		sc.Subtitle = fmt.Sprintf("Doctrine: %s | Gen. %s (Skill %d/10, Loyalty %.0f, %s) | %s (Skill %d/10, Loyalty %.0f, %s)",
			p.DoctrineName, p.General.Name, p.General.Competence, p.General.Loyalty, p.General.Trait,
			p.Deputy.Titled(), p.Deputy.Competence, p.Deputy.Loyalty, p.Deputy.Personality)
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("&Reward Gen. %s (40 coin)", p.General.Name), Disabled: p.Treasury < 40 || a.hasActionUsed("reward_general"), Action: "military", Arg: "reward_general"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Reward &Deputy %s (40 coin)", p.Deputy.Name), Disabled: p.Treasury < 40 || a.hasActionUsed("reward_deputy"), Action: "military", Arg: "reward_deputy"},
		)
		if a.catalogs != nil {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Appoint a New General"})
			for i, cand := range a.catalogs.GeneralPool {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     fmt.Sprintf("Appoint %s (Skill %d/10, Trait: %s)", cand.Name, cand.Competence, cand.RoleTrait),
					Action:    "military",
					Arg:       "appoint_general",
					Secondary: fmt.Sprintf("%d", i),
				})
			}
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Appoint a New Deputy"})
			for i, cand := range a.catalogs.DeputyPool {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     fmt.Sprintf("Appoint %s (Skill %d/10, Trait: %s)", cand.Name, cand.Competence, cand.RoleTrait),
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
					sc.Widgets = append(sc.Widgets, Widget{
						Kind:      WidgetButton,
						Label:     "Begin Reform to " + d.Name,
						Text:      d.Description,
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
	if p.BlockadeSeverityPct > 0 {
		sc.Widgets = append(sc.Widgets, Widget{
			Kind:   WidgetButton,
			Tone:   "bad",
			Label:  fmt.Sprintf("BLOCKADED by %s (%.0f%%) — Click to Challenge Blockade", p.BlockaderName, p.BlockadeSeverityPct),
			Text:   p.BlockadeSortieOdds,
			Action: "military",
			Arg:    "break_blockade",
		})
	}
	if len(p.IncomingCampaigns) > 0 {
		for _, ic := range p.IncomingCampaigns {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind: WidgetAlert,
				Tone: "bad",
				Text: fmt.Sprintf("INCOMING INVASION: %s marches %s soldiers (%s)!", ic.AttackerName, game.FormatComma(ic.TroopsCommitted), ic.ObjectiveLabel),
			})
		}
	}
	sc.Widgets = append(sc.Widgets,
		Widget{Kind: WidgetButton, Label: "&1. Soldiers, Ships & Horsemen", Text: fmt.Sprintf("Recruit/disband infantry, warships (%d), cavalry (%d), chariots (%d).", p.Fleet, p.FastCavalry, p.Chariots), Action: "sub", Arg: "forces"},
		Widget{Kind: WidgetButton, Label: "&2. Drill, Walls, Service & Militia", Text: fmt.Sprintf("Training %.0f%%/%.0f%% | Walls %.0f | Service: %s", p.ArmyTraining, p.DrillCeiling, p.Fortifications, p.ServiceTerm), Action: "sub", Arg: "readiness"},
		Widget{Kind: WidgetButton, Label: "&3. Plan a Campaign & Armies in the Field", Text: fmt.Sprintf("%d active campaign(s) | %s soldiers ready at home", len(p.MyCampaigns), game.FormatComma(p.HomeTroops)), Action: "sub", Arg: "campaigns"},
		Widget{Kind: WidgetButton, Label: "&4. Commanders & Military Reform", Text: fmt.Sprintf("Gen. %s | Deputy %s | Doctrine: %s", p.General.Name, p.Deputy.Name, p.DoctrineName), Action: "sub", Arg: "officers"},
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
					tags = append(tags, "Trade Pact")
				}
				if n.TruceYears > 0 {
					tags = append(tags, fmt.Sprintf("Truce %dy", n.TruceYears))
				}
				if n.HasCaptives {
					tags = append(tags, "Captives")
				}
				if len(tags) > 0 {
					status += " [" + strings.Join(tags, ", ") + "]"
				}
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:     WidgetButton,
				Label:    fmt.Sprintf("%s — %s", n.Name, status),
				Text:     fmt.Sprintf("%d provs | Pop %.0fK | Army %s | Fleet %d | %s", n.Provinces, n.TotalPop, game.FormatComma(n.StandingTroops), n.Fleet, n.GrainSituation),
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
	sc.Subtitle = fmt.Sprintf("Capital: %s | Relation: %+d | Army: %s | Fleet: %d | Faith: %s (%s)",
		tgt.Capital, tgt.Relation, game.FormatComma(tgt.StandingTroops), tgt.Fleet, tgt.FaithShortName, tgt.FaithRelation)

	// Subpage switcher buttons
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
		if len(tgt.PrisonerModes) == 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: "No captives are held between our realms."})
		}
		for _, pm := range tgt.PrisonerModes {
			note := pm.Desc
			if pm.Accepted {
				note += " (Expected to accept)"
			} else if pm.Possible {
				note += " (May refuse)"
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Label:     pm.Name,
				Text:      note,
				Disabled:  !pm.Possible || tgt.ExchangeUsed,
				Action:    "prisoner_exchange",
				Arg:       tgt.ID,
				Secondary: pm.ID,
			})
		}

	case "spies":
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
			note := fmt.Sprintf("%s — Cost: %.0f coin | Success: %.0f%% | Detection: %.0f%%/%.0f%%", op.Desc, op.Cost, op.SuccessPct, op.DetectSuccessPc, op.DetectFailPct)
			if !op.Available && op.UnavailableNote != "" {
				note = op.UnavailableNote
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Label:     op.Name,
				Text:      note,
				Disabled:  !op.Available || tgt.CovertUsed,
				Action:    "covert",
				Arg:       tgt.ID,
				Secondary: op.ID,
			})
		}

	default: // audience
		if tgt.TradeSummary != "" {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: tgt.TradeSummary})
		}
		if tgt.AtWar {
			if tgt.PeaceEval != nil {
				sc.Widgets = append(sc.Widgets, Widget{
					Kind: WidgetAlert,
					Tone: "warn",
					Text: fmt.Sprintf("War footing with %s. Peace score: %.0f (indemnity to offer: %.0f coin; demand: %.0f coin).", tgt.ShortName, tgt.PeaceEval.WhiteScore, tgt.PeaceEval.RequiredIndemnity, tgt.PeaceEval.DemandIndemnity),
				})
			}
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetButton, Label: "&Propose White Peace", Action: "diplomacy", Arg: tgt.ID, Secondary: "peace"},
				Widget{Kind: WidgetButton, Label: "Offer Peace with &Indemnity", Action: "diplomacy", Arg: tgt.ID, Secondary: "peace_indemnity"},
				Widget{Kind: WidgetButton, Label: "Demand Peace & Tribute", Action: "diplomacy", Arg: tgt.ID, Secondary: "peace_demand"},
			)
		} else {
			sc.Widgets = append(sc.Widgets,
				Widget{Kind: WidgetButton, Label: "Send Diplomatic &Gift (50 coin)", Disabled: tgt.GiftUsed || p.Treasury < 50, Action: "diplomacy", Arg: tgt.ID, Secondary: "gift"},
				Widget{Kind: WidgetButton, Label: "Propose &Trade Pact", Disabled: tgt.HasTrade, Action: "diplomacy", Arg: tgt.ID, Secondary: "trade"},
				Widget{Kind: WidgetButton, Label: "Propose &Alliance", Disabled: tgt.IsAllied, Action: "diplomacy", Arg: tgt.ID, Secondary: "alliance"},
			)
			warLbl := "Declare &War on " + tgt.ShortName
			if a.armedAction == "war:"+tgt.ID {
				warLbl = "CONFIRM DECLARATION OF WAR on " + tgt.ShortName
			}
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Label:     warLbl,
				Tone:      "bad",
				Disabled:  tgt.TruceYears > 0,
				Action:    "diplomacy",
				Arg:       tgt.ID,
				Secondary: "declare_war",
			})
		}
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

	if p.PendingRequest != nil && !p.PendingRequest.Accepted {
		req := p.PendingRequest
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetAlert, Tone: "warn", Label: "Petition from " + p.PriesthoodName + ": " + req.Title, Text: req.Description},
			Widget{Kind: WidgetButton, Label: "&Grant Priesthood Petition", Action: "religion", Arg: "answer_request", Secondary: "accept"},
			Widget{Kind: WidgetButton, Label: "&Refuse Petition", Action: "religion", Arg: "answer_request", Secondary: "refuse"},
		)
	}

	if p.CaptivePriestsTotal > 0 {
		for _, h := range p.CaptivePriestsHolders {
			sc.Widgets = append(sc.Widgets, Widget{
				Kind:      WidgetButton,
				Tone:      "warn",
				Label:     fmt.Sprintf("%s holds %d of our priests — Meet Envoys to Ransom", h.NationName, h.Count),
				Action:    "door",
				Arg:       "envoys",
				Secondary: h.NationID,
			})
		}
	}

	sc.Widgets = append(sc.Widgets, Widget{
		Kind:   WidgetRadioGroup,
		ID:     "rel_policy",
		Label:  "Religious Stance",
		Action: "religion",
		Arg:    "policy",
		Options: []RadioOption{
			{Value: "patronize", Label: fmt.Sprintf("Patronize (%.0f coin/yr) — Pleases priests, spreads faith", p.PatronizeCost), Selected: p.ReligiousPolicy == "patronize"},
			{Value: "tolerate", Label: "Tolerate — Balances priesthood & religious minorities", Selected: p.ReligiousPolicy == "tolerate"},
			{Value: "restrain", Label: "Restrain — Curbs clerical power & speeds scholars, angers priests", Selected: p.ReligiousPolicy == "restrain"},
		},
	})

	sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Temple Actions"})
	sc.Widgets = append(sc.Widgets,
		Widget{Kind: WidgetButton, Label: "&Donate to Temples (40 coin)", Disabled: p.Treasury < 40 || a.hasActionUsed("rel_donate"), Action: "religion", Arg: "donate"},
		Widget{Kind: WidgetButton, Label: "Sponsor Temple &Project (90 coin)", Disabled: p.Treasury < 90 || a.hasActionUsed("rel_project"), Action: "religion", Arg: "project"},
		Widget{Kind: WidgetButton, Label: "Hold Sacred &Rites (30 coin)", Disabled: p.Treasury < 30 || p.RitesHeldThisYear, Action: "religion", Arg: "rites"},
		Widget{Kind: WidgetButton, Label: "Dispatch &Missionaries (35 coin)", Disabled: p.Treasury < 35 || a.hasActionUsed("rel_missionary"), Action: "religion", Arg: "missionary"},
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
				sc.Widgets = append(sc.Widgets, Widget{
					Kind:      WidgetButton,
					Label:     "Adopt " + f.ShortName + " as State Faith",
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
	sc.Subtitle = p.RulerLocationLabel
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
		sc.Widgets = append(sc.Widgets,
			Widget{
				Kind: WidgetAlert,
				Text: fmt.Sprintf("Army against %s (%s): %s soldiers | Supply %.0f%% (%s) | Progress %.0f%%",
					cp.DefenderName, cp.ObjectiveLabel, game.FormatComma(cp.TroopsCommitted), cp.SupplyLevel, cp.SupplyMode, cp.Progress),
			},
			Widget{
				Kind:   WidgetRadioGroup,
				ID:     "camp_supply",
				Label:  "Field Supply Order",
				Action: "military",
				Arg:    "campaign_supply",
				Options: []RadioOption{
					{Value: cp.ID + ":depot", Label: "Draw from Depots", Selected: cp.SupplyMode == "depot"},
					{Value: cp.ID + ":forage", Label: "Forage off the Countryside", Selected: cp.SupplyMode == "forage"},
				},
			},
			Widget{Kind: WidgetButton, Label: "&Remain with the Army and Press the Campaign", Action: "field_camp", Arg: "stay"},
			Widget{Kind: WidgetButton, Label: "&Ride Home to " + p.Capital + " (leave General in command)", Action: "field_camp", Arg: "ride_home"},
			Widget{Kind: WidgetButton, Label: "Sound the &Recall (bring the whole host home)", Action: "field_camp", Arg: "recall"},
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
	sc.PictureSVG, sc.PictureAlt = a.currentPicture("prompt")
	sc.ShowMap = pr.Kind == "transit" || pr.Kind == "visit"

	for _, al := range pr.Alerts {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Text: al})
	}
	for _, br := range pr.Briefing {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: br})
	}
	if pr.Description != "" {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetText, Text: pr.Description})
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
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetButton, Label: "&" + acc, Action: "prompt_bool", Arg: "true"},
			Widget{Kind: WidgetButton, Label: "&" + ref, Action: "prompt_bool", Arg: "false"},
		)
	case "militia":
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetText, Text: fmt.Sprintf("Maximum militia: %s | %s", game.FormatComma(pr.MilitiaMax), pr.MilitiaSummary)},
			Widget{Kind: WidgetTextInput, ID: "militia_amt", Label: "Citizens to Call Out (200 to " + game.FormatComma(pr.MilitiaMax) + ")", Text: a.militiaInput, Action: "prompt_militia_input"},
			Widget{Kind: WidgetButton, Label: "&Call Out Entered Number", Action: "prompt_militia", Arg: "input"},
			Widget{Kind: WidgetButton, Label: fmt.Sprintf("Call Out &All %s Militia", game.FormatComma(pr.MilitiaMax)), Action: "prompt_militia", Arg: fmt.Sprintf("%d", pr.MilitiaMax)},
			Widget{Kind: WidgetButton, Label: "&Spare the Citizens (0 Militia)", Action: "prompt_militia", Arg: "0"},
		)
	case "visit":
		if pr.DistantWarning != "" {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Text: pr.DistantWarning})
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
	if _, _, ok := a.Session.Picture("battle-0"); ok {
		sc.PictureSVG, sc.PictureAlt = a.currentPicture("battle-0")
	}
	sc.PrimaryLabel = "&Continue to Next Year"
	sc.PrimaryAction = "continue_summary"

	if sum.Story != nil {
		st := sum.Story
		sc.Subtitle = st.Headline
		if st.Climate != "" {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Tone: "warn", Text: st.Climate})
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
		if len(st.Battles) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Battles of the Year"})
			for _, b := range st.Battles {
				tone := ""
				switch b.Outcome {
				case "won":
					tone = "good"
				case "lost":
					tone = "bad"
				default:
					tone = "warn"
				}
				body := b.Text
				if b.Chart != nil {
					body += "\n" + formatBattleChart(b.Chart)
				}
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Label: b.Title, Text: body, Tone: tone})
			}
		}
		if len(st.Realm) > 0 {
			sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetGroup, Label: "Events in the Realm"})
			for _, r := range st.Realm {
				sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetAlert, Text: r.Text, Tone: r.Tone})
			}
		}
		if len(st.World) > 0 {
			var lines []string
			for _, wl := range st.World {
				lines = append(lines, "• "+wl.Text)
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
	if a.state.Player != nil && a.state.Player.Alive {
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetButton, Label: "&Rule On (Endless Mode)", Action: "endless_mode"})
	}
	sc.PrimaryLabel = "&New Chronicle"
	sc.PrimaryAction = "return_title"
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
		var sb strings.Builder
		fmt.Fprintf(&sb, "Population: %.0fK (Smallholders %.0fK, Urban Free %.0fK, Slaves %.0fK [%.0f%%])\n", p.TotalPop, p.Smallholders, p.UrbanFree, p.Slaves, p.SlaveRatioPct)
		fmt.Fprintf(&sb, "Treasury: %.0f %s (net %+.0f/yr) | Coin Purity: %.0f%%\n", p.Treasury, p.CurrencyName, p.LastCoinNet, p.CoinPurity)
		fmt.Fprintf(&sb, "Grain: %.0f / %.0fK (est %+.0fK/yr)\n", p.GrainStores, p.GranaryCapacity, p.GrainEstNet)
		fmt.Fprintf(&sb, "Production %.1f | Maintenance %.1f | Surplus %+.1f | Depletion %.0f%%\n", p.EstProduction, p.EstMaintenance, p.EstSurplus, p.DepletionOverheadPc)
		fmt.Fprintf(&sb, "Public Works: Roads %.1f, Canals %.1f, Aqueducts %.1f (%.0f%% cov), Harbors %.1f\n", p.Roads, p.Canals, p.Aqueducts, p.AqueductCoveragePct, p.Harbors)
		fmt.Fprintf(&sb, "Resources: Soil %.0f | Forests %.0f | Mines %.0f | Virgin Land %.0f\n", p.SoilFertility, p.Forests, p.MineReserves, p.VirginLand)
		fmt.Fprintf(&sb, "Society: Stability %.0f%% | Slave Unrest %.0f%% | Prestige %.0f\n", p.Stability, p.SlaveUnrest, p.Prestige)
		fmt.Fprintf(&sb, "Military: %s soldiers (%s home), %d ships, Training %.0f%%, Walls %.0f\n", game.FormatComma(p.StandingTroops), game.FormatComma(p.HomeTroops), p.Fleet, p.ArmyTraining, p.Fortifications)
		fmt.Fprintf(&sb, "Provinces: %s\n", strings.Join(p.ProvinceNames, ", "))
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetReadOnlyBox, Label: "Realm Ledger", Text: sb.String()})

	case "chronicle":
		sc.Title = "The Royal Chronicle"
		sc.Subtitle = fmt.Sprintf("%d recorded entries", len(a.state.Chronicle))
		body := "No entries recorded yet."
		if len(a.state.Chronicle) > 0 {
			body = strings.Join(a.state.Chronicle, "\n")
		}
		sc.Widgets = append(sc.Widgets, Widget{Kind: WidgetReadOnlyBox, Label: "Annals", Text: body})

	case "save":
		sc.Title = "Save a Copy of This Chronicle"
		sc.Subtitle = "Saved files are compatible with the Kalyria CLI, Web App, and Desktop App."
		sc.Widgets = append(sc.Widgets,
			Widget{Kind: WidgetTextInput, ID: "save_filename", Label: "File &Name (saved inside " + a.SaveDir + "/)", Text: a.saveFilename, Action: "save_filename"},
			Widget{Kind: WidgetButton, Label: "&Save Chronicle", Action: "save_copy"},
		)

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

func formatBattleChart(c *chronicle.BattleChart) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%-20s Began: %s | Now: %s", c.Ours.Name, game.FormatComma(c.Ours.Began), game.FormatComma(c.Ours.Now))
	if c.Fought {
		fmt.Fprintf(&sb, " | Fallen: %s", game.FormatComma(c.Ours.Fallen))
	}
	if c.Morale {
		fmt.Fprintf(&sb, " | Morale: %.0f%%", c.Ours.Morale)
	}
	sb.WriteByte('\n')
	fmt.Fprintf(&sb, "%-20s Began: %s | Now: %s", c.Theirs.Name, game.FormatComma(c.Theirs.Began), game.FormatComma(c.Theirs.Now))
	if c.Fought {
		fmt.Fprintf(&sb, " | Fallen: %s", game.FormatComma(c.Theirs.Fallen))
	}
	if c.Morale {
		fmt.Fprintf(&sb, " | Morale: %.0f%%", c.Theirs.Morale)
	}
	if c.Caption != "" {
		sb.WriteString("\n" + c.Caption)
	}
	return sb.String()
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
