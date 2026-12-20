package cli

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"kalyria/internal/game"
)

// CLI runs the interactive text interface for Kalyria.
type CLI struct {
	Style   Style
	SaveDir string
	MapDir  string
	World   *game.WorldState

	in       *bufio.Reader
	rawIn    io.Reader
	out      io.Writer
	isTTYIn  bool
	promptFn func(prompt string) (string, bool) // optional test override
}

// Config configures a CLI instance.
type Config struct {
	UseColor bool
	SaveDir  string
	MapDir   string
	In       io.Reader
	Out      io.Writer
	PromptFn func(prompt string) (string, bool)
}

// New creates a configured Kalyria CLI.
func New(cfg Config) *CLI {
	in := cfg.In
	if in == nil {
		in = os.Stdin
	}
	out := cfg.Out
	if out == nil {
		out = os.Stdout
	}
	saveDir := cfg.SaveDir
	if saveDir == "" {
		saveDir = "saves"
	}
	mapDir := cfg.MapDir
	if mapDir == "" {
		mapDir = "maps"
	}
	return &CLI{
		Style:    NewStyle(cfg.UseColor, out),
		SaveDir:  saveDir,
		MapDir:   mapDir,
		in:       bufio.NewReader(in),
		rawIn:    in,
		out:      out,
		isTTYIn:  isTerminalReader(in),
		promptFn: cfg.PromptFn,
	}
}

func (c *CLI) printf(format string, args ...any) {
	fmt.Fprintf(c.out, format, args...)
}

func (c *CLI) println(args ...any) {
	fmt.Fprintln(c.out, args...)
}

// Ask prints a prompt and reads one trimmed line; returns "q" on EOF.
func (c *CLI) Ask(prompt string) string {
	if prompt == "" {
		prompt = "> "
	}
	if c.promptFn != nil {
		c.printf("%s", c.Style.Gold(prompt))
		ans, ok := c.promptFn(prompt)
		if !ok {
			return "q"
		}
		return strings.TrimSpace(ans)
	}
	c.printf("%s", c.Style.Gold(prompt))
	line, err := c.in.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "q"
	}
	return strings.TrimSpace(line)
}

func (c *CLI) pause(msg string) {
	if msg == "" {
		msg = "Press Enter to continue..."
	}
	if c.isTTYIn && c.promptFn == nil {
		c.printf("%s", c.Style.Dim(msg))
		_, _ = c.in.ReadString('\n')
	}
}

func (c *CLI) hr(ch string, width int) {
	if ch == "" {
		ch = "="
	}
	if width <= 0 {
		width = 78
	}
	c.println(c.Style.Dim(strings.Repeat(ch, width)))
}

// PickIndexed prompts the user to select 1..len(items) from a typed slice using a Go 1.27 generic method.
// Returns (selectedItem, true) or (zero, false) if cancelled or invalid.
func (c *CLI) PickIndexed[T any](prompt string, items []T) (T, bool) {
	var zero T
	if len(items) == 0 {
		return zero, false
	}
	raw := c.Ask(prompt)
	idx, err := strconv.Atoi(raw)
	if err != nil || idx < 1 || idx > len(items) {
		return zero, false
	}
	return items[idx-1], true
}

// ---------------------------------------------------------------------------
// Startup & New Game Setup
// ---------------------------------------------------------------------------

// Run starts the Kalyria CLI, optionally loading a save file directly or using a fixed RNG seed.
func (c *CLI) Run(loadPath string, seed *int64) {
	if loadPath != "" {
		w, err := game.LoadWorld(loadPath)
		if err != nil {
			c.println(c.Style.Red(fmt.Sprintf("Failed to load save '%s': %v", loadPath, err)))
			return
		}
		c.World = w
		c.println(c.Style.Green(fmt.Sprintf("Loaded save from %s (Year %d).", loadPath, c.World.Year)))
		c.mainLoop()
		return
	}

	c.hr("=", 78)
	c.println(c.Style.Gold("  KALYRIA: CHRONICLES OF THE LONG DESCENT"))
	c.println(c.Style.Dim("  An Ancient Civilization Strategy Simulation of Growth & Decline"))
	c.hr("=", 78)
	printTitleMenu := func() {
		c.println("\n  [1] Begin New Chronicle")
		c.println("  [2] Load Saved Chronicle")
		c.println("  [3] View Reference Map of Kalyria")
		c.printf("  [q] Quit\n\n")
	}
	printTitleMenu()

	for {
		choice := strings.ToLower(c.Ask("Select option: "))
		switch choice {
		case "1", "":
			c.setupNewGame(seed)
			if c.World != nil {
				c.mainLoop()
			}
			return
		case "2":
			if c.loadMenu() {
				c.mainLoop()
				return
			}
			printTitleMenu()
		case "3":
			c.println(game.RenderASCIIMap(nil))
			svgPath, err := game.GenerateSVGMap(filepath.Join(c.MapDir, "kalyria_map.svg"), nil)
			if err == nil {
				absPath, _ := filepath.Abs(svgPath)
				c.println(c.Style.Cyan(fmt.Sprintf("Reference SVG map saved to: %s", absPath)))
			}
			printTitleMenu()
		case "q":
			return
		}
	}
}

func (c *CLI) setupNewGame(seed *int64) {
	c.println("\n" + c.Style.Bold(game.WorldOverview))
	c.println(game.RenderASCIIMap(nil))
	svgPath, err := game.GenerateSVGMap(filepath.Join(c.MapDir, "kalyria_map.svg"), nil)
	if err == nil {
		c.println(c.Style.Cyan(fmt.Sprintf("  [Parchment reference map written to %s]", svgPath)))
	}
	c.pause("")

	nations := game.CreateInitialNations()
	orderedIDs := game.NationOrder

	c.println("\n" + c.Style.Gold("CHOOSE YOUR CIVILIZATION"))
	c.hr("-", 78)
	for i, nid := range orderedIDs {
		n := nations[nid]
		doc := game.Doctrines[n.DoctrineID]
		c.printf(
			"  [%d] %s — Capital: %s (%s)\n"+
				"      Region: %s\n"+
				"      %s\n"+
				"      Pop: %.0fk (Slaves %.0f%%, Monetized %.0f%%) | Soil %.0f | Capital %.0f | Native Doctrine: %s\n"+
				"      Traits: Attractive %d/10 | Friendly %d/10 | Warlike %d/10 | Industrious %d/10\n\n",
			i+1, c.Style.Bold(n.Name), n.Capital, n.CurrencyName,
			n.RegionDesc, n.SocietyDesc,
			n.TotalPopulation(), n.SlaveRatio()*100, n.Monetization*100,
			n.Greer.SoilFertility, n.Greer.Capital, doc.Name,
			n.Attractiveness, n.Friendliness, n.Warlikeness, n.Industriousness,
		)
	}

	chosenNID := ""
	for chosenNID == "" {
		raw := c.Ask(fmt.Sprintf("Pick a civilization (1-%d): ", len(orderedIDs)))
		if strings.ToLower(raw) == "q" {
			return
		}
		if idx, err := strconv.Atoi(raw); err == nil && idx >= 1 && idx <= len(orderedIDs) {
			chosenNID = orderedIDs[idx-1]
		} else {
			c.println("Please enter a valid number.")
		}
	}

	chosenNation := nations[chosenNID]
	nativeDoc := game.Doctrines[chosenNation.DoctrineID]

	c.println("\n" + c.Style.Gold(fmt.Sprintf("CHOOSE STARTING MILITARY DOCTRINE FOR %s", strings.ToUpper(chosenNation.Name))))
	c.println(c.Style.Dim(
		"You may adopt your realm's native tradition or forge a different military model at the start.\n" +
			"(Reforming your military later is possible, but takes 4–7 years and heavy coin!)",
	))
	c.hr("-", 78)
	docIDs := game.DoctrineOrder
	for i, did := range docIDs {
		d := game.Doctrines[did]
		tag := ""
		if did == nativeDoc.ID {
			tag = c.Style.Green(" [NATIVE]")
		}
		c.printf(
			"  [%d] %s%s\n"+
				"      Org: %s\n"+
				"      %s\n"+
				"      Ratings -> Heavy:%.2f Light:%.2f Cav:%.2f Navy:%.2f Siege:%.2f | Standing:%.0f%% Merc:%.0f%%\n"+
				"      + %s\n"+
				"      - %s\n\n",
			i+1, c.Style.Bold(d.Name), tag, d.Organization, d.Description,
			d.HeavyInfantry, d.LightInfantry, d.Cavalry, d.Naval, d.Siege,
			d.StandingRatio*100, d.MercenaryReliance*100, d.Strengths, d.Weaknesses,
		)
	}

	chosenDocID := nativeDoc.ID
	for {
		raw := c.Ask(fmt.Sprintf("Select doctrine (1-%d, or Enter for native %s): ", len(docIDs), nativeDoc.ID))
		if strings.ToLower(raw) == "q" {
			return
		}
		if raw == "" {
			break
		}
		if idx, err := strconv.Atoi(raw); err == nil && idx >= 1 && idx <= len(docIDs) {
			chosenDocID = docIDs[idx-1]
			break
		}
		c.println("Please enter a valid number or press Enter.")
	}

	var gameSeed int64
	if seed != nil {
		gameSeed = *seed
	} else {
		gameSeed = int64(100 + rand.N(999900))
	}
	w, err := game.CreateNewWorld(chosenNID, chosenDocID, gameSeed, 50)
	if err != nil {
		c.println(c.Style.Red(err.Error()))
		return
	}
	c.World = w
	_, _ = game.GenerateSVGMap(filepath.Join(c.MapDir, "kalyria_map.svg"), c.World)
	c.println(c.Style.Green(fmt.Sprintf(
		"\nYou now rule %s under the %s tradition!",
		c.World.Nations[chosenNID].Name, game.Doctrines[chosenDocID].Name,
	)))
	c.pause("")
}

// ---------------------------------------------------------------------------
// Main Annual Loop
// ---------------------------------------------------------------------------

