# Cross-compile Linux binary
$env:GOOS = "linux"
$env:CGO_ENABLED = "0"
$env:GOARCH = "amd64"
$env:GOMEMLIMIT = "2048MiB"
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
Set-Location (Join-Path $rootDir "apps\backend")
New-Item -ItemType Directory -Force -Path "bin" | Out-Null
Remove-Item -Force -ErrorAction SilentlyContinue bin/server-linux
$goCmd = (Get-Command go -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source -First 1)
if (-not $goCmd) { $goCmd = "C:\Program Files\Go\bin\go.exe" }
& $goCmd build -ldflags="-w -s" -o bin/server-linux ./cmd/server/main.go
if ($LASTEXITCODE -eq 0) {
    Write-Host "Linux binary successfully built: $((Get-Item bin/server-linux).Length) bytes"
} else {
    Write-Host "Build failed with code $LASTEXITCODE"
}
