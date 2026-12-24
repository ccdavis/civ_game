package web

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"kalyria/internal/store"
)

func TestLimiter(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newLimiter(2, 5)
	l.now = func() time.Time { return now }
	count := func(key string) (n int) {
		for range 20 {
			if l.allow(key) {
				n++
			}
		}
		return n
	}
	if n := count("a"); n != 5 {
		t.Fatalf("a burst of %d", n)
	}
	if n := count("b"); n != 5 {
		t.Fatalf("one player's haste cost another: %d", n)
	}
	now = now.Add(time.Second)
	if n := count("a"); n != 2 {
		t.Fatalf("%d after a second", n)
	}
	now = now.Add(time.Hour)
	if n := count("a"); n != 5 {
		t.Fatalf("%d after an hour", n)
	}
	for i := range maxBuckets + 5000 { // an attack from very many addresses
		l.allow(fmt.Sprint(i))
	}
	if len(l.buckets) > maxBuckets {
		t.Fatalf("%d are remembered", len(l.buckets))
	}
}

func TestAPlayerInAHurryIsSlowedAlone(t *testing.T) {
	s := newSite(t)
	hasty, calm := s.signIn("a@example.com"), s.signIn("b@example.com")
	_, in := hasty.begin("orestia", "")
	_, other := calm.begin("orestia", "")
	slowed := false
	for range playerBurst + 100 {
		code, _ := hasty.try("GET", in+"state", nil)
		if slowed = code == http.StatusTooManyRequests; slowed {
			break
		}
	}
	if !slowed {
		t.Fatal("never slowed")
	}
	calm.do("GET", other+"state", nil)
}

func TestStrangersAreSlowedToo(t *testing.T) {
	s := newSite(t)
	s.srv.senders.rate = 0
	v := s.visitor()
	for i := range senderBurst {
		if code, _ := v.try("GET", "state", nil); code != http.StatusOK {
			t.Fatalf("slowed after %d", i)
		}
	}
	if code, _ := v.try("GET", "state", nil); code != http.StatusTooManyRequests {
		t.Fatal(code)
	}
}

func TestNewGamesAreLimited(t *testing.T) {
	s := newSite(t)
	p := s.signIn("a@example.com")
	for range newGameSave {
		p.begin("kratos", "")
	}
	if code, _ := p.try("POST", "games", map[string]any{"nation_id": "kratos"}); code != http.StatusTooManyRequests {
		t.Fatal(code)
	}
	if n := len(s.srv.table.live); n > gamesPerPlayer {
		t.Fatalf("one player holds %d games in memory", n)
	}
}

func TestOnlySoManyPlayAtOnce(t *testing.T) {
	s := newSite(t)
	s.srv.seats.max = 2
	a, b, c := s.signIn("a@example.com"), s.signIn("b@example.com"), s.signIn("c@example.com")
	_, in := a.begin("orestia", "")
	b.begin("orestia", "")
	if code, _ := c.try("POST", "games", map[string]any{"nation_id": "orestia"}); code != http.StatusServiceUnavailable {
		t.Fatalf("a third player was let in: %d", code)
	}
	a.do("GET", in+"state", nil)
	if st := c.do("GET", "state", nil); st.Phase != "title" {
		t.Fatal("the title should be open to all")
	}
	for id := range s.srv.seats.last { // everyone goes quiet
		s.srv.seats.last[id] = time.Now().Add(-seatLife - time.Second)
	}
	c.begin("orestia", "")
}

// However many games are opened, only so many are in memory, never one a request is using, and all can
// be opened again.
func TestTheTableStaysSmall(t *testing.T) {
	s := newSite(t)
	s.srv.table.max = 4
	busy := s.signIn("busy@example.com")
	st, _ := busy.begin("orestia", "")
	u := store.User{ID: s.srv.table.live[st.GameID].owner}
	held, err := s.srv.openGame(u, st.GameID)
	if err != nil {
		t.Fatal(err)
	}
	ins := make([]string, 8)
	players := make([]*player, 8)
	for i := range players {
		players[i] = s.signIn(fmt.Sprintf("p%d@example.com", i))
		_, ins[i] = players[i].begin("orestia", "")
		if n := len(s.srv.table.live); n > 4 {
			t.Fatalf("%d games in memory", n)
		}
	}
	if s.srv.table.live[st.GameID] != held || held.session.World == nil {
		t.Fatal("a game was put away while in use")
	}
	s.srv.table.release(held)
	for i, p := range players {
		if st := p.do("GET", ins[i]+"state", nil); st.Phase != "council" {
			t.Fatal(st.Phase)
		}
	}
	for id, lg := range s.srv.table.live {
		if lg.holds != 0 {
			t.Errorf("game %s is still held %d times", id, lg.holds)
		}
	}
}