func (c *CLI) mainLoop() {
	for c.World != nil && !c.World.GameOver {
		w := c.World
		p := w.Nations[w.PlayerID]
		c.printBanner(w, p)

		startedInCapital := p.RulerLocation == "capital"
		deputyRan := false
		var deputyLines []string

		if !startedInCapital {
			rng := game.NewRNG(w.RNGSeed + int64(w.Year)*7919)
			deputyLines = game.RunDeputyCapitalTurn(p, w, rng)
			deputyRan = true
			c.println("\n" + c.Style.Cyan(strings.Join(deputyLines, "\n")))
			if !c.fieldCampMenu(w, p) {
				return
			}
		} else {
			outcome := c.capitalCouncilMenu(w, p)
			if outcome == "quit" {
				return
			}
			if outcome == "reload" {
				continue
			}
		}

		summary := game.SimulateYear(w, game.SimulateOptions{
			VisitPrompt:      c.PromptVisitBattlefield,
			TacticChooser:    c.PromptBattleTactic,
			PostVisitStay:    c.PromptPostVisitStay,
			DeputyAlreadyRan: deputyRan || startedInCapital,
			BattleAnnounce:   c.AnnounceIncomingBattle,
			PreBattleBrief:   c.PrintPreBattleBrief,
			TransitPrompt:    c.PromptTransitRequest,
		})
		if deputyRan {
			summary.DeputyReport = deputyLines
		}
		c.printYearSummary(summary)
		_, _ = game.GenerateSVGMap(filepath.Join(c.MapDir, "kalyria_map.svg"), w)

		if w.GameOver {
			c.printEndgameChronicle(w)
			if p.Alive && !w.EndlessMode {
				ans := strings.ToLower(c.Ask("Continue governing in Endless Mode? (y/n): "))
				if ans == "y" {
					w.EndlessMode = true
					w.GameOver = false
				}
			}
		}
	}
}

func (c *CLI) printBanner(w *game.WorldState, p *game.Nation) {
	c.hr("=", 78)
	g := p.Greer
	stageNames := []string{
		c.Style.Green("Prosperous / Stable"),
		c.Style.Gold("Overextended"),
		c.Style.Red("MAINTENANCE CRISIS"),
		c.Style.Red("IMPERIAL DECLINE I"),
		c.Style.Red("IMPERIAL DECLINE II"),
		c.Style.Red("DEEP CONTRACTION"),
	}
	stageTxt := stageNames[min(g.CollapseStage, len(stageNames)-1)]

	var locTxt string
	switch p.RulerLocation {
	case "capital":
		locTxt = c.Style.Green(fmt.Sprintf("In Capital (%s)", p.Capital))
	case "returning":
		locTxt = c.Style.Gold("On Return Road to Capital (Deputy Governing)")
	default:
		locTxt = c.Style.Red(fmt.Sprintf("On Campaign [%s] (Deputy Governing %s)", p.RulerLocation, p.Capital))
	}

	c.printf("  %s | %s | Climate: %s | Weather: %s\n",
		c.Style.Gold(fmt.Sprintf("YEAR %d", w.Year)), c.Style.Bold(p.Name), c.Style.Cyan(w.ClimatePhase), p.LastWeather)
	c.printf("  Ruler: %s\n", locTxt)

	displayGrainNet := p.LastGrainNet
	if math.Abs(displayGrainNet) < 0.5 {
		displayGrainNet = 0
	}
	displayCoinNet := p.LastCoinNet
	if math.Abs(displayCoinNet) < 0.5 {
		displayCoinNet = 0
	}
	grainStr := fmt.Sprintf("%.0f/%.0fk (%+.0f/yr)", p.GrainStores, p.GranaryCapacity(), displayGrainNet)
	if p.GrainStores < 25.0 || p.LastGrainNet < -5.0 {
		grainStr = c.Style.Red(grainStr)
	} else if p.LastGrainNet < 0 {
		grainStr = c.Style.Gold(grainStr)
	}
	c.printf("  Treasury: %s (%+.0f/yr, Purity %.0f%%) | Grain: %s\n",
		c.Style.Gold(fmt.Sprintf("%.0f %s", p.Treasury, p.CurrencyName)), displayCoinNet, p.CoinPurity*100, grainStr)
	c.printf("  Pop: %.0fk [Farmers %.0fk | Urban %.0fk | Slaves %.0fk (%.0f%%)] | Estates: %.0f%% | Monetized: %.0f%%\n",
		p.TotalPopulation(), p.Smallholders, p.UrbanFree, p.Slaves, p.SlaveRatio()*100, p.EstateShare*100, p.Monetization*100)
	displaySurplus := g.LastSurplus
	if math.Abs(displaySurplus) < 0.05 {
		displaySurplus = 0
	}
	c.printf("  Civic Balance: Capital %.1f | Output %.1f vs Maint %.1f (%+.1f) -> %s\n",
		g.Capital, g.LastProduction, g.LastMaintenance, displaySurplus, stageTxt)
	c.printf("  Ecology: Soil %.0f | Forests %.0f | Mines %.0f | Stability %.0f | Slave Unrest %.0f | Prestige %.0f\n",
		g.SoilFertility, g.Forests, g.MineReserves, p.Stability, p.SlaveUnrest, p.Prestige)

	doc := game.Doctrines[p.DoctrineID]
	reformStr := ""
	if p.ReformTargetID != nil {
		reformStr = fmt.Sprintf(" [Reforming -> %s (%dy)]", game.Doctrines[*p.ReformTargetID].ID, p.ReformYearsLeft)
	}
	enemies := w.EnemiesOf(p.ID)
	warStr := ""
	if len(enemies) > 0 {
		warNames := make([]string, len(enemies))
		for i, e := range enemies {
			warNames[i] = w.Nations[e].ShortName
		}
		warStr = c.Style.Red(" | AT WAR: " + strings.Join(warNames, ", "))
	}
	docShort := strings.TrimSpace(strings.Split(doc.Name, "(")[0])
	c.printf("  Military: %s troops (Train %.0f) | %d %s | Forts %.0f | %s%s%s\n",
		game.FormatComma(p.StandingTroops), p.ArmyTraining, p.Fleet, game.Pluralize(p.Fleet, "ship", "ships"), p.Fortifications, docShort, reformStr, warStr)
	c.hr("-", 78)
}

// ---------------------------------------------------------------------------
// Capital Council Menu vs Field Camp Menu
// ---------------------------------------------------------------------------

func (c *CLI) fieldCampMenu(w *game.WorldState, p *game.Nation) bool {
	var camp *game.Campaign
	for _, cp := range w.Campaigns {
		if cp.ID == p.RulerLocation {
			camp = cp
			break
		}
	}
	c.println("\n  " + c.Style.Gold("FIELD CAMP ORDERS (You are away from the capital)"))
	if camp == nil {
		printReturnMenu := func() {
			c.println("  You are traveling back toward your capital. Your deputy manages domestic affairs this year.")
			c.println("  [1] View Reference Map")
			c.println("  [2] View Realm & Economic Ledger")
			c.println("  [0] Continue March Home & Advance Year")
			c.println("  [q] Save & Quit")
		}
		printReturnMenu()
		for {
			switch strings.ToLower(c.Ask("Return march choice: ")) {
			case "0", "":
				return true
			case "1":
				c.println(game.RenderASCIIMap(w))
				printReturnMenu()
			case "2":
				c.showLedger(w, p)
				printReturnMenu()
			case "q":
				if strings.ToLower(c.Ask("Save before quitting? (y/n): ")) == "y" {
					c.saveMenu(w)
				}
				return false
			}
		}
	}

	dfn := w.Nations[camp.DefenderID]
	printCampMenu := func() {
		c.printf("  Active Campaign %s: %s troops vs %s (%s, progress %.0f%%).\n",
			camp.ID, game.FormatComma(camp.TroopsCommitted), dfn.ShortName, game.FormatObjective(camp.Objective), camp.Progress)
		c.println("  [1] Stay with the Army & Press the Campaign (you command Round 1 of battles)")
		c.printf("  [2] Ride Home to %s (leave army to %s; govern directly next year)\n", p.Capital, camp.GeneralName)
		c.println("  [3] Recall Entire Campaign & March Home")
		c.println("  [4] View Reference Map")
		c.println("  [5] View Realm & Economic Ledger")
		c.println("  [q] Save & Quit")
	}
	printCampMenu()
	for {
		switch strings.ToLower(c.Ask("Camp choice: ")) {
		case "1", "":
			return true
		case "2":
			camp.RulerPresent = false
			if camp.DistanceYears <= 1 {
				p.RulerLocation = "capital"
			} else {
				p.RulerLocation = "returning"
			}
			c.println(c.Style.Green(fmt.Sprintf("You hand field command to %s and ride for %s.", camp.GeneralName, p.Capital)))
			return true
		case "3":
			w.Campaigns = slices.DeleteFunc(w.Campaigns, func(x *game.Campaign) bool { return x == camp })
			if camp.DistanceYears <= 1 {
				p.RulerLocation = "capital"
			} else {
				p.RulerLocation = "returning"
			}
			c.println(c.Style.Gold("Bugles sound the recall! The host turns homeward."))
			return true
		case "4":
			c.println(game.RenderASCIIMap(w))
			printCampMenu()
		case "5":
			c.showLedger(w, p)
			printCampMenu()
		case "q":
			if strings.ToLower(c.Ask("Save before quitting? (y/n): ")) == "y" {
				c.saveMenu(w)
			}
			return false
		}
	}
}

func (c *CLI) capitalCouncilMenu(w *game.WorldState, p *game.Nation) string {
	for {
		c.println(
			"\n  " + c.Style.Bold("ANNUAL COUNCIL MENU") + "\n" +
				"  [1] Domestic Policy & Civic Stewardship (Taxes, Land, Infrastructure, Slavery, Coin)\n" +
				"  [2] Technology & Invention Patronage\n" +
				"  [3] Military, Fleet, Campaigns & Doctrine Reform\n" +
				"  [4] Diplomacy & Foreign Realms\n" +
				"  [5] View Reference Map (ASCII & SVG)\n" +
				"  [6] Detailed Realm & Economic Ledger\n" +
				"  [7] Save / Load Game\n" +
				"  [0] End Year & Play Out Consequences\n" +
				"  [q] Quit Game",
		)
		switch strings.ToLower(c.Ask("Council order: ")) {
		case "0":
			return "advance"
		case "1":
			c.menuDomestic(w, p)
		case "2":
			c.menuTech(p)
		case "3":
			c.menuMilitary(w, p)
		case "4":
			c.menuDiplomacy(w, p)
		case "5":
			c.println(game.RenderASCIIMap(w))
			if svg, err := game.GenerateSVGMap(filepath.Join(c.MapDir, "kalyria_map.svg"), w); err == nil {
				abs, _ := filepath.Abs(svg)
				c.println(c.Style.Cyan(fmt.Sprintf("Updated parchment SVG map saved to: %s", abs)))
			}
		case "6":
			c.showLedger(w, p)
		case "7":
			if c.saveOrLoadSubmenu(w) {
				return "reload"
			}
		case "q":
			if strings.ToLower(c.Ask("Save before quitting? (y/n): ")) == "y" {
				c.saveMenu(w)
			}
			return "quit"
		}
	}
}

