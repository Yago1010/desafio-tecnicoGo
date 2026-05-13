#Requires -Version 5.1
<#
.SYNOPSIS
  Valida manifests com kubectl apply --dry-run=client (precisa de kubeconfig apontando para um API server real).
  Se o cluster não estiver acessível, o script avisa e sai sem erro fatal.
#>
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$k8s = Join-Path $root "deploy\k8s"

try {
  kubectl cluster-info *> $null
  if ($LASTEXITCODE -ne 0) { throw "cluster" }
} catch {
  Write-Warning @"
Kubernetes nao respondeu a 'kubectl cluster-info'.
Ajuste o kubeconfig (Docker Desktop Kubernetes, minikube ou kind). O servidor da API nao deve ser http://localhost:8080 (conflita com o gateway HTTP).

Depois: scripts\k8s-dryrun.ps1 ou scripts\k8s-apply.ps1
"@
  exit 0
}

$order = @(
  "namespace.yaml",
  "secret-mysql.yaml",
  "configmap-env.yaml",
  "mysql.yaml",
  "rabbitmq.yaml",
  "dynamodb-local.yaml",
  "users.yaml",
  "movies.yaml",
  "worker.yaml",
  "gateway.yaml"
)
foreach ($f in $order) {
  $p = Join-Path $k8s $f
  Write-Host "dry-run: $f" -ForegroundColor Cyan
  kubectl apply --dry-run=client --validate=false -f $p
}

Write-Host "OK (dry-run client)" -ForegroundColor Green
