#Requires -Version 5.1
<#
.SYNOPSIS
  Sobe o Compose, aguarda o gateway e valida /healthz e /docs (Plano: teste local).
  Pré-requisito: Docker Desktop em execução.
#>
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

Write-Host "=== docker compose up --build -d ===" -ForegroundColor Cyan
docker compose -f deploy/docker-compose.yml up --build -d

$base = "http://localhost:8080"
$deadline = (Get-Date).AddMinutes(3)
do {
  try {
    $r = Invoke-WebRequest -Uri "$base/healthz" -UseBasicParsing -TimeoutSec 5
    if ($r.StatusCode -eq 200) { break }
  } catch { }
  if ((Get-Date) -gt $deadline) {
    throw "Gateway não respondeu em $base/healthz dentro do tempo. Verifique: docker compose logs gateway"
  }
  Start-Sleep -Seconds 2
} while ($true)

Write-Host "OK healthz: $($r.StatusCode)" -ForegroundColor Green

foreach ($path in @("/openapi.yaml", "/docs")) {
  $u = "$base$path"
  $x = Invoke-WebRequest -Uri $u -UseBasicParsing -TimeoutSec 15 -MaximumRedirection 5
  if ($x.StatusCode -lt 200 -or $x.StatusCode -ge 400) {
    throw "Falha ao acessar $u status $($x.StatusCode)"
  }
  Write-Host "OK $path : $($x.StatusCode)" -ForegroundColor Green
}

Write-Host "`nStack pronto. Swagger UI: $base/docs" -ForegroundColor Cyan