// ---------------------------------------------------------------------------
// Submenus
// ---------------------------------------------------------------------------

type optionChoice struct {
	key  string
	desc string
}

func (c *CLI) menuDomestic(w *game.WorldState, p *game.Nation) {
	pol := &p.Policy
	for {
		gb := game.EstimateGrainBalance(p, w, 1.0, -1.0)
		netStr := c.Style.Green(fmt.Sprintf("%+.1fk/yr", gb.Net))
		if gb.Net < 0 {
			netStr = c.Style.Red(fmt.Sprintf("%+.1fk/yr", gb.Net))
		}
		c.println("\n  " + c.Style.Gold("DOMESTIC POLICY, FOOD & CIVIC STEWARDSHIP"))
		weatherHint := ""
		if p.LastWeather != "" && p.LastWeather != "Normal" {
			weatherHint = fmt.Sprintf(" [normal weather; last yr: %s]", p.LastWeather)
		}
		c.printf("  Est. Grain/yr: Harvest +%.1fk + Trade/Sea +%.1fk - Pop %.1fk - Army %.1fk = %s (Stores: %.0f/%.0fk)%s\n",
			gb.Harvest, gb.TradeInflow, gb.PopNeed, gb.ArmyNeed, netStr, p.GrainStores, p.GranaryCapacity(), weatherHint)
		if gb.WarDisruptionPct >= 0.5 {
			c.println(c.Style.Gold(fmt.Sprintf("    (War & mobilization currently disrupt domestic harvests by -%.0f%%.)", gb.WarDisruptionPct)))
		}
		if gb.Net < 0 || p.GrainStores < 30.0 {
			c.println(c.Style.Dim("    Food levers: Buy Grain [6], Invest in Farmlands [7], sign Trade Pacts, research Agronomy, restore Coin Purity, end wars, or disband excess troops."))
		}
		agDone := ""
		if slices.Contains(w.TurnActionsUsed, "ag_invest") {
			agDone = c.Style.Dim(" (done this yr)")
		}
		festDone := ""
		if slices.Contains(w.TurnActionsUsed, "festival") {
			festDone = c.Style.Dim(" (done this yr)")
		}
		c.printf("  [1] Tax Level:        %s  (low / moderate / heavy / punitive)\n", c.Style.Bold(pol.TaxLevel))
		c.printf("  [2] Land & Farms:     %s  (favor_smallholders / balanced / favor_estates / fallow_restoration)\n", c.Style.Bold(pol.LandPolicy))
		c.printf("  [3] Capital Stance:   %s  (expand / maintain / retrench)\n", c.Style.Bold(pol.CapitalStance))
		c.printf("  [4] Slavery Policy:   %s  (expand_slavery / status_quo / restrict_manumit)\n", c.Style.Bold(pol.SlaveryPolicy))
		c.printf("  [5] Coinage Standard: %s  (sound_coin / mild_debase / heavy_debase)\n", c.Style.Bold(pol.CoinPolicy))
		c.printf("  [6] Buy Grain Shipments (market import; have %.0f %s)\n", p.Treasury, p.CurrencyName)
		c.printf("  [7] Invest in Farmlands & Irrigation (50 coin, 2 timber -> +6 soil & farm plots; 1/yr)%s\n", agDone)
		c.printf("  [8] Hold Civic Festivals & Relief (55 coin, 12k grain -> +8 Stability, -4 Unrest; 1/yr)%s\n", festDone)
		c.println("  [0] Back to Council")

		switch strings.ToLower(c.Ask("Change policy: ")) {
		case "0", "", "q":
			return
		case "1":
			pol.TaxLevel = c.pickOption("Tax Level", []optionChoice{
				{"low", "Low Taxes — boosts stability and keeps smallholders out of debt; less coin."},
				{"moderate", "Moderate Taxes — balanced revenue and civic calm."},
				{"heavy", "Heavy Taxes — more coin, but indebted smallholders sell land to estates."},
				{"punitive", "Punitive Taxes — emergency coin; severe unrest, soil pressure, estate consolidation."},
			}, pol.TaxLevel)
		case "2":
			pol.LandPolicy = c.pickOption("Land & Agriculture Policy", []optionChoice{
				{"favor_smallholders", "Favor Smallholders — protects free farmers, citizen levies, and soil."},
				{"balanced", "Balanced — let small farms and aristocratic estates coexist."},
				{"favor_estates", "Favor Large Estates — higher short-term grain & tax, faster soil erosion & slave growth."},
				{"fallow_restoration", "Fallow & Soil Restoration — -12% grain this year, strongly restores soil fertility & eases forest drain!"},
			}, pol.LandPolicy)
		case "3":
			pol.CapitalStance = c.pickOption("Civic Infrastructure Stance", []optionChoice{
				{"expand", "Expand Infrastructure — invest surplus into roads, canals, cities (raises future maintenance!)."},
				{"maintain", "Maintain Steady State — keep existing capital repaired without overreaching."},
				{"retrench", "Voluntary Retrenchment — gracefully abandon excess complexity to slash maintenance & avoid collapse!"},
			}, pol.CapitalStance)
		case "4":
			pol.SlaveryPolicy = c.pickOption("Slavery Policy", []optionChoice{
				{"expand_slavery", "Expand Slavery — boosts estate labor, raises slave unrest & drags down invention."},
				{"status_quo", "Status Quo — maintain traditional laws."},
				{"restrict_manumit", "Restrict & Manumit — frees captives into farmers/craftsmen; lowers unrest, aids tech, annoys magnates."},
			}, pol.SlaveryPolicy)
		case "5":
			pol.CoinPolicy = c.pickOption("Coinage Standard", []optionChoice{
				{"sound_coin", "Sound Coinage — preserves trade & mercenary trust; gradually restores coin purity."},
				{"mild_debase", "Mild Debasement — +18% emergency coin, lowers purity by 4%."},
				{"heavy_debase", "Heavy Debasement — +36% emergency coin, lowers purity by 9%, hurts trade & mercenaries!"},
			}, pol.CoinPolicy)
		case "6":
			partners := w.TradePartnersOf(p.ID)
			basePrice := 1.6
			if len(partners) >= 2 {
				basePrice = 1.4
			}
			pricePerK := basePrice / math.Max(0.55, p.CoinPurity)
			raw := c.Ask(fmt.Sprintf("Buy how much grain in thousands (e.g. 20, 40; price %.2f %s/k)? ", pricePerK, p.CurrencyName))
			amt, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				continue
			}
			c.printResult(game.BuyGrain(p, w, amt))
		case "7":
			c.printResult(game.InvestInAgriculture(p, w))
		case "8":
			c.printResult(game.HoldCivicFestival(p, w))
		}
	}
}

func (c *CLI) menuTech(p *game.Nation) {
	t := &p.Tech
	pol := &p.Policy
	for {
		slaveDragPct := game.Clamp((p.SlaveRatio()-0.15)*95.0, 0.0, 52.0)
		dragStr := "0%"
		if slaveDragPct >= 0.5 {
			dragStr = fmt.Sprintf("-%.0f%%", slaveDragPct)
			if slaveDragPct > 15 {
				dragStr = c.Style.Red(dragStr)
			}
		}
		c.printf("\n  %s  (Treasury: %.0f %s)\n", c.Style.Gold("TECHNOLOGY & INVENTION PATRONAGE"), p.Treasury, p.CurrencyName)
		c.printf("  Agronomy Lv.%d (%.0f%%) | Mechanics Lv.%d (%.0f%%) | Civic Lv.%d (%.0f%%) | Philosophy Lv.%d (%.0f%%)\n",
			t.Agronomy, t.AgronomyProgress, t.Mechanics, t.MechanicsProgress, t.Civic, t.CivicProgress, t.Philosophy, t.PhilosophyProgress)
		c.printf("  Current Focus: %s | Patronage: %s | Slave-Economy Drag: %s\n",
			c.Style.Bold(t.Focus), c.Style.Bold(pol.TechPatronage), dragStr)
		if p.SlaveRatio() > 0.30 && p.EstateShare > 0.40 {
			c.println(c.Style.Dim("  Note: High slavery & estate dominance slow adoption and may spark unrest under generous patronage."))
		}
		c.println("  [1] Change Research Focus")
		c.println("  [2] Change Patronage Level (none / modest / generous)")
		c.println("  [0] Back to Council")
		switch strings.ToLower(c.Ask("Tech choice: ")) {
		case "0", "", "q":
			return
		case "1":
			t.Focus = c.pickOption("Research Focus", []optionChoice{
				{"agronomy", "Agronomy — plows, crop rotation, irrigation (boosts grain & soil recovery)."},
				{"mechanics", "Mechanics & Craft — watermills, cranes, siegecraft, metallurgy (boosts craft & lowers maint)."},
				{"civic", "Civic & Finance — surveying, granaries, coinage, roads (boosts monetization & cuts maint)."},
				{"philosophy", "Natural Philosophy & Medicine — clinics, sanitation, navigation (softens plagues, aids research)."},
				{"none", "None — pause state scholarship."},
			}, t.Focus)
		case "2":
			pol.TechPatronage = c.pickOption("Patronage Level", []optionChoice{
				{"none", fmt.Sprintf("None (%.0f coin/yr) — only tiny organic drift.", game.PatronageCosts["none"])},
				{"modest", fmt.Sprintf("Modest (%.0f coin/yr) — steady slow progress, minimal social friction.", game.PatronageCosts["modest"])},
				{"generous", fmt.Sprintf("Generous (%.0f coin/yr) — fastest progress; risks estate/labor friction in slave societies.", game.PatronageCosts["generous"])},
			}, pol.TechPatronage)
		}
	}
}

