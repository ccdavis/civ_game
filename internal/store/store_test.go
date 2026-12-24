package store

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func open(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "odd name?#%20", "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	return s, &now
}

func signIn(t *testing.T, s *Store, email string) (string, User) {
	t.Helper()
	link, err := s.CreateLink(email, email)
	if err != nil {
		t.Fatal(err)
	}
	session, u, err := s.SignIn(link)
	if err != nil {
		t.Fatal(err)
	}
	return session, u
}

func TestSignInLinksWorkOnceAndRunOut(t *testing.T) {
	s, now := open(t)
	link, err := s.CreateLink("a@example.com", "x")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // looking at a link, as mail scanners do, does not use it up
		if email, err := s.LinkEmail(link); err != nil || email != "a@example.com" {
			t.Fatalf("%q, %v", email, err)
		}
	}
	session, u, err := s.SignIn(link)
	if err != nil || u.Email != "a@example.com" {
		t.Fatalf("%+v, %v", u, err)
	}
	if _, _, err := s.SignIn(link); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a link worked twice: %v", err)
	}
	if _, again := signIn(t, s, "a@example.com"); again.ID != u.ID {
		t.Fatal("the same address should have one account")
	}

	late, _ := s.CreateLink("a@example.com", "x")
	*now = now.Add(LinkLife + time.Second)
	if _, _, err := s.SignIn(late); !errors.Is(err, ErrNotFound) {
		t.Fatalf("an old link worked: %v", err)
	}
	if got, err := s.SessionUser(session); err != nil || got.ID != u.ID {
		t.Fatalf("%+v, %v", got, err)
	}
	if _, err := s.SessionUser("made up"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	*now = now.Add(SessionLife)
	if _, err := s.SessionUser(session); !errors.Is(err, ErrNotFound) {
		t.Fatalf("an old session still works: %v", err)
	}
}

func TestSignOut(t *testing.T) {
	s, _ := open(t)
	session, _ := signIn(t, s, "a@example.com")
	other, _ := signIn(t, s, "a@example.com")
	if err := s.SignOut(session); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionUser(session); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := s.SessionUser(other); err != nil {
		t.Fatalf("signing out on one device should leave the other: %v", err)
	}
}

func TestLinksAreLimited(t *testing.T) {
	s, now := open(t)
	ask := func(email, sender string, want error) {
		t.Helper()
		if _, err := s.CreateLink(email, sender); !errors.Is(err, want) {
			t.Fatalf("%s from %s: %v, want %v", email, sender, err, want)
		}
	}
	for i := range linksPerEmail {
		ask("a@example.com", fmt.Sprint("sender", i), nil)
	}
	ask("a@example.com", "another", ErrTooMany)
	for i := range linksPerSender {
		ask(fmt.Sprintf("p%d@example.com", i), "busy", nil)
	}
	ask("q@example.com", "busy", ErrTooMany)
	*now = now.Add(time.Hour + time.Second)
	ask("a@example.com", "busy", nil)
	for i := linksPerEmail + linksPerSender + 1; i < linksForNew; i++ {
		ask(fmt.Sprintf("r%d@example.com", i), fmt.Sprint("r", i), nil)
	}
	ask("z@example.com", "z", ErrTooMany)
	*now = now.Add(24 * time.Hour)
	ask("z@example.com", "z", nil)
}

// A flood of links to strangers must leave some for those who have games here.
func TestAFloodOfLinksDoesNotKeepPlayersOut(t *testing.T) {
	s, _ := open(t)
	signIn(t, s, "player@example.com")
	for i := range linksForNew {
		if _, err := s.CreateLink(fmt.Sprintf("bot%d@example.com", i), fmt.Sprint(i)); err != nil {
			t.Fatal(i, err)
		}
	}
	if _, err := s.CreateLink("bot@example.com", "bot"); !errors.Is(err, ErrTooMany) {
		t.Fatal(err)
	}
	signIn(t, s, "player@example.com")
}

func TestAFullStoreTakesNoNewGames(t *testing.T) {
	s, _ := open(t)
	_, u := signIn(t, s, "a@example.com")
	g := Game{ID: NewID(), World: []byte("{}")}
	if err := s.CreateGame(u.ID, g); err != nil {
		t.Fatal(err)
	}
	s.most = 1
	if err := s.CreateGame(u.ID, Game{ID: NewID(), World: []byte("{}")}); !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	if err := s.SaveGame(u.ID, g); err != nil {
		t.Fatalf("games already begun must still be saved: %v", err)
	}
}

