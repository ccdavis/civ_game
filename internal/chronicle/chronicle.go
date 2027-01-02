// Package chronicle turns the engine's flat log lines into the things the game tells as a story: the
// steward's spring briefing, the year-end chronicle, and the closing epitaph. The terminal and the
// browser both tell it from here, so that they say the same things.
package chronicle

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"kalyria/internal/game"
)

// BriefItem is one line of the steward's spring briefing: something that needs the ruler,
// its tone (bad, warn, good or empty) and the council door that deals with it.
type BriefItem struct {
	Tone string `json:"tone"`
	Text string `json:"text"`
	Door string `json:"door"`           // steward, scholars, marshal, envoys, temple or empty
	Page string `json:"page,omitempty"` // the page behind that door, when one deals with just this
}

// StoryLine is one plain sentence of the year-end chronicle.
type StoryLine struct {
	Tone string `json:"tone"`
	Text string `json:"text"`
}

// Delta is one before/after line of the year-end chronicle.
type Delta struct {
	Label  string `json:"label"`
	Before string `json:"before"`
	After  string `json:"after"`
	Tone   string `json:"tone"`
}

// BattleStory is a short account of one of the player's battles, with the blow-by-blow kept aside.
type BattleStory struct {
	Title   string   `json:"title"`
	Outcome string   `json:"outcome"` // won, lost, draw
	Text    string   `json:"text"`
	Details []string `json:"details,omitempty"`
	// Chart is absent from battles recorded before there were charts.
	Chart *BattleChart `json:"chart,omitempty"`
}

// Story is the year-end chronicle told as a story rather than a log.
type Story struct {
	Headline      string         `json:"headline"`
	Climate       string         `json:"climate,omitempty"`
	Announcements []Announcement `json:"announcements,omitempty"`
	Deltas        []Delta        `json:"deltas,omitempty"`
	Deputy        []string       `json:"deputy,omitempty"`
	Battles       []BattleStory  `json:"battles,omitempty"`
	Realm         []StoryLine    `json:"realm,omitempty"`
	Minor         []string       `json:"minor,omitempty"`
	World         []StoryLine    `json:"world,omitempty"`
	WorldMore     []string       `json:"world_more,omitempty"`
}

// EpitaphRow compares one measure of the realm at accession and at the end.
type EpitaphRow struct {
	Label string `json:"label"`
	Then  string `json:"then"`
	Now   string `json:"now"`
}

// Epitaph is the closing page of a chronicle.
type Epitaph struct {
	Year    int          `json:"year"`
	Title   string       `json:"title"`
	Verdict string       `json:"verdict"`
	Rows    []EpitaphRow `json:"rows"`
	Moments []string     `json:"moments,omitempty"`
}

// ---------------------------------------------------------------------------
// Text cleanup
// ---------------------------------------------------------------------------

var (
	reNationTag   = regexp.MustCompile(`^\[[^\]]+\]\s*`)
	reShoutPrefix = regexp.MustCompile(`^(?:[A-Z][A-Z'’&-]*)(?: [A-Z&][A-Z'’&-]*)*[!:]\s*`)
	reShoutRun    = regexp.MustCompile(`\b[A-Z]{3,}(?:[ '-][A-Z]{2,})*\b`)
	reStatParen   = regexp.MustCompile(`\s*\((?:[-+−]|added )\d[^()]*\)`)
	reMenuRef     = regexp.MustCompile(`\s*\[\d+\]\s*`)
	reSkillParen  = regexp.MustCompile(`\s*\([^()]*Skill \d+/10\)`)
	reYearPrefix  = regexp.MustCompile(`^Year (\d+): `)
)

var menuRefReplacer = strings.NewReplacer(
	"Ransom or exchange them in [4] Diplomacy.", "Your envoys can ransom or exchange them.",
	"— respond in [8] Religion & Temples.", "— they await your answer at the temple.",
	"respond in [8] Religion & Temples", "answer them at the temple",
	"in [4] Diplomacy", "through your envoys",
	"in [8] Religion & Temples", "at the temple",
)

// ScrubMenuRefs removes terminal-menu numbers ("[4] Diplomacy") that the engine writes for the CLI.
func ScrubMenuRefs(s string) string {
	s = menuRefReplacer.Replace(s)
	return reMenuRef.ReplaceAllString(s, " ")
}

func titleCaseRun(run string) string {
	words := strings.FieldsFunc(run, func(r rune) bool { return r == ' ' })
	for i, w := range words {
		lw := strings.ToLower(w)
		if i > 0 && (lw == "for" || lw == "of" || lw == "the" || lw == "and" || lw == "with") {
			words[i] = lw
			continue
		}
		parts := strings.Split(lw, "-")
		for j, part := range parts {
			if part != "" {
				parts[j] = strings.ToUpper(part[:1]) + part[1:]
			}
		}
		words[i] = strings.Join(parts, "-")
	}
	return strings.Join(words, " ")
}

// CleanNote rewrites one engine log line as a plain sentence: no realm tag, no shouted prefix,
// no bracketed stat changes, no terminal menu numbers.
func CleanNote(line string) string {
	s := strings.TrimSpace(line)
	s = ScrubMenuRefs(s)
	s = reNationTag.ReplaceAllString(s, "")
	if m := reShoutPrefix.FindString(s); m != "" && len(strings.TrimSpace(s[len(m):])) > 0 {
		s = s[len(m):]
	}
	s = reShoutRun.ReplaceAllStringFunc(s, titleCaseRun)
	s = reStatParen.ReplaceAllString(s, "")
	s = reSkillParen.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, " !", "!")
	s = strings.ReplaceAll(s, " .", ".")
	s = strings.TrimSpace(s)
	if s != "" {
		s = strings.ToUpper(s[:1]) + s[1:]
	}
	return s
}

// firstPerson retells a line about the player's realm from the throne's point of view.
func firstPerson(s, short string) string {
	s = strings.NewReplacer(
		short+"'s ", "our ",
		" from "+short, " from us",
		" against "+short, " against us",
	).Replace(s)
	if s != "" {
		s = strings.ToUpper(s[:1]) + s[1:]
	}
	return s
}

