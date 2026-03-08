hotreload

A production-style hot reload CLI tool for Go projects.

It watches your project files, rebuilds the application on changes, and automatically restarts the server — typically within 300ms–2s.

The tool is designed with robust process control, smart filtering, build caching, and observability, making it similar to professional developer tooling.

Quick Start (Windows)
run-demo.bat

Then open:

http://localhost:8080

Edit:

testserver/cmd/server/main.go

Save the file and watch the server rebuild and restart automatically.

Manual Usage
hotreload --root <dir> --build "<cmd>" --exec "<cmd>"

Example:

hotreload.exe ^
  --root ./myproject ^
  --build "go build -o ./bin/server.exe ./cmd/server" ^
  --exec "./bin/server.exe"
Building from Source

Requirements:

Go 1.22+

Build CLI:

go mod tidy
go build -o hotreload.exe ./cmd/hotreload
Architecture
hotreload/
├── cmd/hotreload/        CLI entrypoint
├── internal/
│   ├── watcher/          Recursive fsnotify watcher
│   ├── debounce/         Event coalescing system
│   ├── builder/          Build command execution
│   ├── runner/           Server process lifecycle manager
│   ├── filter/           Path filtering rules
│   └── supervisor/       Central event orchestration
├── testserver/           Demo HTTP server
└── run-demo.bat          One-click Windows demo
System Pipeline
filesystem event
      ↓
watcher
      ↓
filter
      ↓
debounce (500ms)
      ↓
build
      ↓
restart server
Features
Core Hot Reload Engine

Recursive file watching using fsnotify

Automatic rebuild on file changes

Immediate initial build on startup

Real-time build logs

Automatic server restart after rebuild

Smart Event Handling

Editor saves generate multiple filesystem events:

WRITE
WRITE
CHMOD

The debounce module merges these into a single rebuild.

Smart File Filtering

Only relevant files trigger rebuilds.

Ignored directories:

.git
node_modules
vendor
bin
dist
build

Ignored files:

*.tmp
*.swp
*.log
*.bak
.DS_Store
Thumbs.db

Only these trigger rebuilds:

.go
go.mod
go.sum
Build Failure Protection

If a build fails:

build failed — keeping previous server running

The server continues running until the code is fixed.

Smart Build Caching

The tool hashes files using SHA256.

If a file is saved but its content did not change:

skipping build (no effective code change)

This avoids unnecessary rebuilds.

Crash Loop Protection

If the server repeatedly crashes:

server exited with error
restart backoff applied

The system introduces delays to prevent infinite restart loops.

Observability Metrics

Runtime metrics are collected:

fs_events
effective_changes
builds_triggered
build_failures
avg_build_time
avg_reload_latency

Metrics are printed periodically in logs.

HTTP Metrics Endpoint

Runtime stats are exposed via HTTP:

http://localhost:9090/hotreload/stats

Example output:

{
 "fs_events": 15,
 "effective_changes": 4,
 "builds_triggered": 3,
 "build_failures": 1,
 "avg_build_time": "1.1s",
 "avg_reload_latency": "450ms"
}
Developer-Friendly Reload Logs

After rebuild:

🔥 hot reload successful
file=main.go
build_time=320ms
restart_time=7ms
total_reload=330ms

This gives developers immediate feedback.

Concurrency Design

The supervisor coordinates the system:

watcher → debounce → build → restart

Key synchronization mechanisms:

buildMu prevents concurrent builds

build contexts support cancellation

server process lifecycle is strictly controlled

metrics are protected by a separate mutex

Testing

Run tests:

go test ./... -v

Modules tested:

debounce
filter
builder
runner
Design Goals

The project focuses on:

reliability

fast rebuild times

safe process management

observability

developer productivity
