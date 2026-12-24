---
description: 香香小厨房（V1–V8）AI Engineering Harness 总规则：架构边界、业务不变量、安全基线、上下文 50% 压缩交接与 Human-in-the-Loop 治理。
---

# 香香小厨房 — AI 开发 Harness 总规则（AGENTS.md）

本文件是仓库级常驻规则入口，采用**渐进式披露**：只保留必须随时生效的铁律与路由指针。涉及具体模块时，**先按需读取对应 `docs/kb/` 文档，再动手改代码**。

## 1. 项目快照

- **栈与分层**：Go 1.27 + Gin + GORM + MySQL 8 + Redis 7 + 原生 HTML/CSS/JS（V8 Apple HIG，零构建依赖）。
- **版本基线**：V1 基础闭环 → V2 订单事务快照 → V3 Redis 缓存/Set 点赞/ZSet 排行 → V4 JWT+Redis 双校验与 Lua 限流 → V5 优雅停机/连接池/pprof/Docker 多阶段 → V6 纵深安全加固 → V7 多模态视觉识菜与配料反查 → V8 极简风前端与零内联 CSP 合规。
- **端口拓扑**：本地开发 `8081`（MySQL 宿主机映射 `3307->3306`，Redis `6379`）；生产容器 `8080`（MySQL/Redis 仅内网）；`pprof` 仅绑定 `127.0.0.1:6061`。
- **模块名**：`gerenxiangmu`。

## 2. 渐进式知识库路由（改代码前按需先读）

| 你要处理的任务 | 必读知识库文档 |
| --- | --- |
| 了解目录、分层、Redis Key、端口拓扑 | [architecture.md](./docs/kb/architecture.md) |
| 改订单、菜品、点赞、排行榜、AI 回填 | [business-invariants.md](./docs/kb/business-invariants.md) |
| 改鉴权、限流、上传、URL、CORS、CSP、配置密钥 | [security-baseline.md](./docs/kb/security-baseline.md) |
| 接手修 bug / 评估重构优先级 | [known-debt.md](./docs/kb/known-debt.md) |
| 确定模块归属与 Reviewer | [module-owners.md](./docs/kb/module-owners.md) |
| 恢复中断会话 / 压缩前交接 | [session-handoff.md](./docs/kb/session-handoff.md) |
| 查阅历史版本设计与权衡（V2–V8） | [docs/kb/INDEX.md](./docs/kb/INDEX.md) |
| 理解 Harness / 框架意识 / 业务意识 / HITL | [docs/playbook/00-为什么AI开发需要Harness与知识库.md](./docs/playbook/00-为什么AI开发需要Harness与知识库.md) |

## 3. 架构与依赖方向铁律

1. 严格单向依赖：`controller` → `usecase` → `repository` / `ai` / `pkg`；`controller` 禁止直接写 SQL、直接操作 Redis 或绕过 `usecase` 编排业务。
2. 跨层数据结构：HTTP 入参/出参放 `internal/dto`；GORM 实体放 `internal/entity`；全局状态码与 Context Key 放 `internal/constant`。
3. 严禁把具体大模型厂商 SDK 硬编码进 `usecase`；一切视觉模型能力走 `internal/ai.VisionProvider` 接口。
4. 严禁修改 `internal/provider` 种子默认菜的 `is_default=true` 语义或破坏平滑迁移兼容。

## 4. 不可破坏的业务与安全红线

- **权威定价**：订单单价与总价永远由后端查 MySQL 计算并写入快照，严禁信任前端金额。
- **单向状态机**：订单仅允许 `pending -> completed | cancelled`，必须走数据库条件更新乐观锁（`WHERE id=? AND user_id=? AND status='pending'`）。
- **权限与隐私**：系统默认招牌菜不可改删；私房菜改删/点赞必须校验归属；排行榜绝不曝光他人私房菜。
- **CSP 与前端安全**：`web/` 严禁新增内联 `<script>`、`onclick=`、`onerror=`、`onload=`；动态 HTML 必须经 `escapeHtml` + `safeImageUrl`。
- **Redis 铁律**：严禁使用阻塞命令 `KEYS`（统一用 `SCAN`）；“判断+写入+设TTL”或“状态翻转+排行联动”必须放进 Lua 原子脚本。
- **文件与 URL 安全**：上传必须走 `MaxBytesReader` + `LimitReader` + `DetectAndValidateImage`（Magic Bytes）+ `crypto/rand` 文件名；图片 URL 必须过 `pkg.IsSafeImageURL`。
- **密钥零入库**：禁止把真实 API Key、生产密码、JWT 密钥硬编码进源码或新提交配置，统一走环境变量覆写。
- **AI 人机协同**：AI 识菜结果必须先回填表单供用户确认微调，再由用户主动保存落库，禁止无确认自动写入业务表。

## 5. 上下文容量 ≥ 50% 压缩与无限迭代协议

由于平台限制，`/compact` 是用户侧斜杠命令，Agent 不能自行执行，且 Hook 仅能基于对话轨迹体积做启发式估算。必须严格执行以下双保险流程：

1. **何时触发**：当 `.agents/hooks/context-guard.ps1` 提示已达 50% 代理阈值，或完成一个完整大阶段（如一个 V 版本功能/一轮完整 CR），或感觉对话已明显冗长时。
2. **先交接再压缩（禁止直接失忆压缩）**：
   - 将当前状态更新写入 [session-handoff.md](./docs/kb/session-handoff.md)（含：当前目标、已改动文件、关键决策、验证结果、未解决阻塞/风险、下一轮唯一最小行动）。
   - 若本轮产生了新架构/业务决定，沉淀到 `docs/kb/` 或 `docs/adr/`。
   - 若本轮踩了认知坑或提炼出非代码经验，追加到 `docs/playbook/`。
3. **提醒用户执行**：明确输出一行提醒——建议用户现在输入 `/compact` 压缩上下文（或新开会话并直接让新会话读取 `docs/kb/session-handoff.md` 继续迭代）。

## 6. AI 代码审查与 Human-in-the-Loop（HITL）治理

1. **禁止自审自批**：改完代码后，重要变更必须激活 `ai-code-review` Skill，派多个隔离上下文的子 Agent 分片只读审查，由主 Agent 复核打分输出行级评论建议。
2. **AI 无合并权**：AI 只能产出怀疑文档、复核报告与评论建议，**绝不能**自行跳过测试、禁用检查脚本、自行 approve MR/PR 或修改分支保护策略。
3. **治理文件受保护**：修改 `CODEOWNERS`、`.github/workflows/*`、`.gitlab-ci.yml`、`scripts/check-policy.*`、`.agents/hooks.json`、`config.prod.yaml`、`docker-compose.prod.yml` 前必须向人类明确说明理由并等待确认。
4. **最终裁决在人**：推上分支后由 CI/CD 跑违规门禁 → 对应 `CODEOWNERS` 模块 Owner 人工评审 → 负责人（Tech Lead）点击 Approve 才允许合并。

## 7. 改动前后的最小验证清单

1. 保持与现有仓库一致的**清晰中文注释风格**（解释“为什么这样做”，不只复述代码字面意思）。
2. Go 改动后至少执行：`go test ./...` 与 `go vet ./...`。
3. 提交/提测前执行策略门禁：`powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-policy.ps1`（Linux/CI 用 `./scripts/check-policy.sh`）。
4. 若修改了业务逻辑或修复了已知问题，同步更新 [known-debt.md](./docs/kb/known-debt.md) 对应条目状态。
