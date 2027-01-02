package web

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"kalyria/internal/art"
	"kalyria/internal/chronicle"
	"kalyria/internal/game"
	"kalyria/internal/store"
)

type promptReply struct {
	BoolVal   bool
	IntVal    int
	StringVal string
	Aborted   bool
}

type battleDispatchEntry struct {
	dto BattleDispatchDTO
	pic art.Picture
}

type activeSim struct {
	promptCh   chan *PromptPayload
	replyCh    chan promptReply
	doneCh     chan game.YearSummary
	dispatches []battleDispatchEntry
	failed     bool // the engine broke down; set before doneCh is sent on
}

// GameSession manages a single interactive Kalyria web game session safely across HTTP calls.
type GameSession struct {
	mu           sync.Mutex
	ID           string // the game's name in the store
	RulerName    string // given to the next game started
	CanSaveFile  bool   // whether the player may save copies to files
	SaveDir      string
	MapDir       string
	DefaultSeed  *int64
	World        *game.WorldState
	Phase        string // title, council, field_camp, prompt, summary, gameover
	DeputyReport []string
	LastSummary  *SummaryDTO
	Pending      *PromptPayload
	Feedback     *Feedback
	MapVersion   int

	yearStart        *chronicle.YearStart
	pictures         map[string]art.Picture // what buildStateLocked last offered, by name
	recentDispatches []battleDispatchEntry
	sim              *activeSim
	broken           bool // the engine broke down in mid-year, so the world can no longer be trusted
}

// NewGameSession initializes a web game session, optionally pre-loading a save file.
func NewGameSession(saveDir, mapDir, loadPath string, seed *int64) (*GameSession, error) {
	if saveDir == "" {
		saveDir = "saves"
	}
	if mapDir == "" {
		mapDir = "maps"
	}
	s := &GameSession{
		SaveDir:     saveDir,
		MapDir:      mapDir,
		DefaultSeed: seed,
		Phase:       "title",
		MapVersion:  1,
	}
	if loadPath != "" {
		w, err := game.LoadWorld(loadPath)
		if err != nil {
			return nil, err
		}
		s.attachWorld(w, fmt.Sprintf("Loaded chronicle from %s (Year %d).", filepath.Base(loadPath), w.Year))
	}
	return s, nil
}

func (s *GameSession) abortActiveSimLocked() {
	if s.sim != nil {
		sim := s.sim
		s.sim = nil
		// Because s.mu is held across waitForSimStepLocked, any active sim is guaranteed
		// to be paused waiting on sim.replyCh. Drain until the goroutine exits cleanly.
		sim.replyCh <- promptReply{Aborted: true}
		for {
			select {
			case <-sim.promptCh:
				sim.replyCh <- promptReply{Aborted: true}
			case <-sim.doneCh:
				s.Pending = nil
				return
			}
		}
	}
	s.Pending = nil
}

func (s *GameSession) attachWorld(w *game.WorldState, msg string) {
	s.abortActiveSimLocked()
	w.Normalize()
	s.World = w
	s.LastSummary = nil
	s.DeputyReport = nil
	s.recentDispatches = nil
	s.MapVersion++
	if msg != "" {
		s.Feedback = &Feedback{OK: true, Message: msg}
	} else {
		s.Feedback = nil
	}
	s.enterTurnPhaseLocked()
}

func (s *GameSession) enterTurnPhaseLocked() {
	if s.World == nil {
		s.Phase = "title"
		return
	}
	if s.World.GameOver {
		s.Phase = "gameover"
		return
	}
	p := s.World.Nations[s.World.PlayerID]
	if p.RulerLocation != "capital" {
		s.DeputyReport = game.DeputySpring(s.World)
		s.Phase = "field_camp"
	} else {
		s.DeputyReport = nil
		s.Phase = "council"
	}
}

func (s *GameSession) setFeedbackLocked(ok bool, msg string) {
	s.Feedback = &Feedback{OK: ok, Message: msg}
}

// RenderMapSVG renders the live province-shaded SVG map for the current world (or baseline map on title).
func (s *GameSession) RenderMapSVG() string {
	// Held while drawing: an order given meanwhile would change the world under the map.
	s.mu.Lock()
	defer s.mu.Unlock()
	return game.RenderSVGMap(s.World)
}

// RenderStartMapSVG renders the map as it stood at the player's accession, for the closing then-and-now.
func (s *GameSession) RenderStartMapSVG() string {
	s.mu.Lock()
	w := s.World
	s.mu.Unlock()
	if w == nil {
		return game.RenderSVGMap(nil)
	}
	start, err := game.CreateNewWorld(w.PlayerID, "", w.RNGSeed, w.MaxYears)
	if err != nil {
		return game.RenderSVGMap(nil)
	}
	start.Normalize()
	return game.RenderSVGMap(start)
}

// State builds the complete UIState payload for the frontend.
func (s *GameSession) State(includeCatalogs bool) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buildStateLocked(includeCatalogs)
}

func (s *GameSession) buildStateLocked(includeCatalogs bool) UIState {
	st := UIState{
		Phase:         s.Phase,
		DeputyReport:  chronicle.CleanLines(s.DeputyReport),
		PendingPrompt: s.Pending,
		LastSummary:   s.LastSummary,
		Feedback:      s.Feedback,
		GameID:        s.ID,
		CanSaveFile:   s.CanSaveFile,
	}
	if includeCatalogs || s.World == nil {
		cat := buildCatalogs()
		cat.DefaultSeed = s.DefaultSeed
		st.Catalogs = cat
	}
	if s.World == nil {
		return st
	}

	w := s.World
	p := w.Nations[w.PlayerID]
	st.WorldMeta = &WorldMeta{
		Year:          w.Year,
		MaxYears:      w.MaxYears,
		PlayerID:      w.PlayerID,
		RulerName:     w.RulerName,
		ClimatePhase:  w.ClimatePhase,
		RulerLocation: p.RulerLocation,
		GameOver:      w.GameOver,
		EndlessMode:   w.EndlessMode,
		MapVersion:    s.MapVersion,
	}
	st.Player = buildPlayerSnapshot(w, p)
	st.Nations = buildNationReports(w, p)
	st.Chronicle = chronicle.CleanEntries(w.Chronicle)
	st.Pictures = s.hangPictures(w, p)
	if st.Feedback != nil {
		st.Feedback = &Feedback{OK: st.Feedback.OK, Message: chronicle.ScrubMenuRefs(st.Feedback.Message)}
	}
	switch s.Phase {
	case "council":
		st.Briefing = chronicle.Briefing(w, p)
		st.EndYearWarnings = chronicle.EndYearWarnings(w, p)
	case "gameover":
		st.Epitaph = chronicle.BuildEpitaph(w, p)
	}
	if len(s.recentDispatches) > 0 {
		st.BattleDispatches = make([]BattleDispatchDTO, len(s.recentDispatches))
		for i, d := range s.recentDispatches {
			st.BattleDispatches[i] = d.dto
		}
	}
	return st
}

// lastRound returns the latest round fought, or nil before the first.
func lastRound(reports []game.BattleRoundReport) *game.BattleRoundReport {
	if len(reports) == 0 {
		return nil
	}
	return &reports[len(reports)-1]
}

// hangPictures chooses the scenes that go with the present state of the game. They are only described
// here; each is drawn when the browser asks for it.
func (s *GameSession) hangPictures(w *game.WorldState, p *game.Nation) map[string]PictureDTO {
	s.pictures = map[string]art.Picture{
		"city":     art.OfCity(w, p),
		"muster":   art.OfMuster(w, p),
		"scholars": art.OfScholars(p),
	}
	for id, n := range w.AliveNations() {
		if id != p.ID {
			s.pictures["city-"+id] = art.OfCity(w, n)
		}
	}
	for _, c := range w.Campaigns {
		if c.ID == p.RulerLocation {
			s.pictures["camp"] = art.OfCamp(w, c)
		}
	}
	if s.Pending != nil && s.Pending.picture != nil {
		s.pictures["prompt"] = s.Pending.picture
	}
	for i, d := range s.recentDispatches {
		if d.pic != nil {
			key := fmt.Sprintf("dispatch-%d", i)
			s.pictures[key] = d.pic
			s.recentDispatches[i].dto.PictureKey = key
		}
	}
	if s.LastSummary != nil {
		told := 0
		for _, r := range s.LastSummary.BattleResults {
			if r.AttackerID != p.ID && r.DefenderID != p.ID {
				continue
			}
			if b, ok := art.OfResult(w, r); ok {
				s.pictures[fmt.Sprintf("battle-%d", told)] = b
			}
			told++
		}
	}
	out := make(map[string]PictureDTO, len(s.pictures))
	for name, pic := range s.pictures {
		out[name] = PictureDTO{Src: fmt.Sprintf("api/games/%s/art/%s.svg?v=%s", s.ID, name, pictureVersion(pic)), Alt: pic.Words()}
	}
	return out
}

// pictureVersion marks everything a picture shows, so that its address changes when the scene does.
func pictureVersion(pic art.Picture) string {
	h := fnv.New32a()
	fmt.Fprintf(h, "%T%+v", pic, pic)
	return fmt.Sprintf("%08x", h.Sum32())
}

// Picture draws one of the scenes now on offer and gives its version; false if there is none of that name.
func (s *GameSession) Picture(name string) (svg, version string, ok bool) {
	s.mu.Lock()
	pic, ok := s.pictures[name]
	s.mu.Unlock()
	if !ok {
		return "", "", false
	}
	return pic.SVG(), pictureVersion(pic), true
}

