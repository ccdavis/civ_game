package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

//go:embed static/*
var staticFiles embed.FS

// Server serves the Kalyria web interface and JSON API.
type Server struct {
	Session *GameSession
	mux     *http.ServeMux
}

// NewServer constructs a configured Kalyria HTTP server.
func NewServer(saveDir, mapDir, loadPath string, seed *int64) (*Server, error) {
	sess, err := NewGameSession(saveDir, mapDir, loadPath, seed)
	if err != nil {
		return nil, err
	}
	s := &Server{
		Session: sess,
		mux:     http.NewServeMux(),
	}
	if err := s.registerRoutes(); err != nil {
		return nil, err
	}
	return s, nil
}

// Handler returns the root http.Handler for the web interface.
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) registerRoutes() error {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return fmt.Errorf("embedded static assets: %w", err)
	}
	fileServer := http.FileServer(http.FS(sub))

	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/map.svg", s.handleMapSVG)
	s.mux.HandleFunc("GET /api/art/{name}", s.handleArt)
	s.mux.HandleFunc("POST /api/new-game", s.handleNewGame)
	s.mux.HandleFunc("POST /api/title", s.handleTitle)
	s.mux.HandleFunc("POST /api/load-game", s.handleLoadGame)
	s.mux.HandleFunc("POST /api/save-game", s.handleSaveGame)
	s.mux.HandleFunc("POST /api/domestic/policy", s.handleDomesticPolicy)
	s.mux.HandleFunc("POST /api/domestic/buy-grain", s.handleBuyGrain)
	s.mux.HandleFunc("POST /api/domestic/action", s.handleDomesticAction)
	s.mux.HandleFunc("POST /api/tech", s.handleTech)
	s.mux.HandleFunc("POST /api/military/action", s.handleMilitaryAction)
	s.mux.HandleFunc("POST /api/military/campaign", s.handleLaunchCampaign)
	s.mux.HandleFunc("POST /api/military/counsel", s.handleCampaignCounsel)
	s.mux.HandleFunc("POST /api/diplomacy/action", s.handleDiplomacyAction)
	s.mux.HandleFunc("POST /api/diplomacy/covert", s.handleCovertAction)
	s.mux.HandleFunc("POST /api/diplomacy/prisoners", s.handlePrisonerExchange)
	s.mux.HandleFunc("POST /api/religion/action", s.handleReligionAction)
	s.mux.HandleFunc("POST /api/field-camp", s.handleFieldCamp)
	s.mux.HandleFunc("POST /api/end-year", s.handleEndYear)
	s.mux.HandleFunc("POST /api/prompt/respond", s.handlePromptRespond)
	s.mux.HandleFunc("POST /api/summary/continue", s.handleSummaryContinue)
	s.mux.HandleFunc("POST /api/endless", s.handleEndless)

	s.mux.Handle("/", fileServer)
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	includeCatalogs := r.URL.Query().Get("catalogs") == "1"
	writeJSON(w, http.StatusOK, s.Session.State(includeCatalogs))
}

func (s *Server) handleMapSVG(w http.ResponseWriter, r *http.Request) {
	var svg string
	if r.URL.Query().Get("start") == "1" {
		svg = s.Session.RenderStartMapSVG()
	} else {
		svg = s.Session.RenderMapSVG()
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(svg))
}

// handleArt draws a picture. Its address changes whenever the scene does, so it may be kept.
func (s *Server) handleArt(w http.ResponseWriter, r *http.Request) {
	svg, version, ok := s.Session.Picture(strings.TrimSuffix(r.PathValue("name"), ".svg"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	keep := "private, max-age=3600"
	if r.URL.Query().Get("v") != version {
		keep = "no-store" // the scene has changed since it was asked for
	}
	w.Header().Set("Cache-Control", keep)
	_, _ = w.Write([]byte(svg))
}

func (s *Server) handleNewGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NationID   string `json:"nation_id"`
		DoctrineID string `json:"doctrine_id"`
		Seed       *int64 `json:"seed,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.StartNewGame(req.NationID, req.DoctrineID, req.Seed))
}

func (s *Server) handleTitle(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Session.ReturnToTitle())
}

func (s *Server) handleLoadGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Filename string `json:"filename"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.LoadSave(req.Filename))
}

