package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"kalyria/internal/game"
	"kalyria/internal/web"
)

// CampaignDraft holds the ruler's in-progress campaign orders inside Marshal -> Campaigns.
type CampaignDraft struct {
	TargetID     string
	TransitID    string
	Objective    string
	Troops       int
	Fleet        int
	RulerLeads   bool
	ForcePassage bool
}

// App is the shared pure-Go desktop presenter that drives *web.GameSession and produces
// platform-independent Screen descriptions for the native Windows (Win32) and macOS (AppKit) UIs.
type App struct {
	Session *web.GameSession
	SaveDir string

	state    web.UIState
	catalogs *web.CatalogsDTO

	// Title setup state
	setupNation   string
	setupDoctrine string
	setupRuler    string

	// In-game navigation
	door         string // "", "steward", "scholars", "marshal", "envoys", "temple"
	sub          string // subpage inside a council door
	envoyID      string // selected foreign realm ID inside Envoys
	thirdPartyID string // selected third-party realm for covert undermine_alliance
	overlay      string // "", "overview", "chronicle", "save", "help"
	briefAll     bool
	summaryTab   string // "story", "battles", "deltas", "world"

	// Form inputs & campaign planner
	camp           CampaignDraft
	saveFilename   string
	militiaInput   string
	armedAction    string // two-click confirmation for irreversible actions (e.g. declare war)
	lastInfoBanner string
}

// NewApp constructs a desktop App, optionally loading an existing save file.
func NewApp(saveDir, loadPath string, seed *int64) (*App, error) {
	if saveDir == "" {
		saveDir = "saves"
	}
	sess, err := web.NewGameSession(saveDir, "maps", loadPath, seed)
	if err != nil {
		return nil, err
	}
	sess.CanSaveFile = true

	st := sess.State(true)
	a := &App{
		Session:       sess,
		SaveDir:       saveDir,
		state:         st,
		catalogs:      st.Catalogs,
		setupNation:   "thalassos",
		setupDoctrine: "",
		summaryTab:    "story",
	}
	if a.catalogs != nil && len(a.catalogs.SetupNations) > 0 {
		a.setupNation = a.catalogs.SetupNations[0].ID
		a.setupDoctrine = a.catalogs.SetupNations[0].NativeDoctrine
	}
	a.syncAfterState()
	return a, nil
}

// State returns the latest web.UIState snapshot.
func (a *App) State() web.UIState {
	return a.state
}

// Refresh re-reads the current session state.
func (a *App) Refresh() {
	a.state = a.Session.State(a.catalogs == nil)
	if a.state.Catalogs != nil {
		a.catalogs = a.state.Catalogs
	}
	a.syncAfterState()
}

func (a *App) syncAfterState() {
	if a.state.Catalogs != nil {
		a.catalogs = a.state.Catalogs
	}
	if a.state.Phase != "council" {
		a.door = ""
		a.sub = ""
		a.envoyID = ""
		a.armedAction = ""
	}
	if a.state.Phase == "prompt" && a.state.PendingPrompt != nil && a.state.PendingPrompt.Kind == "militia" {
		if a.militiaInput == "" {
			def := a.state.PendingPrompt.MilitiaMax / 2
			if def < 200 && a.state.PendingPrompt.MilitiaMax >= 200 {
				def = a.state.PendingPrompt.MilitiaMax
			}
			a.militiaInput = strconv.Itoa(def)
		}
	} else {
		a.militiaInput = ""
	}
	if a.state.Player != nil && a.saveFilename == "" {
		a.saveFilename = fmt.Sprintf("%s_yr%d.json", a.state.Player.ID, a.state.WorldMeta.Year)
	}
	a.ensureValidCampaignDraft()
}