// StartNewGame creates a fresh Kalyria world with the chosen nation and doctrine.
func (s *GameSession) StartNewGame(nationID, doctrineID string, seed *int64) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()

	var gameSeed int64
	if seed != nil && *seed != 0 {
		gameSeed = *seed
	} else if s.DefaultSeed != nil && *s.DefaultSeed != 0 {
		gameSeed = *s.DefaultSeed
	} else {
		gameSeed = int64(100 + rand.N(999900))
	}
	w, err := game.CreateNewWorld(nationID, doctrineID, gameSeed, 50)
	if err != nil {
		s.setFeedbackLocked(false, err.Error())
		return s.buildStateLocked(true)
	}
	w.RulerName = game.CleanRulerName(s.RulerName)
	msg := fmt.Sprintf("You have taken up the rule in %s; the council awaits your word.", w.Nations[nationID].Capital)
	s.attachWorld(w, msg)
	return s.buildStateLocked(true)
}

// Close gives up a game that is no longer being played. A year half played is lost; the store still
// has the spring it began in.
func (s *GameSession) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.abortActiveSimLocked()
	s.World = nil
	s.Phase = "title"
}

// Broken reports whether the engine broke down, so that the game must be opened afresh from the store.
func (s *GameSession) Broken() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.broken
}

// recordLocked sums up the game for the store.
func (s *GameSession) recordLocked() (store.Game, error) {
	w := s.World
	p := w.Nations[w.PlayerID]
	g := store.Game{ID: s.ID, RulerName: w.RulerName, Realm: p.ShortName, Year: w.Year, MaxYears: w.MaxYears, Over: w.GameOver, Phase: s.Phase}
	if w.EndlessMode || w.Year > w.MaxYears {
		g.MaxYears = 0
	}
	if g.Over {
		ep := chronicle.BuildEpitaph(w, p)
		g.Year, g.Outcome = ep.Year, ep.Title
	}
	var err error
	if g.World, err = game.EncodeWorld(w); err != nil {
		return g, err
	}
	if s.Phase == "summary" && s.LastSummary != nil {
		g.Summary, err = json.Marshal(s.LastSummary)
	}
	return g, err
}

// Record hands the game as it stands to save. In the middle of a year there is nothing whole to
// keep, and nothing is done: the store still has the spring the year began in.
func (s *GameSession) Record(save func(store.Game) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.World == nil || s.broken || s.Phase == "prompt" {
		return nil
	}
	g, err := s.recordLocked()
	if err != nil {
		return err
	}
	return save(g) // while the lock is held, so that games are stored in the order they were played
}

// restore takes up a stored game where it was left.
func (s *GameSession) restore(g store.Game) error {
	w, err := game.DecodeWorld(g.World)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ID = g.ID
	if len(g.Summary) > 0 {
		var sum SummaryDTO
		if err := json.Unmarshal(g.Summary, &sum); err == nil {
			s.World, s.LastSummary, s.Phase = w, &sum, "summary"
			s.MapVersion++
			return nil
		}
	}
	if g.Phase == "council" && !w.GameOver {
		// The ruler may have set out with the army and still be giving orders before the year ends.
		// attachWorld would take that for a spring in the field.
		s.World, s.Phase = w, "council"
		s.MapVersion++
		return nil
	}
	s.attachWorld(w, "")
	return nil
}

// SaveGame writes a copy of the game to a file in SaveDir, which the terminal game can load.
func (s *GameSession) SaveGame(filename string) UIState {
	st, _ := s.saveFile(filename)
	return st
}

// saveFile is SaveGame, and also returns the path of the file, or "" if none was written.
func (s *GameSession) saveFile(filename string) (UIState, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.World == nil {
		s.setFeedbackLocked(false, "No active chronicle to save.")
		return s.buildStateLocked(false), ""
	}
	if s.Phase == "prompt" {
		s.setFeedbackLocked(false, "The campaigning season is still under way; see the year to its close before saving.")
		return s.buildStateLocked(false), ""
	}
	clean := filepath.Base(strings.TrimSpace(filename))
	if clean == "" || clean == "." || clean == ".." {
		clean = fmt.Sprintf("%s_yr%d.json", s.World.PlayerID, s.World.Year)
	}
	if !strings.HasSuffix(clean, ".json") {
		clean += ".json"
	}
	if err := os.MkdirAll(s.SaveDir, 0o755); err != nil {
		s.setFeedbackLocked(false, fmt.Sprintf("Failed to create save directory: %v", err))
		return s.buildStateLocked(false), ""
	}
	path := filepath.Join(s.SaveDir, clean)
	if _, err := game.SaveWorld(s.World, path); err != nil {
		s.setFeedbackLocked(false, fmt.Sprintf("Save failed: %v", err))
		return s.buildStateLocked(false), ""
	}
	s.setFeedbackLocked(true, fmt.Sprintf("A copy has been saved to %s.", path))
	return s.buildStateLocked(false), path
}

// SetDomesticPolicy updates a domestic or captive policy setting.
func (s *GameSession) SetDomesticPolicy(field, value string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	p := s.World.Nations[s.World.PlayerID]
	switch field {
	case "tax_level":
		if slices.Contains([]string{"low", "moderate", "heavy", "punitive"}, value) {
			p.Policy.TaxLevel = value
			s.setFeedbackLocked(true, fmt.Sprintf("Tax Level set to %s.", value))
		} else {
			s.setFeedbackLocked(false, "Invalid tax level.")
		}
	case "land_policy":
		if slices.Contains([]string{"favor_smallholders", "balanced", "favor_estates", "fallow_restoration", "urban_crafts"}, value) {
			p.Policy.LandPolicy = value
			s.setFeedbackLocked(true, fmt.Sprintf("Land & Agriculture Policy set to %s.", value))
		} else {
			s.setFeedbackLocked(false, "Invalid land policy.")
		}
	case "capital_stance":
		if slices.Contains([]string{"expand", "maintain", "retrench"}, value) {
			p.Policy.CapitalStance = value
			s.setFeedbackLocked(true, fmt.Sprintf("Civic Infrastructure Stance set to %s.", value))
		} else {
			s.setFeedbackLocked(false, "Invalid capital stance.")
		}
	case "works_focus":
		if game.ValidWorksFocus(value) {
			p.Policy.WorksFocus = value
			s.setFeedbackLocked(true, fmt.Sprintf("Public Works Focus set to %s.", value))
		} else {
			s.setFeedbackLocked(false, "Invalid public works focus.")
		}
	case "slavery_policy":
		if slices.Contains([]string{"expand_slavery", "status_quo", "restrict_manumit"}, value) {
			p.Policy.SlaveryPolicy = value
			s.setFeedbackLocked(true, fmt.Sprintf("Slavery Policy set to %s.", value))
		} else {
			s.setFeedbackLocked(false, "Invalid slavery policy.")
		}
	case "coin_policy":
		if slices.Contains([]string{"sound_coin", "mild_debase", "heavy_debase"}, value) {
			p.Policy.CoinPolicy = value
			s.setFeedbackLocked(true, fmt.Sprintf("Coinage Standard set to %s.", value))
		} else {
			s.setFeedbackLocked(false, "Invalid coinage standard.")
		}
	case "captive_policy":
		if slices.Contains([]string{"enslave", "hold_prisoners"}, value) {
			p.Policy.CaptivePolicy = value
			s.setFeedbackLocked(true, fmt.Sprintf("Captive Disposition Policy set to %s.", value))
		} else {
			s.setFeedbackLocked(false, "Invalid captive policy.")
		}
	default:
		s.setFeedbackLocked(false, "Unknown policy field.")
	}
	return s.buildStateLocked(false)
}

