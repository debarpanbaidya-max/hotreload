package runner

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

const (
	gracefulShutdownTimeout = 2 * time.Second
	crashLoopWindow         = 60 * time.Second
	crashLoopMaxRestarts    = 10
	crashBackoffDelay       = 5 * time.Second
)

type Runner struct {
	execCmd string
	logger  *slog.Logger

	mu      sync.Mutex
	current *process

	crashes   []time.Time
	crashesMu sync.Mutex

	running   atomic.Bool
	startTime atomic.Int64
}

type process struct {
	cmd  *exec.Cmd
	done chan struct{}
}

func New(execCmd string, logger *slog.Logger) *Runner {
	return &Runner{
		execCmd: execCmd,
		logger:  logger,
	}
}

func (r *Runner) Start(ctx context.Context) error {

	// Stop existing process first
	r.Stop()

	// Crash loop protection
	if delay, stop := r.checkCrashLoop(); stop {
		r.logger.Error("crash loop detected — too many restarts",
			"max_restarts", crashLoopMaxRestarts,
			"window", crashLoopWindow,
		)
		return nil
	} else if delay > 0 {
		r.logger.Warn("restart backoff applied", "delay", delay)

		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	args := splitCommand(r.execCmd)
	if len(args) == 0 {
		r.logger.Error("empty exec command")
		return nil
	}

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)

	cmd.Stdout = &prefixWriter{w: os.Stdout, prefix: "[server] "}
	cmd.Stderr = &prefixWriter{w: os.Stderr, prefix: "[server] "}

	setProcAttr(cmd)

	if err := cmd.Start(); err != nil {
		r.logger.Error("failed to start server", "error", err, "cmd", r.execCmd)
		return err
	}

	r.logger.Info("server started",
		"pid", cmd.Process.Pid,
		"cmd", r.execCmd,
	)

	r.running.Store(true)
	r.startTime.Store(time.Now().UnixNano())

	proc := &process{
		cmd:  cmd,
		done: make(chan struct{}),
	}

	r.mu.Lock()
	r.current = proc
	r.mu.Unlock()

	go func() {
		defer close(proc.done)

		err := cmd.Wait()
		r.running.Store(false)

		uptime := time.Since(time.Unix(0, r.startTime.Load()))

		if err != nil {
			r.logger.Warn("server exited with error",
				"error", err,
				"uptime", uptime,
			)
			r.recordCrash()
		} else {
			r.logger.Info("server exited cleanly",
				"uptime", uptime,
			)
		}
	}()

	return nil
}

func (r *Runner) Stop() {

	r.mu.Lock()
	proc := r.current
	r.current = nil
	r.mu.Unlock()

	if proc == nil {
		return
	}

	r.logger.Info("stopping server",
		"pid", proc.cmd.Process.Pid,
	)

	killProcess(proc.cmd, r.logger)

	select {
	case <-proc.done:
		r.logger.Info("server stopped")

	case <-time.After(gracefulShutdownTimeout + 500*time.Millisecond):
		r.logger.Warn("server did not exit after kill timeout")
	}

	r.running.Store(false)
}

func (r *Runner) IsRunning() bool {
	return r.running.Load()
}

func (r *Runner) recordCrash() {
	r.crashesMu.Lock()
	defer r.crashesMu.Unlock()

	now := time.Now()
	r.crashes = append(r.crashes, now)

	cutoff := now.Add(-crashLoopWindow)

	fresh := r.crashes[:0]

	for _, t := range r.crashes {
		if t.After(cutoff) {
			fresh = append(fresh, t)
		}
	}

	r.crashes = fresh
}

func (r *Runner) checkCrashLoop() (delay time.Duration, stop bool) {

	r.crashesMu.Lock()
	defer r.crashesMu.Unlock()

	now := time.Now()
	cutoff := now.Add(-crashLoopWindow)

	fresh := r.crashes[:0]

	for _, t := range r.crashes {
		if t.After(cutoff) {
			fresh = append(fresh, t)
		}
	}

	r.crashes = fresh
	n := len(r.crashes)

	if n >= crashLoopMaxRestarts {

		r.logger.Error("crash loop protection triggered",
			"recent_crashes", n,
			"window", crashLoopWindow,
		)

		return 0, true
	}

	if n >= 2 {
		return crashBackoffDelay, false
	}

	return 0, false
}

type prefixWriter struct {
	w      io.Writer
	prefix string
}

func (pw *prefixWriter) Write(p []byte) (int, error) {

	out := append([]byte(pw.prefix), p...)
	_, err := pw.w.Write(out)

	return len(p), err
}

func splitCommand(cmd string) []string {

	var args []string
	var current []byte

	inQuote := false
	quoteChar := byte(0)

	for i := 0; i < len(cmd); i++ {

		ch := cmd[i]

		switch {

		case inQuote:

			if ch == quoteChar {
				inQuote = false
			} else {
				current = append(current, ch)
			}

		case ch == '"' || ch == '\'':
			inQuote = true
			quoteChar = ch

		case ch == ' ' || ch == '\t':

			if len(current) > 0 {
				args = append(args, string(current))
				current = current[:0]
			}

		default:
			current = append(current, ch)
		}
	}

	if len(current) > 0 {
		args = append(args, string(current))
	}

	return args
}
