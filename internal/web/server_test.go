package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"kalyria/internal/game"
)

func doJSON(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s %s returned %d: %s", method, path, rec.Code, rec.Body.String())
	}
	return rec
}

func TestWebServerLifecycleActionsPromptsAndMapSVG(t *testing.T) {
	tmp := t.TempDir()
	srv, err := NewServer(tmp, "", nil, Hosting{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	h := srv.Handler()

	// 1. Index HTML & static assets served
	recIdx := httptest.NewRecorder()
	h.ServeHTTP(recIdx, httptest.NewRequest("GET", "/", nil))
	if recIdx.Code != http.StatusOK || !strings.Contains(recIdx.Body.String(), "KALYRIA") {
		t.Fatalf("index page failed: %d", recIdx.Code)
	}

	// 2. Initial state is title with catalogs
	var st UIState
	if err := json.Unmarshal(doJSON(t, h, "GET", "/api/state", nil).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Phase != "title" || st.Catalogs == nil || len(st.Catalogs.SetupNations) != 7 {
		t.Fatalf("unexpected title state: phase=%q nations=%d", st.Phase, len(st.Catalogs.SetupNations))
	}

	// 3. Start new game as Orestia with deterministic seed
	seed := int64(2026)
	if err := json.Unmarshal(doJSON(t, h, "POST", "/api/games", map[string]any{
		"nation_id":   "orestia",
		"doctrine_id": "roman",
		"ruler_name":  "  Empress\nLivia ",
		"seed":        seed,
	}).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Phase != "council" || st.Player == nil || st.Player.ID != "orestia" || len(st.Nations) != 7 {
		t.Fatalf("unexpected council state after new-game: phase=%q", st.Phase)
	}

	if st.WorldMeta.RulerName != "Empress Livia" || st.GameID == "" {
		t.Fatalf("the game should have a name and an ID: %+v", st.WorldMeta)
	}
	in := "/api/games/" + st.GameID + "/"

	// 4. Live province-shaded SVG map endpoint
	recMap := httptest.NewRecorder()
	h.ServeHTTP(recMap, httptest.NewRequest("GET", in+"map.svg", nil))
	if recMap.Code != http.StatusOK || !strings.Contains(recMap.Body.String(), `class="kalyria-province"`) {
		t.Fatalf("map.svg missing province polygons: status=%d", recMap.Code)
	}

	// 5. Exercise Domestic, Tech, Religion, Military, Diplomacy, Save/Load
	doJSON(t, h, "POST", in+"domestic/policy", map[string]any{"field": "tax_level", "value": "moderate"})
	doJSON(t, h, "POST", in+"domestic/buy-grain", map[string]any{"amount_k": 15})
	doJSON(t, h, "POST", in+"tech", map[string]any{"focus": "civic", "patronage": "modest"})
	doJSON(t, h, "POST", in+"religion/action", map[string]any{"action": "donate"})
	doJSON(t, h, "POST", in+"military/action", map[string]any{"action": "recruit", "amount": 500})
	doJSON(t, h, "POST", in+"diplomacy/action", map[string]any{"target_id": "veldria", "action": "gift"})
	doJSON(t, h, "POST", in+"save-file", map[string]any{"filename": "web_test.json"})
	if copied, err := game.LoadWorld(filepath.Join(tmp, "web_test.json")); err != nil || copied.Year != 1 || copied.RulerName != "Empress Livia" {
		t.Fatalf("the copy for the terminal game: %v", err)
	}

	// 6. Launch a raid on Kratos and advance 3 years, responding cleanly to any prompts
	doJSON(t, h, "POST", in+"military/campaign", map[string]any{
		"target_id":   "kratos",
		"objective":   "raid",
		"troops":      2000,
		"ruler_leads": true,
	})

	for yr := 0; yr < 3; yr++ {
		var cur UIState
		if err := json.Unmarshal(doJSON(t, h, "POST", in+"end-year", nil).Body.Bytes(), &cur); err != nil {
			t.Fatal(err)
		}
		for guard := 0; cur.Phase == "prompt" && guard < 20; guard++ {
			pr := cur.PendingPrompt
			var respBody map[string]any
			switch pr.Kind {
			case "transit":
				respBody = map[string]any{"bool_val": true}
			case "militia":
				respBody = map[string]any{"int_val": pr.MilitiaMax}
			case "visit":
				respBody = map[string]any{"bool_val": true}
			case "post_visit":
				respBody = map[string]any{"bool_val": false}
			case "tactic":
				respBody = map[string]any{"string_val": pr.AdvisedTactic}
			case "envoy":
				if pr.AcceptLabel == "" || pr.RefuseLabel == "" || pr.Description == "" {
					t.Fatalf("an envoy's proposal must carry its wording and both answers: %+v", pr)
				}
				respBody = map[string]any{"bool_val": true}
			default:
				t.Fatalf("unexpected prompt kind %q", pr.Kind)
			}
			if err := json.Unmarshal(doJSON(t, h, "POST", in+"prompt/respond", respBody).Body.Bytes(), &cur); err != nil {
				t.Fatal(err)
			}
		}
		if cur.Phase != "summary" || cur.LastSummary == nil {
			t.Fatalf("expected summary phase after year %d, got %q", yr+1, cur.Phase)
		}
		if err := json.Unmarshal(doJSON(t, h, "POST", in+"summary/continue", nil).Body.Bytes(), &cur); err != nil {
			t.Fatal(err)
		}
		if cur.Phase == "field_camp" {
			if err := json.Unmarshal(doJSON(t, h, "POST", in+"field-camp", map[string]any{"choice": "ride_home"}).Body.Bytes(), &cur); err != nil {
				t.Fatal(err)
			}
			for guard := 0; cur.Phase == "prompt" && guard < 20; guard++ {
				pr := cur.PendingPrompt
				respBody := map[string]any{"bool_val": false, "int_val": 0, "string_val": pr.AdvisedTactic}
				if err := json.Unmarshal(doJSON(t, h, "POST", in+"prompt/respond", respBody).Body.Bytes(), &cur); err != nil {
					t.Fatal(err)
				}
			}
			if cur.Phase == "summary" {
				doJSON(t, h, "POST", in+"summary/continue", nil)
			}
		}
	}

	// 7. The title lists the game as it now stands
	if err := json.Unmarshal(doJSON(t, h, "GET", "/api/state", nil).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Games) != 1 || st.Games[0].Year != 4 || st.Games[0].RulerName != "Empress Livia" || st.Games[0].Realm != "Orestia" || st.Account.RulerName != "Empress Livia" {
		t.Fatalf("the list of games: %+v, account %+v", st.Games, st.Account)
	}
}

// The browser fetches the map while orders are being given; drawing it must not collide with them.
func TestMapIsSafeToDrawWhileOrdersAreGiven(t *testing.T) {
	tmp := t.TempDir()
	s, err := NewGameSession(tmp, tmp, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := int64(7)
	s.StartNewGame("orestia", "", &seed)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 10 {
			s.RenderMapSVG()
		}
	}()
	for range 3 {
		st := s.EndYear()
		for guard := 0; st.Phase == "prompt" && guard < 100; guard++ {
			if saved := s.SaveGame("half"); saved.Feedback == nil || saved.Feedback.OK {
				t.Fatal("a half-played year must not be saved")
			}
			tactic := ""
			if st.PendingPrompt.Kind == "tactic" {
				tactic = st.PendingPrompt.AdvisedTactic
			}
			st = s.RespondPrompt(false, 0, tactic)
		}
		s.ContinueAfterSummary()
	}
	<-done
}

func TestGranariesSellGrainAndEnvoyTradeAPI(t *testing.T) {
	srv, err := NewServer(t.TempDir(), "", nil, Hosting{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	h := srv.Handler()

	var st UIState
	if err := json.Unmarshal(doJSON(t, h, "POST", "/api/games", map[string]any{"nation_id": "orestia"}).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	in := "/api/games/" + st.GameID + "/"

	// Envoy trade report is populated for foreign realms (Thalassos is an active grain buyer from Orestia)
	var thal *NationReport
	for i := range st.Nations {
		if st.Nations[i].ID == "thalassos" {
			thal = &st.Nations[i]
			break
		}
	}
	if thal == nil || !thal.HasTrade || !(thal.TradeGrainFlow < 0) || thal.TradeSummary == "" {
		t.Fatalf("expected Thalassos envoy trade report showing grain exports from Orestia, got %+v", thal)
	}

	// Build dedicated granaries (+60k capacity)
	capBefore := st.Player.GranaryCapacity
	if err := json.Unmarshal(doJSON(t, h, "POST", in+"domestic/action", map[string]any{"action": "build_granaries"}).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Feedback == nil || !st.Feedback.OK || st.Player.Granaries != 1 || st.Player.GranaryCapacity <= capBefore+50 {
		t.Fatalf("build_granaries failed: feedback=%+v granaries=%d cap=%.1f->%.1f", st.Feedback, st.Player.Granaries, capBefore, st.Player.GranaryCapacity)
	}

	// Sell excess grain (depresses subsequent sell price)
	sell20Before := st.Player.GrainSell20Coin
	treasBefore := st.Player.Treasury
	if err := json.Unmarshal(doJSON(t, h, "POST", in+"domestic/sell-grain", map[string]any{"amount_k": 40}).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Feedback == nil || !st.Feedback.OK || !(st.Player.Treasury > treasBefore) || !(st.Player.GrainSell20Coin < sell20Before) {
		t.Fatalf("sell-grain failed or did not depress prices: feedback=%+v treas=%.1f->%.1f sell20=%.1f->%.1f",
			st.Feedback, treasBefore, st.Player.Treasury, sell20Before, st.Player.GrainSell20Coin)
	}

	// End an active trade pact
	if err := json.Unmarshal(doJSON(t, h, "POST", in+"diplomacy/action", map[string]any{"target_id": "thalassos", "action": "cancel_trade"}).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Feedback == nil || !st.Feedback.OK {
		t.Fatalf("cancel_trade failed: %+v", st.Feedback)
	}
	for _, n := range st.Nations {
		if n.ID == "thalassos" && n.HasTrade {
			t.Fatalf("expected trade pact with Thalassos to be ended")
		}
	}
}
