package web

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"kalyria/internal/game"
	"kalyria/internal/store"
)

const idleLife = 12 * time.Hour // how long a game nobody touches stays in memory

// liveGame is a game held in memory, where a year half played can wait for the player's answer.
type liveGame struct {
	session *GameSession
	id      string
	owner   string
	used    time.Time
	holds   int // requests now being answered from it
}

// table holds the games now being played. Each is also in the store, saved after every order, so any
// that no request is using may be put away.
type table struct {
	max  int // games held at once
	mu   sync.Mutex
	live map[string]*liveGame
}

// hold returns a game from memory and keeps it there until release is called.
func (t *table) hold(id, owner string) *liveGame {
	t.mu.Lock()
	defer t.mu.Unlock()
	lg := t.live[id]
	if lg == nil || lg.owner != owner {
		return nil
	}
	lg.used = time.Now()
	lg.holds++
	return lg
}

func (t *table) release(lg *liveGame) {
	t.mu.Lock()
	defer t.mu.Unlock()
	lg.holds--
}

// put adds a game, held for the caller, and puts away others to make room: any long untouched, the
// player's own oldest if they have several, and the oldest of all if the table is full.
func (t *table) put(id, owner string, g *GameSession) *liveGame {
	lg := &liveGame{session: g, id: id, owner: owner, used: time.Now(), holds: 1}
	t.mu.Lock()
	var away []*liveGame
	var own, oldest *liveGame
	owned := 0
	for _, other := range t.live {
		if other.owner == owner {
			owned++
		}
		switch {
		case other.holds > 0:
			continue
		case time.Since(other.used) > idleLife:
			away = append(away, other)
			continue
		}
		if other.owner == owner && (own == nil || other.used.Before(own.used)) {
			own = other
		}
		if oldest == nil || other.used.Before(oldest.used) {
			oldest = other
		}
	}
	if owned >= gamesPerPlayer && own != nil {
		away = append(away, own)
	} else if len(t.live)-len(away) >= t.max && oldest != nil {
		away = append(away, oldest)
	}
	for _, other := range away {
		delete(t.live, other.id)
	}
	t.live[id] = lg
	t.mu.Unlock()
	for _, other := range away {
		other.session.Close() // nobody can reach it any more
	}
	return lg
}

func (t *table) drop(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.live, id)
}

// openGame finds one of a player's games, in memory or in the store, and holds it. The caller must
// release it.
func (s *Server) openGame(u store.User, id string) (*liveGame, error) {
	if lg := s.table.hold(id, u.ID); lg != nil {
		return lg, nil
	}
	s.opening.Lock() // so that two requests at once do not make two games of one
	defer s.opening.Unlock()
	if lg := s.table.hold(id, u.ID); lg != nil {
		return lg, nil
	}
	saved, err := s.store.LoadGame(u.ID, id)
	if err != nil {
		return nil, err
	}
	g, err := NewGameSession(s.saveDir, "", "", nil)
	if err != nil {
		return nil, err
	}
	g.CanSaveFile = !s.hosted()
	if err := g.restore(saved); err != nil {
		return nil, fmt.Errorf("game %s: %w", id, err)
	}
	return s.table.put(id, u.ID, g), nil
}

// newGame starts a game for a player and stores it. If the choice of realm was wrong the state says
// so and there is no game.
func (s *Server) newGame(u store.User, nationID, doctrineID, rulerName string, seed *int64) (UIState, error) {
	g, err := NewGameSession(s.saveDir, "", "", s.seed)
	if err != nil {
		return UIState{}, err
	}
	g.ID, g.RulerName, g.CanSaveFile = store.NewID(), rulerName, !s.hosted()
	st := g.StartNewGame(nationID, doctrineID, seed)
	if g.World == nil {
		return UIState{}, errBadRequest{st.Feedback.Message}
	}
	if err := g.Record(func(rec store.Game) error { return s.store.CreateGame(u.ID, rec) }); err != nil {
		return UIState{}, err
	}
	s.table.release(s.table.put(g.ID, u.ID, g))
	if err := s.store.SetRulerName(u.ID, g.World.RulerName); err != nil {
		log.Printf("remembering a ruler's name: %v", err)
	}
	return st, nil
}

// ---------- Save files, shared with the terminal game (local play only) ----------

// importFile makes a game of a save file, unless it is among the games already, and returns its ID.
func (s *Server) importFile(u store.User, path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if id, err := s.store.FileGame(content); !errors.Is(err, store.ErrNotFound) {
		return id, err
	}
	w, err := game.DecodeWorld(content)
	if err != nil {
		return "", err
	}
	g := &GameSession{ID: store.NewID()}
	g.attachWorld(w, "")
	err = g.Record(func(rec store.Game) error {
		if info, err := os.Stat(path); err == nil {
			rec.Updated = info.ModTime()
		}
		return s.store.CreateGame(u.ID, rec)
	})
	if err != nil {
		return "", err
	}
	return g.ID, s.store.NoteFile(content, g.ID)
}

// importSaves brings in whatever the terminal game has saved since last time.
func (s *Server) importSaves(u store.User) {
	paths, _ := filepath.Glob(filepath.Join(s.saveDir, "*.json"))
	for _, path := range paths {
		if _, err := s.importFile(u, path); err != nil {
			log.Printf("%s was not brought in: %v", path, err)
		}
	}
}

// exportFile saves a copy of a game for the terminal game to load.
func (s *Server) exportFile(g *GameSession, name string) UIState {
	st, path := g.saveFile(name)
	if path != "" {
		if content, err := os.ReadFile(path); err == nil {
			_ = s.store.NoteFile(content, g.ID) // so that it does not come back as a second game
		}
	}
	return st
}