func (c *CLI) menuMilitary(w *game.WorldState, p *game.Nation) {
	for {
		doc := game.Doctrines[p.DoctrineID]
		maxPool := p.MaxLevyPool(doc)
		deployed := 0
		var myCamps, incoming []*game.Campaign
		for _, cp := range w.Campaigns {
			if cp.AttackerID == p.ID {
				deployed += cp.TroopsCommitted
				myCamps = append(myCamps, cp)
			}
			if cp.DefenderID == p.ID {
				incoming = append(incoming, cp)
			}
		}
		recruitCoinK := 30.0 + doc.MercenaryReliance*22.0
		recruitCoinStr := fmt.Sprintf("%.0f", recruitCoinK)
		if math.Abs(recruitCoinK-math.Round(recruitCoinK)) > 0.05 {
			recruitCoinStr = fmt.Sprintf("%.1f", recruitCoinK)
		}
		mercMaxNote := ""
		if doc.MercenaryReliance > 0 {
			mercMaxNote = " (incl. mercs)"
		}
		c.println("\n  " + c.Style.Gold("MILITARY, FLEET, CAMPAIGNS & REFORM"))
		c.printf("  Treasury: %s | Grain: %.0fk | Forests: %.0f | Doctrine: %s\n",
			c.Style.Gold(fmt.Sprintf("%.0f %s", p.Treasury, p.CurrencyName)), p.GrainStores, p.Greer.Forests, c.Style.Bold(doc.Name))
		c.printf("  Troops: %s / %s max%s (%s on campaign, %s at home) | Train: %.0f | Fleet: %d %s | Forts: %.0f\n",
			game.FormatComma(p.StandingTroops), game.FormatComma(maxPool), mercMaxNote, game.FormatComma(deployed),
			game.FormatComma(max(0, p.StandingTroops-deployed)), p.ArmyTraining, p.Fleet, game.Pluralize(p.Fleet, "ship", "ships"), p.Fortifications)
		c.println(c.Style.Dim(fmt.Sprintf(
			"  Recruit cost: %s coin & 6k grain per 1,000 troops | Upkeep: %.1f coin & %.1fk grain per 1,000/yr",
			recruitCoinStr, doc.UpkeepCoinPerK, doc.UpkeepGrainPerK,
		)))
		c.printf("  General: %s (%s, Skill %d/10, W:%d/L:%d)\n",
			p.General.Name, p.General.Trait, p.General.Competence, p.General.BattlesWon, p.General.BattlesLost)
		c.printf("  Deputy:  %s %s (%s, Skill %d/10)\n",
			p.Deputy.Title, p.Deputy.Name, p.Deputy.Personality, p.Deputy.Competence)
		if p.ReformTargetID != nil {
			c.println(c.Style.Cyan(fmt.Sprintf("  Active Reform -> %s (%d yrs left)", game.Doctrines[*p.ReformTargetID].Name, p.ReformYearsLeft)))
		}
		if len(myCamps) > 0 {
			c.println("  Your Active Campaigns:")
			for _, cp := range myCamps {
				leaderTxt := cp.GeneralName + " leading"
				if cp.RulerPresent {
					leaderTxt = "Ruler leading"
				}
				c.printf("    - %s: vs %s (%s, %s troops, progress %.0f%%, %s)\n",
					cp.ID, w.Nations[cp.DefenderID].ShortName, game.FormatObjective(cp.Objective),
					game.FormatComma(cp.TroopsCommitted), cp.Progress, leaderTxt)
			}
		}
		if len(incoming) > 0 {
			c.println(c.Style.Red("  Incoming Enemy Campaigns:"))
			for _, cp := range incoming {
				c.println(c.Style.Red(fmt.Sprintf(
					"    ! %s (%s troops, %s, progress %.0f%%)",
					w.Nations[cp.AttackerID].ShortName, game.FormatComma(cp.TroopsCommitted),
					game.FormatObjective(cp.Objective), cp.Progress,
				)))
			}
		}

		c.println(
			"  [1] Recruit Troops          [5] Launch Military Campaign (with or without Ruler)\n" +
				"  [2] Disband Troops          [6] Initiate Military Doctrine Reform\n" +
				"  [3] Build Warships          [7] Appoint New Deputy or General\n" +
				"  [4] Drill Army / Fortify    [8] Recall Active Campaign\n" +
				"  [0] Back to Council",
		)
		switch strings.ToLower(c.Ask("Military order: ")) {
		case "0", "", "q":
			return
		case "1":
			if n, err := strconv.Atoi(c.Ask("Recruit how many troops (e.g. 1000, 2000)? ")); err == nil {
				c.printResult(game.RecruitTroops(p, n))
			}
		case "2":
			if n, err := strconv.Atoi(c.Ask("Disband how many troops (e.g. 1000)? ")); err == nil {
				c.printResult(game.DisbandTroops(p, w, n))
			}
		case "3":
			if n, err := strconv.Atoi(c.Ask("Build how many warships (16 coin & 0.55 timber each)? ")); err == nil {
				c.printResult(game.BuildWarships(p, n))
			}
		case "4":
			drillTag, fortTag := "", ""
			if slices.Contains(w.TurnActionsUsed, "drill") {
				drillTag = " [done]"
			}
			if slices.Contains(w.TurnActionsUsed, "fortify") {
				fortTag = " [done]"
			}
			sub := c.Ask(fmt.Sprintf("  [1] Drill Army (35 coin, 1/yr)%s  [2] Strengthen Fortifications (45 coin, 1/yr)%s: ", drillTag, fortTag))
			if sub == "1" {
				c.printResult(game.DrillArmy(p, w))
			} else if sub == "2" {
				c.printResult(game.StrengthenFortifications(p, w))
			}
		case "5":
			c.launchCampaignFlow(w, p)
		case "6":
			c.reformDoctrineFlow(p)
		case "7":
			c.appointOfficialFlow(p)
		case "8":
			c.recallCampaignFlow(w, p)
		}
	}
}

func (c *CLI) launchCampaignFlow(w *game.WorldState, p *game.Nation) {
	var targets []*game.Nation
	for nid, n := range w.AliveNations() {
		if nid != p.ID {
			targets = append(targets, n)
		}
	}
	c.println("\n  Select target realm:")
	for i, t := range targets {
		route := game.GetRouteInfo(p.ID, t.ID)
		var statusTags []string
		if w.AtWar(p.ID, t.ID) {
			statusTags = append(statusTags, c.Style.Red("[AT WAR]"))
		} else if ty := w.TruceYears(p.ID, t.ID); ty > 0 {
			statusTags = append(statusTags, c.Style.Gold(fmt.Sprintf("[TRUCE %dy]", ty)))
		}
		if w.IsAllied(p.ID, t.ID) {
			statusTags = append(statusTags, c.Style.Green("[ALLY]"))
		}
		warTag := ""
		if len(statusTags) > 0 {
			warTag = " " + strings.Join(statusTags, " ")
		}
		var routeDesc string
		if game.IsDirectNeighbor(p.ID, t.ID) {
			routeDesc = fmt.Sprintf("%s (%d yr, %s)", route.Route, route.Distance, route.Terrain)
		} else {
			tRoutes := game.FindTransitRoutes(p.ID, t.ID, true)
			var via []string
			for _, r := range tRoutes {
				if len(r.TransitIDs) > 0 {
					via = append(via, w.Nations[r.TransitIDs[0]].ShortName)
				}
			}
			routeDesc = fmt.Sprintf("via %s (%d yr, %s)", strings.Join(via, "/"), route.Distance, route.Terrain)
		}
		c.printf("  [%d] %-13s | Route: %-34s | Army ~%s | Fleet %d%s\n",
			i+1, t.ShortName, routeDesc, game.FormatComma(t.StandingTroops), t.Fleet, warTag)
	}
	target, ok := c.PickIndexed("Target number (or 0 to cancel): ", targets)
	if !ok {
		return
	}

	chosenTransitID := ""
	selectedNeedsSea := false
	if !game.IsDirectNeighbor(p.ID, target.ID) {
		tRoutes := game.FindTransitRoutes(p.ID, target.ID, true)
		if len(tRoutes) == 0 {
			c.println(c.Style.Red(fmt.Sprintf("  No route exists to reach %s.", target.ShortName)))
			return
		}
		c.println("\n  " + c.Style.Gold(fmt.Sprintf("MILITARY TRANSIT REQUIRED TO REACH %s", strings.ToUpper(target.ShortName))))
		c.println("  Your forces must cross another realm's territory (permission required):")
		for i, r := range tRoutes {
			midID := r.TransitIDs[0]
			mid := w.Nations[midID]
			allowed, reason := game.EvaluateTransitPermission(w, p.ID, target.ID, midID)
			stance := c.Style.Red("Will Deny")
			if allowed {
				stance = c.Style.Green("Will Allow")
			}
			seaNote := ""
			if r.NeedsSea {
				seaNote = " [needs >= 8 ships]"
			}
			c.printf("  [%d] Cross %-13s (%s, %s)%s — %s (%s)\n", i+1, mid.ShortName, r.Route, r.Terrain, seaNote, stance, reason)
		}
		var chosenRoute game.RouteInfo
		if len(tRoutes) == 1 {
			chosenRoute = tRoutes[0]
		} else {
			var okR bool
			chosenRoute, okR = c.PickIndexed(fmt.Sprintf("Choose transit route (1-%d, or 0 to cancel): ", len(tRoutes)), tRoutes)
			if !okR {
				return
			}
		}
		chosenTransitID = chosenRoute.TransitIDs[0]
		selectedNeedsSea = chosenRoute.NeedsSea
	}

	objective := c.pickOption("Campaign Objective", []optionChoice{
		{"raid", "Border Raid — plunder coin, grain & captives quickly."},
		{"conquer_border", "Conquer Border Province — annex territory (may take 1–2 seasons)."},
		{"besiege_capital", "Besiege Capital — humble rival & force annual tribute (long, bloody)."},
		{"naval_raid", "Coastal / Naval Raid — strike harbors and shipping."},
	}, "conquer_border")

	already, alreadyFleet := 0, 0
	for _, cp := range w.Campaigns {
		if cp.AttackerID == p.ID {
			already += cp.TroopsCommitted
			alreadyFleet += cp.FleetCommitted
		}
	}
	avail := max(0, p.StandingTroops-already)
	troops, err := strconv.Atoi(c.Ask(fmt.Sprintf("Troops to commit (1000 to %s; remaining stay home to defend borders): ", game.FormatComma(avail))))
	if err != nil {
		return
	}

	route := game.GetRouteInfo(p.ID, target.ID)
	availFleet := max(0, p.Fleet-alreadyFleet)
	fleet := 0
	if availFleet > 0 && (selectedNeedsSea || route.Route == "sea" || route.Route == "land/coast" || objective == "naval_raid") {
		if fVal, err := strconv.Atoi(c.Ask(fmt.Sprintf("Warships to commit (0 to %d; sea routes need >= 8): ", availFleet))); err == nil {
			fleet = fVal
		}
	}

	marchAns := "n"
	if p.RulerLocation == "capital" {
		marchAns = strings.ToLower(c.Ask(fmt.Sprintf(
			"March personally with the army? (y = you command from Round 1, but %s %s governs if still away next year / n = Gen. %s commands, you may visit later): ",
			p.Deputy.Title, p.Deputy.Name, p.General.Name,
		)))
	}
	okLaunch, msg := game.LaunchPlayerCampaign(w, target.ID, objective, troops, fleet, marchAns == "y", chosenTransitID, false)
	if !okLaunch && strings.HasPrefix(msg, "TRANSIT DENIED") && chosenTransitID != "" {
		c.println(c.Style.Red(msg))
		blocker := w.Nations[chosenTransitID]
		forceAns := strings.ToLower(c.Ask(fmt.Sprintf("Force passage anyway—declaring war on %s and marching into their realm? (y/n): ", blocker.ShortName)))
		if forceAns != "y" {
			return
		}
		okLaunch, msg = game.LaunchPlayerCampaign(w, target.ID, objective, troops, fleet, marchAns == "y", chosenTransitID, true)
	}
	c.printResult(okLaunch, msg)
}

