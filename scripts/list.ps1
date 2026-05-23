$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $PSScriptRoot
Push-Location $ProjectRoot
try {
    & .\scripts\go.ps1 run . list @args
    exit $LASTEXITCODE
}
finally {
    Pop-Location
}
