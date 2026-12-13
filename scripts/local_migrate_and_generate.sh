#!/usr/bin/env bash
# Local dev (WSL/macOS): Postgres on docker-compose port 5433.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5433}"
DB_USER="${POSTGRES_USER:-postgres}"
DB_PASS="${POSTGRES_PASSWORD:-postgres}"
DB_NAME="${POSTGRES_DB:-bugby}"
DB_URL="${DB_URL:-postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable}"
MIGRATIONS_DIR="${MIGRATIONS_DIR:-internal/db/migrations}"
SCHEMA_FILE="${SCHEMA_FILE:-internal/db/schema.sql}"
MAX_WAIT="${MAX_WAIT_SECONDS:-60}"

export PATH="${PATH}:${HOME}/go/bin"

if ! command -v goose >/dev/null 2>&1; then
  echo "Installing goose..."
  go install github.com/pressly/goose/v3/cmd/goose@latest
fi
if ! command -v sqlc >/dev/null 2>&1; then
  echo "Installing sqlc..."
  go install github.com/sqlc-dev/sqlc/cmd/sqlc/cmd/sqlc@latest 2>/dev/null || go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
fi

echo "Using DB_URL=${DB_URL}"

echo "Waiting for Postgres (${DB_HOST}:${DB_PORT})..."
i=0
until PGPASSWORD="${DB_PASS}" pg_isready -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" >/dev/null 2>&1; do
  i=$((i + 1))
  if [ "$i" -ge "$MAX_WAIT" ]; then
    echo "Postgres not ready. Start it with: make db-up"
    exit 1
  fi
  sleep 1
done

# Ensure database exists (for Postgres installs without POSTGRES_DB auto-create).
PGPASSWORD="${DB_PASS}" psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d postgres -tc \
  "SELECT 1 FROM pg_database WHERE datname = '${DB_NAME}'" | grep -q 1 \
  || PGPASSWORD="${DB_PASS}" psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d postgres -c "CREATE DATABASE ${DB_NAME}"

echo "Running goose migrations..."
goose -dir "${MIGRATIONS_DIR}" postgres "${DB_URL}" up

if command -v pg_dump >/dev/null 2>&1; then
  echo "Dumping schema to ${SCHEMA_FILE}..."
  PGPASSWORD="${DB_PASS}" pg_dump "${DB_URL}" --schema-only --no-owner --file="${SCHEMA_FILE}"
fi

echo "Running sqlc generate..."
sqlc generate

echo "Done: migrations + schema.sql + sqlc"