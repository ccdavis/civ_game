package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"kalyria/internal/game"
	"kalyria/internal/store"
)

// site is a hosted game with a browser's worth of cookies per player.
type site struct {
	t     *testing.T
	srv   *Server
	http  *httptest.Server
	dir   string
	mu    sync.Mutex
	links map[string]string // the last link sent to each address
}

func newSite(t *testing.T) *site {
	s := &site{t: t, dir: t.TempDir(), links: map[string]string{}}
	s.start()
	t.Cleanup(func() { s.stop() })
	return s
}

func (s *site) start() {
	s.http = httptest.NewUnstartedServer(nil)
	public := "http://" + s.http.Listener.Addr().String() + "/kalyria"
	srv, err := NewServer(s.dir, "", nil, Hosting{PublicURL: public + "/", SendLink: func(_ context.Context, email, link string) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.links[email] = link
		return nil
	}})
	if err != nil {
		s.t.Fatal(err)
	}
	s.srv, s.http.Config.Handler = srv, srv.Handler()
	s.http.Start()
}

func (s *site) stop() { s.http.Close(); s.srv.Close() }

type player struct {
	s *site
	c *http.Client
}

func (s *site) visitor() *player {
	jar, _ := cookiejar.New(nil)
	return &player{s, &http.Client{Jar: jar}}
}

func (p *player) try(method, path string, body any) (int, UIState) {
	p.s.t.Helper()
	data, _ := json.Marshal(body)
	req, err := http.NewRequest(method, p.s.http.URL+"/kalyria/api/"+path, bytes.NewReader(data))
	if err != nil {
		p.s.t.Fatal(err)
	}
	res, err := p.c.Do(req)
	if err != nil {
		p.s.t.Error(err)
		return 0, UIState{}
	}
	defer res.Body.Close()
	var st UIState
	if err := json.NewDecoder(res.Body).Decode(&st); err != nil {
		p.s.t.Errorf("%s %s: %d: %v", method, path, res.StatusCode, err)
	}
	return res.StatusCode, st
}

func (p *player) do(method, path string, body any) UIState {
	p.s.t.Helper()
	code, st := p.try(method, path, body)
	if code != http.StatusOK {
		p.s.t.Fatalf("%s %s: %d", method, path, code)
	}
	return st
}

func (s *site) signIn(email string) *player {
	s.t.Helper()
	p := s.visitor()
	if st := p.do("POST", "login", map[string]string{"email": email}); !st.Feedback.OK {
		s.t.Fatal(st.Feedback.Message)
	}
	s.mu.Lock()
	_, token, ok := strings.Cut(s.links[email], "/kalyria/?sign-in=")
	s.mu.Unlock()
	if !ok {
		s.t.Fatalf("the link sent was %q", s.links[email])
	}
	if st := p.do("POST", "login/check", tokenRequest{token}); st.LinkEmail != email || st.Phase != "login" {
		s.t.Fatalf("%+v", st)
	}
	if st := p.do("POST", "login/finish", tokenRequest{token}); st.Phase != "title" || st.Account.Email != email || st.Catalogs == nil {
		s.t.Fatalf("%+v", st)
	}
	return p
}

func (p *player) begin(nation, ruler string) (UIState, string) {
	p.s.t.Helper()
	st := p.do("POST", "games", map[string]any{"nation_id": nation, "ruler_name": ruler, "seed": 11})
	return st, "games/" + st.GameID + "/"
}

// playYear answers whatever is asked until the year has ended.
func (p *player) playYear(in string) UIState {
	p.s.t.Helper()
	st := p.do("POST", in+"end-year", nil)
	for guard := 0; st.Phase == "prompt" && guard < 200; guard++ {
		st = p.do("POST", in+"prompt/respond", map[string]any{"int_val": st.PendingPrompt.MilitiaMax, "string_val": st.PendingPrompt.AdvisedTactic})
	}
	if st.Phase != "summary" {
		p.s.t.Fatalf("the year ended in %q", st.Phase)
	}
	return st
}

