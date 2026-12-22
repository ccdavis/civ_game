package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
	srv, err := NewServer(tmp, tmp, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()

	// 1. Index HTML & static assets served
	recIdx := httptest.NewRecorder()
	h.ServeHTTP(recIdx, httptest.NewRequest("GET", "/", nil))
	if recIdx.Code != http.StatusOK || !strings.Contains(recIdx.Body.String(), "KALYRIA") {
		t.Fatalf("index page failed: %d", recIdx.Code)
	}

	// 2. Initial state is title with catalogs
	var st UIState
	if err := json.Unmarshal(doJSON(t, h, "GET", "/api/state?catalogs=1", nil).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Phase != "title" || st.Catalogs == nil || len(st.Catalogs.SetupNations) != 7 {
		t.Fatalf("unexpected title state: phase=%q nations=%d", st.Phase, len(st.Catalogs.SetupNations))
	}

	// 3. Start new game as Orestia with deterministic seed
	seed := int64(2026)
	if err := json.Unmarshal(doJSON(t, h, "POST", "/api/new-game", map[string]any{
		"nation_id":   "orestia",
		"doctrine_id": "roman",
		"seed":        seed,
	}).Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Phase != "council" || st.Player == nil || st.Player.ID != "orestia" || len(st.Nations) != 7 {
		t.Fatalf("unexpected council state after new-game: phase=%q", st.Phase)
	}

	// 4. Live province-shaded SVG map endpoint
	recMap := httptest.NewRecorder()
	h.ServeHTTP(recMap, httptest.NewRequest("GET", "/api/map.svg", nil))
	if recMap.Code != http.StatusOK || !strings.Contains(recMap.Body.String(), `class="kalyria-province"`) {
		t.Fatalf("map.svg missing province polygons: status=%d", recMap.Code)
	}

	// 5. Exercise Domestic, Tech, Religion, Military, Diplomacy, Save/Load
	doJSON(t, h, "POST", "/api/domestic/policy", map[string]any{"field": "tax_level", "value": "moderate"})
	doJSON(t, h, "POST", "/api/domestic/buy-grain", map[string]any{"amount_k": 15})
	doJSON(t, h, "POST", "/api/tech", map[string]any{"focus": "civic", "patronage": "modest"})
	doJSON(t, h, "POST", "/api/religion/action", map[string]any{"action": "donate"})
	doJSON(t, h, "POST", "/api/military/action", map[string]any{"action": "recruit", "amount": 500})
	doJSON(t, h, "POST", "/api/diplomacy/action", map[string]any{"target_id": "veldria", "action": "gift"})
	doJSON(t, h, "POST", "/api/save-game", map[string]any{"filename": "web_test.json"})

	// 6. Launch a raid on Kratos and advance 3 years, responding cleanly to any prompts
	doJSON(t, h, "POST", "/api/military/campaign", map[string]any{
		"target_id":   "kratos",
		"objective":   "raid",
		"troops":      2000,
		"ruler_leads": true,
	})

	for yr := 0; yr < 3; yr++ {
		var cur UIState
		if err := json.Unmarshal(doJSON(t, h, "POST", "/api/end-year", nil).Body.Bytes(), &cur); err != nil {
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
			if err := json.Unmarshal(doJSON(t, h, "POST", "/api/prompt/respond", respBody).Body.Bytes(), &cur); err != nil {
				t.Fatal(err)
			}
		}
		if cur.Phase != "summary" || cur.LastSummary == nil {
			t.Fatalf("expected summary phase after year %d, got %q", yr+1, cur.Phase)
		}
		if err := json.Unmarshal(doJSON(t, h, "POST", "/api/summary/continue", nil).Body.Bytes(), &cur); err != nil {
			t.Fatal(err)
		}
		if cur.Phase == "field_camp" {
			if err := json.Unmarshal(doJSON(t, h, "POST", "/api/field-camp", map[string]any{"choice": "ride_home"}).Body.Bytes(), &cur); err != nil {
				t.Fatal(err)
			}
			for guard := 0; cur.Phase == "prompt" && guard < 20; guard++ {
				pr := cur.PendingPrompt
				respBody := map[string]any{"bool_val": false, "int_val": 0, "string_val": pr.AdvisedTactic}
				if err := json.Unmarshal(doJSON(t, h, "POST", "/api/prompt/respond", respBody).Body.Bytes(), &cur); err != nil {
					t.Fatal(err)
				}
			}
			if cur.Phase == "summary" {
				doJSON(t, h, "POST", "/api/summary/continue", nil)
			}
		}
	}

	// 7. Reload saved file
	var loaded UIState
	if err := json.Unmarshal(doJSON(t, h, "POST", "/api/load-game", map[string]any{"filename": "web_test.json"}).Body.Bytes(), &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.WorldMeta.Year != 1 || loaded.Player.ID != "orestia" {
		t.Fatalf("reload mismatch: year=%d player=%s", loaded.WorldMeta.Year, loaded.Player.ID)
	}

	// 8. Aborting an active mid-battle prompt cleanly drains the simulation goroutine with zero race
	doJSON(t, h, "POST", "/api/military/campaign", map[string]any{
		"target_id":   "kratos",
		"objective":   "conquer_border",
		"troops":      2500,
		"ruler_leads": true,
	})
	var mid UIState
	if err := json.Unmarshal(doJSON(t, h, "POST", "/api/end-year", nil).Body.Bytes(), &mid); err != nil {
		t.Fatal(err)
	}
	if mid.Phase == "prompt" {
		var afterAbort UIState
		if err := json.Unmarshal(doJSON(t, h, "POST", "/api/title", nil).Body.Bytes(), &afterAbort); err != nil {
			t.Fatal(err)
		}
		if afterAbort.Phase != "title" {
			t.Fatalf("expected title phase after aborting active prompt, got %q", afterAbort.Phase)
		}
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
