#!/usr/bin/env bash
set -e

# ─────────────────────────────────────────────────────────────
#  publish.sh — initialize git and push to GitHub
#
#  Usage:
#    Option A (GitHub CLI):
#      gh auth login
#      ./publish.sh
#
#    Option B (Personal Access Token):
#      GITHUB_TOKEN=ghp_xxxx GITHUB_USER=erisonnicodemos ./publish.sh
#
#    Option C (SSH already configured):
#      GITHUB_USER=erisonnicodemos USE_SSH=true ./publish.sh
# ─────────────────────────────────────────────────────────────

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

info()  { echo -e "${GREEN}[git]${NC} $1"; }
warn()  { echo -e "${YELLOW}[git]${NC} $1"; }
error() { echo -e "${RED}[git]${NC} $1"; exit 1; }

REPO_NAME="wex-transactions"
GITHUB_USER="${GITHUB_USER:-erisonnicodemos}"

# ── Init git ──────────────────────────────────────────────────
if [ ! -d ".git" ]; then
  info "Initializing git repository..."
  git init
  git branch -M main
fi

# ── Stage and commit ──────────────────────────────────────────
info "Staging all files..."
git add .

if git diff --cached --quiet; then
  warn "Nothing to commit — already up to date."
else
  git commit -m "feat: WEX Purchase Transaction API

- Store purchase transactions in USD with validation
- Retrieve transactions converted to any Treasury-supported currency
- 6-month exchange rate lookback with most-recent-rate selection
- shopspring/decimal for financial precision (no float64)
- Domain-centric architecture with zero external dependencies in core
- RFC 7807 Problem Details for all error responses
- API versioning via /api/v1/
- In-memory SQLite via modernc.org/sqlite (no CGO, no GCC required)
- In-memory cache for Treasury exchange rates (immutable quarterly data)
- Multi-stage Dockerfile with distroless/static final image (~5MB)
- Full test coverage: domain, service, client, repository, handler
- Postman collection with automated assertions
- Architecture Decision Records (ADR) in docs/ADR.md"
  info "Committed ✓"
fi

# ── Create remote repo and push ───────────────────────────────
if command -v gh &>/dev/null && gh auth status &>/dev/null 2>&1; then
  # GitHub CLI available and authenticated
  info "Using GitHub CLI..."

  if ! gh repo view "$GITHUB_USER/$REPO_NAME" &>/dev/null 2>&1; then
    gh repo create "$REPO_NAME" --public --description "WEX Purchase Transaction API — Go 1.22, Gin, SQLite, shopspring/decimal" --source=. --remote=origin --push
    info "Repository created and pushed: https://github.com/$GITHUB_USER/$REPO_NAME"
  else
    git remote set-url origin "https://github.com/$GITHUB_USER/$REPO_NAME.git" 2>/dev/null || \
    git remote add origin "https://github.com/$GITHUB_USER/$REPO_NAME.git"
    git push -u origin main
    info "Pushed to existing repository: https://github.com/$GITHUB_USER/$REPO_NAME"
  fi

elif [ -n "$GITHUB_TOKEN" ]; then
  # Personal Access Token
  info "Using Personal Access Token..."

  # Create repo via API
  curl -s -o /dev/null -w "%{http_code}" \
    -X POST \
    -H "Authorization: token $GITHUB_TOKEN" \
    -H "Accept: application/vnd.github.v3+json" \
    https://api.github.com/user/repos \
    -d "{\"name\":\"$REPO_NAME\",\"description\":\"WEX Purchase Transaction API — Go 1.22, Gin, SQLite, shopspring/decimal\",\"private\":false}" | grep -q "201\|422"

  REMOTE="https://$GITHUB_USER:$GITHUB_TOKEN@github.com/$GITHUB_USER/$REPO_NAME.git"
  git remote remove origin 2>/dev/null || true
  git remote add origin "$REMOTE"
  git push -u origin main
  info "Pushed: https://github.com/$GITHUB_USER/$REPO_NAME"

elif [ "${USE_SSH:-false}" = "true" ]; then
  # SSH
  info "Using SSH..."
  git remote remove origin 2>/dev/null || true
  git remote add origin "git@github.com:$GITHUB_USER/$REPO_NAME.git"
  git push -u origin main
  info "Pushed: https://github.com/$GITHUB_USER/$REPO_NAME"

else
  warn "No GitHub authentication method detected."
  echo ""
  echo "  Choose one of the following:"
  echo ""
  echo "  Option A — GitHub CLI (recommended):"
  echo "    brew install gh   # or: https://cli.github.com"
  echo "    gh auth login"
  echo "    ./publish.sh"
  echo ""
  echo "  Option B — Personal Access Token:"
  echo "    GITHUB_TOKEN=ghp_xxxx ./publish.sh"
  echo "    (create at: https://github.com/settings/tokens)"
  echo ""
  echo "  Option C — SSH:"
  echo "    USE_SSH=true ./publish.sh"
  echo ""
  echo "  The git repository is initialized and committed locally."
  echo "  Just add the remote and push when ready:"
  echo "    git remote add origin https://github.com/$GITHUB_USER/$REPO_NAME.git"
  echo "    git push -u origin main"
fi