func TestNothingIsShownWithoutSigningIn(t *testing.T) {
	s := newSite(t)
	_, in := s.signIn("a@example.com").begin("orestia", "")
	v := s.visitor()
	if st := v.do("GET", "state", nil); st.Phase != "login" || st.Games != nil || st.Account != nil {
		t.Fatalf("%+v", st)
	}
	stranger := s.signIn("b@example.com")
	for _, r := range [][2]string{{"GET", in + "state"}, {"GET", in + "map.svg"}, {"GET", in + "art/city.svg"}, {"POST", in + "end-year"}, {"POST", in + "tech"}} {
		if code, _ := v.try(r[0], r[1], nil); code != http.StatusUnauthorized {
			t.Errorf("not signed in, %v: %d", r, code)
		}
		if code, _ := stranger.try(r[0], r[1], nil); code != http.StatusNotFound {
			t.Errorf("another player, %v: %d", r, code)
		}
	}
	if code, _ := v.try("POST", "games", map[string]any{"nation_id": "orestia"}); code != http.StatusUnauthorized {
		t.Errorf("a game was begun without signing in: %d", code)
	}
	if st := v.do("POST", "login/finish", tokenRequest{"guess"}); st.Phase != "login" || st.Feedback.OK {
		t.Errorf("%+v", st)
	}
}

func TestSigningOut(t *testing.T) {
	s := newSite(t)
	p := s.signIn("a@example.com")
	u, _ := http.NewRequest("GET", s.http.URL+"/kalyria/", nil)
	cookies := p.c.Jar.Cookies(u.URL)
	p.do("POST", "logout", nil)
	if st := p.do("GET", "state", nil); st.Phase != "login" {
		t.Fatalf("%+v", st)
	}
	p.c.Jar.SetCookies(u.URL, cookies)
	if st := p.do("GET", "state", nil); st.Phase != "login" {
		t.Fatal("the old cookie still works after signing out")
	}
}

// A game is found again as it was left, whichever screen that was, even after the server restarts.
func TestGamesOutliveTheServer(t *testing.T) {
	s := newSite(t)
	p := s.signIn("a@example.com")
	_, in := p.begin("kratos", "Queen Gorgo")
	ordered := p.do("POST", in+"domestic/policy", map[string]string{"field": "tax_level", "value": "heavy"})
	again := func(where string, want UIState) {
		t.Helper()
		s.stop()
		public := s.http.Listener.Addr().String()
		s.start()
		// The new server has another port; carry the cookies over.
		old, _ := http.NewRequest("GET", "http://"+public+"/kalyria/", nil)
		now, _ := http.NewRequest("GET", s.http.URL+"/kalyria/", nil)
		p.c.Jar.SetCookies(now.URL, p.c.Jar.Cookies(old.URL))
		got := p.do("GET", in+"state", nil)
		got.WorldMeta.MapVersion = want.WorldMeta.MapVersion
		want.Feedback = nil
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: the game came back changed: %s, year %d; it was %s, year %d", where, got.Phase, got.WorldMeta.Year, want.Phase, want.WorldMeta.Year)
		}
	}
	again("the council", ordered)
	ended := p.playYear(in)
	again("the year's end", ended)
	again("the next spring", p.do("POST", in+"summary/continue", nil))
	if st := p.do("GET", "state", nil); len(st.Games) != 1 || st.Games[0].Year != 2 || st.Games[0].RulerName != "Queen Gorgo" || st.Games[0].Over {
		t.Fatalf("%+v", st.Games)
	}
}

func TestCompletedGamesCanBeViewed(t *testing.T) {
	s := newSite(t)
	p := s.signIn("a@example.com")
	st, in := p.begin("solyma", "Alex")
	u, err := s.srv.store.ListGames("")
	if err != nil || len(u) != 0 {
		t.Fatal(u, err)
	}
	g := s.srv.table.live[st.GameID]
	g.session.World.Year = g.session.World.MaxYears // skip to the last year
	p.playYear(in)
	end := p.do("POST", in+"summary/continue", nil)
	if end.Phase != "gameover" || end.Epitaph == nil {
		t.Fatalf("%q", end.Phase)
	}
	list := p.do("GET", "state", nil).Games
	if len(list) != 1 || !list[0].Over || list[0].Outcome != end.Epitaph.Title || list[0].Year != 50 {
		t.Fatalf("%+v", list)
	}
	s.srv.table.drop(st.GameID)
	if view := p.do("GET", in+"state", nil); view.Phase != "gameover" || !reflect.DeepEqual(view.Epitaph, end.Epitaph) {
		t.Fatalf("%q", view.Phase)
	}
	p.do("POST", in+"endless", nil)
	if list = p.do("GET", "state", nil).Games; list[0].Over || list[0].MaxYears != 0 {
		t.Fatalf("a game ruled on should be under way again: %+v", list)
	}
}

