#Requires -Version 5.1
<#
.SYNOPSIS
  Build das quatro imagens esperadas pelos manifests (TAG=latest).
#>
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
$tag = if ($env:TAG) { $env:TAG } else { "latest" }

docker build -f deploy/Dockerfile.gateway -t "desafio-api/gateway:$tag" .
docker build -f deploy/Dockerfile.users -t "desafio-api/users:$tag" .
docker build -f deploy/Dockerfile.movies -t "desafio-api/movies:$tag" .
docker build -f deploy/Dockerfile.worker -t "desafio-api/worker:$tag" .
Write-Host "Imagens construídas (tag=$tag)." -ForegroundColor Green
