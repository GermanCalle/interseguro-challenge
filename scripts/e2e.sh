#!/usr/bin/env bash
# Builds and starts both APIs with docker compose, runs the end-to-end tests
# and stops the stack. Uses .env if present, otherwise .env.example.
set -euo pipefail
cd "$(dirname "$0")/.."

env_file=.env
[[ -f "$env_file" ]] || env_file=.env.example
set -a; source "$env_file"; set +a

compose() { docker compose --env-file "$env_file" "$@"; }
trap 'compose down --remove-orphans >/dev/null 2>&1' EXIT

compose up -d --build --wait

for _ in $(seq 1 30); do
  curl -fsS http://localhost:8080/health >/dev/null 2>&1 && break
  sleep 1
done

QR_API_URL=http://localhost:8080 STATS_API_URL=http://localhost:3000 node --test e2e/*.test.mjs
