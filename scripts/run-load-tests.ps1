# Run K6 Load Tests
$ErrorActionPreference = 'Stop'

$projectRoot = Split-Path -Parent $PSScriptRoot
$k6Exe = Join-Path $projectRoot 'bin\k6.exe'
if (-not (Test-Path $k6Exe)) {
    Write-Host "k6 binary not found, running setup-k6.ps1..." -ForegroundColor Yellow
    & powershell -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot "setup-k6.ps1")
}

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host " 1. RUNNING API THROUGHPUT LOAD TEST (1000 req/s target) " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan
& $k6Exe run (Join-Path $projectRoot 'tests\load\api-throughput.js')

Write-Host "`n==========================================================" -ForegroundColor Cyan
Write-Host " 2. RUNNING WEBSOCKET STRESS LOAD TEST (500 connections) " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan
& $k6Exe run (Join-Path $projectRoot 'tests\load\websocket-stress.js')
