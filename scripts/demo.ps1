$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $PSScriptRoot
Push-Location $ProjectRoot
try {
    & .\scripts\reset-demo.ps1

    Write-Host ""
    Write-Host "Step 1/3: run scheduler for 13 seconds"
    & .\scripts\go.ps1 run . run -tasks .run\tasks.json -history .run\history.json -duration 13s

    Write-Host ""
    Write-Host "Step 2/3: show execution history"
    & .\scripts\go.ps1 run . history -history .run\history.json

    Write-Host ""
    Write-Host "Step 3/3: show task list"
    & .\scripts\go.ps1 run . list -tasks .run\tasks.json

    Write-Host ""
    Write-Host "Demo finished."
    exit 0
}
finally {
    Pop-Location
}
