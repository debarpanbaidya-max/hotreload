package watcher

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/debarpanbaidya-max/hotreload/internal/filter"
	"github.com/fsnotify/fsnotify"
)

type Event struct {
	Path string
	Op   fsnotify.Op
}

type Watcher struct {
	root   string
	filter *filter.Filter
	logger *slog.Logger

	fsw    *fsnotify.Watcher
	events chan Event
	errors chan error

	watched   map[string]struct{}
	lastEvent map[string]time.Time

	eventsReceived int64
	eventsEmitted  int64
	eventsDropped  int64

	mu sync.Mutex
}

func New(root string, f *filter.Filter, logger *slog.Logger) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		root:      root,
		filter:    f,
		logger:    logger,
		fsw:       fsw,
		events:    make(chan Event, 256),
		errors:    make(chan error, 16),
		watched:   make(map[string]struct{}),
		lastEvent: make(map[string]time.Time),
	}

	return w, nil
}

func (w *Watcher) Events() <-chan Event {
	return w.events
}

func (w *Watcher) Errors() <-chan error {
	return w.errors
}

func (w *Watcher) Start(ctx context.Context) error {
	if err := w.addDirRecursive(w.root); err != nil {
		return err
	}

	w.logger.Info("watcher started",
		"root", w.root,
		"dirs_watched", w.watchedCount(),
	)

	go w.loop(ctx)

	return nil
}

func (w *Watcher) Close() {
	_ = w.fsw.Close()
}

func (w *Watcher) loop(ctx context.Context) {
	defer close(w.events)

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("watcher shutting down",
				"events_received", w.eventsReceived,
				"events_emitted", w.eventsEmitted,
				"events_dropped", w.eventsDropped,
			)
			return

		case ev, ok := <-w.fsw.Events:
			if !ok {
				return
			}

			w.eventsReceived++
			w.handleFSEvent(ev)

		case err, ok := <-w.fsw.Errors:
			if !ok {
				return
			}

			w.logger.Warn("fsnotify error", "error", err)

			select {
			case w.errors <- err:
			default:
			}
		}
	}
}

func (w *Watcher) handleFSEvent(ev fsnotify.Event) {
	path := ev.Name

	if w.filter.ShouldIgnorePath(path) {
		return
	}

	w.logger.Debug("fs event",
		"op", ev.Op.String(),
		"path", path,
	)

	if ev.Op&fsnotify.Create != 0 {
		info, err := os.Stat(path)
		if err == nil && info.IsDir() {
			if !w.filter.ShouldIgnoreDir(path) {
				if err := w.addDirRecursive(path); err != nil {
					w.logger.Warn("failed to watch new dir",
						"path", path,
						"error", err,
					)
				} else {
					w.logger.Info("watching new directory", "path", path)
				}
			}
			return
		}
	}

	if ev.Op&fsnotify.Remove != 0 || ev.Op&fsnotify.Rename != 0 {
		w.removeDir(path)
	}

	// ⭐ Deduplicate rapid events
	now := time.Now()

	w.mu.Lock()
	last, seen := w.lastEvent[path]
	if seen && now.Sub(last) < 50*time.Millisecond {
		w.mu.Unlock()
		w.eventsDropped++
		return
	}

	w.lastEvent[path] = now
	w.mu.Unlock()

	// ⭐ Only rebuild for Go-relevant files
	if !strings.HasSuffix(path, ".go") &&
		!strings.HasSuffix(path, "go.mod") &&
		!strings.HasSuffix(path, "go.sum") {
		return
	}

	select {
	case w.events <- Event{Path: path, Op: ev.Op}:
		w.eventsEmitted++

	default:
		w.eventsDropped++
		w.logger.Warn("event channel full, dropping event", "path", path)
	}
}

func (w *Watcher) addDirRecursive(root string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {

		if err != nil {
			w.logger.Warn("walkdir error",
				"path", path,
				"error", err,
			)
			return nil
		}

		if !d.IsDir() {
			return nil
		}

		if w.filter.ShouldIgnoreDir(path) {
			return filepath.SkipDir
		}

		return w.addDir(path)
	})
}

func (w *Watcher) addDir(path string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, exists := w.watched[path]; exists {
		return nil
	}

	if err := w.fsw.Add(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	w.watched[path] = struct{}{}

	w.logger.Debug("watching directory", "path", path)

	return nil
}

func (w *Watcher) removeDir(path string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, exists := w.watched[path]; !exists {
		return
	}

	_ = w.fsw.Remove(path)
	delete(w.watched, path)

	w.logger.Debug("stopped watching directory", "path", path)
}

func (w *Watcher) watchedCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return len(w.watched)
}
