#!/usr/bin/env bash
# Restore a pg_dump custom-format backup into RESTORE_DATABASE_URL.
# Usage:
#   RESTORE_DATABASE_URL=<url> AGE_IDENTITY_FILE=<age-key.txt> \
#     ./scripts/restore-postgres.sh <backup-file.dump.gz.age>
#   RESTORE_DATABASE_URL=<url> ./scripts/restore-postgres.sh <backup-file.dump.gz>  # older, unencrypted

set -euo pipefail

BACKUP_FILE="${1:-}"

if [[ -z "$BACKUP_FILE" ]]; then
  echo "Usage: RESTORE_DATABASE_URL=<url> [AGE_IDENTITY_FILE=<key>] $0 <backup-file.dump.gz[.age]>" >&2
  exit 1
fi

if [[ -z "${RESTORE_DATABASE_URL:-}" ]]; then
  echo "RESTORE_DATABASE_URL is not set." >&2
  exit 1
fi

if [[ ! -f "$BACKUP_FILE" ]]; then
  echo "File not found: $BACKUP_FILE" >&2
  exit 1
fi

WORK_DIR=$(mktemp -d)
trap 'rm -rf "$WORK_DIR"' EXIT

DUMP_FILE="${WORK_DIR}/restore.dump"

if [[ "$BACKUP_FILE" == *.age ]]; then
  # -r (not -f) so a process substitution from the macOS Keychain works:
  #   AGE_IDENTITY_FILE=<(security find-generic-password -s "telomoyo-pos backup age key" -w)
  if [[ -z "${AGE_IDENTITY_FILE:-}" || ! -r "$AGE_IDENTITY_FILE" ]]; then
    echo "Encrypted backup: set AGE_IDENTITY_FILE to the backup private key (file or <(...))." >&2
    exit 1
  fi
  command -v age >/dev/null || { echo "age is not installed (brew install age)." >&2; exit 1; }
  echo "Decrypting and decompressing ${BACKUP_FILE}..."
  age --decrypt --identity "$AGE_IDENTITY_FILE" -- "$BACKUP_FILE" | gunzip -c > "$DUMP_FILE"
else
  echo "Decompressing ${BACKUP_FILE}..."
  gunzip -c -- "$BACKUP_FILE" > "$DUMP_FILE"
fi

echo "Restoring into target database..."
pg_restore \
  --no-owner \
  --no-privileges \
  --clean \
  --if-exists \
  --dbname="$RESTORE_DATABASE_URL" \
  "$DUMP_FILE"

echo "Restore complete."
