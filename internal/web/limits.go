package web

import (
	"bytes"
	"compress/gzip"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// These limits protect a hosted game, and the other sites on its machine, from more use than it can
// bear, whether by accident or by design. A person playing as fast as the keys allow stays well
// inside them. They do not apply to a game played at home.
const (
	senderRate  = 30  // requests a second from one network address, which a household or school may share
	senderBurst = 300 // saved up while quiet
	playerRate  = 4   // requests a second from one player
	playerBurst = 120
	newGameWait = 5 * time.Minute // between new games by one player,
	newGameSave = 20              // of which this many may be saved up

	defaultMaxPlayers = 300              // playing at once
	seatLife          = 10 * time.Minute // how long a player who does nothing still counts as playing
	gamesPerPlayer    = 3                // held in memory at once

	workWait = 5 * time.Second // how long a request waits its turn
)

// ---------- How often ----------

// limiter allows each key so many requests a second, and a burst after a quiet spell.
type limiter struct {
	rate, burst float64
	now         func() time.Time

	mu      sync.Mutex
	buckets map[string]bucket
}

type bucket struct {
	tokens float64
	at     time.Time
}

const maxBuckets = 20000 // so that an attack from many addresses cannot fill the memory

func newLimiter(rate, burst float64) *limiter {
	return &limiter{rate: rate, burst: burst, now: time.Now, buckets: map[string]bucket{}}
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, known := l.buckets[key]
	if !known {
		if len(l.buckets) >= maxBuckets {
			l.forget(now)
		}
		b = bucket{tokens: l.burst, at: now}
	}
	b.tokens = min(l.burst, b.tokens+now.Sub(b.at).Seconds()*l.rate)
	b.at = now
	ok := b.tokens >= 1
	if ok {
		b.tokens--
	}
	l.buckets[key] = b
	return ok
}

// forget drops the keys that have been quiet long enough to have their whole burst back, and, if
// that is not enough, any others.
func (l *limiter) forget(now time.Time) {
	for key, b := range l.buckets {
		if b.tokens+now.Sub(b.at).Seconds()*l.rate >= l.burst {
			delete(l.buckets, key)
		}
	}
	for key := range l.buckets {
		if len(l.buckets) < maxBuckets*3/4 {
			break
		}
		delete(l.buckets, key)
	}
}

// ---------- How many players ----------

// seats counts the players who are playing now.
type seats struct {
	max  int
	mu   sync.Mutex
	last map[string]time.Time
}

// take gives a player a seat, or keeps the one they have. It fails when all are taken.
func (s *seats) take(userID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if _, seated := s.last[userID]; !seated && len(s.last) >= s.max {
		for id, at := range s.last {
			if now.Sub(at) > seatLife {
				delete(s.last, id)
			}
		}
		if len(s.last) >= s.max {
			return false
		}
	}
	s.last[userID] = now
	return true
}

// ---------- How much at once ----------

// sender tells apart those who are not signed in. Behind the web server every request comes from this
// machine, and the last address in X-Forwarded-For is the one the web server itself added. One
// household has a whole /64 of IPv6 addresses, so those count as one.
func sender(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if via := r.Header.Get("X-Forwarded-For"); via != "" {
			host = strings.TrimSpace(via[strings.LastIndexByte(via, ',')+1:])
		}
	}
	ip := net.ParseIP(host)
	if ip != nil && ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}
	return host
}

// answer is a response held in memory until it is whole.
type answer struct {
	head   http.Header
	status int
	body   bytes.Buffer
}

func (a *answer) Header() http.Header { return a.head }
func (a *answer) WriteHeader(status int) {
	if a.status == 0 {
		a.status = status
	}
}
func (a *answer) Write(b []byte) (int, error) {
	a.WriteHeader(http.StatusOK)
	return a.body.Write(b)
}

var zippers = sync.Pool{New: func() any { w, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed); return w }}

// inTurn lets only so many requests be worked on at a time, so that a crowd waits in line and does not
// use up the memory. What is sent and received over the network, which may be slow, is outside the
// turn. Answers are compressed, the map to about a third of its size.
func inTurn(h http.Handler) http.Handler {
	turns := make(chan struct{}, max(4, 2*runtime.GOMAXPROCS(0)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil && r.Method != http.MethodGet && r.Method != http.MethodHead {
			var body bytes.Buffer
			if _, err := body.ReadFrom(http.MaxBytesReader(w, r.Body, 64<<10)); err != nil {
				refuse(w, http.StatusBadRequest, "The request could not be read.")
				return
			}
			r.Body = http.NoBody
			if body.Len() > 0 {
				r.Body = readCloser{&body}
			}
		}
		a, ok := work(turns, h, w, r)
		if !ok {
			refuse(w, http.StatusServiceUnavailable, "Kalyria is very busy just now. Please try again in a moment.")
			return
		}
		w.WriteHeader(a.status)
		_, _ = w.Write(a.body.Bytes())
	})
}

type readCloser struct{ *bytes.Buffer }

func (readCloser) Close() error { return nil }

func work(turns chan struct{}, h http.Handler, w http.ResponseWriter, r *http.Request) (*answer, bool) {
	wait := time.NewTimer(workWait)
	defer wait.Stop()
	select {
	case turns <- struct{}{}:
		defer func() { <-turns }()
	case <-wait.C:
		return nil, false
	case <-r.Context().Done():
		return nil, false
	}
	a := &answer{head: w.Header()}
	h.ServeHTTP(a, r)
	a.WriteHeader(http.StatusOK)

	a.head.Add("Vary", "Accept-Encoding")
	if a.status == http.StatusOK && a.body.Len() > 1000 && r.Method != http.MethodHead &&
		r.Header.Get("Range") == "" && a.head.Get("Content-Encoding") == "" && takesGzip(r) {
		var small bytes.Buffer
		z := zippers.Get().(*gzip.Writer)
		z.Reset(&small)
		_, _ = z.Write(a.body.Bytes())
		_ = z.Close()
		zippers.Put(z)
		a.body = small
		a.head.Set("Content-Encoding", "gzip")
		a.head.Set("Content-Length", strconv.Itoa(small.Len()))
	}
	return a, true
}

func takesGzip(r *http.Request) bool {
	for part := range strings.SplitSeq(r.Header.Get("Accept-Encoding"), ",") {
		name, q, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(name), "gzip") {
			return strings.ReplaceAll(q, " ", "") != "q=0"
		}
	}
	return false
}

// refuse turns a request away for now.
func refuse(w http.ResponseWriter, status int, message string) {
	if status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", "10")
	}
	writeJSON(w, status, map[string]string{"error": message})
}

const tooFast = "Too many requests came in a short time. Please wait a few seconds, then try again."

// eachSender limits how often any one address may ask for anything at all.
func eachSender(l *limiter, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(sender(r)) {
			refuse(w, http.StatusTooManyRequests, tooFast)
			return
		}
		h.ServeHTTP(w, r)
	})
}
