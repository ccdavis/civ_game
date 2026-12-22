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
}

// Story is the year-end chronicle told as a story rather than a log.
type Story struct {
	Headline  string        `json:"headline"`
	Climate   string        `json:"climate,omitempty"`
	Deltas    []Delta       `json:"deltas,omitempty"`
	Deputy    []string      `json:"deputy,omitempty"`
	Battles   []BattleStory `json:"battles,omitempty"`
	Realm     []StoryLine   `json:"realm,omitempty"`
	Minor     []string      `json:"minor,omitempty"`
	World     []StoryLine   `json:"world,omitempty"`
	WorldMore []string      `json:"world_more,omitempty"`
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
			return "We can no longer keep up what we have built. Roads, canals and offices are falling into ruin.", true
		}
		return who + " is in decline. It can no longer keep up what it has built, and its works are falling into ruin.", true
	case strings.Contains(raw, "MAINTENANCE CRISIS"):
		if who == "" {
			return "Upkeep cost more than the realm produced this year. Some of our roads and canals went unrepaired and fell into ruin.", true
		}
		return who + " could not pay for its own upkeep this year, and some of its works fell into ruin.", true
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
		add("bad", "marshal", "%s marches %s men %s. %s",
			atk.ShortName, game.FormatComma(cp.TroopsCommitted), ObjectivePhrase(cp.Objective), guard)
	}

	// 1b. Nothing left to lose but the capital.
	if p.Provinces <= 1 {
		tone := "warn"
		if len(incoming) > 0 || len(w.EnemiesOf(p.ID)) > 0 {
			tone = "bad"
		}
		add(tone, "marshal", "We hold nothing but %s. If it is taken, the realm falls and your rule ends.", p.Capital)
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
			add("bad", "marshal", "We are at war with %s and have no army at all.", joinNames(enemies))
		case home < 1500 && len(incoming) == 0 && len(mine) == 0:
			add("bad", "marshal", "We are at war with %s and have only %s soldiers.", joinNames(enemies), game.FormatComma(home))
		case len(incoming) == 0:
			add("warn", "envoys", "We remain at war with %s.", joinNames(enemies))
		}
	}

	// 3. Food.
	gb := game.EstimateGrainBalance(p, w, 1.0, -1.0)
	switch {
	case p.GrainStores < 1 && gb.Net < 0:
		add("bad", "steward", "The granaries are empty and the harvest will not feed the people. Famine is upon us unless grain is bought.")
	case gb.Net < 0 && p.GrainStores+gb.Net < 0:
		add("bad", "steward", "The harvest will fall short and the granaries cannot cover it. Buy grain or there will be hunger.")
	case gb.Net < 0:
		add("warn", "steward", "We eat more grain than we grow. The granaries will cover it this year.")
	}

	// 4. Coin.
	switch {
	case p.Treasury <= 0:
		add("bad", "steward", "The treasury is empty.")
	case p.LastCoinNet < 0 && p.Treasury+p.LastCoinNet*2 < 0:
		add("warn", "steward", "We spend more coin than we take in. The treasury will be empty within two years.")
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
		aboutWorks("bad", "The realm is in decline. Upkeep takes more than we produce, and our roads and buildings are falling into ruin.")
	case works.Tone == "bad":
		aboutWorks("bad", "The upkeep of our roads and buildings now takes more than the realm produces. Left alone, this is how decline begins.")
	case works.Tone == "warn" && (stage >= 1 || p.Greer.Capital <= p.Greer.LastCapital-0.5):
		aboutWorks("warn", "We can only just keep up our roads and buildings. One bad harvest would leave repairs undone.")
	case stage >= 2:
		aboutWorks("good", "The realm is recovering. The upkeep of our roads and buildings is covered again.")
	case works.Tone == "good" && p.Policy.CapitalStance == "retrench":
		aboutWorks("good", "We have let enough of our public works go. What remains can be kept up.")
	}

	// 6. Order.
	switch {
	case p.Stability < 25:
		add("bad", "steward", "The people are close to revolt.")
	case p.Stability < 40:
		add("warn", "steward", "The people are restless.")
	}
	if p.SlaveUnrest >= 60 {
		add("bad", "steward", "The slaves are close to rising.")
	} else if p.SlaveUnrest >= 45 {
		add("warn", "steward", "There is dangerous unrest among the slaves.")
	}

	// 7. Faith.
	if total := w.TotalCapturedPriestsOf(p.ID); total > 0 {
		var holders []string
		for _, nid := range w.OrderedNationIDs() {
			if w.GetCapturedPriests(nid, p.ID) > 0 {
				holders = append(holders, w.Nations[nid].ShortName)
			}
		}
		add("bad", "envoys", "%d of our priests are held captive by %s. The priesthood grows angrier every year they are not ransomed.",
			total, joinNames(holders))
	}
	if req := p.Religion.PendingRequest; req != nil {
		if req.Accepted {
			add("", "temple", "We are sworn to a sacred mandate: %s (%d %s left).", req.Title, req.YearsLeft, plural(req.YearsLeft, "year", "years"))
		} else {
			add("warn", "temple", "The priests ask a favour of you: %s. They await an answer.", req.Title)
		}
	}
	if p.Religion.PriesthoodSatisfaction < 30 {
		add("warn", "temple", "The priesthood is angry with the throne.")
	}

	// 7b. A rival's zealous faith among our own people.
	for _, nid := range w.OrderedNationIDs() {
		other := w.Nations[nid]
		if nid == p.ID || !other.Alive || w.IsAllied(p.ID, nid) {
			continue
		}
		if chance := game.FifthColumnChance(other, p); chance >= 0.15 {
			faith := game.Religions[other.Religion.StateReligionID]
			add("warn", "temple", "%.0f in every hundred of our people follow %s, the faith of %s. If %s comes to take our land, some of them may act for it.",
				p.Religion.FaithShares[faith.ID]*100, game.FaithWords(faith.ID), other.ShortName, other.ShortName)
		}
	}

	// 8. Our own armies abroad.
	for _, cp := range mine {
		dfn := w.Nations[cp.DefenderID]
		if cp.MarchYearsLeft > 0 {
			add("", "marshal", "Our army of %s under %s is on the march toward %s and will not arrive this year.",
				game.FormatComma(cp.TroopsCommitted), cp.GeneralName, dfn.ShortName)
			continue
		}
		add("", "marshal", "Our army of %s under %s is in the field against %s.",
			game.FormatComma(cp.TroopsCommitted), cp.GeneralName, dfn.ShortName)
	}
	for _, r := range w.ReturningArmies {
		if r.NationID == p.ID {
			add("", "marshal", "%s of our soldiers are marching home from %s and will not arrive until next spring.",
				game.FormatComma(r.Troops), w.Nations[r.From].ShortName)
		}
	}
	if p.ReformTargetID != nil && p.ReformYearsLeft > 0 {
		add("", "marshal", "The army is being reformed (%d %s left).", p.ReformYearsLeft, plural(p.ReformYearsLeft, "year", "years"))
	}

	if len(out) == 0 {
		add("good", "", "All is calm. The granaries are stocked and the provinces are quiet.")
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

	st := BattleStory{}
	var turn string
	switch {
	case br.WinnerSide == "draw":
		st.Outcome, st.Title = "draw", "Stalemate with "+foe
		turn = "neither side would give way"
	case won && playerAttacks:
		st.Outcome, st.Title = "won", "Victory over "+foe
		turn = "we carried the field"
	case won:
		st.Outcome, st.Title = "won", foe+" is thrown back"
		turn = "the invaders were thrown back"
	case playerAttacks:
		st.Outcome, st.Title = "lost", "Defeat against "+foe
		turn = "our army was beaten"
	default:
		st.Outcome, st.Title = "lost", foe+" breaks our defence"
		turn = "our defenders were broken"
	}
	if br.OverwhelmingVictory {
		turn += " and the loser's line collapsed in rout"
	}

	opening := "Our army met " + foe
	if !playerAttacks {
		opening = "Our defenders met " + foe
	}
	if br.IsMeetingEngagement {
		opening = "Our army ran into " + foe + " on the march"
	}
	rounds := fmt.Sprintf("%d %s", br.RoundsFought, plural(br.RoundsFought, "round", "rounds"))
	st.Text = fmt.Sprintf("%s %s. After %s of fighting %s. We lost %s; they lost %s.",
		opening, TerrainPhrase(br.Terrain), rounds, turn, lossPhrase(myLost, myCap), lossPhrase(foeLost, foeCap))
	mySick := br.DefenderSick
	if playerAttacks {
		mySick = br.AttackerSick
	}
	if mySick > 0 {
		st.Text += fmt.Sprintf(" %s of our men were too sick to fight at first.", game.FormatComma(mySick))
	}
	if br.PlayerVisitedLate {
		st.Text += " You reached the field after the first clash."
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
	case containsAny(raw, "FAMINE", "SLAVE UPRISING", "TREASURY EMPTY", "DECLINE", "MAINTENANCE CRISIS", "CONTRACTION"):
		return 1, "bad"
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
	case strings.Contains(raw, "SICKNESS IN THE CAMP"):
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
	case containsAny(raw, "WAR DECLARED", "ALLIANCE HONORED", "PEACE", "ALLIANCE SHATTERED", "ALLIANCE BROKEN", "SURPRISE ATTACK"):
		return 2
	case containsAny(raw, "DECLINE", "CRISIS", "FAMINE", "plague", "Plague", "PLAGUE", "EARTHQUAKE", "UPRISING", "FLOOD"):
		return 3
	case containsAny(raw, "FIFTH COLUMN", "RELIGIOUS STRIFE", "SICKNESS IN THE CAMP"):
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
	case containsAny(raw, "REALM CONQUERED", "PROVINCE CONQUERED", "VICTOR'S PEACE", "collapsed", "fractured", "ascend"):
		return 1
	case containsAny(raw, "WAR DECLARED", "PEACE", "SURPRISE ATTACK", "DECLINE", "MAINTENANCE CRISIS", "FAMINE", "SLAVE UPRISING"):
		return 2
	case containsAny(raw, "VICTORY FOR", "STALEMATE"):
		return 9
	case containsAny(raw, "ALLIANCE", "BREAKTHROUGH", "REFORM COMPLETE", "EARTHQUAKE", "plague", "Plague"):
		return 3
	}
	return 9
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
			fmt.Fprintf(&sb, "It grew from %d provinces to %d. ", startProv, nowProv)
		case nowProv < startProv:
			fmt.Fprintf(&sb, "It shrank from %d provinces to %d. ", startProv, nowProv)
		default:
			fmt.Fprintf(&sb, "It holds the same %d provinces you inherited. ", nowProv)
		}
		switch {
		case nowPop > startPop*1.08:
			sb.WriteString("Its people are more numerous than at your accession. ")
		case nowPop < startPop*0.92:
			sb.WriteString("Its people are fewer than at your accession. ")
		}
		switch p.Greer.CollapseStage {
		case 0:
			sb.WriteString("Its roads and granaries are sound, and what was built can still be kept.")
		case 1:
			sb.WriteString("It has built as much as it can afford to keep, and no more.")
		default:
			sb.WriteString("It carries more than it can maintain, and the ruin has already begun.")
		}
	}
	ep.Verdict = sb.String()

	ep.Rows = []EpitaphRow{
		{Label: "Provinces", Then: fmt.Sprint(startProv), Now: fmt.Sprint(nowProv)},
		{Label: "People", Then: fmtK(startPop), Now: fmtK(nowPop)},
		{Label: "Condition", Then: StageLabel(0), Now: StageLabel(p.Greer.CollapseStage)},
		{Label: "Renown", Then: fmt.Sprintf("%.0f", start.Prestige), Now: fmt.Sprintf("%.0f", p.Prestige)},
	}

	type moment struct {
		rank, order int
		text        string
	}
	var ms []moment
	for i, raw := range w.Chronicle {
		if !strings.Contains(raw, p.ShortName) && !strings.Contains(raw, p.Name) && !strings.Contains(raw, "You ") {
			continue
		}
		if r := rankMoment(raw); r < 9 {
			text := raw
			if m := reYearPrefix.FindString(raw); m != "" {
				body := CleanNote(raw[len(m):])
				if plain, ok := plainDecline(raw, ""); ok {
					body = plain
				}
				text = m + body
			}
			ms = append(ms, moment{rank: r, order: i, text: text})
		}
	}
	sort.SliceStable(ms, func(a, b int) bool { return ms[a].rank < ms[b].rank })
	const maxMoments = 5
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
