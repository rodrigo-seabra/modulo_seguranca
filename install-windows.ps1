#Requires -Version 5.1
<#
.SYNOPSIS
  Instala o agente HostBR Segurança no perfil do usuário e registra inicialização no logon.

.DESCRIPTION
  Para usuarios finais sem terminal, prefira o pacote ZIP gerado por release-windows.ps1:
  duplo clique em HostBR-Seguranca-Instalar.exe (com hostbr-seguranca.exe na mesma pasta).

.PARAMETER BinaryPath
  Caminho absoluto para hostbr-seguranca.exe. Se omitido, usa .\hostbr-seguranca.exe ao lado deste script.

.NOTAS DE DESINSTALAÇÃO
  1) Remover a tarefa agendada:
     schtasks /Delete /TN "HostBR-Seguranca-Agent" /F
  2) Encerrar o processo hostbr-seguranca.exe se estiver em execução.
  3) Opcional: apagar a pasta de instalação e dados:
     Remove-Item -Recurse -Force "$env:LOCALAPPDATA\HostBR\seguranca"
     (Isso remove também as chaves Ed25519 em ed25519_private.key — o próximo login gerará novo par.)
#>
param(
    [string]$BinaryPath = ""
)

$ErrorActionPreference = "Stop"

$taskName = "HostBR-Seguranca-Agent"
$installDir = Join-Path $env:LOCALAPPDATA "HostBR\seguranca"
$exeName = "hostbr-seguranca.exe"
$destExe = Join-Path $installDir $exeName

if ([string]::IsNullOrWhiteSpace($BinaryPath)) {
    $BinaryPath = Join-Path $PSScriptRoot $exeName
}

if (-not (Test-Path -LiteralPath $BinaryPath)) {
    Write-Error "Binário não encontrado: $BinaryPath`nCompile com: go build -o hostbr-seguranca.exe ."
}

New-Item -ItemType Directory -Force -Path $installDir | Out-Null
Copy-Item -LiteralPath $BinaryPath -Destination $destExe -Force

$tr = "`"$destExe`""
$schOut = schtasks /Create /TN $taskName /TR $tr /SC ONLOGON /RL LIMITED /F 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Error "schtasks falhou (código $LASTEXITCODE): $schOut"
}

Write-Host "Instalado em: $destExe"
Write-Host "Tarefa agendada: $taskName (ONLOGON)"
Write-Host "Para testar agora: Start-Process -FilePath `"$destExe`""