// Leaving in the middle of a year and coming back finds the same question waiting.
func TestAYearHalfPlayedWaits(t *testing.T) {
	s := newSite(t)
	p := s.signIn("a@example.com")
	_, in := p.begin("orestia", "")
	p.do("POST", in+"military/campaign", map[string]any{"target_id": "kratos", "objective": "conquer_border", "troops": 5000, "ruler_leads": true})
	mid := p.do("POST", in+"end-year", nil)
	if mid.Phase != "prompt" {
		t.Fatalf("expected a question, got %q", mid.Phase)
	}
	_, other := p.begin("kratos", "")
	p.playYear(other)
	if back := p.do("GET", in+"state", nil); back.Phase != "prompt" || back.PendingPrompt.Title != mid.PendingPrompt.Title {
		t.Fatalf("%q", back.Phase)
	}
	// Put away half played, it goes back to the spring with its orders standing.
	id := strings.Split(in, "/")[1]
	lg := s.srv.table.live[id]
	s.srv.table.drop(id)
	lg.session.Close()
	if back := p.do("GET", in+"state", nil); back.Phase != "council" || len(back.Player.MyCampaigns) != 1 {
		t.Fatalf("%q", back.Phase)
	}
}

// Many players at once must not touch each other's worlds. Run with -race.
func TestPlayersAtOnce(t *testing.T) {
	s := newSite(t)
	var wg sync.WaitGroup
	results := make([]UIState, 4)
	for i := range results {
		p := s.signIn(fmt.Sprintf("p%d@example.com", i))
		wg.Go(func() {
			_, in := p.begin("veldria", "")
			for range 4 {
				p.playYear(in)
				st := p.do("POST", in+"summary/continue", nil)
				if st.Phase == "field_camp" {
					t.Error("nobody left the capital")
				}
				results[i] = st
			}
		})
	}
	wg.Wait()
	for _, st := range results[1:] {
		if !reflect.DeepEqual(st.Player, results[0].Player) {
			t.Fatal("the same choices from the same seed led to different histories")
		}
	}
}

// A fault in the engine ends the order, not the server, and the game goes on from where it was saved.
func TestAFaultInTheEngineIsContained(t *testing.T) {
	s := newSite(t)
	p := s.signIn("a@example.com")
	st, in := p.begin("orestia", "")
	for name, damage := range map[string]func(*game.WorldState){
		"giving the order": func(w *game.WorldState) { w.Nations["kratos"] = nil },
		"playing the year": func(w *game.WorldState) { w.Relations = nil },
	} {
		if _, err := s.srv.openGame(store.User{ID: s.srv.table.live[st.GameID].owner}, st.GameID); err != nil {
			t.Fatal(err)
		}
		damage(s.srv.table.live[st.GameID].session.World)
		after := p.do("POST", in+"end-year", nil)
		if after.Phase != "council" || after.WorldMeta.Year != 1 || after.Feedback == nil || after.Feedback.OK {
			t.Fatalf("%s: %q %+v", name, after.Phase, after.Feedback)
		}
	}
	p.playYear(in)
}

func TestTheGameLivesUnderItsPath(t *testing.T) {
	s := newSite(t)
	get := func(path string) *http.Response {
		t.Helper()
		c := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := c.Get(s.http.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res
	}
	if res := get("/kalyria?sign-in=abc"); res.StatusCode != http.StatusMovedPermanently || res.Header.Get("Location") != "/kalyria/?sign-in=abc" {
		t.Errorf("%d %q", res.StatusCode, res.Header.Get("Location"))
	}
	for path, want := range map[string]int{"/kalyria/": 200, "/kalyria/core.js": 200, "/kalyria/api/map.svg": 200, "/": 404, "/kalyriax/": 404, "/core.js": 404} {
		if res := get(path); res.StatusCode != want {
			t.Errorf("%s: %d, want %d", path, res.StatusCode, want)
		}
	}
}

func TestOtherSitesCannotGiveOrders(t *testing.T) {
	s := newSite(t)
	p := s.signIn("a@example.com")
	for _, origin := range []string{"https://evil.example", "null"} {
		req, _ := http.NewRequest("POST", s.http.URL+"/kalyria/api/logout", strings.NewReader("{}"))
		req.Header.Set("Origin", origin)
		res, err := p.c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("%s: %d", origin, res.StatusCode)
		}
	}
	if st := p.do("GET", "state", nil); st.Phase != "title" {
		t.Fatal("signed out by another site")
	}
}