// BuyGrain purchases grain shipments on the market.
func (s *GameSession) BuyGrain(amountK float64) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	p := s.World.Nations[s.World.PlayerID]
	ok, msg := game.BuyGrain(p, s.World, amountK)
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// SellGrain unloads excess grain from the granaries onto the market for coin.
func (s *GameSession) SellGrain(amountK float64) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	p := s.World.Nations[s.World.PlayerID]
	ok, msg := game.SellGrain(p, s.World, amountK)
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// DomesticAction runs one of the discrete domestic/captive actions.
func (s *GameSession) DomesticAction(action string, value ...string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	p := s.World.Nations[s.World.PlayerID]
	var ok bool
	var msg string
	switch action {
	case "ag_invest":
		ok, msg = game.InvestInAgriculture(p, s.World)
	case "festival":
		ok, msg = game.HoldCivicFestival(p, s.World)
	case "repairs":
		ok, msg = game.PayForRepairs(p, s.World)
	case "build_granaries":
		ok, msg = game.BuildGranaries(p, s.World)
	case "commission_work":
		kind := ""
		if len(value) > 0 {
			kind = value[0]
		}
		ok, msg = game.CommissionPublicWork(p, s.World, kind)
	case "enslave_prisoners":
		ok, msg = game.EnslavePrisonersAction(s.World, p.ID)
	case "free_prisoners":
		ok, msg = game.FreeEligiblePrisonersAction(s.World, p.ID)
	case "manumit_slaves":
		ok, msg = game.ManumitForeignSlavesAction(s.World, p.ID)
	default:
		ok, msg = false, "Unknown domestic action."
	}
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// SetTech updates research focus and/or patronage level.
func (s *GameSession) SetTech(focus, patronage string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	p := s.World.Nations[s.World.PlayerID]
	var msgs []string
	if focus != "" {
		if slices.Contains([]string{"agronomy", "mechanics", "civic", "philosophy", "none"}, focus) {
			p.Tech.Focus = focus
			msgs = append(msgs, fmt.Sprintf("Research focus set to %s.", focus))
		} else {
			s.setFeedbackLocked(false, "Invalid research focus.")
			return s.buildStateLocked(false)
		}
	}
	if patronage != "" {
		if slices.Contains([]string{"none", "modest", "generous"}, patronage) {
			p.Policy.TechPatronage = patronage
			msgs = append(msgs, fmt.Sprintf("Tech patronage set to %s.", patronage))
		} else {
			s.setFeedbackLocked(false, "Invalid patronage level.")
			return s.buildStateLocked(false)
		}
	}
	if len(msgs) > 0 {
		s.setFeedbackLocked(true, strings.Join(msgs, " "))
	}
	return s.buildStateLocked(false)
}

// MilitaryAction runs recruitment, disbanding, shipbuilding, drill, fortify, service term, militia, reform, appointments, or recall.
func (s *GameSession) MilitaryAction(action string, amount int, strVal string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	inFieldSupply := action == "campaign_supply" && s.World != nil && s.Phase == "field_camp"
	if !s.inCouncilLocked() && !inFieldSupply {
		return s.buildStateLocked(false)
	}
	w := s.World
	p := w.Nations[w.PlayerID]
	var ok bool
	var msg string
	switch action {
	case "recruit":
		ok, msg = game.RecruitTroops(p, amount)
	case "disband":
		ok, msg = game.DisbandTroops(p, w, amount)
	case "recruit_cavalry":
		ok, msg = game.RecruitFastCavalry(p, w, amount)
	case "disband_cavalry":
		ok, msg = game.DisbandFastCavalry(p, w, amount)
	case "build_chariots":
		ok, msg = game.BuildChariots(p, w, amount)
	case "disband_chariots":
		ok, msg = game.DisbandChariots(p, w, amount)
	case "build_ships":
		ok, msg = game.BuildWarships(p, amount, w)
	case "break_blockade":
		ok, msg = game.BreakNavalBlockade(p, w)
	case "drill":
		ok, msg = game.DrillArmy(p, w)
	case "fortify":
		ok, msg = game.StrengthenFortifications(p, w)
	case "service_term":
		ok, msg = game.SetServiceTerm(p, w, strVal)
	case "raise_militia":
		obj := strVal
		if obj == "" {
			obj = game.MilitiaThreat(w, p.ID)
		}
		if obj == "" {
			ok, msg = false, "No incoming province conquest or capital siege requires home militia."
		} else {
			ok, msg = game.RaiseMilitia(p, w, obj, amount)
		}
	case "reform":
		ok, msg = game.StartMilitaryReform(p, strVal)
	case "appoint_deputy":
		ok, msg = game.AppointNewDeputy(p, amount)
	case "appoint_general":
		ok, msg = game.AppointNewGeneral(p, amount)
	case "reward_general":
		ok, msg = game.RewardOfficer(p, w, "general")
	case "reward_deputy":
		ok, msg = game.RewardOfficer(p, w, "deputy")
	case "campaign_supply":
		campID, mode, found := strings.Cut(strVal, ":")
		if !found {
			ok, msg = false, "Invalid campaign supply order."
		} else if inFieldSupply && campID != p.RulerLocation {
			ok, msg = false, "From camp you may only direct provisions for the army you lead."
		} else {
			ok, msg = game.SetCampaignSupplyMode(w, campID, mode)
		}
	case "recall_campaign":
		var target *game.Campaign
		for _, cp := range w.Campaigns {
			if cp.ID == strVal && cp.AttackerID == p.ID {
				target = cp
				break
			}
		}
		if target == nil {
			ok, msg = false, "Campaign not found."
		} else {
			onTheRoad := target.IsDistant() && target.YearsAway >= 1
			w.RecallCampaign(target)
			if p.RulerLocation == target.ID {
				p.RulerLocation = "capital"
			}
			s.MapVersion++
			ok, msg = true, "The army has been recalled and will return by next spring."
			if onTheRoad {
				msg = "The army has been recalled; lying a full year's march from home, it will remain upon the road throughout this year."
			}
		}
	default:
		ok, msg = false, "Unknown military action."
	}
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// LaunchCampaign dispatches a player offensive campaign.
func (s *GameSession) LaunchCampaign(targetID, objective string, troops, fleet int, rulerLeads bool, transitID string, forceTransit bool) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	ok, msg := game.LaunchPlayerCampaign(s.World, targetID, objective, troops, fleet, rulerLeads, transitID, forceTransit)
	if ok {
		s.MapVersion++
	}
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// CampaignCounsel returns the general's advice on a plan of campaign. It changes nothing.
func (s *GameSession) CampaignCounsel(targetID, objective, transitID string, troops, fleet int, rulerLeads bool) game.Counsel {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.World == nil || s.World.Nations[targetID] == nil {
		return game.Counsel{}
	}
	return game.CampaignCounsel(s.World, targetID, objective, transitID, troops, fleet, rulerLeads)
}

// DiplomacyAction runs standard diplomacy actions (gift, trade, alliance, declare_war, peace, peace_indemnity, peace_demand).
func (s *GameSession) DiplomacyAction(targetID, action string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	w := s.World
	rng := game.ActionRNG(w, "diplomacy")
	ok, msg := game.DiplomacyAction(w, targetID, action, rng)
	if ok {
		s.MapVersion++
	}
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// CovertAction executes a covert operation against targetID.
func (s *GameSession) CovertAction(targetID, opID, thirdPartyID string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	w := s.World
	rng := game.ActionRNG(w, "covert")
	ok, msg := game.RunCovertOperation(w, targetID, opID, rng, thirdPartyID)
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// PrisonerExchange executes a prisoner/priest exchange or ransom proposal.
func (s *GameSession) PrisonerExchange(targetID, modeID string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	w := s.World
	rng := game.ActionRNG(w, "exchange")
	ok, msg := game.PrisonerExchangeAction(w, targetID, modeID, rng)
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// ReligionAction executes priesthood, temple, rites, missionary, or state-religion actions.
func (s *GameSession) ReligionAction(action, strVal string, accept bool) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inCouncilLocked() {
		return s.buildStateLocked(false)
	}
	w := s.World
	p := w.Nations[w.PlayerID]
	rng := game.ActionRNG(w, "religion")
	var ok bool
	var msg string
	switch action {
	case "policy":
		ok, msg = game.SetReligiousPolicyAction(p, strVal)
	case "answer_request":
		ok, msg = game.AnswerReligiousRequestAction(p, w, accept)
	case "donate":
		ok, msg = game.DonateToTemplesAction(p, w)
	case "project":
		ok, msg = game.SponsorTempleProjectAction(p, w)
	case "rites":
		ok, msg = game.HoldSacredRitesAction(p, w)
	case "missionary":
		ok, msg = game.MissionaryEffortAction(p, w, rng)
	case "adopt":
		ok, msg = game.AdoptStateReligionAction(p, w, strVal)
	default:
		ok, msg = false, "Unknown religion action."
	}
	s.setFeedbackLocked(ok, msg)
	return s.buildStateLocked(false)
}

// FieldCampChoice applies the ruler's field-camp order and then advances the year.
func (s *GameSession) FieldCampChoice(choice string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.World == nil || s.Phase != "field_camp" {
		return s.buildStateLocked(false)
	}
	w := s.World
	p := w.Nations[w.PlayerID]
	var camp *game.Campaign
	for _, cp := range w.Campaigns {
		if cp.ID == p.RulerLocation {
			camp = cp
			break
		}
	}
	switch choice {
	case "ride_home":
		if camp != nil {
			camp.RulerPresent = false
			if camp.DistanceYears <= 1 {
				p.RulerLocation = "capital"
			} else {
				p.RulerLocation = "returning"
			}
			s.setFeedbackLocked(true, fmt.Sprintf("You hand field command to %s and ride for %s.", camp.GeneralName, p.Capital))
		}
	case "recall":
		if camp != nil {
			w.RecallCampaign(camp)
			if camp.DistanceYears <= 1 {
				p.RulerLocation = "capital"
			} else {
				p.RulerLocation = "returning"
			}
			s.setFeedbackLocked(true, "Bugles sound the recall! The host turns homeward.")
		}
	case "stay", "continue_return":
		// Proceed into year simulation
	default:
		s.setFeedbackLocked(false, "Unknown field camp order.")
		return s.buildStateLocked(false)
	}
	return s.endYearLocked()
}

// EndYear starts SimulateYear in a background goroutine and waits for either the first interactive prompt or YearSummary.
func (s *GameSession) EndYear() UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.endYearLocked()
}

func (s *GameSession) endYearLocked() UIState {
	if s.World == nil || (s.Phase != "council" && s.Phase != "field_camp") {
		return s.buildStateLocked(false)
	}

	w := s.World
	p := w.Nations[w.PlayerID]
	deputyAlreadyRan := w.DeputyYear == w.Year || p.RulerLocation == "capital"
	deputyLinesCopy := slices.Clone(s.DeputyReport)

	s.yearStart = chronicle.CaptureYearStart(w, p)

	sim := &activeSim{
		promptCh: make(chan *PromptPayload, 1),
		replyCh:  make(chan promptReply, 1),
		doneCh:   make(chan game.YearSummary, 1),
	}
	s.sim = sim
	s.Feedback = nil

	// Track per-battle announcements and pre-battle briefings to attach to upcoming prompts.
	var battleAlerts []string
	var battleBrief []string
	var lastBattle *chronicle.BattleChart
	var playerCommandedBattle bool
	s.recentDispatches = nil

	askPrompt := func(payload *PromptPayload) promptReply {
		if len(battleAlerts) > 0 {
			payload.Alerts = slices.Clone(battleAlerts)
		}
		if len(battleBrief) > 0 {
			payload.Briefing = slices.Clone(battleBrief)
		}
		sim.promptCh <- payload
		return <-sim.replyCh
	}

	// awayNote says how many of the player's soldiers cannot help defend the homeland this year:
	// those on campaign, and those on the road back from a campaign that ended earlier in the year.
	awayTroops := func() int { return max(0, p.StandingTroops-w.GarrisonAtHome(p.ID)) }
	awayNote := func() string {
		if away := awayTroops(); away > 0 {
			return fmt.Sprintf(" Another %s of our soldiers are away on campaign or on the homeward march, unable to reach this field.", game.FormatComma(away))
		}
		return ""
	}

	opts := game.SimulateOptions{
		DeputyAlreadyRan: deputyAlreadyRan,
		TransitPrompt: func(attackerID, targetID string, troops int, canGoAround bool) bool {
			atk := w.Nations[attackerID]
			tgt := w.Nations[targetID]
			tie := ""
			switch {
			case w.IsAllied(p.ID, targetID):
				tie = ", our ally"
			case w.AtWar(p.ID, targetID):
				tie = ", our enemy"
			case w.HasTradePact(p.ID, targetID):
				tie = ", our trade partner"
			}
			consequence := "Barred from this road, they have no other way round: they must either turn back or force a passage by arms."
			if canGoAround {
				consequence = "If refused, they have another road open and will likely march around our borders."
			}
			desc := fmt.Sprintf(
				"%s asks leave to march %s soldiers across our territory against %s%s. Granting passage warms %s toward us while offending %s; refusing cools %s. %s",
				atk.Name, game.FormatComma(troops), tgt.Name, tie,
				atk.ShortName, tgt.ShortName, atk.ShortName, consequence,
			)
			rep := askPrompt(&PromptPayload{
				picture:      art.OfMarch(w, attackerID),
				Kind:         "transit",
				Season:       "spring",
				Title:        "A petition for military passage",
				Description:  desc,
				AttackerName: atk.ShortName,
				TargetName:   tgt.ShortName,
				Troops:       troops,
				CanGoAround:  canGoAround,
			})
			if rep.Aborted {
				return false
			}
			return rep.BoolVal
		},
		// Proposals from foreign envoys. The wording comes from the engine, so the terminal and the
		// browser ask exactly the same question.
		EnvoyPrompt: func(pr game.EnvoyProposal) bool {
			rep := askPrompt(&PromptPayload{
				picture:      art.OfEnvoys(w, pr.FromID),
				Kind:         "envoy",
				Season:       "spring",
				EnvoyKind:    pr.Kind,
				Title:        pr.Title,
				Description:  pr.Text,
				AcceptLabel:  pr.Accept,
				RefuseLabel:  pr.Refuse,
				AttackerName: w.Nations[pr.FromID].ShortName,
			})
			if rep.Aborted {
				return false
			}
			return rep.BoolVal
		},
		BattleStart: func(game.BattleEvent) {
			// Nothing said about an earlier battle carries over into this one.
			battleAlerts = nil
			battleBrief = nil
			playerCommandedBattle = false
		},
		BattleEnd: func(br game.BattleResult) {
			lastBattle = chronicle.ResultChart(w, p.ID, br)
			if !playerCommandedBattle {
				return
			}
			playerAtk := br.AttackerID == p.ID
			won := (playerAtk && br.WinnerSide == "attacker") || (!playerAtk && br.WinnerSide == "defender")
			outcome := "draw"
			title := "Stalemate on the Field"
			if br.WinnerSide != "draw" && br.WinnerSide != "" {
				if won {
					outcome = "won"
					if br.OverwhelmingVictory {
						title = "Overwhelming Victory on the Field!"
					} else {
						title = "Victory on the Field!"
					}
				} else {
					outcome = "lost"
					if br.OverwhelmingVictory {
						title = "Crushing Defeat on the Field"
					} else {
						title = "Defeat on the Field"
					}
				}
			}
			var pic art.Picture
			if b, ok := art.OfResult(w, br); ok {
				pic = b
			}
			sim.dispatches = append(sim.dispatches, battleDispatchEntry{
				dto: BattleDispatchDTO{
					Title:        title,
					Outcome:      outcome,
					Overwhelming: br.OverwhelmingVictory,
					Summary:      chronicle.CleanNote(br.Summary),
					NavalReport:  chronicle.CleanNote(br.NavalReport),
					RoundsFought: br.RoundsFought,
					Terrain:      chronicle.TerrainPhrase(br.Terrain),
					Chart:        lastBattle,
				},
				pic: pic,
			})
		},
		BattleAnnounce: func(ev game.BattleEvent, camp *game.Campaign) {
			if ev.FifthColumn != "" {
				// Called a second time, just before the battle, when traitors inside the walls have acted.
				battleAlerts = append(battleAlerts, chronicle.CleanNote(ev.FifthColumn))
				return
			}
			atk := w.Nations[ev.AttackerID]
			dfn := w.Nations[ev.DefenderID]
			if ev.IsMeetingEngagement {
				battleAlerts = append(battleAlerts, fmt.Sprintf(
					"Two advancing hosts have met upon the march %s: %s with %s soldiers and %s with %s.",
					chronicle.TerrainPhrase(ev.Terrain), atk.ShortName, game.FormatComma(ev.AttackerTroops), dfn.ShortName, game.FormatComma(ev.DefenderTroops),
				))
			} else if ev.IsSurpriseAttack {
				battleAlerts = append(battleAlerts, fmt.Sprintf(
					"Without warning, %s has broken the peace and struck with %s soldiers %s.",
					atk.Name, game.FormatComma(ev.AttackerTroops), chronicle.ObjectivePhrase(camp.Objective),
				))
			} else {
				battleAlerts = append(battleAlerts, fmt.Sprintf(
					"%s has marched %s soldiers %s.",
					atk.Name, game.FormatComma(ev.AttackerTroops), chronicle.ObjectivePhrase(camp.Objective),
				))
			}
		},
		PreBattleBrief: func(modifiersSummary, navalReport string) {
			battleBrief = nil
			if modifiersSummary != "" {
				battleBrief = append(battleBrief, modifiersSummary)
			}
			if navalReport != "" {
				battleBrief = append(battleBrief, navalReport)
			}
		},
		MilitiaPrompt: func(ev game.BattleEvent, camp *game.Campaign, cap game.MilitiaCapability) int {
			atk := w.Nations[ev.AttackerID]
			desc := fmt.Sprintf(
				"%s marches %s soldiers %s. We have %s regular soldiers at home.%s Up to %s citizens may be called to arms for this season: stout-hearted in defense of their hearths, though raw in drill, and every man who falls is lost to plough or workshop.",
				atk.Name, game.FormatComma(ev.AttackerTroops), chronicle.ObjectivePhrase(camp.Objective), game.FormatComma(ev.DefenderTroops), awayNote(), game.FormatComma(cap.MaxTroops),
			)
			desc += ev.SickWords()
			if p.Provinces <= 1 {
				desc += fmt.Sprintf(" %s alone remains to us; should the enemy prevail here, the realm falls.", p.Capital)
			}
			rep := askPrompt(&PromptPayload{
				picture:         art.OfThreat(w, ev),
				Kind:            "militia",
				Season:          "summer",
				Title:           "Call out the militia?",
				Description:     desc,
				AttackerName:    atk.ShortName,
				Troops:          ev.AttackerTroops,
				MilitiaMax:      cap.MaxTroops,
				MilitiaSummary:  cap.Summary,
				RegularGarrison: ev.DefenderTroops,
				ObjectiveLabel:  game.FormatObjective(camp.Objective),
			})
			if rep.Aborted || rep.IntVal < 200 {
				return 0
			}
			return min(rep.IntVal, cap.MaxTroops)
		},
		VisitPrompt: func(ev game.BattleEvent, camp *game.Campaign) bool {
			title := "Battle is about to be joined"
			if ev.IsSurpriseAttack {
				title = "A sudden invasion"
			}
			warn := ""
			if camp.DistanceYears >= 2 && ev.PlayerSide == "attacker" {
				warn = fmt.Sprintf("This front lies a full year's march from home; should you ride out, %s will govern %s next spring while you travel back.",
					p.Deputy.Titled(), p.Capital)
			}
			var meeting string
			if ev.PlayerSide == "attacker" {
				foe := w.Nations[ev.DefenderID]
				foeForce := game.FormatComma(ev.DefenderTroops) + " soldiers"
				if ev.DefenderMilitiaTroops > 0 {
					foeForce += " and " + game.FormatComma(ev.DefenderMilitiaTroops) + " militia"
				}
				meeting = fmt.Sprintf("Our army of %s has met %s of %s %s.", game.FormatComma(ev.AttackerTroops), foeForce, foe.ShortName, chronicle.TerrainPhrase(ev.Terrain))
				if camp.SickThisYear > 0 {
					meeting += fmt.Sprintf(" Camp sickness had already carried off %s.", game.FormatComma(camp.SickThisYear))
				}
			} else {
				foe := w.Nations[ev.AttackerID]
				ours := game.FormatComma(ev.DefenderTroops) + " soldiers"
				if ev.DefenderMilitiaTroops > 0 {
					ours += " and " + game.FormatComma(ev.DefenderMilitiaTroops) + " militia"
				}
				meeting = fmt.Sprintf("%s has brought %s soldiers against our %s at home, %s.%s", foe.ShortName, game.FormatComma(ev.AttackerTroops), ours, chronicle.TerrainPhrase(ev.Terrain), awayNote())
			}
			meeting += ev.SickWords()
			desc := fmt.Sprintf("%s You are in %s. Should you ride out to the field, Gen. %s will direct the opening clash and yield command to you from the second round onward.",
				meeting, p.Capital, p.General.Name)
			rep := askPrompt(&PromptPayload{
				picture:        art.OfThreat(w, ev),
				Kind:           "visit",
				Season:         "summer",
				Title:          title,
				Description:    desc,
				IsSurprise:     ev.IsSurpriseAttack,
				DistantWarning: warn,
			})
			if rep.Aborted {
				return false
			}
			return rep.BoolVal
		},
		TacticChooser: func(me, enemy game.BattleSideState, terrain string, roundNum int, prevReports []game.BattleRoundReport) string {
			tacKeys := game.AllowedTacticsForSide(me)
			recTac, adviceText := game.AdviseBattleTactic(me, enemy, terrain, roundNum, prevReports)
			tactics := make([]TacticOptionDTO, 0, len(tacKeys))
			for _, k := range tacKeys {
				meta := game.Tactics[k]
				tactics = append(tactics, TacticOptionDTO{
					ID:      k,
					Name:    meta.Name,
					Desc:    meta.Desc,
					Hint:    meta.Hint,
					Advised: k == recTac,
				})
			}
			meCopy := me
			enemyCopy := enemy
			adviceHdr := fmt.Sprintf("Gen. %s advises %s.", me.CommanderName, game.Tactics[recTac].Name)
			// Walls or militia on our side mean this is a fight for the homeland.
			away := 0
			if me.Fortifications > 0 || me.MilitiaTroops > 0 {
				away = awayTroops()
			}
			playerCommandedBattle = true
			rep := askPrompt(&PromptPayload{
				picture:        art.OfRound(w, me, enemy, terrain, lastRound(prevReports), !me.IsDefender, me.Fortifications == 0 && enemy.Fortifications == 0),
				Kind:           "tactic",
				Season:         "summer",
				Chart:          chronicle.RoundChart(me, enemy, prevReports),
				AwayTroops:     away,
				Title:          fmt.Sprintf("Battle %s, round %d", chronicle.TerrainPhrase(terrain), roundNum),
				RoundNum:       roundNum,
				Terrain:        terrain,
				Me:             &meCopy,
				Enemy:          &enemyCopy,
				IsMilitiaForce: me.IsMilitiaForce(),
				PrevReports:    slices.Clone(prevReports),
				AdviceHeader:   adviceHdr,
				AdviceText:     adviceText,
				AdvisedTactic:  recTac,
				Tactics:        tactics,
			})
			if rep.Aborted || !slices.Contains(tacKeys, rep.StringVal) {
				return recTac
			}
			return rep.StringVal
		},
		PostVisitStay: func(camp *game.Campaign) bool {
			dfn := w.Nations[camp.DefenderID]
			// PostVisitStay already displays lastBattle chart & outcome, so avoid a redundant dispatch card.
			sim.dispatches = nil
			rep := askPrompt(&PromptPayload{
				picture:     art.OfCamp(w, camp),
				Kind:        "post_visit",
				Season:      "summer",
				Chart:       lastBattle,
				Title:       "The battle is over",
				Description: fmt.Sprintf("The season's fighting against %s is over. You may winter in camp with the army, leaving %s to govern %s, or take the road home.", dfn.ShortName, p.Deputy.Titled(), p.Capital),
			})
			if rep.Aborted {
				return false
			}
			return rep.BoolVal
		},
	}

	go func() {
		// Other people's games are played in the same process, so a fault here must not end it.
		defer func() {
			if fault := recover(); fault != nil {
				log.Printf("game %s: the engine failed in year %d: %v\n%s", s.ID, w.Year, fault, debug.Stack())
				sim.failed = true
				sim.doneCh <- game.YearSummary{}
			}
		}()
		summary := game.SimulateYear(w, opts)
		if len(deputyLinesCopy) > 0 && len(summary.DeputyReport) == 0 {
			summary.DeputyReport = deputyLinesCopy
		}
		sim.doneCh <- summary
	}()

	return s.waitForSimStepLocked(sim)
}

// RespondPrompt sends the user's answer to the currently pending interactive prompt and waits for the next step.
func (s *GameSession) RespondPrompt(boolVal bool, intVal int, strVal string) UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	sim := s.sim
	if sim == nil || s.Phase != "prompt" {
		return s.buildStateLocked(false)
	}
	s.Pending = nil
	s.recentDispatches = nil
	sim.replyCh <- promptReply{
		BoolVal:   boolVal,
		IntVal:    intVal,
		StringVal: strVal,
	}
	return s.waitForSimStepLocked(sim)
}

// waitForSimStepLocked holds s.mu while SimulateYear advances to the next interactive prompt
// or year summary, guaranteeing no concurrent HTTP request can race with world mutation.
func (s *GameSession) waitForSimStepLocked(sim *activeSim) UIState {
	select {
	case prompt := <-sim.promptCh:
		s.recentDispatches = sim.dispatches
		sim.dispatches = nil
		s.Pending = prompt
		s.Phase = "prompt"
		return s.buildStateLocked(false)
	case summary := <-sim.doneCh:
		s.recentDispatches = sim.dispatches
		sim.dispatches = nil
		s.sim = nil
		s.Pending = nil
		if sim.failed {
			s.broken = true
			return UIState{}
		}
		s.MapVersion++
		s.LastSummary = &SummaryDTO{
			Year:                summary.Year,
			ClimateAnnouncement: summary.ClimateAnnouncement,
			DeputyReport:        summary.DeputyReport,
			BattleResults:       summary.BattleResults,
			BattleNotes:         summary.BattleNotes,
			PlayerNotes:         summary.PlayerNotes,
			WorldNews:           summary.WorldNews,
		}
		if s.World != nil {
			s.LastSummary.Story = chronicle.BuildStory(s.World, s.World.Nations[s.World.PlayerID], s.yearStart, summary)
		}
		s.yearStart = nil
		s.Phase = "summary"
		return s.buildStateLocked(false)
	}
}

// ContinueAfterSummary dismisses the Year Consequences Chronicle and enters the next year (or game over).
func (s *GameSession) ContinueAfterSummary() UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.World == nil {
		s.Phase = "title"
		return s.buildStateLocked(true)
	}
	s.LastSummary = nil
	s.recentDispatches = nil
	s.Feedback = nil
	s.enterTurnPhaseLocked()
	return s.buildStateLocked(false)
}

// EnableEndlessMode lets a surviving realm continue past Year 50.
func (s *GameSession) EnableEndlessMode() UIState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.World == nil {
		return s.buildStateLocked(true)
	}
	p := s.World.Nations[s.World.PlayerID]
	if !p.Alive {
		s.setFeedbackLocked(false, "A collapsed realm cannot continue in Endless Mode.")
		return s.buildStateLocked(false)
	}
	s.World.EndlessMode = true
	s.World.GameOver = false
	s.setFeedbackLocked(true, "Endless Mode enabled — your chronicle continues!")
	s.enterTurnPhaseLocked()
	return s.buildStateLocked(false)
}

