#!/usr/bin/env bash
set -e

# ─────────────────────────────────────────────
#  WEX Transaction API — one-command setup
#  Usage: ./setup.sh
# ─────────────────────────────────────────────

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

info()    { echo -e "${GREEN}[wex]${NC} $1"; }
warn()    { echo -e "${YELLOW}[wex]${NC} $1"; }
error()   { echo -e "${RED}[wex]${NC} $1"; exit 1; }

echo ""
echo "  ██╗    ██╗███████╗██╗  ██╗"
echo "  ██║    ██║██╔════╝╚██╗██╔╝"
echo "  ██║ █╗ ██║█████╗   ╚███╔╝ "
echo "  ██║███╗██║██╔══╝   ██╔██╗ "
echo "  ╚███╔███╔╝███████╗██╔╝ ██╗"
echo "   ╚══╝╚══╝ ╚══════╝╚═╝  ╚═╝"
echo "  Purchase Transaction API"
echo ""

# ── Step 1: Check Go ──────────────────────────
info "Checking Go installation..."
if ! command -v go &>/dev/null; then
  error "Go is not installed. Please install Go 1.22+ from https://go.dev/dl/"
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED="1.22"
if [[ "$(printf '%s\n' "$REQUIRED" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED" ]]; then
  error "Go $GO_VERSION found, but $REQUIRED+ is required."
fi
info "Go $GO_VERSION found ✓"

# ── Step 2: Download dependencies ────────────
info "Downloading dependencies..."
go mod tidy
info "Dependencies ready ✓"

# ── Step 3: Run tests ─────────────────────────
info "Running tests..."
if go test ./... -count=1 2>&1; then
  info "All tests passed ✓"
else
  warn "Some tests failed — starting server anyway."
fi

# ── Step 4: Build ─────────────────────────────
info "Building binary..."
mkdir -p bin
go build -o bin/wex-transactions ./cmd/api
info "Binary built: bin/wex-transactions ✓"

# ── Step 5: Start ─────────────────────────────
PORT=${PORT:-8080}
info "Starting server on port $PORT..."
echo ""
echo "  ┌─────────────────────────────────────────────────────┐"
echo "  │                                                     │"
echo "  │   API:        http://localhost:$PORT/api/v1/transactions   │"
echo "  │   Swagger UI: http://localhost:$PORT/swagger/index.html    │"
echo "  │   Health:     http://localhost:$PORT/health                │"
echo "  │                                                     │"
echo "  │   Press Ctrl+C to stop                              │"
echo "  │                                                     │"
echo "  └─────────────────────────────────────────────────────┘"
echo ""

PORT=$PORT ./bin/wex-transactions
