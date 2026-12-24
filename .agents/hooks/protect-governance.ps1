# PreToolUse hook: require explicit human confirmation before editing governance or prod-sensitive files.
# Pure ASCII (with \uXXXX escapes for Chinese reason) for Windows PS 5.1 safety.
$ErrorActionPreference = "SilentlyContinue"

function Write-RawAscii([string]$Text) {
  [Console]::Out.Write($Text)
}

try {
  $inStream = [System.IO.StreamReader]::new([Console]::OpenStandardInput(), [System.Text.Encoding]::UTF8)
  $raw = $inStream.ReadToEnd()
  if ([string]::IsNullOrWhiteSpace($raw)) {
    Write-RawAscii '{"decision":"allow"}'
    exit 0
  }

  $payload = $raw | ConvertFrom-Json
  if ($null -eq $payload -or $null -eq $payload.toolCall -or $null -eq $payload.toolCall.args) {
    Write-RawAscii '{"decision":"allow"}'
    exit 0
  }

  $targetPath = [string]$payload.toolCall.args.Path
  if ([string]::IsNullOrWhiteSpace($targetPath)) {
    Write-RawAscii '{"decision":"allow"}'
    exit 0
  }

  $norm = $targetPath.Replace('\', '/').ToLowerInvariant()
  $protected = $false
  $patterns = @(
    '/codeowners$',
    '/agents\.md$',
    '/\.gitlab-ci\.yml$',
    '/\.github/workflows/',
    '/scripts/check-policy\.(ps1|sh)$',
    '/\.agents/hooks\.json$',
    '/\.agents/hooks/',
    '/config\.prod\.yaml$',
    '/docker-compose\.prod\.yml$'
  )

  foreach ($p in $patterns) {
    if ($norm -match $p) {
      $protected = $true
      break
    }
  }

  if ($protected) {
    # Chinese: HITL protection: editing governance/CI/Hooks/prod config requires human confirmation.
    $reason = "\u4eba\u673a\u534f\u540c\u4fdd\u62a4\uff08HITL\uff09\uff1a\u6b63\u5728\u4fee\u6539\u6cbb\u7406\u7ea2\u7ebf/CI/Hooks/\u751f\u4ea7\u914d\u7f6e\u6587\u4ef6\uff0c\u8bf7\u4eba\u5de5\u786e\u8ba4\u53d8\u66f4\u7406\u7531\u540e\u518d\u653e\u884c\u3002"
    Write-RawAscii ('{"decision":"force_ask","reason":"' + $reason + '"}')
    exit 0
  }

  Write-RawAscii '{"decision":"allow"}'
  exit 0
} catch {
  Write-RawAscii '{"decision":"allow"}'
  exit 0
}
