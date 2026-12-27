param(
    [Parameter(Mandatory = $true)]
    [string]$Image,

    [string]$LatestTag = "ghcr.io/shuaileilu/sub2api/server:latest",
    [string]$ComposeDir = "C:\Users\coco\dmit-services\apps\sub2api",
    [string]$BackupDir = "C:\Users\coco\dmit-services\backups",
    [string]$HealthUrl = "http://127.0.0.1:8080/health",
    [string]$PostgresContainer = "postgres",
    [string]$PostgresUser = "sub2api",
    [string]$PostgresDb = "sub2api",
    [string]$GhcrUser = "",
    [string]$GhcrToken = "",
    [string]$GhcrAuthFile = "",
    [int]$HealthTimeoutSec = 90,
    [int]$KeepBackups = 3
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8

function Write-Log {
    param([string]$Message)
    $ts = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    Write-Output "[$ts] $Message"
}

$script:NativeExitCode = 0
function Invoke-Native {
    param(
        [Parameter(Mandatory = $true)][string]$Exe,
        [Parameter(Mandatory = $true)][string[]]$ArgsList
    )
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        & $Exe @ArgsList 2>&1 | ForEach-Object { Write-Output ("$_") }
        $script:NativeExitCode = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $prev
    }
}

function Test-Sub2ApiHealth {
    param(
        [string]$Url,
        [int]$TimeoutSec
    )
    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        try {
            $resp = Invoke-WebRequest -UseBasicParsing -Uri $Url -TimeoutSec 5
            if ($resp.StatusCode -eq 200 -and $resp.Content -match '"status"\s*:\s*"ok"') {
                return $true
            }
        } catch {
            # Service may still be starting or running migrations
        }
        Start-Sleep -Seconds 3
    }
    return $false
}

function Get-DbSummary {
    $sql = "SELECT 'users=' || (SELECT count(*) FROM users) || ' groups=' || (SELECT count(*) FROM groups) || ' accounts=' || (SELECT count(*) FROM accounts) || ' api_keys=' || (SELECT count(*) FROM api_keys) || ' latest_migration=' || COALESCE((SELECT filename FROM schema_migrations ORDER BY filename DESC LIMIT 1), 'none');"
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        $out = & docker exec $PostgresContainer psql -U $PostgresUser -d $PostgresDb -tAc $sql 2>&1
        $code = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $prev
    }
    if ($code -ne 0) {
        throw "Failed to query PostgreSQL summary: $out"
    }
    return ($out | Out-String).Trim()
}

# 1. Validate compose directory and critical files (never modify .env)
$composeFile = Join-Path $ComposeDir "compose.yml"
$envFile = Join-Path $ComposeDir ".env"
if (-not (Test-Path $composeFile)) {
    throw "compose.yml not found at $composeFile"
}
if (-not (Test-Path $envFile)) {
    throw ".env not found at $envFile"
}

Write-Log "Starting safe deployment for sub2api -> $Image"

# 2. Inspect current running container for rollback reference
$previousImage = ""
$previousImageId = ""
$prevEap = $ErrorActionPreference
$ErrorActionPreference = "Continue"
$inspectRaw = & docker inspect sub2api 2>$null
$inspectCode = $LASTEXITCODE
$ErrorActionPreference = $prevEap
if ($inspectCode -eq 0 -and $inspectRaw) {
    $inspectObj = ($inspectRaw | ConvertFrom-Json)[0]
    $previousImage = $inspectObj.Config.Image
    $previousImageId = $inspectObj.Image
    Write-Log "Current container image: $previousImage ($previousImageId)"
} else {
    Write-Log "No existing sub2api container found; fresh start."
}

