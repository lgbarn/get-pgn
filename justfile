# Chess PGN Downloader Build System
# Refactored with cmd/ structure

# Configuration
bindir := "bin"
coverdir := "coverage"

# Set GO111MODULE for all recipes
export GO111MODULE := "on"

# Default recipe - show available commands
default:
    @just --list

# ============================================================================
# BUILD RECIPES
# ============================================================================

# Build all tools for all platforms (6 binaries each = 12 total)
build: build-get-pgn build-get-li-pgn

# Build get-pgn for all platforms
build-get-pgn: _ensure-bin
    GOOS=windows GOARCH=amd64 go build -o {{bindir}}/get-pgn-windows-amd64.exe ./cmd/get-pgn
    GOOS=windows GOARCH=arm64 go build -o {{bindir}}/get-pgn-windows-arm64.exe ./cmd/get-pgn
    GOOS=linux GOARCH=amd64 go build -o {{bindir}}/get-pgn-linux-amd64 ./cmd/get-pgn
    GOOS=linux GOARCH=arm64 go build -o {{bindir}}/get-pgn-linux-arm64 ./cmd/get-pgn
    GOOS=darwin GOARCH=amd64 go build -o {{bindir}}/get-pgn-darwin-amd64 ./cmd/get-pgn
    GOOS=darwin GOARCH=arm64 go build -o {{bindir}}/get-pgn-darwin-arm64 ./cmd/get-pgn

# Build get-li-pgn for all platforms
build-get-li-pgn: _ensure-bin
    GOOS=windows GOARCH=amd64 go build -o {{bindir}}/get-li-pgn-windows-amd64.exe ./cmd/get-li-pgn
    GOOS=windows GOARCH=arm64 go build -o {{bindir}}/get-li-pgn-windows-arm64.exe ./cmd/get-li-pgn
    GOOS=linux GOARCH=amd64 go build -o {{bindir}}/get-li-pgn-linux-amd64 ./cmd/get-li-pgn
    GOOS=linux GOARCH=arm64 go build -o {{bindir}}/get-li-pgn-linux-arm64 ./cmd/get-li-pgn
    GOOS=darwin GOARCH=amd64 go build -o {{bindir}}/get-li-pgn-darwin-amd64 ./cmd/get-li-pgn
    GOOS=darwin GOARCH=arm64 go build -o {{bindir}}/get-li-pgn-darwin-arm64 ./cmd/get-li-pgn

# Build for current platform only (fast local build)
build-local: _ensure-bin
    go build -o {{bindir}}/get-pgn ./cmd/get-pgn
    go build -o {{bindir}}/get-li-pgn ./cmd/get-li-pgn

# Build for specific OS (all architectures)
build-windows: _ensure-bin
    GOOS=windows GOARCH=amd64 go build -o {{bindir}}/get-pgn-windows-amd64.exe ./cmd/get-pgn
    GOOS=windows GOARCH=arm64 go build -o {{bindir}}/get-pgn-windows-arm64.exe ./cmd/get-pgn
    GOOS=windows GOARCH=amd64 go build -o {{bindir}}/get-li-pgn-windows-amd64.exe ./cmd/get-li-pgn
    GOOS=windows GOARCH=arm64 go build -o {{bindir}}/get-li-pgn-windows-arm64.exe ./cmd/get-li-pgn

build-linux: _ensure-bin
    GOOS=linux GOARCH=amd64 go build -o {{bindir}}/get-pgn-linux-amd64 ./cmd/get-pgn
    GOOS=linux GOARCH=arm64 go build -o {{bindir}}/get-pgn-linux-arm64 ./cmd/get-pgn
    GOOS=linux GOARCH=amd64 go build -o {{bindir}}/get-li-pgn-linux-amd64 ./cmd/get-li-pgn
    GOOS=linux GOARCH=arm64 go build -o {{bindir}}/get-li-pgn-linux-arm64 ./cmd/get-li-pgn

