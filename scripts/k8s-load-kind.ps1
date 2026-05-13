#Requires -Version 5.1
<#
.SYNOPSIS
  Carrega as imagens no kind (após scripts\k8s-build.ps1).
  Uso: .\k8s-load-kind.ps1 [-ClusterName desafio]
#>
param([string]$ClusterName = "desafio")
$ErrorActionPreference = "Stop"
$tag = if ($env:TAG) { $env:TAG } else { "latest" }

kind load docker-image "desafio-api/gateway:$tag" "desafio-api/users:$tag" "desafio-api/movies:$tag" "desafio-api/worker:$tag" --name $ClusterName