func (s *Server) handleSaveGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Filename string `json:"filename"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.SaveGame(req.Filename))
}

func (s *Server) handleDomesticPolicy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Field string `json:"field"`
		Value string `json:"value"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.SetDomesticPolicy(req.Field, req.Value))
}

func (s *Server) handleBuyGrain(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AmountK float64 `json:"amount_k"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.BuyGrain(req.AmountK))
}

func (s *Server) handleDomesticAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.DomesticAction(req.Action))
}

func (s *Server) handleTech(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Focus     string `json:"focus"`
		Patronage string `json:"patronage"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.SetTech(req.Focus, req.Patronage))
}

func (s *Server) handleMilitaryAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
		Amount int    `json:"amount"`
		Value  string `json:"value"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.MilitaryAction(req.Action, req.Amount, req.Value))
}

func (s *Server) handleLaunchCampaign(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetID     string `json:"target_id"`
		Objective    string `json:"objective"`
		Troops       int    `json:"troops"`
		Fleet        int    `json:"fleet"`
		RulerLeads   bool   `json:"ruler_leads"`
		TransitID    string `json:"transit_id"`
		ForceTransit bool   `json:"force_transit"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.LaunchCampaign(req.TargetID, req.Objective, req.Troops, req.Fleet, req.RulerLeads, req.TransitID, req.ForceTransit))
}

// handleCampaignCounsel returns the general's advice on a plan of campaign without changing anything.
func (s *Server) handleCampaignCounsel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetID   string `json:"target_id"`
		Objective  string `json:"objective"`
		TransitID  string `json:"transit_id"`
		Troops     int    `json:"troops"`
		Fleet      int    `json:"fleet"`
		RulerLeads bool   `json:"ruler_leads"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.CampaignCounsel(req.TargetID, req.Objective, req.TransitID, req.Troops, req.Fleet, req.RulerLeads))
}

func (s *Server) handleDiplomacyAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetID string `json:"target_id"`
		Action   string `json:"action"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.DiplomacyAction(req.TargetID, req.Action))
}

func (s *Server) handleCovertAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetID     string `json:"target_id"`
		OpID         string `json:"op_id"`
		ThirdPartyID string `json:"third_party_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.CovertAction(req.TargetID, req.OpID, req.ThirdPartyID))
}

func (s *Server) handlePrisonerExchange(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetID string `json:"target_id"`
		ModeID   string `json:"mode_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.PrisonerExchange(req.TargetID, req.ModeID))
}

func (s *Server) handleReligionAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
		Value  string `json:"value"`
		Accept bool   `json:"accept"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.ReligionAction(req.Action, req.Value, req.Accept))
}

func (s *Server) handleFieldCamp(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Choice string `json:"choice"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.FieldCampChoice(req.Choice))
}

func (s *Server) handleEndYear(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Session.EndYear())
}

func (s *Server) handlePromptRespond(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BoolVal   bool   `json:"bool_val"`
		IntVal    int    `json:"int_val"`
		StringVal string `json:"string_val"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.Session.RespondPrompt(req.BoolVal, req.IntVal, req.StringVal))
}

func (s *Server) handleSummaryContinue(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Session.ContinueAfterSummary())
}

func (s *Server) handleEndless(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Session.EnableEndlessMode())
}

// ListenAndServe starts the web server on addr (e.g. "127.0.0.1:8080").
func (s *Server) ListenAndServe(addr string) error {
	fmt.Printf("Kalyria Web Interface listening at http://%s\n", addr)
	fmt.Println("Press Ctrl+C to stop.")
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return httpSrv.ListenAndServe()
}
