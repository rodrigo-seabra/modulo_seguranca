#Requires -Version 5.1
# Cross-compile Linux amd64 a partir do Windows e gera o mesmo tarball que release-linux.sh.
$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
$dist = Join-Path $root "dist"
$stage = Join-Path $dist "linux-bundle"
if (Test-Path -LiteralPath $stage) { Remove-Item -Recurse -Force $stage }
New-Item -ItemType Directory -Force -Path $stage | Out-Null

$env:GOOS = "linux"
$env:GOARCH = "amd64"
try {
    Push-Location $root
    go build -trimpath -ldflags="-s -w" -o (Join-Path $stage "hostbr-seguranca") .
}
finally {
    Pop-Location
    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
}

Copy-Item (Join-Path $root "install\linux\hostbr-seguranca.service") $stage
Copy-Item (Join-Path $root "install\linux\install.sh") $stage

$out = Join-Path $dist "HostBR-Seguranca-linux-amd64.tar.gz"
if (Test-Path -LiteralPath $out) { Remove-Item -LiteralPath $out -Force }
tar -czf $out -C $stage .
Remove-Item -Recurse -Force $stage

Write-Host "Pronto: $out"
Write-Host "Na VPS Ubuntu: scp o .tar.gz, tar -xzf ..., cd na pasta extraída, sudo bash install.sh"
