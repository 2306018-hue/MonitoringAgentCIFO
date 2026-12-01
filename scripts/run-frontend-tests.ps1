# Frontend Unit Tests Runner with Coverage
$ErrorActionPreference = 'Stop'
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
Set-Location (Join-Path $rootDir "apps\frontend")

Write-Host "Running Frontend Unit Tests with Coverage (Vitest)..." -ForegroundColor Cyan
$npmCmd = (Get-Command npm.cmd -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source -First 1)
if (-not $npmCmd) { $npmCmd = (Get-Command npm -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source -First 1) }
if (-not $npmCmd) { $npmCmd = "C:\Program Files\nodejs\npm.cmd" }
& $npmCmd run test:coverage
