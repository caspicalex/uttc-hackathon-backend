#!/usr/bin/env bash
set -euo pipefail

if [[ $# -gt 1 || ( $# -eq 1 && "$1" != "--seed" ) ]]; then
  echo "Usage: $0 [--seed]" >&2
  exit 2
fi

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"
ENV_FILE="$BACKEND_DIR/.env.local"

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Missing environment file: $ENV_FILE" >&2
  exit 1
fi

set -a
source "$ENV_FILE"
set +a
: "${MYSQL_USER:?MYSQL_USER is not configured in $ENV_FILE}"
: "${MYSQL_HOST:?MYSQL_HOST is not configured in $ENV_FILE}"
: "${MYSQL_DATABASE:?MYSQL_DATABASE is not configured in $ENV_FILE}"

MYSQL_OPTS=(
  -u "$MYSQL_USER"
  -h "$MYSQL_HOST"
  --ssl-ca="$HOME/.config/cloud-sql/uttc/server-ca.pem"
  --ssl-cert="$HOME/.config/cloud-sql/uttc/client-cert.pem"
  --ssl-key="$HOME/.config/cloud-sql/uttc/client-key.pem"
)

# 1. Apply SQL migrations
shopt -s nullglob
SQL_MIGRATION_FILES=("$BACKEND_DIR"/migrations/[0-9][0-9][0-9]_*.sql)
if (( ${#SQL_MIGRATION_FILES[@]} == 0 )); then
  echo "No SQL migrations found in $BACKEND_DIR/migrations" >&2
  exit 1
fi

for migration_file in "${SQL_MIGRATION_FILES[@]}"; do
  echo "Applying migration: $migration_file ..."
  mysql "${MYSQL_OPTS[@]}" "$MYSQL_DATABASE" < "$migration_file"
done

# 2. Apply seeds (with --seed option)
seed_file="seeds.sql"
if [[ "${1:-}" == "--seed" ]]; then
  # for seed_file in user_seed.sql product_seed.sql purchase_seed.sql message_seed.sql; do
    echo "Applying seed: $seed_file ..."
    mysql "${MYSQL_OPTS[@]}" "$MYSQL_DATABASE" < "$SCRIPT_DIR/$seed_file"
  # done
fi

echo "Database initialization completed successfully."