// Many games are saved at once while another program copies the database, as the backups do.
func TestSavingAtOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "k.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for pragma, want := range map[string]string{"journal_mode": "wal", "foreign_keys": "1", "synchronous": "1", "busy_timeout": "5000"} {
		var got string
		if err := s.db.QueryRow("PRAGMA " + pragma).Scan(&got); err != nil || got != want {
			t.Errorf("%s is %q, want %q (%v)", pragma, got, want, err)
		}
	}
	_, u := signIn(t, s, "a@example.com")
	world := bytes.Repeat([]byte("x"), 50_000)
	var games, copier sync.WaitGroup
	done := make(chan struct{})
	copier.Go(func() {
		other, err := Open(path)
		if err != nil {
			t.Error(err)
			return
		}
		defer other.Close()
		for i := 0; ; i++ {
			select {
			case <-done:
				return
			default:
			}
			copied := filepath.Join(filepath.Dir(path), fmt.Sprintf("copy%d.db", i))
			if _, err := other.db.Exec("VACUUM INTO ?", copied); err != nil {
				t.Errorf("copying: %v", err)
				return
			}
		}
	})
	for i := range 50 {
		games.Go(func() {
			g := Game{ID: fmt.Sprint("game", i), World: world}
			if err := s.CreateGame(u.ID, g); err != nil {
				t.Error(err)
			}
			for year := range 10 {
				g.Year = year + 1
				if err := s.SaveGame(u.ID, g); err != nil {
					t.Error(err)
				}
				if got, err := s.LoadGame(u.ID, g.ID); err != nil || got.Year != g.Year || len(got.World) != len(world) {
					t.Errorf("game %d: year %d, want %d (%v)", i, got.Year, g.Year, err)
				}
			}
		})
	}
	games.Wait()
	close(done)
	copier.Wait()
	var sound string
	if err := s.db.QueryRow("PRAGMA integrity_check").Scan(&sound); err != nil || sound != "ok" {
		t.Fatal(sound, err)
	}
}

func TestGamesBelongToTheirPlayer(t *testing.T) {
	s, now := open(t)
	_, a := signIn(t, s, "a@example.com")
	_, b := signIn(t, s, "b@example.com")
	g := Game{ID: NewID(), RulerName: "Alex", Realm: "Kratos", Year: 1, MaxYears: 50, World: []byte("{}")}
	if err := s.CreateGame(a.ID, g); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateGame(a.ID, Game{ID: NewID(), Realm: "Solyma", World: []byte("{}")}); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(time.Minute)
	g.Year, g.Phase, g.World, g.Summary = 7, "council", []byte(`{"year":7}`), []byte(`{}`)
	if err := s.SaveGame(a.ID, g); err != nil {
		t.Fatal(err)
	}
	if got, err := s.LoadGame(a.ID, g.ID); err != nil || got.Year != 7 || got.Phase != "council" || string(got.World) != `{"year":7}` || string(got.Summary) != "{}" || !got.Updated.After(got.Created) {
		t.Fatalf("%+v, %v", got, err)
	}
	if list, err := s.ListGames(a.ID); err != nil || len(list) != 2 || list[0].ID != g.ID {
		t.Fatalf("the last played should come first: %+v, %v", list, err)
	}

	if _, err := s.LoadGame(b.ID, g.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another player's game was read: %v", err)
	}
	if err := s.SaveGame(b.ID, g); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another player's game was written: %v", err)
	}
	if list, _ := s.ListGames(b.ID); len(list) != 0 {
		t.Fatalf("%+v", list)
	}
}

func TestCleanEmail(t *testing.T) {
	if e, ok := CleanEmail("  Alex@Example.COM "); !ok || e != "alex@example.com" {
		t.Fatalf("%q %v", e, ok)
	}
	for _, bad := range []string{"", "alex", "alex@", "@example.com", "alex@example", "a b@example.com", "a@b@example.com", "a@example.com.", "a@x.com,b@x.com", "a@x.com\nBcc: b@x.com", "<a@x.com>"} {
		if e, ok := CleanEmail(bad); ok {
			t.Errorf("%q was taken for an address: %q", bad, e)
		}
	}
}
