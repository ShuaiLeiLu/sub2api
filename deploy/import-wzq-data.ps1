param(
    [string]$SourceContainer = "postgres",
    [string]$SourceUser = "wzq_owner",
    [string]$SourceDb = "wzq",
    [string]$TargetContainer = "postgres",
    [string]$TargetUser = "sub2api",
    [string]$TargetDb = "sub2api"
)

$ErrorActionPreference = "Stop"
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8

$dumpFile = Join-Path $env:TEMP ("wzq-export-" + [System.Guid]::NewGuid().ToString("N") + ".sql")
try {
    Write-Output "Exporting wzq_private data from ${SourceContainer}:${SourceDb} ..."
    & docker exec $SourceContainer pg_dump -U $SourceUser -d $SourceDb `
        --schema=wzq_private --data-only --column-inserts --on-conflict-do-nothing `
        --no-owner --no-privileges | Set-Content -Path $dumpFile -Encoding UTF8
    if ($LASTEXITCODE -ne 0) {
        throw "pg_dump from source database failed"
    }

    $header = @"
BEGIN;
ALTER TABLE wzq_private.daily_scores DISABLE TRIGGER USER;
ALTER TABLE wzq_private.ddz_daily_scores DISABLE TRIGGER USER;
"@

    $footer = @"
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
"@

    $body = Get-Content -Raw -Path $dumpFile -Encoding UTF8
    $fullSql = "$header`n$body`n$footer"
    $importFile = Join-Path $env:TEMP ("wzq-import-" + [System.Guid]::NewGuid().ToString("N") + ".sql")
    Set-Content -Path $importFile -Value $fullSql -Encoding UTF8

    try {
        Write-Output "Importing into ${TargetContainer}:${TargetDb} (idempotent, triggers paused to preserve exact wallet balances)..."
        Get-Content -Raw -Path $importFile -Encoding UTF8 |
            & docker exec -i $TargetContainer psql -U $TargetUser -d $TargetDb -v ON_ERROR_STOP=1
        if ($LASTEXITCODE -ne 0) {
            throw "psql import into target database failed"
        }
    } finally {
        Remove-Item -Path $importFile -Force -ErrorAction SilentlyContinue
    }

    Write-Output "Verifying imported row counts:"
    & docker exec $TargetContainer psql -U $TargetUser -d $TargetDb -c @"
SELECT 'wallets' AS tbl, count(*) FROM wzq_private.wallets
UNION ALL SELECT 'prizes', count(*) FROM wzq_private.prizes
UNION ALL SELECT 'reward_codes', count(*) FROM wzq_private.reward_codes
UNION ALL SELECT 'redemptions', count(*) FROM wzq_private.redemptions
UNION ALL SELECT 'game_history', count(*) FROM wzq_private.game_history
UNION ALL SELECT 'score_checks', count(*) FROM wzq_private.score_checks
UNION ALL SELECT 'point_adjustments', count(*) FROM wzq_private.point_adjustments;
"@
    Write-Output "Import completed successfully."
} finally {
    Remove-Item -Path $dumpFile -Force -ErrorAction SilentlyContinue
}
