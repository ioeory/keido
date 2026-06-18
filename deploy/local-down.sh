#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

exec sudo docker compose \
  -f deploy/docker-compose.yml \
  -f deploy/docker-compose.local.yml \
  --env-file deploy/.env \
  down "$@"
