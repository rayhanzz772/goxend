param([string]$Version = "0.1.0")

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Set-Location $root

function Run {
  param([string]$cmd, [Parameter(ValueFromRemainingArguments = $true)][string[]]$arguments)
  & $cmd @arguments
  if ($LASTEXITCODE -ne 0) { throw "$cmd failed with exit code $LASTEXITCODE" }
}

# 1. Frontend (embedded via web/embed.go)
Push-Location frontend
Run npm ci
Run npm run build
Pop-Location

# 2. Go checks
Run go vet ./...
Run go test ./... -count=1

# 3. Windows resource metadata + icon
$syso = 'cmd/gobridge/resource.syso'
Run go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest `
  -64 -propagate-ver-strings -file-version $Version -product-version $Version `
  -icon 'packaging/windows/gobridge.ico' -application-icon 'packaging/windows/gobridge.ico' `
  -o $syso 'packaging/windows/versioninfo.json'

# 4. Single GUI binary (amd64, no console)
New-Item -ItemType Directory -Force build, dist | Out-Null
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
Run go build -trimpath `
  "-ldflags=-s -w -H=windowsgui -X gobridge/internal/config.version=$Version" `
  -o 'build/gobridge.exe' ./cmd/gobridge
Remove-Item -Force $syso -ErrorAction SilentlyContinue

# 5. NSIS installer
if (-not (Get-Command makensis -ErrorAction SilentlyContinue)) {
  throw 'makensis not found. Install NSIS 3.x and add its folder to PATH.'
}
Run makensis "/DVERSION=$Version" 'packaging/windows/gobridge.nsi'

# 6. Checksums
$setup = "dist/GoBridge-$Version-win-amd64-setup.exe"
$lines = @('build/gobridge.exe', $setup) | ForEach-Object {
  $hash = (Get-FileHash $_ -Algorithm SHA256).Hash.ToLowerInvariant()
  "$hash  $(Split-Path $_ -Leaf)"
}
$lines | Set-Content 'dist/SHA256SUMS.txt'
Write-Host "Release ready: $setup"