func (c *CLI) recallCampaignFlow(w *game.WorldState, p *game.Nation) {
	var myCamps []*game.Campaign
	for _, cp := range w.Campaigns {
		if cp.AttackerID == p.ID {
			myCamps = append(myCamps, cp)
		}
	}
	if len(myCamps) == 0 {
		c.println(c.Style.Dim("  You have no active offensive campaigns to recall."))
		return
	}
	for i, cp := range myCamps {
		c.printf("  [%d] %s: vs %s (%s troops)\n", i+1, cp.ID, w.Nations[cp.DefenderID].ShortName, game.FormatComma(cp.TroopsCommitted))
	}
	camp, ok := c.PickIndexed("Recall which campaign (or 0 to cancel)? ", myCamps)
	if !ok {
		return
	}
	w.Campaigns = slices.DeleteFunc(w.Campaigns, func(x *game.Campaign) bool { return x == camp })
	if p.RulerLocation == camp.ID {
		p.RulerLocation = "capital"
	}
	c.println(c.Style.Gold(fmt.Sprintf("Campaign %s recalled home.", camp.ID)))
}

func (c *CLI) reformDoctrineFlow(p *game.Nation) {
	var docIDs []string
	for _, did := range game.DoctrineOrder {
		if did != p.DoctrineID {
			docIDs = append(docIDs, did)
		}
	}
	c.println("\n  Available Military Doctrines to Reform Into:")
	for i, did := range docIDs {
		d := game.Doctrines[did]
		c.printf("  [%d] %s — %d years, %.0f total coin (25%% upfront: %.0f)\n      + %s\n",
			i+1, d.Name, d.ReformYears, d.ReformCostCoin, d.ReformCostCoin*0.25, d.Strengths)
	}
	if chosen, ok := c.PickIndexed("Select doctrine (or 0 to cancel): ", docIDs); ok {
		c.printResult(game.StartMilitaryReform(p, chosen))
	}
}

func (c *CLI) appointOfficialFlow(p *game.Nation) {
	sub := c.Ask("  [1] Appoint New Deputy (30 coin)  [2] Commission New General (35 coin): ")
	if sub == "1" {
		for i, cand := range game.DeputyCandidatePool {
			c.printf("  [%d] %s — %s (Skill %d/10)\n", i+1, cand.Name, cand.RoleTrait, cand.Competence)
		}
		if idx, err := strconv.Atoi(c.Ask("Pick deputy (or 0 to cancel): ")); err == nil && idx >= 1 && idx <= len(game.DeputyCandidatePool) {
			c.printResult(game.AppointNewDeputy(p, idx-1))
		}
	} else if sub == "2" {
		for i, cand := range game.GeneralCandidatePool {
			c.printf("  [%d] %s — %s (Skill %d/10)\n", i+1, cand.Name, cand.RoleTrait, cand.Competence)
		}
		if idx, err := strconv.Atoi(c.Ask("Pick general (or 0 to cancel): ")); err == nil && idx >= 1 && idx <= len(game.GeneralCandidatePool) {
			c.printResult(game.AppointNewGeneral(p, idx-1))
		}
	}
}

func (c *CLI) menuDiplomacy(w *game.WorldState, p *game.Nation) {
	rng := game.NewRNG(w.RNGSeed + int64(w.Year)*31 + int64(p.Treasury))
	stages := []string{"Stable", "Strained", "Maint.Crisis", "Decline I", "Decline II", "Contracted"}

	for {
		var others []*game.Nation
		for nid, n := range w.AllNations() {
			if nid != p.ID {
				others = append(others, n)
			}
		}
		c.printf("\n  %s  (Treasury: %.0f %s)\n", c.Style.Gold("DIPLOMACY & COMPETITOR CIVILIZATIONS"), p.Treasury, p.CurrencyName)
		for i, n := range others {
			rel := w.Relations[p.ID][n.ID]
			var tags []string
			if !n.Alive {
				tags = append(tags, "COLLAPSED")
			}
			if w.AtWar(p.ID, n.ID) {
				tags = append(tags, c.Style.Red("WAR"))
			} else if ty := w.TruceYears(p.ID, n.ID); ty > 0 {
				tags = append(tags, c.Style.Gold(fmt.Sprintf("TRUCE %dy", ty)))
			}
			if w.HasTradePact(p.ID, n.ID) {
				tags = append(tags, c.Style.Cyan("TRADE"))
			}
			if w.IsAllied(p.ID, n.ID) {
				tags = append(tags, c.Style.Green("ALLY"))
			}
			if info, ok := w.Tributes[n.ID]; ok && info.Overlord == p.ID {
				tags = append(tags, c.Style.Gold("TRIBUTARY"))
			}
			tagStr := ""
			if len(tags) > 0 {
				tagStr = " [" + strings.Join(tags, ", ") + "]"
			}
			st := stages[min(n.Greer.CollapseStage, len(stages)-1)]
			c.printf("  [%d] %-13s | Rel:%+4d | Prov:%d | Pop:%4.0fk | Army:%6s | Ships:%2d | State:%-12s%s\n",
				i+1, n.ShortName, rel, n.Provinces, n.TotalPopulation(), game.FormatComma(n.StandingTroops), n.Fleet, st, tagStr)
		}

		target, ok := c.PickIndexed("Select nation to engage (or 0 to go back): ", others)
		if !ok {
			return
		}
		if !target.Alive {
			c.println(c.Style.Dim(fmt.Sprintf("  %s has collapsed and no longer maintains envoys.", target.Name)))
			continue
		}

		atWarNow := w.AtWar(p.ID, target.ID)
		truceLeft := w.TruceYears(p.ID, target.ID)
		var tWars, tAllies []string
		for _, e := range w.EnemiesOf(target.ID) {
			tWars = append(tWars, w.Nations[e].ShortName)
		}
		for _, a := range w.AlliesOf(target.ID) {
			if strain := w.AllianceStrain(target.ID, a); strain > 0 {
				tAllies = append(tAllies, fmt.Sprintf("%s (UNDERMINED %dy)", w.Nations[a].ShortName, strain))
			} else {
				tAllies = append(tAllies, w.Nations[a].ShortName)
			}
		}
		intelParts := []string{
			fmt.Sprintf("Stability %.0f", target.Stability),
			fmt.Sprintf("Forts %.0f", target.Fortifications),
			fmt.Sprintf("Train %.0f", target.ArmyTraining),
			fmt.Sprintf("Fleet %d %s", target.Fleet, game.Pluralize(target.Fleet, "ship", "ships")),
		}
		if len(tWars) > 0 {
			intelParts = append(intelParts, "At war with: "+strings.Join(tWars, ", "))
		}
		if len(tAllies) > 0 {
			intelParts = append(intelParts, "Allied with: "+strings.Join(tAllies, ", "))
		}
		c.printf("\n  %s (%s, %s)\n  %s\n  Doctrine: %s | Friendly %d/10 | Warlike %d/10\n  Intel: %s\n",
			c.Style.Bold(target.Name), target.Capital, target.CurrencyName, target.SocietyDesc,
			game.Doctrines[target.DoctrineID].Name, target.Friendliness, target.Warlikeness, strings.Join(intelParts, " | "))

		pMil := w.GetMilitaryPrisoners(p.ID, target.ID)
		tMil := w.GetMilitaryPrisoners(target.ID, p.ID)
		pCiv := w.GetCivilianCaptives(p.ID, target.ID)
		tCiv := w.GetCivilianCaptives(target.ID, p.ID)
		hasPrisoners := (pMil+tMil) > 0 || (pCiv+tCiv) > 0.01
		if hasPrisoners {
			c.println(c.Style.Cyan(fmt.Sprintf(
				"  Prisoners: You hold %s %s soldiers & %.1fk civilians | %s holds %s of your soldiers & %.1fk civilians",
				game.FormatComma(pMil), target.ShortName, pCiv, target.ShortName, game.FormatComma(tMil), tCiv,
			)))
		}

		giftDone, covertDone, exchDone := "", "", ""
		if slices.Contains(w.TurnActionsUsed, "gift:"+target.ID) {
			giftDone = " (sent this yr)"
		}
		if slices.Contains(w.TurnActionsUsed, "covert:"+target.ID) {
			covertDone = " (used this yr)"
		}
		if slices.Contains(w.TurnActionsUsed, "exchange:"+target.ID) {
			exchDone = " (used this yr)"
		}

		if atWarNow {
			pinfo := game.EvaluatePeaceWillingness(w, p.ID, target.ID, 0.0)
			outlook := c.Style.Red("Resistant")
			if pinfo.Score >= 0 {
				outlook = c.Style.Green("Favorable")
			}
			reasonsTxt := ""
			if len(pinfo.Reasons) > 0 {
				reasonsTxt = " (" + strings.Join(pinfo.Reasons, ", ") + ")"
			}
			c.printf("  %s | White Peace Outlook: %s (score %+.1f, need >= 0)%s\n",
				c.Style.Red("STATUS: AT WAR"), outlook, pinfo.Score, reasonsTxt)
			indem := math.Max(60.0, pinfo.RequiredIndemnity)
			opts := []string{
				fmt.Sprintf("  [1] Send Wartime Appeasement Gifts (40 coin, small +rel)%s", giftDone),
				"  [5] Sue for White Peace",
				fmt.Sprintf("  [6] Offer Peace with War Indemnity (%.0f %s)", indem, p.CurrencyName),
				fmt.Sprintf("  [7] Covert Operations & Sabotage (harder during war)%s", covertDone),
			}
			if hasPrisoners {
				opts = append(opts, fmt.Sprintf("  [8] Prisoner Exchange / Ransom (military & civilian captives)%s", exchDone))
			}
			if pinfo.WhiteScore >= 12.0 {
				var demandParts []string
				if pinfo.DemandIndemnity > 0 {
					demandParts = append(demandParts, fmt.Sprintf("%.0f coin", pinfo.DemandIndemnity))
				}
				if pinfo.DemandTribute > 0 {
					demandParts = append(demandParts, fmt.Sprintf("%.0f/yr tribute", pinfo.DemandTribute))
				}
				demandDesc := "submission"
				if len(demandParts) > 0 {
					demandDesc = strings.Join(demandParts, " + ")
				}
				opts = append(opts, c.Style.Green(fmt.Sprintf("  [9] Demand Victor's Peace (%s)", demandDesc)))
			}
			opts = append(opts, "  [0] Back")
			c.println(strings.Join(opts, "\n"))
		} else {
			opts := []string{fmt.Sprintf("  [1] Send Diplomatic Gifts (40 coin, 1/yr)%s", giftDone)}
			if !w.HasTradePact(p.ID, target.ID) {
				opts = append(opts, "  [2] Propose Trade Pact (coin & grain)")
			}
			if !w.IsAllied(p.ID, target.ID) {
				opts = append(opts, "  [3] Propose Defensive Alliance (need Rel >= 35)")
			}
			if truceLeft > 0 {
				opts = append(opts, c.Style.Dim(fmt.Sprintf("  [4] Declare War (blocked by %d-yr Peace Truce)", truceLeft)))
			} else {
				opts = append(opts, "  [4] Declare War")
			}
			opts = append(opts, fmt.Sprintf("  [7] Covert Operations & Sabotage (risk of discovery & blow-back)%s", covertDone))
			if hasPrisoners {
				opts = append(opts, fmt.Sprintf("  [8] Prisoner Exchange / Ransom (military & civilian captives)%s", exchDone))
			}
			opts = append(opts, "  [0] Back")
			c.println(strings.Join(opts, "\n"))
		}

		act := c.Ask("Diplomatic action: ")
		if act == "7" {
			c.covertOpsFlow(w, p, target, rng)
			continue
		}
		if act == "8" && hasPrisoners {
			c.PrisonerExchangeFlow(w, p, target, rng)
			continue
		}
		actMap := map[string]string{
			"1": "gift",
			"2": "trade",
			"3": "alliance",
			"4": "declare_war",
			"5": "peace",
			"6": "peace_indemnity",
			"9": "peace_demand",
		}
		if actionName, ok := actMap[act]; ok {
			c.printResult(game.DiplomacyAction(w, target.ID, actionName, rng))
		}
	}
}

