package cli

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

// SessionRequest is sent by a --connect client to a --serve session server.
type SessionRequest struct {
	Action string   `json:"action"` // "peek" or "send"
	Inputs []string `json:"inputs,omitempty"`
}

// SessionResponse is returned by a --serve session server after reaching the next prompt or game end.
type SessionResponse struct {
	Output      string `json:"output"`
	Prompt      string `json:"prompt"`
	Done        bool   `json:"done"`
	PausedEarly bool   `json:"paused_early,omitempty"`
}

type promptEvent struct {
	output string
	prompt string
	done   bool
}

func isReactivePrompt(prompt string) bool {
	for _, kw := range []string{
		"Choose Round",
		"Ride out to visit",
		"home militia",
		"Your answer (y / n)",
		"military passage",
		"Force passage",
		"Stay in the field",
		"Continue governing",
	} {
		if strings.Contains(prompt, kw) {
			return true
		}
	}
	return false
}

// ServeSession runs Kalyria headlessly behind a Unix domain socket so external agents or tools
// can play step-by-step via ConnectSession without PTY scraping or timing races.
func ServeSession(sockPath string, cfg Config, loadPath string, seed *int64) error {
	// Clear a socket left by an earlier session, but never delete anything else of that name.
	if info, err := os.Lstat(sockPath); err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return fmt.Errorf("%s already exists and is not a socket", sockPath)
		}
		_ = os.Remove(sockPath)
	}
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		return fmt.Errorf("listen unix %s: %w", sockPath, err)
	}
	defer func() {
		ln.Close()
		_ = os.Remove(sockPath)
	}()

	var buf bytes.Buffer
	promptCh := make(chan promptEvent)
	inputCh := make(chan string)

	cfg.UseColor = false
	cfg.In = strings.NewReader("")
	cfg.Out = &buf
	cfg.PromptFn = func(prompt string) (string, bool) {
		out := buf.String()
		buf.Reset()
		promptCh <- promptEvent{output: out, prompt: prompt}
		inp, ok := <-inputCh
		return inp, ok
	}

	app := New(cfg)
	go func() {
		app.Run(loadPath, seed)
		out := buf.String()
		buf.Reset()
		promptCh <- promptEvent{output: out, done: true}
		close(promptCh)
	}()

	// Wait for the initial screen + first prompt before accepting clients.
	ev := <-promptCh
	lastOutput := ev.output
	curPrompt := ev.prompt
	done := ev.done

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}

		shouldStop := handleSessionConn(conn, promptCh, inputCh, &lastOutput, &curPrompt, &done)
		conn.Close()
		if shouldStop {
			close(inputCh)
			return nil
		}
	}
}

func handleSessionConn(
	conn net.Conn,
	promptCh <-chan promptEvent,
	inputCh chan<- string,
	lastOutput *string,
	curPrompt *string,
	done *bool,
) bool {
	var req SessionRequest
	if err := json.UnmarshalRead(conn, &req); err != nil {
		return false
	}

	var resp SessionResponse
	switch req.Action {
	case "peek", "":
		resp = SessionResponse{
			Output: *lastOutput,
			Prompt: *curPrompt,
			Done:   *done,
		}
	case "send":
		if *done {
			resp = SessionResponse{Output: "", Prompt: "", Done: true}
		} else {
			var acc strings.Builder
			pausedEarly := false
			for i, inp := range req.Inputs {
				inputCh <- inp
				ev, ok := <-promptCh
				if !ok {
					*done = true
					break
				}
				acc.WriteString(ev.output)
				*curPrompt = ev.prompt
				*done = ev.done
				if ev.done {
					break
				}
				if i < len(req.Inputs)-1 && isReactivePrompt(*curPrompt) {
					pausedEarly = true
					break
				}
			}
			*lastOutput = acc.String()
			resp = SessionResponse{
				Output:      *lastOutput,
				Prompt:      *curPrompt,
				Done:        *done,
				PausedEarly: pausedEarly,
			}
		}
	}

	_ = json.MarshalWrite(conn, resp)
	return *done
}

// ConnectSession sends a peek or send request to a running ServeSession Unix socket.
func ConnectSession(sockPath string, req SessionRequest) (SessionResponse, error) {
	conn, err := net.Dial("unix", sockPath)
	if err != nil {
		return SessionResponse{}, fmt.Errorf("connect unix %s: %w", sockPath, err)
	}
	defer conn.Close()

	if err := json.MarshalWrite(conn, req); err != nil {
		return SessionResponse{}, fmt.Errorf("write request: %w", err)
	}
	if uc, ok := conn.(*net.UnixConn); ok {
		_ = uc.CloseWrite()
	}

	var resp SessionResponse
	if err := json.UnmarshalRead(conn, &resp); err != nil {
		return SessionResponse{}, fmt.Errorf("read response: %w", err)
	}
	return resp, nil
}
