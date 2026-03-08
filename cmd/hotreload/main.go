package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/debarpanbaidya-max/hotreload/internal/supervisor"
)

const version = "1.1.0"

func main() {

	root := flag.String("root", ".", "Directory to watch for file changes")
	build := flag.String("build", "", "Build command to run on changes (required)")
	exec := flag.String("exec", "", "Command to run the built server (required)")
	logLevel := flag.String("log", "debug", "Log level: debug, info, warn, error")
	ver := flag.Bool("version", false, "Print version and exit")

	flag.Parse()

	if *ver {
		fmt.Printf("hotreload v%s\n", version)
		os.Exit(0)
	}

	if *build == "" {
		fmt.Fprintln(os.Stderr, "error: --build is required")
		os.Exit(1)
	}

	if *exec == "" {
		fmt.Fprintln(os.Stderr, "error: --exec is required")
		os.Exit(1)
	}

	level := parseLogLevel(*logLevel)

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})

	logger := slog.New(handler)

	slog.SetDefault(logger)

	slog.Info(
		"hotreload starting",
		"version", version,
		"go_version", runtime.Version(),
		"os", runtime.GOOS,
		"arch", runtime.GOARCH,
		"root", *root,
		"build_cmd", *build,
		"exec_cmd", *exec,
	)

	cfg := supervisor.Config{
		Root:     *root,
		BuildCmd: *build,
		ExecCmd:  *exec,
		Logger:   logger,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	start := time.Now()

	sup := supervisor.New(cfg)

	if err := sup.Run(ctx); err != nil {

		slog.Error(
			"hotreload exited with error",
			"error", err,
		)

		os.Exit(1)
	}

	slog.Info(
		"hotreload stopped cleanly",
		"uptime", time.Since(start),
	)
}

func parseLogLevel(level string) slog.Level {

	switch level {

	case "debug":
		return slog.LevelDebug

	case "info":
		return slog.LevelInfo

	case "warn":
		return slog.LevelWarn

	case "error":
		return slog.LevelError

	default:
		return slog.LevelDebug
	}
}
