$env:VAULT_ADDR = "http://127.0.0.1:8200"
$env:VAULT_TOKEN = "cifo-vault-root-token"
$env:VAULT_ENABLED = "true"
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$aiDir = Join-Path $rootDir "apps\ai-service"
Set-Location $aiDir
Write-Host "Running AI service unit tests with pytest..."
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
& $py -m pytest -v tests/
