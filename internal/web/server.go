package web

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"

	"kalyria/internal/game"
	"kalyria/internal/store"
)

//go:embed static/*
var staticFiles embed.FS

// Server serves the Kalyria web interface and JSON API.
type Server struct {
	store   *store.Store
	saveDir string
	seed    *int64
	hosting Hosting
	public  *url.URL   // where players find the game; nil when it is played without signing in
	base    string     // the path of public, such as "/kalyria", or ""
	local   store.User // the one player, when the game is played without signing in
	opened  string     // the game made of the file named on the command line, if any
	table   table
	opening sync.Mutex
	handler http.Handler

	senders, players, starts *limiter
	seats                    seats
}

// NewServer constructs a configured Kalyria HTTP server, whose games are kept in saveDir. loadPath, if
// any, is a save file to begin with, and seed is used for every new game.
func NewServer(saveDir, loadPath string, seed *int64, hosting Hosting) (*Server, error) {
	if saveDir == "" {
		saveDir = "saves"
	}
	if hosting.MaxPlayers <= 0 {
		hosting.MaxPlayers = defaultMaxPlayers
	}
	s := &Server{
		saveDir: saveDir, seed: seed, hosting: hosting,
		table:   table{max: 2 * hosting.MaxPlayers, live: map[string]*liveGame{}},
		seats:   seats{max: hosting.MaxPlayers, last: map[string]time.Time{}},
		senders: newLimiter(senderRate, senderBurst),
		players: newLimiter(playerRate, playerBurst),
		starts:  newLimiter(1/newGameWait.Seconds(), newGameSave),
	}
	if hosting.PublicURL != "" {
		if loadPath != "" {
			return nil, errors.New("a save file cannot be loaded into a game that players sign in to")
		}
		var err error
		if s.public, err = s.hosting.prepare(); err != nil {
			return nil, err
		}
		s.base = s.public.Path
	}
	var err error
	if s.store, err = store.Open(filepath.Join(saveDir, "kalyria.db")); err != nil {
		return nil, err
	}
	if !s.hosted() {
		if s.local, err = s.store.LocalUser(); err != nil {
			return nil, err
		}
		s.importSaves(s.local)
		if loadPath != "" {
			if s.opened, err = s.importFile(s.local, loadPath); err != nil {
				return nil, err
			}
		}
	}
	if s.handler, err = s.routes(); err != nil {
		return nil, err
	}
	return s, nil
}

// Handler returns the root http.Handler for the web interface.
func (s *Server) Handler() http.Handler { return s.handler }

// Close closes the store. Every game is saved there already.
func (s *Server) Close() error { return s.store.Close() }

func (s *Server) routes() (http.Handler, error) {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return nil, fmt.Errorf("embedded static assets: %w", err)
	}
	mux := http.NewServeMux()
	files, version := http.FileServer(http.FS(sub)), filesVersion(sub)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		// A browser asks each time whether the page has changed, and is sent it again only if so.
		w.Header().Set("ETag", version)
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /api/state", s.handleTitle)
	mux.HandleFunc("GET /api/map.svg", handleBlankMap)
	mux.HandleFunc("POST /api/games", s.handleNewGame)
	if s.hosted() {
		mux.HandleFunc("POST /api/login/check", s.handleLoginCheck)
		mux.HandleFunc("POST /api/login/finish", s.handleLoginFinish)
		mux.HandleFunc("POST /api/logout", s.handleLogout)
	}

	const one = "/api/games/{game}/"
	mux.HandleFunc("GET "+one+"state", s.inGame(handleState))
	mux.HandleFunc("GET "+one+"map.svg", s.inGame(handleMapSVG))
	mux.HandleFunc("GET "+one+"art/{name}", s.inGame(handleArt))
	mux.HandleFunc("POST "+one+"military/counsel", s.inGame(handleCampaignCounsel))
	if !s.hosted() {
		mux.HandleFunc("POST "+one+"save-file", s.inGame(s.handleSaveFile))
	}
	for path, h := range orders {
		mux.HandleFunc("POST "+one+path, s.inGame(s.order(h)))
	}

	cross := http.NewCrossOriginProtection()
	h := inTurn(mux)
	if s.hosted() {
		outer := http.NewServeMux()
		outer.HandleFunc("POST /api/login", s.handleLogin) // waits on the mail service, so not in turn
		outer.Handle("/", h)
		h = outer
		if err := cross.AddTrustedOrigin(s.public.Scheme + "://" + s.public.Host); err != nil {
			return nil, err
		}
		if s.base != "" {
			inside := http.StripPrefix(s.base, outer)
			h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == s.base { // the page's own addresses are relative, and need the slash
					target := s.base + "/"
					if r.URL.RawQuery != "" {
						target += "?" + r.URL.RawQuery
					}
					http.Redirect(w, r, target, http.StatusMovedPermanently)
					return
				}
				if !strings.HasPrefix(r.URL.Path, s.base+"/") {
					http.NotFound(w, r)
					return
				}
				inside.ServeHTTP(w, r)
			})
		}
	}
	h = cross.Handler(h)
	if s.hosted() {
		h = eachSender(s.senders, h)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		head := w.Header()
		head.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		head.Set("Referrer-Policy", "same-origin")
		head.Set("X-Content-Type-Options", "nosniff")
		head.Set("X-Robots-Tag", "noindex, nofollow") // search engines have no business here
		h.ServeHTTP(w, r)
	}), nil
}

