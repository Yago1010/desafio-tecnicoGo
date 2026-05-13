#Requires -Version 5.1
<#
.SYNOPSIS
  Fluxo mínimo: register -> login -> GET /v1/movies (requer gateway em $BaseUrl).
#>
param(
  [string]$BaseUrl = "http://localhost:8080",
  [string]$Email = "e2e@test.local",
  [string]$Password = "SenhaSegura123"
)
$ErrorActionPreference = "Stop"
$h = @{ "Content-Type" = "application/json" }

Write-Host "POST /v1/users" -ForegroundColor Cyan
Invoke-RestMethod -Method POST -Uri "$BaseUrl/v1/users" -Headers $h -Body (@{ email = $Email; password = $Password } | ConvertTo-Json) | Out-Host

Write-Host "POST /v1/auth/login" -ForegroundColor Cyan
$login = Invoke-RestMethod -Method POST -Uri "$BaseUrl/v1/auth/login" -Headers $h -Body (@{ email = $Email; password = $Password } | ConvertTo-Json)
$token = $login.access_token
if (-not $token) { throw "login sem access_token" }

$auth = @{ "Content-Type" = "application/json"; "Authorization" = "Bearer $token" }
Write-Host "GET /v1/movies?page_size=3" -ForegroundColor Cyan
Invoke-RestMethod -Uri "$BaseUrl/v1/movies?page_size=3" -Headers $auth | ConvertTo-Json -Depth 6 | Write-Host

Write-Host "E2E OK" -ForegroundColor Green
