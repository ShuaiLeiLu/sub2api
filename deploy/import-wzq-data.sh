#!/usr/bin/env bash
# Lossless, idempotent migration of legacy wzq_private data into Sub2API PostgreSQL.
# Run AFTER Sub2API has applied migration 255_games.sql.
set -euo pipefail

SOURCE_CONTAINER="${SOURCE_CONTAINER:-postgres}"
SOURCE_USER="${SOURCE_USER:-wzq_owner}"
SOURCE_DB="${SOURCE_DB:-wzq}"
TARGET_CONTAINER="${TARGET_CONTAINER:-postgres}"
TARGET_USER="${TARGET_USER:-sub2api}"
TARGET_DB="${TARGET_DB:-sub2api}"

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT

echo "Exporting wzq_private data from ${SOURCE_CONTAINER}:${SOURCE_DB}..."
{
  cat <<'SQL'
BEGIN;
ALTER TABLE wzq_private.daily_scores DISABLE TRIGGER USER;
ALTER TABLE wzq_private.ddz_daily_scores DISABLE TRIGGER USER;
SQL
  docker exec "${SOURCE_CONTAINER}" pg_dump -U "${SOURCE_USER}" -d "${SOURCE_DB}" \
    --schema=wzq_private --data-only --column-inserts --on-conflict-do-nothing \
    --no-owner --no-privileges
  cat <<'SQL'
ALTER TABLE wzq_private.daily_scores ENABLE TRIGGER USER;
ALTER TABLE wzq_private.ddz_daily_scores ENABLE TRIGGER USER;
SELECT setval(
    pg_get_serial_sequence('wzq_private.prizes', 'id'),
    COALESCE((SELECT MAX(id) FROM wzq_private.prizes), 1),
    (SELECT COUNT(*) > 0 FROM wzq_private.prizes)
);
SELECT setval(
    pg_get_serial_sequence('wzq_private.redemptions', 'id'),
    COALESCE((SELECT MAX(id) FROM wzq_private.redemptions), 1),
    (SELECT COUNT(*) > 0 FROM wzq_private.redemptions)
);
COMMIT;
SQL
} > "$tmp"

echo "Importing into ${TARGET_CONTAINER}:${TARGET_DB}..."
docker exec -i "${TARGET_CONTAINER}" psql -U "${TARGET_USER}" -d "${TARGET_DB}" -v ON_ERROR_STOP=1 < "$tmp"

echo "Verifying imported row counts:"
docker exec "${TARGET_CONTAINER}" psql -U "${TARGET_USER}" -d "${TARGET_DB}" -c "
SELECT 'wallets' AS tbl, count(*) FROM wzq_private.wallets
UNION ALL SELECT 'prizes', count(*) FROM wzq_private.prizes
UNION ALL SELECT 'reward_codes', count(*) FROM wzq_private.reward_codes
UNION ALL SELECT 'redemptions', count(*) FROM wzq_private.redemptions
UNION ALL SELECT 'game_history', count(*) FROM wzq_private.game_history
UNION ALL SELECT 'score_checks', count(*) FROM wzq_private.score_checks
UNION ALL SELECT 'point_adjustments', count(*) FROM wzq_private.point_adjustments;
"
echo "Import completed successfully."
