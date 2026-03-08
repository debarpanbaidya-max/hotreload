package supervisor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/debarpanbaidya-max/hotreload/internal/builder"
	"github.com/debarpanbaidya-max/hotreload/internal/debounce"
	"github.com/debarpanbaidya-max/hotreload/internal/filter"
	"github.com/debarpanbaidya-max/hotreload/internal/runner"
	"github.com/debarpanbaidya-max/hotreload/internal/watcher"
)

const debounceDuration = 500 * time.Millisecond

type Config struct {
	Root     string
	BuildCmd string
	ExecCmd  string
	Logger   *slog.Logger
}

type Supervisor struct {
	cfg Config

	filter  *filter.Filter
	builder *builder.Builder
	runner  *runner.Runner
	watcher *watcher.Watcher

	buildMu      sync.Mutex
	cancelBuild  context.CancelFunc
	buildRunning bool
	buildPending bool

	// fileHashes tracks SHA256 hashes of files to detect
	// real content changes. It is accessed only from the
	// supervisor event-loop goroutine, so no additional
	// locking is required.
	fileHashes map[string]string

	metricsMu sync.Mutex

	fsEvents        int64
	effectiveEvents int64
	buildsTriggered int64
	buildFailures   int64
	totalBuildTime  time.Duration
	totalReloadTime time.Duration
}

func New(cfg Config) *Supervisor {

	f := filter.New(nil)
	b := builder.New(cfg.BuildCmd, cfg.Logger)
	r := runner.New(cfg.ExecCmd, cfg.Logger)

	return &Supervisor{
		cfg:        cfg,
		filter:     f,
		builder:    b,
		runner:     r,
		fileHashes: make(map[string]string),
	}
}

func (s *Supervisor) Run(ctx context.Context) error {

	w, err := watcher.New(s.cfg.Root, s.filter, s.cfg.Logger)
	if err != nil {
		return err
	}

	s.watcher = w
	defer w.Close()

	if err := w.Start(ctx); err != nil {
		return err
	}

	deb := debounce.New(
		debounceDuration,
		func() {
			s.queueBuild(ctx)
		},
	)

	defer deb.Stop()

	go s.printStats(ctx)
	go s.startStatsServer()

	s.cfg.Logger.Info("triggering initial build")

	go s.queueBuild(ctx)

	for {

		select {

		case <-ctx.Done():

			s.cfg.Logger.Info("supervisor shutting down")
			s.runner.Stop()
			return nil

		case ev, ok := <-w.Events():

			if !ok {
				return nil
			}

			s.metricsMu.Lock()
			s.fsEvents++
			s.metricsMu.Unlock()

			hash, err := hashFile(ev.Path)

			if err == nil {

				if prev, exists := s.fileHashes[ev.Path]; exists && prev == hash {

					s.cfg.Logger.Info(
						"skipping build (no effective code change)",
						"path", ev.Path,
					)

					continue
				}

				s.fileHashes[ev.Path] = hash
			}

			s.metricsMu.Lock()
			s.effectiveEvents++
			s.metricsMu.Unlock()

			s.cfg.Logger.Debug(
				"file change detected",
				"path", ev.Path,
				"op", ev.Op.String(),
			)

			deb.Trigger()

		case err, ok := <-w.Errors():

			if !ok {
				continue
			}

			s.cfg.Logger.Warn("watcher error", "error", err)
		}
	}
}

func (s *Supervisor) queueBuild(ctx context.Context) {

	s.buildMu.Lock()

	if s.buildRunning {

		s.buildPending = true
		s.buildMu.Unlock()
		return
	}

	s.buildRunning = true
	s.buildMu.Unlock()

	go s.runBuild(ctx)
}

func (s *Supervisor) runBuild(ctx context.Context) {

	start := time.Now()

	s.buildMu.Lock()

	if s.cancelBuild != nil {
		s.cancelBuild()
	}

	buildCtx, cancel := context.WithCancel(ctx)
	s.cancelBuild = cancel

	s.buildMu.Unlock()

	defer func() {

		s.buildMu.Lock()

		s.cancelBuild = nil
		s.buildRunning = false

		if s.buildPending {

			s.buildPending = false
			s.buildRunning = true
			s.buildMu.Unlock()

			go s.runBuild(ctx)
			return
		}

		s.buildMu.Unlock()
		cancel()
	}()

	s.metricsMu.Lock()
	s.buildsTriggered++
	s.metricsMu.Unlock()

	result := s.builder.Build(buildCtx)

	if buildCtx.Err() != nil {
		return
	}

	s.metricsMu.Lock()
	s.totalBuildTime += result.Duration
	s.metricsMu.Unlock()

	if !result.Success {

		s.metricsMu.Lock()
		s.buildFailures++
		s.metricsMu.Unlock()

		s.cfg.Logger.Error(
			"build failed — keeping previous server running",
			"error", result.Err,
		)

		return
	}

	restartStart := time.Now()

	s.cfg.Logger.Info(
		"build succeeded — restarting server",
		"build_duration", result.Duration,
	)

	if err := s.runner.Start(ctx); err != nil {

		s.cfg.Logger.Error("failed to start server", "error", err)
		return
	}

	restartDur := time.Since(restartStart)

	s.metricsMu.Lock()
	s.totalReloadTime += restartDur
	s.metricsMu.Unlock()

	reloadLatency := time.Since(start)

	s.cfg.Logger.Info(
		"🔥 hot reload successful",
		"build_time", result.Duration,
		"restart_time", restartDur,
		"total_reload", reloadLatency,
	)
}

func (s *Supervisor) startStatsServer() {

	mux := http.NewServeMux()

	mux.HandleFunc("/hotreload/stats", func(w http.ResponseWriter, r *http.Request) {

		s.metricsMu.Lock()
		defer s.metricsMu.Unlock()

		var avgBuild time.Duration
		var avgReload time.Duration

		if s.buildsTriggered > 0 {

			avgBuild = s.totalBuildTime / time.Duration(s.buildsTriggered)
			avgReload = s.totalReloadTime / time.Duration(s.buildsTriggered)
		}

		stats := map[string]interface{}{
			"fs_events":          s.fsEvents,
			"effective_changes":  s.effectiveEvents,
			"builds_triggered":   s.buildsTriggered,
			"build_failures":     s.buildFailures,
			"avg_build_time":     avgBuild.String(),
			"avg_reload_latency": avgReload.String(),
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(stats)
	})

	s.cfg.Logger.Info(
		"stats server running",
		"url", "http://localhost:9090/hotreload/stats",
	)

	if err := http.ListenAndServe(":9090", mux); err != nil {
		s.cfg.Logger.Warn(
			"stats server failed to start",
			"error", err,
		)
	}
}

func (s *Supervisor) printStats(ctx context.Context) {

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for {

		select {

		case <-ctx.Done():
			return

		case <-ticker.C:

			s.metricsMu.Lock()

			var avgBuild time.Duration
			var avgReload time.Duration

			if s.buildsTriggered > 0 {

				avgBuild = s.totalBuildTime / time.Duration(s.buildsTriggered)
				avgReload = s.totalReloadTime / time.Duration(s.buildsTriggered)
			}

			s.cfg.Logger.Info(
				"hotreload stats",
				"fs_events", s.fsEvents,
				"effective_changes", s.effectiveEvents,
				"builds_triggered", s.buildsTriggered,
				"build_failures", s.buildFailures,
				"avg_build_time", avgBuild,
				"avg_reload_latency", avgReload,
			)

			s.metricsMu.Unlock()
		}
	}
}

func hashFile(path string) (string, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(data)

	return hex.EncodeToString(hash[:]), nil
}
