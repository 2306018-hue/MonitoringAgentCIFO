# Build Backend Server Binary
$ErrorActionPreference = 'Stop'
$m = [System.Environment]::GetEnvironmentVariable("Path", "Machine")
$u = [System.Environment]::GetEnvironmentVariable("Path", "User")
$env:Path = "$m;$u"
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$env:GOCACHE = Join-Path $rootDir ".gocache"

Set-Location (Join-Path $rootDir "apps\backend")
Write-Host "Building server.exe..." -ForegroundColor Cyan
go build -o server.exe ./cmd/server
Write-Host "Build complete: $(Get-Item server.exe | Select-Object -ExpandProperty LastWriteTime)" -ForegroundColor Green
