$ErrorActionPreference = "Stop"

$base = if ($env:OJ_BASE_URL) { $env:OJ_BASE_URL } else { "http://localhost:8080" }
$token = if ($env:ADMIN_TOKEN) { $env:ADMIN_TOKEN } else { "dev-admin-token" }

$problem = Invoke-RestMethod -Method Post "$base/api/admin/problems" `
  -Headers @{ "X-Admin-Token" = $token } `
  -ContentType "application/json" `
  -Body (@{
    title = "A + B Problem"
    slug = "a-plus-b"
    description = "Read two integers and print their sum."
    time_limit_ms = 1000
    memory_limit_kb = 262144
  } | ConvertTo-Json)

Invoke-RestMethod -Method Post "$base/api/admin/problems/$($problem.id)/cases" `
  -Headers @{ "X-Admin-Token" = $token } `
  -ContentType "application/json" `
  -Body (@{ input = "1 2`n"; expected_output = "3`n"; is_sample = $true } | ConvertTo-Json) | Out-Null

Invoke-RestMethod -Method Post "$base/api/admin/problems/$($problem.id)/cases" `
  -Headers @{ "X-Admin-Token" = $token } `
  -ContentType "application/json" `
  -Body (@{ input = "100 233`n"; expected_output = "333`n"; is_sample = $false } | ConvertTo-Json) | Out-Null

$problem

