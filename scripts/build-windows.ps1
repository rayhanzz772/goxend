param([string]$Version = "0.1.0")

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Set-Location $root

function Run([string]$cmd, [string[]]$arguments) {
  & $cmd @arguments
  if ($LASTEXITCODE -ne 0) { throw "$cmd failed with exit code $LASTEXITCODE" }
}

# 1. Frontend (embedded via web/embed.go)
Push-Location frontend
Run npm @('ci')
Run npm @('run', 'build')
Pop-Location

# 2. Go checks
Run go @('vet', './...')
Run go @('test', './...', '-count=1')

# 3. Windows resource metadata + icon
$syso = 'cmd/goxend/resource.syso'
$gviArgs = @('run', 'github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest',
  '-64', '-propagate-ver-strings', '-file-version', $Version, '-product-version', $Version,
  '-icon', 'packaging/windows/goxend.ico', '-application-icon', 'packaging/windows/goxend.ico',
  '-o', $syso, 'packaging/windows/versioninfo.json')
Run go $gviArgs

# 4. Single GUI binary (amd64, no console)
New-Item -ItemType Directory -Force build, dist | Out-Null
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
$buildArgs = @('build', '-trimpath',
  "-ldflags=-s -w -H=windowsgui -X goxend/internal/config.version=$Version",
  '-o', 'build/goxend.exe', './cmd/goxend')
Run go $buildArgs
Remove-Item -Force $syso -ErrorAction SilentlyContinue

# 5. NSIS installer
$makensisCmd = Get-Command makensis -ErrorAction SilentlyContinue
$makensis = if ($makensisCmd) { $makensisCmd.Source } else {
  @('C:\Program Files (x86)\NSIS\makensis.exe', 'C:\Program Files\NSIS\makensis.exe') |
    Where-Object { Test-Path $_ } | Select-Object -First 1
}
if (-not $makensis) {
  throw 'makensis not found. Install NSIS 3.x and add its folder to PATH.'
}
Run $makensis @("/DVERSION=$Version", (Resolve-Path 'packaging/windows/goxend.nsi').Path)

# 6. Checksums
$setup = "dist/GoXend-$Version-win-amd64-setup.exe"
$lines = @('build/goxend.exe', $setup) | ForEach-Object {
  $hash = (Get-FileHash $_ -Algorithm SHA256).Hash.ToLowerInvariant()
  "$hash  $(Split-Path $_ -Leaf)"
}
$lines | Set-Content 'dist/SHA256SUMS.txt'
Write-Host "Release ready: $setup"
