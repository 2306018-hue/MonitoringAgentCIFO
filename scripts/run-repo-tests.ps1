$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$env:GOCACHE = Join-Path $rootDir ".gocache"
Set-Location (Join-Path $rootDir "apps\backend")
Write-Host "Running repository tests against live PostgreSQL..."
go test -v -cover ./internal/repository/...
