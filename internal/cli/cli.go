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

	"kalyria/internal/art"
	"kalyria/internal/chronicle"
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
		if c.mainLoop() == "quit" {
			return
		}
	}

	c.hr("=", 78)
	c.println(c.Style.Gold("  KALYRIA: CHRONICLES OF THE LONG DESCENT"))
	c.println(c.Style.Dim("  A Chronicle of Classical States, Their Grandeur, and Their Long Descent"))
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
			if !c.setupNewGame(seed) || c.mainLoop() == "quit" {
				return
			}
			printTitleMenu()
		case "2":
			if c.loadMenu() && c.mainLoop() == "quit" {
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

// setupNewGame asks for a realm and a military tradition and begins a chronicle; false if the player left.
func (c *CLI) setupNewGame(seed *int64) bool {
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
		defRel := game.InitDefaultReligion(nid)
		relSpec := game.Religions[defRel.StateReligionID]
		c.printf(
			"  [%d] %s — Capital: %s (%s)\n"+
				"      Region: %s\n"+
				"      %s\n"+
				"      Provinces: %d | Pop: %s (Slaves %.0f%%, Monetized %.0f%%) | Soil %.0f | Capital %.0f | Native Doctrine: %s\n"+
				"      Faith: %s (Inf %.0f) | Traits: Attractive %d/10 | Friendly %d/10 | Warlike %d/10 | Industrious %d/10 | Cunning %d/10\n\n",
			i+1, c.Style.Bold(n.Name), n.Capital, n.CurrencyName,
			n.RegionDesc, n.SocietyDesc,
			n.Provinces, game.FormatPopK(n.TotalPopulation()), n.SlaveRatio()*100, n.Monetization*100,
			n.Greer.SoilFertility, n.Greer.Capital, doc.Name,
			relSpec.ShortName, defRel.PriesthoodInfluence,
			n.Attractiveness, n.Friendliness, n.Warlikeness, n.Industriousness, n.Guile,
		)
	}

	chosenNID := ""
	for chosenNID == "" {
		raw := c.Ask(fmt.Sprintf("Pick a civilization (1-%d): ", len(orderedIDs)))
		if strings.ToLower(raw) == "q" {
			return false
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
			return false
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
		return false
	}
	c.World = w
	_, _ = game.GenerateSVGMap(filepath.Join(c.MapDir, "kalyria_map.svg"), c.World)
	c.println(c.Style.Green(fmt.Sprintf(
		"\nYou now rule %s under the %s tradition!",
		c.World.Nations[chosenNID].Name, game.Doctrines[chosenDocID].Name,
	)))
	c.pause("")
	return true
}

// ---------------------------------------------------------------------------
// Main Annual Loop
// ---------------------------------------------------------------------------

// mainLoop plays the chronicle year by year. It returns "quit" to leave the game, or "title" when the
// chronicle has ended or the player goes back to the title screen.
func (c *CLI) mainLoop() string {
	for {
		w := c.World
		p := w.Nations[w.PlayerID]
		if w.GameOver {
			c.printEndgameChronicle(w)
			if !p.Alive || strings.ToLower(c.Ask("Continue governing in Endless Mode? (y/n): ")) != "y" {
				return "title"
			}
			w.EndlessMode = true
			w.GameOver = false
			continue
		}
		c.printBanner(w, p)

		outcome := ""
		if p.RulerLocation != "capital" {
			deputyLines := game.DeputySpring(w)
			c.println("\n" + c.Style.Cyan(strings.Join(deputyLines, "\n")))
			outcome = c.fieldCampMenu(w, p)
		} else {
			c.printBriefing(w, p)
			outcome = c.capitalCouncilMenu(w, p)
		}
		switch outcome {
		case "quit", "title":
			return outcome
		case "reload":
			continue
		}

		before := chronicle.CaptureYearStart(w, p)
		summary := game.SimulateYear(w, game.SimulateOptions{
			VisitPrompt:      c.PromptVisitBattlefield,
			TacticChooser:    c.PromptBattleTactic,
			PostVisitStay:    c.PromptPostVisitStay,
			DeputyAlreadyRan: true, // this spring, above, if the ruler was away
			BattleAnnounce:   c.AnnounceIncomingBattle,
			PreBattleBrief:   c.PrintPreBattleBrief,
			TransitPrompt:    c.PromptTransitRequest,
			MilitiaPrompt:    c.PromptRaiseMilitia,
			EnvoyPrompt:      c.PromptEnvoy,
		})
		c.printYearSummary(summary, chronicle.BuildStory(w, p, before, summary))
		_, _ = game.GenerateSVGMap(filepath.Join(c.MapDir, "kalyria_map.svg"), w)
	}
}

// doorMenus says which council menu deals with each matter in the spring briefing.
var doorMenus = map[string]string{
	"steward": "[1] Domestic Policy", "scholars": "[2] Technology", "marshal": "[3] Military",
	"envoys": "[4] Diplomacy", "temple": "[8] Religion",
}

// printBriefing gives the steward's spring report: what needs the ruler, most urgent first.
func (c *CLI) printBriefing(w *game.WorldState, p *game.Nation) {
	c.println("\n  " + c.Style.Gold(fmt.Sprintf("SPRING BRIEFING FROM %s", strings.ToUpper(p.Deputy.Titled()))))
	for _, item := range chronicle.Briefing(w, p) {
		line := "   * "
		if item.Tone == "bad" {
			line += "Urgent: "
		}
		line += item.Text
		if menu := doorMenus[item.Door]; menu != "" {
			line += " " + menu
		}
		c.println(c.toned(item.Tone, line))
	}
}

// describe tells in words what the browser shows as a picture.
func (c *CLI) describe(pic art.Picture) {
	c.println("  " + c.Style.Cyan(pic.Words()))
}

// toned colours a line by its tone: good, warn, bad or none.
func (c *CLI) toned(tone, line string) string {
	switch tone {
	case "good":
		return c.Style.Green(line)
	case "warn":
		return c.Style.Gold(line)
	case "bad":
		return c.Style.Red(line)
	}
	return line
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
		campTarget := p.RulerLocation
		for _, cp := range w.Campaigns {
			if cp.ID == p.RulerLocation && w.Nations[cp.DefenderID] != nil {
				campTarget = "vs " + w.Nations[cp.DefenderID].ShortName
				break
			}
		}
		locTxt = c.Style.Red(fmt.Sprintf("On Campaign %s (Deputy Governing %s)", campTarget, p.Capital))
	}

	c.printf("  %s | %s | Climate: %s | Weather: %s\n",
		c.Style.Gold(fmt.Sprintf("YEAR %d", w.Year)), c.Style.Bold(p.Name), c.Style.Cyan(w.ClimatePhase), p.LastWeather)
	c.printf("  Ruler: %s\n", locTxt)

	displayGrainNet := p.LastGrainNet
	if math.Abs(displayGrainNet) <= 0.5 { // half rounds to zero, and would show as "-0"
		displayGrainNet = 0
	}
	displayCoinNet := p.LastCoinNet
	if math.Abs(displayCoinNet) <= 0.5 {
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
	c.printf("  Pop: %s [Farmers %s | Urban %s | Slaves %s (%.0f%%)] | Estates: %.0f%% | Monetized: %.0f%%\n",
		game.FormatPopK(p.TotalPopulation()), game.FormatPopK(p.Smallholders), game.FormatPopK(p.UrbanFree), game.FormatPopK(p.Slaves), p.SlaveRatio()*100, p.EstateShare*100, p.Monetization*100)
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
	svcTag := "4yr"
	if p.ServiceTerm == "career" {
		svcTag = "25yr"
	}
	vetTag := ""
	if vb := p.VeteranCombatBonus(); vb >= 0.01 {
		vetTag = fmt.Sprintf(", Vet +%.0f%%", vb*100)
	}
	c.printf("  Military: %s troops (%s, Train %.0f%s) | %d %s | Forts %.0f | %s%s%s\n",
		game.FormatComma(p.StandingTroops), svcTag, p.ArmyTraining, vetTag, p.Fleet, game.Pluralize(p.Fleet, "ship", "ships"), p.Fortifications, docShort, reformStr, warStr)
	if p.MilitiaTroops > 0 {
		c.println(c.Style.Green(fmt.Sprintf("  Home Militia Active: %s (1-year emergency defense; stands down at year's end)", game.FormatComma(p.MilitiaTroops))))
	}
	heldMil, heldCiv := p.HeldPrisonerCounts()
	if heldMil > 0 || heldCiv > 0.01 {
		pCoin, pGrain := p.PrisonerUpkeep()
		c.println(c.Style.Dim(fmt.Sprintf("  Held Prisoners: %s soldiers & %.1fk civ (Upkeep: %.0f %s & %.1fk grain/yr; Policy: %s)",
			game.FormatComma(heldMil), heldCiv, pCoin, p.CurrencyName, pGrain, p.Policy.CaptivePolicy)))
	}
	if relSpec, ok := game.Religions[p.Religion.StateReligionID]; ok {
		reqTag := ""
		if p.Religion.PendingRequest != nil {
			reqTag = " " + c.Style.Gold("[PRIESTHOOD APPEAL PENDING]")
		}
		c.printf("  Religion: %s (%.0f%%) | Priesthood Inf %.0f, Sat %.0f | Temples %.0f (Wealth %.0f)%s\n",
			relSpec.ShortName, p.Religion.StateFaithShare()*100, p.Religion.PriesthoodInfluence,
			p.Religion.PriesthoodSatisfaction, p.Religion.TempleNetwork, p.Religion.TempleWealth, reqTag)
	}
	c.hr("-", 78)
}

// ---------------------------------------------------------------------------
// Capital Council Menu vs Field Camp Menu
// ---------------------------------------------------------------------------

// fieldCampMenu takes the orders of a ruler away from the capital. It returns "advance", "reload" after
// a save was loaded, "title" or "quit".
func (c *CLI) fieldCampMenu(w *game.WorldState, p *game.Nation) string {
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
			c.println("  [3] Read the Chronicle")
			c.println("  [7] Save / Load Game")
			c.println("  [t] Return to the Title Screen")
			c.println("  [q] Quit Game")
		}
		printReturnMenu()
		for {
			choice := strings.ToLower(c.Ask("Return march choice: "))
			switch choice {
			case "0", "":
				return "advance"
			case "1":
				c.println(game.RenderASCIIMap(w))
				printReturnMenu()
			case "2":
				c.showLedger(w, p)
				printReturnMenu()
			case "3":
				c.showChronicle(w)
				printReturnMenu()
			case "7":
				if c.saveOrLoadSubmenu(w) {
					return "reload"
				}
				printReturnMenu()
			case "q", "t":
				if out := c.leave(w, choice); out != "" {
					return out
				}
				printReturnMenu()
			}
		}
	}

	dfn := w.Nations[camp.DefenderID]
	printCampMenu := func() {
		supLevel := camp.SupplyLevel
		if supLevel <= 0 {
			supLevel = 100.0
		}
		supMode := camp.SupplyMode
		if supMode != "depot" && supMode != "forage" {
			supMode = "depot"
		}
		mountedCamp := ""
		if camp.CavalryCommitted > 0 {
			mountedCamp += fmt.Sprintf(", %s cav", game.FormatComma(camp.CavalryCommitted))
		}
		if camp.ChariotsCommitted > 0 {
			mountedCamp += fmt.Sprintf(", %d %s", camp.ChariotsCommitted, game.Pluralize(camp.ChariotsCommitted, "chariot", "chariots"))
		}
		c.printf("  Active Campaign %s: %s troops%s vs %s (%s, progress %.0f%%, Supply %.0f%% [%s]).\n",
			camp.ID, game.FormatComma(camp.TroopsCommitted), mountedCamp, dfn.ShortName, game.FormatObjective(camp.Objective), camp.Progress, supLevel, supMode)
		if camp.DeadOfSickness > 0 {
			c.println(c.Style.Gold(fmt.Sprintf("  Sickness in camp has killed %s soldiers since the host set out.", game.FormatComma(camp.DeadOfSickness))))
		}
		if supLevel < 38.0 {
			c.println(c.Style.Red("  *** CRITICAL SHORTAGE: Provisions are nearly exhausted; soldiers risk starvation and desertion unless supply lines are secured or the host forages [s]! ***"))
		} else if supLevel < 65.0 {
			c.println(c.Style.Gold("  Warning: Provisions are running thin; consider switching to Forage [s] or relieving sea lanes."))
		}
		c.println("  [1] Stay with the Army & Press the Campaign (you command Round 1 of battles)")
		c.printf("  [2] Ride Home to %s (leave army to %s; govern directly next year)\n", p.Capital, camp.GeneralName)
		c.println("  [3] Recall Entire Campaign & March Home")
		c.println("  [s] Set Provisions Stance (Depot Wagons vs Forage Countryside)")
		c.println("  [4] View Reference Map")
		c.println("  [5] View Realm & Economic Ledger")
		c.println("  [6] Read the Chronicle")
		c.println("  [7] Save / Load Game")
		c.println("  [t] Return to the Title Screen")
		c.println("  [q] Quit Game")
	}
	printCampMenu()
	for {
		choice := strings.ToLower(c.Ask("Camp choice: "))
		switch choice {
		case "1", "":
			return "advance"
		case "2":
			camp.RulerPresent = false
			if camp.DistanceYears <= 1 {
				p.RulerLocation = "capital"
			} else {
				p.RulerLocation = "returning"
			}
			c.println(c.Style.Green(fmt.Sprintf("You hand field command to %s and ride for %s.", camp.GeneralName, p.Capital)))
			return "advance"
		case "3":
			w.RecallCampaign(camp)
			if camp.DistanceYears <= 1 {
				p.RulerLocation = "capital"
			} else {
				p.RulerLocation = "returning"
			}
			c.println(c.Style.Gold("Bugles sound the recall! The host turns homeward."))
			return "advance"
		case "s":
			curMode := camp.SupplyMode
			if curMode != "depot" && curMode != "forage" {
				curMode = "depot"
			}
			chosen := c.pickOption("Campaign Supply Stance", []optionChoice{
				{"depot", "Depot Wagons & Transports — draw rations and silver from home magazines for steady campaigning and faster sieges."},
				{"forage", "Forage Countryside — live off enemy fields to spare home grain and silver, slowing sieges, raising camp sickness, and ravaging enemy soil."},
			}, curMode)
			c.printResult(game.SetCampaignSupplyMode(w, camp.ID, chosen))
			printCampMenu()
		case "4":
			c.println(game.RenderASCIIMap(w))
			printCampMenu()
		case "5":
			c.showLedger(w, p)
			printCampMenu()
		case "6":
			c.showChronicle(w)
			printCampMenu()
		case "7":
			if c.saveOrLoadSubmenu(w) {
				return "reload"
			}
			printCampMenu()
		case "q", "t":
			if out := c.leave(w, choice); out != "" {
				return out
			}
			printCampMenu()
		}
	}
}

