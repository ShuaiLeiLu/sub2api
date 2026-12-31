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
    } else {
        $tempDockerConfig = Join-Path $env:TEMP ("docker-anon-" + [System.Guid]::NewGuid().ToString("N"))
        New-Item -ItemType Directory -Path $tempDockerConfig -Force | Out-Null
        [System.IO.File]::WriteAllText((Join-Path $tempDockerConfig "config.json"), '{"auths":{"ghcr.io":{}},"credsStore":""}', [System.Text.UTF8Encoding]::new($false))
        $env:DOCKER_CONFIG = $tempDockerConfig
        Write-Log "Prepared isolated anonymous Docker config."
    }

    $pulled = $false
    for ($attempt = 1; $attempt -le 2; $attempt++) {
        Write-Log "Pulling image (attempt $attempt/2): $Image"
        Invoke-Native -Exe "docker" -ArgsList @("pull", $Image)
        if ($script:NativeExitCode -eq 0) {
            $pulled = $true
            break
        }
        Write-Log "docker pull attempt $attempt failed (exit $script:NativeExitCode); retrying in 10s..."
        Start-Sleep -Seconds 10
    }
    if (-not $pulled) {
        throw "Failed to pull image $Image after 2 attempts"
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

function Start-StandaloneSub2ApiContainer {
    param(
        [Parameter(Mandatory = $true)][string]$TargetImage,
        [Parameter(Mandatory = $true)][string]$WorkDir
    )
    Push-Location $WorkDir
    $tempEnvFile = $null
    try {
        $env:SUB2API_IMAGE = $TargetImage
        $prev = $ErrorActionPreference
        $ErrorActionPreference = "Continue"
        $configRaw = & docker compose config --format json 2>&1
        $cfgCode = $LASTEXITCODE
        $ErrorActionPreference = $prev
        if ($cfgCode -ne 0) {
            throw "docker compose config failed (exit $cfgCode): $configRaw"
        }

        $cfg = ($configRaw | Out-String) | ConvertFrom-Json
        $svc = $cfg.services.sub2api
        if (-not $svc) {
            throw "Service 'sub2api' not found in resolved compose config"
        }

        $containerName = if ($svc.container_name) { [string]$svc.container_name } else { "sub2api" }
        $runArgs = [System.Collections.Generic.List[string]]::new()
        $runArgs.Add("run")
        $runArgs.Add("-d")
        $runArgs.Add("--name")
        $runArgs.Add($containerName)

        if ($svc.restart) {
            $runArgs.Add("--restart")
            $runArgs.Add([string]$svc.restart)
        }

        if ($svc.extra_hosts) {
            foreach ($eh in $svc.extra_hosts) {
                $ehStr = [string]$eh
                if ($ehStr -notmatch ":" -and $ehStr -match "^([^=]+)=(.+)$") {
                    $ehStr = "$($Matches[1]):$($Matches[2])"
                }
                $runArgs.Add("--add-host")
                $runArgs.Add($ehStr)
            }
        }

        if ($svc.ulimits) {
            foreach ($prop in $svc.ulimits.PSObject.Properties) {
                $uName = $prop.Name
                $uVal = $prop.Value
                if ($null -ne $uVal.soft -and $null -ne $uVal.hard) {
                    $runArgs.Add("--ulimit")
                    $runArgs.Add("${uName}=$($uVal.soft):$($uVal.hard)")
                } else {
                    $runArgs.Add("--ulimit")
                    $runArgs.Add("${uName}=${uVal}")
                }
            }
        }

        if ($svc.ports) {
            foreach ($p in $svc.ports) {
                $proto = if ($p.protocol) { [string]$p.protocol } else { "tcp" }
                $pub = [string]$p.published
                $tgt = [string]$p.target
                $spec = if ($p.host_ip) { "$($p.host_ip):${pub}:${tgt}/${proto}" } else { "${pub}:${tgt}/${proto}" }
                $runArgs.Add("-p")
                $runArgs.Add($spec)
            }
        }

        if ($svc.volumes) {
            foreach ($v in $svc.volumes) {
                $src = [string]$v.source
                if ($v.type -eq "volume" -and $cfg.volumes -and $cfg.volumes.PSObject.Properties[$src]) {
                    $volDef = $cfg.volumes.PSObject.Properties[$src].Value
                    if ($volDef.name) { $src = [string]$volDef.name }
                }
                $tgt = [string]$v.target
                $spec = "${src}:${tgt}"
                if ($v.read_only -eq $true) { $spec += ":ro" }
                $runArgs.Add("-v")
                $runArgs.Add($spec)
            }
        }

        $extraNetworks = [System.Collections.Generic.List[string]]::new()
        if ($svc.networks) {
            $netIndex = 0
            foreach ($prop in $svc.networks.PSObject.Properties) {
                $netKey = $prop.Name
                $netName = $netKey
                if ($cfg.networks -and $cfg.networks.PSObject.Properties[$netKey]) {
                    $netDef = $cfg.networks.PSObject.Properties[$netKey].Value
                    if ($netDef.name) { $netName = [string]$netDef.name }
                }
                if ($netIndex -eq 0) {
                    $runArgs.Add("--network")
                    $runArgs.Add($netName)
                } else {
                    $extraNetworks.Add($netName)
                }
                $netIndex++
            }
        }

        if ($svc.healthcheck) {
            $hc = $svc.healthcheck
            if ($hc.test -and $hc.test.Count -ge 2) {
                $hcKind = [string]$hc.test[0]
                if ($hcKind -eq "CMD-SHELL") {
                    $hcCmd = [string]$hc.test[1]
                } elseif ($hcKind -eq "CMD") {
                    $hcCmd = (($hc.test | Select-Object -Skip 1) | ForEach-Object { [string]$_ }) -join " "
                } else {
                    $hcCmd = ($hc.test | ForEach-Object { [string]$_ }) -join " "
                }
                if ($hcCmd) {
                    $runArgs.Add("--health-cmd")
                    $runArgs.Add($hcCmd)
                }
            }
            if ($hc.interval) { $runArgs.Add("--health-interval"); $runArgs.Add([string]$hc.interval) }
            if ($hc.timeout) { $runArgs.Add("--health-timeout"); $runArgs.Add([string]$hc.timeout) }
            if ($hc.retries) { $runArgs.Add("--health-retries"); $runArgs.Add([string]$hc.retries) }
            if ($hc.start_period) { $runArgs.Add("--health-start-period"); $runArgs.Add([string]$hc.start_period) }
        }

        if ($svc.environment) {
            $tempEnvFile = Join-Path $env:TEMP ("sub2api-env-" + [System.Guid]::NewGuid().ToString("N") + ".env")
            $envLines = [System.Collections.Generic.List[string]]::new()
            foreach ($prop in $svc.environment.PSObject.Properties) {
                if ($null -eq $prop.Value) { continue }
                $val = ([string]$prop.Value) -replace "`r?`n", " "
                $envLines.Add("$($prop.Name)=$val")
            }
            [System.IO.File]::WriteAllLines($tempEnvFile, $envLines, [System.Text.UTF8Encoding]::new($false))
            $runArgs.Add("--env-file")
            $runArgs.Add($tempEnvFile)
        }

        $runArgs.Add($TargetImage)

        Write-Log "Removing existing container $containerName (if present)..."
        Invoke-Native -Exe "docker" -ArgsList @("rm", "-f", $containerName)

        Write-Log "Starting standalone (ungrouped) container $containerName with image $TargetImage..."
        Invoke-Native -Exe "docker" -ArgsList $runArgs.ToArray()
        if ($script:NativeExitCode -ne 0) {
            throw "docker run failed for $containerName (exit $script:NativeExitCode)"
        }

        foreach ($extraNet in $extraNetworks) {
            Invoke-Native -Exe "docker" -ArgsList @("network", "connect", $extraNet, $containerName)
            if ($script:NativeExitCode -ne 0) {
                throw "docker network connect $extraNet failed (exit $script:NativeExitCode)"
            }
        }
    } finally {
        if ($tempEnvFile -and (Test-Path $tempEnvFile)) {
            Remove-Item -Path $tempEnvFile -Force -ErrorAction SilentlyContinue
        }
        Pop-Location
    }
}

# 5. Recreate ONLY the sub2api container as a standalone ungrouped container
#    (preserves postgres, redis, .env, and dmit_sub2api_data; avoids Docker Desktop Compose grouping)
Start-StandaloneSub2ApiContainer -TargetImage $Image -WorkDir $ComposeDir

Write-Log "Waiting up to ${HealthTimeoutSec}s for health check at $HealthUrl ..."
if (-not (Test-Sub2ApiHealth -Url $HealthUrl -TimeoutSec $HealthTimeoutSec)) {
    Write-Log "ERROR: Health check failed for $Image. Dumping recent container logs:"
    Invoke-Native -Exe "docker" -ArgsList @("logs", "--tail", "80", "sub2api")

    if ($previousImage) {
        Write-Log "Rolling back to previous image: $previousImage"
        Start-StandaloneSub2ApiContainer -TargetImage $previousImage -WorkDir $ComposeDir
        if (Test-Sub2ApiHealth -Url $HealthUrl -TimeoutSec 60) {
            Write-Log "Rollback to $previousImage succeeded and service is healthy."
        } else {
            Write-Log "WARNING: Rollback container did not report healthy within 60s!"
        }
    }
    throw "Deployment failed health check for $Image"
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
