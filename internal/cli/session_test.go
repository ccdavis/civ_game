package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSessionServeAndConnectStepByStep(t *testing.T) {
	tmp := t.TempDir()
	sock := filepath.Join(tmp, "kalyria.sock")
	seed := int64(42)

	errCh := make(chan error, 1)
	go func() {
		errCh <- ServeSession(sock, Config{
			SaveDir: filepath.Join(tmp, "saves"),
			MapDir:  filepath.Join(tmp, "maps"),
		}, "", &seed)
	}()

	// Wait briefly for the Unix socket file to appear
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(sock); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// 1. Peek startup screen
	r0, err := ConnectSession(sock, SessionRequest{Action: "peek"})
	if err != nil {
		t.Fatalf("peek failed: %v", err)
	}
	if !strings.Contains(r0.Output, "KALYRIA: CHRONICLES OF THE LONG DESCENT") || !strings.Contains(r0.Prompt, "Select option:") {
		t.Fatalf("unexpected startup peek: prompt=%q out=%q", r0.Prompt, r0.Output)
	}

	// 2. Start new game -> pick Orestia (2) -> native doctrine ("")
	r1, err := ConnectSession(sock, SessionRequest{Action: "send", Inputs: []string{"1", "2", ""}})
	if err != nil {
		t.Fatalf("send setup failed: %v", err)
	}
	if !strings.Contains(r1.Output, "YEAR 1") || !strings.Contains(r1.Prompt, "Council order:") {
		t.Fatalf("expected Year 1 Council order, got prompt=%q", r1.Prompt)
	}

	// 3. Advance Year 1 ("0")
	r2, err := ConnectSession(sock, SessionRequest{Action: "send", Inputs: []string{"0"}})
	if err != nil {
		t.Fatalf("send end year failed: %v", err)
	}
	// Foreign envoys may arrive with a proposal before the year is played out; accept each.
	for guard := 0; strings.Contains(r2.Prompt, "Your answer (y / n)") && guard < 8; guard++ {
		more, err := ConnectSession(sock, SessionRequest{Action: "send", Inputs: []string{"y"}})
		if err != nil {
			t.Fatalf("answering an envoy failed: %v", err)
		}
		r2.Output += more.Output
		r2.Prompt = more.Prompt
	}
	if !strings.Contains(r2.Output, "CHRONICLE OF YEAR 1") || !strings.Contains(r2.Output, "YEAR 2") {
		t.Fatalf("expected Year 1 chronicle and Year 2 banner, got:\n%s", r2.Output)
	}

	// 4. Quit cleanly ("q", "n")
	r3, err := ConnectSession(sock, SessionRequest{Action: "send", Inputs: []string{"q", "n"}})
	if err != nil {
		t.Fatalf("send quit failed: %v", err)
	}
	if !r3.Done {
		t.Fatalf("expected session Done=true after quit")
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("ServeSession returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("ServeSession did not exit after game ended")
	}
}
