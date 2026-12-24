package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"kalyria/internal/store"
)

const sessionCookie = "kalyria_session"

// Hosting is how the game is offered to the public. The zero value is a game played on one's own
// machine, without signing in.
type Hosting struct {
	PublicURL string // where players find the game, such as https://example.com/kalyria
	MailKey   string // of the Resend mail service
	MailFrom  string // such as Kalyria <login@example.com>
	// MaxPlayers is how many may play at once, or 0 for the usual number.
	MaxPlayers int
	// SendLink sends a sign-in link. Left nil, it is sent by Resend, or written to the log when
	// there is no MailKey and the game is not on the public internet.
	SendLink func(ctx context.Context, email, link string) error
}

// HostingFromEnv reads PUBLIC_BASE_URL, RESEND_API_KEY, MAIL_FROM and MAX_PLAYERS.
func HostingFromEnv(getenv func(string) string) Hosting {
	most, _ := strconv.Atoi(strings.TrimSpace(getenv("MAX_PLAYERS")))
	return Hosting{
		MaxPlayers: most,
		PublicURL:  strings.TrimSpace(getenv("PUBLIC_BASE_URL")),
		MailKey:    strings.TrimSpace(getenv("RESEND_API_KEY")),
		MailFrom:   strings.TrimSpace(getenv("MAIL_FROM")),
	}
}

func (h *Hosting) prepare() (*url.URL, error) {
	u, err := url.Parse(strings.TrimRight(h.PublicURL, "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("PUBLIC_BASE_URL should look like https://example.com/kalyria, not %q", h.PublicURL)
	}
	if h.SendLink != nil {
		return u, nil
	}
	if h.MailKey != "" {
		if h.MailFrom == "" {
			return nil, errors.New("MAIL_FROM must be set, such as Kalyria <login@example.com>")
		}
		h.SendLink = h.sendByResend
		return u, nil
	}
	if u.Scheme == "https" {
		return nil, errors.New("RESEND_API_KEY must be set, or nobody will receive a sign-in link")
	}
	h.SendLink = func(_ context.Context, email, link string) error {
		log.Printf("No mail service is set. Sign-in link for %s: %s", email, link)
		return nil
	}
	return u, nil
}

func (h *Hosting) sendByResend(ctx context.Context, email, link string) error {
	body, err := json.Marshal(map[string]any{
		"from":    h.MailFrom,
		"to":      []string{email},
		"subject": "Your Kalyria sign-in link",
		"text": "Sign in to Kalyria with this link. It works once, within 15 minutes:\n\n" + link +
			"\n\nIf you did not ask for this email, you can ignore it.\n",
		"html": fmt.Sprintf(`<p>Sign in to <strong>Kalyria</strong> with this link. It works once, within 15 minutes.</p>`+
			`<p><a href="%[1]s" style="display:inline-block;padding:10px 18px;background:#6b1f4a;color:#ffffff;text-decoration:none;font-weight:bold;">Sign in to Kalyria</a></p>`+
			`<p>Or copy this address into your browser:<br>%[1]s</p><p>If you did not ask for this email, you can ignore it.</p>`, html.EscapeString(link)),
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+h.MailKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		why, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		return fmt.Errorf("Resend answered %s: %s", res.Status, why)
	}
	return nil
}

func (s *Server) hosted() bool { return s.public != nil }

// user returns the account a request comes from, or store.ErrNotFound if it is not signed in.
func (s *Server) user(r *http.Request) (store.User, error) {
	if !s.hosted() {
		return s.local, nil
	}
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return store.User{}, store.ErrNotFound
	}
	return s.store.SessionUser(c.Value)
}

func (s *Server) setCookie(w http.ResponseWriter, value string, life time.Duration) {
	seconds := int(life.Seconds())
	if value == "" {
		seconds = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: value, Path: s.base + "/", MaxAge: seconds,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.public.Scheme == "https",
	})
}

func loginState(ok bool, message string) UIState {
	return UIState{Phase: "login", Feedback: &Feedback{OK: ok, Message: message}}
}

const staleLink = "This sign-in link has been used already or is more than 15 minutes old. Ask for a new one."

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	email, ok := store.CleanEmail(req.Email)
	if !ok {
		writeJSON(w, http.StatusOK, loginState(false, "That does not look like an email address. It should be like name@example.com."))
		return
	}
	token, err := s.store.CreateLink(email, sender(r))
	if errors.Is(err, store.ErrTooMany) {
		writeJSON(w, http.StatusOK, loginState(false, "Too many sign-in links have been asked for. Look for one already in your inbox, or try again in an hour."))
		return
	}
	if err == nil {
		err = s.hosting.SendLink(r.Context(), email, s.public.String()+"/?sign-in="+token)
	}
	if err != nil {
		log.Printf("sending a sign-in link: %v", err)
		writeJSON(w, http.StatusOK, loginState(false, "The sign-in email could not be sent. Please try again in a little while."))
		return
	}
	writeJSON(w, http.StatusOK, loginState(true, fmt.Sprintf("A sign-in link is on its way to %s.", email)))
}

type tokenRequest struct {
	Token string `json:"token"`
}

// handleLoginCheck says whom a link is for. Opening a link does not use it up, because mail scanners
// open links too; the player presses a button to do that.
func (s *Server) handleLoginCheck(w http.ResponseWriter, r *http.Request) {
	var req tokenRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	email, err := s.store.LinkEmail(req.Token)
	if err != nil {
		s.badLink(w, err)
		return
	}
	writeJSON(w, http.StatusOK, UIState{Phase: "login", LinkEmail: email})
}

func (s *Server) handleLoginFinish(w http.ResponseWriter, r *http.Request) {
	var req tokenRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	session, u, err := s.store.SignIn(req.Token)
	if err != nil {
		s.badLink(w, err)
		return
	}
	s.setCookie(w, session, store.SessionLife)
	s.writeTitle(w, u)
}

func (s *Server) badLink(w http.ResponseWriter, err error) {
	if !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, loginState(false, staleLink))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.store.SignOut(c.Value); err != nil {
			s.fail(w, err)
			return
		}
	}
	s.setCookie(w, "", 0)
	writeJSON(w, http.StatusOK, loginState(true, "You have signed out."))
}
