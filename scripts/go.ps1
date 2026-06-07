$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $PSScriptRoot
$GoExe = Join-Path $ProjectRoot ".tools\go1.26.3\go\bin\go.exe"
$GoCache = Join-Path $ProjectRoot ".tools\gocache"
$GoTelemetryDir = Join-Path $ProjectRoot ".tools\gotelemetry"
$GoAppData = Join-Path $ProjectRoot ".tools\appdata"
$GoLocalAppData = Join-Path $ProjectRoot ".tools\localappdata"

if (-not (Test-Path $GoExe)) {
    Write-Error "Go executable not found: $GoExe"
}

New-Item -ItemType Directory -Force $GoCache | Out-Null
New-Item -ItemType Directory -Force $GoTelemetryDir | Out-Null
New-Item -ItemType Directory -Force $GoAppData | Out-Null
New-Item -ItemType Directory -Force $GoLocalAppData | Out-Null
$env:GOCACHE = $GoCache
$env:GOTELEMETRY = "off"
$env:GOTELEMETRYDIR = $GoTelemetryDir
$env:APPDATA = $GoAppData
$env:LOCALAPPDATA = $GoLocalAppData

& $GoExe @args
exit $LASTEXITCODE
