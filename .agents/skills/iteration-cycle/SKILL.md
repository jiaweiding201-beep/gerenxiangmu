---
name: iteration-cycle
description: >-
  Guide one disciplined human-in-the-loop AI iteration cycle on this workspace:
  read session handoff and relevant KB docs, align scope and invariants, implement
  minimal changes with tests, run multi-agent ai-code-review and policy checks,
  record learnings in KB/playbook, and write a compact handoff before /compact.
  Use when starting a new iteration, fixing a debt item, or preparing for /compact.
---

# 无限 AI + 人工迭代闭环（iteration-cycle）

> **目的**：让每一轮迭代都有边界、有验证、有知识沉淀、不随上下文变长而退化失忆。

## 七步闭环

1. **恢复与对齐（Context Load）**：
   - 读取 [session-handoff.md](../../../docs/kb/session-handoff.md) 与 [known-debt.md](../../../docs/kb/known-debt.md)（按需再读对应 KB）。
   - 用 3 句话确认：**本轮唯一目标、不动什么范围、不能破坏哪些不变量（BI/SEC 编号）**。不确定时先问人类，绝不擅自脑补需求。

2. **设计先于编码（Think Before Coding）**：
   - 涉及架构/表结构/安全策略变化时，先列方案权衡与受影响的 `CODEOWNERS` 模块，请人类拍板后再动代码。

3. **小步实现 + 同步测试（Execute）**：
   - 严格遵循分层依赖，附带清晰中文注释（解释“为什么”）。
   - 优先为本次改动补最小回归单元测试，避免越改越脆。

4. **确定性验证（Verify）**：
   - 执行 `go vet ./...`、`go test ./...` 与 `powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-policy.ps1`。

5. **独立多 Agent 审查（AI CR）**：
   - 对 L2/L3 改动激活 `ai-code-review` Skill，走“分片怀疑 → 主 Agent 裁决 → 行级评论”，再交由人类确认。

6. **知识与认知沉淀（Learn & Document）**：
   - 改了契约/Key/债务状态 → 更新 `docs/kb/`；
   - 做了重要取舍 → 新增 `docs/adr/`；
   - 踩了框架/业务/协作认知坑 → 记入 `docs/playbook/`（**重非代码思维，不堆代码复制**）。

7. **压缩交接（≥50% 阈值执行 /compact）**：
   - 更新 `docs/kb/session-handoff.md`（≤ 80 行）。
   - 明确提醒用户输入 `/compact`（或开启新对话从交接卡继续下一轮）。
