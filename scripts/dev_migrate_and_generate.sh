#!/usr/bin/env bash
# Docker / CI bootstrap (Postgres hostname "db", port 5432 inside the network).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

DB_HOST="${DB_HOST:-db}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${POSTGRES_USER:-postgres}"
DB_NAME="${POSTGRES_DB:-bugby}"
DB_PASS="${POSTGRES_PASSWORD:-postgres}"
: "${DB_URL:=postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable}"
MIGRATIONS_DIR="${MIGRATIONS_DIR:-internal/db/migrations}"
SCHEMA_FILE="${SCHEMA_FILE:-internal/db/schema.sql}"
MAX_WAIT="${MAX_WAIT_SECONDS:-60}"

echo "Using DB_URL=${DB_URL}"
echo "Waiting for Postgres (${DB_HOST}:${DB_PORT})..."

i=0
while true; do
  if command -v pg_isready >/dev/null 2>&1; then
    if pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1; then
      break
    fi
  elif command -v nc >/dev/null 2>&1 && nc -z "$DB_HOST" "$DB_PORT" >/dev/null 2>&1; then
    break
  fi
  i=$((i + 1))
  if [ "$i" -ge "$MAX_WAIT" ]; then
    echo "Timeout waiting for Postgres"
    exit 1
  fi
  sleep 1
done

if command -v goose >/dev/null 2>&1; then
  goose -dir "$MIGRATIONS_DIR" postgres "$DB_URL" up
else
  echo "goose not found; skipping migrations"
fi

if command -v pg_dump >/dev/null 2>&1; then
  export PGPASSWORD="${DB_PASS}"
  pg_dump "$DB_URL" --schema-only --no-owner --file="$SCHEMA_FILE" || true
  unset PGPASSWORD
fi

if command -v sqlc >/dev/null 2>&1; then
  sqlc generate
fi

echo "Bootstrap complete"