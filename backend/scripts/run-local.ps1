param(
    [switch]$Worker
)

$ErrorActionPreference = 'Stop'

function Import-DotEnv {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Path
    )

    foreach ($rawLine in Get-Content -Path $Path) {
        $line = $rawLine.Trim()
        if ([string]::IsNullOrWhiteSpace($line)) {
            continue
        }
        if ($line.StartsWith('#')) {
            continue
        }

        $separatorIndex = $line.IndexOf('=')
        if ($separatorIndex -lt 1) {
            continue
        }

        $name = $line.Substring(0, $separatorIndex).Trim()
        $value = $line.Substring($separatorIndex + 1)
        [Environment]::SetEnvironmentVariable($name, $value, 'Process')
    }
}

$repoRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$backendRoot = Join-Path $repoRoot 'backend'
$envFile = Join-Path $repoRoot '.env'

if (-not (Test-Path $envFile)) {
    throw "Missing $envFile. Copy .env.example to .env first."
}

Import-DotEnv -Path $envFile

$tmpRoot = Join-Path $env:TEMP 'nuoying-go'
$env:GOCACHE = Join-Path $tmpRoot 'gocache'
$env:GOMODCACHE = Join-Path $tmpRoot 'gomodcache'
$env:GOPATH = Join-Path $tmpRoot 'gopath'
$env:GOPROXY = 'https://goproxy.cn,direct'

New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOMODCACHE, $env:GOPATH | Out-Null

Write-Host "Loaded .env from $envFile"
Write-Host "Go cache: $env:GOCACHE"
Write-Host "GOPROXY: $env:GOPROXY"
Write-Host "Starting in $backendRoot"
Write-Host "JOB_EXECUTION_MODE: $env:JOB_EXECUTION_MODE"
Write-Host "WORKER_POLL_INTERVAL_MS: $env:WORKER_POLL_INTERVAL_MS"
Write-Host "WORKER_HEARTBEAT_INTERVAL_SECONDS: $env:WORKER_HEARTBEAT_INTERVAL_SECONDS"
Write-Host "WORKER_RECOVER_TIMEOUT_SECONDS: $env:WORKER_RECOVER_TIMEOUT_SECONDS"

Push-Location $backendRoot
try {
    if ($Worker) {
        go run ./cmd/worker
    } else {
        go run ./cmd/api-server
    }
} finally {
    Pop-Location
}
