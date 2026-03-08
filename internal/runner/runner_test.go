package runner

import (
	"log/slog"
	"os"
	"testing"
	"time"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestCrashLoopDetection(t *testing.T) {
	r := New("echo test", testLogger())

	// Record 9 crashes — should NOT stop yet
	for i := 0; i < 9; i++ {
		r.recordCrash()
	}

	_, stop := r.checkCrashLoop()
	if stop {
		t.Error("should not stop after 9 crashes")
	}

	// Record 1 more — should stop now
	r.recordCrash()

	_, stop = r.checkCrashLoop()
	if !stop {
		t.Error("should stop after 10 crashes within window")
	}
}

func TestCrashLoopWindowExpiry(t *testing.T) {
	r := New("echo test", testLogger())

	// Manually inject old crashes outside the window
	r.crashesMu.Lock()
	old := time.Now().Add(-90 * time.Second) // older than 60s window
	for i := 0; i < 10; i++ {
		r.crashes = append(r.crashes, old)
	}
	r.crashesMu.Unlock()

	// All old crashes — should not trigger stop
	_, stop := r.checkCrashLoop()
	if stop {
		t.Error("old crashes outside window should not trigger stop")
	}
}

func TestCrashBackoff(t *testing.T) {
	r := New("echo test", testLogger())

	r.recordCrash()
	r.recordCrash()

	delay, stop := r.checkCrashLoop()
	if stop {
		t.Error("should not stop at 2 crashes")
	}
	if delay == 0 {
		t.Error("expected backoff delay after 2 crashes")
	}
}

func TestSplitCommand(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{"./bin/server", []string{"./bin/server"}},
		{"./bin/server --port 8080", []string{"./bin/server", "--port", "8080"}},
		{`./bin/server --name "my server"`, []string{"./bin/server", "--name", "my server"}},
	}

	for _, c := range cases {
		got := splitCommand(c.input)
		if len(got) != len(c.want) {
			t.Errorf("splitCommand(%q) = %v, want %v", c.input, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("splitCommand(%q)[%d] = %q, want %q", c.input, i, got[i], c.want[i])
			}
		}
	}
}