func (s *GameSession) inCouncilLocked() bool {
	if s.World == nil || s.Phase != "council" {
		s.setFeedbackLocked(false, "That action is only available during the Capital Council phase.")
		return false
	}
	return true
}

// ---------------------------------------------------------------------------
// State & Report Builders
// ---------------------------------------------------------------------------

func campaignToDTO(w *game.WorldState, cp *game.Campaign) CampaignDTO {
	supLevel := cp.SupplyLevel
	if supLevel <= 0 {
		supLevel = 100.0
	}
	supMode := cp.SupplyMode
	if supMode != "depot" && supMode != "forage" {
		supMode = "depot"
	}
	return CampaignDTO{
		ID:                cp.ID,
		AttackerID:        cp.AttackerID,
		AttackerName:      w.Nations[cp.AttackerID].ShortName,
		DefenderID:        cp.DefenderID,
		DefenderName:      w.Nations[cp.DefenderID].ShortName,
		Objective:         cp.Objective,
		ObjectiveLabel:    game.FormatObjective(cp.Objective),
		TroopsCommitted:   cp.TroopsCommitted,
		CavalryCommitted:  cp.CavalryCommitted,
		ChariotsCommitted: cp.ChariotsCommitted,
		FleetCommitted:    cp.FleetCommitted,
		Progress:          cp.Progress,
		DistanceYears:     cp.DistanceYears,
		Terrain:           cp.Terrain,
		RulerPresent:      cp.RulerPresent,
		GeneralName:       cp.GeneralName,
		MarchYearsLeft:    cp.MarchYearsLeft,
		DeadOfSickness:    cp.DeadOfSickness,
		SupplyLevel:       game.RoundTo(supLevel, 1),
		SupplyMode:        supMode,
	}
}