// filesVersion marks the state of the page's own files.
func filesVersion(files fs.FS) string {
	sum := sha256.New()
	_ = fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			content, _ := fs.ReadFile(files, path)
			fmt.Fprintf(sum, "%s %d ", path, len(content))
			sum.Write(content)
		}
		return nil
	})
	return fmt.Sprintf(`W/"%x"`, sum.Sum(nil)[:8])
}

// ---------- Answers ----------

// errBadRequest is a mistake in what was asked, whose text may be shown.
type errBadRequest struct{ message string }

func (e errBadRequest) Error() string { return e.message }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeSVG(w http.ResponseWriter, svg, keep string) {
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", keep)
	_, _ = w.Write([]byte(svg))
}

// fail answers with what went wrong; the details of our own faults go to the log only.
func (s *Server) fail(w http.ResponseWriter, err error) {
	status, message := http.StatusInternalServerError, "Something went wrong on the server."
	var bad errBadRequest
	switch {
	case errors.As(err, &bad):
		status, message = http.StatusBadRequest, bad.message
	case errors.Is(err, store.ErrNotFound):
		status, message = http.StatusNotFound, "There is no such game among yours."
	case errors.Is(err, store.ErrFull):
		log.Print("the store of games is full; no new games can be begun")
		status, message = http.StatusServiceUnavailable, "There is no room for new games just now. You can still play the ones you have."
	case errors.Is(err, store.ErrTooMany):
		status, message = http.StatusConflict, fmt.Sprintf("You have %d games already, which is the most one player may keep.", store.MaxGames)
	default:
		log.Printf("error: %v", err)
	}
	writeJSON(w, status, map[string]string{"error": message})
}

// decodeJSON reads what was sent. If it cannot, it answers for itself and returns false.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return false
	}
	return true
}

// ---------- The title ----------

func (s *Server) handleTitle(w http.ResponseWriter, r *http.Request) {
	u, err := s.user(r)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, UIState{Phase: "login"})
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	s.writeTitle(w, u)
}

