# 香香小厨房 — 知识库总索引（KB INDEX）

> **定位**：这是给人类与 AI Agent 共用的**唯一可信事实源（Single Source of Truth）**。  
> **用法**：不要一次性把所有文档塞进上下文！根据任务类型，按下方索引**按需读取**对应章节，避免上下文膨胀导致“注意力稀释”。

---

## 一、核心规则知识库（`docs/kb/`）

| 文档 | 内容概要 | 何时必读 |
| --- | --- | --- |
| [architecture.md](./architecture.md) | 目录职责、分层依赖方向、Redis Key 命名空间、端口拓扑、启动流程 | 首次接手、新增模块、改路由/缓存/容器时 |
| [business-invariants.md](./business-invariants.md) | 绝对不可破坏的 10 条业务不变量（定价/状态机/权限/配料/AI 人机协同） | 改 `usecase`、`repository`、`entity`、`dto`、前端表单时 |
| [security-baseline.md](./security-baseline.md) | V4/V6 安全纵深防线基线（CSP/CORS/MagicBytes/SSRF/JWT/Lua/防爆破/密钥） | 改中间件、鉴权、上传、外链、配置或做 CR 时 |
| [known-debt.md](./known-debt.md) | 经源码核验的真实已知技术债与行号清单（供无限迭代与 AI CR 核对） | 规划迭代 Backlog、做 Code Review、评估风险时 |
| [module-owners.md](./module-owners.md) | 模块边界、Owner 职责、变更等级与评审升级规则（与 `CODEOWNERS` 对齐） | 提 MR/PR、分派 AI CR 分片、触发人工评审时 |
| [session-handoff.md](./session-handoff.md) | 跨轮 `/compact` 状态交接卡（动态更新） | 上下文 ≥50% 压缩前、新开会话恢复迭代时 |

---

## 二、架构决策记录（`docs/adr/`）

| ADR | 标题 | 状态 |
| --- | --- | --- |
| [0001-harness-and-ai-review-architecture.md](../adr/0001-harness-and-ai-review-architecture.md) | 引入 Harness 知识库、多 Agent 分片 AI CR 与 Human-in-the-Loop 门禁 | Accepted |

---

## 三、历史版本演进专项文档（`docs/V2–V8`）

| 版本 | 文档 | 核心主题 |
| --- | --- | --- |
| V2 | [V2-真实订单与事务闭环.md](../V2-真实订单与事务闭环.md) | 主从表、`Omit("Items")` 事务、价格快照、状态机 |
| V3 | [V3-Redis缓存点赞与排行榜.md](../V3-Redis缓存点赞与排行榜.md) | Cache-Aside、随机 TTL、Set 点赞、ZSet 排行 |
| V4 | [V4-安全鉴权与Lua限流.md](../V4-安全鉴权与Lua限流.md) | JWT+Redis 双校验、真退出/互踢、Lua 固定窗口限流 |
| V5 | [V5-生产工程化与Docker部署.md](../V5-生产工程化与Docker部署.md) | 优雅停机、连接池、`127.0.0.1:6061` pprof、多阶段构建 |
| V6 | [V6-安全加固与并发防线.md](../V6-安全加固与并发防线.md) | CSP、白名单 CORS、Magic Bytes、防爆破、IDOR、Lua 点赞、乐观锁、`SCAN` |
| V7 | [V7-AI视觉识菜与配料引擎.md](../V7-AI视觉识菜与配料引擎.md) | `VisionProvider` 抽象、SHA-256 缓存、Lua 日配额、冰箱食材反查 |
| V8 | [V8-Apple极简风前端重构.md](../V8-Apple极简风前端重构.md) | Apple HIG Tokens、零内联事件委托、AI 光晕扫描微交互 |

---

## 四、AI 开发操作教学区（`docs/playbook/`，非代码思维沉淀）

| 章节 | 主题 |
| --- | --- |
| [00-为什么AI开发需要Harness与知识库.md](../playbook/00-为什么AI开发需要Harness与知识库.md) | 框架意识：Prompt / Context / Harness 三层认知与 AI 三大天性缺陷 |
| [01-业务意识与不变量-教AI懂业务比写代码更重要.md](../playbook/01-业务意识与不变量-教AI懂业务比写代码更重要.md) | 业务意识：用香香小厨房真实案例讲清如何定义不变量与反问清单 |
| [02-多Agent协同评审与HITL治理实战.md](../playbook/02-多Agent协同评审与HITL治理实战.md) | 多 Agent 分片评审、怀疑文档、主 Agent 裁判、CI 门禁与负责人 Approve 闭环 |
| [03-无限迭代节奏与上下文管理心法.md](../playbook/03-无限迭代节奏与上下文管理心法.md) | 上下文腐烂原理、50% 阈值 `/compact`、交接卡与无限迭代操作 SOP |
| [04-给本项目的补充建议与下一步路线图.md](../playbook/04-给本项目的补充建议与下一步路线图.md) | 对当前工作区的 8 条额外工程建议与建议迭代顺序 |

---

## 五、知识库维护铁律（防止知识库腐烂）

1. **只写事实与决策，不抄整段代码**：源码会变，知识库保留“职责、边界、不变量、Key 格式、为什么这么选”。
2. **代码变更联动 KB**：只要改了 Redis Key、接口契约、安全策略、端口拓扑或修复了已知债，**同一个 MR** 必须同步更新对应 KB 文档。
3. **冲突裁决顺序**：`实际运行源码 & 自动化测试` > `business-invariants.md / security-baseline.md` > `ADR` > `历史 V2–V8 文档`。发现文档与代码漂移时，先核实真相，再修文档或修代码，绝不盲信过期文档。