func CleanEntries(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if m := reYearPrefix.FindString(l); m != "" {
			body := CleanNote(l[len(m):])
			if tag := reNationTag.FindString(l[len(m):]); tag != "" {
				if plain, ok := plainDecline(l, strings.Trim(strings.TrimSpace(tag), "[]")); ok {
					body = plain
				}
			} else if plain, ok := plainDecline(l, ""); ok {
				body = plain
			}
			out = append(out, m+body)
		} else {
			out = append(out, CleanNote(l))
		}
	}
	return out
}

// plainDecline retells the engine's maintenance-crisis lines without their arithmetic.
// who is a realm's name, or empty for the player's own realm.
func plainDecline(raw, who string) (string, bool) {
	switch {
	case strings.Contains(raw, "SEVERE DECLINE"):
		if who == "" {
			return "The realm can no longer maintain all that it has built; roads, canals, and public halls are falling into ruin.", true
		}
		return who + " has entered a steep decline; unable to maintain all it has built, it watches its public works fall into ruin.", true
	case strings.Contains(raw, "MAINTENANCE CRISIS"):
		if who == "" {
			return "Upkeep exceeded the realm's output this year, leaving roads and canals to crumble unrepaired.", true
		}
		return who + " could not meet its yearly upkeep, leaving part of its public works to crumble into ruin.", true
	}
	return "", false
}

// CleanLines cleans each line and drops list dashes.
func CleanLines(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if c := strings.TrimPrefix(CleanNote(l), "- "); c != "" {
			out = append(out, c)
		}
	}
	return out
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// ---------------------------------------------------------------------------
// Spring briefing
// ---------------------------------------------------------------------------

func ObjectivePhrase(obj string) string {
	switch obj {
	case "raid":
		return "to raid our borderlands"
	case "conquer_border":
		return "to seize a border province"
	case "besiege_capital":
		return "to besiege the capital"
	case "naval_raid":
		return "to raid our coast"
	}
	return "against us"
}

