# Start CIFO Backend Go Server
$m = [System.Environment]::GetEnvironmentVariable("Path", "Machine")
$u = [System.Environment]::GetEnvironmentVariable("Path", "User")
$env:Path = "$m;$u"

$env:PORT = "8080"
$env:APP_ENV = "development"
$env:LOG_LEVEL = "DEBUG"
$env:DATABASE_DSN = "postgres://cifo_admin:cifo_secure_password@127.0.0.1:5432/cifo_db?sslmode=disable"
$env:REDIS_ADDR = "127.0.0.1:6379"
$env:REDIS_PASSWORD = "cifo_redis_secret"
$env:KEYCLOAK_URL = "http://127.0.0.1:8180"
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$env:ALLOWED_ORIGINS = "http://localhost:3001,http://127.0.0.1:3001,http://localhost:3000,http://127.0.0.1:3000"
$env:ARGOCD_URL = "https://127.0.0.1:8443"
$env:AI_SERVICE_URL = "http://127.0.0.1:8000"
$env:OTEL_EXPORTER_OTLP_ENDPOINT = "http://127.0.0.1:4318"
$env:VAULT_ADDR = "http://127.0.0.1:8200"
$env:VAULT_TOKEN = "cifo-vault-root-token"
$env:VAULT_ENABLED = "true"
$env:DOCKER_HOST = "tcp://127.0.0.1:2376"
$env:RATE_LIMIT_PER_MINUTE = "60000"

# Load overrides from root .env if present
$rootEnv = Join-Path $rootDir ".env"
if (Test-Path $rootEnv) {
    Get-Content $rootEnv | ForEach-Object {
        $line = $_.Trim()
        if ($line -and -not $line.StartsWith("#") -and $line.Contains("=")) {
            $parts = $line.Split("=", 2)
            $k = $parts[0].Trim()
            $v = $parts[1].Trim()
            if ($v -and -not $v.StartsWith("your_")) {
                [System.Environment]::SetEnvironmentVariable($k, $v, "Process")
            }
        }
    }
}

Set-Location (Join-Path $rootDir "apps\backend")

# Pre-flight check: ensure PostgreSQL is ready before starting backend
Write-Host "Memeriksa kesiapan database PostgreSQL di port 5432..." -ForegroundColor Cyan
$pgConnected = $false
for ($i = 1; $i -le 25; $i++) {
    try {
        $tcp = New-Object System.Net.Sockets.TcpClient
        $iar = $tcp.BeginConnect("127.0.0.1", 5432, $null, $null)
        $wait = $iar.AsyncWaitHandle.WaitOne(1000)
        if ($wait -and $tcp.Connected) {
            $tcp.EndConnect($iar)
            $tcp.Close()
            $pgConnected = $true
            break
        }
        $tcp.Close()
    } catch {}
    Start-Sleep -Seconds 1
}

if ($pgConnected) {
    Write-Host "  -> Database PostgreSQL siap dan menerima koneksi." -ForegroundColor Green
} else {
    Write-Host "  -> [PERINGATAN] Port 5432 belum merespons, backend akan mencoba koneksi mandiri dengan retry..." -ForegroundColor Yellow
}

if (Test-Path ".\server.exe") {
    & ".\server.exe"
} elseif (Test-Path ".\bin\server.exe") {
    & ".\bin\server.exe"
} else {
    go run ./cmd/server/main.go
}