func buildPlayerSnapshot(w *game.WorldState, p *game.Nation) *PlayerSnapshot {
	gb := game.EstimateGrainBalance(p, w, 1.0, -1.0)
	greerBD := game.EstimateGreerBreakdown(p, w, 1.0, -1.0)
	doc := game.Doctrines[p.DoctrineID]
	heldMil, heldCiv := p.HeldPrisonerCounts()
	eligMil, eligCiv := p.EligiblePrisonerCounts()
	pCoin, pGrain := p.PrisonerUpkeep()
	forSlaves, restiveSlaves, eligSlaves := p.ForeignSlaveCounts()
	recCoin, recGrain := p.QuoteRecruitCost(1000, p.ServiceTerm)

	grainPrice := game.RoundTo(game.GrainPrice(p, w), 2)
	_, sell20Coin, _, _ := game.QuoteGrainSale(p, w, 20.0)
	_, sell40Coin, _, _ := game.QuoteGrainSale(p, w, 40.0)
	_, sell80Coin, _, _ := game.QuoteGrainSale(p, w, 80.0)

	var deployed, deployedFleet, deployedCav, deployedCh int
	var myCamps, incoming []CampaignDTO
	var rulerCamp *CampaignDTO
	for _, cp := range w.Campaigns {
		dto := campaignToDTO(w, cp)
		if cp.AttackerID == p.ID {
			deployed += cp.TroopsCommitted
			deployedFleet += cp.FleetCommitted
			deployedCav += cp.CavalryCommitted
			deployedCh += cp.ChariotsCommitted
			myCamps = append(myCamps, dto)
			if cp.ID == p.RulerLocation {
				copyDTO := dto
				rulerCamp = &copyDTO
			}
		}
		if cp.DefenderID == p.ID {
			incoming = append(incoming, dto)
		}
	}

	var returning []ReturningArmyDTO
	for _, r := range w.ReturningArmies {
		if r.NationID == p.ID {
			returning = append(returning, ReturningArmyDTO{
				From:      w.Nations[r.From].ShortName,
				Troops:    r.Troops,
				Cavalry:   r.Cavalry,
				Chariots:  r.Chariots,
				Fleet:     r.Fleet,
				YearsLeft: r.YearsLeft,
			})
		}
	}
	cavCoinK, cavGrainK := game.QuoteFastCavalryCost(p, w, 1000)

	locLabel := fmt.Sprintf("In Capital (%s)", p.Capital)
	if p.RulerLocation == "returning" {
		locLabel = fmt.Sprintf("Returning to Capital (%s Governing)", p.Deputy.Titled())
	} else if rulerCamp != nil {
		locLabel = fmt.Sprintf("On Campaign against %s (%s Governing %s)", rulerCamp.DefenderName, p.Deputy.Titled(), p.Capital)
	} else if p.RulerLocation != "capital" {
		locLabel = fmt.Sprintf("On Campaign (%s Governing %s)", p.Deputy.Titled(), p.Capital)
	}

	reformID, reformName := "", ""
	if p.ReformTargetID != nil {
		reformID = *p.ReformTargetID
		reformName = game.Doctrines[reformID].Name
	}

	relSpec := game.Religions[p.Religion.StateReligionID]
	relMult, relNote := game.ReligiousTechModifier(p, p.Tech.Focus)
	faithShares := make([]FaithShareDTO, 0, len(p.Religion.FaithShares))
	for _, rid := range p.Religion.OrderedFaithIDs() {
		sh := p.Religion.FaithShares[rid]
		if sh < 0.005 {
			continue
		}
		rs := game.Religions[rid]
		faithShares = append(faithShares, FaithShareDTO{
			ReligionID: rid,
			Name:       rs.Name,
			ShortName:  rs.ShortName,
			SharePct:   game.RoundTo(sh*100.0, 1),
			IsState:    rid == p.Religion.StateReligionID,
			Adoptable:  rid != p.Religion.StateReligionID && sh >= 0.30,
		})
	}

	var priestHolders []CaptivePriestHolderDTO
	for _, nid := range w.OrderedNationIDs() {
		if cnt := w.GetCapturedPriests(nid, p.ID); cnt > 0 {
			priestHolders = append(priestHolders, CaptivePriestHolderDTO{
				NationID:   nid,
				NationName: w.Nations[nid].ShortName,
				Count:      cnt,
			})
		}
	}

	slaveDrag := game.Clamp((p.SlaveRatio()-0.15)*95.0, 0.0, 52.0)
	syncedGreer := p.Greer
	syncedGreer.SyncWorks(p.ID)
	blockInfo := game.GetNavalBlockadeInfo(p, w)

	provSpecs := w.ProvincesSpecControlledBy(p.ID)
	provDetails := make([]ProvinceInfoDTO, 0, len(provSpecs))
	for _, ps := range provSpecs {
		provDetails = append(provDetails, ProvinceInfoDTO{
			ID:        ps.ID,
			Name:      ps.Name,
			Kind:      ps.Kind,
			KindLabel: game.ProvinceKindLabel(ps.Kind),
		})
	}

	return &PlayerSnapshot{
		ID:                     p.ID,
		Name:                   p.Name,
		ShortName:              p.ShortName,
		Capital:                p.Capital,
		CurrencyName:           p.CurrencyName,
		RegionDesc:             p.RegionDesc,
		SocietyDesc:            p.SocietyDesc,
		Color:                  game.GetNationMapColor(p.ID),
		Alive:                  p.Alive,
		IsCoastal:              p.IsCoastal,
		IsIsland:               p.IsIsland,
		Provinces:              p.Provinces,
		ProvinceNames:          w.ProvincesControlledBy(p.ID),
		ProvinceDetails:        provDetails,
		LastWeather:            p.LastWeather,
		RulerLocation:          p.RulerLocation,
		RulerLocationLabel:     locLabel,
		RulerCampaign:          rulerCamp,
		Treasury:               game.RoundTo(p.Treasury, 1),
		LastCoinNet:            game.RoundTo(p.LastCoinNet, 1),
		CoinPurity:             game.RoundTo(p.CoinPurity*100.0, 1),
		GrainPriceK:            grainPrice,
		GrainStores:            game.RoundTo(p.GrainStores, 1),
		GranaryCapacity:        game.RoundTo(p.GranaryCapacity(), 1),
		Granaries:              p.Granaries,
		MaxGranaries:           game.MaxDedicatedGranaries,
		GranaryBuildCoin:       game.GranaryBuildCoin,
		GranaryBuildGain:       game.GranaryStoragePerComplex,
		GrainSoldThisYear:      game.RoundTo(p.GrainSoldThisYear, 1),
		GrainSell20Coin:        sell20Coin,
		GrainSell40Coin:        sell40Coin,
		GrainSell80Coin:        sell80Coin,
		GrainMarketNote:        game.GrainMarketNote(p, w),
		LastGrainNet:           game.RoundTo(p.LastGrainNet, 1),
		GrainHarvest:           game.RoundTo(gb.Harvest, 1),
		GrainTradeSea:          game.RoundTo(gb.TradeInflow, 1),
		GrainTradePacts:        game.RoundTo(gb.TradePactsGrain, 1),
		GrainTradeCoin:         game.RoundTo(gb.TradePactsCoin, 1),
		GrainFisheries:         game.RoundTo(gb.Fisheries, 1),
		GrainPopNeed:           game.RoundTo(gb.PopNeed, 1),
		GrainArmyNeed:          game.RoundTo(gb.ArmyNeed, 1),
		GrainPrisNeed:          game.RoundTo(gb.PrisonerNeed, 1),
		GrainTotalNeed:         game.RoundTo(gb.TotalNeed, 1),
		GrainEstNet:            game.RoundTo(gb.Net, 1),
		WarDisruptPct:          game.RoundTo(gb.WarDisruptionPct, 0),
		SoilFertility:          game.RoundTo(p.Greer.SoilFertility, 1),
		Forests:                game.RoundTo(p.Greer.Forests, 1),
		MineReserves:           game.RoundTo(p.Greer.MineReserves, 1),
		VirginLand:             game.RoundTo(p.Greer.VirginLand, 1),
		CapitalLevel:           game.RoundTo(syncedGreer.Capital, 1),
		Roads:                  game.RoundTo(syncedGreer.Roads, 1),
		Canals:                 game.RoundTo(syncedGreer.Canals, 1),
		Aqueducts:              game.RoundTo(syncedGreer.Aqueducts, 1),
		Harbors:                game.RoundTo(syncedGreer.Harbors, 1),
		AqueductCoveragePct:    game.RoundTo(game.AqueductCoverage(p)*100.0, 0),
		Waste:                  game.RoundTo(p.Greer.Waste, 1),
		LastProduction:         game.RoundTo(p.Greer.LastProduction, 1),
		LastMaintenance:        game.RoundTo(p.Greer.LastMaintenance, 1),
		LastSurplus:            game.RoundTo(p.Greer.LastSurplus, 1),
		EstProduction:          game.RoundTo(greerBD.Production, 1),
		EstMaintenance:         game.RoundTo(greerBD.Maintenance, 1),
		Works:                  game.ReportOnWorks(w, p),
		EstSurplus:             game.RoundTo(greerBD.Surplus, 1),
		OutAgrarian:            game.RoundTo(greerBD.OutAgrarian, 1),
		OutCraft:               game.RoundTo(greerBD.OutCraft, 1),
		OutCapital:             game.RoundTo(greerBD.OutCapital, 1),
		OutTrade:               game.RoundTo(greerBD.OutTrade, 1),
		StabMult:               game.RoundTo(greerBD.StabMult, 2),
		MaintBase:              game.RoundTo(greerBD.MaintBase, 1),
		MaintComplexity:        game.RoundTo(greerBD.MaintComplexity, 1),
		MaintMilitary:          game.RoundTo(greerBD.MaintMilitary, 1),
		MaintPopStrain:         game.RoundTo(greerBD.MaintPopStrain, 1),
		DepletionOverheadPc:    game.RoundTo(greerBD.DepletionOverheadPct, 0),
		CrisisStreak:           p.Greer.CrisisStreak,
		CollapseStage:          p.Greer.CollapseStage,
		CollapseStageLabel:     chronicle.StageLabel(p.Greer.CollapseStage),
		TotalPop:               game.RoundTo(p.TotalPopulation(), 1),
		Smallholders:           game.RoundTo(p.Smallholders, 1),
		UrbanFree:              game.RoundTo(p.UrbanFree, 1),
		Slaves:                 game.RoundTo(p.Slaves, 1),
		SlaveRatioPct:          game.RoundTo(p.SlaveRatio()*100.0, 1),
		EstateSharePct:         game.RoundTo(p.EstateShare*100.0, 1),
		MonetizationPct:        game.RoundTo(p.Monetization*100.0, 1),
		Stability:              game.RoundTo(p.Stability, 1),
		SlaveUnrest:            game.RoundTo(p.SlaveUnrest, 1),
		AssimilationUnrest:     game.RoundTo(p.AssimilationUnrest, 1),
		Prestige:               game.RoundTo(p.Prestige, 1),
		LastBirthsK:            game.RoundTo(p.LastBirthsK, 1),
		LastDeathsK:            game.RoundTo(p.LastDeathsK, 1),
		HeldMilPrisoners:       heldMil,
		HeldCivPrisonersK:      game.RoundTo(heldCiv, 1),
		EligMilPrisoners:       eligMil,
		EligCivPrisonersK:      game.RoundTo(eligCiv, 1),
		PrisonerCoinUpkeep:     game.RoundTo(pCoin, 1),
		PrisonerGrainUpk:       game.RoundTo(pGrain, 1),
		ForeignSlavesK:         game.RoundTo(forSlaves, 1),
		RestiveSlavesK:         game.RoundTo(restiveSlaves, 1),
		EligSlavesFreeK:        game.RoundTo(eligSlaves, 1),
		Policy:                 p.Policy,
		Tech:                   p.Tech,
		SlaveTechDragPct:       game.RoundTo(slaveDrag, 0),
		RelTechNote:            relNote,
		RelTechMult:            game.RoundTo(relMult, 2),
		DoctrineID:             p.DoctrineID,
		DoctrineName:           doc.Name,
		ReformTargetID:         reformID,
		ReformTargetName:       reformName,
		ReformYearsLeft:        p.ReformYearsLeft,
		StandingTroops:         p.StandingTroops,
		MaxLevyPool:            p.MaxLevyPool(doc),
		SustainableTroops:      p.SustainableTroops(w),
		DeployedTroops:         deployed,
		HomeTroops:             w.HomeTroops(p.ID),
		FastCavalry:            p.FastCavalry,
		MaxFastCavalry:         game.MaxFastCavalry(p, w),
		HomeCavalry:            w.HomeCavalry(p.ID),
		DeployedCavalry:        deployedCav + w.CavalryOnRoadHome(p.ID),
		CavalryCoinPer1K:       cavCoinK,
		CavalryGrainPer1K:      cavGrainK,
		HasHorseTrade:          game.HasHorseTradePartner(p, w),
		Chariots:               p.Chariots,
		MaxChariots:            game.MaxChariots(p),
		HomeChariots:           w.HomeChariots(p.ID),
		DeployedChariots:       deployedCh + w.ChariotsOnRoadHome(p.ID),
		ReturningTroops:        w.TroopsOnRoadHome(p.ID),
		ReturningArmies:        returning,
		DeployedFleet:          deployedFleet,
		HomeFleet:              w.FleetAtHome(p.ID),
		SoldiersPerShip:        game.SoldiersPerShip,
		ArmyTraining:           game.RoundTo(p.ArmyTraining, 1),
		DrillCeiling:           game.RoundTo(game.DrillCeiling(p), 0),
		Fleet:                  p.Fleet,
		Fortifications:         game.RoundTo(p.Fortifications, 1),
		ServiceTerm:            p.ServiceTerm,
		ShortTermTroops:        p.ShortTermTroopCount(),
		CareerTroops:           p.CareerTroopCount(),
		AvgServiceYears:        game.RoundTo(p.AverageServiceYears(), 1),
		VeteranBonusPct:        game.RoundTo(p.VeteranCombatBonus()*100.0, 0),
		LastShortTermMuster:    p.LastShortTermMustered,
		LastCareerRetired:      p.LastCareerRetired,
		RecruitCoinPer1K:       game.RoundTo(recCoin, 1),
		RecruitGrainPer1K:      game.RoundTo(recGrain, 1),
		UpkeepCoinPer1K:        doc.UpkeepCoinPerK,
		UpkeepGrainPer1K:       doc.UpkeepGrainPerK,
		MilitiaTroops:          p.MilitiaTroops,
		MilitiaRaised:          p.MilitiaRaisedThisYear,
		MilitiaThreatObj:       game.MilitiaThreat(w, p.ID),
		MilitiaCapProvince:     p.EstimateMilitiaCapability("conquer_border"),
		MilitiaCapCapital:      p.EstimateMilitiaCapability("besiege_capital"),
		General:                p.General,
		Deputy:                 p.Deputy,
		MyCampaigns:            myCamps,
		IncomingCampaigns:      incoming,
		BlockadeSeverityPct:    game.RoundTo(blockInfo.Severity*100.0, 0),
		BlockaderName:          blockInfo.BlockaderName,
		BlockaderFleet:         blockInfo.BlockaderFleet,
		BlockadeShipsNeeded:    blockInfo.ShipsNeededToLift,
		BlockadeSortieOdds:     blockInfo.SortieOdds,
		StateReligionID:        p.Religion.StateReligionID,
		StateReligionName:      relSpec.Name,
		StateReligionShort:     relSpec.ShortName,
		StateReligionDesc:      relSpec.Description,
		Monotheistic:           relSpec.Monotheistic,
		Intolerant:             relSpec.Intolerant,
		ScholarRelation:        relSpec.ScholarRelation,
		BattleFervorPct:        game.RoundTo(relSpec.BattleFervor*100.0, 0),
		SeasonalBeliefPct:      game.RoundTo(relSpec.SeasonalBelief*100.0, 0),
		PriesthoodName:         p.Religion.PriesthoodName,
		ReligiousPolicy:        p.Religion.Policy,
		PatronizeCost:          game.RoundTo(p.Religion.PatronizeAnnualCost(), 0),
		PriesthoodInfluence:    game.RoundTo(p.Religion.PriesthoodInfluence, 1),
		PriesthoodSatisfaction: game.RoundTo(p.Religion.PriesthoodSatisfaction, 1),
		TempleNetwork:          game.RoundTo(p.Religion.TempleNetwork, 1),
		TempleWealth:           game.RoundTo(p.Religion.TempleWealth, 1),
		LastPopularOfferings:   game.RoundTo(p.Religion.LastPopularOfferings, 1),
		RitesHeldThisYear:      p.Religion.RitesHeldThisYear,
		PendingRequest:         p.Religion.PendingRequest,
		FaithShares:            faithShares,
		CaptivePriestsTotal:    w.TotalCapturedPriestsOf(p.ID),
		CaptivePriestsHolders:  priestHolders,
		TurnActionsUsed:        slices.Clone(w.TurnActionsUsed),
	}
}

