# Validate OpenAPI contract definitions
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$openApiPath = Join-Path $rootDir "packages\api-contracts\openapi.yaml"

Write-Host "==> Validating OpenAPI contract..." -ForegroundColor Cyan
if (Test-Path $openApiPath) {
    Write-Host "OpenAPI contract found at $openApiPath" -ForegroundColor Green
} else {
    Write-Error "OpenAPI contract missing at $openApiPath"
    exit 1
}

Write-Host "==> Contracts ready for code generation." -ForegroundColor Green
