#!/usr/bin/env bash
# Local WSL/dev: build from source and start Keido (HTTP on host port 8888).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ ! -f deploy/.env ]]; then
  echo "Creating deploy/.env from example..."
  JWT="$(openssl rand -hex 32)"
  cat > deploy/.env <<EOF
KEIDO_JWT_SECRET=${JWT}
KEIDO_SITE_NAME=Keido
SITE_HOST=localhost
KEIDO_API_IMAGE=keido-api:local
KEIDO_WEB_IMAGE=keido-web:local
EOF
fi

if [[ ! -f deploy/Caddyfile ]]; then
  echo "Creating deploy/Caddyfile for local HTTP..."
  cp deploy/Caddyfile.local deploy/Caddyfile
fi

sudo docker compose \
  -f deploy/docker-compose.yml \
  -f deploy/docker-compose.local.yml \
  --env-file deploy/.env \
  up -d --build "$@"

echo ""
echo "Keido is running:"
echo "  http://localhost:8888"
echo "  http://127.0.0.1:8888"
echo ""
echo "Register (first user becomes admin): http://localhost:8888/register"
