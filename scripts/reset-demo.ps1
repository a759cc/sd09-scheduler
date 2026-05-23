$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $PSScriptRoot
$RunDir = Join-Path $ProjectRoot ".run"

if (Test-Path $RunDir) {
    Remove-Item -LiteralPath $RunDir -Recurse -Force
}

New-Item -ItemType Directory -Force $RunDir | Out-Null
Copy-Item -LiteralPath (Join-Path $ProjectRoot "tasks.json") -Destination (Join-Path $RunDir "tasks.json") -Force

Write-Host "Demo workspace prepared: .run"
Write-Host "Tasks file: .run\tasks.json"
Write-Host "History file will be created after scheduler runs: .run\history.json"
