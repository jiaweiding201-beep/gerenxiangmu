<#
.SYNOPSIS
  Deterministic policy violation gate for Xiangxiang Kitchen (Windows PowerShell 5.1+ compatible).
  Checks security/architecture redlines, known-debt regressions, AI CR P0 blockers,
  and governance-file changes (Human-in-the-Loop).

.EXAMPLE
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-policy.ps1
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-policy.ps1 -ReviewJson .reviews\latest\review-comments.json -DiffBase origin/main
#>
param(
  [string]$ReviewJson = "",
  [string]$DiffBase = "",
  [switch]$Strict,
  [switch]$RunGoChecks
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$Errors = New-Object System.Collections.Generic.List[string]
$Warnings = New-Object System.Collections.Generic.List[string]

function Add-Err([string]$Rule, [string]$Msg) {
  $script:Errors.Add("[ERR][$Rule] $Msg")
}

function Add-Warn([string]$Rule, [string]$Msg) {
  $script:Warnings.Add("[WARN][$Rule] $Msg")
}

function Get-RelPath([string]$FullPath) {
  return $FullPath.Substring($RepoRoot.Length).TrimStart('\', '/').Replace('\', '/')
}

Write-Host "=== Xiangxiang Kitchen Policy Gate ===" -ForegroundColor Cyan
Write-Host "RepoRoot: $RepoRoot"

# 1. Collect source files
$GoFiles = @()
if (Test-Path (Join-Path $RepoRoot "internal")) {
  $GoFiles += Get-ChildItem -Path (Join-Path $RepoRoot "internal") -Recurse -Filter "*.go" -File
}
if (Test-Path (Join-Path $RepoRoot "cmd")) {
  $GoFiles += Get-ChildItem -Path (Join-Path $RepoRoot "cmd") -Recurse -Filter "*.go" -File
}

$WebFiles = @()
if (Test-Path (Join-Path $RepoRoot "web")) {
  $WebFiles += Get-ChildItem -Path (Join-Path $RepoRoot "web") -Recurse -File |
    Where-Object { $_.Extension -in @(".html", ".js") }
}

# 2. Hard security/architecture redlines in Go code
foreach ($f in $GoFiles) {
  $rel = Get-RelPath $f.FullName
  $lines = Get-Content -Path $f.FullName -Encoding UTF8
  for ($i = 0; $i -lt $lines.Count; $i++) {
    $line = $lines[$i]
    $trim = $line.TrimStart()
    if ($trim.StartsWith("//") -or $trim.StartsWith("/*") -or $trim.StartsWith("*")) {
      continue
    }
    $ln = $i + 1
    $codeOnly = ($line -replace '(?<!:)//.*$', '')

    # SEC-09: forbid blocking Redis KEYS command
    if ($codeOnly -match '\.Keys\s*\(' -and $rel -notmatch '_test\.go$') {
      Add-Err "SEC-09" "${rel}:${ln} uses blocking Redis KEYS(); replace with SCAN cursor."
    }

    # SEC-03: forbid hardcoded wildcard Access-Control-Allow-Origin
    if ($codeOnly -match 'Access-Control-Allow-Origin.*"\*"') {
      Add-Err "SEC-03" "${rel}:${ln} sets wildcard Access-Control-Allow-Origin: *."
    }

    # SEC-12: forbid pprof listening on all interfaces
    if ($rel -eq "cmd/api/main.go" -and $codeOnly -match 'pprofAddr\s*=\s*"(0\.0\.0\.0|:)\d+"') {
      Add-Err "SEC-12" "${rel}:${ln} exposes pprof beyond loopback (must bind 127.0.0.1)."
    }

    # SEC-10: detect likely leaked real API keys
    if ($codeOnly -match '\b(sk-[A-Za-z0-9]{20,}|AKIA[0-9A-Z]{16})\b') {
      Add-Err "SEC-10" "${rel}:${ln} contains a suspected hardcoded API key."
    }

    # DEBT-03 (Warning): weak localhost prefix match in CORS
    if ($rel -eq "internal/middleware/cors.go" -and $codeOnly -match 'HasPrefix\s*\(\s*origin\s*,\s*"http://localhost"') {
      Add-Warn "DEBT-03" "${rel}:${ln} uses HasPrefix('http://localhost'); parse URL and compare exact hostname."
    }

    # DEBT-02 (Warning): non-atomic Redis Incr in auth_usecase
    if ($rel -eq "internal/usecase/auth_usecase.go" -and $codeOnly -match 'u\.rdb\.Incr\s*\(') {
      Add-Warn "DEBT-02" "${rel}:${ln} uses non-atomic rdb.Incr; prefer Redis Lua script with EXPIRE."
    }
  }
}

# 3. Cross-line check for DEBT-04 (jwt.ParseWithClaims without HMAC method check)
$jwtFile = Join-Path $RepoRoot "internal/pkg/jwt.go"
if (Test-Path $jwtFile) {
  $jwtText = Get-Content -Path $jwtFile -Raw -Encoding UTF8
  if ($jwtText -match 'ParseWithClaims' -and $jwtText -notmatch 'SigningMethodHMAC|WithValidMethods') {
    Add-Warn "DEBT-04" "internal/pkg/jwt.go ParseToken lacks HMAC SigningMethod / WithValidMethods check."
  }
}

# 4. Cross-line check for DEBT-05 (ai_usecase writes file before quota check)
$aiUsecaseFile = Join-Path $RepoRoot "internal/usecase/ai_usecase.go"
if (Test-Path $aiUsecaseFile) {
  $aiText = Get-Content -Path $aiUsecaseFile -Raw -Encoding UTF8
  $writeIdx = $aiText.IndexOf("os.WriteFile(")
  $quotaIdx = $aiText.IndexOf("u.consumeDailyQuota(")
  if ($writeIdx -ge 0 -and $quotaIdx -ge 0 -and $writeIdx -lt $quotaIdx) {
    Add-Warn "DEBT-05" "internal/usecase/ai_usecase.go writes image to disk before checking daily AI quota."
  }
}

# 5. Cross-file check for DEBT-01 (DTO dish name max length vs entity varchar)
$dtoFile = Join-Path $RepoRoot "internal/dto/dish_dto.go"
$entityFile = Join-Path $RepoRoot "internal/entity/dish.go"
if ((Test-Path $dtoFile) -and (Test-Path $entityFile)) {
  $dtoText = Get-Content -Path $dtoFile -Raw -Encoding UTF8
  $entityText = Get-Content -Path $entityFile -Raw -Encoding UTF8
  $dtoMax = 0
  $dbMax = 0
  if ($dtoText -match 'Name\s+string\s+`json:"name"\s+binding:"[^"]*max=(\d+)') {
    $dtoMax = [int]$Matches[1]
  }
  if ($entityText -match 'Name\s+string\s+`gorm:"[^"]*varchar\((\d+)\)') {
    $dbMax = [int]$Matches[1]
  }
  if ($dtoMax -gt 0 -and $dbMax -gt 0 -and $dtoMax -gt $dbMax) {
    Add-Warn "DEBT-01" "dish_dto.go Name max=$dtoMax exceeds entity/dish.go varchar($dbMax)."
  }
}

# 6. Web CSP checks (SEC-02 hard redlines, DEBT-13 warning)
foreach ($f in $WebFiles) {
  $rel = Get-RelPath $f.FullName
  $lines = Get-Content -Path $f.FullName -Encoding UTF8
  for ($i = 0; $i -lt $lines.Count; $i++) {
    $line = $lines[$i]
    $trim = $line.TrimStart()
    if ($trim.StartsWith("//") -or $trim.StartsWith("/*") -or $trim.StartsWith("*")) {
      continue
    }
    $ln = $i + 1

    # Inline event handlers (e.g. onclick=, onerror=, onload=)
    if ($line -match '\bon(click|error|load|submit|change|input|mouseover)\s*=') {
      Add-Err "SEC-02" "${rel}:${ln} contains inline event handler forbidden by strict CSP."
    }

    # Inline <script> tag without src=
    if ($f.Extension -eq ".html" -and $line -match '<script(?![^>]*\bsrc=)[^>]*>') {
      Add-Err "SEC-02" "${rel}:${ln} contains inline <script> tag forbidden by strict CSP."
    }

    # Suspected hardcoded API key in web assets
    if ($line -match '\b(sk-[A-Za-z0-9]{20,}|AKIA[0-9A-Z]{16})\b') {
      Add-Err "SEC-10" "${rel}:${ln} contains a suspected hardcoded API key in frontend."
    }

    # DEBT-13: inline style attribute inside JS template
    if ($f.Extension -eq ".js" -and $line -match 'style="[^"]+"') {
      Add-Warn "DEBT-13" "${rel}:${ln} uses inline style attribute (blocks tightening CSP style-src)."
    }
  }
}

# 7. Config & Dockerfile checks (DEBT-06, DEBT-11)
$dockerfile = Join-Path $RepoRoot "Dockerfile"
if (Test-Path $dockerfile) {
  $dfText = Get-Content -Path $dockerfile -Raw -Encoding UTF8
  if ($dfText -match '(?m)^FROM\s+(golang:alpine|alpine:latest)\b') {
    Add-Warn "DEBT-11" "Dockerfile uses unpinned floating base image tag (golang:alpine / alpine:latest)."
  }
  if ($dfText -notmatch '(?m)^USER\s+') {
    Add-Warn "DEBT-11" "Dockerfile does not specify a non-root USER."
  }
}

foreach ($cfgName in @("config.yaml", "config.prod.yaml")) {
  $cfgPath = Join-Path $RepoRoot $cfgName
  if (Test-Path $cfgPath) {
    $cfgText = Get-Content -Path $cfgPath -Raw -Encoding UTF8
    if ($cfgText -match '(?m)^\s*(password|jwt_secret):\s*"[^"$]{6,}"') {
      Add-Warn "DEBT-06" "$cfgName contains plaintext password/jwt_secret; inject via env vars before pushing to Git."
    }
  }
}

# 8. Optional AI CR review-comments.json P0 gate
if ($ReviewJson -ne "") {
  $reviewPath = $ReviewJson
  if (-not [System.IO.Path]::IsPathRooted($reviewPath)) {
    $reviewPath = Join-Path $RepoRoot $reviewPath
  }
  if (-not (Test-Path $reviewPath)) {
    Add-Err "CR-GATE" "ReviewJson file not found: $ReviewJson"
  } else {
    $reviewObj = Get-Content -Path $reviewPath -Raw -Encoding UTF8 | ConvertFrom-Json
    $p0Count = 0
    foreach ($c in $reviewObj.comments) {
      if ($c.severity -eq "P0" -and ($c.verdict -eq "ACCEPTED" -or [string]::IsNullOrEmpty($c.verdict))) {
        $p0Count++
        Add-Err "CR-P0" "$($c.id) at $($c.file):$($c.line) - $($c.title)"
      }
    }
    Write-Host "AI CR Gate inspected: $ReviewJson (accepted P0 blockers: $p0Count)"
  }
}

# 9. Optional Git diff governance-file detection (CI / HITL)
if ($DiffBase -ne "" -and (Test-Path (Join-Path $RepoRoot ".git"))) {
  $changedFiles = git -C $RepoRoot diff --name-only "$DiffBase...HEAD" 2>$null
  $govRegex = '^(CODEOWNERS|AGENTS\.md|\.gitlab-ci\.yml|\.github/workflows/|\.agents/hooks\.json|scripts/check-policy\.)'
  $govHits = @($changedFiles | Where-Object { $_ -match $govRegex })
  if ($govHits.Count -gt 0) {
    Write-Host ""
    Write-Host "[GOVERNANCE CHANGE ALERT] Protected harness/CI files modified:" -ForegroundColor Yellow
    foreach ($g in $govHits) {
      Write-Host "  - $g" -ForegroundColor Yellow
    }
    if ($env:GOVERNANCE_APPROVED -ne "true") {
      Add-Warn "GOV-HITL" "Governance files modified ($($govHits -join ', ')); requires @tech-lead + @owner-security dual approval."
    }
  }
}

# 10. Optional Go vet & test
if ($RunGoChecks) {
  Write-Host "`nRunning go vet and go test..." -ForegroundColor Cyan
  Push-Location $RepoRoot
  try {
    & go vet ./...
    if ($LASTEXITCODE -ne 0) { Add-Err "GO-VET" "go vet ./... failed." }
    & go test ./...
    if ($LASTEXITCODE -ne 0) { Add-Err "GO-TEST" "go test ./... failed." }
  } finally {
    Pop-Location
  }
}

# Summary output
Write-Host ""
if ($Warnings.Count -gt 0) {
  Write-Host "Warnings ($($Warnings.Count)):" -ForegroundColor Yellow
  foreach ($w in $Warnings) { Write-Host "  $w" -ForegroundColor Yellow }
}
if ($Errors.Count -gt 0) {
  Write-Host "Errors ($($Errors.Count)):" -ForegroundColor Red
  foreach ($e in $Errors) { Write-Host "  $e" -ForegroundColor Red }
  exit 1
}

if ($Strict -and $Warnings.Count -gt 0) {
  Write-Host "Strict mode enabled: failing due to warnings." -ForegroundColor Red
  exit 1
}

Write-Host "PASS: 0 policy errors ($($Warnings.Count) warning(s))." -ForegroundColor Green
exit 0
