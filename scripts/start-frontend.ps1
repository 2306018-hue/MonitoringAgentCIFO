# Start Frontend Dev Server
$ErrorActionPreference = 'Stop'
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
Set-Location (Join-Path $rootDir "apps\frontend")
$npmCmd = (Get-Command npm.cmd -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source -First 1)
if (-not $npmCmd) { $npmCmd = (Get-Command npm -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source -First 1) }
if (-not $npmCmd) { $npmCmd = "C:\Program Files\nodejs\npm.cmd" }
& $npmCmd run dev
