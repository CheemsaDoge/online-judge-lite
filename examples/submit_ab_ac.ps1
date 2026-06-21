$ErrorActionPreference = "Stop"

if (-not $args[0]) {
  throw "Usage: examples/submit_ab_ac.ps1 <problem-id>"
}

$base = if ($env:OJ_BASE_URL) { $env:OJ_BASE_URL } else { "http://localhost:18080" }
$source = @"
#include <bits/stdc++.h>
using namespace std;
int main() {
  long long a, b;
  if (cin >> a >> b) cout << a + b << '\n';
  return 0;
}
"@

Invoke-RestMethod -Method Post "$base/api/submissions" `
  -ContentType "application/json" `
  -Body (@{
    problem_id = $args[0]
    language = "cpp17"
    source_code = $source
  } | ConvertTo-Json)
