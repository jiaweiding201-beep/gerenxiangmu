# 会话交接卡（Session Handoff Card）

> **更新时间**：2026-12-24 21:56  
> **规则**：压缩（`/compact`）前先落盘当前需求、状态、决策与下一步，保证跨轮无限迭代不失忆。

---

## 一、当前任务需求（用户原意交接）

1. **已完成**：基于 V2–V8 文档与源码，为「香香小厨房」搭建完整 AI Engineering Harness（`AGENTS.md`、`CODEOWNERS`、`.gitignore`、`docs/kb/`、`docs/adr/`、`.agents/skills/{ai-code-review,iteration-cycle}`、CI 门禁与脚本、Hooks、非代码教学区 `docs/playbook/`）。
2. **本轮已完成**：
   - 从用户上传的 4 张菜单图中截取 80 道菜品图至 `web/assets/catalog/dish_01.jpg`–`dish_80.jpg`（400×250，共 1.5 MB），全部去字且无裁切。
   - 新增 `internal/provider/catalog_dishes.go` 并在 `internal/provider/mysql.go` 按菜名幂等调用 `seedCatalogDishes`，补齐 80 道家常菜（价格、简介、结构化配料、口味标签、估算热量）；保留原有 6 道招牌菜与 `is_default=true` 语义不变。
   - 新增 `internal/provider/catalog_dishes_test.go` 校验数量、重名、分类、字段长度、图片存在性与 JSON 有效性。
   - 为用户整理本次首次 Git 提交的 Commit 备注与功能清单，并提醒先处理 `DEBT-06` 密钥脱敏。
3. **后续规划**：审查完 86 道菜效果后，执行 `git init`、迁出明文密码/密钥至 `.env`、替换 `CODEOWNERS` 占位账号，并按需修复 `DEBT-01`~`DEBT-14` 或拆分“硬菜/凉菜”分类。

## 二、当前环境与运行态

- **Docker 依赖**：`kitchen-mysql`（`3307->3306`）、`kitchen-redis`（`6379->6379`）
- **应用服务**：`http://localhost:8081`（已重新编译并重启 `kitchen-server.exe`；当前共 86 道内置菜：`主食套餐饭 33` / `鲜蔬 45` / `小食 8`；AI 引擎：`mock-vision`）
- **业务代码改动**：新增 `internal/provider/catalog_dishes.go`、`internal/provider/catalog_dishes_test.go`、`web/assets/catalog/dish_01.jpg`–`dish_80.jpg`，并在 `internal/provider/mysql.go` 追加幂等调用 `seedCatalogDishes(db)`。

## 三、关键决策与已知风险

- **分类兼容策略**：80 道菜暂归入现有合法分类（`主食套餐饭` / `鲜蔬` / `小食`），未改 AI Schema（`internal/ai/vision.go`）与前端筛选枚举（`web/js/app.js`）。
- **原图水印说明**：`dish_09/12/29/32/49/52/69/72` 因原图边缘自带轮播箭头 `<`/`>`，截图中保留了原状。
- **推送 Git 前阻断风险（DEBT-06）**：尚未执行 `git init`，`config.yaml` / `config.prod.yaml` / `docker-compose.prod.yml` 仍含默认密码/密钥，推公网仓库前必须先脱敏改走环境变量。
- **其余高优先已知债**：`DEBT-01`（DTO `max=100` vs DB `varchar(50)`）、`DEBT-02`（登录计数非 Lua）、`DEBT-03`（CORS 前缀绕过）、`DEBT-04`（JWT 未校 HMAC alg）、`DEBT-05`（AI 先落盘后查配额）。

## 四、已通过的最新验证

- `go vet ./...`、`go test ./...`（含新增 `internal/provider` 80 菜不变量测试）、`go build -o kitchen-server.exe ./cmd/api`：通过
- `scripts/check-policy.ps1`：`PASS`（`0` error，`18` warning）
- 运行态检查：86 道菜入库、80 张图片 HTTP 200、`/api/v1/dishes/match?ingredients=牛腩,土豆` 命中 `土豆炖牛腩 (76%)`；浏览器核验无控制台报错与 CSP 违规（`红烧肉` 详情弹窗展示完整配料/热量/标签）

## 五、下一轮唯一最小行动

1. 刷新 `http://localhost:8081` 审查 86 道菜的展示、分类与配料匹配效果。
2. 推 Git 前先决定是否让 Agent 帮忙脱敏 `config*.yaml` / `docker-compose.prod.yml` 并生成 `*.example` 模板。