build-darwin: _ensure-bin
    GOOS=darwin GOARCH=amd64 go build -o {{bindir}}/get-pgn-darwin-amd64 ./cmd/get-pgn
    GOOS=darwin GOARCH=arm64 go build -o {{bindir}}/get-pgn-darwin-arm64 ./cmd/get-pgn
    GOOS=darwin GOARCH=amd64 go build -o {{bindir}}/get-li-pgn-darwin-amd64 ./cmd/get-li-pgn
    GOOS=darwin GOARCH=arm64 go build -o {{bindir}}/get-li-pgn-darwin-arm64 ./cmd/get-li-pgn

# ============================================================================
# TEST RECIPES
# ============================================================================

# Run all tests
test:
    go test ./...

# Run all tests with verbose output
test-verbose:
    go test -v ./...

# Run tests for a specific package
test-pkg pkg:
    go test -v ./{{pkg}}/...

# Run tests with race detector
test-race:
    go test -race ./...

# Run tests with short flag (skip long-running tests)
test-short:
    go test -short ./...

# ============================================================================
# COVERAGE RECIPES
# ============================================================================

# Run tests with coverage summary
coverage:
    go test -cover ./...

# Generate detailed coverage report
coverage-report: _ensure-coverage
    go test -coverprofile={{coverdir}}/coverage.out ./...
    go tool cover -func={{coverdir}}/coverage.out

# Generate and open HTML coverage report
coverage-html: _ensure-coverage
    go test -coverprofile={{coverdir}}/coverage.out ./...
    go tool cover -html={{coverdir}}/coverage.out -o {{coverdir}}/coverage.html
    open {{coverdir}}/coverage.html

# Coverage for specific package
coverage-pkg pkg: _ensure-coverage
    go test -coverprofile={{coverdir}}/{{pkg}}-coverage.out ./{{pkg}}/...
    go tool cover -func={{coverdir}}/{{pkg}}-coverage.out

# ============================================================================
# CODE QUALITY RECIPES
# ============================================================================

# Run go vet
vet:
    go vet ./...

# Format code
fmt:
    go fmt ./...

# Check if code is formatted (fails if not)
fmt-check:
    @test -z "$(gofmt -l ./cmd ./pkg ./internal)" || (echo "Code not formatted. Run 'just fmt'" && exit 1)

# Run all quality checks
check: vet fmt-check test

# Run all checks including race detector
check-all: vet fmt-check test-race

# ============================================================================
# CLEAN RECIPES
# ============================================================================

# Remove compiled binaries
clean:
    rm -rf {{bindir}}/get-pgn {{bindir}}/get-pgn-* {{bindir}}/get-pgn.exe
    rm -rf {{bindir}}/get-li-pgn {{bindir}}/get-li-pgn-* {{bindir}}/get-li-pgn.exe
    rm -rf {{coverdir}}

# Remove binaries and downloaded PGN files
clean-all: clean
    rm -rf *.pgn *.json

# ============================================================================
# UTILITY RECIPES
# ============================================================================

# Show project info
info:
    @echo "Chess PGN Downloader"
    @echo "===================="
    @echo "Tools: get-pgn (Chess.com), get-li-pgn (Lichess)"
    @echo "Platforms: windows, linux, darwin"
    @echo "Architectures: amd64, arm64"
    @echo ""
    @echo "Project structure:"
    @echo "  cmd/get-pgn      - Chess.com CLI"
    @echo "  cmd/get-li-pgn   - Lichess CLI"
    @echo "  pkg/validation   - Shared validation"
    @echo "  internal/common  - Shared infrastructure"
    @echo "  internal/chesscom - Chess.com client"
    @echo "  internal/lichess  - Lichess client"
    @echo ""
    @echo "Binary directory: {{bindir}}"
    @echo ""
    @ls -la {{bindir}} 2>/dev/null || echo "No binaries built yet"

# List all binaries
list-binaries:
    @ls -la {{bindir}} 2>/dev/null || echo "No binaries built yet"

# Alias for build (matches old Makefile behavior)
release: build
all: build

# ============================================================================
# PRIVATE RECIPES (prefixed with _)
# ============================================================================

# Ensure bin directory exists
_ensure-bin:
    @mkdir -p {{bindir}}

# Ensure coverage directory exists
_ensure-coverage:
    @mkdir -p {{coverdir}}
