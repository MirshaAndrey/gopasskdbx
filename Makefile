APP     := gopasskdbx
OUTDIR  := build
LDFLAGS := -ldflags="-s -w"

# Automatically add .exe on Windows
ifeq ($(OS),Windows_NT)
    EXT := .exe
else
    EXT :=
endif

.PHONY: all build build-all test test-v clean tidy lint help

## all: build the binary for the current OS
all: build

## build: compile for the current platform
build:
	@mkdir -p $(OUTDIR)
	go build $(LDFLAGS) -o $(OUTDIR)/$(APP)$(EXT) .
	@echo "✓ Built: $(OUTDIR)/$(APP)$(EXT)"

## build-all: cross-compile for Linux, Windows, macOS (amd64 + arm64)
build-all:
	@mkdir -p $(OUTDIR)
	GOOS=linux   GOARCH=amd64  go build $(LDFLAGS) -o $(OUTDIR)/$(APP)-linux-amd64      .
	GOOS=linux   GOARCH=arm64  go build $(LDFLAGS) -o $(OUTDIR)/$(APP)-linux-arm64      .
	GOOS=windows GOARCH=amd64  go build $(LDFLAGS) -o $(OUTDIR)/$(APP)-windows-amd64.exe .
	GOOS=darwin  GOARCH=amd64  go build $(LDFLAGS) -o $(OUTDIR)/$(APP)-darwin-amd64     .
	GOOS=darwin  GOARCH=arm64  go build $(LDFLAGS) -o $(OUTDIR)/$(APP)-darwin-arm64     .
	@echo "✓ All binaries in $(OUTDIR)/"

## test: run all unit tests
test:
	go test ./...

## test-v: run tests with verbose output
test-v:
	go test -v -count=1 ./...

## tidy: synchronise go.mod / go.sum
tidy:
	go mod tidy

## clean: remove build artefacts
clean:
	rm -rf $(OUTDIR)

## lint: run golangci-lint (must be installed separately)
lint:
	golangci-lint run ./...

## help: print this help message
help:
	@grep -E '^## ' Makefile | sed 's/## /  /'
