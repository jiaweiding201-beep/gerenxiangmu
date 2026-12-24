# CI/CD 违规门禁 + 模块 Owner 评审 + 负责人 Approve 全流程

> **核心问题**：AI 写完代码并生成审查评论后，**怎么把它变成一条真正拦得住违规修改、又强调 Human-in-the-Loop 的工程流水线？**

```mermaid
flowchart TB
    Dev["1. 开发者 + AI 在特性分支迭代"] --> CR["2. 本地运行 ai-code-review Skill (多 Agent 分片 -> 主 Agent 裁判)"]
    CR --> Push["3. 推送分支并创建 MR / PR (附 review-report.md 与 review-comments.json)"]
    Push --> CI1["4a. CI: 确定性验证 (go vet / go test / go build)"]
    Push --> CI2["4b. CI: 违规修改门禁 (check-policy.sh: 红线静态扫描 + 治理文件变更检测 + AI CR P0 阻断)"]
    Push --> Bot["4c. CI: 评论发布器 (post_review_comments.py 把严重度评论贴在对应代码行下)"]
    CI1 & CI2 --> Gate{"全部必检 Status Check 通过?"}
    Gate -->|"否 (Exit != 0)"| Fix["硬阻断: 返回分支修复并重推"]
    Fix --> CR
    Gate -->|"是"| Owner["5. 模块 Owner 人工评审 (CODEOWNERS 自动指派)"]
    Owner -->|"发现问题 / 要求修改"| Fix
    Owner -->|"确认无误并 Resolve 全部线程"| Lead["6. 负责人 Tech Lead 最终 Approve"]
    Lead --> Merge["7. 合并入 main (开启 Branch Protection 禁止直推与 AI 自批)"]
    Merge --> KB["8. 经验回流 (更新 known-debt.md / ADR / playbook)"]
```

## 一、CI/CD 到底该怎么判断“有没有违规修改”？

不要只靠大模型“看感觉”，而是把判断拆成 **三道硬门禁**：

1. **确定性工程校验**：`go vet ./...`、`go test ./...`、`go build ./...` —— 语法、类型、已知单测失败立即红灯。
2. **策略红线静态检查**（本仓 `scripts/check-policy.ps1` / `scripts/check-policy.sh`）：
   - 禁区扫描：禁止新增 `rdb.Keys(`、禁止 `Access-Control-Allow-Origin` 写成 `*`、禁止 `web/` 新增内联 `onclick=`/`onerror=`/`onload=` 或 `<script>` 无 `src`、禁止硬编码典型 `sk-...` 密钥。
   - **治理文件防静默篡改检测**（在 MR/PR CI 中比对 `git diff`）：如果改动触及 `CODEOWNERS`、`.github/workflows/*`、`.gitlab-ci.yml`、`scripts/check-policy.*`、`.agents/hooks.json`、`AGENTS.md`，CI 会显式输出 **GOVERNANCE CHANGE ALERT** 并要求提交说明包含授权依据，同时触发 `CODEOWNERS` 双签。
   - **AI CR 严重度门禁**：若传入了 `review-comments.json`，存在任意 `severity == "P0"` 且 `verdict == "ACCEPTED"` 时，脚本直接 `exit 1` 硬阻断流水线！
3. **规则变更保护（防“球员改裁判规则”）**：
   - AI 或普通开发者**不得**通过同一个 MR 放宽检查脚本来让自己通过测试；必须由 `@tech-lead` + `@owner-security` 双人 Approve。

## 二、怎么把评论贴到代码行下面或附近？

本仓已提供 [.agents/skills/ai-code-review/scripts/post_review_comments.py](../scripts/post_review_comments.py)：
- **GitHub**：调用 `POST /repos/{owner}/{repo}/pulls/{pr}/reviews`，把 `review-comments.json` 中的每条评论以 `path` + `line` + `side: "RIGHT"` 批量挂载为行级 Review Comment（不在 diff hunk 内的行自动兜底降级到 Review 顶部总评列表，防止 API 422 报错！）。
- **GitLab**：调用 `POST /projects/{id}/merge_requests/{mr}/discussions`，附带 `position`（`base_sha`, `start_sha`, `head_sha`, `new_path`, `new_line`）挂到精确代码行下方；同样支持失败自动回退为 MR 普通 Note。
- **默认安全策略**：脚本默认建议带 `--dry-run` 演练；在 CI 中仅通过 **最小权限临时 Token**（`pull-requests: write`，绝对不给合并权或 `admin` 权）发布评论。

## 三、必须在平台侧打开的“人机共治”开关（光写 YAML 不够！）

### GitHub（Settings → Branches → Branch protection rules → `main`）
- [x] Require a pull request before merging
- [x] Require approvals（至少 1 人；高危仓设 2 人）
- [x] **Require review from Code Owners**（读取本仓 `CODEOWNERS` 自动找对应模块负责人）
- [x] Dismiss stale pull request approvals when new commits are pushed（**关键！** 改了代码必须重新人工审批）
- [x] Require status checks to pass before merging（勾选 `ai-harness-ci`）
- [x] Require conversation resolution before merging（所有评论线程必须 Resolve）
- [x] Do not allow bypassing the above settings（防止绕过）

### GitLab（Settings → Merge requests）
- [x] Pipelines must succeed
- [x] All threads must be resolved
- [x] Merge request approvals → **Require approval from code owners**
- [x] Reset approvals when new commits are pushed

> **为什么强调“AI 评论绝不等于 Approve”？**
> 因为最终承担线上事故、数据泄露与客户损失责任的是**人**，不是 AI。AI 的职责是扩大审查视野、把隐患摆上桌面；人的职责是理解业务取舍、识破 AI 误报并签字担责。
