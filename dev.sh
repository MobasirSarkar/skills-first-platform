#!/usr/bin/env bash
# Run the full Skills-First platform locally.
# Checks for missing tools, installs them, then starts everything.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LOGS="$ROOT/.logs"
mkdir -p "$LOGS"

# â”€â”€ colours â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
G='\033[0;32m'; Y='\033[1;33m'; R='\033[0;31m'; NC='\033[0m'
ok()   { echo -e "${G}âœ”${NC}  $*"; }
info() { echo -e "${Y}â–¶${NC}  $*"; }
die()  { echo -e "${R}âœ—${NC}  $*" >&2; exit 1; }

# â”€â”€ load .env â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
if [[ ! -f "$ROOT/.env" ]]; then
  info ".env not found â€” copying from .env.example"
  cp "$ROOT/.env.example" "$ROOT/.env"
  echo ""
  echo "  Edit $ROOT/.env and set at minimum:"
  echo "    JWT_SECRET      (32+ chars)"
  echo "    LLM_API_KEY     (your key, or set LLM_PROVIDER=mock to skip)"
  echo ""
  read -rp "Press Enter after editing .env, or Ctrl+C to abort: "
fi

set -a
# shellcheck disable=SC1091
source <(grep -v '^\s*#' "$ROOT/.env" | grep -v '^\s*$')
set +a

# â”€â”€ helpers â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
need() { command -v "$1" &>/dev/null; }

# â”€â”€ check / install: Docker â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
if ! need docker; then
  die "Docker not found. Install Docker Desktop and enable WSL2 integration, then re-run."
fi
ok "docker $(docker --version | awk '{print $3}' | tr -d ',')"

# â”€â”€ check / install: Go â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
if ! need go; then
  info "Go not found â€” installing Go 1.26..."
  curl -fsSL https://go.dev/dl/go1.26.linux-amd64.tar.gz -o /tmp/go.tar.gz
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf /tmp/go.tar.gz
  rm /tmp/go.tar.gz
  export PATH="$PATH:/usr/local/go/bin"
  echo 'export PATH="$PATH:/usr/local/go/bin"' >> "$HOME/.bashrc"
fi
ok "go $(go version | awk '{print $3}')"

# â”€â”€ check / install: Node â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
if ! need node; then
  info "Node not found â€” installing via nvm..."
  curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.7/install.sh | bash
  export NVM_DIR="$HOME/.nvm"
  # shellcheck disable=SC1091
  source "$NVM_DIR/nvm.sh"
  nvm install 20
fi
ok "node $(node --version)"

# â”€â”€ check / install: pnpm â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
if ! need pnpm; then
  info "pnpm not found â€” installing..."
  npm install -g pnpm
fi
ok "pnpm $(pnpm --version)"

# â”€â”€ check / install: buf â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
if ! need buf; then
  info "buf not found â€” installing..."
  npm install -g @bufbuild/buf
fi
ok "buf $(buf --version)"

# â”€â”€ JS deps â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
info "Installing JS dependencies..."
cd "$ROOT"
pnpm install
ok "pnpm install done"

# â”€â”€ proto codegen â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
info "Generating proto stubs (buf generate)..."
pnpm proto:generate
ok "proto stubs generated"

# â”€â”€ infrastructure â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
info "Starting infrastructure (Postgres Â· NATS Â· OTel Â· Grafana)..."
pnpm infra:up

info "Waiting for Postgres to be ready..."
until docker compose -f infra/compose/docker-compose.yml exec -T postgres \
      pg_isready -U postgres &>/dev/null; do
  sleep 1
done
ok "Postgres ready"

# â”€â”€ cleanup on exit â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
PIDS=()
cleanup() {
  echo ""
  info "Stopping all services..."
  for pid in "${PIDS[@]}"; do
    kill "$pid" 2>/dev/null || true
  done
  wait 2>/dev/null || true
  ok "Done."
}
trap cleanup EXIT INT TERM

# â”€â”€ Go services â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
PG_BASE="postgres://${POSTGRES_USER:-postgres}:${POSTGRES_PASSWORD:-postgres}@${POSTGRES_HOST:-localhost}:${POSTGRES_PORT:-5432}"
SSL="sslmode=${POSTGRES_SSL_MODE:-disable}"

start_go() {
  local name=$1 svc=$2 db=$3
  info "Starting $name..."
  DATABASE_URL="${PG_BASE}/${db}?${SSL}" \
    go run "./$svc/cmd/server" \
    > "$LOGS/$name.log" 2>&1 &
  PIDS+=($!)
  ok "$name  â†’  .logs/$name.log"
}

# All 6 start in parallel (each is backgrounded)
start_go identity     backend/services/identity-service     skills_identity
start_go candidate    backend/services/candidate-service    skills_candidate
start_go assessment   backend/services/assessment-service   skills_assessment
start_go scoring      backend/services/scoring-service      skills_scoring
start_go recruiter    backend/services/recruiter-service    skills_recruiter
start_go notification backend/services/notification-service skills_notification

# â”€â”€ frontend starts in parallel while Go compiles â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
info "Starting web app (port 3000)..."
(cd frontend/apps/web && pnpm dev) > "$LOGS/web.log" 2>&1 &
PIDS+=($!)
ok "web      â†’  .logs/web.log"

info "Starting admin app (port 3002)..."
(cd frontend/apps/admin && pnpm dev) > "$LOGS/admin.log" 2>&1 &
PIDS+=($!)
ok "admin    â†’  .logs/admin.log"

# â”€â”€ poll until all Go services are up (max 3 min) â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
check_port() { bash -c "echo >/dev/tcp/localhost/$1" 2>/dev/null; }

SVC_PORTS=(8001   8002      8003        8004     8005      8006)
SVC_NAMES=(identity candidate assessment scoring recruiter notification)

info "Waiting for Go services to compile and start..."
TIMEOUT=180
ELAPSED=0
while true; do
  ALL_UP=true
  for port in "${SVC_PORTS[@]}"; do
    check_port "$port" || { ALL_UP=false; break; }
  done
  $ALL_UP && break
  [ $ELAPSED -ge $TIMEOUT ] && break
  sleep 2
  ELAPSED=$((ELAPSED + 2))
done

echo ""
echo "â”â” Service health (${ELAPSED}s) â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”"
for i in "${!SVC_PORTS[@]}"; do
  port="${SVC_PORTS[$i]}"
  name="${SVC_NAMES[$i]}"
  check_port "$port" \
    && ok "$(printf '%-12s' "$name"):$port" \
    || echo -e "${R}âœ—${NC}  $(printf '%-12s' "$name"):$port  â†’  cat .logs/$name.log"
done
echo "â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”"
echo ""

echo ""
echo "â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”"
echo "  Web app      â†’  http://localhost:3000"
echo "  Admin        â†’  http://localhost:3002"
echo "  Grafana      â†’  http://localhost:3001  (admin/admin)"
echo "  NATS         â†’  http://localhost:8222"
echo ""
echo "  Tail one service:  tail -f .logs/scoring.log"
echo "  Ctrl+C to stop everything."
echo "â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”â”"
echo ""

# tail all logs merged
tail -f "$LOGS"/*.log

