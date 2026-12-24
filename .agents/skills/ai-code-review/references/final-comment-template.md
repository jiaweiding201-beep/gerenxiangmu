# 主 Agent 终审报告与 MR 行级评论模板

主 Agent 复核完所有分片的怀疑文档后，产出两份文件放在 `.reviews/<run-id>/`。

## 1. 终审报告（`review-report.md`）

```markdown
# AI Code Review 终审报告（<run-id>）

- **审查模式**：`diff`（基线 `<base>` → `HEAD`）或 `full`（全量基线审计）
- **参与分片**：`shard-security`, `shard-core-tx`, ...
- **综合得分**：`XX / 100`
- **门禁结论**：`BLOCK` / `PASS_WITH_WARNINGS` / `PASS`
- **人工审批要求**：`<L1 / L2 / L3，列出对应 CODEOWNERS 角色>`

## 一、五维度评分卡

| 维度 | 权重 | 得分 | 关键失分点 |
| --- | --- | --- | --- |
| 安全与权限 | 30% | XX / 30 | ... |
| 并发与数据一致性 | 25% | XX / 25 | ... |
| 业务不变量 | 20% | XX / 20 | ... |
| 架构与依赖边界 | 15% | XX / 15 | ... |
| 可维护性与测试 | 10% | XX / 10 | ... |

## 二、采纳 / 降级（输出为行级评论）

| ID | 最终严重度 | 裁决 | 位置 | 标题 | 规则/债务 | 对应 Owner | 复核依据 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CR-01 | P0 | ACCEPTED | `path:L42` | ... | `SEC-05` | `@owner-security` | 已读源码核验确认无外层拦截 |

## 三、驳回清单（审计防幻觉）

| 来源 ID | 原怀疑内容 | 驳回理由 |
| --- | --- | --- |
| `shard-core-tx-03` | ... | 主 Agent 核实 `router.go:L74` 已有上游守卫，属误报 |

## 四、给模块 Owner 的人工评审清单（Human-in-the-Loop）
- [ ] 是否核实所有 `P0` 已修复且重跑 CI 通过？
- [ ] 是否确认业务不变量 `BI-01~BI-10` 未被隐式改变？
- [ ] 若存在 `P1` 暂缓项，是否已书面接受风险并登记 `docs/kb/known-debt.md`？
- [ ] 是否有误报需要沉淀到 `scoring-rubric.md`？
```

## 2. 行级 MR/PR 评论结构（`review-comments.json`）

该结构直接被 `scripts/check-policy.*`（检查 `P0` 阻断）和 `scripts/post_review_comments.py`（挂载到代码行下方）消费：

```json
{
  "run_id": "20261224-183000",
  "mode": "diff",
  "score": 82,
  "verdict": "PASS_WITH_WARNINGS",
  "summary": "共接收 14 条分片怀疑，主 Agent 核验采纳 6 条（P0: 0, P1: 2, P2: 3, P3: 1），降级 2 条，驳回 6 条。",
  "comments": [
    {
      "id": "CR-01",
      "file": "internal/middleware/cors.go",
      "line": 48,
      "side": "RIGHT",
      "severity": "P1",
      "verdict": "ACCEPTED",
      "dimension": "安全与权限",
      "rule_id": "SEC-03 / DEBT-03",
      "owner_role": "@owner-security",
      "title": "localhost 前缀匹配可被 evil 子域绕过",
      "body": "`strings.HasPrefix(origin, \"http://localhost\")` 会误放行 `http://localhost.evil.com`。建议用 `url.Parse` 解析 `Scheme` 与 `Hostname()` 做精确等值校验。",
      "suggestion": "改为解析 hostname 后校验 `host == \"localhost\" || host == \"127.0.0.1\"`。",
      "evidence_verified": true
    }
  ]
}
```