func (a *App) ensureValidCampaignDraft() {
	if a.state.Player == nil {
		return
	}
	p := a.state.Player
	aliveTargets := a.aliveForeignNations()
	if len(aliveTargets) == 0 {
		a.camp.TargetID = ""
		return
	}
	found := false
	for _, n := range aliveTargets {
		if n.ID == a.camp.TargetID {
			found = true
			break
		}
	}
	if !found {
		// Pick first non-truce target if available
		a.camp.TargetID = aliveTargets[0].ID
		for _, n := range aliveTargets {
			if n.TruceYears == 0 {
				a.camp.TargetID = n.ID
				break
			}
		}
	}
	if a.camp.Objective == "" {
		a.camp.Objective = "raid"
	}
	if a.camp.Troops <= 0 || a.camp.Troops > p.HomeTroops {
		a.camp.Troops = defaultTroopsChoice(p.HomeTroops)
	}
	if a.camp.Fleet < 0 || a.camp.Fleet > p.HomeFleet {
		a.camp.Fleet = 0
	}
	tgt := a.nationByID(a.camp.TargetID)
	if tgt != nil && !tgt.IsDirectNeighbor && len(tgt.TransitOptions) > 0 {
		validTransit := false
		for _, tr := range tgt.TransitOptions {
			if tr.TransitID == a.camp.TransitID {
				validTransit = true
				break
			}
		}
		if !validTransit {
			a.camp.TransitID = tgt.TransitOptions[0].TransitID
		}
	} else {
		a.camp.TransitID = ""
	}
}

func defaultTroopsChoice(home int) int {
	if home < 200 {
		return 0
	}
	half := (home / 2 / 100) * 100
	if half < 200 {
		return home
	}
	return half
}

// ListSaveFiles returns sorted JSON save files inside SaveDir.
func (a *App) ListSaveFiles() []string {
	entries, err := os.ReadDir(a.SaveDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		out = append(out, filepath.Join(a.SaveDir, e.Name()))
	}
	sort.Strings(out)
	return out
}

// LoadSaveFile loads a Kalyria JSON save file into the active session.
func (a *App) LoadSaveFile(path string) error {
	sess, err := web.NewGameSession(a.SaveDir, "maps", path, a.Session.DefaultSeed)
	if err != nil {
		a.lastInfoBanner = fmt.Sprintf("Could not load %s: %v", filepath.Base(path), err)
		return err
	}
	sess.CanSaveFile = true
	a.Session.Close()
	a.Session = sess
	a.door = ""
	a.sub = ""
	a.envoyID = ""
	a.overlay = ""
	a.saveFilename = ""
	a.lastInfoBanner = ""
	a.Refresh()
	return nil
}

// ClickMap handles a click on a realm polygon on the rendered Kalyria map.
func (a *App) ClickMap(ownerID string) bool {
	if ownerID == "" {
		return false
	}
	if a.state.Phase == "title" {
		if a.setupNation != ownerID {
			a.Dispatch("setup_nation", ownerID, "")
			return true
		}
		return false
	}
	if a.state.Phase == "council" && a.state.Player != nil {
		if ownerID == a.state.Player.ID {
			a.overlay = "overview"
			return true
		}
		if n := a.nationByID(ownerID); n != nil && n.Alive {
			a.overlay = ""
			a.door = "envoys"
			a.envoyID = ownerID
			a.sub = "audience"
			return true
		}
	}
	return false
}

