package builder

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"
)

// Result holds the outcome of a build attempt.
type Result struct {
	Success  bool
	Output   string
	Duration time.Duration
	Err      error
}

// Builder runs a build command and supports cancellation.
type Builder struct {
	cmd    string
	logger *slog.Logger
}

// New creates a Builder for the given shell command string.
func New(cmd string, logger *slog.Logger) *Builder {
	return &Builder{
		cmd:    cmd,
		logger: logger,
	}
}

// Build executes the build command and returns the result.
func (b *Builder) Build(ctx context.Context) Result {
	start := time.Now()

	b.logger.Info("build started", "cmd", b.cmd)

	args := splitCommand(b.cmd)
	if len(args) == 0 {
		return Result{
			Success: false,
			Err:     fmt.Errorf("empty build command"),
		}
	}

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)

	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &outBuf

	// allow killing process trees
	setProcAttr(cmd)

	err := cmd.Run()

	duration := time.Since(start)
	output := strings.TrimSpace(outBuf.String())

	// Build cancelled
	if ctx.Err() != nil {
		b.logger.Warn("build cancelled",
			"duration", duration,
		)

		return Result{
			Success:  false,
			Output:   output,
			Duration: duration,
			Err:      ctx.Err(),
		}
	}

	// Build failed
	if err != nil {
		b.logger.Error("build failed",
			"duration", duration,
			"error", err,
		)

		if output != "" {
			b.logger.Debug("build output", "output", output)
		}

		return Result{
			Success:  false,
			Output:   output,
			Duration: duration,
			Err:      err,
		}
	}

	// Build success
	b.logger.Info("build succeeded",
		"duration", duration,
	)

	return Result{
		Success:  true,
		Output:   output,
		Duration: duration,
	}
}

// splitCommand splits a command string into arguments.
// Supports simple quoting.
func splitCommand(cmd string) []string {
	var args []string
	var current strings.Builder

	inQuote := false
	var quoteChar rune

	for _, ch := range cmd {
		switch {
		case inQuote:
			if ch == quoteChar {
				inQuote = false
			} else {
				current.WriteRune(ch)
			}

		case ch == '"' || ch == '\'':
			inQuote = true
			quoteChar = ch

		case ch == ' ' || ch == '\t':
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}

		default:
			current.WriteRune(ch)
		}
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	return args
}
