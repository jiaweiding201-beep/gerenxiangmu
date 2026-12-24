---
name: ai-code-review
description: >-
  Run a multi-agent sharded AI code review against the workspace or a git diff.
  Dispatches parallel read-only subagents to inspect assigned code shards using
  the weighted scoring rubric, collects structured suspicion documents, acts as
  the judge agent to verify evidence and score findings, produces line-level
  MR/PR comments with severities, and hands off cleanly to CI policy checks and
  human module-owner approval. Use when the user asks for AI CR, code review,
  MR/PR review, security/architecture audit, or pre-merge review.
---

# 多 Agent 分片 AI Code Review（ai-code-review）

> **核心理念**：不要让“刚写完代码的同一个脑子”自审自批。通过**分片并发只读子 Agent → 怀疑深度输入文档 → 主 Agent 复核打分裁决 → 精确行级评论 → CI/CD 门禁 → 模块 Owner 评审 → 负责人 Approve**，在速度与质量之间做到可审计的 Human-in-the-Loop。

## 必读参考文档（按需读取）

- 评分体系与权重：[scoring-rubric.md](./references/scoring-rubric.md)
- 子 Agent 怀疑文档模板：[suspicion-doc-template.md](./references/suspicion-doc-template.md)
- 主 Agent 裁决与 MR 行级评论模板：[final-comment-template.md](./references/final-comment-template.md)
- CI 门禁与 Human-in-the-Loop 全流程：[hitl-mr-workflow.md](./references/hitl-mr-workflow.md)
- 评论发布脚本（支持 `--dry-run`）：[post_review_comments.py](./scripts/post_review_comments.py)

---

## 执行步骤

### Step 1：界定审查范围与创建运行目录

1. 确定本次是 **MR/Diff 增量审查**（优先 `git diff --name-only <base>...HEAD`）还是 **全量基线审查**（仓库无 `.git` 或用户要求全面扫描时）。
2. 生成运行 ID：`YYYYMMDD-HHMMSS`，输出目录为 `.reviews/<run-id>/`（子目录 `shards/`）。
3. 读取 `docs/kb/INDEX.md` 定位本次范围涉及的知识库文档；**只读取相关部分**，避免把整仓塞进主上下文。

### Step 2：按风险域划分代码分片（Shards）

按独立职责切分 3–6 个互不重叠的分片（增量审查时只派命中有改动文件的分片）：

| 分片名 | 典型路径 | 必须携带的 KB 参考 |
| --- | --- | --- |
| `shard-security` | `internal/middleware/`, `internal/pkg/{jwt,password,validator}.go`, `internal/usecase/auth_usecase.go`, `internal/controller/upload_controller.go`, `internal/config/` | `docs/kb/security-baseline.md` |
| `shard-core-tx` | `internal/entity/`, `internal/dto/`, `internal/repository/`, `internal/usecase/{order,dish}_usecase.go`, `internal/controller/{order,dish}_controller.go`, `internal/constant/`, `internal/provider/` | `docs/kb/business-invariants.md`, `docs/kb/architecture.md` |
| `shard-ai` | `internal/ai/`, `internal/usecase/ai_usecase.go`, `internal/controller/ai_controller.go` | `docs/kb/business-invariants.md` (BI-08/09), `docs/kb/security-baseline.md` (SEC-11) |
| `shard-web` | `web/index.html`, `web/css/style.css`, `web/js/app.js` | `docs/kb/security-baseline.md` (SEC-01/02), `docs/V8-Apple极简风前端重构.md` |
| `shard-infra` | `cmd/`, `internal/server/`, `Dockerfile`, `docker-compose*.yml`, `config*.yaml`, `.github/`, `.gitlab-ci.yml`, `scripts/`, `CODEOWNERS`, `AGENTS.md` | `docs/kb/architecture.md`, `docs/kb/security-baseline.md` (SEC-10/12) |

### Step 3：并行派发只读子 Agent（收集怀疑输入文档）

使用 `invoke_subagent`（`TypeName: "research"`，只读沙箱，互不干扰）**在同一个回合并行派发**所有命中的分片。每个子 Agent 的 Prompt 必须包含：
1. 本分片的精确文件列表（**禁止越片闲逛**）；
2. 必须对照的 KB 文档路径与 `docs/kb/known-debt.md`（若命中已知债，标明是否恶化/未修/已修）；
3. `references/scoring-rubric.md` 的核心维度与怀疑深度 1–5 定义；
4. 严格要求按 `references/suspicion-doc-template.md` 输出**怀疑深度输入文档**，并且每条怀疑必须附带**真实文件路径 + 精确行号 + 原文短引用 + 触发场景**；没有证据禁止脑补；
5. **因为 `research` 子 Agent 为只读，由子 Agent 在回复中完整返回 Markdown 怀疑文档**。

等待全部子 Agent 返回后，**由主 Agent 原样落盘**到 `.reviews/<run-id>/shards/<shard>.md`，保留审计轨迹。

### Step 4：主 Agent 担任裁判（复核、去伪存真、打分）

主 Agent **绝不能直接照搬子 Agent 报告**！必须逐条执行裁决：

1. **源码真实性复核**：对每一条怀疑项，亲自 `read_file` 打开对应行号核验代码与上下文（防止子 Agent 漏看上游校验或看错行）。
2. **去重与跨片关联**：合并不同分片指向同一根因的重复发现；识别跨片矛盾（例如 DTO `max=100` vs Entity `varchar(50)` 这类跨文件错配）。
3. **三态裁决**：
   - `ACCEPTED`：证据确凿、触发路径成立 → 保留并定级 `P0/P1/P2/P3`；
   - `DOWNGRADED`：风险存在但影响被高估或有前置缓解 → 降级并写明理由；
   - `REJECTED`：误报 / 已有保护 / 纯主观风格偏好 → 驳回并记录依据（便于后续调优评分标准）。
4. **计算综合评分**：严格按 [scoring-rubric.md](./references/scoring-rubric.md) 汇总五大维度得分与阻断结论（`PASS` / `PASS_WITH_WARNINGS` / `BLOCK`）。

### Step 5：生成 MR 行级评论与审核报告

按照 [final-comment-template.md](./references/final-comment-template.md) 产出两个文件：
1. `.reviews/<run-id>/review-report.md`：人类可读总报告（评分卡、阻断项、采纳/降级/驳回台账、模块 Owner 分配清单、HITL 下一步操作）。
2. `.reviews/<run-id>/review-comments.json`：机器可读行级评论数组（可直接交给 `post_review_comments.py` 挂到 GitHub PR / GitLab MR 代码行下方附近，并供 CI 读取判断 `P0` 阻断）。

### Step 6：执行确定性门禁并发布评论（Human-in-the-Loop 收口）

1. 先跑确定性策略脚本与测试（AI 判断 + 确定性工具双保险）：
   - Windows：`powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-policy.ps1 -ReviewJson .reviews\<run-id>\review-comments.json`
   - Linux/CI：`./scripts/check-policy.sh .reviews/<run-id>/review-comments.json`
   - `go vet ./...` 与 `go test ./...`
2. 预览（默认 `--dry-run`）待发布评论：
   `python .agents/skills/ai-code-review/scripts/post_review_comments.py --platform github --input .reviews/<run-id>/review-comments.json --dry-run`
3. 推送分支触发 CI/CD → 由有权限的流水线把评论发到 MR/PR 代码行下 → **由 `CODEOWNERS` 对应的模块 Owner 人工逐条评审并 Resolve 线程 → 负责人 Approve 才允许合并**。

> **红线提醒**：本 Skill 永远不输出“已自动批准合并”或代替人做出最终放行决策。