// PrisonerExchangeFlow runs the interactive prisoner exchange dialog with target.
func (c *CLI) PrisonerExchangeFlow(w *game.WorldState, p, target *game.Nation, rng *game.RNG) {
	if slices.Contains(w.TurnActionsUsed, "exchange:"+target.ID) {
		c.println(c.Style.Red(fmt.Sprintf("  You have already negotiated a prisoner exchange with %s this year.", target.ShortName)))
		return
	}

	pMil := w.GetMilitaryPrisoners(p.ID, target.ID)
	tMil := w.GetMilitaryPrisoners(target.ID, p.ID)
	pCiv := w.GetCivilianCaptives(p.ID, target.ID)
	tCiv := w.GetCivilianCaptives(target.ID, p.ID)

	c.println("\n  " + c.Style.Gold(fmt.Sprintf("PRISONER EXCHANGE WITH %s", strings.ToUpper(target.Name))))
	themLbl := target.ShortName + " holds:"
	c.printf("  %-20s %s %s soldiers | %.1fk raided civilians\n", "You hold:", game.FormatComma(pMil), target.ShortName, pCiv)
	c.printf("  %-20s %s %s soldiers | %.1fk raided civilians\n", themLbl, game.FormatComma(tMil), p.ShortName, tCiv)

	modes := game.PrisonerExchangeOrder
	for i, mID := range modes {
		info := game.EvaluatePrisonerExchange(w, p.ID, target.ID, mID)
		meta := game.PrisonerExchangeModes[mID]
		var status string
		if !info.Possible {
			status = c.Style.Dim("[unavailable]")
		} else {
			outlook := c.Style.Red("Likely Refused")
			if info.Accepted {
				outlook = c.Style.Green("Will Accept")
			}
			var parts []string
			if info.RansomCoin > 0 {
				parts = append(parts, fmt.Sprintf("+%.0f %s", info.RansomCoin, p.CurrencyName))
			}
			if info.MilToPlayer > 0 || info.MilToTarget > 0 {
				if info.RansomCoin > 0 {
					parts = append(parts, fmt.Sprintf("release %s soldiers", game.FormatComma(info.MilToTarget)))
				} else {
					parts = append(parts, fmt.Sprintf("soldiers +%s / -%s", game.FormatComma(info.MilToPlayer), game.FormatComma(info.MilToTarget)))
				}
			}
			if info.CivToPlayer > 0 || info.CivToTarget > 0 {
				if info.RansomCoin > 0 {
					parts = append(parts, fmt.Sprintf("release %.1fk civilians", info.CivToTarget))
				} else {
					parts = append(parts, fmt.Sprintf("civilians +%.1fk / -%.1fk", info.CivToPlayer, info.CivToTarget))
				}
			}
			status = fmt.Sprintf("(%s) — %s", strings.Join(parts, "; "), outlook)
		}
		c.printf("  [%d] %s %s\n      %s\n", i+1, c.Style.Bold(meta.Name), status, meta.Desc)
	}
	c.println("  [0] Cancel")

	if modeID, ok := c.PickIndexed(fmt.Sprintf("Select exchange proposal (1-%d, or 0 to cancel): ", len(modes)), modes); ok {
		c.printResult(game.PrisonerExchangeAction(w, target.ID, modeID, rng))
	}
}

func (c *CLI) covertOpsFlow(w *game.WorldState, p, target *game.Nation, rng *game.RNG) {
	if slices.Contains(w.TurnActionsUsed, "covert:"+target.ID) {
		c.println(c.Style.Red(fmt.Sprintf("  Your agents have already conducted an operation against %s this year.", target.ShortName)))
		return
	}

	c.printf("\n  %s  (Treasury: %.0f %s)\n",
		c.Style.Gold(fmt.Sprintf("COVERT OPERATIONS & SABOTAGE vs %s", strings.ToUpper(target.Name))),
		p.Treasury, p.CurrencyName)
	c.printf("  Target Intel: Forts %.0f | Fleet %d %s | Army %s (Train %.0f) | Capital %.1f | Stability %.0f | Slave Unrest %.0f\n",
		target.Fortifications, target.Fleet, game.Pluralize(target.Fleet, "ship", "ships"), game.FormatComma(target.StandingTroops), target.ArmyTraining,
		target.Greer.Capital, target.Stability, target.SlaveUnrest)

	opIDs := game.CovertOpOrder
	thirds := game.EligibleThirdParties(w, p.ID, target.ID)
	for i, opID := range opIDs {
		odds := game.EstimateCovertOdds(w, p.ID, target.ID, opID)
		op := game.CovertOps[opID]
		extra := ""
		if opID == "sabotage_fleet" && (!target.IsCoastal || target.Fleet <= 0) {
			extra = c.Style.Dim(" [no fleet]")
		} else if opID == "undermine_alliance" && len(thirds) == 0 {
			extra = c.Style.Dim(" [no foreign alliances/warm ties]")
		}
		c.printf("  [%d] %s (%.0f coin | Success %.0f%% | Exposure %.0f%%/%.0f%% on fail)%s\n      %s\n",
			i+1, c.Style.Bold(op.Name), odds.Cost, odds.SuccessChance*100, odds.DetectOnSuccess*100, odds.DetectOnFail*100, extra, op.Desc)
	}
	sampleOdds := game.EstimateCovertOdds(w, p.ID, target.ID, opIDs[0])
	if len(sampleOdds.Factors) > 0 {
		c.println(c.Style.Dim("  Active modifiers: " + strings.Join(sampleOdds.Factors, ", ")))
	}
	c.println("  [0] Cancel")

	chosenOp, ok := c.PickIndexed(fmt.Sprintf("Select covert operation (1-%d, or 0 to cancel): ", len(opIDs)), opIDs)
	if !ok {
		return
	}

	thirdPartyID := ""
	if chosenOp == "undermine_alliance" {
		if len(thirds) == 0 {
			c.println(c.Style.Red(fmt.Sprintf("  %s has no foreign alliances or warm partnerships to undermine.", target.ShortName)))
			return
		}
		c.printf("\n  Choose which foreign tie of %s to undermine:\n", target.ShortName)
		for i, tp := range thirds {
			n := w.Nations[tp.NationID]
			strainTxt := ""
			if s := w.AllianceStrain(target.ID, tp.NationID); s > 0 {
				strainTxt = fmt.Sprintf(" [already strained %dy]", s)
			}
			c.printf("  [%d] %-13s (%s, mutual Rel %+d, Stability %.0f)%s\n",
				i+1, n.ShortName, tp.TieLabel, w.Relations[target.ID][tp.NationID], n.Stability, strainTxt)
		}
		picked, okT := c.PickIndexed(fmt.Sprintf("Select third party (1-%d, or 0 to cancel): ", len(thirds)), thirds)
		if !okT {
			return
		}
		thirdPartyID = picked.NationID
	}

	okOp, msg := game.RunCovertOperation(w, target.ID, chosenOp, rng, thirdPartyID)
	if okOp && (strings.Contains(msg, "EXPOSED!") || strings.Contains(msg, "BLOW-BACK")) {
		c.println(c.Style.Gold(msg))
	} else if okOp {
		c.println(c.Style.Green(msg))
	} else {
		c.println(c.Style.Red(msg))
	}
}

// ---------------------------------------------------------------------------
// Battle & Transit Prompts
// ---------------------------------------------------------------------------

func (c *CLI) PrintPreBattleBrief(modifiersSummary, navalReport string) {
	c.hr("-", 78)
	if modifiersSummary != "" {
		c.println("  " + c.Style.Dim(modifiersSummary))
	}
	if navalReport != "" {
		c.println("  " + c.Style.Cyan(navalReport))
	}
}

