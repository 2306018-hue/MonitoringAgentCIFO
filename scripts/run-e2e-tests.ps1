# Playwright E2E Tests Runner
$ErrorActionPreference = 'Stop'
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
Set-Location (Join-Path $rootDir "apps\frontend")

Write-Host "Running Playwright E2E Tests against http://127.0.0.1:3001..." -ForegroundColor Cyan
$npxCmd = (Get-Command npx.cmd -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source -First 1)
if (-not $npxCmd) { $npxCmd = (Get-Command npx -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source -First 1) }
if (-not $npxCmd) { $npxCmd = "C:\Program Files\nodejs\npx.cmd" }
& $npxCmd playwright test