// Briefing lists what needs the ruler this spring, most consequential first.
func Briefing(w *game.WorldState, p *game.Nation) []BriefItem {
	var out []BriefItem
	add := func(tone, door, format string, args ...any) {
		out = append(out, BriefItem{Tone: tone, Door: door, Text: fmt.Sprintf(format, args...)})
	}

	deployed := 0
	var incoming, mine []*game.Campaign
	for _, cp := range w.Campaigns {
		if cp.AttackerID == p.ID {
			deployed += cp.TroopsCommitted
			mine = append(mine, cp)
		}
		if cp.DefenderID == p.ID {
			incoming = append(incoming, cp)
		}
	}
	home := w.HomeTroops(p.ID)

	// 1. Armies marching on us.
	for _, cp := range incoming {
		atk := w.Nations[cp.AttackerID]
		guard := fmt.Sprintf("We have %s soldiers at home.", game.FormatComma(home))
		if home == 0 {
			guard = "We have no soldiers at home."
		}
		add("bad", "marshal", "%s marches upon us with %s men %s. %s",
			atk.ShortName, game.FormatComma(cp.TroopsCommitted), ObjectivePhrase(cp.Objective), guard)
	}

	// 1b. Nothing left to lose but the capital.
	if p.Provinces <= 1 {
		tone := "warn"
		if len(incoming) > 0 || len(w.EnemiesOf(p.ID)) > 0 {
			tone = "bad"
		}
		add(tone, "marshal", "We hold nothing but %s; should the city fall, the realm perishes with it.", p.Capital)
	}

	// 2. Wars.
	var enemies []string
	for _, e := range w.EnemiesOf(p.ID) {
		if w.Nations[e].Alive {
			enemies = append(enemies, w.Nations[e].ShortName)
		}
	}
	if len(enemies) > 0 {
		switch {
		case p.StandingTroops == 0:
			add("bad", "marshal", "We are at war with %s, yet have no army in the field.", joinNames(enemies))
		case home < 1500 && len(incoming) == 0 && len(mine) == 0:
			add("bad", "marshal", "We are at war with %s, yet muster only %s soldiers at home.", joinNames(enemies), game.FormatComma(home))
		case len(incoming) == 0:
			add("warn", "envoys", "We remain at war with %s.", joinNames(enemies))
		}
	}

	// 2b. Naval blockade & starving armies in the field.
	if sev, bID := game.NavalBlockadeSeverity(p, w); sev >= 0.18 && w.Nations[bID] != nil {
		tone := "warn"
		if sev >= 0.40 || p.IsIsland {
			tone = "bad"
		}
		add(tone, "marshal", "Warships of %s are blockading our ports, cutting off sea trade, fisheries, and grain imports.", w.Nations[bID].ShortName)
	}
	for _, cp := range mine {
		if cp.SupplyLevel > 0 && cp.SupplyLevel < 60.0 {
			dfn := w.Nations[cp.DefenderID]
			tone := "warn"
			text := fmt.Sprintf("Our army under %s against %s is running short of supplies in the field.", cp.GeneralName, dfn.ShortName)
			if cp.SupplyLevel < 38.0 {
				tone = "bad"
				text = fmt.Sprintf("Our army under %s against %s is starving in the field; soldiers are deserting unless supply lines are secured or it forages the countryside.", cp.GeneralName, dfn.ShortName)
			}
			out = append(out, BriefItem{Tone: tone, Door: "marshal", Page: "field", Text: text})
		}
	}

	// 3. Food.
	gb := game.EstimateGrainBalance(p, w, 1.0, -1.0)
	switch {
	case p.GrainStores < 1 && gb.Net < 0:
		add("bad", "steward", "The public granaries stand empty and the coming harvest cannot feed the people; famine is certain unless grain is bought.")
	case gb.Net < 0 && p.GrainStores+gb.Net < 0:
		add("bad", "steward", "The coming harvest will fall short of our needs, and the granaries hold too little to cover the dearth; buy grain before winter or hunger will follow.")
	case gb.Net < 0:
		add("warn", "steward", "Our people consume more grain than our fields yield, though the granaries hold enough to see us through this year.")
	}

	// 4. Coin.
	switch {
	case p.Treasury <= 0:
		add("bad", "steward", "The treasury stands empty.")
	case p.LastCoinNet < 0 && p.Treasury+p.LastCoinNet*2 < 0:
		add("warn", "steward", "Outlay exceeds revenue; at this pace the treasury will be exhausted within two years.")
	}

	// 5. The long descent: upkeep against output, and what would ease it.
	works := game.ReportOnWorks(w, p)
	aboutWorks := func(tone, text string) {
		if len(works.Help) > 0 && tone != "good" {
			help, _, _ := strings.Cut(works.Help[0].Text, ".")
			text += " What would help most: " + strings.ToLower(help[:1]) + help[1:] + "."
		}
		out = append(out, BriefItem{Tone: tone, Door: "steward", Page: "works", Text: text})
	}
	stage := p.Greer.CollapseStage
	switch {
	case works.Tone == "bad" && stage >= 2:
		aboutWorks("bad", "The realm is in decline: upkeep outstrips all that we produce, leaving our roads, aqueducts, and public halls to decay.")
	case works.Tone == "bad":
		aboutWorks("bad", "Maintaining our roads and public buildings now consumes more than the realm produces; left unaddressed, such overextension marks the onset of decline.")
	case works.Tone == "warn" && (stage >= 1 || p.Greer.Capital <= p.Greer.LastCapital-0.5):
		aboutWorks("warn", "Our revenues barely suffice to keep our roads and public works in repair; a single lean harvest would leave them to decay.")
	case stage >= 2:
		aboutWorks("good", "The realm is recovering its footing; our yearly output once more covers the upkeep of our public works.")
	case works.Tone == "good" && p.Policy.CapitalStance == "retrench":
		aboutWorks("good", "Retrenchment has done its work: having relinquished our costliest obligations, we can readily maintain what remains.")
	}
	if p.UrbanFree > 350.0 && game.AqueductCoverage(p) < 0.55 {
		out = append(out, BriefItem{
			Tone: "warn",
			Door: "steward",
			Page: "works",
			Text: fmt.Sprintf("Crowded quarters in %s are outgrowing our aqueducts and sewers; without fresh waterworks, fever and pestilence threaten.", p.Capital),
		})
	} else if p.GrainStores >= p.GranaryCapacity()*0.92 && gb.Net >= 15.0 {
		out = append(out, BriefItem{
			Tone: "",
			Door: "steward",
			Page: "granary",
			Text: "Our public granaries stand nearly full; surplus grain will spoil unless we sell excess, trade with grain-hungry realms, build granaries, or shift labor away from farming by resting the fields or chartering towns and workshops.",
		})
	}

	// 6. Order.
	switch {
	case p.Stability < 25:
		add("bad", "steward", "The commons stand on the brink of revolt.")
	case p.Stability < 40:
		add("warn", "steward", "Discontent stirs among the commons.")
	}
	if p.SlaveUnrest >= 60 {
		add("bad", "steward", "Servile insurrection threatens across the estates.")
	} else if p.SlaveUnrest >= 45 {
		add("warn", "steward", "Dangerous unrest simmers among the bound laborers.")
	}

	// 7. Faith.
	if total := w.TotalCapturedPriestsOf(p.ID); total > 0 {
		var holders []string
		for _, nid := range w.OrderedNationIDs() {
			if w.GetCapturedPriests(nid, p.ID) > 0 {
				holders = append(holders, w.Nations[nid].ShortName)
			}
		}
		add("bad", "envoys", "%d of our priests languish in captivity in %s; every year they go unransomed deepens the anger of the temple.",
			total, joinNames(holders))
	}
	if req := p.Religion.PendingRequest; req != nil {
		if req.Accepted {
			add("", "temple", "We are sworn to a sacred mandate: %s (%d %s left).", req.Title, req.YearsLeft, plural(req.YearsLeft, "year", "years"))
		} else {
			add("warn", "temple", "The priesthood petitions the throne: %s. The temple awaits your answer.", req.Title)
		}
	}
	if p.Religion.PriesthoodSatisfaction < 30 {
		add("warn", "temple", "The priesthood is deeply estranged from the throne.")
	}

	// 7b. A rival's zealous faith among our own people.
	for _, nid := range w.OrderedNationIDs() {
		other := w.Nations[nid]
		if nid == p.ID || !other.Alive || w.IsAllied(p.ID, nid) {
			continue
		}
		if chance := game.FifthColumnChance(other, p); chance >= 0.15 {
			faith := game.Religions[other.Religion.StateReligionID]
			add("warn", "temple", "%.0f in every hundred of our people follow %s, the faith of %s. Should %s invade our borders, zealots within the walls may aid the enemy.",
				p.Religion.FaithShares[faith.ID]*100, game.FaithWords(faith.ID), other.ShortName, other.ShortName)
		}
	}

	// 8. Our own armies abroad.
	for _, cp := range mine {
		dfn := w.Nations[cp.DefenderID]
		if cp.MarchYearsLeft > 0 {
			add("", "marshal", "Our host of %s under %s marches toward %s; the road is long, and it will not reach the frontier before year's end.",
				game.FormatComma(cp.TroopsCommitted), cp.GeneralName, dfn.ShortName)
			continue
		}
		add("", "marshal", "Our army of %s under %s is in the field against %s.",
			game.FormatComma(cp.TroopsCommitted), cp.GeneralName, dfn.ShortName)
	}
	for _, r := range w.ReturningArmies {
		if r.NationID == p.ID {
			add("", "marshal", "%s of our soldiers are on the homeward march from %s, due back in the spring.",
				game.FormatComma(r.Troops), w.Nations[r.From].ShortName)
		}
	}
	if p.ReformTargetID != nil && p.ReformYearsLeft > 0 {
		add("", "marshal", "Reorganization of the army proceeds (%d %s remaining).", p.ReformYearsLeft, plural(p.ReformYearsLeft, "year", "years"))
	}
	if p.General.Loyalty < 38.0 {
		tone := "warn"
		if p.General.Loyalty < 24.0 {
			tone = "bad"
		}
		out = append(out, BriefItem{
			Tone: tone,
			Door: "marshal",
			Page: "officers",
			Text: fmt.Sprintf("Gen. %s grows dangerously disaffected; without honors or a change of command, the cohorts may turn mutinous.", p.General.Name),
		})
	}
	if p.Deputy.Loyalty < 38.0 {
		tone := "warn"
		if p.Deputy.Loyalty < 24.0 {
			tone = "bad"
		}
		out = append(out, BriefItem{
			Tone: tone,
			Door: "marshal",
			Page: "officers",
			Text: fmt.Sprintf("%s schemes in %s; leaving the capital unguarded invites factional intrigue.", p.Deputy.Titled(), p.Capital),
		})
	}

	if len(out) == 0 {
		add("good", "", "Peace holds across the provinces, and the public granaries are well stocked.")
	}
	return out
}

