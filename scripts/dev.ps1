Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

function Write-Step([string]$message) {
    Write-Host "==> $message"
}

function Assert-Command([string]$name) {
    if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
        throw "$name tidak ditemukan di PATH"
    }
}

function Assert-Exit([string]$name) {
    if ($LASTEXITCODE -ne 0) {
        throw "$name gagal dengan exit code $LASTEXITCODE"
    }
}

function Ensure-Psql {
    if (Get-Command psql -ErrorAction SilentlyContinue) {
        return
    }

    $roots = @(${env:ProgramFiles}, ${env:ProgramFiles(x86)})
    foreach ($base in $roots) {
        if (-not $base) {
            continue
        }
        $pattern = Join-Path $base 'PostgreSQL\*\bin\psql.exe'
        $found = Get-Item $pattern -ErrorAction SilentlyContinue | Sort-Object FullName -Descending | Select-Object -First 1
        if ($found) {
            $env:PATH = "$($found.Directory.FullName);$env:PATH"
            return
        }
    }
}

function Import-DotEnv {
    $path = Join-Path $root '.env'
    if (-not (Test-Path $path)) {
        return
    }

    foreach ($line in Get-Content $path) {
        if ($line -match '^\s*(#|;|$)') {
            continue
        }
        if ($line -notmatch '^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*?)\s*$') {
            continue
        }

        $key = $Matches[1]
        $value = $Matches[2].Trim()

        if ($value.Length -ge 2) {
            $first = $value[0]
            $last = $value[$value.Length - 1]
            if (($first -eq '"' -and $last -eq '"') -or ($first -eq "'" -and $last -eq "'")) {
                $value = $value.Substring(1, $value.Length - 2)
            }
        }

        Set-Item -Path "Env:$key" -Value $value
    }
}

function Initialize-Env {
    Assert-Command 'go'
    Ensure-Psql
    Import-DotEnv

    if (-not $env:DATABASE_URL) {
        $env:DATABASE_URL = 'postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable'
    }
}

function Invoke-Fmt {
    Write-Step 'gofmt -w .'
    gofmt -w .
    Assert-Exit 'gofmt'
}

function Test-Check {
    Write-Step 'gofmt -l .'
    $unformatted = gofmt -l .
    Assert-Exit 'gofmt -l'
    if ($unformatted) {
        $list = ($unformatted -join "`n")
        throw "File belum diformat:`n$list`nJalankan: .\scripts\dev.ps1 fmt"
    }

    Write-Step 'go vet ./...'
    go vet ./...
    Assert-Exit 'go vet'

    Write-Step 'go test ./... -count=1'
    go test ./... -count=1
    Assert-Exit 'go test'

    Write-Step 'go build ./...'
    go build ./...
    Assert-Exit 'go build'
}

function Invoke-Migrate {
    Assert-Command 'psql'

    $files = Get-ChildItem -Path (Join-Path $root 'migrations') -Filter '*.sql' -File -ErrorAction SilentlyContinue | Sort-Object Name
    if (-not $files) {
        Write-Host 'Tidak ada file migrasi.'
        return
    }

    foreach ($file in $files) {
        Write-Step "migrate: $($file.Name)"
        psql $env:DATABASE_URL -v ON_ERROR_STOP=1 -f $file.FullName
        Assert-Exit "psql $($file.Name)"
    }
}

function Invoke-Seed {
    Assert-Command 'psql'

    $sql = @'
INSERT INTO notes (title, content)
SELECT 'Judul contoh', 'Isi contoh'
WHERE NOT EXISTS (SELECT 1 FROM notes WHERE title = 'Judul contoh');
'@

    Write-Step 'seed: notes'
    psql $env:DATABASE_URL -v ON_ERROR_STOP=1 -c $sql
    Assert-Exit 'seed'
}

function Invoke-Run {
    Write-Step 'go run ./cmd/server'
    go run ./cmd/server
    Assert-Exit 'go run'
}

function Show-Help {
    @'
Usage:
  .\scripts\dev.ps1 fmt      Merapikan file Go
  .\scripts\dev.ps1 check    Cek format, vet, test, build
  .\scripts\dev.ps1 migrate  Jalankan migrations/*.sql
  .\scripts\dev.ps1 seed     Isi data contoh
  .\scripts\dev.ps1 run      Jalankan server
  .\scripts\dev.ps1 all      fmt + check + migrate

Contoh:
  powershell -ExecutionPolicy Bypass -File .\scripts\dev.ps1 check
'@
}

Initialize-Env

$command = if ($args.Count -gt 0) { $args[0] } else { 'help' }

switch ($command) {
    'fmt'     { Invoke-Fmt }
    'check'   { Test-Check }
    'migrate' { Invoke-Migrate }
    'seed'    { Invoke-Seed }
    'run'     { Invoke-Run }
    'all'     { Invoke-Fmt; Test-Check; Invoke-Migrate }
    default   { Show-Help }
}