# 3. Pull new image BEFORE touching running container
#    Use an isolated temporary DOCKER_CONFIG with direct auths JSON (avoids Windows DPAPI/credsStore
#    errors over SSH and ensures ephemeral GHCR tokens never pollute host Docker credentials).
$tempDockerConfig = $null
$origDockerConfig = $env:DOCKER_CONFIG
try {
    if ($GhcrAuthFile -and (Test-Path $GhcrAuthFile)) {
        $authB64 = ([System.IO.File]::ReadAllText($GhcrAuthFile, [System.Text.Encoding]::UTF8)).Trim()
        Remove-Item -Path $GhcrAuthFile -Force -ErrorAction SilentlyContinue
        if ($authB64) {
            $tempDockerConfig = Join-Path $env:TEMP ("docker-ghcr-" + [System.Guid]::NewGuid().ToString("N"))
            New-Item -ItemType Directory -Path $tempDockerConfig -Force | Out-Null
            $dockerConfigJson = "{`"auths`":{`"ghcr.io`":{`"auth`":`"$authB64`"}}}"
            [System.IO.File]::WriteAllText((Join-Path $tempDockerConfig "config.json"), $dockerConfigJson, [System.Text.UTF8Encoding]::new($false))
            $env:DOCKER_CONFIG = $tempDockerConfig
            Write-Log "Prepared isolated GHCR auth config from auth file."
        }
    } elseif ($GhcrUser -and $GhcrToken) {
        $tempDockerConfig = Join-Path $env:TEMP ("docker-ghcr-" + [System.Guid]::NewGuid().ToString("N"))
        New-Item -ItemType Directory -Path $tempDockerConfig -Force | Out-Null
        $authB64 = [System.Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes("${GhcrUser}:${GhcrToken}"))
        $dockerConfigJson = "{`"auths`":{`"ghcr.io`":{`"auth`":`"$authB64`"}}}"
        [System.IO.File]::WriteAllText((Join-Path $tempDockerConfig "config.json"), $dockerConfigJson, [System.Text.UTF8Encoding]::new($false))
        $env:DOCKER_CONFIG = $tempDockerConfig
        Write-Log "Prepared isolated GHCR auth config."
    }

    $pulled = $false
    for ($attempt = 1; $attempt -le 3; $attempt++) {
        Write-Log "Pulling image (attempt $attempt/3): $Image"
        $psi = New-Object System.Diagnostics.ProcessStartInfo
        $psi.FileName = "docker"
        $psi.Arguments = "pull $Image"
        $psi.UseShellExecute = $false
        $psi.RedirectStandardOutput = $true
        $psi.RedirectStandardError = $true
        $psi.CreateNoWindow = $true
        $proc = [System.Diagnostics.Process]::Start($psi)
        $outTask = $proc.StandardOutput.ReadToEndAsync()
        $errTask = $proc.StandardError.ReadToEndAsync()
        if ($proc.WaitForExit(240000)) {
            $outText = $outTask.Result
            $errText = $errTask.Result
            if ($outText) { Write-Output $outText.TrimEnd() }
            if ($errText) { Write-Output $errText.TrimEnd() }
            if ($proc.ExitCode -eq 0) {
                $pulled = $true
                break
            }
            Write-Log "docker pull attempt $attempt failed (exit $($proc.ExitCode)); retrying in 5s..."
        } else {
            Write-Log "docker pull attempt $attempt timed out after 240s; killing stalled pull and retrying..."
            try { $proc.Kill() } catch {}
        }
        Start-Sleep -Seconds 5
    }
    if (-not $pulled) {
        throw "Failed to pull image $Image after 3 attempts"
    }

    if ($LatestTag -and ($Image -ne $LatestTag)) {
        Invoke-Native -Exe "docker" -ArgsList @("tag", $Image, $LatestTag)
        if ($script:NativeExitCode -ne 0) {
            throw "Failed to tag $Image as $LatestTag"
        }
    }
} finally {
    if ($GhcrAuthFile -and (Test-Path $GhcrAuthFile)) {
        Remove-Item -Path $GhcrAuthFile -Force -ErrorAction SilentlyContinue
    }
    if ($null -eq $origDockerConfig) {
        Remove-Item Env:DOCKER_CONFIG -ErrorAction SilentlyContinue
    } else {
        $env:DOCKER_CONFIG = $origDockerConfig
    }
    if ($tempDockerConfig -and (Test-Path $tempDockerConfig)) {
        Remove-Item -Path $tempDockerConfig -Recurse -Force -ErrorAction SilentlyContinue
    }
}

# 4. Pre-deploy PostgreSQL snapshot & binary backup (never alter existing DB/volumes)
$preDbSummary = Get-DbSummary
Write-Log "Pre-deploy DB summary: $preDbSummary"

if (-not (Test-Path $BackupDir)) {
    New-Item -ItemType Directory -Path $BackupDir -Force | Out-Null
}
$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$backupName = "sub2api-pre-deploy-$timestamp.dump"
$containerTmpBackup = "/tmp/$backupName"
$hostBackupPath = Join-Path $BackupDir $backupName

