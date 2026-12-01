$m = [System.Environment]::GetEnvironmentVariable("Path", "Machine")
$u = [System.Environment]::GetEnvironmentVariable("Path", "User")
$env:Path = "$m;$u"

$containers = docker ps -a --filter "name=k3d-cifo-dev" --format "{{.Names}}" | Sort-Object
if (-not $containers) {
    Write-Host "No k3d-cifo-dev containers found." -ForegroundColor Yellow
    exit 0
}

foreach ($c in $containers) {
    Write-Host "`n=== $c logs ===" -ForegroundColor Cyan
    docker logs --tail 30 $c
}