// leave offers to save and says where the player goes: "title" for t, "quit" for q, or "" to stay.
func (c *CLI) leave(w *game.WorldState, choice string) string {
	question := "Save before quitting? (y = save / n = quit without saving / c = stay): "
	if choice == "t" {
		question = "Save before leaving for the title screen? (y = save / n = leave without saving / c = stay): "
	}
	ans := strings.ToLower(c.Ask(question))
	if ans == "c" {
		return ""
	}
	if ans == "y" {
		if !c.saveMenu(w) {
			return ""
		}
	}
	if choice == "t" {
		return "title"
	}
	return "quit"
}

// capitalCouncilMenu takes the year's orders. It returns the same words as fieldCampMenu.
func (c *CLI) capitalCouncilMenu(w *game.WorldState, p *game.Nation) string {
	for {
		relTag := ""
		if p.Religion.PendingRequest != nil {
			relTag += " " + c.Style.Gold("[REQUEST PENDING]")
		}
		if captiveP := w.TotalCapturedPriestsOf(p.ID); captiveP > 0 {
			relTag += " " + c.Style.Red(fmt.Sprintf("[%d %s CAPTIVE]", captiveP, strings.ToUpper(game.Pluralize(captiveP, "priest", "priests"))))
		}
		c.println(
			"\n  " + c.Style.Bold("ANNUAL COUNCIL MENU") + "\n" +
				"  [1] Domestic Policy & Civic Stewardship (Taxes, Land, Infrastructure, Slavery, Coin)\n" +
				"  [2] Technology & Invention Patronage\n" +
				"  [3] Military, Fleet, Campaigns & Doctrine Reform\n" +
				"  [4] Diplomacy & Foreign Realms\n" +
				"  [5] View Reference Map (ASCII & SVG)\n" +
				"  [6] Detailed Realm & Economic Ledger\n" +
				"  [7] Save / Load Game\n" +
				"  [8] Religion, Temples & Priesthood" + relTag + "\n" +
				"  [9] Read the Chronicle\n" +
				"  [b] Hear the Spring Briefing Again\n" +
				"  [c] Look Out Over the City\n" +
				"  [0] End Year & Play Out Consequences\n" +
				"  [t] Return to the Title Screen\n" +
				"  [q] Quit Game",
		)
		choice := strings.ToLower(c.Ask("Council order: "))
		switch choice {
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
		case "8":
			c.menuReligion(w, p)
		case "9":
			c.showChronicle(w)
		case "b":
			c.printBriefing(w, p)
		case "c":
			c.describe(art.OfCity(w, p))
		case "q", "t":
			if out := c.leave(w, choice); out != "" {
				return out
			}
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
		prisStr := ""
		if gb.PrisonerNeed >= 0.05 {
			prisStr = fmt.Sprintf(" - Prisoners %.1fk", gb.PrisonerNeed)
		}
		c.printf("  Est. Grain/yr: Harvest +%.1fk | Trade/Sea %+.1fk - Pop %.1fk - Army %.1fk%s = %s (Stores: %.0f/%.0fk)%s\n",
			gb.Harvest, gb.TradeInflow, gb.PopNeed, gb.ArmyNeed, prisStr, netStr, p.GrainStores, p.GranaryCapacity(), weatherHint)
		if math.Round(gb.WarDisruptionPct) >= 1 {
			c.println(c.Style.Gold(fmt.Sprintf("    (War & mobilization currently disrupt domestic harvests by -%.0f%%.)", math.Round(gb.WarDisruptionPct))))
		}
		if gb.Net < 0 || p.GrainStores < 30.0 {
			c.println(c.Style.Dim("    Food levers: Buy Grain [6], Invest in Farmlands [7], sign Trade Pacts with surplus realms, research Agronomy, end wars, or disband excess troops."))
		} else if p.GrainStores >= p.GranaryCapacity()*0.88 && gb.Net >= 15.0 {
			c.println(c.Style.Dim("    Surplus levers: Sell Excess Grain [10], Build Public Granaries [11], trade with hungry realms, or shift labor in Land & Farms [2] (fallow_restoration / urban_crafts)."))
		}
		agDone := ""
		if slices.Contains(w.TurnActionsUsed, "ag_invest") {
			agDone = c.Style.Dim(" (done this yr)")
		}
		festDone := ""
		if slices.Contains(w.TurnActionsUsed, "festival") {
			festDone = c.Style.Dim(" (done this yr)")
		}
		granDone := ""
		if slices.Contains(w.TurnActionsUsed, "build_granaries") {
			granDone = c.Style.Dim(" (done this yr)")
		}
		works := game.ReportOnWorks(w, p)
		worksNote := "upkeep covered"
		if works.Tone == "warn" {
			worksNote = "upkeep tight"
		} else if works.Tone == "bad" {
			worksNote = "falling into ruin"
		}
		focusTag := ""
		if pol.WorksFocus != "" && pol.WorksFocus != "balanced" {
			focusTag = ", focus: " + pol.WorksFocus
		}
		c.printf("  [1] Tax Level:        %s  (low / moderate / heavy / punitive)\n", c.Style.Bold(pol.TaxLevel))
		c.printf("  [2] Land & Farms:     %s  (favor_smallholders / balanced / favor_estates / fallow_restoration / urban_crafts)\n", c.Style.Bold(pol.LandPolicy))
		c.printf("  [3] Roads & Works:    %s  (%s%s; Stance, Focus, Repairs & Major Works)\n", c.Style.Bold(pol.CapitalStance), worksNote, focusTag)
		c.printf("  [4] Slavery Policy:   %s  (expand_slavery / status_quo / restrict_manumit)\n", c.Style.Bold(pol.SlaveryPolicy))
		c.printf("  [5] Coinage Standard: %s  (sound_coin / mild_debase / heavy_debase)\n", c.Style.Bold(pol.CoinPolicy))
		c.printf("  [6] Buy Grain Shipments (market import; have %.0f %s)\n", p.Treasury, p.CurrencyName)
		c.printf("  [7] Invest in Farmlands & Irrigation (50 coin, 2 timber -> +6 soil & farm plots; 1/yr)%s\n", agDone)
		c.printf("  [8] Hold Civic Festivals & Relief (55 coin, 12k grain -> +8 Stability, -4 Unrest; 1/yr)%s\n", festDone)
		c.printf("  [9] Captives & Prisoners (Policy: %s; Enslave / Free Eligible)\n", c.Style.Bold(pol.CaptivePolicy))
		c.printf("  [10] Sell Excess Grain (unload surplus for coin; have %.0fk stored)\n", p.GrainStores)
		c.printf("  [11] Build Public Granaries (%.0f coin, %.1f timber -> +%.0fk storage apart from works; %d/%d built; 1/yr)%s\n",
			game.GranaryBuildCoin, game.GranaryBuildTimber, game.GranaryStoragePerComplex, p.Granaries, game.MaxDedicatedGranaries, granDone)
		c.println("  [0] Back to Council")

		switch strings.ToLower(c.Ask("Change policy: ")) {
		case "0", "", "q":
			return
		case "1":
			pol.TaxLevel = c.pickOption("Tax Level", []optionChoice{
				{"low", "Low Taxes — steadies the commons and spares smallholders from debt, though revenue is modest."},
				{"moderate", "Moderate Taxes — a steady balance between revenue and civic quiet."},
				{"heavy", "Heavy Taxes — swells the treasury, though indebted smallholders sell their plots to the great estates."},
				{"punitive", "Punitive Taxes — wrings coin from the land at the cost of bitter unrest, worn soil, and encroaching estates."},
			}, pol.TaxLevel)
		case "2":
			pol.LandPolicy = c.pickOption("Land & Agriculture Policy", []optionChoice{
				{"favor_smallholders", "Favor Smallholders — shields freeholding farmers, the citizen levy, and the topsoil."},
				{"balanced", "Balanced — allows freeholding villages and senatorial estates to stand side by side."},
				{"favor_estates", "Favor Large Estates — yields more grain and tax in the short run, while wearing down the soil and swallowing small farms."},
				{"fallow_restoration", "Fallow & Soil Restoration — reduces this year's harvest by 15%, while restoring tired soil and sparing the woodlands."},
				{"urban_crafts", "Charter Towns & Workshops — shifts surplus farmers into urban crafts, lifting coin and scholarship while trimming excess harvests."},
			}, pol.LandPolicy)
		case "3":
			c.menuWorks(w, p)
		case "4":
			pol.SlaveryPolicy = c.pickOption("Slavery Policy", []optionChoice{
				{"expand_slavery", "Expand Slavery — furnishes cheap labor for the estates, while breeding servile unrest and slowing invention."},
				{"status_quo", "Status Quo — uphold the customary laws of bondage."},
				{"restrict_manumit", "Restrict & Manumit — admits bondmen into the free commons, easing unrest and aiding scholarship while displeasing grandees."},
			}, pol.SlaveryPolicy)
		case "5":
			pol.CoinPolicy = c.pickOption("Coinage Standard", []optionChoice{
				{"sound_coin", "Sound Coinage — upholds the trust of merchants and hired troops while slowly restoring purity."},
				{"mild_debase", "Mild Debasement — mints 18% extra coin for pressing needs, lowering purity by 4%."},
				{"heavy_debase", "Heavy Debasement — floods the treasury (+36% coin, -9% purity), shaking commerce and mercenary loyalty."},
			}, pol.CoinPolicy)
		case "6":
			pricePerK := game.GrainPrice(p, w)
			blockHint := ""
			if sev, bID := game.NavalBlockadeSeverity(p, w); p.IsIsland && sev >= 0.55 && w.Nations[bID] != nil {
				blockHint = fmt.Sprintf(" [blockaded by %s: max 25k once/yr]", w.Nations[bID].ShortName)
			}
			raw := c.Ask(fmt.Sprintf("Buy how much grain in thousands (e.g. 20, 40; price %.2f %s/k%s)? ", pricePerK, p.CurrencyName, blockHint))
			amt, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				continue
			}
			c.printResult(game.BuyGrain(p, w, amt))
		case "7":
			c.printResult(game.InvestInAgriculture(p, w))
		case "8":
			c.printResult(game.HoldCivicFestival(p, w))
		case "9":
			c.menuCaptives(w, p)
		case "10":
			if sev, bID := game.NavalBlockadeSeverity(p, w); p.IsIsland && sev >= 0.55 && w.Nations[bID] != nil {
				c.println(c.Style.Red(fmt.Sprintf("  Tight naval blockade by %s (%.0f%%): merchant grain ships cannot put to sea to sell surplus cargoes.", w.Nations[bID].ShortName, sev*100)))
			}
			if note := game.GrainMarketNote(p, w); note != "" {
				c.println(c.Style.Gold("  " + note))
			}
			_, p20, avg20, _ := game.QuoteGrainSale(p, w, 20.0)
			raw := c.Ask(fmt.Sprintf("Sell how much grain in thousands (e.g. 20, 40, 80; 20k fetches ~%.0f %s [%.2f/k])? ", p20, p.CurrencyName, avg20))
			amt, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				continue
			}
			c.printResult(game.SellGrain(p, w, amt))
		case "11":
			c.printResult(game.BuildGranaries(p, w))
		}
	}
}