func (s *Server) writeTitle(w http.ResponseWriter, u store.User) {
	if !s.hosted() { // the name last ruled under may have changed since the server began
		if fresh, err := s.store.LocalUser(); err == nil {
			u = fresh
		}
	}
	saved, err := s.store.ListGames(u.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	st := UIState{Phase: "title", Account: &AccountDTO{Email: u.Email, RulerName: u.RulerName}, Games: []GameDTO{}, Catalogs: buildCatalogs()}
	st.Catalogs.DefaultSeed = s.seed
	for _, g := range saved {
		st.Games = append(st.Games, GameDTO{
			ID: g.ID, RulerName: g.RulerName, Realm: g.Realm, Year: g.Year, MaxYears: g.MaxYears,
			Over: g.Over, Outcome: g.Outcome, Updated: g.Updated.Unix(),
		})
	}
	writeJSON(w, http.StatusOK, st)
}

var blankMap = sync.OnceValue(func() string { return game.RenderSVGMap(nil) })

func handleBlankMap(w http.ResponseWriter, _ *http.Request) { writeSVG(w, blankMap(), "no-store") }

func (s *Server) handleNewGame(w http.ResponseWriter, r *http.Request) {
	u, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	var req struct {
		NationID   string `json:"nation_id"`
		DoctrineID string `json:"doctrine_id"`
		RulerName  string `json:"ruler_name"`
		Seed       *int64 `json:"seed,omitempty"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if s.hosted() && !s.starts.allow(u.ID) {
		refuse(w, http.StatusTooManyRequests, "You have started many games in a short time. Please continue one of them, or wait a few minutes.")
		return
	}
	st, err := s.newGame(u, req.NationID, req.DoctrineID, req.RulerName, req.Seed)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// ---------- In a game ----------

// signedIn returns the player a request comes from. If there is none, or they must wait, it answers for
// itself and returns false.
func (s *Server) signedIn(w http.ResponseWriter, r *http.Request) (store.User, bool) {
	u, err := s.user(r)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Please sign in again."})
	case err != nil:
		s.fail(w, err)
	case !s.hosted():
		return u, true
	case !s.players.allow(u.ID):
		refuse(w, http.StatusTooManyRequests, tooFast)
	case !s.seats.take(u.ID):
		refuse(w, http.StatusServiceUnavailable, "As many people are playing as Kalyria has room for. Your games are safe. Please try again in a few minutes.")
	default:
		return u, true
	}
	return u, false
}

type gameHandler func(http.ResponseWriter, *http.Request, *GameSession)

// inGame finds the game a request is about, among those of the player who asks.
func (s *Server) inGame(h gameHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := s.signedIn(w, r)
		if !ok {
			return
		}
		lg, err := s.openGame(u, r.PathValue("game"))
		if err != nil {
			s.fail(w, err)
			return
		}
		defer s.table.release(lg)
		h(w, r, lg.session)
	}
}

func handleState(w http.ResponseWriter, r *http.Request, g *GameSession) {
	writeJSON(w, http.StatusOK, g.State(r.URL.Query().Get("catalogs") == "1"))
}

func handleMapSVG(w http.ResponseWriter, r *http.Request, g *GameSession) {
	if r.URL.Query().Get("start") == "1" {
		writeSVG(w, g.RenderStartMapSVG(), "no-store")
		return
	}
	writeSVG(w, g.RenderMapSVG(), "no-store")
}

// handleArt draws a picture. Its address changes whenever the scene does, so it may be kept.
func handleArt(w http.ResponseWriter, r *http.Request, g *GameSession) {
	svg, version, ok := g.Picture(strings.TrimSuffix(r.PathValue("name"), ".svg"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	keep := "private, max-age=3600"
	if r.URL.Query().Get("v") != version {
		keep = "no-store" // the scene has changed since it was asked for
	}
	writeSVG(w, svg, keep)
}

// handleCampaignCounsel returns the general's advice on a plan of campaign without changing anything.
func handleCampaignCounsel(w http.ResponseWriter, r *http.Request, g *GameSession) {
	var q campaignPlan
	if decodeJSON(w, r, &q) {
		writeJSON(w, http.StatusOK, g.CampaignCounsel(q.TargetID, q.Objective, q.TransitID, q.Troops, q.Fleet, q.RulerLeads))
	}
}

func (s *Server) handleSaveFile(w http.ResponseWriter, r *http.Request, g *GameSession) {
	var q struct {
		Filename string `json:"filename"`
	}
	if decodeJSON(w, r, &q) {
		writeJSON(w, http.StatusOK, s.exportFile(g, q.Filename))
	}
}

type campaignPlan struct {
	TargetID     string `json:"target_id"`
	Objective    string `json:"objective"`
	Troops       int    `json:"troops"`
	Fleet        int    `json:"fleet"`
	RulerLeads   bool   `json:"ruler_leads"`
	TransitID    string `json:"transit_id"`
	ForceTransit bool   `json:"force_transit"`
}

// orderHandler reads an order and carries it out. If it cannot be read it answers for itself and
// returns false.
type orderHandler func(http.ResponseWriter, *http.Request, *GameSession) (UIState, bool)

// as makes a handler of an order that is given as a T.
func as[T any](carryOut func(*GameSession, T) UIState) orderHandler {
	return func(w http.ResponseWriter, r *http.Request, g *GameSession) (UIState, bool) {
		var q T
		if !decodeJSON(w, r, &q) {
			return UIState{}, false
		}
		return carryOut(g, q), true
	}
}

// plain makes a handler of an order that needs nothing more said.
func plain(carryOut func(*GameSession) UIState) orderHandler {
	return func(_ http.ResponseWriter, _ *http.Request, g *GameSession) (UIState, bool) { return carryOut(g), true }
}

type targetOrder struct {
	TargetID     string `json:"target_id"`
	Action       string `json:"action"`
	OpID         string `json:"op_id"`
	ThirdPartyID string `json:"third_party_id"`
	ModeID       string `json:"mode_id"`
}

type valueOrder struct {
	Action string `json:"action"`
	Field  string `json:"field"`
	Value  string `json:"value"`
	Amount int    `json:"amount"`
	Accept bool   `json:"accept"`
}

// orders are everything that can change a game, by address.
var orders = map[string]orderHandler{
	"domestic/policy": as(func(g *GameSession, q valueOrder) UIState { return g.SetDomesticPolicy(q.Field, q.Value) }),
	"domestic/action": as(func(g *GameSession, q valueOrder) UIState { return g.DomesticAction(q.Action, q.Value) }),
	"domestic/buy-grain": as(func(g *GameSession, q struct {
		AmountK float64 `json:"amount_k"`
	}) UIState {
		return g.BuyGrain(q.AmountK)
	}),
	"domestic/sell-grain": as(func(g *GameSession, q struct {
		AmountK float64 `json:"amount_k"`
	}) UIState {
		return g.SellGrain(q.AmountK)
	}),
	"tech": as(func(g *GameSession, q struct {
		Focus     string `json:"focus"`
		Patronage string `json:"patronage"`
	}) UIState {
		return g.SetTech(q.Focus, q.Patronage)
	}),
	"military/action": as(func(g *GameSession, q valueOrder) UIState { return g.MilitaryAction(q.Action, q.Amount, q.Value) }),
	"military/campaign": as(func(g *GameSession, q campaignPlan) UIState {
		return g.LaunchCampaign(q.TargetID, q.Objective, q.Troops, q.Fleet, q.RulerLeads, q.TransitID, q.ForceTransit)
	}),
	"diplomacy/action":    as(func(g *GameSession, q targetOrder) UIState { return g.DiplomacyAction(q.TargetID, q.Action) }),
	"diplomacy/covert":    as(func(g *GameSession, q targetOrder) UIState { return g.CovertAction(q.TargetID, q.OpID, q.ThirdPartyID) }),
	"diplomacy/prisoners": as(func(g *GameSession, q targetOrder) UIState { return g.PrisonerExchange(q.TargetID, q.ModeID) }),
	"religion/action":     as(func(g *GameSession, q valueOrder) UIState { return g.ReligionAction(q.Action, q.Value, q.Accept) }),
	"field-camp": as(func(g *GameSession, q struct {
		Choice string `json:"choice"`
	}) UIState {
		return g.FieldCampChoice(q.Choice)
	}),
	"prompt/respond": as(func(g *GameSession, q struct {
		BoolVal   bool   `json:"bool_val"`
		IntVal    int    `json:"int_val"`
		StringVal string `json:"string_val"`
	}) UIState {
		return g.RespondPrompt(q.BoolVal, q.IntVal, q.StringVal)
	}),
	"end-year":         plain((*GameSession).EndYear),
	"summary/continue": plain((*GameSession).ContinueAfterSummary),
	"endless":          plain((*GameSession).EnableEndlessMode),
}

// attempt carries out an order, and reports a fault in the engine rather than failing with it.
func attempt(h orderHandler, w http.ResponseWriter, r *http.Request, g *GameSession) (st UIState, ok, fault bool) {
	defer func() {
		if why := recover(); why != nil {
			log.Printf("game %s: %s failed: %v\n%s", g.ID, r.URL.Path, why, debug.Stack())
			fault = true
		}
	}()
	st, ok = h(w, r, g)
	return st, ok, false
}

// order carries out an order and saves the game before answering.
func (s *Server) order(h orderHandler) gameHandler {
	return func(w http.ResponseWriter, r *http.Request, g *GameSession) {
		st, ok, fault := attempt(h, w, r, g)
		if !ok && !fault {
			return
		}
		u, err := s.user(r)
		if err != nil {
			s.fail(w, err)
			return
		}
		if fault || g.Broken() {
			s.table.drop(g.ID)
			lg, err := s.openGame(u, r.PathValue("game"))
			if err != nil {
				s.fail(w, err)
				return
			}
			defer s.table.release(lg)
			st = lg.session.State(false)
			st.Feedback = &Feedback{Message: "That could not be carried out because of a fault in the game. You are back where it was last saved."}
		} else if err := g.Record(func(rec store.Game) error { return s.store.SaveGame(u.ID, rec) }); err != nil {
			log.Printf("saving game %s: %v", g.ID, err)
			st.Feedback = &Feedback{Message: "The order was carried out, but the game could not be saved. Please try again in a little while before you leave."}
		}
		writeJSON(w, http.StatusOK, st)
	}
}

// ListenAndServe serves the game on addr (e.g. "127.0.0.1:8080") until the process is told to stop.
func (s *Server) ListenAndServe(addr string) error {
	where := "http://" + addr
	if s.hosted() {
		where = fmt.Sprintf("%s, for %s", where, s.public)
	}
	fmt.Printf("Kalyria is listening at %s\n", where)
	if s.opened != "" {
		fmt.Printf("The game you loaded is at http://%s/#game=%s\n", addr, s.opened)
	}
	fmt.Println("Press Ctrl+C to stop.")
	srv := &http.Server{Addr: addr, Handler: s.Handler(), MaxHeaderBytes: 32 << 10,
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: time.Minute, IdleTimeout: 2 * time.Minute}

	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	select {
	case err := <-failed:
		return err
	case <-stop.Done():
	}
	// Let the orders already given be carried out and saved.
	grace, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	if err := srv.Shutdown(grace); err != nil {
		return err
	}
	return s.Close()
}
