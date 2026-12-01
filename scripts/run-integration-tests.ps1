$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$env:GOCACHE = Join-Path $rootDir ".gocache"
Set-Location (Join-Path $rootDir "apps\backend")
Write-Host "Running backend integration tests against live services..."
go test -v ./tests/integration/...