func buildNationReports(w *game.WorldState, p *game.Nation) []NationReport {
	out := make([]NationReport, 0, len(w.Nations))
	for _, nid := range w.OrderedNationIDs() {
		n := w.Nations[nid]
		gb := game.EstimateGrainBalance(n, w, 1.0, -1.0)
		doc := game.Doctrines[n.DoctrineID]
		relSpec := game.Religions[n.Religion.StateReligionID]
		faithRel := "Rival Faith"
		if n.Religion.StateReligionID == p.Religion.StateReligionID {
			faithRel = "Same Faith"
		} else if game.ReligionsShareParent(n.Religion.StateReligionID, p.Religion.StateReligionID) {
			faithRel = "Sister Branch"
		}

		var warsWith, alliesWith []string
		for _, e := range w.EnemiesOf(nid) {
			warsWith = append(warsWith, w.Nations[e].ShortName)
		}
		for _, a := range w.AlliesOf(nid) {
			if st := w.AllianceStrain(nid, a); st > 0 {
				alliesWith = append(alliesWith, fmt.Sprintf("%s (Undermined %dy)", w.Nations[a].ShortName, st))
			} else {
				alliesWith = append(alliesWith, w.Nations[a].ShortName)
			}
		}

		isTrib := false
		tribAmt := 0.0
		if info, ok := w.Tributes[nid]; ok && info.Overlord == p.ID {
			isTrib = true
			tribAmt = info.Amount
		}

		rep := NationReport{
			ID:                     n.ID,
			Name:                   n.Name,
			ShortName:              n.ShortName,
			Capital:                n.Capital,
			CurrencyName:           n.CurrencyName,
			RegionDesc:             n.RegionDesc,
			SocietyDesc:            n.SocietyDesc,
			Color:                  game.GetNationMapColor(n.ID),
			IsPlayer:               nid == p.ID,
			Alive:                  n.Alive,
			IsCoastal:              n.IsCoastal,
			Provinces:              n.Provinces,
			ProvinceNames:          w.ProvincesControlledBy(n.ID),
			TotalPop:               game.RoundTo(n.TotalPopulation(), 1),
			Smallholders:           game.RoundTo(n.Smallholders, 1),
			UrbanFree:              game.RoundTo(n.UrbanFree, 1),
			Slaves:                 game.RoundTo(n.Slaves, 1),
			SlaveRatioPct:          game.RoundTo(n.SlaveRatio()*100.0, 1),
			Treasury:               game.RoundTo(n.Treasury, 1),
			LastCoinNet:            game.RoundTo(n.LastCoinNet, 1),
			GrainStores:            game.RoundTo(n.GrainStores, 1),
			GranaryCapacity:        game.RoundTo(n.GranaryCapacity(), 1),
			GrainEstNet:            game.RoundTo(gb.Net, 1),
			CapitalLevel:           game.RoundTo(n.Greer.Capital, 1),
			LastProduction:         game.RoundTo(n.Greer.LastProduction, 1),
			LastMaintenance:        game.RoundTo(n.Greer.LastMaintenance, 1),
			LastSurplus:            game.RoundTo(n.Greer.LastSurplus, 1),
			SoilFertility:          game.RoundTo(n.Greer.SoilFertility, 1),
			Forests:                game.RoundTo(n.Greer.Forests, 1),
			MineReserves:           game.RoundTo(n.Greer.MineReserves, 1),
			CollapseStage:          n.Greer.CollapseStage,
			CollapseLabel:          chronicle.StageLabel(n.Greer.CollapseStage),
			Stability:              game.RoundTo(n.Stability, 1),
			SlaveUnrest:            game.RoundTo(n.SlaveUnrest, 1),
			Prestige:               game.RoundTo(n.Prestige, 1),
			StandingTroops:         n.StandingTroops,
			FastCavalry:            n.FastCavalry,
			Chariots:               n.Chariots,
			Fleet:                  n.Fleet,
			Fortifications:         game.RoundTo(n.Fortifications, 1),
			ArmyTraining:           game.RoundTo(n.ArmyTraining, 1),
			DoctrineID:             n.DoctrineID,
			DoctrineName:           doc.Name,
			Friendliness:           n.Friendliness,
			Warlikeness:            n.Warlikeness,
			Industriousness:        n.Industriousness,
			Guile:                  n.Guile,
			Attractiveness:         n.Attractiveness,
			FaithName:              relSpec.Name,
			FaithShortName:         relSpec.ShortName,
			FaithRelation:          faithRel,
			PriesthoodName:         n.Religion.PriesthoodName,
			PriesthoodInfluence:    game.RoundTo(n.Religion.PriesthoodInfluence, 1),
			PriesthoodSatisfaction: game.RoundTo(n.Religion.PriesthoodSatisfaction, 1),
			TempleNetwork:          game.RoundTo(n.Religion.TempleNetwork, 1),
			TempleWealth:           game.RoundTo(n.Religion.TempleWealth, 1),
			WarsWith:               warsWith,
			AlliesWith:             alliesWith,
			IsTributary:            isTrib,
			TributeAmount:          tribAmt,
		}
		if by := w.Nations[n.ConqueredBy]; by != nil {
			rep.ConqueredBy = by.ShortName
		}

		if nid != p.ID {
			rep.Relation = w.Relations[p.ID][nid]
			rep.AtWar = w.AtWar(p.ID, nid)
			rep.HasTrade = w.HasTradePact(p.ID, nid)
			if n.Alive {
				tr := game.EvaluateTradeWith(w, p.ID, nid)
				rep.TradeGrainFlow = tr.GrainFlow
				rep.TradeMerchCoin = tr.MerchCoin
				rep.TradeGrainCoin = tr.GrainCoin
				rep.TradeNetCoin = tr.NetCoin
				rep.TradeSummary = tr.Summary
				rep.TradeShortTag = tr.ShortTag
				rep.GrainSituation = tr.GrainSituation
			}
			rep.IsAllied = w.IsAllied(p.ID, nid)
			rep.TruceYears = w.TruceYears(p.ID, nid)
			rep.FailedAttacksOnUs = n.FailedAttacksOn(p.ID)
			rep.OurFaithThere = game.RoundTo(n.Religion.FaithShares[p.Religion.StateReligionID]*100.0, 0)
			rep.TheirFaithHere = game.RoundTo(p.Religion.FaithShares[n.Religion.StateReligionID]*100.0, 0)
			if n.Religion.StateReligionID == p.Religion.StateReligionID {
				rep.OurFaithThere, rep.TheirFaithHere = 0, 0 // one faith: nothing to tell apart
			}
			rep.TempleSway = game.RoundTo(n.Religion.PriesthoodInfluence, 0)
			rep.GiftUsed = slices.Contains(w.TurnActionsUsed, "gift:"+nid)
			rep.CovertUsed = slices.Contains(w.TurnActionsUsed, "covert:"+nid)
			rep.ExchangeUsed = slices.Contains(w.TurnActionsUsed, "exchange:"+nid)

			// Route & transit info
			route := game.GetRouteInfo(p.ID, nid)
			rep.IsDirectNeighbor = game.IsDirectNeighbor(p.ID, nid)
			rep.RouteKind = route.Route
			rep.RouteTerrain = route.Terrain
			rep.RouteDistance = route.Distance
			rep.RouteNeedsSea = route.NeedsSea
			if frontier, province, ok := w.FrontierRoute(p.ID, nid); ok {
				rep.FrontierProvince, rep.FrontierTerrain = province, frontier.Terrain
			}
			rep.MilitiaBorder = n.EstimateMilitiaCapability("conquer_border").MaxTroops
			rep.MilitiaCapital = n.EstimateMilitiaCapability("besiege_capital").MaxTroops
			if rep.IsDirectNeighbor {
				rep.RouteDesc = fmt.Sprintf("%s (%s, %s)", route.Route, game.MarchWords(route), route.Terrain)
			} else {
				tRoutes := game.FindTransitRoutes(p.ID, nid, true)
				var via []string
				for _, r := range tRoutes {
					if len(r.TransitIDs) > 0 {
						midID := r.TransitIDs[0]
						mid := w.Nations[midID]
						allowed, reason := game.EvaluateTransitPermission(w, p.ID, nid, midID)
						via = append(via, fmt.Sprintf("%s (%s)", mid.ShortName, game.MarchWords(r)))
						rep.TransitOptions = append(rep.TransitOptions, TransitOptionDTO{
							TransitID:   midID,
							TransitName: mid.ShortName,
							Route:       r.Route,
							Terrain:     r.Terrain,
							Distance:    r.Distance,
							NeedsSea:    r.NeedsSea,
							WillAllow:   allowed,
							Reason:      reason,
						})
					}
				}
				rep.RouteDesc = "via " + strings.Join(via, " or ")
			}

			// Captives
			rep.PlayerHoldsMil = w.GetMilitaryPrisoners(p.ID, nid)
			rep.TargetHoldsMil = w.GetMilitaryPrisoners(nid, p.ID)
			rep.PlayerHoldsCiv = game.RoundTo(w.GetCivilianCaptives(p.ID, nid), 1)
			rep.TargetHoldsCiv = game.RoundTo(w.GetCivilianCaptives(nid, p.ID), 1)
			rep.PlayerHoldsPriests = w.GetCapturedPriests(p.ID, nid)
			rep.TargetHoldsPriests = w.GetCapturedPriests(nid, p.ID)
			rep.HasCaptives = (rep.PlayerHoldsMil+rep.TargetHoldsMil+rep.PlayerHoldsPriests+rep.TargetHoldsPriests) > 0 ||
				(rep.PlayerHoldsCiv+rep.TargetHoldsCiv) > 0.01

			if n.Alive {
				if rep.AtWar {
					pe := game.EvaluatePeaceWillingness(w, p.ID, nid, 0.0)
					rep.PeaceEval = &pe
				}

				thirds := game.EligibleThirdParties(w, p.ID, nid)
				for _, tp := range thirds {
					tn := w.Nations[tp.NationID]
					rep.ThirdParties = append(rep.ThirdParties, ThirdPartyDTO{
						NationID:   tp.NationID,
						NationName: tn.ShortName,
						TieLabel:   tp.TieLabel,
						MutualRel:  w.Relations[nid][tp.NationID],
						Stability:  game.RoundTo(tn.Stability, 0),
						StrainYrs:  w.AllianceStrain(nid, tp.NationID),
					})
				}

				for _, opID := range game.CovertOpOrder {
					odds := game.EstimateCovertOdds(w, p.ID, nid, opID)
					spec := game.CovertOps[opID]
					// One rule, stated in the engine, for the browser, the terminal and the computer-run realms.
					avail, unavail := game.CovertOpAvailable(w, p.ID, nid, opID)
					rep.CovertOps = append(rep.CovertOps, CovertOpEvalDTO{
						ID:              opID,
						Name:            spec.Name,
						Desc:            spec.Desc,
						Cost:            odds.Cost,
						SuccessPct:      game.RoundTo(odds.SuccessChance*100.0, 0),
						DetectSuccessPc: game.RoundTo(odds.DetectOnSuccess*100.0, 0),
						DetectFailPct:   game.RoundTo(odds.DetectOnFail*100.0, 0),
						Available:       avail,
						UnavailableNote: unavail,
						Factors:         odds.Factors,
					})
				}

				if rep.HasCaptives {
					for _, mID := range game.PrisonerExchangeOrder {
						ev := game.EvaluatePrisonerExchange(w, p.ID, nid, mID)
						meta := game.PrisonerExchangeModes[mID]
						rep.PrisonerModes = append(rep.PrisonerModes, PrisonerModeEvalDTO{
							ID:              mID,
							Name:            meta.Name,
							Desc:            meta.Desc,
							Possible:        ev.Possible,
							Accepted:        ev.Accepted,
							RansomCoin:      ev.RansomCoin,
							PlayerPaysCoin:  ev.PlayerPaysCoin,
							MilToPlayer:     ev.MilToPlayer,
							MilToTarget:     ev.MilToTarget,
							CivToPlayer:     ev.CivToPlayer,
							CivToTarget:     ev.CivToTarget,
							PriestsToPlayer: ev.PriestsToPlayer,
							PriestsToTarget: ev.PriestsToTarget,
						})
					}
				}
			}
		}
		out = append(out, rep)
	}
	return out
}

