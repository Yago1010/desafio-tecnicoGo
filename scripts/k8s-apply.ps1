#Requires -Version 5.1
<#
.SYNOPSIS
  kubectl apply na ordem dos manifests (cluster real).
#>
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$k8s = Join-Path $root "deploy\k8s"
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
  kubectl apply -f (Join-Path $k8s $f)
}
Write-Host "`nAguardando deployments (timeout 180s)..." -ForegroundColor Cyan
kubectl rollout status -n desafio-api deployment/mysql --timeout=180s 2>$null
kubectl rollout status -n desafio-api deployment/users --timeout=180s
kubectl rollout status -n desafio-api deployment/movies --timeout=180s
kubectl rollout status -n desafio-api deployment/gateway --timeout=180s
Write-Host "`nPods:" -ForegroundColor Cyan
kubectl get pods -n desafio-api
Write-Host "`nPort-forward (outro terminal): kubectl port-forward -n desafio-api svc/gateway 8080:8080" -ForegroundColor Yellow
