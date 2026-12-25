<#
.SYNOPSIS
  RS — Zero-to-100 Build, Install, Run & Uninstall Helper for Windows 10/11 (WSL2)
.DESCRIPTION
  RS uses Linux kernel primitives (/proc, os.Root, systemd, Unix sockets) and runs officially inside WSL2.
  Run in PowerShell:
    powershell -ExecutionPolicy Bypass -File .\scripts\setup-windows-wsl.ps1
    powershell -ExecutionPolicy Bypass -File .\scripts\setup-windows-wsl.ps1 -WithAI -Model qwen3.5-0.8b
    powershell -ExecutionPolicy Bypass -File .\scripts\setup-windows-wsl.ps1 -Uninstall
    powershell -ExecutionPolicy Bypass -File .\scripts\setup-windows-wsl.ps1 -Uninstall -PurgeData
    powershell -ExecutionPolicy Bypass -File .\scripts\setup-windows-wsl.ps1 -StopOnly
#>
param(
  [string]$Distro = "Ubuntu-24.04",
  [switch]$WithAI,
  [string]$Model = "qwen3.5-0.8b",
  [switch]$SkipTests,
  [switch]$StopOnly,
  [switch]$Uninstall,
  [switch]$PurgeData
)

$ErrorActionPreference = "Stop"

function Write-Step([string]$msg) {
  Write-Host "`n==> $msg" -ForegroundColor Cyan
}

if (-not (Get-Command wsl.exe -ErrorAction SilentlyContinue)) {
  Write-Error "WSL is not available on this Windows system. Enable Virtual Machine Platform & run: wsl --install -d $Distro"
  exit 1
}

if ($StopOnly) {
  Write-Step "Stopping running RS & llama-server processes inside $Distro"
  wsl -d $Distro -- bash -lc 'pkill -f "rs (gui|serve)" 2>/dev/null || true; pkill -f "llama-server" 2>/dev/null || true; echo "RS processes stopped."'
  exit 0
}

if ($Uninstall) {
  Write-Step "Uninstalling RS inside $Distro"
  $flag = ""
  if ($PurgeData) { $flag = "--purge-data" }
  wsl -d $Distro -- bash -lc "if [ -f ~/rs-assistant/scripts/uninstall.sh ]; then bash ~/rs-assistant/scripts/uninstall.sh $flag; else rm -f ~/.local/bin/rs ~/.local/share/rs/bin/llama-server; if [ '$flag' = '--purge-data' ]; then rm -rf ~/.config/rs ~/.local/share/rs; fi; fi"
  Write-Host "`nDone! (To remove the entire WSL distro too: wsl --unregister $Distro)" -ForegroundColor Yellow
  exit 0
}

Write-Step "Checking WSL2 distribution: $Distro"
$distros = (wsl --list --quiet 2>$null | Out-String)
if ($distros -notmatch [regex]::Escape($Distro)) {
  Write-Host "$Distro is not installed yet. Installing via wsl --install -d $Distro ..." -ForegroundColor Yellow
  wsl --install -d $Distro
  Write-Host "`nAfter Ubuntu finishes installing (reboot if Windows asks), re-run this script to compile and install RS." -ForegroundColor Green
  exit 0
}

$argsList = @()
if ($WithAI) { $argsList += "--with-ai"; $argsList += "--model"; $argsList += $Model }
if ($SkipTests) { $argsList += "--skip-tests" }
$argsStr = ($argsList -join " ")

Write-Step "Running zero-to-100 Ubuntu build & install inside $Distro"
$setupCmd = "curl -fsSL https://raw.githubusercontent.com/poryarastegar813-boop/rs-assistant/main/scripts/setup-ubuntu.sh | bash -s -- $argsStr"
wsl -d $Distro -- bash -lc "$setupCmd"

Write-Step "RS is ready inside Windows WSL2!"
Write-Host @"
  Start GUI (open printed http://127.0.0.1:<PORT>/?token=... URL in Windows browser):
    wsl -d $Distro -- bash -lc "export PATH=`$HOME/.local/bin:`$PATH; rs gui --no-open"

  Start Interactive CLI Chat:
    wsl -d $Distro -- bash -lc "export PATH=`$HOME/.local/bin:`$PATH; rs chat"

  Run Security Audit:
    wsl -d $Distro -- bash -lc "export PATH=`$HOME/.local/bin:`$PATH; rs security-audit"

  Stop RS without uninstalling:
    powershell -ExecutionPolicy Bypass -File .\scripts\setup-windows-wsl.ps1 -StopOnly

  Uninstall RS (keep data/models):
    powershell -ExecutionPolicy Bypass -File .\scripts\setup-windows-wsl.ps1 -Uninstall

  Uninstall RS completely (purge data/models):
    powershell -ExecutionPolicy Bypass -File .\scripts\setup-windows-wsl.ps1 -Uninstall -PurgeData
"@ -ForegroundColor Green
