# 模块 Owner 与评审升级规范（Module Owners）

> 本文件与根目录 [CODEOWNERS](../../CODEOWNERS) 一一对应，说明**谁对哪块代码的业务后果负责**。

## 1. 角色矩阵

| Owner 角色 | 占位 Handle | 负责路径 | 重点把关什么（非代码维度） |
| --- | --- | --- | --- |
| **安全负责人** | `@owner-security` | `internal/middleware/`, `internal/pkg/{jwt,password,validator}.go`, `auth_usecase`, `upload_controller`, `internal/config/`, `web/` (CSP 联动), `.agents/` | 是否有越权/注入/弱校验/密钥泄露/防爆破退化/规则被 AI 静默放宽 |
| **后端业务负责人** | `@owner-backend` | `internal/entity/`, `dto/`, `repository/`, `order_usecase`, `dish_usecase`, `constant/`, `provider/` | 业务不变量 BI-01~BI-10、事务边界、兼容性、平滑迁移、Redis Key 规范 |
| **AI 工程负责人** | `@owner-ai` | `internal/ai/`, `ai_usecase`, `ai_controller` | 成本护栏（配额/缓存）、厂商解耦、Prompt 注入防御、幻觉清洗、Human-in-the-loop |
| **前端体验负责人** | `@owner-frontend` | `web/` | Apple HIG 视觉一致性、移动端断点、零内联 CSP 合规、交互容错 |
| **基础设施负责人** | `@owner-infra` | `cmd/`, `internal/server/`, `Dockerfile`, `docker-compose*.yml`, `config*.yaml`, `.github/`, `.gitlab-ci.yml`, `scripts/` | 优雅停机顺序、端口最小暴露、资源限额、CI/CD 门禁可靠性 |
| **总负责人（Tech Lead）** | `@tech-lead` | 全仓兜底 + 所有高危域 + `AGENTS.md` / `CODEOWNERS` / `docs/kb/` / `docs/adr/` | 跨域架构取舍、权衡“修 vs 暂缓债务”、最终 Approve 合并 |

## 2. 评审等级与合并条件（Human-in-the-Loop）

| 变更级别 | 触发条件 | 最低人工审批要求 | AI CR 门禁 |
| --- | --- | --- | --- |
| **L1 常规** | 仅改文档、注释、样式微调、无风险单测 | 1 名对应模块 Owner | 允许 P2/P3 提示，无 P0 阻断 |
| **L2 功能** | 新增/修改接口、Usecase、Repository、AI Prompt、前端交互 | 对应模块 Owner Approve | 必须跑 `ai-code-review` + CI 策略检查，P0=0 且 P1 已修复或 Owner 书面接受风险 |
| **L3 高危** | 改鉴权/加密/CSP/上传/订单事务/数据库表结构/Dockerfile/CODEOWNERS/CI 门禁/`.agents/` | **模块 Owner + `@owner-security`（或 `@tech-lead`）双人 Approve** | 必须跑全量测试 + `check-policy` + 多 Agent 分片 CR + 所有 Review 线程已人工 Resolve |

## 3. 遇到 AI CR 误报或分歧怎么办？

1. 模块 Owner **不要**直接关掉整条规则或删门禁；
2. 在该评论线程回复理由，标记 `[false-positive]` 或 `[accepted-risk: 原因 + 复查时间]`；
3. 若同类误报出现 ≥ 2 次，提一个小 MR 更新 `.agents/skills/ai-code-review/references/scoring-rubric.md` 或 `docs/kb/`，让 AI 越评越准。