// ---------------------------------------------------------------------------
// Year-end story
// ---------------------------------------------------------------------------

// YearStart records the player's standing before a year is played out, for before/after lines.
type YearStart struct {
	Treasury  float64
	Grain     float64
	Stability float64
	Troops    int
	Stage     int
	Works     float64
	Provinces []string
	Owners    map[string]string
	Enemies   []string
	Alive     []string
}

func CaptureYearStart(w *game.WorldState, p *game.Nation) *YearStart {
	w.NormalizeProvinces()
	return &YearStart{
		Treasury:  p.Treasury,
		Grain:     p.GrainStores,
		Stability: p.Stability,
		Troops:    p.StandingTroops,
		Stage:     p.Greer.CollapseStage,
		Works:     p.Greer.Capital,
		Provinces: w.ProvincesControlledBy(p.ID),
		Owners:    provinceOwnersByName(w),
		Enemies:   slices.Clone(w.EnemiesOf(p.ID)),
		Alive:     aliveIDs(w),
	}
}

func aliveIDs(w *game.WorldState) []string {
	var out []string
	for id := range w.AliveNations() {
		out = append(out, id)
	}
	return out
}

func provinceOwnersByName(w *game.WorldState) map[string]string {
	out := make(map[string]string, len(game.KalyriaProvinces))
	for _, pr := range game.KalyriaProvinces {
		owner := pr.InitialOwner
		if o, ok := w.ProvinceOwners[pr.ID]; ok && o != "" {
			owner = o
		}
		out[pr.Name] = owner
	}
	return out
}

func TerrainPhrase(terrain string) string {
	switch terrain {
	case "plain":
		return "on the open plain"
	case "pass":
		return "in the mountain passes"
	case "hills":
		return "in the hills"
	case "river":
		return "at the river crossings"
	case "coastal":
		return "on the coast"
	case "siege":
		return "at the walls"
	}
	return "in the field"
}

func lossPhrase(lost, captured int) string {
	if lost <= 0 {
		return "no men"
	}
	s := game.FormatComma(lost) + " " + plural(lost, "man", "men")
	if captured > 0 {
		s += fmt.Sprintf(" (%s taken captive)", game.FormatComma(captured))
	}
	return s
}

func battleStory(w *game.WorldState, pid string, br game.BattleResult) BattleStory {
	playerAttacks := br.AttackerID == pid
	foeID := br.AttackerID
	myLost, myCap, foeLost, foeCap := br.DefenderLosses, br.DefenderCaptured, br.AttackerLosses, br.AttackerCaptured
	if playerAttacks {
		foeID = br.DefenderID
		myLost, myCap, foeLost, foeCap = br.AttackerLosses, br.AttackerCaptured, br.DefenderLosses, br.DefenderCaptured
	}
	foe := w.Nations[foeID].ShortName
	won := (br.WinnerSide == "attacker") == playerAttacks && br.WinnerSide != "draw"

	st := BattleStory{Chart: wholeBattle(foe, playerAttacks, br)}
	var turn string
	switch {
	case br.WinnerSide == "draw":
		st.Outcome, st.Title = "draw", "Stalemate with "+foe
		turn = "neither line would yield the ground"
	case won && playerAttacks:
		st.Outcome, st.Title = "won", "Victory over "+foe
		turn = "we carried the field"
	case won:
		st.Outcome, st.Title = "won", foe+" is thrown back"
		turn = "the invaders were driven back"
	case playerAttacks:
		st.Outcome, st.Title = "lost", "Defeat against "+foe
		turn = "our host was driven from the field"
	default:
		st.Outcome, st.Title = "lost", foe+" breaks our defence"
		turn = "our defensive line was broken"
	}
	if br.OverwhelmingVictory {
		turn += ", the vanquished ranks dissolving into rout"
	}

	opening := "Our army met " + foe
	if !playerAttacks {
		opening = "Our defenders met " + foe
	}
	if br.IsMeetingEngagement {
		opening = "Our vanguard collided with " + foe + " upon the march"
	}
	rounds := fmt.Sprintf("%d %s", br.RoundsFought, plural(br.RoundsFought, "round", "rounds"))
	st.Text = fmt.Sprintf("%s %s. After %s of fighting, %s. Our losses numbered %s; theirs, %s.",
		opening, TerrainPhrase(br.Terrain), rounds, turn, lossPhrase(myLost, myCap), lossPhrase(foeLost, foeCap))
	mySick := br.DefenderSick
	if playerAttacks {
		mySick = br.AttackerSick
	}
	if mySick > 0 {
		st.Text += fmt.Sprintf(" Camp sickness kept %s of our men out of the opening clash.", game.FormatComma(mySick))
	}
	if br.PlayerVisitedLate {
		st.Text += " You rode onto the field only after the first engagement."
	}

	if br.ModifiersSummary != "" {
		st.Details = append(st.Details, strings.TrimPrefix(br.ModifiersSummary, "Battle Factors -> "))
	}
	if br.NavalReport != "" {
		st.Details = append(st.Details, CleanNote(br.NavalReport))
	}
	for _, r := range br.RoundReports {
		st.Details = append(st.Details, r.Narrative)
	}
	return st
}

// marchingOnUs reports whether the year's notes already say that the realm named at the start of
// a "dispatched" line has an army on the march toward the player.
func marchingOnUs(notes []string, dispatchLine string) bool {
	who, _, ok := strings.Cut(dispatchLine, " dispatched ")
	if !ok {
		return false
	}
	for _, n := range notes {
		if strings.Contains(n, "from "+who+" is on the march toward us") {
			return true
		}
	}
	return false
}

