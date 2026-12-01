# Test rate limit
$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$scratchDir = Join-Path $rootDir "scratch"
New-Item -ItemType Directory -Force -Path $scratchDir | Out-Null
$respFile = Join-Path $scratchDir "ratelimit_resp.json"
$hit429 = $false
for ($i = 1; $i -le 110; $i++) {
    $code = curl.exe -s -w "%{http_code}" -o $respFile http://127.0.0.1:8080/healthz
    if ($code -eq "429") {
        Write-Host "Hit 429 Too Many Requests on request #$i"
        Get-Content $respFile
        $hit429 = $true
        break
    }
}
if (-not $hit429) {
    Write-Host "Did not hit 429 within 110 requests"
}