Write-Log "Creating pre-deploy PostgreSQL backup: $hostBackupPath"
Invoke-Native -Exe "docker" -ArgsList @("exec", $PostgresContainer, "pg_dump", "-U", $PostgresUser, "-Fc", "-f", $containerTmpBackup, $PostgresDb)
if ($script:NativeExitCode -ne 0) {
    throw "pg_dump failed inside container $PostgresContainer (exit $script:NativeExitCode)"
}
try {
    Invoke-Native -Exe "docker" -ArgsList @("cp", "${PostgresContainer}:${containerTmpBackup}", $hostBackupPath)
    if ($script:NativeExitCode -ne 0) {
        throw "docker cp backup failed (exit $script:NativeExitCode)"
    }
} finally {
    Invoke-Native -Exe "docker" -ArgsList @("exec", $PostgresContainer, "rm", "-f", $containerTmpBackup)
}

$backupInfo = Get-Item $hostBackupPath
if ($backupInfo.Length -lt 1024) {
    throw "Backup file looks unexpectedly small ($($backupInfo.Length) bytes): $hostBackupPath"
}
Write-Log "Backup verified ($($backupInfo.Length) bytes)."

# Retain only the newest $KeepBackups automated pre-deploy dumps (never touch other backup files)
$oldBackups = Get-ChildItem -Path $BackupDir -Filter "sub2api-pre-deploy-*.dump" |
    Sort-Object LastWriteTime -Descending |
    Select-Object -Skip $KeepBackups
foreach ($old in $oldBackups) {
    Remove-Item -Path $old.FullName -Force -ErrorAction SilentlyContinue
}

# 5. Recreate ONLY the sub2api container (preserves postgres, redis, .env, and dmit_sub2api_data)
Push-Location $ComposeDir
try {
    $env:SUB2API_IMAGE = $Image
    Write-Log "Updating sub2api container via docker compose up -d --no-deps --pull never sub2api"
    Invoke-Native -Exe "docker" -ArgsList @("compose", "up", "-d", "--no-deps", "--pull", "never", "sub2api")
    if ($script:NativeExitCode -ne 0) {
        throw "docker compose up failed (exit $script:NativeExitCode)"
    }

    Write-Log "Waiting up to ${HealthTimeoutSec}s for health check at $HealthUrl ..."
    if (-not (Test-Sub2ApiHealth -Url $HealthUrl -TimeoutSec $HealthTimeoutSec)) {
        Write-Log "ERROR: Health check failed for $Image. Dumping recent container logs:"
        Invoke-Native -Exe "docker" -ArgsList @("logs", "--tail", "80", "sub2api")

        if ($previousImage) {
            Write-Log "Rolling back to previous image: $previousImage"
            $env:SUB2API_IMAGE = $previousImage
            Invoke-Native -Exe "docker" -ArgsList @("compose", "up", "-d", "--no-deps", "--pull", "never", "sub2api")
            if (Test-Sub2ApiHealth -Url $HealthUrl -TimeoutSec 60) {
                Write-Log "Rollback to $previousImage succeeded and service is healthy."
            } else {
                Write-Log "WARNING: Rollback container did not report healthy within 60s!"
            }
        }
        throw "Deployment failed health check for $Image"
    }
} finally {
    Pop-Location
}

# 6. Auto-cleanup superseded sub2api images (keep active image and never touch other services)
$newInspect = (& docker inspect sub2api | ConvertFrom-Json)[0]
$activeImageId = $newInspect.Image
Write-Log "Cleaning up superseded sub2api images (keeping active $activeImageId)..."
$prevEap = $ErrorActionPreference
$ErrorActionPreference = "Continue"
$repoImages = & docker images "ghcr.io/shuaileilu/sub2api/server" --format "{{.Repository}}:{{.Tag}}|{{.ID}}" 2>$null
$ErrorActionPreference = $prevEap
foreach ($entry in $repoImages) {
    if (-not $entry) { continue }
    $parts = $entry -split "\|"
    if ($parts.Count -lt 2) { continue }
    $ref = $parts[0]
    $shortId = $parts[1]
    if ($activeImageId -notlike "sha256:${shortId}*" -and $ref -notlike "*:<none>") {
        Write-Log "Removing superseded image tag: $ref ($shortId)"
        Invoke-Native -Exe "docker" -ArgsList @("rmi", $ref)
    }
}
Invoke-Native -Exe "docker" -ArgsList @("image", "prune", "-f")

# 7. Post-deploy audit
$postDbSummary = Get-DbSummary
Write-Log "Deployment succeeded!"
Write-Log "Active image: $($newInspect.Config.Image) ($($newInspect.Image))"
Write-Log "Post-deploy DB summary: $postDbSummary"