func foreignBattleLine(w *game.WorldState, br game.BattleResult) string {
	atk := w.Nations[br.AttackerID].ShortName
	dfn := w.Nations[br.DefenderID].ShortName
	where := TerrainPhrase(br.Terrain)
	switch br.WinnerSide {
	case "attacker":
		return fmt.Sprintf("%s defeated %s %s.", atk, dfn, where)
	case "defender":
		return fmt.Sprintf("%s threw back an attack by %s %s.", dfn, atk, where)
	}
	return fmt.Sprintf("%s and %s fought to a bloody stalemate %s.", atk, dfn, where)
}

var bookkeepingMarkers = []string{
	"End-of-year mustering",
	"Home militia toll",
	"Home militia stood down",
	"MILITIA CALLED OUT",
	"lightly wounded and scattered",
	"foreign slaves; Slave Unrest",
	"some of the public works were let go",
	"marched back to",
}

func isBookkeeping(line string) bool {
	for _, m := range bookkeepingMarkers {
		if strings.Contains(line, m) {
			return true
		}
	}
	return false
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// rankPlayerNote scores how much a line about the player's own realm matters (1 = most) and its tone.
func rankPlayerNote(raw string, p *game.Nation) (int, string) {
	body := reNationTag.ReplaceAllString(raw, "")
	if m := reShoutPrefix.FindString(body); m != "" {
		body = body[len(m):]
	}
	playerActs := strings.HasPrefix(body, p.ShortName) || strings.HasPrefix(body, p.Name) || strings.HasPrefix(body, "You")
	sided := func(rank int) (int, string) {
		if playerActs {
			return rank, "good"
		}
		return rank, "bad"
	}
	switch {
	case strings.Contains(raw, "REALM CONQUERED"):
		if strings.Contains(raw, p.Name+" has fallen") {
			return 1, "bad"
		}
		return 1, "good"
	case containsAny(raw, "PROVINCE CONQUERED", "DECISIVE COLLAPSE"):
		return sided(1)
	case containsAny(raw, "FAMINE", "SLAVE UPRISING", "TREASURY EMPTY", "DECLINE", "MAINTENANCE CRISIS", "CONTRACTION", "MILITARY MUTINY", "PALACE COUP"):
		return 1, "bad"
	case containsAny(raw, "VETERAN LAND CRISIS", "GENERAL FALLEN"):
		return 2, "bad"
	case containsAny(raw, "CAPITAL INTRIGUE"):
		return 2, "warn"
	case containsAny(raw, "OFFICER SUCCESSION"):
		return 3, ""
	case strings.Contains(raw, "failed three times running"):
		return 2, "good"
	case strings.Contains(raw, "FIFTH COLUMN"):
		if strings.Contains(raw, "inside "+p.ShortName) {
			return 1, "bad"
		}
		return 1, "good"
	case strings.Contains(raw, "RELIGIOUS STRIFE"):
		return 2, "bad"
	case strings.HasPrefix(raw, "MISSION:"):
		return 2, "warn"
	case strings.HasPrefix(raw, "SABOTAGE:"):
		return 2, "bad"
	case strings.HasPrefix(raw, "ENVOYS:"):
		switch {
		case containsAny(raw, "swore a defensive alliance", "signed a trade pact", "brought gifts", "in ransom"):
			return 3, "good"
		}
		return 3, ""
	case strings.Contains(raw, "is on the march toward us"):
		return 2, "warn"
	case containsAny(raw, "spent the year on the march", "begun the long march home", "has come home from"):
		return 3, ""
	case strings.Contains(raw, "sued for peace") && strings.Contains(raw, "refused"):
		return 2, ""
	case containsAny(raw, "repulsed and withdrew"):
		if playerActs {
			return 2, "bad"
		}
		return 2, "good"
	case containsAny(raw, "RAID SUCCEEDED", "TEMPLE RAIDED"):
		return sided(2)
	case strings.Contains(raw, "SICKNESS IN THE CAMP"), strings.Contains(raw, "SHORTAGE IN CAMP"):
		return 2, "bad"
	case strings.Contains(raw, "NAVAL BLOCKADE"):
		if strings.Contains(raw, "Warships of "+p.ShortName) {
			return 2, "good"
		}
		return 2, "bad"
	case containsAny(raw, "WAR DECLARED", "SURPRISE ATTACK", "CAPTIVE PRIESTS", "RELIGIOUS DISCORD", "ALLIANCE BROKEN", "ALLIANCE SHATTERED", "EXPOSED", "BLOW-BACK", "RETALIATION"):
		return 2, "bad"
	case containsAny(raw, "PEACE", "ALLIANCE HONORED", "ALLIANCE FORGED", "LIBERATED", "RANSOMED", "FULFILLED", "RELIGIOUS REVIVAL"):
		return 2, "good"
	case containsAny(raw, "plague", "Plague", "PLAGUE", "EARTHQUAKE", "pestilence", "locust", "Locust"):
		return 2, "bad"
	case containsAny(raw, "BREAKTHROUGH", "REFORM COMPLETE", "discovered", "FLOOD"):
		return 3, "good"
	case containsAny(raw, "PRIESTHOOD APPEAL", "request unanswered", "Priesthood request"):
		return 3, "warn"
	case containsAny(raw, "drought", "Drought", "frost", "gales", "squalls", "crop failure", "debase", "restiveness", "protested"):
		return 3, "warn"
	case containsAny(raw, "continues into the next season"):
		return 3, ""
	case strings.Contains(raw, " dispatched ") && strings.Contains(raw, "against "+p.ShortName):
		return 4, "warn"
	}
	return 4, ""
}

func rankWorldNote(raw string) int {
	switch {
	case containsAny(raw, "REALM CONQUERED", "fractured"):
		return 0
	case containsAny(raw, "PROVINCE CONQUERED", "collapsed", "COLLAPSE", "fallen", "VICTOR'S PEACE"):
		return 1
	case containsAny(raw, "WAR DECLARED", "ALLIANCE HONORED", "PEACE", "ALLIANCE SHATTERED", "ALLIANCE BROKEN", "SURPRISE ATTACK", "TRIBUTARY DEFIANCE"):
		return 2
	case containsAny(raw, "DECLINE", "CRISIS", "FAMINE", "plague", "Plague", "PLAGUE", "EARTHQUAKE", "UPRISING", "FLOOD", "MILITARY MUTINY", "PALACE COUP", "GENERAL FALLEN"):
		return 3
	case containsAny(raw, "FIFTH COLUMN", "RELIGIOUS STRIFE", "SICKNESS IN THE CAMP", "SHORTAGE IN CAMP", "NAVAL BLOCKADE"):
		return 3
	case containsAny(raw, "ALLIANCE FORGED", "failed three times running", "SABOTAGE:", "MISSION:"):
		return 5
	case strings.Contains(raw, "sent envoys with gifts"):
		return 7
	case containsAny(raw, " dispatched ", "secured passage", "PASSAGE"):
		return 8
	}
	return 6
}

type rankedLine struct {
	rank  int
	order int
	line  StoryLine
}

func fmtK(v float64) string {
	if v >= 999.5 {
		return fmt.Sprintf("%.2fM", v/1000.0)
	}
	return fmt.Sprintf("%.0fk", v)
}

func deltaTone(before, after float64, slack float64) string {
	switch {
	case after > before+slack:
		return "good"
	case after < before-slack:
		return "bad"
	}
	return ""
}

func buildDeltas(ys *YearStart, w *game.WorldState, p *game.Nation) []Delta {
	if ys == nil {
		return nil
	}
	ds := []Delta{
		{Label: "Treasury", Before: game.FormatComma(int(ys.Treasury)), After: game.FormatComma(int(p.Treasury)), Tone: deltaTone(ys.Treasury, p.Treasury, 5)},
		{Label: "Granaries", Before: fmtK(ys.Grain), After: fmtK(p.GrainStores), Tone: deltaTone(ys.Grain, p.GrainStores, 5)},
		{Label: "Army", Before: game.FormatComma(ys.Troops), After: game.FormatComma(p.StandingTroops), Tone: deltaTone(float64(ys.Troops), float64(p.StandingTroops), 250)},
		{Label: "Order", Before: fmt.Sprintf("%.0f", ys.Stability), After: fmt.Sprintf("%.0f", p.Stability), Tone: deltaTone(ys.Stability, p.Stability, 2)},
		{Label: "Public works", Before: fmt.Sprintf("%.0f", ys.Works), After: fmt.Sprintf("%.0f", p.Greer.Capital), Tone: deltaTone(ys.Works, p.Greer.Capital, 0.5)},
	}
	if now := len(w.ProvincesControlledBy(p.ID)); now != len(ys.Provinces) {
		ds = append(ds, Delta{
			Label: "Provinces", Before: fmt.Sprint(len(ys.Provinces)), After: fmt.Sprint(now),
			Tone: deltaTone(float64(len(ys.Provinces)), float64(now), 0),
		})
	}
	return ds
}

// BuildStory assembles the year-end chronicle page from the engine's summary and a before/after comparison.
func BuildStory(w *game.WorldState, p *game.Nation, ys *YearStart, sum game.YearSummary) *Story {
	w.NormalizeProvinces() // the engine's province map can lag its counts until the map is next drawn
	st := &Story{
		Climate: CleanNote(sum.ClimateAnnouncement),
		Deltas:  buildDeltas(ys, w, p),
	}
	st.Deputy = CleanLines(sum.DeputyReport)

	// Battles: the player's become short accounts, everyone else's one line of world news.
	foughtFoes := map[string]bool{}
	var worldRanked []rankedLine
	for i, br := range sum.BattleResults {
		if br.AttackerID == p.ID || br.DefenderID == p.ID {
			st.Battles = append(st.Battles, battleStory(w, p.ID, br))
			foughtFoes[w.Nations[br.AttackerID].ShortName] = true
			foughtFoes[w.Nations[br.DefenderID].ShortName] = true
		} else {
			worldRanked = append(worldRanked, rankedLine{rank: 4, order: i, line: StoryLine{Text: foreignBattleLine(w, br)}})
		}
	}

	// The player's own realm.
	var realm []rankedLine
	notes := append(slices.Clone(sum.BattleNotes), sum.PlayerNotes...)
	for i, raw := range notes {
		if strings.HasPrefix(raw, "  ->") && len(realm) > 0 {
			last := &realm[len(realm)-1]
			last.line.Text += " " + CleanNote(strings.TrimPrefix(strings.TrimSpace(raw), "->"))
			continue
		}
		if isBookkeeping(raw) {
			st.Minor = append(st.Minor, firstPerson(CleanNote(raw), p.ShortName))
			continue
		}
		rank, tone := rankPlayerNote(raw, p)
		if rank == 4 && tone == "warn" && marchingOnUs(notes, raw) {
			// "X dispatched N troops against us" repeats "An army from X is on the march toward us".
			st.Minor = append(st.Minor, firstPerson(CleanNote(raw), p.ShortName))
			continue
		}
		if rank == 4 && tone == "warn" {
			// "X dispatched N troops against us" is already told by the battle account.
			redundant := false
			for foe := range foughtFoes {
				if strings.HasPrefix(raw, foe) {
					redundant = true
				}
			}
			if redundant {
				st.Minor = append(st.Minor, firstPerson(CleanNote(raw), p.ShortName))
				continue
			}
		}
		text := firstPerson(CleanNote(raw), p.ShortName)
		if plain, ok := plainDecline(raw, ""); ok {
			text = plain
		}
		realm = append(realm, rankedLine{rank: rank, order: i, line: StoryLine{Tone: tone, Text: text}})
	}
	sort.SliceStable(realm, func(a, b int) bool { return realm[a].rank < realm[b].rank })
	const maxRealm = 5
	for i, r := range realm {
		if i < maxRealm {
			st.Realm = append(st.Realm, r.line)
		} else {
			st.Minor = append(st.Minor, r.line.Text)
		}
	}

	// The wider world.
	for i, raw := range sum.WorldNews {
		if containsAny(raw, "VICTORY FOR", "STALEMATE") {
			continue // told from the structured battle results above
		}
		text := CleanNote(raw)
		if tag := reNationTag.FindString(raw); tag != "" {
			if plain, ok := plainDecline(raw, strings.Trim(strings.TrimSpace(tag), "[]")); ok {
				text = plain
			}
		}
		worldRanked = append(worldRanked, rankedLine{rank: rankWorldNote(raw), order: 100 + i, line: StoryLine{Text: text}})
	}
	sort.SliceStable(worldRanked, func(a, b int) bool { return worldRanked[a].rank < worldRanked[b].rank })
	const maxWorld = 4
	for i, r := range worldRanked {
		if i < maxWorld && r.rank < 8 {
			st.World = append(st.World, r.line)
		} else {
			st.WorldMore = append(st.WorldMore, r.line.Text)
		}
	}

	st.Headline = storyHeadline(w, p, ys, sum, st)
	st.Announcements = buildAnnouncements(w, p, sum, st)
	return st
}

func storyHeadline(w *game.WorldState, p *game.Nation, ys *YearStart, sum game.YearSummary, st *Story) string {
	if !p.Alive {
		if by := w.Nations[p.ConqueredBy]; by != nil {
			return fmt.Sprintf("%s falls to %s", p.Capital, by.ShortName)
		}
		return "The fall of " + p.ShortName
	}
	if ys != nil {
		for _, id := range ys.Alive {
			if n := w.Nations[id]; n != nil && !n.Alive && n.ConqueredBy == p.ID {
				return n.ShortName + " is conquered"
			}
		}
		nowOwners := provinceOwnersByName(w)
		var lost, gained []string
		lostTo, gainedFrom := "", ""
		for _, pr := range game.KalyriaProvinces {
			was, is := ys.Owners[pr.Name], nowOwners[pr.Name]
			if was == p.ID && is != p.ID {
				lost = append(lost, pr.Name)
				if n := w.Nations[is]; n != nil {
					lostTo = n.ShortName
				}
			}
			if was != p.ID && is == p.ID {
				gained = append(gained, pr.Name)
				if n := w.Nations[was]; n != nil {
					gainedFrom = n.ShortName
				}
			}
		}
		switch {
		case len(lost) == 1 && lostTo != "":
			return fmt.Sprintf("%s is lost to %s", lost[0], lostTo)
		case len(lost) > 0:
			return fmt.Sprintf("%d provinces are lost", len(lost))
		case len(gained) == 1 && gainedFrom != "":
			return fmt.Sprintf("%s is taken from %s", gained[0], gainedFrom)
		case len(gained) > 0:
			return fmt.Sprintf("%d provinces are won", len(gained))
		}

		nowEnemies := w.EnemiesOf(p.ID)
		var newWars, ended []string
		for _, e := range nowEnemies {
			if !slices.Contains(ys.Enemies, e) {
				newWars = append(newWars, w.Nations[e].ShortName)
			}
		}
		for _, e := range ys.Enemies {
			if !slices.Contains(nowEnemies, e) && w.Nations[e].Alive {
				ended = append(ended, w.Nations[e].ShortName)
			}
		}
		if len(newWars) > 0 {
			return "War with " + joinNames(newWars)
		}
		if len(ended) > 0 {
			return "Peace with " + joinNames(ended)
		}
		if p.Greer.CollapseStage > ys.Stage {
			if p.Greer.CollapseStage == 1 {
				return "The realm is overextended"
			}
			return "The decline deepens"
		}
		if p.Greer.CollapseStage < ys.Stage {
			return "The realm recovers"
		}
	}
	if n := len(st.Battles); n > 0 {
		return st.Battles[n-1].Title
	}
	all := strings.Join(append(slices.Clone(sum.PlayerNotes), sum.BattleNotes...), "\n")
	switch {
	case strings.Contains(all, "FAMINE"):
		return "Famine in " + p.ShortName
	case strings.Contains(all, "SLAVE UPRISING"):
		return "The slaves rise"
	case containsAny(all, "plague", "Plague", "PLAGUE", "pestilence"):
		return "Plague in " + p.ShortName
	case strings.Contains(all, "EARTHQUAKE"):
		return "The earth shakes"
	case strings.Contains(all, "TREASURY EMPTY"):
		return "The treasury is empty"
	case containsAny(all, "RAID SUCCEEDED", "TEMPLE RAIDED"):
		return "Raiders cross the border"
	case strings.Contains(all, "FLOOD"):
		return "The great flood"
	case strings.Contains(all, "BREAKTHROUGH"):
		return "A breakthrough for our scholars"
	case containsAny(all, "drought", "Drought", "frost", "crop failure"):
		return "A hard harvest"
	}
	return "A quiet year"
}

// ---------------------------------------------------------------------------
// Epitaph
// ---------------------------------------------------------------------------

func rankMoment(raw string) int {
	switch {
	case containsAny(raw,
		"REALM CONQUERED", "PROVINCE CONQUERED", "HUMBLED", "VICTOR'S PEACE", "forced peace terms",
		"collapsed", "fractured", "has fallen", "ascend", "RELIGIOUS REFORMATION", "PALACE COUP", "FIFTH COLUMN",
	):
		return 1
	case containsAny(raw,
		"WAR DECLARED", "declared war", "declare war", "sparking war", "SURPRISE ATTACK",
		"PEACE", "Peace concluded", "indemnity for peace", "sued for peace",
		"DECLINE", "MAINTENANCE CRISIS", "FAMINE", "SLAVE UPRISING",
		"PLAGUE", "Plague", "plague", "MILITARY MUTINY", "GENERAL FALLEN",
	):
		return 2
	case containsAny(raw,
		"ALLIANCE", "alliance", "TEMPLE RAIDED", "RAID SUCCEEDED",
		"NAVAL BLOCKADE", "BLOCKADE BROKEN", "CAPTIVES LIBERATED",
		"BREAKTHROUGH", "REFORM COMPLETE", "EARTHQUAKE", "GREAT FLOOD", "CROP BLIGHT",
		"RELIGIOUS STRIFE", "RELIGIOUS DISCORD", "RELIGIOUS REVIVAL", "VETERAN LAND CRISIS",
		"SABOTAGE:", "agents were exposed",
	):
		return 3
	case containsAny(raw, "VICTORY FOR", "STALEMATE"):
		return 4
	}
	return 9
}

// isPlayerMoment reports whether a chronicle line concerns the player's realm.
// Player-only domestic entries (such as FAMINE!, MAINTENANCE CRISIS, BREAKTHROUGH!, and
// SEVERE DECLINE) omit the realm's name; we include them while still filtering out entries
// that name only foreign realms.
func isPlayerMoment(raw string, w *game.WorldState, p *game.Nation) bool {
	if containsAny(raw, p.ShortName, p.Name, p.Capital, "You ", "Your ", "your ", "Our ", "our ") {
		return true
	}
	for id, n := range w.Nations {
		if id == p.ID || n == nil {
			continue
		}
		if containsAny(raw, n.ShortName, n.Name) {
			return false
		}
	}
	return true
}

// BuildEpitaph writes the closing page of a chronicle: a verdict, then-and-now, and the reign's key moments.
func BuildEpitaph(w *game.WorldState, p *game.Nation) *Epitaph {
	w.NormalizeProvinces()
	start := game.CreateInitialNations()[p.ID]
	// The world's year has already moved on past the last one played.
	ep := &Epitaph{Year: max(1, w.Year-1)}
	startProv, nowProv := start.Provinces, len(w.ProvincesControlledBy(p.ID))
	startPop, nowPop := start.TotalPopulation(), p.TotalPopulation()

	switch {
	case !p.Alive:
		ep.Title = "The Last Ruler of " + p.ShortName
	case nowProv >= startProv+3:
		ep.Title = "The Conqueror"
	case nowProv > startProv && p.Greer.CollapseStage <= 1:
		ep.Title = "The Builder"
	case nowProv >= startProv && p.Greer.CollapseStage == 0 && p.Stability >= 55:
		ep.Title = "The Good Steward"
	case nowProv < startProv || p.Greer.CollapseStage >= 3:
		ep.Title = "The Diminished"
	default:
		ep.Title = "The Survivor"
	}

	var sb strings.Builder
	if !p.Alive {
		sb.WriteString(game.FallVerdict(w, p, ep.Year))
	} else {
		fmt.Fprintf(&sb, "%s endured. ", p.Name)
		switch {
		case nowProv > startProv:
			fmt.Fprintf(&sb, "Its dominion grew from %d provinces to %d. ", startProv, nowProv)
		case nowProv < startProv:
			fmt.Fprintf(&sb, "Its territory shrank from %d provinces to %d. ", startProv, nowProv)
		default:
			fmt.Fprintf(&sb, "It held fast to the %d provinces you inherited. ", nowProv)
		}
		switch {
		case nowPop > startPop*1.08:
			sb.WriteString("Its people are more numerous than at your accession. ")
		case nowPop < startPop*0.92:
			sb.WriteString("Its people are fewer than when you took up the rule. ")
		}
		switch p.Greer.CollapseStage {
		case 0:
			sb.WriteString("Its roads, aqueducts, and granaries remain sound, well within the means of the land to sustain.")
		case 1:
			sb.WriteString("Its public works now stand at the outer limit of what the land can sustain.")
		default:
			sb.WriteString("Yet its works now exceed what the land can maintain, leaving the first marks of ruin across the provinces.")
		}
	}
	ep.Verdict = sb.String()

	ep.Rows = []EpitaphRow{
		{Label: "Provinces", Then: fmt.Sprint(startProv), Now: fmt.Sprint(nowProv)},
		{Label: "People", Then: game.FormatPopK(startPop), Now: game.FormatPopK(nowPop)},
		{Label: "Condition", Then: StageLabel(0), Now: StageLabel(p.Greer.CollapseStage)},
		{Label: "Renown", Then: fmt.Sprintf("%.0f", start.Prestige), Now: fmt.Sprintf("%.0f", p.Prestige)},
	}

	type moment struct {
		rank, effRank, order int
		yearKey, text        string
	}
	var ms []moment
	seenBody := map[string]bool{}
	for i, raw := range w.Chronicle {
		if !isPlayerMoment(raw, w, p) {
			continue
		}
		if r := rankMoment(raw); r < 9 {
			text := raw
			body := raw
			yearKey := ""
			if m := reYearPrefix.FindString(raw); m != "" {
				yearKey = m
				body = CleanNote(raw[len(m):])
				if plain, ok := plainDecline(raw, ""); ok {
					body = plain
				}
				text = m + body
			} else {
				body = CleanNote(raw)
				text = body
			}
			// Avoid repeating the exact same recurring crisis sentence across consecutive years.
			if seenBody[body] {
				continue
			}
			seenBody[body] = true
			ms = append(ms, moment{rank: r, order: i, yearKey: yearKey, text: text})
		}
	}
	// Prefer covering distinct years across the reign: the top-ranked event in each year keeps
	// its base rank, while extra events from the same year step down so other years still appear.
	sort.SliceStable(ms, func(a, b int) bool {
		if ms[a].rank != ms[b].rank {
			return ms[a].rank < ms[b].rank
		}
		return ms[a].order < ms[b].order
	})
	yearCount := map[string]int{}
	for i := range ms {
		extra := 0
		if ms[i].yearKey != "" {
			extra = yearCount[ms[i].yearKey]
			yearCount[ms[i].yearKey]++
		}
		ms[i].effRank = ms[i].rank + extra
	}
	sort.SliceStable(ms, func(a, b int) bool {
		if ms[a].effRank != ms[b].effRank {
			return ms[a].effRank < ms[b].effRank
		}
		if ms[a].rank != ms[b].rank {
			return ms[a].rank < ms[b].rank
		}
		return ms[a].order < ms[b].order
	})
	const maxMoments = 8
	if len(ms) > maxMoments {
		ms = ms[:maxMoments]
	}
	sort.SliceStable(ms, func(a, b int) bool { return ms[a].order < ms[b].order })
	for _, m := range ms {
		ep.Moments = append(ep.Moments, m.text)
	}
	return ep
}

var collapseStageNames = []string{
	"Prosperous / Stable",
	"Overextended",
	"Maintenance Crisis",
	"Imperial Decline I",
	"Imperial Decline II",
	"Deep Contraction",
}

// StageLabel names how far a realm has gone down the long descent.
func StageLabel(stage int) string {
	return collapseStageNames[min(max(stage, 0), len(collapseStageNames)-1)]
}
