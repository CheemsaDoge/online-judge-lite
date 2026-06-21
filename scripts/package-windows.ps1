param(
    [string]$QtRoot = "D:\Tools\msys64\ucrt64"
)

$ErrorActionPreference = "Stop"

function Invoke-External {
    param(
        [string]$FilePath,
        [string[]]$Arguments
    )

    & $FilePath @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$FilePath failed with exit code $LASTEXITCODE"
    }
}

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$QtBin = Join-Path $QtRoot "bin"
$BuildScript = Join-Path $PSScriptRoot "build-desktop.ps1"
$BuildDir = Join-Path $RepoRoot "build\qt-release"
$DistRoot = Join-Path $RepoRoot "dist"
$Dist = Join-Path $DistRoot "online-judge-lite-desktop"

& $BuildScript -Configuration Release -QtRoot $QtRoot

New-Item -ItemType Directory -Force -Path $DistRoot | Out-Null
if (Test-Path -LiteralPath $Dist) {
    $ResolvedDistRoot = (Resolve-Path $DistRoot).Path
    $ResolvedDist = (Resolve-Path $Dist).Path
    if (-not $ResolvedDist.StartsWith($ResolvedDistRoot, [StringComparison]::OrdinalIgnoreCase)) {
        throw "Refusing to remove unexpected path: $ResolvedDist"
    }
    Remove-Item -LiteralPath $ResolvedDist -Recurse -Force
}
New-Item -ItemType Directory -Force -Path $Dist | Out-Null
New-Item -ItemType Directory -Force -Path (Join-Path $Dist "backend") | Out-Null

Copy-Item -LiteralPath (Join-Path $BuildDir "oj-lite-desktop.exe") -Destination $Dist
Invoke-External (Join-Path $QtBin "windeployqt.exe") @(
    "--release",
    "--compiler-runtime",
    (Join-Path $Dist "oj-lite-desktop.exe")
)

Push-Location $RepoRoot
try {
    $env:CGO_ENABLED = "0"
    Invoke-External "go" @("build", "-trimpath", "-ldflags=-s -w", "-o", (Join-Path $Dist "backend\api.exe"), "./cmd/api")
    Invoke-External "go" @("build", "-trimpath", "-ldflags=-s -w", "-o", (Join-Path $Dist "backend\worker.exe"), "./cmd/worker")
    Invoke-External "go" @("build", "-trimpath", "-ldflags=-s -w", "-o", (Join-Path $Dist "backend\migrate.exe"), "./cmd/migrate")
} finally {
    Pop-Location
}

foreach ($file in @("docker-compose.yml", "Dockerfile", ".dockerignore", "go.mod", "go.sum", "Makefile", ".env.example", "README.md")) {
    Copy-Item -LiteralPath (Join-Path $RepoRoot $file) -Destination $Dist
}

foreach ($dir in @("cmd", "internal", "docker", "docs", "examples")) {
    Copy-Item -LiteralPath (Join-Path $RepoRoot $dir) -Destination $Dist -Recurse
}

@"
Online Judge Lite Desktop
=========================

1. Install and start Docker Desktop.
2. Run oj-lite-desktop.exe.
3. In Environment, click Build Runner Image, then Start Compose Stack.
4. Use http://localhost:18080 as the API base URL.

The bundled backend\*.exe files are included for inspection and local debugging.
The GUI demo path uses Docker Compose because it matches the verified sandbox setup.
"@ | Set-Content -LiteralPath (Join-Path $Dist "README_DESKTOP.txt") -Encoding UTF8

Write-Host "Package created: $Dist"
