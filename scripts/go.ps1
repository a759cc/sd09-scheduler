$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $PSScriptRoot
$GoExe = Join-Path $ProjectRoot ".tools\go1.26.3\go\bin\go.exe"
$GoCache = Join-Path $ProjectRoot ".tools\gocache"

if (-not (Test-Path $GoExe)) {
    Write-Error "Go executable not found: $GoExe"
}

New-Item -ItemType Directory -Force $GoCache | Out-Null
$env:GOCACHE = $GoCache

& $GoExe @args
exit $LASTEXITCODE
