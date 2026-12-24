#!/usr/bin/env bash
# ==============================================================================
# 香香小厨房 — CI/CD 跨平台确定性策略门禁脚本（Linux / macOS / GitHub Actions / GitLab CI）
# 用法：
#   ./scripts/check-policy.sh [review-comments.json] [diff-base-ref]
# 说明：
#   - 硬红线违规（SEC-02/03/09/10/12、AI CR P0）直接 exit 1 阻断合并；
#   - 治理文件（CODEOWNERS/CI/hooks/AGENTS.md/check-policy）变更打印告警并要求双人 Approve；
#   - 已知债务（DEBT-01~06/11/13）输出 WARN 便于追踪，STRICT=1 时升级为阻断。
# ==============================================================================
set -euo pipefail

REVIEW_JSON="${1:-}"
DIFF_BASE="${2:-}"
STRICT="${STRICT:-0}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

ERRORS=0
WARNINGS=0

err() { echo "[ERR][$1] $2"; ERRORS=$((ERRORS + 1)); }
warn() { echo "[WARN][$1] $2"; WARNINGS=$((WARNINGS + 1)); }

echo "=== Xiangxiang Kitchen Policy Gate (bash) ==="

# 1. SEC-09: 禁止阻塞 Redis KEYS 命令（剥离非 URL 的 // 注释并忽略测试文件）
if grep -rnE '\.Keys\s*\(' internal cmd --include='*.go' --exclude='*_test.go' 2>/dev/null | sed -E 's#(^|[^:])//.*$#\1#' | grep -qE '\.Keys\s*\('; then
  err "SEC-09" "Found blocking Redis KEYS() call; use SCAN cursor instead."
fi

# 2. SEC-03: 禁止硬编码 CORS "*"（剥离非 URL 的 // 行尾注释防止误报）
if grep -rnE 'Access-Control-Allow-Origin.*"\*"' internal cmd --include='*.go' 2>/dev/null | sed -E 's#(^|[^:])//.*$#\1#' | grep -qE 'Access-Control-Allow-Origin.*"\*"'; then
  err "SEC-03" "Found hardcoded Access-Control-Allow-Origin: *."
fi

# 3. SEC-12: 禁止 pprof 绑定公网
if grep -nE 'pprofAddr\s*=\s*"(0\.0\.0\.0|:)[0-9]+"' cmd/api/main.go 2>/dev/null | sed -E 's#(^|[^:])//.*$#\1#' | grep -qE 'pprofAddr\s*='; then
  err "SEC-12" "pprof must listen on 127.0.0.1 loopback only."
fi

# 4. SEC-10: 疑似真实密钥扫描
if grep -rnE '\b(sk-[A-Za-z0-9]{20,}|AKIA[0-9A-Z]{16})\b' internal cmd web 2>/dev/null; then
  err "SEC-10" "Suspected hardcoded API key found."
fi

# 5. SEC-02: 前端严格 CSP 检查（禁内联事件与内联 <script>）
if grep -rnE '\bon(click|error|load|submit|change|input|mouseover)\s*=' web --include='*.html' --include='*.js' 2>/dev/null | grep -vE ':\s*(//|\*|/\*)'; then
  err "SEC-02" "Found inline event handler forbidden by strict CSP."
fi
if grep -rnE '<script([^>]*src=)?[^>]*>' web --include='*.html' 2>/dev/null | grep -v 'src='; then
  err "SEC-02" "Found inline <script> tag forbidden by strict CSP."
fi

# 6. 已知债务 WARN 检查
if grep -nE 'HasPrefix\s*\(\s*origin\s*,\s*"http://localhost"' internal/middleware/cors.go >/dev/null 2>&1; then
  warn "DEBT-03" "cors.go uses weak HasPrefix('http://localhost')."
fi
if grep -q 'ParseWithClaims' internal/pkg/jwt.go && ! grep -qE 'SigningMethodHMAC|WithValidMethods' internal/pkg/jwt.go; then
  warn "DEBT-04" "jwt.go lacks HMAC SigningMethod / WithValidMethods check."
fi
if grep -nE 'u\.rdb\.Incr\s*\(' internal/usecase/auth_usecase.go >/dev/null 2>&1; then
  warn "DEBT-02" "auth_usecase.go uses non-atomic rdb.Incr; prefer Lua script."
fi
if grep -qE '^FROM\s+(golang:alpine|alpine:latest)\b' Dockerfile 2>/dev/null; then
  warn "DEBT-11" "Dockerfile uses floating base image tag."
fi
if [ -f Dockerfile ] && ! grep -qE '^USER\s+' Dockerfile; then
  warn "DEBT-11" "Dockerfile runs as root (no USER directive)."
fi

# 7. AI CR JSON P0 硬阻断检查
if [ -n "$REVIEW_JSON" ]; then
  if [ ! -f "$REVIEW_JSON" ]; then
    err "CR-GATE" "Review JSON not found: $REVIEW_JSON"
  else
    P0_COUNT=$(python3 - "$REVIEW_JSON" <<'PY'
import json, sys
data = json.load(open(sys.argv[1], encoding="utf-8"))
hits = [c for c in data.get("comments", []) if c.get("severity") == "P0" and c.get("verdict", "ACCEPTED") == "ACCEPTED"]
for c in hits:
    print(f"  - {c.get('id')} {c.get('file')}:{c.get('line')} {c.get('title')}", file=sys.stderr)
print(len(hits))
PY
)
    echo "AI CR Gate: accepted P0 blockers = $P0_COUNT"
    if [ "$P0_COUNT" -gt 0 ]; then
      err "CR-P0" "$P0_COUNT blocking P0 comment(s) found in $REVIEW_JSON."
    fi
  fi
fi

# 8. 治理红线文件变更告警（Human-in-the-Loop）
if [ -n "$DIFF_BASE" ] && [ -d .git ]; then
  GOV_HITS=$(git diff --name-only "${DIFF_BASE}...HEAD" | grep -E '^(CODEOWNERS|AGENTS\.md|\.gitlab-ci\.yml|\.github/workflows/|\.agents/hooks\.json|scripts/check-policy\.)' || true)
  if [ -n "$GOV_HITS" ]; then
    echo ""
    echo "[GOVERNANCE CHANGE ALERT] Protected harness/CI files changed:"
    echo "$GOV_HITS" | sed 's/^/  - /'
    if [ "${GOVERNANCE_APPROVED:-false}" != "true" ]; then
      warn "GOV-HITL" "Governance files modified; requires @tech-lead + @owner-security dual approval."
    fi
  fi
fi

echo ""
echo "Summary: $ERRORS error(s), $WARNINGS warning(s)."
if [ "$ERRORS" -gt 0 ]; then
  exit 1
fi
if [ "$STRICT" = "1" ] && [ "$WARNINGS" -gt 0 ]; then
  echo "STRICT=1 enabled: failing due to warnings."
  exit 1
fi
echo "PASS"
