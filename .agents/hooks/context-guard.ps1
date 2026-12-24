# PreInvocation hook: heuristic >=50% context reminder for /compact & handoff card.
# Note: PreInvocation stdin does not include exact token usage; transcript file size is used
# as a lightweight proxy threshold (default 256 KB soft / 448 KB hard).
# Kept pure ASCII (with JSON \uXXXX escapes for Chinese UI text) for Windows PS 5.1 safety.
$ErrorActionPreference = "SilentlyContinue"

function Write-RawAscii([string]$Text) {
  [Console]::Out.Write($Text)
}

try {
  $inStream = [System.IO.StreamReader]::new([Console]::OpenStandardInput(), [System.Text.Encoding]::UTF8)
  $raw = $inStream.ReadToEnd()
  if ([string]::IsNullOrWhiteSpace($raw)) {
    Write-RawAscii "{}"
    exit 0
  }

  $payload = $raw | ConvertFrom-Json
  if ($null -eq $payload) {
    Write-RawAscii "{}"
    exit 0
  }

  # Gate turn-level reminders to the first model call of the turn to avoid mid-turn spam.
  if ($null -ne $payload.invocationNum -and [int]$payload.invocationNum -ne 0) {
    Write-RawAscii "{}"
    exit 0
  }

  $transcriptPath = [string]$payload.transcriptPath
  if ([string]::IsNullOrWhiteSpace($transcriptPath) -or -not (Test-Path -LiteralPath $transcriptPath)) {
    Write-RawAscii "{}"
    exit 0
  }

  $softBytes = 262144  # ~256 KB heuristic proxy for ~50% context fill
  $hardBytes = 458752  # ~448 KB heuristic proxy for ~75% context fill
  if ($env:AGY_COMPACT_PROXY_BYTES -match '^\d+$') { $softBytes = [int64]$env:AGY_COMPACT_PROXY_BYTES }
  if ($env:AGY_COMPACT_HARD_BYTES -match '^\d+$')  { $hardBytes = [int64]$env:AGY_COMPACT_HARD_BYTES }

  $sizeBytes = (Get-Item -LiteralPath $transcriptPath).Length
  $sizeKB = [Math]::Round($sizeBytes / 1024.0, 1)

  $bucket = "none"
  if ($sizeBytes -ge $hardBytes) {
    $bucket = "b75"
  } elseif ($sizeBytes -ge $softBytes) {
    $bucket = "b50"
  }

  # Per-conversation debounce state in artifactDirectoryPath/scratch/.hook_state.json
  $convId = [string]$payload.conversationId
  if ([string]::IsNullOrWhiteSpace($convId)) { $convId = "default" }

  $artifactDir = [string]$payload.artifactDirectoryPath
  $stateFile = ""
  $stateMap = @{}
  if (-not [string]::IsNullOrWhiteSpace($artifactDir)) {
    $scratchDir = Join-Path $artifactDir "scratch"
    if (-not (Test-Path -LiteralPath $scratchDir)) {
      New-Item -ItemType Directory -Path $scratchDir -Force | Out-Null
    }
    $stateFile = Join-Path $scratchDir ".hook_state.json"
    if (Test-Path -LiteralPath $stateFile) {
      $saved = Get-Content -LiteralPath $stateFile -Raw -Encoding UTF8 | ConvertFrom-Json
      if ($null -ne $saved) {
        foreach ($prop in $saved.PSObject.Properties) {
          $stateMap[$prop.Name] = [string]$prop.Value
        }
      }
    }
  }

  if ($bucket -eq "none") {
    # Clear stale bucket after /compact shrinks the transcript
    if ($stateFile -ne "" -and $stateMap.ContainsKey($convId)) {
      $stateMap.Remove($convId)
      $stateMap | ConvertTo-Json -Compress | Set-Content -LiteralPath $stateFile -Encoding UTF8
    }
    Write-RawAscii "{}"
    exit 0
  }

  if ($stateMap.ContainsKey($convId) -and $stateMap[$convId] -eq $bucket) {
    Write-RawAscii "{}"
    exit 0
  }

  if ($stateFile -ne "") {
    $stateMap[$convId] = $bucket
    $stateMap | ConvertTo-Json -Compress | Set-Content -LiteralPath $stateFile -Encoding UTF8
  }

  $levelLabel = "50%"
  if ($bucket -eq "b75") { $levelLabel = "75%" }

  $sysMsg = "[Context Guard] Transcript heuristic proxy reached ~$levelLabel (${sizeKB} KB). Please update docs/kb/session-handoff.md (goal, changed files, decisions, blockers, next single action) and remind the user to run /compact before starting the next large phase. Do NOT claim you can run /compact yourself."
  # Pure ASCII JSON with \uXXXX escapes renders clean Chinese in UI without PS 5.1 encoding glitches.
  $userMd = "> **\u4e0a\u4e0b\u6587\u5bb9\u91cf\u9884\u8b66\uff08\u542f\u53d1\u5f0f ~" + $levelLabel + "\uff0c\u5f53\u524d\u8f68\u8ff9 " + $sizeKB + " KB\uff09**\n> \u5efa\u8bae\u5728\u672c\u8f6e\u6536\u5c3e\u540e\u5148\u66f4\u65b0 `docs/kb/session-handoff.md` \u4ea4\u63a5\u5361\uff0c\u7136\u540e\u8f93\u5165 `/compact` \u538b\u7f29\u4e0a\u4e0b\u6587\uff0c\u4fdd\u6301\u65e0\u9650\u8fed\u4ee3\u4e0d\u5931\u5fc6\u3002"

  $out = '{"injectSteps":[{"systemMessage":{"systemMessage":' + ($sysMsg | ConvertTo-Json -Compress) + ',"metadata":{"user_markdown":"' + $userMd + '"}}}],"terminationBehavior":""}'
  Write-RawAscii $out
  exit 0
} catch {
  # Fail open on any hook error
  Write-RawAscii "{}"
  exit 0
}
