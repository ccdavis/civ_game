package desktop

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"kalyria/internal/art"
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
	battlePicIdx int // which battle's picture to show on multi-battle summary screens

	// Form inputs & campaign planner
	camp           CampaignDraft
	saveFilename   string
	militiaInput   string
	armedAction    string // two-click confirmation for irreversible actions
	lastInfoBanner string
	dirty          bool // unsaved gameplay changes since start/load/save

	// Interactive desktop polish (pre-end-year warnings, grave-order confirms, battle dispatches)
	interactive       bool
	pendingDispatches []web.BattleDispatchDTO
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

// HasUnsavedProgress reports whether an active game has changes not yet saved to disk.
func (a *App) HasUnsavedProgress() bool {
	return a.state.Player != nil && a.dirty
}

// SetInteractive enables interactive pre-end-year warnings, grave-order confirmations,
// and immediate battle aftermath dispatch cards (used by the native desktop UIs).
func (a *App) SetInteractive(enabled bool) {
	a.interactive = enabled
}

// HasPendingDispatch reports whether an immediate battle aftermath dispatch is awaiting dismissal.
func (a *App) HasPendingDispatch() bool {
	return len(a.pendingDispatches) > 0
}

// SundialScreen builds the classical hemicycle sundial interlude screen shown as the seasons turn.
func (a *App) SundialScreen(year, season, step int, stage string) Screen {
	if season < 0 {
		season = 0
	}
	if season > 3 {
		season = 3
	}
	if stage == "" {
		stage = art.SeasonStage[season]
	}
	nation := ""
	if a.state.Player != nil {
		nation = a.state.Player.ID
	}
	sd := art.Sundial{
		Nation: nation,
		Year:   year,
		Season: season,
		Step:   step,
		Stage:  stage,
	}
	var seasonLine []string
	for i, nm := range art.SeasonNames {
		if i == season {
			seasonLine = append(seasonLine, "["+strings.ToUpper(nm)+"]")
		} else {
			seasonLine = append(seasonLine, nm)
		}
	}
	sc := Screen{
		WindowTitle:    fmt.Sprintf("Kalyria — Year %d (%s)", year, art.SeasonNames[season]),
		Title:          fmt.Sprintf("Year %d — %s", year, art.SeasonNames[season]),
		Subtitle:       stage,
		StatusBar:      strings.Join(seasonLine, "  >  "),
		ShowMap:        false,
		PictureSVG:     sd.SVG(),
		PictureAlt:     sd.Words(),
		World:          a.World(),
		InGame:         a.state.Player != nil,
		CanSave:        false,
		PrimaryLabel:   "&Skip",
		PrimaryAction:  "skip_sundial",
		PrimaryDefault: true,
		Widgets: []Widget{
			{
				Kind:  WidgetAlert,
				Label: fmt.Sprintf("Turning of the Year — %s", art.SeasonNames[season]),
				Text:  fmt.Sprintf("%s\n\n%s", stage, strings.Join(seasonLine, "  ›  ")),
			},
			{
				Kind: WidgetText,
				Text: sd.Words(),
			},
		},
	}
	return sc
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
		if a.overlay == "end_year_warn" {
			a.overlay = ""
		}
	}
	if a.state.Phase == "council" || a.state.Phase == "title" {
		a.pendingDispatches = nil
	} else if a.interactive && len(a.state.BattleDispatches) > 0 {
		a.pendingDispatches = append([]web.BattleDispatchDTO(nil), a.state.BattleDispatches...)
	}
	if a.state.Phase != "summary" {
		a.battlePicIdx = 0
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
	if a.state.Player != nil && a.state.WorldMeta != nil && a.saveFilename == "" {
		a.saveFilename = fmt.Sprintf("%s_yr%d.json", a.state.Player.ID, a.state.WorldMeta.Year)
	}
	a.ensureValidCampaignDraft()
}

// campaignRouteInfo returns whether the current draft goes by sea, its distance, and any transit option.
func (a *App) campaignRouteInfo(tgt *web.NationReport, objective, transitID string) (bySea bool, distance int, transit *web.TransitOptionDTO) {
	if tgt == nil {
		return false, 1, nil
	}
	if objective == "naval_raid" {
		return true, 1, nil
	}
	if tgt.FrontierProvince != "" && (objective == "raid" || objective == "conquer_border") {
		return false, 1, nil
	}
	if !tgt.IsDirectNeighbor {
		for i := range tgt.TransitOptions {
			if tgt.TransitOptions[i].TransitID == transitID {
				tr := &tgt.TransitOptions[i]
				return tr.NeedsSea, tr.Distance, tr
			}
		}
	}
	return tgt.RouteNeedsSea || tgt.RouteKind == "sea", tgt.RouteDistance, nil
}

