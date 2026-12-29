#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

if [ ! -f ".env" ]; then
  echo "[deploy] .env not found, copying from .env.example ..."
  cp .env.example .env
fi

echo "[deploy] Building and starting migration-server + migration-admin-ui (Go v2)..."
docker compose -f docker-compose.yml --env-file .env up -d --build

set -a
source .env
set +a

echo ""
echo "✅ Migration Go v2 deployed!"
echo "   - Admin UI : http://localhost:${MIGRATION_UI_PORT:-8088}"
echo "   - Server   : http://localhost:${MIGRATION_SERVER_PORT:-8080}"
echo "   - Health   : http://localhost:${MIGRATION_SERVER_PORT:-8080}/healthz"
echo "   - MCP      : http://localhost:${MIGRATION_SERVER_PORT:-8080}/mcp"
echo "   - Metrics  : http://localhost:${MIGRATION_SERVER_PORT:-8080}/metrics (Bearer token required)"