func (c *CLI) menuWorks(w *game.WorldState, p *game.Nation) {
	pol := &p.Policy
	for {
		works := game.ReportOnWorks(w, p)
		c.printWorks(works)
		repDone := ""
		if slices.Contains(w.TurnActionsUsed, "repairs") {
			repDone = c.Style.Dim(" (done this yr)")
		}
		commDone := ""
		if slices.Contains(w.TurnActionsUsed, "commission_work") {
			commDone = c.Style.Dim(" (done this yr)")
		}
		c.printf("  [1] Works Stance: %s  (expand / maintain / retrench)\n", c.Style.Bold(pol.CapitalStance))
		c.printf("  [2] Direct Network Focus: %s  (balanced / roads / canals / aqueducts / harbors)\n", c.Style.Bold(pol.WorksFocus))
		c.printf("  [3] Pay for Repairs (%.0f coin. %s 1/yr)%s\n", works.RepairCoin, works.RepairNote, repDone)
		c.printf("  [4] Commission Major Public Work (Roads, Canals, Aqueducts, or Harbors; 1/yr)%s\n", commDone)
		c.println("  [0] Back")

		switch strings.ToLower(c.Ask("Works order: ")) {
		case "0", "", "q":
			return
		case "1":
			pol.CapitalStance = c.pickOption("Civic Infrastructure Stance", []optionChoice{
				{"expand", "Build More — every new work adds to future upkeep. " + works.Stances["expand"]},
				{"maintain", "Keep What We Have — keep existing works in repair and build nothing new. " + works.Stances["maintain"]},
				{"retrench", "Let Some Go — relinquish lesser works each year to lighten upkeep. " + works.Stances["retrench"]},
			}, pol.CapitalStance)
		case "2":
			harborFocusDesc := "Harbors, Granaries & Markets — build this network first when expanding, and spare it first when retrenching."
			if !p.IsCoastal {
				harborFocusDesc = "Public Granaries & Markets — build this network first when expanding, and spare it first when retrenching."
			}
			pol.WorksFocus = c.pickOption("Public Works Priority", []optionChoice{
				{"balanced", "Balanced — spread routine building or retrenchment evenly across all four public works networks."},
				{"roads", "Paved Roads & Bridges — build first when expanding, spare first when retrenching."},
				{"canals", "Irrigation Canals & Dikes — build first when expanding, spare first when retrenching."},
				{"aqueducts", "Aqueducts & Sewers — build first when expanding, spare first when retrenching."},
				{"harbors", harborFocusDesc},
			}, pol.WorksFocus)
		case "3":
			c.printResult(game.PayForRepairs(p, w))
		case "4":
			c.menuCommissionWork(w, p)
		}
	}
}

func (c *CLI) menuCommissionWork(w *game.WorldState, p *game.Nation) {
	c.println("\n  " + c.Style.Gold("COMMISSION MAJOR PUBLIC WORK (1/yr)"))
	harborTitle := "Harbors, Granaries & Markets"
	if !p.IsCoastal {
		harborTitle = "Public Granaries & Market Halls"
	}
	qRoads, _ := game.QuoteCommissionPublicWork(p, w, "roads")
	qCanals, _ := game.QuoteCommissionPublicWork(p, w, "canals")
	qAq, _ := game.QuoteCommissionPublicWork(p, w, "aqueducts")
	qHarb, _ := game.QuoteCommissionPublicWork(p, w, "harbors")
	c.printf("  [1] Paved Roads & Bridges         (%s -> +4.5 Roads, +0.5 Prestige; boosts rural/mine taxes & overland trade)\n", qRoads.CostText)
	c.printf("  [2] Irrigation Canals & Dikes     (%s -> +4.5 Canals, +2.5 Soil, +0.5 Prestige; boosts harvests & cushions drought/floods)\n", qCanals.CostText)
	c.printf("  [3] Aqueducts, Cisterns & Sewers  (%s -> +5.0 Aqueducts, +1.2 Prestige; costly upkeep, wards off urban plague)\n", qAq.CostText)
	c.printf("  [4] %-29s (%s -> +4.5 Harbors, +0.5 Prestige; expands granaries, trade & cheaper imports)\n", harborTitle, qHarb.CostText)
	c.println("  [0] Cancel")
	switch strings.ToLower(c.Ask("Commission which work: ")) {
	case "1":
		c.printResult(game.CommissionPublicWork(p, w, "roads"))
	case "2":
		c.printResult(game.CommissionPublicWork(p, w, "canals"))
	case "3":
		c.printResult(game.CommissionPublicWork(p, w, "aqueducts"))
	case "4":
		c.printResult(game.CommissionPublicWork(p, w, "harbors"))
	}
}

// printWorks says how the roads and buildings stand, what weighs on them and what would help.
func (c *CLI) printWorks(r game.WorksReport) {
	c.println("\n  " + c.Style.Gold("ROADS & PUBLIC WORKS"))
	c.println(c.toned(r.Tone, "  "+r.State))
	c.println("  " + r.Weighs)
	if r.Highlight != "" {
		hlTone := ""
		if strings.Contains(strings.ToLower(r.Highlight), "pestilence") {
			hlTone = "warn"
		}
		c.println(c.toned(hlTone, "  "+r.Highlight))
	}
	if len(r.Networks) > 0 {
		c.println("  Public works networks:")
		for _, net := range r.Networks {
			c.printf("   - %s (%.1f): %s\n", net.Name, net.Extent, net.Note)
		}
	}
	if len(r.Help) > 0 {
		c.println("  What would help most:")
		for _, h := range r.Help {
			c.printf("   * %s Helps %s.\n", h.Text, h.Size)
		}
	}
}

func (c *CLI) menuCaptives(w *game.WorldState, p *game.Nation) {
	pol := &p.Policy
	for {
		heldMil, heldCiv := p.HeldPrisonerCounts()
		eligMil, eligCiv := p.EligiblePrisonerCounts()
		pCoin, pGrain := p.PrisonerUpkeep()
		forSlavesK, restiveK, eligSlavesK := p.ForeignSlaveCounts()

		c.println("\n  " + c.Style.Gold("WAR CAPTIVES, PRISONER CAMPS & FOREIGN SLAVES"))
		c.printf("  Captive Policy on Capture: %s  (enslave / hold_prisoners)\n", c.Style.Bold(pol.CaptivePolicy))
		c.printf("  Held Prisoners: %s soldiers & %.1fk civ | Upkeep: %.0f %s & %.1fk grain/yr | Eligible to free (>=%dy): %s mil, %.1fk civ\n",
			game.FormatComma(heldMil), heldCiv, pCoin, p.CurrencyName, pGrain, game.MinPrisonerFreeYears, game.FormatComma(eligMil), eligCiv)
		c.printf("  Foreign Slaves: %.1fk total (Restive: %.1fk) | Eligible to manumit (>=%dy, needs restrict_manumit): %.1fk\n",
			forSlavesK, restiveK, game.MinSlaveManumitYears, eligSlavesK)
		c.println(c.Style.Dim("  Note: War captives cannot be enrolled as citizens at once: hold them 2+ years in camp or 3+ years in bondage first, and expect brief unrest upon manumission."))
		c.println("  [1] Change Captive Policy (enslave on capture vs hold in prisoner camps)")
		c.println("  [2] Enslave Held Prisoners (ends camp upkeep; swells Slaves & adds 4-yr foreign restiveness)")
		c.println("  [3] Free Eligible Prisoners into Citizens (held >= 2 yrs; adds assimilation unrest)")
		c.println("  [4] Manumit Eligible Foreign Slaves into Citizens (held >= 3 yrs; requires Restrict & Manumit)")
		c.println("  [0] Back")

		switch strings.ToLower(c.Ask("Captives choice: ")) {
		case "0", "", "q":
			return
		case "1":
			pol.CaptivePolicy = c.pickOption("Captive Disposition Policy", []optionChoice{
				{"enslave", "Enslave Captives — spares camp upkeep and swells estate labor, at the cost of four years of servile restiveness."},
				{"hold_prisoners", "Hold as Prisoners — requires annual coin and grain for camps, avoiding slave unrest and keeping captives for ransom, exchange, or release after two years."},
			}, pol.CaptivePolicy)
		case "2":
			c.printResult(game.EnslavePrisonersAction(w, p.ID))
		case "3":
			c.printResult(game.FreeEligiblePrisonersAction(w, p.ID))
		case "4":
			c.printResult(game.ManumitForeignSlavesAction(w, p.ID))
		}
	}
}