func (a *App) shipsNeededFor(troops int) int {
	if troops <= 0 {
		return 0
	}
	perShip := game.SoldiersPerShip
	if a.state.Player != nil && a.state.Player.SoldiersPerShip > 0 {
		perShip = a.state.Player.SoldiersPerShip
	}
	return int(math.Ceil(float64(troops) / float64(perShip)))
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
		// Pick first non-truce direct neighbor if available, else first non-truce target.
		a.camp.TargetID = aliveTargets[0].ID
		for _, n := range aliveTargets {
			if n.TruceYears == 0 {
				a.camp.TargetID = n.ID
				break
			}
		}
		for _, n := range aliveTargets {
			if n.TruceYears == 0 && (n.IsDirectNeighbor || n.FrontierProvince != "") {
				a.camp.TargetID = n.ID
				break
			}
		}
	}
	validObjs := []string{"raid", "conquer_border", "besiege_capital", "naval_raid"}
	if !slices.Contains(validObjs, a.camp.Objective) {
		a.camp.Objective = "raid"
	}
	tgt := a.nationByID(a.camp.TargetID)
	if a.camp.Objective == "naval_raid" && (tgt == nil || !p.IsCoastal || !tgt.IsCoastal) {
		a.camp.Objective = "raid"
	}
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
			for _, tr := range tgt.TransitOptions {
				if tr.WillAllow {
					a.camp.TransitID = tr.TransitID
					break
				}
			}
		}
	} else {
		a.camp.TransitID = ""
	}

	bySea, _, _ := a.campaignRouteInfo(tgt, a.camp.Objective, a.camp.TransitID)
	maxTroops := p.HomeTroops
	if bySea {
		perShip := max(1, p.SoldiersPerShip)
		maxTroops = min(p.HomeTroops, p.HomeFleet*perShip)
	}
	if maxTroops < 1000 {
		a.camp.Troops = 0
	} else if a.camp.Troops < 1000 || a.camp.Troops > maxTroops {
		a.camp.Troops = defaultTroopsChoice(maxTroops)
	}

	if bySea && a.camp.Troops >= 1000 {
		need := a.shipsNeededFor(a.camp.Troops)
		if a.camp.Fleet < need || a.camp.Fleet > p.HomeFleet {
			a.camp.Fleet = min(p.HomeFleet, need)
		}
	} else if a.camp.Fleet < 0 || a.camp.Fleet > p.HomeFleet {
		a.camp.Fleet = 0
	} else if !bySea {
		a.camp.Fleet = 0
	}
}

func defaultTroopsChoice(limit int) int {
	if limit < 1000 {
		return 0
	}
	half := (limit / 2 / 500) * 500
	if half < 1000 {
		return limit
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
		a.lastInfoBanner = fmt.Sprintf("Error: Could not load %s: %v", filepath.Base(path), err)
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
	a.dirty = false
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
			a.clearStaleFeedback()
			a.overlay = "overview"
			return true
		}
		if n := a.nationByID(ownerID); n != nil && n.Alive {
			a.clearStaleFeedback()
			a.overlay = ""
			a.door = "envoys"
			a.envoyID = ownerID
			a.sub = "audience"
			return true
		}
	}
	return false
}

func (a *App) clearStaleFeedback() {
	a.state.Feedback = nil
	a.Session.Feedback = nil
	a.lastInfoBanner = ""
}

