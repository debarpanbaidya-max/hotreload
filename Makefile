# hotreload Makefile
# Works on Windows (with make via Git Bash / Chocolatey), macOS, and Linux.

BINARY     := hotreload
SERVER_BIN := testserver/bin/server
GOFLAGS    :=

# Detect OS for binary extension
ifeq ($(OS),Windows_NT)
    BINARY     := hotreload.exe
    SERVER_BIN := testserver/bin/server.exe
    MKDIR      := mkdir -p
else
    MKDIR      := mkdir -p
endif

.PHONY: all build build-server run demo test clean tidy help

all: build build-server

## build: Compile the hotreload CLI tool
build:
	go build $(GOFLAGS) -o $(BINARY) ./cmd/hotreload

## build-server: Compile the demo test server
build-server:
	$(MKDIR) testserver/bin
	go build $(GOFLAGS) -o $(SERVER_BIN) ./testserver/cmd/server

## run: Run hotreload watching the testserver
run: build
	./$(BINARY) \
		--root ./testserver \
		--build "go build -o ./testserver/bin/server$(if $(filter Windows_NT,$(OS)),.exe,) ./testserver/cmd/server" \
		--exec "./testserver/bin/server$(if $(filter Windows_NT,$(OS)),.exe,)"

## demo: Same as run — alias for convenience
demo: run

## test: Run all tests
test:
	go test ./... -v -count=1

## test-race: Run tests with race detector
test-race:
	go test ./... -race -count=1

## tidy: Tidy go modules
tidy:
	go mod tidy

## clean: Remove build artifacts
clean:
	rm -f $(BINARY) hotreload.exe
	rm -rf testserver/bin

## help: Show this help
help:
	@echo "Available targets:"
	@grep -E '^##' Makefile | sed 's/## /  /'
