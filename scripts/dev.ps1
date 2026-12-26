param(
  [string]$Version = "0.1.0",
  [switch]$NoStart
)

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Set-Location $root

function Run([string]$cmd, [string[]]$arguments) {
  & $cmd @arguments
  if ($LASTEXITCODE -ne 0) { throw "$cmd failed with exit code $LASTEXITCODE" }
}

$tempExe = Join-Path $env:TEMP "goxend-dev.exe"
$syso = 'cmd/goxend/resource.syso'

try {
  # 1. Frontend -> web/dist (embedded into the binary below)
  Push-Location frontend
  Run npm @('run', 'build')
  Pop-Location

  # 2. Windows icon/version resource
  $gviArgs = @('run', 'github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest',
    '-64', '-propagate-ver-strings', '-file-version', $Version, '-product-version', $Version,
    '-icon', 'packaging/windows/goxend.ico', '-application-icon', 'packaging/windows/goxend.ico',
    '-o', $syso, 'packaging/windows/versioninfo.json')
  Run go $gviArgs

  # 3. Compile the GUI binary to a temp file (running exe is locked)
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  $env:CGO_ENABLED = '0'
  $buildArgs = @('build', '-trimpath',
    "-ldflags=-s -w -H=windowsgui -X goxend/internal/config.version=$Version",
    '-o', $tempExe, './cmd/goxend')
  Run go $buildArgs

  # 4. Stop the running instance, replace binaries, restart
  Get-Process goxend -ErrorAction SilentlyContinue | Stop-Process -Force
  Start-Sleep -Milliseconds 500
  New-Item -ItemType Directory -Force build | Out-Null
  Copy-Item $tempExe 'build/goxend.exe' -Force
  Copy-Item $tempExe 'goxend.exe' -Force

  if ($NoStart) {
    Write-Host 'UI rebuilt. Start with .\build\goxend.exe'
    return
  }

  $p = Start-Process -FilePath (Resolve-Path 'build/goxend.exe').Path -PassThru
  $healthy = $false
  for ($i = 0; $i -lt 25; $i++) {
    $h = curl.exe -sk https://127.0.0.1:8787/api/v1/health
    if ($h) { $healthy = $true; break }
    Start-Sleep -Milliseconds 300
  }
  $p.Refresh()
  if (-not $healthy -or $p.HasExited) {
    throw 'GoXend did not become healthy after restart'
  }
  Write-Host "GoXend reloaded (PID $($p.Id)): $h"
}
finally {
  Remove-Item -Force $syso -ErrorAction SilentlyContinue
  Remove-Item -Force $tempExe -ErrorAction SilentlyContinue
}
