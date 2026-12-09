# ROOTSHIFT judge demo (Windows PowerShell).
#
# Rehearsal needs the pinned Linux Gno toolchain, so on Windows this script:
#   1. builds rootshift.exe and smoke-tests it natively, then
#   2. delegates the full pinned-runtime demo to WSL2 (bash scripts/judge-demo.sh)
#      when WSL is available, else prints the exact manual steps and fails clearly.
#
# Usage:  .\scripts\judge-demo.ps1
$ErrorActionPreference = "Continue"
$repo = Split-Path -Parent $PSScriptRoot
Set-Location $repo
$fail = $false

Write-Host "=== Prerequisites (Windows) ==="
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error "Go toolchain not found. Install Go matching go.mod (see docs/INSTALLATION.md)."
    exit 1
}
go version

Write-Host "`n=== Build ROOTSHIFT ==="
New-Item -ItemType Directory -Force .rootshift\judge-demo | Out-Null
go build -o .rootshift\judge-demo\rootshift.exe ./cmd/rootshift
if ($LASTEXITCODE -ne 0) { Write-Error "build failed"; exit 1 }
& .\.rootshift\judge-demo\rootshift.exe --version
if ($LASTEXITCODE -ne 0) { $fail = $true }

Write-Host "`n=== Delegate full demo to WSL2 ==="
$wsl = Get-Command wsl.exe -ErrorAction SilentlyContinue
if ($null -eq $wsl) {
    Write-Host "WSL2 not found. The pinned-Gno rehearsal demo runs on Linux:"
    Write-Host "  wsl bash scripts/judge-demo.sh"
    Write-Host "or on any Linux/macOS shell:  bash scripts/judge-demo.sh"
    Write-Host "(Prerequisites: bash scripts/bootstrap-gno.sh + a Gno v1.8.0-rc.1 source checkout as GNOROOT.)"
    exit 1
}
# Translate e.g. D:\ROOTSHIFT -> /mnt/d/ROOTSHIFT
$drive = $repo.Substring(0,1).ToLower()
$rest = $repo.Substring(2).Replace('\','/')
$linuxRepo = "/mnt/$drive$rest"
Write-Host "Running in WSL: bash scripts/judge-demo.sh (repo: $linuxRepo)"
$wslCmd = 'export GNOROOT=${GNOROOT:-$HOME/gno-src} GNODEV_BIN=${GNODEV_BIN:-$HOME/.local/bin/gnodev} GNOKEY_BIN=${GNOKEY_BIN:-$HOME/.local/bin/gnokey}; cd ' + $linuxRepo + ' && bash scripts/judge-demo.sh'
wsl.exe bash -lc $wslCmd
if ($LASTEXITCODE -ne 0) { $fail = $true }

if ($fail) { Write-Host "`nJUDGE DEMO (Windows): FAILED"; exit 1 }
Write-Host "`nJUDGE DEMO (Windows): PASS"