// Dispatch processes a native widget command or menu action and updates App state.
func (a *App) Dispatch(action, arg, arg2 string) {
	a.lastInfoBanner = ""
	// Clear armed confirmation unless the user is clicking the same armed confirmation again.
	switch action {
	case "diplomacy", "military", "religion", "domestic", "sell_grain", "launch_campaign", "field_camp":
	default:
		a.armedAction = ""
	}

	switch action {
	// --- Menu / Navigation ---
	case "back":
		a.clearStaleFeedback()
		a.handleBack()
	case "overlay":
		a.clearStaleFeedback()
		if arg == "save" && a.state.Phase == "prompt" {
			a.lastInfoBanner = "Cannot save in the middle of a campaigning year; finish the current decision first."
			return
		}
		if a.overlay == arg {
			a.overlay = ""
		} else {
			a.overlay = arg
			if arg == "save" && a.state.Player != nil && a.state.WorldMeta != nil {
				a.saveFilename = fmt.Sprintf("%s_yr%d.json", a.state.Player.ID, a.state.WorldMeta.Year)
			}
		}
	case "door":
		a.clearStaleFeedback()
		a.overlay = ""
		a.door = arg
		a.sub = normalizeDoorPage(arg, arg2)
		if a.door == "envoys" && arg2 != "" {
			if n := a.nationByID(arg2); n != nil && !n.IsPlayer {
				a.envoyID = arg2
				a.sub = "audience"
			}
		} else if a.door != "envoys" {
			a.envoyID = ""
		}
	case "march_against":
		a.clearStaleFeedback()
		a.overlay = ""
		a.door = "marshal"
		a.sub = "campaigns"
		a.envoyID = ""
		a.camp.TargetID = arg
		a.camp.TransitID = ""
		a.camp.ForcePassage = false
		a.ensureValidCampaignDraft()
	case "sub":
		a.clearStaleFeedback()
		a.sub = arg
	case "envoy_select":
		a.clearStaleFeedback()
		a.envoyID = arg
		a.sub = "audience"
		a.thirdPartyID = ""
	case "third_party":
		a.thirdPartyID = arg
	case "toggle_brief_all":
		a.briefAll = !a.briefAll
	case "summary_battle_pic":
		if v, err := strconv.Atoi(arg); err == nil && v >= 0 {
			a.battlePicIdx = v
		}
	case "return_title":
		a.Session.Close()
		a.door = ""
		a.sub = ""
		a.envoyID = ""
		a.overlay = ""
		a.saveFilename = ""
		a.dirty = false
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
		a.dirty = true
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
			a.dirty = false
			a.overlay = ""
		}

	// --- Domestic & Steward ---
	case "policy":
		a.state = a.Session.SetDomesticPolicy(arg, arg2)
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()
	case "domestic":
		if a.interactive && arg == "enslave_prisoners" {
			key := "domestic:enslave_prisoners"
			if a.armedAction != key {
				a.armedAction = key
				a.lastInfoBanner = "Click 'CONFIRM ENSLAVE PRISONERS' again — this is irreversible, forfeits ransom, and raises foreign-slave unrest for years."
				return
			}
		}
		a.armedAction = ""
		if arg2 != "" {
			a.state = a.Session.DomesticAction(arg, arg2)
		} else {
			a.state = a.Session.DomesticAction(arg)
		}
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()
	case "buy_grain":
		if v, err := strconv.ParseFloat(arg, 64); err == nil {
			a.state = a.Session.BuyGrain(v)
			if a.state.Feedback != nil && a.state.Feedback.OK {
				a.dirty = true
			}
			a.syncAfterState()
		}
	case "sell_grain":
		if v, err := strconv.ParseFloat(arg, 64); err == nil {
			if a.interactive && a.state.Player != nil {
				p := a.state.Player
				projected := p.GrainStores - math.Min(v, p.GrainStores) + math.Min(0, p.GrainEstNet)
				if projected < 15 {
					key := "sell_grain:" + arg
					if a.armedAction != key {
						a.armedAction = key
						a.lastInfoBanner = fmt.Sprintf("FAMINE RISK: Selling %.0fK grain leaves granaries dangerously thin before winter. Click again to confirm.", v)
						return
					}
				}
			}
			a.armedAction = ""
			a.state = a.Session.SellGrain(v)
			if a.state.Feedback != nil && a.state.Feedback.OK {
				a.dirty = true
			}
			a.syncAfterState()
		}

	// --- Scholars ---
	case "tech_focus":
		a.state = a.Session.SetTech(arg, "")
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()
	case "tech_patronage":
		a.state = a.Session.SetTech("", arg)
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()

	// --- Military & Campaigns ---
	case "military":
		if arg == "recall_campaign" || arg == "reform" {
			key := arg + ":" + arg2
			if a.armedAction != key {
				a.armedAction = key
				if arg == "recall_campaign" {
					a.lastInfoBanner = "Click 'Confirm Recall' again to abandon this campaign and bring the army home."
				} else {
					a.lastInfoBanner = "Click 'Confirm Military Reform' again to begin the multi-year reform (cannot be undone)."
				}
				return
			}
		}
		a.armedAction = ""
		amt, _ := strconv.Atoi(arg2)
		strVal := arg2
		if arg == "raise_militia" {
			// Session.MilitaryAction treats non-empty strVal as objective; pass "" so the engine
			// resolves the active invasion objective automatically.
			strVal = ""
		}
		a.state = a.Session.MilitaryAction(arg, amt, strVal)
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()
	case "camp_target":
		a.camp.TargetID = arg
		a.camp.TransitID = ""
		a.camp.ForcePassage = false
		a.ensureValidCampaignDraft()
	case "camp_transit":
		a.camp.TransitID = arg
		a.ensureValidCampaignDraft()
	case "camp_objective":
		a.camp.Objective = arg
		a.ensureValidCampaignDraft()
	case "camp_troops":
		if v, err := strconv.Atoi(arg); err == nil {
			a.camp.Troops = v
			a.ensureValidCampaignDraft()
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
		if a.interactive && a.state.Player != nil {
			tgt := a.nationByID(a.camp.TargetID)
			counsel := a.Session.CampaignCounsel(a.camp.TargetID, a.camp.Objective, a.camp.TransitID, a.camp.Troops, a.camp.Fleet, a.camp.RulerLeads)
			needsConfirm := false
			warnMsg := ""
			if tgt != nil && tgt.IsAllied {
				needsConfirm = true
				warnMsg = fmt.Sprintf("BETRAYAL WARNING: %s is our sworn ally! Attacking breaks the alliance and costs 10 Prestige. Click 'CONFIRM LAUNCH CAMPAIGN' again to proceed.", tgt.ShortName)
			} else if a.camp.ForcePassage {
				needsConfirm = true
				warnMsg = "WARNING: Forcing passage triggers open war with the transit realm as well. Click 'CONFIRM LAUNCH CAMPAIGN' again to proceed."
			} else if counsel.Level >= 2 {
				needsConfirm = true
				warnMsg = fmt.Sprintf("MARSHAL'S WARNING (%s): %s Click 'CONFIRM LAUNCH CAMPAIGN' again to override.", counsel.Verdict, counsel.Text)
			}
			if needsConfirm {
				key := "launch_campaign:" + a.camp.TargetID
				if a.armedAction != key {
					a.armedAction = key
					a.lastInfoBanner = warnMsg
					return
				}
			}
		}
		a.armedAction = ""
		a.state = a.Session.LaunchCampaign(
			a.camp.TargetID,
			a.camp.Objective,
			a.camp.Troops,
			a.camp.Fleet,
			a.camp.RulerLeads,
			a.camp.TransitID,
			a.camp.ForcePassage,
		)
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()

	// --- Diplomacy, Prisoners, Covert ---
	case "diplomacy":
		if arg2 == "declare_war" || arg2 == "cancel_trade" {
			key := arg2 + ":" + arg
			if a.armedAction != key {
				a.armedAction = key
				tgt := a.nationByID(arg)
				if arg2 == "declare_war" {
					var bits []string
					if tgt != nil && tgt.IsAllied {
						bits = append(bits, "BETRAYAL: breaks our sworn alliance (-10 Prestige)!")
					}
					if tgt != nil && tgt.HasTrade {
						bits = append(bits, "Severs our active trade pact.")
					}
					if tgt != nil && len(tgt.AlliesWith) > 0 {
						bits = append(bits, "Their allies ("+strings.Join(tgt.AlliesWith, ", ")+") may join the war against us.")
					}
					if len(bits) > 0 {
						a.lastInfoBanner = "WARNING — " + strings.Join(bits, " ") + " Click 'CONFIRM DECLARATION OF WAR' again to proceed."
					} else {
						a.lastInfoBanner = "Click 'CONFIRM DECLARATION OF WAR' again to commit the realm to open war."
					}
				} else {
					extra := ""
					if tgt != nil && tgt.TradeShortTag != "" {
						extra = " (" + tgt.TradeShortTag + ")"
					}
					a.lastInfoBanner = "Click 'CONFIRM END TRADE PACT' again to halt bilateral trade" + extra + " and cool relations."
				}
				return
			}
		}
		a.armedAction = ""
		a.state = a.Session.DiplomacyAction(arg, arg2)
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()
	case "prisoner_exchange":
		a.state = a.Session.PrisonerExchange(arg, arg2)
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()
	case "covert":
		tp := a.thirdPartyID
		if arg2 != "undermine_alliance" {
			tp = ""
		}
		a.state = a.Session.CovertAction(arg, arg2, tp)
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()

	// --- Temple & Religion ---
	case "religion":
		if arg == "adopt" {
			key := "adopt:" + arg2
			if a.armedAction != key {
				a.armedAction = key
				a.lastInfoBanner = "WARNING (-12 Stability): Click 'CONFIRM ADOPT STATE FAITH' again — changing the state religion causes severe upheaval and replaces the priesthood."
				return
			}
		} else if a.interactive && arg == "answer_request" && arg2 == "refuse" && a.state.Player != nil &&
			(a.state.Player.PriesthoodSatisfaction < 55 || a.state.Player.PriesthoodInfluence >= 60) {
			key := "religion:refuse"
			if a.armedAction != key {
				a.armedAction = key
				a.lastInfoBanner = "WARNING: Refusing the priesthood will sharply anger the temples and risks religious discord. Click 'CONFIRM REFUSE PETITION' again to refuse."
				return
			}
		}
		a.armedAction = ""
		accept := arg2 == "accept"
		a.state = a.Session.ReligionAction(arg, arg2, accept)
		if a.state.Feedback != nil && a.state.Feedback.OK {
			a.dirty = true
		}
		a.syncAfterState()

	// --- Turn Flow ---
	case "end_year":
		if a.interactive && a.state.Phase == "council" && len(a.state.EndYearWarnings) > 0 && a.overlay != "end_year_warn" {
			a.overlay = "end_year_warn"
			return
		}
		a.overlay = ""
		a.battlePicIdx = 0
		a.dirty = true
		a.state = a.Session.EndYear()
		a.syncAfterState()
	case "confirm_end_year":
		a.overlay = ""
		a.battlePicIdx = 0
		a.dirty = true
		a.state = a.Session.EndYear()
		a.syncAfterState()
	case "next_dispatch":
		if len(a.pendingDispatches) > 0 {
			a.pendingDispatches = a.pendingDispatches[1:]
		}
	case "field_camp":
		if a.interactive && (arg == "ride_home" || arg == "recall") {
			key := "field_camp:" + arg
			if a.armedAction != key {
				a.armedAction = key
				if arg == "ride_home" {
					a.lastInfoBanner = "Click again to hand field command to your general and ride home to the capital."
				} else {
					a.lastInfoBanner = "Click again to abandon this campaign and bring the entire host home."
				}
				return
			}
		}
		a.armedAction = ""
		a.overlay = ""
		a.battlePicIdx = 0
		a.dirty = true
		a.state = a.Session.FieldCampChoice(arg)
		a.syncAfterState()
	case "prompt_bool":
		a.dirty = true
		a.state = a.Session.RespondPrompt(arg == "true", 0, "")
		a.syncAfterState()
	case "prompt_militia_input":
		a.militiaInput = arg
	case "prompt_militia":
		amt, _ := strconv.Atoi(strings.TrimSpace(arg))
		if arg == "input" {
			amt, _ = strconv.Atoi(strings.TrimSpace(a.militiaInput))
		}
		a.dirty = true
		a.state = a.Session.RespondPrompt(amt >= 200, amt, "")
		a.syncAfterState()
	case "prompt_tactic":
		a.dirty = true
		a.state = a.Session.RespondPrompt(false, 0, arg)
		a.syncAfterState()
	case "continue_summary":
		a.overlay = ""
		a.battlePicIdx = 0
		a.state = a.Session.ContinueAfterSummary()
		a.syncAfterState()
	case "endless_mode":
		a.overlay = ""
		a.dirty = true
		a.state = a.Session.EnableEndlessMode()
		a.syncAfterState()
	}
}

func normalizeDoorPage(door, page string) string {
	switch door {
	case "marshal":
		if page == "field" || page == "campaign" {
			return "campaigns"
		}
		if page == "muster" || page == "mounted" {
			return "forces"
		}
		if page == "militia" {
			return "readiness"
		}
	case "steward":
		if page == "works_projects" {
			return "works"
		}
	}
	return page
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
