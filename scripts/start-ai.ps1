# Start CIFO AI Service (FastAPI)
$ErrorActionPreference = 'Stop'

$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$aiDir = Join-Path $rootDir "apps\ai-service"

$env:HTTP_PORT = "8000"
$env:ENVIRONMENT = "development"
$env:VAULT_ADDR = "http://127.0.0.1:8200"
$env:VAULT_TOKEN = "cifo-vault-root-token"
$env:VAULT_ENABLED = "true"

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

Set-Location $aiDir
Write-Host "Starting CIFO AI Service on port 8000..." -ForegroundColor Cyan

$pyCandidates = @(
    (Join-Path $aiDir ".venv\Scripts\python.exe"),
    (Join-Path $aiDir "venv\Scripts\python.exe")
)
$py = $pyCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $py) {
    $pyCmd = Get-Command python -ErrorAction SilentlyContinue
    if (-not $pyCmd) { $pyCmd = Get-Command python3 -ErrorAction SilentlyContinue }
    if ($pyCmd) { $py = $pyCmd.Source } else { $py = "python" }
}
& $py -m uvicorn app.main:app --host 127.0.0.1 --port 8000 --reload
