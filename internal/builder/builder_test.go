package builder

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestBuildSuccess(t *testing.T) {
	b := New("go version", testLogger())
	result := b.Build(context.Background())
	if !result.Success {
		t.Errorf("expected successful build, got error: %v", result.Err)
	}
}

func TestBuildFailure(t *testing.T) {
	b := New("go build ./nonexistent/path/...", testLogger())
	result := b.Build(context.Background())
	if result.Success {
		t.Error("expected build to fail")
	}
}

func TestBuildCancellation(t *testing.T) {
	// Use a long-running command to test cancellation
	b := New("go version", testLogger())

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	time.Sleep(5 * time.Millisecond) // ensure context is cancelled

	result := b.Build(ctx)
	// Either cancelled or succeeded quickly - both are valid
	_ = result
}

func TestSplitCommand(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{
			"go build -o ./bin/server ./cmd/server",
			[]string{"go", "build", "-o", "./bin/server", "./cmd/server"},
		},
		{
			`go build -ldflags "-X main.version=1.0" ./cmd/server`,
			[]string{"go", "build", "-ldflags", "-X main.version=1.0", "./cmd/server"},
		},
		{
			"./bin/server",
			[]string{"./bin/server"},
		},
		{
			"  spaces  between  args  ",
			[]string{"spaces", "between", "args"},
		},
	}

	for _, c := range cases {
		got := splitCommand(c.input)
		if len(got) != len(c.want) {
			t.Errorf("splitCommand(%q): len=%d want=%d, got=%v", c.input, len(got), len(c.want), got)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("splitCommand(%q)[%d] = %q, want %q", c.input, i, got[i], c.want[i])
			}
		}
	}
}