// Dispatch processes a native widget command or menu action and updates App state.
func (a *App) Dispatch(action, arg, arg2 string) {
	a.lastInfoBanner = ""
	if action != "diplomacy" && action != "new_game_confirm" {
		a.armedAction = ""
	}

	switch action {
	// --- Menu / Navigation ---
	case "back":
		a.handleBack()
	case "overlay":
		if a.overlay == arg {
			a.overlay = ""
		} else {
			a.overlay = arg
			if arg == "save" && a.state.Player != nil && a.state.WorldMeta != nil {
				a.saveFilename = fmt.Sprintf("%s_yr%d.json", a.state.Player.ID, a.state.WorldMeta.Year)
			}
		}
	case "door":
		a.overlay = ""
		a.door = arg
		a.sub = arg2
		if a.door == "envoys" && arg2 != "" {
			if n := a.nationByID(arg2); n != nil && !n.IsPlayer {
				a.envoyID = arg2
				a.sub = "audience"
			}
		}
	case "sub":
		a.sub = arg
	case "envoy_select":
		a.envoyID = arg
		a.sub = "audience"
		a.thirdPartyID = ""
	case "third_party":
		a.thirdPartyID = arg
	case "toggle_brief_all":
		a.briefAll = !a.briefAll
	case "summary_tab":
		a.summaryTab = arg
	case "return_title":
		a.Session.Close()
		a.door = ""
		a.sub = ""
		a.envoyID = ""
		a.overlay = ""
		a.saveFilename = ""
		a.Refresh()

	// --- Title & Setup ---
	case "setup_nation":
		a.setupNation = arg
		if a.catalogs != nil {
			for _, n := range a.catalogs.SetupNations {
				if n.ID == arg {
					a.setupDoctrine = n.NativeDoctrine
					break
				}
			}
		}
	case "setup_doctrine":
		a.setupDoctrine = arg
	case "setup_ruler":
		a.setupRuler = arg
	case "start_game":
		a.Session.RulerName = a.setupRuler
		a.state = a.Session.StartNewGame(a.setupNation, a.setupDoctrine, nil)
		a.overlay = ""
		a.door = ""
		a.sub = ""
		a.saveFilename = ""
		a.syncAfterState()
	case "load_save":
		_ = a.LoadSaveFile(arg)

	// --- Save File Dialog ---
	case "save_filename":
		a.saveFilename = arg
	case "save_copy":
		a.state = a.Session.SaveGame(a.saveFilename)
		a.syncAfterState()
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.overlay = ""
		}

	// --- Domestic & Steward ---
	case "policy":
		a.state = a.Session.SetDomesticPolicy(arg, arg2)
		a.syncAfterState()
	case "domestic":
		if arg2 != "" {
			a.state = a.Session.DomesticAction(arg, arg2)
		} else {
			a.state = a.Session.DomesticAction(arg)
		}
		a.syncAfterState()
	case "buy_grain":
		if v, err := strconv.ParseFloat(arg, 64); err == nil {
			a.state = a.Session.BuyGrain(v)
			a.syncAfterState()
		}
	case "sell_grain":
		if v, err := strconv.ParseFloat(arg, 64); err == nil {
			a.state = a.Session.SellGrain(v)
			a.syncAfterState()
		}

	// --- Scholars ---
	case "tech_focus":
		a.state = a.Session.SetTech(arg, "")
		a.syncAfterState()
	case "tech_patronage":
		a.state = a.Session.SetTech("", arg)
		a.syncAfterState()

	// --- Military & Campaigns ---
	case "military":
		amt, _ := strconv.Atoi(arg2)
		a.state = a.Session.MilitaryAction(arg, amt, arg2)
		a.syncAfterState()
	case "camp_target":
		a.camp.TargetID = arg
		a.camp.TransitID = ""
		a.camp.ForcePassage = false
		a.ensureValidCampaignDraft()
	case "camp_transit":
		a.camp.TransitID = arg
	case "camp_objective":
		a.camp.Objective = arg
	case "camp_troops":
		if v, err := strconv.Atoi(arg); err == nil {
			a.camp.Troops = v
		}
	case "camp_fleet":
		if v, err := strconv.Atoi(arg); err == nil {
			a.camp.Fleet = v
		}
	case "camp_ruler":
		a.camp.RulerLeads = !a.camp.RulerLeads
	case "camp_force":
		a.camp.ForcePassage = !a.camp.ForcePassage
	case "launch_campaign":
		a.state = a.Session.LaunchCampaign(
			a.camp.TargetID,
			a.camp.Objective,
			a.camp.Troops,
			a.camp.Fleet,
			a.camp.RulerLeads,
			a.camp.TransitID,
			a.camp.ForcePassage,
		)
		a.syncAfterState()

	// --- Diplomacy, Prisoners, Covert ---
	case "diplomacy":
		if arg2 == "declare_war" {
			key := "war:" + arg
			if a.armedAction != key {
				a.armedAction = key
				a.lastInfoBanner = "Click 'Confirm Declaration of War' again to commit the realm to open war."
				return
			}
			a.armedAction = ""
		}
		a.state = a.Session.DiplomacyAction(arg, arg2)
		a.syncAfterState()
	case "prisoner_exchange":
		a.state = a.Session.PrisonerExchange(arg, arg2)
		a.syncAfterState()
	case "covert":
		tp := a.thirdPartyID
		if arg2 != "undermine_alliance" {
			tp = ""
		}
		a.state = a.Session.CovertAction(arg, arg2, tp)
		a.syncAfterState()

	// --- Temple & Religion ---
	case "religion":
		accept := arg2 == "accept"
		a.state = a.Session.ReligionAction(arg, arg2, accept)
		a.syncAfterState()

	// --- Turn Flow ---
	case "end_year":
		a.overlay = ""
		a.summaryTab = "story"
		a.state = a.Session.EndYear()
		a.syncAfterState()
	case "field_camp":
		a.overlay = ""
		a.summaryTab = "story"
		a.state = a.Session.FieldCampChoice(arg)
		a.syncAfterState()
	case "prompt_bool":
		a.state = a.Session.RespondPrompt(arg == "true", 0, "")
		a.syncAfterState()
	case "prompt_militia_input":
		a.militiaInput = arg
	case "prompt_militia":
		amt, _ := strconv.Atoi(strings.TrimSpace(arg))
		if arg == "input" {
			amt, _ = strconv.Atoi(strings.TrimSpace(a.militiaInput))
		}
		a.state = a.Session.RespondPrompt(amt >= 200, amt, "")
		a.syncAfterState()
	case "prompt_tactic":
		a.state = a.Session.RespondPrompt(false, 0, arg)
		a.syncAfterState()
	case "continue_summary":
		a.overlay = ""
		a.state = a.Session.ContinueAfterSummary()
		a.syncAfterState()
	case "endless_mode":
		a.overlay = ""
		a.state = a.Session.EnableEndlessMode()
		a.syncAfterState()
	}
}