func TestCookieAndFilesWhenHosted(t *testing.T) {
	srv, err := NewServer(t.TempDir(), "", nil, Hosting{PublicURL: "https://example.com/kalyria", SendLink: func(context.Context, string, string) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	token, err := srv.store.CreateLink("a@example.com", "x")
	if err != nil {
		t.Fatal(err)
	}
	// As the web server in front passes it on: another Host, the public Origin.
	req := httptest.NewRequest("POST", "http://127.0.0.1:3001/kalyria/api/login/finish", strings.NewReader(`{"token":"`+token+`"}`))
	req.Header.Set("Origin", "https://example.com")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	c := rec.Result().Cookies()
	if rec.Code != 200 || len(c) != 1 || !c[0].Secure || !c[0].HttpOnly || c[0].SameSite != http.SameSiteLaxMode || c[0].Path != "/kalyria/" {
		t.Fatalf("%d %+v", rec.Code, c)
	}
	// Players of a hosted game must not write files on the server.
	u, _ := srv.store.SessionUser(c[0].Value)
	st, err := srv.newGame(u, "orestia", "", "", nil)
	if err != nil || st.CanSaveFile {
		t.Fatal(st.CanSaveFile, err)
	}
	req = httptest.NewRequest("POST", "/kalyria/api/games/"+st.GameID+"/save-file", strings.NewReader(`{"filename":"x"}`))
	req.AddCookie(c[0])
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code == 200 {
		t.Fatal("a file was saved on the server")
	}
}

func TestHostingMustBeWhole(t *testing.T) {
	for _, h := range []Hosting{
		{PublicURL: "example.com/kalyria"},
		{PublicURL: "https://example.com/kalyria"}, // no way to send mail
		{PublicURL: "https://example.com/kalyria", MailKey: "k"},
	} {
		if _, err := NewServer(t.TempDir(), "", nil, h); err == nil {
			t.Errorf("%+v was accepted", h)
		}
	}
}

func TestSender(t *testing.T) {
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 1.2.3.4")
	r.RemoteAddr = "127.0.0.1:5"
	if got := sender(r); got != "1.2.3.4" {
		t.Error(got)
	}
	r.Header.Set("X-Forwarded-For", "2001:db8:1:2:aaaa::1")
	household := sender(r)
	r.Header.Set("X-Forwarded-For", "2001:db8:1:2:bbbb::9")
	if got := sender(r); got != household {
		t.Errorf("%s and %s are one household", got, household)
	}
	r.RemoteAddr = "9.9.9.9:5" // not our web server, so not to be believed
	if got := sender(r); got != "9.9.9.9" {
		t.Error(got)
	}
}

// At home, the terminal game's saves join the list once each, and a copy saved for the terminal game
// does not come back as a second game until it has been played further.
func TestSaveFilesAreShared(t *testing.T) {
	dir := t.TempDir()
	w, err := game.CreateNewWorld("ardasha", "", 3, 50)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "mine.json")
	if _, err := game.SaveWorld(w, file); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	games := func(load string) []store.Game {
		t.Helper()
		srv, err := NewServer(dir, load, nil, Hosting{})
		if err != nil {
			t.Fatal(err)
		}
		defer srv.Close()
		list, err := srv.store.ListGames(srv.local.ID)
		if err != nil {
			t.Fatal(err)
		}
		if load != "" && srv.opened != list[0].ID {
			t.Fatalf("the file named should be the game opened: %q, %+v", srv.opened, list)
		}
		if load == "" && len(list) == 1 && list[0].Year == 1 { // save a copy
			lg, err := srv.openGame(srv.local, list[0].ID)
			if err != nil {
				t.Fatal(err)
			}
			g := lg.session
			g.SetDomesticPolicy("tax_level", "heavy")
			if st := srv.exportFile(g, "copy"); !st.Feedback.OK {
				t.Fatal(st.Feedback.Message)
			}
		}
		return list
	}
	if list := games(file); len(list) != 1 || list[0].Realm != "Ardasha" {
		t.Fatalf("%+v", list)
	}
	if list := games(""); len(list) != 1 {
		t.Fatalf("%+v", list)
	}
	if list := games(""); len(list) != 1 {
		t.Fatalf("the copy came back as another game: %+v", list)
	}
	w.Year = 9
	if _, err := game.SaveWorld(w, filepath.Join(dir, "copy.json")); err != nil {
		t.Fatal(err)
	}
	if list := games(""); len(list) != 2 {
		t.Fatalf("a game played on in the terminal should appear: %+v", list)
	}
}
