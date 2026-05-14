#Requires -Version 5.1
# Gera hostbr-seguranca.exe + HostBR-Seguranca-Instalar.exe e um ZIP para distribuição (duplo clique no instalador).
$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
$dist = Join-Path $root "dist"
New-Item -ItemType Directory -Force -Path $dist | Out-Null

Push-Location $root
try {
    go build -trimpath -ldflags="-s -w" -o (Join-Path $dist "hostbr-seguranca.exe") .
    go build -trimpath -ldflags="-s -w -H windowsgui" -o (Join-Path $dist "HostBR-Seguranca-Instalar.exe") ./cmd/hostbr-instalador
}
finally {
    Pop-Location
}

$zip = Join-Path $dist "HostBR-Seguranca-Windows.zip"
if (Test-Path -LiteralPath $zip) { Remove-Item -LiteralPath $zip -Force }
Compress-Archive -Path @(
    (Join-Path $dist "hostbr-seguranca.exe"),
    (Join-Path $dist "HostBR-Seguranca-Instalar.exe")
) -DestinationPath $zip -Force

Write-Host "Pronto:"
Write-Host "  " (Join-Path $dist "HostBR-Seguranca-Windows.zip")
Write-Host "O usuario extrai o ZIP e da duplo clique em HostBR-Seguranca-Instalar.exe (nao precisa de PowerShell)."
