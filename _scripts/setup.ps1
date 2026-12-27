param(
    [switch]$NoPath,
    [switch]$DryRun
)

$ErrorActionPreference = "Stop"
$root = Resolve-Path (Join-Path $PSScriptRoot "..")

if (-not $NoPath -and -not $DryRun) {
    & (Join-Path $PSScriptRoot "install-go.bat")
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & (Join-Path $PSScriptRoot "install-npm.bat")
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

$binDir = Join-Path $env:LOCALAPPDATA "odex\bin"
New-Item -ItemType Directory -Force -Path $binDir | Out-Null
$osmPath = Join-Path $binDir "osm.exe"

if ($DryRun) {
    Write-Host "DRY-RUN: OSM would be built at $osmPath"
    Write-Host "DRY-RUN: $binDir would be added to User PATH"
    exit 0
}

Push-Location (Join-Path $root "core")
try {
    & go mod tidy
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & go build -o $osmPath ./osm
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}

& npm install --prefix (Join-Path $root "shell")
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& npm install --prefix (Join-Path $root "packages\uisdk")
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Push-Location (Join-Path $root "packages\uisdk")
try {
    & npm run build
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}

if (-not $NoPath) {
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $entries = @()
    if ($userPath) { $entries = $userPath.Split(";") | Where-Object { $_ } }

    $hasBin = $entries | Where-Object { $_.TrimEnd("\") -ieq $binDir.TrimEnd("\") }
    if (-not $hasBin) {
        $newUserPath = (@($entries) + $binDir) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $newUserPath, "User")
    }
    $env:Path = "$binDir;$env:Path"
}

if ($NoPath) {
    Write-Host "OSM prepared at $osmPath"
    exit 0
}

$resolved = Get-Command osm.exe -ErrorAction SilentlyContinue
if (-not $resolved) {
    Write-Warning "OSM-E022: OSM is built but User PATH may require a new terminal."
    Write-Host "Close and reopen the terminal, then run: osm --version"
    exit 1
}

& osm.exe --version
