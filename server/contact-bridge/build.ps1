$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
$ver = "dev"
$verFile = Join-Path (Split-Path (Split-Path $PSScriptRoot -Parent) -Parent) "VERSION"
if (Test-Path $verFile) {
  $ver = (Get-Content $verFile -Raw).Trim()
}
go mod tidy
go build -ldflags "-X main.Version=$ver" -o ppc-contact.exe .
Write-Host "built ./ppc-contact.exe ($ver)"
.\ppc-contact.exe -version