func (c *CLI) PromptTransitRequest(attackerID, targetID string, troops int, canGoAround bool) bool {
	w := c.World
	p := w.Nations[w.PlayerID]
	atk := w.Nations[attackerID]
	tgt := w.Nations[targetID]
	relAtk := w.Relations[p.ID][attackerID]
	relTgt := w.Relations[p.ID][targetID]
	var tgtTags []string
	if w.IsAllied(p.ID, targetID) {
		tgtTags = append(tgtTags, "YOUR ALLY")
	}
	if w.HasTradePact(p.ID, targetID) {
		tgtTags = append(tgtTags, "TRADE PARTNER")
	}
	if w.AtWar(p.ID, targetID) {
		tgtTags = append(tgtTags, "YOUR ENEMY")
	}
	tgtTagStr := ""
	if len(tgtTags) > 0 {
		tgtTagStr = " [" + strings.Join(tgtTags, ", ") + "]"
	}

	c.hr("*", 78)
	c.println(c.Style.Gold("  *** FOREIGN MILITARY PASSAGE REQUEST ***"))
	c.printf("  %s (%s troops, Warlike %d/10, Rel %+d) requests permission to march through %s to invade %s (Rel %+d)%s.\n",
		atk.Name, game.FormatComma(troops), atk.Warlikeness, relAtk, p.ShortName, tgt.Name, relTgt, tgtTagStr)
	if canGoAround {
		c.printf("  - Granting passage warms ties with %s (+8) but angers %s (-12).\n"+
			"  - Denying cools ties with %s (-10); they have an alternate route and will likely go around.\n",
			atk.ShortName, tgt.ShortName, atk.ShortName)
	} else {
		c.printf("  - Granting passage warms ties with %s (+8) but angers %s (-12).\n"+
			"  - Denying cools ties with %s (-10); with no other open route, they may back down—or force passage and spark war!\n",
			atk.ShortName, tgt.ShortName, atk.ShortName)
	}
	c.hr("*", 78)
	ans := strings.ToLower(c.Ask(fmt.Sprintf("Grant %s military passage across your realm? (y = allow / n = deny): ", atk.ShortName)))
	return ans == "y"
}

func (c *CLI) AnnounceIncomingBattle(ev game.BattleEvent, camp *game.Campaign) {
	atk := c.World.Nations[ev.AttackerID]
	c.hr("!", 78)
	if ev.IsSurpriseAttack {
		c.println(c.Style.Red("  *** SURPRISE ATTACK! ***"))
		c.println(c.Style.Red(fmt.Sprintf(
			"  Without warning, %s has broken the peace and struck your realm with %s troops (%s)!",
			atk.Name, game.FormatComma(ev.AttackerTroops), game.FormatObjective(camp.Objective),
		)))
	} else {
		c.println(c.Style.Gold("  *** ENEMY INVASION REPORT ***"))
		c.printf("  %s (at war with you) has marched %s troops against your realm (%s on %s terrain).\n",
			atk.Name, game.FormatComma(ev.AttackerTroops), game.FormatObjective(camp.Objective), ev.Terrain)
	}
	c.hr("!", 78)
}

func (c *CLI) PromptVisitBattlefield(ev game.BattleEvent, camp *game.Campaign) bool {
	p := c.World.Nations[c.World.PlayerID]
	c.hr("*", 78)
	header := "  URGENT MILITARY DISPATCH — COMPLICATED CONFRONTATION!"
	if ev.IsSurpriseAttack {
		header = "  SURPRISE ATTACK — COMPLICATED CONFRONTATION!"
	}
	c.println(c.Style.Red(header))
	c.printf("  %s\n", ev.Description)
	c.printf("  You are currently in %s. If you ride/sail out to visit the battlefield:\n"+
		"    - You will MISS decision-making for Round 1 (Gen. %s directs Round 1).\n"+
		"    - You will take personal tactical command from Round 2 onward!\n", p.Capital, p.General.Name)
	if camp.DistanceYears >= 2 && ev.PlayerSide == "attacker" {
		c.println(c.Style.Gold(fmt.Sprintf(
			"    - Warning: This front is distant (%d yrs). Visiting means %s %s will run %s next spring while you travel home!",
			camp.DistanceYears, p.Deputy.Title, p.Deputy.Name, p.Capital,
		)))
	}
	return strings.ToLower(c.Ask("Ride out to visit the battlefield? (y/n): ")) == "y"
}

func (c *CLI) PromptPostVisitStay(camp *game.Campaign) bool {
	_ = camp
	return strings.ToLower(c.Ask("Stay in the field with the army into next season? (y = stay / n = begin journey home): ")) == "y"
}

func (c *CLI) PromptBattleTactic(me, enemy game.BattleSideState, terrain string, roundNum int, prevReports []game.BattleRoundReport) string {
	c.hr("-", 78)
	if len(prevReports) > 0 {
		c.println(c.Style.Dim("  Previous: " + prevReports[len(prevReports)-1].Narrative))
	}
	myExtra := ""
	if me.Fleet > 0 {
		myExtra += fmt.Sprintf(" | Ships %d", me.Fleet)
	}
	if me.Fortifications > 0 {
		myExtra += fmt.Sprintf(" | Forts %.0f", me.Fortifications)
	}
	foeExtra := ""
	if enemy.Fleet > 0 {
		foeExtra += fmt.Sprintf(" | Ships %d", enemy.Fleet)
	}
	if enemy.Fortifications > 0 {
		foeExtra += fmt.Sprintf(" | Forts %.0f", enemy.Fortifications)
	}
	c.printf("  %s (Terrain: %s)\n  YOUR HOST (%s):  %s troops | Train %.0f | Morale %.0f%s | Doctrine: %s\n  FOE HOST  (%s): %s troops | Train %.0f | Morale %.0f%s | Doctrine: %s\n",
		c.Style.Gold(fmt.Sprintf("BATTLE COMMAND — ROUND %d", roundNum)), strings.ToUpper(terrain),
		me.Name, game.FormatComma(me.Troops), me.Training, me.Morale, myExtra, game.Doctrines[me.DoctrineID].ID,
		enemy.Name, game.FormatComma(enemy.Troops), enemy.Training, enemy.Morale, foeExtra, game.Doctrines[enemy.DoctrineID].ID)

	tacKeys := game.TacticOrder
	recTac, adviceText := game.AdviseBattleTactic(me, enemy, terrain, roundNum, prevReports)
	recNum := slices.Index(tacKeys, recTac) + 1
	if recNum <= 0 {
		recNum = 1
	}
	recName := game.Tactics[recTac].Name
	adviceHdr := fmt.Sprintf("Gen. %s (%s, Skill %d/10) advises [%d] %s:", me.CommanderName, me.CommanderTrait, me.CommanderSkill, recNum, recName)
	c.printf("  %s\n    \"%s\"\n", c.Style.Cyan(adviceHdr), adviceText)

	for i, k := range tacKeys {
		meta := game.Tactics[k]
		recTag := ""
		if k == recTac {
			recTag = c.Style.Cyan(" [advised]")
		}
		c.printf("  [%d] %s — %s%s\n", i+1, c.Style.Bold(fmt.Sprintf("%-30s", meta.Name)), meta.Desc, recTag)
		if meta.Hint != "" {
			c.println(c.Style.Dim(fmt.Sprintf("      (%s)", meta.Hint)))
		}
	}

	for {
		raw := c.Ask(fmt.Sprintf("Choose Round %d tactic (1-%d): ", roundNum, len(tacKeys)))
		if strings.ToLower(raw) == "q" {
			return "shield_wall"
		}
		if idx, err := strconv.Atoi(raw); err == nil && idx >= 1 && idx <= len(tacKeys) {
			return tacKeys[idx-1]
		}
		c.println("Enter a valid tactic number.")
	}
}

// ---------------------------------------------------------------------------
// Reports, Ledger, Save/Load, Endgame
// ---------------------------------------------------------------------------

func (c *CLI) printYearSummary(s game.YearSummary) {
	c.hr("=", 78)
	c.println(c.Style.Gold(fmt.Sprintf("  CHRONICLE OF YEAR %d — CONSEQUENCES", s.Year)))
	c.hr("-", 78)
	if s.ClimateAnnouncement != "" {
		c.println(c.Style.Cyan("  CLIMATE: " + s.ClimateAnnouncement))
	}
	for _, br := range s.BattleResults {
		if c.World.PlayerID == br.AttackerID || c.World.PlayerID == br.DefenderID {
			atkName := c.World.Nations[br.AttackerID].ShortName
			defName := c.World.Nations[br.DefenderID].ShortName
			var bTitle string
			if br.AttackerID == c.World.PlayerID {
				bTitle = fmt.Sprintf("BATTLE REPORT — OFFENSIVE IN %s (%s)", strings.ToUpper(defName), strings.ToUpper(br.Terrain))
			} else {
				bTitle = fmt.Sprintf("BATTLE REPORT — HOME DEFENSE VS %s (%s)", strings.ToUpper(atkName), strings.ToUpper(br.Terrain))
			}
			c.println("\n  " + c.Style.Bold(bTitle))
			if br.ModifiersSummary != "" {
				c.println("   " + c.Style.Dim(br.ModifiersSummary))
			}
			if br.NavalReport != "" {
				c.println("   " + c.Style.Cyan(br.NavalReport))
			}
			for _, rr := range br.RoundReports {
				c.println("   " + rr.Narrative)
			}
			c.println("   " + c.Style.Gold(br.Summary))
		}
	}
	if len(s.BattleNotes) > 0 {
		c.println("\n  " + c.Style.Bold("CAMPAIGN OUTCOMES:"))
		for _, line := range s.BattleNotes {
			c.printf("   * %s\n", line)
		}
	}
	if len(s.PlayerNotes) > 0 {
		c.println("\n  " + c.Style.Bold("REALM DEVELOPMENTS:"))
		redKeys := []string{"CRISIS", "SEVERE DECLINE", "CATABOLIC", "FAMINE", "PLAGUE", "UPRISING", "EMPTY", "WAR DECLARED", "SURPRISE ATTACK", "ALLIANCE BROKEN", "PASSAGE FORCED"}
		greenKeys := []string{"ALLIANCE HONORED", "PASSAGE BLOCKED"}
		for _, line := range s.PlayerNotes {
			styled := line
			isRed := false
			for _, k := range redKeys {
				if strings.Contains(line, k) {
					isRed = true
					break
				}
			}
			if isRed {
				styled = c.Style.Red(line)
			} else {
				for _, k := range greenKeys {
					if strings.Contains(line, k) {
						styled = c.Style.Green(line)
						break
					}
				}
			}
			c.printf("   * %s\n", styled)
		}
	}
	hasPlayerEvents := s.ClimateAnnouncement != "" || len(s.BattleNotes) > 0 || len(s.PlayerNotes) > 0
	for _, br := range s.BattleResults {
		if c.World.PlayerID == br.AttackerID || c.World.PlayerID == br.DefenderID {
			hasPlayerEvents = true
			break
		}
	}
	if !hasPlayerEvents && len(s.WorldNews) == 0 {
		c.println(c.Style.Dim("  A calm, uneventful year passed across Kalyria."))
	} else if !hasPlayerEvents {
		c.println(c.Style.Dim("  A quiet year at home."))
	}
	if len(s.WorldNews) > 0 {
		c.println("\n  " + c.Style.Dim("NEWS FROM ACROSS KALYRIA:"))
		limit := min(8, len(s.WorldNews))
		for _, line := range s.WorldNews[:limit] {
			c.println(c.Style.Dim("   - " + line))
		}
	}
	c.hr("=", 78)
	c.pause("")
}

