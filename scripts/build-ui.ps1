param(
    [string]$Output = "bin/qlytt.exe"
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$WebOutput = Join-Path $Root "web/out"
$EmbedOutput = Join-Path $Root "internal/webui/dist"
$BinaryOutput = Join-Path $Root $Output

Push-Location $Root
try {
    npm --prefix web run build
    if ($LASTEXITCODE -ne 0) { throw "Next.js build failed" }

    if (Test-Path -LiteralPath $EmbedOutput) {
        Remove-Item -LiteralPath $EmbedOutput -Recurse -Force
    }
    $AdminOutput = Join-Path $EmbedOutput "admin"
    New-Item -ItemType Directory -Path $AdminOutput -Force | Out-Null
    Copy-Item -Path (Join-Path $WebOutput "*") -Destination $AdminOutput -Recurse -Force

    if (-not (Test-Path -LiteralPath (Join-Path $AdminOutput "setup/index.html"))) {
        throw "Next.js export is missing setup/index.html"
    }
    if (-not (Get-ChildItem -Path (Join-Path $AdminOutput "_next/static") -Recurse -Filter *.css | Select-Object -First 1)) {
        throw "Next.js export is missing CSS assets"
    }
    if (-not (Get-ChildItem -Path (Join-Path $AdminOutput "_next/static") -Recurse -Filter *.js | Select-Object -First 1)) {
        throw "Next.js export is missing JavaScript assets"
    }

    $BinaryDirectory = Split-Path -Parent $BinaryOutput
    New-Item -ItemType Directory -Path $BinaryDirectory -Force | Out-Null
    go build -tags ui -o $BinaryOutput ./cmd/qlytt
    if ($LASTEXITCODE -ne 0) { throw "Go UI build failed" }

    Write-Host "Built UI-enabled Qlytt binary: $BinaryOutput"
} finally {
    Pop-Location
}
