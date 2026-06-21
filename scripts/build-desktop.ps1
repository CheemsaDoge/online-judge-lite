param(
    [ValidateSet("Debug", "Release", "RelWithDebInfo")]
    [string]$Configuration = "Release",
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
$CMake = Join-Path $QtBin "cmake.exe"

if (-not (Test-Path -LiteralPath $CMake)) {
    throw "Qt/CMake was not found at $CMake. Install MSYS2 UCRT64 Qt6 first."
}

$env:Path = "$QtBin;D:\Tools\msys64\usr\bin;$env:Path"

$BuildDir = Join-Path $RepoRoot "build\qt-$($Configuration.ToLowerInvariant())"

Invoke-External $CMake @(
    "-S", (Join-Path $RepoRoot "desktop\qt"),
    "-B", $BuildDir,
    "-G", "Ninja",
    "-DCMAKE_BUILD_TYPE=$Configuration",
    "-DCMAKE_PREFIX_PATH=$QtRoot"
)

Invoke-External $CMake @("--build", $BuildDir, "--target", "oj-lite-desktop", "oj_desktop_tests")
Invoke-External (Join-Path $QtBin "ctest.exe") @("--test-dir", $BuildDir, "--output-on-failure")

Write-Host "Desktop build output: $(Join-Path $BuildDir 'oj-lite-desktop.exe')"