func (c *CLI) showLedger(w *game.WorldState, p *game.Nation) {
	g := p.Greer
	gb := game.EstimateGrainBalance(p, w, 1.0, -1.0)
	greerBD := game.EstimateGreerBreakdown(p, w, 1.0, -1.0)
	c.hr("=", 78)
	c.println(c.Style.Gold(fmt.Sprintf("  REALM & ECONOMIC LEDGER — %s (Year %d)", strings.ToUpper(p.Name), w.Year)))
	c.hr("-", 78)
	displayLedgerSurplus := g.LastSurplus
	if math.Abs(displayLedgerSurplus) < 0.05 {
		displayLedgerSurplus = 0
	}
	displayGrainEstNet := gb.Net
	if math.Abs(displayGrainEstNet) < 0.05 {
		displayGrainEstNet = 0
	}
	harvestStr := fmt.Sprintf("+%.1fk", gb.Harvest)
	tradeStr := fmt.Sprintf("+%.1fk", gb.TradeInflow)
	needStr := fmt.Sprintf("-%.1fk", gb.TotalNeed)
	netLedgerStr := fmt.Sprintf("%+.1fk/yr", displayGrainEstNet)
	warHitStr := "0%"
	if gb.WarDisruptionPct >= 0.5 {
		warHitStr = fmt.Sprintf("-%.0f%%", gb.WarDisruptionPct)
	}
	c.printf(
		"  Ecological Base:\n"+
			"    Soil Fertility: %5.1f/120  (regenerates slowly; eroded by large estates & overpopulation)\n"+
			"    Forests/Timber: %5.1f/120  (drained by shipbuilding, cities & capital expansion)\n"+
			"    Mine Reserves:  %5.1f/120  (non-renewable ore seams; lower reserves raise extraction cost)\n"+
			"    Virgin Land:    %5.1f/100  (frontier topsoil buffer; helps soil recover)\n"+
			"  Food & Grain Balance (Est. Annual at Normal Weather):\n"+
			"    Domestic Harvest:   %7s  (farmers + slaves, Soil %.0f, Agronomy Lv.%d, War hit %s)\n"+
			"    Trade & Sea Food:   %7s  (Trade Pacts +%.1fk at %.0f%% purity + Fisheries +%.1fk)\n"+
			"    Consumption:        %7s  (Population -%.1fk | Army Rations -%.1fk)\n"+
			"    Estimated Net:      %10s  (Granaries: %.0f/%.0fk)\n"+
			"  Civic Infrastructure & Maintenance:\n"+
			"    Active Capital:         %6.1f  | Ruined / Neglected: %6.1f\n"+
			"    Est. Production:        %6.1f  (Agrarian %.1f | Craft %.1f | Capital %.1f | Trade %.1f; Stab x%.2f)\n"+
			"    Est. Maintenance:       %6.1f  (Base Cap %.1f | Complexity Drag %.1f | Military %.1f; Depletion +%.0f%%)\n"+
			"    Last Year Actual:       Output %5.1f vs Maint %5.1f (%+5.1f) | Crisis Streak: %d | Decline Stage: %d\n"+
			"  Social & Monetary Structure:\n"+
			"    Smallholders: %.1fk | Urban Free: %.1fk | Slaves: %.1fk (%.1f%%)\n"+
			"    Large-Estate Land Share: %.1f%% | Economy Monetized: %.1f%% | Coin Purity: %.0f%%\n\n",
		g.SoilFertility, g.Forests, g.MineReserves, g.VirginLand,
		harvestStr, g.SoilFertility, p.Tech.Agronomy, warHitStr,
		tradeStr, gb.TradePactsGrain, p.CoinPurity*100, gb.Fisheries,
		needStr, gb.PopNeed, gb.ArmyNeed,
		netLedgerStr, p.GrainStores, p.GranaryCapacity(),
		g.Capital, g.Waste,
		greerBD.Production, greerBD.OutAgrarian, greerBD.OutCraft, greerBD.OutCapital, greerBD.OutTrade, greerBD.StabMult,
		greerBD.Maintenance, greerBD.MaintBase, greerBD.MaintComplexity, greerBD.MaintMilitary, greerBD.DepletionOverheadPct,
		g.LastProduction, g.LastMaintenance, displayLedgerSurplus, g.CrisisStreak, g.CollapseStage,
		p.Smallholders, p.UrbanFree, p.Slaves, p.SlaveRatio()*100,
		p.EstateShare*100, p.Monetization*100, p.CoinPurity*100,
	)

	var prisonerLines []string
	for otherID, other := range w.AllNations() {
		if otherID == p.ID {
			continue
		}
		pm := w.GetMilitaryPrisoners(p.ID, otherID)
		tm := w.GetMilitaryPrisoners(otherID, p.ID)
		pc := w.GetCivilianCaptives(p.ID, otherID)
		tc := w.GetCivilianCaptives(otherID, p.ID)
		if (pm+tm) > 0 || (pc+tc) > 0.01 {
			prisonerLines = append(prisonerLines, fmt.Sprintf(
				"    %-13s: You hold %s soldiers & %.1fk civ | They hold %s soldiers & %.1fk civ",
				other.ShortName, game.FormatComma(pm), pc, game.FormatComma(tm), tc,
			))
		}
	}
	if len(prisonerLines) > 0 {
		c.println("  Prisoners & Raid Captives:\n" + strings.Join(prisonerLines, "\n"))
	}
	c.println("  Recent Historical Chronicle:")
	start := max(0, len(w.Chronicle)-8)
	for _, entry := range w.Chronicle[start:] {
		c.printf("    • %s\n", entry)
	}
	c.hr("-", 78)
	c.pause("")
}

func (c *CLI) saveOrLoadSubmenu(w *game.WorldState) bool {
	sub := c.Ask("  [1] Save Game  [2] Load Game  [0] Cancel: ")
	if sub == "1" {
		c.saveMenu(w)
		return false
	}
	if sub == "2" {
		return c.loadMenu()
	}
	return false
}

func (c *CLI) saveMenu(w *game.WorldState) {
	defaultName := fmt.Sprintf("%s_yr%d.json", w.PlayerID, w.Year)
	fname := c.Ask(fmt.Sprintf("Save filename (Enter for %s): ", defaultName))
	if fname == "" {
		fname = defaultName
	}
	fname = filepath.Base(fname)
	if !strings.HasSuffix(fname, ".json") {
		fname += ".json"
	}
	path, err := game.SaveWorld(w, filepath.Join(c.SaveDir, fname))
	if err != nil {
		c.println(c.Style.Red(fmt.Sprintf("Failed to save chronicle: %v", err)))
		return
	}
	c.println(c.Style.Green(fmt.Sprintf("Saved chronicle to %s", path)))
}

func (c *CLI) loadMenu() bool {
	_ = os.MkdirAll(c.SaveDir, 0o755)
	entries, err := os.ReadDir(c.SaveDir)
	if err != nil {
		c.println(c.Style.Red("No saved games found in saves/."))
		return false
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			files = append(files, e.Name())
		}
	}
	slices.Sort(files)
	if len(files) == 0 {
		c.println(c.Style.Red("No saved games found in saves/."))
		return false
	}
	for i, f := range files {
		c.printf("  [%d] %s\n", i+1, f)
	}
	chosen, ok := c.PickIndexed("Select save number (or 0 to cancel): ", files)
	if !ok {
		return false
	}
	w, err := game.LoadWorld(filepath.Join(c.SaveDir, chosen))
	if err != nil {
		c.println(c.Style.Red(fmt.Sprintf("Could not load save file: %v", err)))
		return false
	}
	c.World = w
	c.println(c.Style.Green(fmt.Sprintf("Loaded %s (Year %d).", chosen, c.World.Year)))
	return true
}

func (c *CLI) printEndgameChronicle(w *game.WorldState) {
	p := w.Nations[w.PlayerID]
	c.hr("=", 78)
	c.println(c.Style.Gold(fmt.Sprintf("  THE CHRONICLE CONCLUDES — YEAR %d", w.Year-1)))
	c.hr("-", 78)
	if !p.Alive {
		c.println(c.Style.Red(fmt.Sprintf("  %s has succumbed to the Long Descent, leaving only ruins and memory.", p.Name)))
	} else {
		score := float64(p.Provinces)*18 +
			p.Greer.Capital*0.8 +
			p.Greer.SoilFertility*0.7 +
			float64(p.Tech.TotalLevel())*14 +
			p.Prestige*0.9 -
			float64(p.Greer.CollapseStage)*18
		var epitaph string
		switch {
		case p.Provinces >= 8 && p.Greer.CollapseStage <= 1:
			epitaph = "HEGEMON OF KALYRIA — You forged an enduring empire without breaking the earth beneath it!"
		case p.Greer.CollapseStage <= 1 && p.Greer.SoilFertility >= 70:
			epitaph = "STEWARD OF THE GOLDEN BALANCE — Wise restraint spared your people from overextension and decline."
		case p.Greer.CollapseStage >= 3:
			epitaph = "SURVIVOR OF THE LONG DESCENT — Your monuments fell to grass, yet your people endured."
		default:
			epitaph = "A RESPECTED CLASSICAL POWER — Remembered in marble, coinage, and song."
		}
		c.println("  " + c.Style.Bold(epitaph))
		c.printf("  Final Tally: Provinces %d | Pop %.0fk | Capital %.1f (Waste %.1f) | Tech Lv.%d | Legacy Score: %.0f\n",
			p.Provinces, p.TotalPopulation(), p.Greer.Capital, p.Greer.Waste, p.Tech.TotalLevel(), score)
	}
	c.hr("=", 78)
}

func (c *CLI) pickOption(title string, options []optionChoice, current string) string {
	c.printf("\n  Select %s:\n", title)
	for i, opt := range options {
		mark := ""
		if opt.key == current {
			mark = c.Style.Green(" (current)")
		}
		c.printf("  [%d] %s%s\n", i+1, opt.desc, mark)
	}
	if chosen, ok := c.PickIndexed(fmt.Sprintf("Choice (1-%d, Enter to keep): ", len(options)), options); ok {
		return chosen.key
	}
	return current
}

func (c *CLI) printResult(ok bool, msg string) {
	if ok {
		c.println(c.Style.Green(msg))
	} else {
		c.println(c.Style.Red(msg))
	}
}