func (a *App) handleBack() {
	if a.overlay != "" {
		a.overlay = ""
		return
	}
	if a.door == "envoys" && a.envoyID != "" {
		if a.sub != "" && a.sub != "audience" {
			a.sub = "audience"
			return
		}
		a.envoyID = ""
		a.sub = ""
		return
	}
	if a.sub != "" {
		a.sub = ""
		return
	}
	if a.door != "" {
		a.door = ""
		return
	}
}

func (a *App) aliveForeignNations() []web.NationReport {
	var out []web.NationReport
	for _, n := range a.state.Nations {
		if !n.IsPlayer && n.Alive {
			out = append(out, n)
		}
	}
	return out
}

func (a *App) nationByID(id string) *web.NationReport {
	for i := range a.state.Nations {
		if a.state.Nations[i].ID == id {
			return &a.state.Nations[i]
		}
	}
	return nil
}

func (a *App) hasActionUsed(tag string) bool {
	if a.state.Player == nil {
		return false
	}
	return slices.Contains(a.state.Player.TurnActionsUsed, tag)
}

func (a *App) currentPicture(name string) (svg, alt string) {
	if name != "" {
		if s, _, ok := a.Session.Picture(name); ok {
			altText := ""
			if dto, ok2 := a.state.Pictures[name]; ok2 {
				altText = dto.Alt
			}
			return s, altText
		}
	}
	return CrestSVG(), "Bronze crest of Kalyria."
}

// World returns the active *game.WorldState (nil on title).
func (a *App) World() *game.WorldState {
	return a.Session.World
}
