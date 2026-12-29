#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

if [ ! -f ".env.go" ]; then
  echo "[deploy-go] .env.go not found, copying from .env.go.example ..."
  cp .env.go.example .env.go
fi

echo "[deploy-go] Building and starting migration-server + migration-admin-ui (Go v2)..."
docker compose -f docker-compose.go.yml --env-file .env.go up -d --build

source .env.go
echo ""
echo "✅ Migration Go v2 deployed!"
echo "   - Admin UI : http://localhost:${MIGRATION_UI_PORT:-8088}"
echo "   - Server   : http://localhost:${MIGRATION_SERVER_PORT:-8080}"
echo "   - Health   : http://localhost:${MIGRATION_SERVER_PORT:-8080}/healthz"
echo "   - Metrics  : http://localhost:${MIGRATION_SERVER_PORT:-8080}/metrics"