func TestRequestsWaitTheirTurn(t *testing.T) {
	var now, most atomic.Int32
	h := inTurn(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		most.Store(max(most.Load(), now.Add(1)))
		time.Sleep(time.Millisecond)
		now.Add(-1)
		body, _ := io.ReadAll(r.Body)
		_, _ = w.Write(body)
	}))
	var wg sync.WaitGroup
	for i := range 500 {
		wg.Go(func() {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("POST", "/", strings.NewReader(fmt.Sprint(i))))
			if rec.Code != 200 || rec.Body.String() != fmt.Sprint(i) {
				t.Errorf("%d %q", rec.Code, rec.Body)
			}
		})
	}
	wg.Wait()
	if most.Load() > 100 {
		t.Fatalf("%d at once", most.Load())
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/", bytes.NewReader(make([]byte, 100<<10))))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("too long a request: %d", rec.Code)
	}
}

func TestAnswersAreCompressedAndPagesKept(t *testing.T) {
	s := newSite(t)
	get := func(path string, head map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/kalyria/"+path, nil)
		for k, v := range head {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		s.srv.Handler().ServeHTTP(rec, req)
		return rec
	}
	for _, path := range []string{"api/map.svg", "core.js", ""} {
		plain := get(path, nil).Body.Bytes()
		rec := get(path, map[string]string{"Accept-Encoding": "br, gzip"})
		if rec.Header().Get("Content-Encoding") != "gzip" || rec.Body.Len() > len(plain)*2/3 || rec.Header().Get("Content-Length") != fmt.Sprint(rec.Body.Len()) {
			t.Fatalf("%q: %d bytes of %d, %v", path, rec.Body.Len(), len(plain), rec.Header())
		}
		z, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		if whole, err := io.ReadAll(z); err != nil || !bytes.Equal(whole, plain) {
			t.Fatalf("%q came back changed: %v", path, err)
		}
	}
	tag := get("core.js", nil).Header().Get("ETag")
	if rec := get("core.js", map[string]string{"If-None-Match": tag, "Accept-Encoding": "gzip"}); rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("a page the browser has was sent again: %d", rec.Code)
	}
	if rec := get("core.js", map[string]string{"Range": "bytes=0-9", "Accept-Encoding": "gzip"}); rec.Code != http.StatusPartialContent || rec.Body.Len() != 10 {
		t.Fatalf("%d, %d bytes", rec.Code, rec.Body.Len())
	}
}

// Whatever is sent in place of a sensible order, the engine refuses it in words and the game goes on.
func TestOrdersThatMakeNoSense(t *testing.T) {
	texts := []string{"", "junk\x00", "orestia", "ardasha"}
	numbers := []int{math.MinInt, 0, 1000, math.MaxInt}
	for _, nation := range []string{"orestia", "thalassos"} {
		g, err := NewGameSession(t.TempDir(), "", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		seed := int64(5)
		g.StartNewGame(nation, "junk", &seed)
		if g.World == nil {
			g.StartNewGame(nation, "", &seed)
		}
		for year := 0; year < 2 && g.World.Nations[nation].Alive; year++ {
			for _, a := range texts {
				g.SetDomesticPolicy(a, a)
				g.DomesticAction(a)
				g.SetTech(a, a)
				g.FieldCampChoice(a)
				for _, b := range texts {
					for _, act := range []string{"gift", "trade", "alliance", "peace", "peace_demand", "junk"} {
						g.DiplomacyAction(a, act)
					}
					for _, op := range []string{"sabotage_forts", "undermine_alliance", "spread_faith", "junk"} {
						g.CovertAction(a, op, b)
					}
					g.PrisonerExchange(a, b)
					for _, act := range []string{"adopt", "policy", "answer_request", "junk"} {
						g.ReligionAction(act, b, true)
					}
					for _, n := range numbers {
						for _, act := range []string{"recruit", "disband", "build_ships", "raise_militia", "reform", "service_term", "appoint_deputy", "recall_campaign", "junk"} {
							g.MilitaryAction(act, n, b)
						}
						for _, aim := range []string{"raid", "conquer_border", "siege_capital", "naval_raid", "junk"} {
							g.CampaignCounsel(a, aim, b, n, 1, true)
							g.LaunchCampaign(a, aim, n, 1, false, b, true)
						}
					}
				}
			}
			g.BuyGrain(math.MaxFloat64)
			st := g.EndYear()
			for i := 0; st.Phase == "prompt" && i < 200; i++ {
				st = g.RespondPrompt(i%2 == 0, numbers[i%len(numbers)], "junk")
			}
			if g.Broken() || st.Phase != "summary" {
				t.Fatalf("%s: year %d ended in %q", nation, year+1, st.Phase)
			}
			if err := g.Record(func(store.Game) error { return nil }); err != nil {
				t.Fatalf("%s can no longer be saved: %v", nation, err)
			}
			g.ContinueAfterSummary()
		}
	}
}