func buildCatalogs() *CatalogsDTO {
	initNations := game.CreateInitialNations()
	setupNations := make([]SetupNationDTO, 0, len(game.NationOrder))
	for _, nid := range game.NationOrder {
		n := initNations[nid]
		doc := game.Doctrines[n.DoctrineID]
		defRel := game.InitDefaultReligion(nid)
		relSpec := game.Religions[defRel.StateReligionID]
		setupNations = append(setupNations, SetupNationDTO{
			ID:              nid,
			Name:            n.Name,
			ShortName:       n.ShortName,
			Capital:         n.Capital,
			CurrencyName:    n.CurrencyName,
			RegionDesc:      n.RegionDesc,
			SocietyDesc:     n.SocietyDesc,
			Color:           game.GetNationMapColor(nid),
			TotalPop:        game.RoundTo(n.TotalPopulation(), 0),
			SlavePct:        game.RoundTo(n.SlaveRatio()*100.0, 0),
			MonetizedPct:    game.RoundTo(n.Monetization*100.0, 0),
			Soil:            game.RoundTo(n.Greer.SoilFertility, 0),
			CapitalLevel:    game.RoundTo(n.Greer.Capital, 0),
			Provinces:       n.Provinces,
			NativeDoctrine:  n.DoctrineID,
			DoctrineName:    doc.Name,
			FaithName:       relSpec.ShortName,
			FaithInfluence:  game.RoundTo(defRel.PriesthoodInfluence, 0),
			Attractiveness:  n.Attractiveness,
			Friendliness:    n.Friendliness,
			Warlikeness:     n.Warlikeness,
			Industriousness: n.Industriousness,
			Guile:           n.Guile,
		})
	}
	doctrines := make([]game.MilitaryDoctrine, 0, len(game.DoctrineOrder))
	for _, did := range game.DoctrineOrder {
		doctrines = append(doctrines, game.Doctrines[did])
	}
	return &CatalogsDTO{
		WorldOverview:  game.WorldOverview,
		SetupNations:   setupNations,
		Doctrines:      doctrines,
		DeputyPool:     slices.Clone(game.DeputyCandidatePool),
		GeneralPool:    slices.Clone(game.GeneralCandidatePool),
		PatronageCosts: game.PatronageCosts,
	}
}