func (c *CLI) menuTech(p *game.Nation) {
	t := &p.Tech
	pol := &p.Policy
	for {
		slaveDragPct := game.Clamp((p.SlaveRatio()-0.15)*95.0, 0.0, 52.0)
		dragStr := "0%"
		if math.Round(slaveDragPct) >= 1 {
			dragStr = fmt.Sprintf("-%.0f%%", math.Round(slaveDragPct))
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
		if relSpec, ok := game.Religions[p.Religion.StateReligionID]; ok {
			relMult, _ := game.ReligiousTechModifier(p, t.Focus)
			if relSpec.ScholarRelation == "unified" {
				bonusTxt := ""
				if relMult > 1.005 {
					bonusTxt = fmt.Sprintf(" — active bonus: +%.0f%% speed on %s", (relMult-1.0)*100, t.Focus)
				}
				c.println(c.Style.Green(fmt.Sprintf("  Temple-Scholars: %s unites priests and scholars%s.", p.Religion.PriesthoodName, bonusTxt)))
			} else if relSpec.ScholarRelation == "conflict" && relSpec.OpposesMedicine {
				dragTxt := "opposes secular Philosophy & Medicine (clinics undercut temple healing offerings)"
				if t.Focus == "philosophy" && math.Round((1.0-relMult)*100) >= 1 {
					dragTxt = fmt.Sprintf("active drag: -%.0f%% speed on Philosophy/Medicine (restrain priesthood to ease)", math.Round((1.0-relMult)*100))
				}
				c.println(c.Style.Gold(fmt.Sprintf("  Priest-Scholar Friction (%s): %s.", p.Religion.PriesthoodName, dragTxt)))
			}
		}
		c.println("  [1] Change Research Focus")
		c.println("  [2] Change Patronage Level (none / modest / generous)")
		c.println("  [0] Back to Council")
		switch strings.ToLower(c.Ask("Tech choice: ")) {
		case "0", "", "q":
			return
		case "1":
			t.Focus = c.pickOption("Research Focus", []optionChoice{
				{"agronomy", "Agronomy — iron shares, fallow rotation, and irrigation (improves harvests and soil recovery)."},
				{"mechanics", "Mechanics & Craft — watermills, cranes, torsion engines, and metallurgy (raises craft output and eases upkeep)."},
				{"civic", "Civic & Finance — land surveys, public granaries, coinage, and post-roads (quickens commerce and trims upkeep)."},
				{"philosophy", "Natural Philosophy & Medicine — clinics, aqueduct sanitation, and celestial navigation (blunts pestilence and camp fever)."},
				{"none", "None — suspend royal patronage of the academies."},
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

func (c *CLI) menuReligion(w *game.WorldState, p *game.Nation) {
	for {
		r := &p.Religion
		rel := game.Religions[r.StateReligionID]
		natureStr := "Polytheistic"
		if rel.Monotheistic {
			natureStr = "Monotheistic"
		}
		tolStr := "Tolerant of other faiths"
		if rel.Intolerant {
			tolStr = "Intolerant of rival faiths"
		}
		schStr := "Independent from scholars"
		switch rel.ScholarRelation {
		case "unified":
			schStr = "Priests & scholars are unified"
		case "conflict":
			schStr = "Conflicts with secular medicine/philosophy"
		case "traditionalist":
			schStr = "Traditionalist (skeptical of philosophy)"
		}

		policyLabel := r.Policy
		if r.Policy == "patronize" {
			policyLabel = fmt.Sprintf("patronize (%.0f coin/yr stipend)", r.PatronizeAnnualCost())
		}
		c.println("\n  " + c.Style.Gold("RELIGION, TEMPLES & PRIESTHOOD"))
		c.printf("  State Faith: %s (%s; %s)\n", c.Style.Bold(rel.Name), natureStr, tolStr)
		c.printf("  %s\n", c.Style.Dim(rel.Description))
		c.printf("  Priesthood: %s | Policy: %s | %s\n", c.Style.Bold(r.PriesthoodName), c.Style.Bold(policyLabel), schStr)
		c.printf("  Influence: %.0f/100 | Satisfaction: %.0f/100 | Temple Network: %.0f/100 | Temple Wealth: %.0f (Offerings +%.1f/yr)\n",
			r.PriesthoodInfluence, r.PriesthoodSatisfaction, r.TempleNetwork, r.TempleWealth, r.LastPopularOfferings)
		c.printf("  Beliefs: Battle Fervor %.0f%% | Seasonal/Plague Belief %.0f%% | Faiths in Realm: %s\n",
			rel.BattleFervor*100, rel.SeasonalBelief*100, r.FormatFaithSummary())

		if r.PendingRequest != nil {
			req := r.PendingRequest
			if req.Accepted {
				c.println(c.Style.Green(fmt.Sprintf("  *** ACTIVE SACRED MANDATE (%d yr left): %s [ACCEPTED] ***", req.YearsLeft, req.Title)))
			} else {
				c.println(c.Style.Gold(fmt.Sprintf("  *** PENDING PRIESTHOOD APPEAL (%d yr left): %s ***", req.YearsLeft, req.Title)))
			}
			c.println("      " + req.Description)
		}
		if captiveP := w.TotalCapturedPriestsOf(p.ID); captiveP > 0 {
			var holders []string
			for _, nid := range game.NationOrder {
				if cnt := w.GetCapturedPriests(nid, p.ID); cnt > 0 {
					holders = append(holders, fmt.Sprintf("%s (%d)", w.Nations[nid].ShortName, cnt))
				}
			}
			c.println(c.Style.Red(fmt.Sprintf("  *** CAPTIVE PRIESTS ABROAD: %d %s held by %s — priesthood grows unhappy every year until ransomed in [4] Diplomacy! ***",
				captiveP, game.Pluralize(captiveP, "priest", "priests"), strings.Join(holders, ", "))))
		}

		donDone, projDone, riteDone, missDone := "", "", "", ""
		if slices.Contains(w.TurnActionsUsed, "temple_donate") {
			donDone = c.Style.Dim(" (done this yr)")
		}
		if slices.Contains(w.TurnActionsUsed, "temple_project") {
			projDone = c.Style.Dim(" (done this yr)")
		}
		if r.RitesHeldThisYear || slices.Contains(w.TurnActionsUsed, "sacred_rites") {
			riteDone = c.Style.Dim(" (done this yr)")
		}
		if slices.Contains(w.TurnActionsUsed, "missionary") {
			missDone = c.Style.Dim(" (done this yr)")
		}

		var adoptable []string
		for _, rid := range r.OrderedFaithIDs() {
			if rid != r.StateReligionID && r.FaithShares[rid] >= 0.30 {
				adoptable = append(adoptable, rid)
			}
		}

		c.printf("  [1] Change Religious Policy (patronize / balanced / restrain)\n")
		if r.PendingRequest != nil && !r.PendingRequest.Accepted {
			c.println(c.Style.Gold("  [2] Answer Pending Priesthood Appeal (Accept / Decline)"))
		} else if r.PendingRequest != nil && r.PendingRequest.Accepted {
			c.println(c.Style.Green("  [2] Active Sacred Mandate (accepted — fulfill objective before expiry)"))
		} else {
			c.println(c.Style.Dim("  [2] Answer Priesthood Appeal (none pending)"))
		}
		c.printf("  [3] Donate to Temples (35 coin -> +10 Satisfaction, +3 Stability; 1/yr)%s\n", donDone)
		c.printf("  [4] Sponsor Grand Temple Project (85 coin, 3 timber -> +10 Temples, +12 Sat, +4 Stab, +2 Cap; 1/yr)%s\n", projDone)
		c.printf("  [5] Perform Sacred Rites & Sacrifices (25 coin, 6k grain -> battle fervor & seasonal calm; 1/yr)%s\n", riteDone)
		c.printf("  [6] Sponsor Missionary Effort (45 coin -> slowly convert minorities to %s; 1/yr)%s\n", rel.ShortName, missDone)
		if len(adoptable) > 0 {
			c.println("  [7] Adopt Minority Faith as New State Religion (minority >= 30%; major upheaval!)")
		}
		c.println("  [0] Back to Council")

		switch strings.ToLower(c.Ask("Religion order: ")) {
		case "0", "", "q":
			return
		case "1":
			chosen := c.pickOption("Religious Policy", []optionChoice{
				{"patronize", fmt.Sprintf("Patronize Temples (%.0f coin/yr stipend) — strengthens Priesthood Satisfaction, Influence, and conversion.", r.PatronizeAnnualCost())},
				{"balanced", "Balanced Stewardship (0 coin/yr) — respectful custom without heavy royal stipends."},
				{"restrain", "Restrain Priesthood (0 coin/yr) — curbs priestly sway and opposition to physicians, at the cost of temple anger."},
			}, r.Policy)
			if chosen != r.Policy {
				c.printResult(game.SetReligiousPolicyAction(p, chosen))
			}
		case "2":
			if r.PendingRequest == nil {
				c.println(c.Style.Dim("  No priesthood appeal is pending."))
				continue
			}
			if r.PendingRequest.Accepted {
				c.println(c.Style.Green(fmt.Sprintf("  Mandate '%s' is already accepted (%d yr left).", r.PendingRequest.Title, r.PendingRequest.YearsLeft)))
				continue
			}
			ans := strings.ToLower(c.Ask(fmt.Sprintf("Accept priesthood appeal '%s'? (y = accept / n = decline / 0 = decide later): ", r.PendingRequest.Title)))
			if ans == "y" {
				c.printResult(game.AnswerReligiousRequestAction(p, w, true))
			} else if ans == "n" {
				c.printResult(game.AnswerReligiousRequestAction(p, w, false))
			}
		case "3":
			c.printResult(game.DonateToTemplesAction(p, w))
		case "4":
			c.printResult(game.SponsorTempleProjectAction(p, w))
		case "5":
			c.printResult(game.HoldSacredRitesAction(p, w))
		case "6":
			c.printResult(game.MissionaryEffortAction(p, w, game.ActionRNG(w, "religion")))
		case "7":
			if len(adoptable) == 0 {
				continue
			}
			for i, rid := range adoptable {
				c.printf("  [%d] %s (%.0f%% of realm)\n", i+1, game.Religions[rid].Name, r.FaithShares[rid]*100)
			}
			if picked, ok := c.PickIndexed("Adopt which faith (or 0 to cancel)? ", adoptable); ok {
				c.printResult(game.AdoptStateReligionAction(p, w, picked))
			}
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
		deployed += w.TroopsOnRoadHome(p.ID) // soldiers marching home from a distant campaign are not at home either
		recruitCoinK, recruitGrainK := p.QuoteRecruitCost(1000, p.ServiceTerm)
		recruitCoinStr := fmt.Sprintf("%.0f", recruitCoinK)
		if math.Abs(recruitCoinK-math.Round(recruitCoinK)) > 0.05 {
			recruitCoinStr = fmt.Sprintf("%.1f", recruitCoinK)
		}
		mercMaxNote := ""
		if doc.MercenaryReliance > 0 {
			mercMaxNote = " (incl. mercs)"
		}
		svcLabel := "Short-Term (4-yr levy; price rises with volume)"
		if p.ServiceTerm == "career" {
			svcLabel = "Career (25-yr professional; costly, builds skilled veterans)"
		}
		sustTroops := p.SustainableTroops(w)
		c.println("\n  " + c.Style.Gold("MILITARY, FLEET, CAMPAIGNS & REFORM"))
		c.printf("  Treasury: %s | Grain: %.0fk | Forests: %.0f | Doctrine: %s\n",
			c.Style.Gold(fmt.Sprintf("%.0f %s", p.Treasury, p.CurrencyName)), p.GrainStores, p.Greer.Forests, c.Style.Bold(doc.Name))
		c.printf("  Troops: %s / %s max%s (Sustainable ~%s | %s on campaign, %s at home) | Train: %.0f | Fleet: %d %s (%d at home) | Forts: %.0f\n",
			game.FormatComma(p.StandingTroops), game.FormatComma(maxPool), mercMaxNote, game.FormatComma(sustTroops), game.FormatComma(deployed),
			game.FormatComma(max(0, p.StandingTroops-deployed)), p.ArmyTraining, p.Fleet, game.Pluralize(p.Fleet, "ship", "ships"), w.FleetAtHome(p.ID), p.Fortifications)
		maxCh := game.MaxChariots(p)
		if p.Chariots > 0 || maxCh > 0 {
			c.printf("  Fast Cavalry: %s / %s max (%s at home) | War Chariots: %d / %d max (%d at home)\n",
				game.FormatComma(p.FastCavalry), game.FormatComma(game.MaxFastCavalry(p, w)), game.FormatComma(w.HomeCavalry(p.ID)),
				p.Chariots, maxCh, w.HomeChariots(p.ID))
		} else {
			c.printf("  Fast Cavalry: %s / %s max (%s at home)\n",
				game.FormatComma(p.FastCavalry), game.FormatComma(game.MaxFastCavalry(p, w)), game.FormatComma(w.HomeCavalry(p.ID)))
		}
		c.printf("  Service: %s | Cohorts: %s short-term, %s career (Avg %.1f yrs, Vet +%.0f%%)\n",
			c.Style.Bold(svcLabel), game.FormatComma(p.ShortTermTroopCount()), game.FormatComma(p.CareerTroopCount()),
			p.AverageServiceYears(), p.VeteranCombatBonus()*100)
		provMil := p.EstimateMilitiaCapability("conquer_border")
		capMil := p.EstimateMilitiaCapability("besiege_capital")
		milActiveStr := ""
		if p.MilitiaTroops > 0 {
			milActiveStr = c.Style.Green(fmt.Sprintf(" [ACTIVE THIS YEAR: %s]", game.FormatComma(p.MilitiaTroops)))
		}
		c.println(c.Style.Dim(fmt.Sprintf(
			"  Home Militia (1-yr defense): Province max %s / Capital max %s (%.0f%% cap | Train %.0f, Eff %.0f%%)%s",
			game.FormatComma(provMil.MaxTroops), game.FormatComma(capMil.MaxTroops), provMil.MaxPopFraction*100, provMil.Training, provMil.Effectiveness*100, milActiveStr,
		)))
		c.println(c.Style.Dim(fmt.Sprintf(
			"  Recruit 1,000 (from civilians): %s coin & %.1fk grain | Upkeep: %.1f coin & %.1fk grain per 1,000/yr",
			recruitCoinStr, recruitGrainK, doc.UpkeepCoinPerK, doc.UpkeepGrainPerK,
		)))
		genTenure := ""
		if p.General.YearsInPost > 0 {
			genTenure = fmt.Sprintf(", %d %s in post", p.General.YearsInPost, game.Pluralize(p.General.YearsInPost, "yr", "yrs"))
		}
		depTenure := ""
		if p.Deputy.YearsInPost > 0 {
			depTenure = fmt.Sprintf(", %d %s in post", p.Deputy.YearsInPost, game.Pluralize(p.Deputy.YearsInPost, "yr", "yrs"))
		}
		genLoy := fmt.Sprintf("Loyalty %.0f", p.General.Loyalty)
		if p.General.Loyalty < 30 {
			genLoy = c.Style.Red(genLoy + " [DISAFFECTED]")
		} else if p.General.Loyalty < 45 {
			genLoy = c.Style.Gold(genLoy + " [WAVERING]")
		}
		depLoy := fmt.Sprintf("Loyalty %.0f", p.Deputy.Loyalty)
		if p.Deputy.Loyalty < 30 {
			depLoy = c.Style.Red(depLoy + " [SCHEMING]")
		} else if p.Deputy.Loyalty < 45 {
			depLoy = c.Style.Gold(depLoy + " [WAVERING]")
		}
		c.printf("  General: %s (%s, Skill %d/10, %s%s, W:%d/L:%d)\n",
			p.General.Name, p.General.Trait, p.General.Competence, genLoy, genTenure,
			p.General.BattlesWon, p.General.BattlesLost)
		c.printf("  Deputy:  %s (%s, Skill %d/10, %s%s)\n",
			p.Deputy.Titled(), p.Deputy.Personality, p.Deputy.Competence, depLoy, depTenure)
		if p.ReformTargetID != nil {
			c.println(c.Style.Cyan(fmt.Sprintf("  Active Reform -> %s (%d yrs left)", game.Doctrines[*p.ReformTargetID].Name, p.ReformYearsLeft)))
		}
		blockInfo := game.GetNavalBlockadeInfo(p, w)
		if blockInfo.Severity >= 0.15 && blockInfo.BlockaderName != "" {
			c.println(c.Style.Red(fmt.Sprintf(
				"  *** NAVAL BLOCKADE: Warships of %s (%d ships) are blockading our ports (%.0f%% blockade) — build ~%d more warships at home, sally out [b], or make peace to relieve it! ***",
				blockInfo.BlockaderName, blockInfo.BlockaderFleet, blockInfo.Severity*100, blockInfo.ShipsNeededToLift,
			)))
		}
		if len(myCamps) > 0 {
			c.println("  Your Active Campaigns:")
			for _, cp := range myCamps {
				leaderTxt := cp.GeneralName + " leading"
				if cp.RulerPresent {
					leaderTxt = "Ruler leading"
				}
				supLevel := cp.SupplyLevel
				if supLevel <= 0 {
					supLevel = 100.0
				}
				supMode := cp.SupplyMode
				if supMode != "depot" && supMode != "forage" {
					supMode = "depot"
				}
				where := ""
				if cp.DeadOfSickness > 0 {
					where = fmt.Sprintf(", %s dead of sickness", game.FormatComma(cp.DeadOfSickness))
				}
				if cp.MarchYearsLeft > 0 {
					where += ", still on the road: arrives next year"
				}
				mountedCamp := ""
				if cp.CavalryCommitted > 0 {
					mountedCamp += fmt.Sprintf(", %s cav", game.FormatComma(cp.CavalryCommitted))
				}
				if cp.ChariotsCommitted > 0 {
					mountedCamp += fmt.Sprintf(", %d %s", cp.ChariotsCommitted, game.Pluralize(cp.ChariotsCommitted, "chariot", "chariots"))
				}
				supTxt := fmt.Sprintf("Supply %.0f%% [%s]", supLevel, supMode)
				if supLevel < 38.0 {
					supTxt = c.Style.Red(supTxt + " STARVING")
				} else if supLevel < 65.0 {
					supTxt = c.Style.Gold(supTxt + " LOW")
				}
				c.printf("    - %s: vs %s (%s, %s troops%s%s, progress %.0f%%, %s, %s%s)\n",
					cp.ID, w.Nations[cp.DefenderID].ShortName, game.FormatObjective(cp.Objective),
					game.FormatComma(cp.TroopsCommitted), mountedCamp, withShips(cp.FleetCommitted), cp.Progress, supTxt, leaderTxt, where)
			}
		}
		for _, r := range w.ReturningArmies {
			if r.NationID == p.ID {
				c.printf("  Marching home from %s: %s troops%s (not home until next spring; cannot fight this year)\n",
					w.Nations[r.From].ShortName, game.FormatComma(r.Troops), withShips(r.Fleet))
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

		militiaThreatObj := game.MilitiaThreat(w, p.ID)
		mountedLabel := "Fast Cavalry"
		if p.Chariots > 0 || maxCh > 0 {
			mountedLabel = "Fast Cavalry & War Chariots"
		}
		extraOpts := "\n  [10] Muster / Dismiss " + mountedLabel
		if len(myCamps) > 0 {
			extraOpts += "\n  [s] Set Campaign Supply Stance (Depot Wagons vs Forage Countryside)"
		}
		if militiaThreatObj != "" && !p.MilitiaRaisedThisYear {
			extraOpts += "\n  [m] Raise Emergency Home Militia (1-yr defense against incoming invasion)"
		}
		if blockInfo.Severity >= 0.15 && blockInfo.BlockaderName != "" {
			bTag := ""
			if slices.Contains(w.TurnActionsUsed, "break_blockade") {
				bTag = " [done]"
			}
			oddsLabel := map[string]string{
				"favorable": "favorable", "even": "evenly matched", "hard": "uphill", "desperate": "desperate", "too_few": "too few ships (need 4+)",
			}[blockInfo.SortieOdds]
			if oddsLabel == "" {
				oddsLabel = blockInfo.SortieOdds
			}
			extraOpts += fmt.Sprintf("\n  [b] Challenge the Naval Blockade (%d home ships vs %s's %d; odds: %s)%s",
				blockInfo.HomeFleet, blockInfo.BlockaderName, blockInfo.BlockaderFleet, oddsLabel, bTag)
		}
		c.println(
			"  [1] Recruit Troops          [5] Launch Military Campaign (with or without Ruler)\n" +
				"  [2] Disband Troops          [6] Initiate Military Doctrine Reform\n" +
				"  [3] Build Warships          [7] Appoint New Deputy or General\n" +
				"  [4] Drill Army / Fortify    [8] Recall Active Campaign\n" +
				"  [9] Change Service Term     [0] Back to Council" +
				extraOpts,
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
			if n, err := strconv.Atoi(c.Ask("Build how many warships (16 coin & 0.55 timber each; one carries 100 soldiers)? ")); err == nil {
				c.printResult(game.BuildWarships(p, n, w))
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
			c.launchCampaignFlow(w, p, nil)
		case "6":
			c.reformDoctrineFlow(p)
		case "7":
			c.appointOfficialFlow(w, p)
		case "8":
			c.recallCampaignFlow(w, p)
		case "9":
			chosen := c.pickOption("Military Service Term", []optionChoice{
				{"short_term", "Short-Term Service (4 years) — cheaper levies whose cost rises with heavy mobilization; discharged after four years."},
				{"career", "Career Service (25 years) — costlier to raise and maintain under arms, yet surviving soldiers harden into seasoned veterans."},
			}, p.ServiceTerm)
			if chosen != p.ServiceTerm {
				c.printResult(game.SetServiceTerm(p, w, chosen))
			}
		case "m":
			if militiaThreatObj == "" || p.MilitiaRaisedThisYear {
				continue
			}
			mCap := p.EstimateMilitiaCapability(militiaThreatObj)
			raw := c.Ask(fmt.Sprintf("Raise how many home militia (200 to %s; Enter for max, 0 to cancel)? ", game.FormatComma(mCap.MaxTroops)))
			amt := mCap.MaxTroops
			if raw != "" {
				n, err := strconv.Atoi(raw)
				if err != nil || n <= 0 {
					continue
				}
				amt = n
			}
			c.printResult(game.RaiseMilitia(p, w, militiaThreatObj, amt))
		case "b":
			c.printResult(game.BreakNavalBlockade(p, w))
		case "s":
			c.campaignSupplyFlow(w, p)
		case "10":
			c.menuMountedArms(w, p)
		}
	}
}

func (c *CLI) menuMountedArms(w *game.WorldState, p *game.Nation) {
	for {
		maxCav := game.MaxFastCavalry(p, w)
		maxCh := game.MaxChariots(p)
		hasChariots := maxCh > 0 || p.Chariots > 0
		cavCoin, cavGrain := game.QuoteFastCavalryCost(p, w, 1000)
		horseTradeNote := "no horse-trade pact"
		if game.HasHorseTradePartner(p, w) {
			horseTradeNote = "+450 remounts from horse-trade pact"
		}
		hdr := "MOUNTED ARMS — FAST CAVALRY"
		if hasChariots {
			hdr = "MOUNTED ARMS — FAST CAVALRY & WAR CHARIOTS"
		}
		c.println("\n  " + c.Style.Gold(hdr))
		c.printf("  Fast Cavalry: %s / %s max (%s at home; %s)\n",
			game.FormatComma(p.FastCavalry), game.FormatComma(maxCav), game.FormatComma(w.HomeCavalry(p.ID)), horseTradeNote)
		c.println(c.Style.Dim(fmt.Sprintf("    Muster 1,000 horsemen: %.1f %s & %.1fk fodder | Upkeep: %.1f coin & %.1fk fodder/yr",
			cavCoin, p.CurrencyName, cavGrain, game.FastCavalryUpkeepCoinK, game.FastCavalryUpkeepGrainK)))
		if hasChariots {
			c.printf("  War Chariots: %d / %d max (%d at home)\n", p.Chariots, maxCh, w.HomeChariots(p.ID))
			c.println(c.Style.Dim(fmt.Sprintf("    Build 1 chariot: %.1f %s, %.2f timber, %.2f ore & %.2fk fodder | Upkeep: %.2f coin & %.2fk fodder/yr",
				game.ChariotBuildCoin, p.CurrencyName, game.ChariotBuildTimber, game.ChariotBuildOre, game.ChariotBuildGrain,
				game.ChariotUpkeepCoin, game.ChariotUpkeepGrain)))
		} else {
			c.println(c.Style.Dim("  War Chariots: master Mechanics Lv.1 or adopt an eastern chariot tradition to unlock."))
		}
		c.println("  [1] Muster Fast Cavalry")
		c.println("  [2] Dismiss Fast Cavalry")
		if hasChariots {
			c.println("  [3] Build War Chariots")
			c.println("  [4] Retire War Chariots")
		}
		c.println("  [0] Back")

		switch strings.ToLower(c.Ask("Mounted arms order: ")) {
		case "0", "", "q":
			return
		case "1":
			if n, err := strconv.Atoi(c.Ask("Muster how many fast horsemen (e.g. 250, 500)? ")); err == nil {
				c.printResult(game.RecruitFastCavalry(p, w, n))
			}
		case "2":
			if n, err := strconv.Atoi(c.Ask("Dismiss how many fast horsemen (e.g. 250)? ")); err == nil {
				c.printResult(game.DisbandFastCavalry(p, w, n))
			}
		case "3":
			if !hasChariots {
				continue
			}
			if n, err := strconv.Atoi(c.Ask("Build how many war-chariots (e.g. 5, 10)? ")); err == nil {
				c.printResult(game.BuildChariots(p, w, n))
			}
		case "4":
			if !hasChariots {
				continue
			}
			if n, err := strconv.Atoi(c.Ask("Retire how many war-chariots (e.g. 5)? ")); err == nil {
				c.printResult(game.DisbandChariots(p, w, n))
			}
		}
	}
}

// withShips adds a fleet to a count of soldiers, when there is one.
func withShips(ships int) string {
	if ships <= 0 {
		return ""
	}
	return fmt.Sprintf(" & %d %s", ships, game.Pluralize(ships, "ship", "ships"))
}

// routeWords says how our armies would reach a realm and how long it takes, naming the realms to
// cross and any province of theirs that can be reached by land.
func routeWords(w *game.WorldState, p, t *game.Nation) string {
	route := game.GetRouteInfo(p.ID, t.ID)
	desc := fmt.Sprintf("%s (%s, %s)", route.Route, game.MarchWords(route), route.Terrain)
	if !game.IsDirectNeighbor(p.ID, t.ID) {
		var via []string
		for _, r := range game.FindTransitRoutes(p.ID, t.ID, true) {
			if len(r.TransitIDs) > 0 {
				via = append(via, fmt.Sprintf("%s (%s)", w.Nations[r.TransitIDs[0]].ShortName, game.MarchWords(r)))
			}
		}
		desc = "via " + strings.Join(via, " or ")
	}
	if _, province, near := w.FrontierRoute(p.ID, t.ID); near {
		desc += fmt.Sprintf("; they hold %s, within reach by land", province)
	}
	return desc
}

// launchCampaignFlow plans a campaign and sends it. target may be nil, to choose from a list.
func (c *CLI) launchCampaignFlow(w *game.WorldState, p, target *game.Nation) {
	if target == nil {
		var targets []*game.Nation
		for nid, n := range w.AliveNations() {
			if nid != p.ID {
				targets = append(targets, n)
			}
		}
		c.println("\n  Select target realm:")
		for i, t := range targets {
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
			c.printf("  [%d] %-13s | Route: %-34s | Army ~%s | Fleet %d%s\n",
				i+1, t.ShortName, routeWords(w, p, t), game.FormatComma(t.StandingTroops), t.Fleet, warTag)
		}
		var ok bool
		if target, ok = c.PickIndexed("Target number (or 0 to cancel): ", targets); !ok {
			return
		}
	}
	if ty := w.TruceYears(p.ID, target.ID); ty > 0 {
		c.println(c.Style.Red(fmt.Sprintf("  Cannot march on %s: a Peace Truce holds for %d more %s.", target.ShortName, ty, game.Pluralize(ty, "year", "years"))))
		return
	}

	askObjective := func() string {
		return c.pickOption("Campaign Objective", []optionChoice{
			{"raid", "Border Raid — carry off coin, grain, and captives in a single season."},
			{"conquer_border", "Conquer Border Province — wrest frontier territory from the enemy (often two seasons of war)."},
			{"besiege_capital", "Besiege Capital — invest the enemy capital and compel annual tribute (long and costly)."},
			{"naval_raid", "Coastal / Naval Raid — strike harbors and shipping."},
		}, "conquer_border")
	}
	// The aim decides the road, so it is asked first.
	byFrontier := false
	if _, province, near := w.FrontierRoute(p.ID, target.ID); near {
		c.printf("\n  %s holds %s, which our army can reach by land this year, without ships. A raid or a conquest will go there.\n", target.ShortName, province)
		byFrontier = true
	}
	objective := askObjective()
	byFrontier = byFrontier && game.AimsAtFrontier(objective)

	chosenTransitID := ""
	if !byFrontier && objective != "naval_raid" && !game.IsDirectNeighbor(p.ID, target.ID) {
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
				seaNote = fmt.Sprintf(" [by sea: %d soldiers per ship]", game.SoldiersPerShip)
			}
			c.printf("  [%d] Cross %-13s (%s, %s)%s — %s (%s)\n", i+1, mid.ShortName, game.MarchWords(r), r.Terrain, seaNote, stance, reason)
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
	}

	already, alreadyFleet := 0, 0
	for _, cp := range w.Campaigns {
		if cp.AttackerID == p.ID {
			already += cp.TroopsCommitted
			alreadyFleet += cp.FleetCommitted
		}
	}
	already += w.TroopsOnRoadHome(p.ID)
	alreadyFleet += w.FleetOnRoadHome(p.ID)
	avail := max(0, p.StandingTroops-already)
	route := w.CampaignRoute(p.ID, target.ID, objective, chosenTransitID)
	availFleet := max(0, p.Fleet-alreadyFleet)
	bySea := game.GoesBySea(route, objective)
	if bySea {
		c.printf("  They must go by sea. Each ship carries %d soldiers, so your %d %s at home can take %s.\n",
			game.SoldiersPerShip, availFleet, game.Pluralize(availFleet, "ship", "ships"), game.FormatComma(availFleet*game.SoldiersPerShip))
	}
	troops, err := strconv.Atoi(c.Ask(fmt.Sprintf("Troops to commit (1000 to %s; remaining stay home to defend borders): ", game.FormatComma(avail))))
	if err != nil {
		return
	}

	fleet := 0
	if availFleet > 0 && bySea {
		if fVal, err := strconv.Atoi(c.Ask(fmt.Sprintf("Warships to commit (0 to %d; carrying this army takes %d): ", availFleet, game.ShipsNeeded(troops)))); err == nil {
			fleet = fVal
		}
	}

	// The general's advice on the plan, the same as the browser gives.
	advice := game.CampaignCounsel(w, target.ID, objective, chosenTransitID, troops, fleet, false)
	if advice.Verdict != "" {
		line := "  " + advice.Verdict + " " + advice.Text
		switch advice.Level {
		case 2:
			c.println(c.Style.Red(line))
		case 1:
			c.println(c.Style.Gold(line))
		default:
			c.println(c.Style.Green(line))
		}
	}

	marchAns := "n"
	if p.RulerLocation == "capital" {
		marchAns = strings.ToLower(c.Ask(fmt.Sprintf(
			"March personally with the army? (y = you command from Round 1, but %s governs if still away next year / n = Gen. %s commands, you may visit later / c = call the campaign off): ",
			p.Deputy.Titled(), p.General.Name,
		)))
	}
	if marchAns == "c" {
		c.println(c.Style.Dim("  The campaign is called off."))
		return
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

func (c *CLI) campaignSupplyFlow(w *game.WorldState, p *game.Nation) {
	var myCamps []*game.Campaign
	for _, cp := range w.Campaigns {
		if cp.AttackerID == p.ID {
			myCamps = append(myCamps, cp)
		}
	}
	if len(myCamps) == 0 {
		c.println(c.Style.Dim("  You have no active offensive campaigns in the field."))
		return
	}
	for i, cp := range myCamps {
		supLevel := cp.SupplyLevel
		if supLevel <= 0 {
			supLevel = 100.0
		}
		supMode := cp.SupplyMode
		if supMode != "depot" && supMode != "forage" {
			supMode = "depot"
		}
		c.printf("  [%d] %s: vs %s (%s troops, Supply %.0f%% [%s])\n",
			i+1, cp.ID, w.Nations[cp.DefenderID].ShortName, game.FormatComma(cp.TroopsCommitted), supLevel, supMode)
	}
	camp, ok := c.PickIndexed("Set supply stance for which campaign (or 0 to cancel)? ", myCamps)
	if !ok {
		return
	}
	curMode := camp.SupplyMode
	if curMode != "depot" && curMode != "forage" {
		curMode = "depot"
	}
	chosen := c.pickOption("Campaign Supply Stance", []optionChoice{
		{"depot", "Depot Wagons & Transports — draw rations and silver from home magazines for steady campaigning and faster sieges."},
		{"forage", "Forage Countryside — live off enemy fields to spare home grain and silver, slowing sieges, raising camp sickness, and ravaging enemy soil."},
	}, curMode)
	c.printResult(game.SetCampaignSupplyMode(w, camp.ID, chosen))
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
	onTheRoad := camp.IsDistant() && camp.YearsAway >= 1
	w.RecallCampaign(camp)
	if p.RulerLocation == camp.ID {
		p.RulerLocation = "capital"
	}
	if onTheRoad {
		c.println(c.Style.Gold(fmt.Sprintf("Campaign %s recalled. It is a year's march from home and will be on the road all this year.", camp.ID)))
	} else {
		c.println(c.Style.Gold(fmt.Sprintf("Campaign %s recalled home.", camp.ID)))
	}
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

func (c *CLI) appointOfficialFlow(w *game.WorldState, p *game.Nation) {
	genTag, depTag := "", ""
	if slices.Contains(w.TurnActionsUsed, "reward_general") {
		genTag = " [done]"
	}
	if slices.Contains(w.TurnActionsUsed, "reward_deputy") {
		depTag = " [done]"
	}
	c.printf("  [1] Appoint New Deputy (30 coin)\n"+
		"  [2] Commission New General (35 coin)\n"+
		"  [3] Bestow Triumphal Honors on General (30 coin -> +16 Loyalty; 1/yr)%s\n"+
		"  [4] Bestow Civic Honors on Deputy (30 coin -> +16 Loyalty; 1/yr)%s\n",
		genTag, depTag)
	sub := c.Ask("Officer order (or 0 to cancel): ")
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
	} else if sub == "3" {
		c.printResult(game.RewardOfficer(p, w, "general"))
	} else if sub == "4" {
		c.printResult(game.RewardOfficer(p, w, "deputy"))
	}
}

func (c *CLI) menuDiplomacy(w *game.WorldState, p *game.Nation) {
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
			if themPriests := w.GetCapturedPriests(n.ID, p.ID); themPriests > 0 {
				tags = append(tags, c.Style.Red(fmt.Sprintf("HOLDS %d %s", themPriests, strings.ToUpper(game.Pluralize(themPriests, "priest", "priests")))))
			} else if youPriests := w.GetCapturedPriests(p.ID, n.ID); youPriests > 0 {
				tags = append(tags, c.Style.Gold(fmt.Sprintf("HOLD %d %s", youPriests, strings.ToUpper(game.Pluralize(youPriests, "priest", "priests")))))
			}
			tagStr := ""
			if len(tags) > 0 {
				tagStr = " [" + strings.Join(tags, ", ") + "]"
			}
			st := stages[min(n.Greer.CollapseStage, len(stages)-1)]
			c.printf("  [%d] %-13s | Rel:%+4d | Prov:%d | Pop:%6s | Army:%6s | Ships:%2d | State:%-12s%s\n",
				i+1, n.ShortName, rel, n.Provinces, game.FormatPopK(n.TotalPopulation()), game.FormatComma(n.StandingTroops), n.Fleet, st, tagStr)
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
		if target.Religion.StateReligionID != p.Religion.StateReligionID {
			sway := "their priests hold little sway over the state"
			if target.Religion.PriesthoodInfluence >= 60 {
				sway = "their state leans heavily on its temples"
			} else if target.Religion.PriesthoodInfluence >= 40 {
				sway = "their priests have some sway over the state"
			}
			intelParts = append(intelParts, fmt.Sprintf("Faith: %.0f%% of their people follow ours, %.0f%% of ours follow theirs; %s",
				target.Religion.FaithShares[p.Religion.StateReligionID]*100, p.Religion.FaithShares[target.Religion.StateReligionID]*100, sway))
		}
		targetFaith := game.Religions[target.Religion.StateReligionID]
		faithRelation := "Rival Faith"
		if target.Religion.StateReligionID == p.Religion.StateReligionID {
			faithRelation = "Same Faith"
		} else if game.ReligionsShareParent(target.Religion.StateReligionID, p.Religion.StateReligionID) {
			faithRelation = "Sister Branch"
		}
		c.printf("\n  %s (%s, %s)\n  %s\n  Doctrine: %s | Faith: %s (%s) | Friendly %d/10 | Warlike %d/10 | Cunning %d/10\n  Intel: %s\n",
			c.Style.Bold(target.Name), target.Capital, target.CurrencyName, target.SocietyDesc,
			game.Doctrines[target.DoctrineID].Name, targetFaith.ShortName, faithRelation,
			target.Friendliness, target.Warlikeness, target.Guile, strings.Join(intelParts, " | "))
		c.printf("  Provinces: %s\n  Route: %s\n", strings.Join(w.ProvincesControlledBy(target.ID), ", "), routeWords(w, p, target))
		if failed := target.FailedAttacksOn(p.ID); atWarNow && failed >= game.ChastenedAfter {
			c.println(c.Style.Green(fmt.Sprintf("  Their last %d attacks on us failed; chastened, they hold their army back to drill and rebuild.", failed)))
		}
		if info, ok := w.Tributes[target.ID]; ok && info.Overlord == p.ID {
			c.println(c.Style.Gold(fmt.Sprintf("  They pay us %.0f a year in tribute.", info.Amount)))
		}

		pMil := w.GetMilitaryPrisoners(p.ID, target.ID)
		tMil := w.GetMilitaryPrisoners(target.ID, p.ID)
		pCiv := w.GetCivilianCaptives(p.ID, target.ID)
		tCiv := w.GetCivilianCaptives(target.ID, p.ID)
		pPriests := w.GetCapturedPriests(p.ID, target.ID)
		tPriests := w.GetCapturedPriests(target.ID, p.ID)
		hasPrisoners := (pMil+tMil+pPriests+tPriests) > 0 || (pCiv+tCiv) > 0.01
		if hasPrisoners {
			pPriestStr, tPriestStr := "", ""
			if pPriests > 0 || tPriests > 0 {
				pPriestStr = fmt.Sprintf(" & %d %s", pPriests, game.Pluralize(pPriests, "priest", "priests"))
				tPriestStr = fmt.Sprintf(" & %d %s", tPriests, game.Pluralize(tPriests, "priest", "priests"))
			}
			c.println(c.Style.Cyan(fmt.Sprintf(
				"  Captives (prisoners & enslaved): You hold %s %s soldiers, %.1fk civ%s | %s holds %s of your soldiers, %.1fk civ%s",
				game.FormatComma(pMil), target.ShortName, pCiv, pPriestStr, target.ShortName, game.FormatComma(tMil), tCiv, tPriestStr,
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
				opts = append(opts, fmt.Sprintf("  [8] Prisoner Exchange / Ransom (military, civilian & priest captives)%s", exchDone))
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
				opts = append(opts, c.Style.Green(fmt.Sprintf("  [9] Demand Victor's Peace (extract %s)", demandDesc)))
			}
			opts = append(opts, "  [m] March Against Them", "  [c] Hear of Their City", "  [0] Back")
			c.println(strings.Join(opts, "\n"))
		} else {
			tr := game.EvaluateTradeWith(w, p.ID, target.ID)
			if tr.Summary != "" {
				c.println(c.Style.Cyan("  Trade Envoys: " + tr.Summary))
			}
			opts := []string{fmt.Sprintf("  [1] Send Diplomatic Gifts (40 coin, 1/yr)%s", giftDone)}
			if !w.HasTradePact(p.ID, target.ID) {
				opts = append(opts, fmt.Sprintf("  [2] Propose Trade Pact (%s; %+.0f %s/yr est.)", tr.ShortTag, tr.NetCoin, p.CurrencyName))
			} else {
				opts = append(opts, fmt.Sprintf("  [2] End Trade Pact (currently %s; cools relations)", tr.ShortTag))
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
				opts = append(opts, fmt.Sprintf("  [8] Prisoner Exchange / Ransom (military, civilian & priest captives)%s", exchDone))
			}
			opts = append(opts, "  [m] March Against Them", "  [c] Hear of Their City", "  [0] Back")
			c.println(strings.Join(opts, "\n"))
		}

		act := strings.ToLower(c.Ask("Diplomatic action: "))
		if act == "7" {
			c.covertOpsFlow(w, p, target, game.ActionRNG(w, "covert"))
			continue
		}
		if act == "c" {
			c.describe(art.OfCity(w, target))
			continue
		}
		if act == "m" {
			c.launchCampaignFlow(w, p, target)
			continue
		}
		if act == "8" && hasPrisoners {
			c.PrisonerExchangeFlow(w, p, target, game.ActionRNG(w, "exchange"))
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
			if actionName == "trade" && !atWarNow && w.HasTradePact(p.ID, target.ID) {
				if strings.ToLower(c.Ask(fmt.Sprintf("End your trade pact with %s? This halts bilateral convoys and cools relations. (y/n): ", target.ShortName))) != "y" {
					continue
				}
				actionName = "cancel_trade"
			}
			if actionName == "declare_war" && truceLeft == 0 && !atWarNow &&
				strings.ToLower(c.Ask(fmt.Sprintf("Declare war on %s? Their allies may join them. (y/n): ", target.ShortName))) != "y" {
				continue
			}
			c.printResult(game.DiplomacyAction(w, target.ID, actionName, game.ActionRNG(w, "diplomacy")))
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
	pPriests := w.GetCapturedPriests(p.ID, target.ID)
	tPriests := w.GetCapturedPriests(target.ID, p.ID)

	c.println("\n  " + c.Style.Gold(fmt.Sprintf("PRISONER EXCHANGE WITH %s", strings.ToUpper(target.Name))))
	themLbl := target.ShortName + " holds:"
	c.printf("  %-20s %s %s soldiers | %.1fk raided civilians | %d %s\n",
		"You hold:", game.FormatComma(pMil), target.ShortName, pCiv, pPriests, game.Pluralize(pPriests, "priest", "priests"))
	c.printf("  %-20s %s %s soldiers | %.1fk raided civilians | %d %s\n",
		themLbl, game.FormatComma(tMil), p.ShortName, tCiv, tPriests, game.Pluralize(tPriests, "priest", "priests"))
	c.println(c.Style.Dim(fmt.Sprintf("  (Note: You can sustain ~%s standing troops; returned soldiers above sustainable capacity demobilize into civilians.)",
		game.FormatComma(p.SustainableTroops(w)))))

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
			if info.PlayerPaysCoin > 0 {
				parts = append(parts, fmt.Sprintf("-%.0f %s", info.PlayerPaysCoin, p.CurrencyName))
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
			if info.PriestsToPlayer > 0 || info.PriestsToTarget > 0 {
				if info.PlayerPaysCoin > 0 {
					parts = append(parts, fmt.Sprintf("recover %d %s", info.PriestsToPlayer, game.Pluralize(info.PriestsToPlayer, "priest", "priests")))
				} else if info.RansomCoin > 0 {
					parts = append(parts, fmt.Sprintf("ransom %d %s", info.PriestsToTarget, game.Pluralize(info.PriestsToTarget, "priest", "priests")))
				} else {
					parts = append(parts, fmt.Sprintf("priests +%d / -%d", info.PriestsToPlayer, info.PriestsToTarget))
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
		if ok, why := game.CovertOpAvailable(w, p.ID, target.ID, opID); !ok {
			extra = c.Style.Dim(" [not possible: " + why + "]")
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

// PromptEnvoy puts a foreign realm's proposal (peace, trade, alliance or ransom) to the player.
// The wording comes from the engine, so it is the same question the browser asks.
func (c *CLI) PromptEnvoy(pr game.EnvoyProposal) bool {
	c.hr("*", 78)
	c.println(c.Style.Gold("  *** " + strings.ToUpper(pr.Title) + " ***"))
	c.println("  " + pr.Text)
	if pr.Kind == "tribute" {
		c.printf("  [y] %s\n  [n] %s\n", pr.Accept, pr.Refuse)
	} else {
		c.printf("  [y] %s\n  [n] %s (they will not ask again for some years)\n", pr.Accept, pr.Refuse)
	}
	c.hr("*", 78)
	ans := strings.ToLower(c.Ask("Your answer (y / n): "))
	return ans == "y"
}

func (c *CLI) AnnounceIncomingBattle(ev game.BattleEvent, camp *game.Campaign) {
	if ev.FifthColumn != "" {
		// Called a second time, just before the battle, when traitors inside the walls have acted.
		c.println(c.Style.Red("  *** " + ev.FifthColumn))
		return
	}
	atk := c.World.Nations[ev.AttackerID]
	dfn := c.World.Nations[ev.DefenderID]
	c.hr("!", 78)
	if ev.IsMeetingEngagement {
		c.println(c.Style.Gold("  *** FIELD INTERCEPTION — MEETING ENGAGEMENT! ***"))
		c.printf("  Advancing armies of %s (%s troops) and %s (%s troops) crossed paths on the %s route!\n",
			atk.Name, game.FormatComma(ev.AttackerTroops), dfn.Name, game.FormatComma(ev.DefenderTroops), ev.Terrain)
	} else if ev.IsSurpriseAttack {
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

// printAway says how many of our soldiers are too far off to help defend the homeland.
func (c *CLI) printAway() {
	if c.World == nil {
		return
	}
	p := c.World.Nations[c.World.PlayerID]
	if away := p.StandingTroops - c.World.GarrisonAtHome(p.ID); away > 0 {
		c.printf("  Another %s of your soldiers are away on campaign or on the homeward march, unable to reach this field.\n", game.FormatComma(away))
	}
}

func (c *CLI) PromptRaiseMilitia(ev game.BattleEvent, camp *game.Campaign, cap game.MilitiaCapability) int {
	atk := c.World.Nations[ev.AttackerID]
	c.hr("*", 78)
	c.println(c.Style.Gold("  *** EMERGENCY HOME-DEFENSE MILITIA CALL-UP ***"))
	c.printf("  %s (%s troops) is attempting to %s (your regular home garrison: %s troops).\n",
		atk.Name, game.FormatComma(ev.AttackerTroops), game.FormatObjective(camp.Objective), game.FormatComma(ev.DefenderTroops))
	c.printAway()
	if p := c.World.Nations[c.World.PlayerID]; p.Provinces <= 1 {
		c.println(c.Style.Red(fmt.Sprintf("  %s alone remains to us; should the enemy prevail here, the realm falls.", p.Capital)))
	}
	if sick := ev.SickWords(); sick != "" {
		c.println(" " + sick)
	}
	c.printf("  Militia Capacity: %s\n", cap.Summary)
	c.println(c.Style.Dim("  - Active for 1 year only (surviving militiamen return home at year's end; must re-raise next year if needed)."))
	c.println(c.Style.Dim("  - High morale (always exceeds the invader's), but lower training/skill and limited to irregular tactics (Skirmish / Local Ambush)."))
	c.println(c.Style.Dim("  - Drawn directly from your free civilian population: militia losses reduce your populace and mobilization disrupts harvests."))
	raw := strings.ToLower(c.Ask(fmt.Sprintf(
		"Raise emergency home militia? (y = max %s / n = none / or number 200-%s): ",
		game.FormatComma(cap.MaxTroops), game.FormatComma(cap.MaxTroops),
	)))
	switch raw {
	case "y", "yes":
		return cap.MaxTroops
	case "", "n", "no", "0", "q":
		return 0
	default:
		if n, err := strconv.Atoi(raw); err == nil && n >= 200 {
			return min(n, cap.MaxTroops)
		}
		return 0
	}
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
	if ev.PlayerSide == "defender" && !ev.IsMeetingEngagement {
		c.printAway()
	}
	if sick := ev.SickWords(); sick != "" {
		c.println(" " + sick)
	}
	if camp.SickThisYear > 0 && camp.AttackerID == p.ID {
		c.printf("  Sickness in the camp had already killed %s of our soldiers.\n", game.FormatComma(camp.SickThisYear))
	}
	c.printf("  You are currently in %s. If you ride/sail out to visit the battlefield:\n"+
		"    - You will MISS decision-making for Round 1 (Gen. %s directs Round 1).\n"+
		"    - You will take personal tactical command from Round 2 onward!\n", p.Capital, p.General.Name)
	if camp.DistanceYears >= 2 && ev.PlayerSide == "attacker" {
		c.println(c.Style.Gold(fmt.Sprintf(
			"    - Warning: This front is a year's march away. Visiting means %s will run %s next spring while you travel home!",
			p.Deputy.Titled(), p.Capital,
		)))
	}
	return strings.ToLower(c.Ask("Ride out to visit the battlefield? (y/n): ")) == "y"
}

func (c *CLI) PromptPostVisitStay(camp *game.Campaign) bool {
	if c.World != nil && camp != nil {
		p := c.World.Nations[c.World.PlayerID]
		if dfn := c.World.Nations[camp.DefenderID]; dfn != nil && p != nil {
			c.printf("  The season's fighting against %s is over. You may winter in camp with the army (leaving %s to govern %s), or ride home.\n",
				dfn.ShortName, p.Deputy.Titled(), p.Capital)
		}
	}
	return strings.ToLower(c.Ask("Stay in the field with the army into next season? (y = stay / n = begin journey home): ")) == "y"
}

func (c *CLI) PromptBattleTactic(me, enemy game.BattleSideState, terrain string, roundNum int, prevReports []game.BattleRoundReport) string {
	c.hr("-", 78)
	if len(prevReports) > 0 {
		c.println(c.Style.Dim("  Previous: " + prevReports[len(prevReports)-1].Narrative))
	}
	myExtra := ""
	if me.FastCavalry > 0 {
		myExtra += fmt.Sprintf(" | Cav %s", game.FormatComma(me.FastCavalry))
	}
	if me.Chariots > 0 {
		myExtra += fmt.Sprintf(" | Chariots %d", me.Chariots)
	}
	if me.Cohesion > 0 && me.Cohesion < 85.0 {
		myExtra += fmt.Sprintf(" | Cohesion %.0f", me.Cohesion)
	}
	if me.Fatigue >= 25.0 {
		myExtra += fmt.Sprintf(" | Fatigue %.0f", me.Fatigue)
	}
	if me.Fleet > 0 {
		myExtra += fmt.Sprintf(" | Ships %d", me.Fleet)
	}
	if me.Fortifications > 0 {
		myExtra += fmt.Sprintf(" | Forts %.0f", me.Fortifications)
	}
	foeExtra := ""
	if enemy.FastCavalry > 0 {
		foeExtra += fmt.Sprintf(" | Cav %s", game.FormatComma(enemy.FastCavalry))
	}
	if enemy.Chariots > 0 {
		foeExtra += fmt.Sprintf(" | Chariots %d", enemy.Chariots)
	}
	if enemy.Cohesion > 0 && enemy.Cohesion < 85.0 {
		foeExtra += fmt.Sprintf(" | Cohesion %.0f", enemy.Cohesion)
	}
	if enemy.Fatigue >= 25.0 {
		foeExtra += fmt.Sprintf(" | Fatigue %.0f", enemy.Fatigue)
	}
	if enemy.Fleet > 0 {
		foeExtra += fmt.Sprintf(" | Ships %d", enemy.Fleet)
	}
	if enemy.Fortifications > 0 {
		foeExtra += fmt.Sprintf(" | Forts %.0f", enemy.Fortifications)
	}
	weatherHdr := ""
	if me.Weather != "" && me.Weather != "Normal" {
		weatherHdr = fmt.Sprintf(", Weather: %s", me.Weather)
	}
	myTroopTxt := game.FormatComma(me.Troops) + " troops"
	if me.MilitiaTroops > 0 {
		myTroopTxt = fmt.Sprintf("%s troops (%s reg + %s militia)", game.FormatComma(me.Troops), game.FormatComma(me.RegularTroops), game.FormatComma(me.MilitiaTroops))
	}
	foeTroopTxt := game.FormatComma(enemy.Troops) + " troops"
	if enemy.MilitiaTroops > 0 {
		foeTroopTxt = fmt.Sprintf("%s troops (%s reg + %s militia)", game.FormatComma(enemy.Troops), game.FormatComma(enemy.RegularTroops), game.FormatComma(enemy.MilitiaTroops))
	}
	c.printf("  %s (Terrain: %s%s)\n  YOUR HOST (%s):  %s | Train %.0f | Morale %.0f%s | Doctrine: %s\n  FOE HOST  (%s): %s | Train %.0f | Morale %.0f%s | Doctrine: %s\n",
		c.Style.Gold(fmt.Sprintf("BATTLE COMMAND — ROUND %d", roundNum)), strings.ToUpper(terrain), weatherHdr,
		me.Name, myTroopTxt, me.Training, me.Morale, myExtra, game.Doctrines[me.DoctrineID].ID,
		enemy.Name, foeTroopTxt, enemy.Training, enemy.Morale, foeExtra, game.Doctrines[enemy.DoctrineID].ID)

	for _, side := range []game.BattleSideState{me, enemy} {
		if side.Sick > 0 {
			c.printf("  Another %s of %s's soldiers lie sick and miss this round.\n", game.FormatComma(side.Sick), side.Name)
		}
	}
	if me.Fortifications > 0 || me.MilitiaTroops > 0 { // walls or militia: a fight for the homeland
		c.printAway()
	}
	if me.IsMilitiaForce() {
		c.println(c.Style.Gold("  [Militia-led host: skilled formations (Heavy Line, Shield Wall/Entrench, Flanking, Feigned Retreat) are unavailable.]"))
	}

	tacKeys := game.AllowedTacticsForSide(me)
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
			return tacKeys[0]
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

func (c *CLI) printYearSummary(s game.YearSummary, story *chronicle.Story) {
	c.hr("=", 78)
	c.println(c.Style.Gold(fmt.Sprintf("  CHRONICLE OF YEAR %d — CONSEQUENCES", s.Year)))
	c.println("  " + c.Style.Bold(story.Headline))
	c.hr("-", 78)
	c.println("  How the realm changed this year:")
	for _, d := range story.Deltas {
		c.println(c.toned(d.Tone, fmt.Sprintf("   * %s: %s to %s", d.Label, d.Before, d.After)))
	}
	if s.ClimateAnnouncement != "" {
		c.println(c.Style.Cyan("  CLIMATE: " + s.ClimateAnnouncement))
	}
	var preBattleNotes, postBattleNotes []string
	for _, line := range s.PlayerNotes {
		if strings.Contains(line, "dispatched ") || strings.Contains(line, "WAR DECLARED") ||
			strings.Contains(line, "SURPRISE ATTACK") || strings.Contains(line, "ALLIANCE HONORED") ||
			strings.Contains(line, "ALLIANCE BROKEN") || strings.Contains(line, "ALLIANCE UNDERMINED") ||
			strings.Contains(line, "PASSAGE GRANTED") || strings.Contains(line, "PASSAGE DENIED") ||
			strings.Contains(line, "PASSAGE BLOCKED") || strings.Contains(line, "PASSAGE FORCED") ||
			strings.Contains(line, "secured passage") {
			preBattleNotes = append(preBattleNotes, line)
		} else {
			postBattleNotes = append(postBattleNotes, line)
		}
	}
	if len(preBattleNotes) > 0 {
		c.println("\n  " + c.Style.Bold("WAR & MARCH DISPATCHES:"))
		for _, line := range preBattleNotes {
			if strings.Contains(line, "WAR DECLARED") || strings.Contains(line, "SURPRISE ATTACK") || strings.Contains(line, "PASSAGE FORCED") || strings.Contains(line, "ALLIANCE BROKEN") {
				c.printf("   * %s\n", c.Style.Red(line))
			} else if strings.Contains(line, "ALLIANCE HONORED") || strings.Contains(line, "PASSAGE BLOCKED") {
				c.printf("   * %s\n", c.Style.Green(line))
			} else {
				c.printf("   * %s\n", line)
			}
		}
	}
	for _, br := range s.BattleResults {
		if c.World.PlayerID == br.AttackerID || c.World.PlayerID == br.DefenderID {
			atkName := c.World.Nations[br.AttackerID].ShortName
			defName := c.World.Nations[br.DefenderID].ShortName
			var bTitle string
			if br.IsMeetingEngagement {
				foeName := defName
				if br.DefenderID == c.World.PlayerID {
					foeName = atkName
				}
				bTitle = fmt.Sprintf("BATTLE REPORT — MEETING ENGAGEMENT VS %s (%s)", strings.ToUpper(foeName), strings.ToUpper(br.Terrain))
			} else if br.AttackerID == c.World.PlayerID {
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
			if pic, ok := art.OfResult(c.World, br); ok {
				c.describe(pic)
			}
		}
	}
	if len(s.BattleNotes) > 0 {
		c.println("\n  " + c.Style.Bold("CAMPAIGN OUTCOMES:"))
		for _, line := range s.BattleNotes {
			if strings.Contains(line, "TEMPLE RAIDED!") {
				c.printf("   * %s\n", c.Style.Gold(line))
			} else {
				c.printf("   * %s\n", line)
			}
		}
	}
	if len(postBattleNotes) > 0 {
		c.println("\n  " + c.Style.Bold("REALM DEVELOPMENTS:"))
		redKeys := []string{"CRISIS", "SEVERE DECLINE", "CATABOLIC", "FAMINE", "PLAGUE", "SICKNESS", "UPRISING", "EMPTY", "RELIGIOUS DISCORD", "CAPTIVE PRIESTS", "MUTINY", "PALACE COUP", "VETERAN LAND CRISIS", "GENERAL FALLEN", "SHORTAGE IN CAMP", "NAVAL BLOCKADE", "FIFTH COLUMN"}
		goldKeys := []string{"PRIESTHOOD APPEAL", "SACRED MANDATE", "Priest-scholar friction"}
		for _, line := range postBattleNotes {
			styled := line
			isStyled := false
			for _, k := range redKeys {
				if strings.Contains(line, k) {
					styled = c.Style.Red(line)
					isStyled = true
					break
				}
			}
			if !isStyled {
				for _, k := range goldKeys {
					if strings.Contains(line, k) {
						styled = c.Style.Gold(line)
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
		for _, line := range s.WorldNews {
			c.println(c.Style.Dim("   - " + line))
		}
	}
	c.hr("=", 78)
	c.pause("")
}

func (c *CLI) showLedger(w *game.WorldState, p *game.Nation) {
	g := p.Greer
	g.SyncWorks(p.ID)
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
	tradeStr := fmt.Sprintf("%+.1fk", gb.TradeInflow)
	needStr := fmt.Sprintf("-%.1fk", gb.TotalNeed)
	netLedgerStr := fmt.Sprintf("%+.1fk/yr", displayGrainEstNet)
	warHitStr := "0%"
	if math.Round(gb.WarDisruptionPct) >= 1 {
		warHitStr = fmt.Sprintf("-%.0f%%", math.Round(gb.WarDisruptionPct))
	}
	prisConsStr := ""
	if gb.PrisonerNeed >= 0.05 {
		prisConsStr = fmt.Sprintf(" | Prisoners -%.1fk", gb.PrisonerNeed)
	}
	heldMilL, heldCivL := p.HeldPrisonerCounts()
	pCoinL, pGrainL := p.PrisonerUpkeep()
	forSlavesL, restiveL, eligSlavesL := p.ForeignSlaveCounts()
	provMilL := p.EstimateMilitiaCapability("conquer_border")
	capMilL := p.EstimateMilitiaCapability("besiege_capital")
	provSpecs := w.ProvincesSpecControlledBy(p.ID)
	provLabels := make([]string, 0, len(provSpecs))
	for _, ps := range provSpecs {
		provLabels = append(provLabels, fmt.Sprintf("%s (%s)", ps.Name, game.ProvinceKindLabel(ps.Kind)))
	}
	c.printf("  Provinces Held (%d): %s\n", p.Provinces, strings.Join(provLabels, ", "))
	c.printf(
		"  Ecological Base:\n"+
			"    Soil Fertility: %5.1f/120  (regenerates slowly; eroded by large estates & overpopulation)\n"+
			"    Forests/Timber: %5.1f/120  (drained by shipbuilding, cities & capital expansion)\n"+
			"    Mine Reserves:  %5.1f/120  (non-renewable ore seams; lower reserves raise extraction cost)\n"+
			"    Virgin Land:    %5.1f/100  (frontier topsoil buffer; helps soil recover)\n"+
			"  Food & Grain Balance (Est. Annual at Normal Weather):\n"+
			"    Domestic Harvest:   %7s  (farmers + slaves, Soil %.0f, Agronomy Lv.%d, War hit %s)\n"+
			"    Trade & Sea Food:   %7s  (Trade Pacts %+.1fk [%+.0f coin] + Fisheries +%.1fk)\n"+
			"    Consumption:        %7s  (Population -%.1fk | Army Rations -%.1fk%s)\n"+
			"    Estimated Net:      %10s  (Granaries: %.0f/%.0fk; %d dedicated storehouses)\n"+
			"  Civic Infrastructure & Maintenance:\n"+
			"    Active Capital:         %6.1f  | Ruined / Neglected: %6.1f\n"+
			"    Public Works Networks:  Roads %.1f | Canals %.1f | Aqueducts %.1f (%.0f%% urban water) | Harbors %.1f | Focus: %s\n"+
			"    Est. Production:        %6.1f  (Agrarian %.1f | Craft %.1f | Capital %.1f | Trade %.1f; Stab x%.2f)\n"+
			"    Est. Maintenance:       %6.1f  (Base Cap %.1f | Complexity Drag %.1f | Pop Strain %.1f | Military %.1f; Depletion +%.0f%%)\n"+
			"    Last Year Actual:       Output %5.1f vs Maint %5.1f (%+5.1f) | Crisis Streak: %d | Decline Stage: %d\n"+
			"  Demographics, Military Service & Social Structure:\n"+
			"    Smallholders: %s | Urban Free: %s | Slaves: %s (%.1f%%; Foreign Slaves: %.1fk, Restive: %.1fk, Elig. Free: %.1fk)\n"+
			"    Last Year Vital Stats:  Births +%.1fk | Deaths -%.1fk | Assimilation Unrest: %.1f\n"+
			"    Military Service:       %s (%s short-term, %s career | Avg %.1f yrs, Vet +%.0f%% | Sustainable ~%s)%s\n"+
			"    Home Militia Capacity:  Province max %s / Capital max %s (%.0f%% pop cap | Train %.0f, Eff %.0f%% | Active: %s)\n"+
			"    Last Year Mustering:    %s short-term mustered out | %s career veterans retired\n"+
			"    Held Prisoner Camps:    %s soldiers & %.1fk civ (Upkeep %.0f %s & %.1fk grain/yr; Policy: %s)\n"+
			"    Religion & Temples:     %s (%s) | Inf %.0f, Sat %.0f | Temples %.0f, Wealth %.0f (+%.1f/yr offerings)\n"+
			"    Large-Estate Land Share: %.1f%% | Economy Monetized: %.1f%% | Coin Purity: %.0f%%\n\n",
		g.SoilFertility, g.Forests, g.MineReserves, g.VirginLand,
		harvestStr, g.SoilFertility, p.Tech.Agronomy, warHitStr,
		tradeStr, gb.TradePactsGrain, gb.TradePactsCoin, gb.Fisheries,
		needStr, gb.PopNeed, gb.ArmyNeed, prisConsStr,
		netLedgerStr, p.GrainStores, p.GranaryCapacity(), p.Granaries,
		g.Capital, g.Waste,
		g.Roads, g.Canals, g.Aqueducts, game.AqueductCoverage(p)*100, g.Harbors, p.Policy.WorksFocus,
		greerBD.Production, greerBD.OutAgrarian, greerBD.OutCraft, greerBD.OutCapital, greerBD.OutTrade, greerBD.StabMult,
		greerBD.Maintenance, greerBD.MaintBase, greerBD.MaintComplexity, greerBD.MaintPopStrain, greerBD.MaintMilitary, greerBD.DepletionOverheadPct,
		g.LastProduction, g.LastMaintenance, displayLedgerSurplus, g.CrisisStreak, g.CollapseStage,
		game.FormatPopK(p.Smallholders), game.FormatPopK(p.UrbanFree), game.FormatPopK(p.Slaves), p.SlaveRatio()*100, forSlavesL, restiveL, eligSlavesL,
		p.LastBirthsK, p.LastDeathsK, p.AssimilationUnrest,
		p.ServiceTerm, game.FormatComma(p.ShortTermTroopCount()), game.FormatComma(p.CareerTroopCount()),
		p.AverageServiceYears(), p.VeteranCombatBonus()*100, game.FormatComma(p.SustainableTroops(w)),
		func() string {
			var parts []string
			if p.FastCavalry > 0 {
				parts = append(parts, fmt.Sprintf("%s cav", game.FormatComma(p.FastCavalry)))
			}
			if p.Chariots > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", p.Chariots, game.Pluralize(p.Chariots, "chariot", "chariots")))
			}
			if len(parts) == 0 {
				return ""
			}
			return " | Mounted: " + strings.Join(parts, ", ")
		}(),
		game.FormatComma(provMilL.MaxTroops), game.FormatComma(capMilL.MaxTroops), provMilL.MaxPopFraction*100, provMilL.Training, provMilL.Effectiveness*100, game.FormatComma(p.MilitiaTroops),
		game.FormatComma(p.LastShortTermMustered), game.FormatComma(p.LastCareerRetired),
		game.FormatComma(heldMilL), heldCivL, pCoinL, p.CurrencyName, pGrainL, p.Policy.CaptivePolicy,
		p.Religion.PriesthoodName, p.Religion.FormatFaithSummary(), p.Religion.PriesthoodInfluence, p.Religion.PriesthoodSatisfaction, p.Religion.TempleNetwork, p.Religion.TempleWealth, p.Religion.LastPopularOfferings,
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
		pp := w.GetCapturedPriests(p.ID, otherID)
		tp := w.GetCapturedPriests(otherID, p.ID)
		if (pm+tm+pp+tp) > 0 || (pc+tc) > 0.01 {
			pExtra, tExtra := "", ""
			if pp > 0 || tp > 0 {
				pExtra = fmt.Sprintf(" & %d %s", pp, game.Pluralize(pp, "priest", "priests"))
				tExtra = fmt.Sprintf(" & %d %s", tp, game.Pluralize(tp, "priest", "priests"))
			}
			prisonerLines = append(prisonerLines, fmt.Sprintf(
				"    %-13s: You hold %s soldiers, %.1fk civ%s | They hold %s soldiers, %.1fk civ%s",
				other.ShortName, game.FormatComma(pm), pc, pExtra, game.FormatComma(tm), tc, tExtra,
			))
		}
	}
	if len(prisonerLines) > 0 {
		c.println("  War Captives (Prisoners & Enslaved):\n" + strings.Join(prisonerLines, "\n"))
	}
	c.println("  Recent Historical Chronicle:")
	start := max(0, len(w.Chronicle)-8)
	for _, entry := range w.Chronicle[start:] {
		c.printf("    • %s\n", entry)
	}
	c.hr("-", 78)
	c.pause("")
}

// showChronicle reads out the whole chronicle, oldest entry first, so that the latest ends the page.
func (c *CLI) showChronicle(w *game.WorldState) {
	c.hr("=", 78)
	c.println(c.Style.Gold(fmt.Sprintf("  THE CHRONICLE OF %s", strings.ToUpper(w.Nations[w.PlayerID].ShortName))))
	c.hr("-", 78)
	entries := chronicle.CleanEntries(w.Chronicle)
	if len(entries) == 0 {
		c.println(c.Style.Dim("  Nothing is yet inscribed; the chronicle receives its first entry when Year 1 closes."))
	}
	for _, entry := range entries {
		c.println("  " + entry)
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

func (c *CLI) saveMenu(w *game.WorldState) bool {
	defaultName := fmt.Sprintf("%s_yr%d.json", w.PlayerID, w.Year)
	fname := c.Ask(fmt.Sprintf("Save filename (Enter for %s; an existing save of that name is replaced): ", defaultName))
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
		return false
	}
	c.println(c.Style.Green(fmt.Sprintf("Saved chronicle to %s", path)))
	return true
}

func (c *CLI) loadMenu() bool {
	_ = os.MkdirAll(c.SaveDir, 0o755)
	entries, err := os.ReadDir(c.SaveDir)
	if err != nil {
		c.println(c.Style.Red(fmt.Sprintf("No saved games found in %s.", c.SaveDir)))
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
		c.println(c.Style.Red(fmt.Sprintf("No saved games found in %s.", c.SaveDir)))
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

// printEndgameChronicle writes the closing page: the verdict, the realm then and now, and what the
// chronicle remembers.
func (c *CLI) printEndgameChronicle(w *game.WorldState) {
	p := w.Nations[w.PlayerID]
	ep := chronicle.BuildEpitaph(w, p)
	c.hr("=", 78)
	c.println(c.Style.Gold(fmt.Sprintf("  THE CHRONICLE CONCLUDES — YEAR %d", ep.Year)))
	c.println("  " + c.Style.Bold(ep.Title))
	c.hr("-", 78)
	c.println("  " + ep.Verdict)
	c.println("\n  At your accession and at the close:")
	for _, r := range ep.Rows {
		c.printf("   * %s: %s then, %s now\n", r.Label, r.Then, r.Now)
	}
	if len(ep.Moments) > 0 {
		c.println("\n  What the chronicle remembers:")
		for _, m := range ep.Moments {
			c.println("   * " + m)
		}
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
