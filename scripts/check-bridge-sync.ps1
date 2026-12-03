<#
.SYNOPSIS
  Prüft Unterschiede zwischen tannbru-contact und PPCWeb ppc-contact (nur lesen).

.DESCRIPTION
  Erzeugt eine Diff-/Checklisten-Ausgabe. Ändert keine Dateien.
  Nach dem Lauf: Ergebnis dem Nutzer vorlegen; erst nach Rücksprache portieren.
  Siehe docs/BRIDGE_SYNC.md

.PARAMETER TannbruRoot
  Pfad zum lokalen tannbru-Repo (Default: Nebenordner unter Meine Ablage).
#>
param(
  [string]$TannbruRoot = ""
)

$ErrorActionPreference = "Stop"
$PpcRoot = Split-Path $PSScriptRoot -Parent
if (-not $TannbruRoot) {
  # PPCWeb liegt unter …\Meine Ablage\PPCNeu.2026\PPCWeb → tannbru unter …\Meine Ablage\tannbru
  $meineAblage = Split-Path (Split-Path $PpcRoot -Parent) -Parent
  $TannbruRoot = Join-Path $meineAblage "tannbru"
}

$ppcMain = Join-Path $PpcRoot "server\contact-bridge\main.go"
$tanMain = Join-Path $TannbruRoot "contact\main.go"
$ppcMod = Join-Path $PpcRoot "server\contact-bridge\go.mod"
$tanMod = Join-Path $TannbruRoot "contact\go.mod"
$ppcCfg = Join-Path $PpcRoot "server\contact-bridge\config.example.yaml"
$tanCfg = Join-Path $TannbruRoot "contact\config.example.yaml"

Write-Host "=== Bridge Sync Check (read-only) ===" -ForegroundColor Cyan
Write-Host "PPCWeb : $PpcRoot"
Write-Host "tannbru: $TannbruRoot"
Write-Host ""

function Require-File([string]$path) {
  if (-not (Test-Path $path)) {
    throw "Datei fehlt: $path"
  }
}

Require-File $ppcMain
Require-File $tanMain
Require-File $ppcMod
Require-File $tanMod

$sharedMarkers = @(
  "proxyproto.Listener",
  "trust_real_ip",
  "TrustRealIP",
  "newAltchaChallenge",
  "Expires:",
  "func originOK",
  "func clientIP",
  "func validateFields",
  "func refill",
  "ConnContext",
  "ctxProxyClient",
  "singleIPHeader",
  "/version"
)

Write-Host "-- Shared markers in both mains --" -ForegroundColor Yellow
foreach ($m in $sharedMarkers) {
  $inPpc = Select-String -Path $ppcMain -Pattern ([regex]::Escape($m)) -Quiet
  $inTan = Select-String -Path $tanMain -Pattern ([regex]::Escape($m)) -Quiet
  $status = if ($inPpc -and $inTan) { "OK both" }
    elseif ($inTan -and -not $inPpc) { "MISSING in ppc-contact" }
    elseif ($inPpc -and -not $inTan) { "only in ppc-contact" }
    else { "missing both" }
  $color = if ($status -eq "OK both") { "Green" } elseif ($status -like "MISSING*") { "Red" } else { "DarkYellow" }
  Write-Host ("  [{0}] {1}" -f $status, $m) -ForegroundColor $color
}

Write-Host ""
Write-Host "-- go.mod require lines --" -ForegroundColor Yellow
Write-Host "tannbru:"
Get-Content $tanMod | Where-Object { $_ -match "^\s+(github.com|gopkg.in)" }
Write-Host "ppc-contact:"
Get-Content $ppcMod | Where-Object { $_ -match "^\s+(github.com|gopkg.in)" }

Write-Host ""
Write-Host "-- Versions --" -ForegroundColor Yellow
$ppcVer = (Get-Content (Join-Path $PpcRoot "VERSION") -Raw).Trim()
$tanVer = if (Test-Path (Join-Path $TannbruRoot "VERSION")) {
  (Get-Content (Join-Path $TannbruRoot "VERSION") -Raw).Trim()
} else { "?" }
Write-Host "  PPCWeb VERSION : $ppcVer"
Write-Host "  tannbru VERSION: $tanVer"

if (Test-Path (Join-Path $TannbruRoot "CHANGELOG.md")) {
  Write-Host ""
  Write-Host "-- tannbru CHANGELOG (latest section head) --" -ForegroundColor Yellow
  Get-Content (Join-Path $TannbruRoot "CHANGELOG.md") -TotalCount 35
}

Write-Host ""
Write-Host "-- Diff stats (git diff --no-index if available) --" -ForegroundColor Yellow
Push-Location $PpcRoot
$prevEap = $ErrorActionPreference
$ErrorActionPreference = "Continue"
try {
  # Exit-Code 1 bei Diff ist normal; CRLF-Warnungen ignorieren
  git --no-pager diff --no-index --stat -- "$tanMain" "$ppcMain" 2>$null | Out-Host
  if (Test-Path $tanCfg) {
    git --no-pager diff --no-index --stat -- "$tanCfg" "$ppcCfg" 2>$null | Out-Host
  }
} finally {
  $ErrorActionPreference = $prevEap
  Pop-Location
}

Write-Host ""
Write-Host "Nächster Schritt: Ergebnis dem Nutzer vorlegen. Keine automatische Übernahme." -ForegroundColor Cyan
Write-Host "Doku: docs/BRIDGE_SYNC.md"
exit 0
