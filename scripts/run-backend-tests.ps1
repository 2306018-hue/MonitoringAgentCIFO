$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$env:GOCACHE = Join-Path $rootDir ".gocache"
Set-Location (Join-Path $rootDir "apps\backend")
Write-Host "Running backend service unit tests..."
go test -v -cover ./internal/service/...
