# 已知技术债清单（Known Debt Register）

> **说明**：本清单来自构建 Harness 时对仓库源码的逐行实测审计（2026-12-24）。  
> **用途**：
> 1. 作为后续“无限 AI + 人工迭代”的现成优先 Backlog；
> 2. 作为 `ai-code-review` 多 Agent 评审的基线对照（若 MR 触及以下文件，可顺带核查是否修复或恶化）。
> **维护约定**：修复某一项后，请把状态改为 `Fixed`，并注明提交/验证方式；不要静默删除历史条目。

| ID | 严重度 | 状态 | 位置 | 实测问题描述 | 建议修复方向 |
| --- | --- | --- | --- | --- | --- |
| **DEBT-01** | **P1** | Open | `internal/dto/dish_dto.go:8,21` vs `internal/entity/dish.go:18` | DTO 允许菜品名称 `max=100`，但数据库列定义为 `gorm:"type:varchar(50)"`，严格模式下输入 51~100 字符会触发 DB 报错。 | 统一约束为 `max=50`（或平滑迁移扩容为 `varchar(100)`），并同步校验 `sanitizeRecognition` 截断长度。 |
| **DEBT-02** | **P1** | Open | `internal/usecase/auth_usecase.go:161-165` | `recordLoginFailure` 使用散装 `rdb.Incr` + `rdb.Expire`（非 Lua），违背 V4 原子性原则，存在永不过期计数键风险；且对不存在用户名也累计并回显剩余次数，允许用户名枚举锁号 DoS。 | 改为 Redis Lua 原子 script；统一模糊化错误文案或仅对真实存在/加权 IP 维度限流。 |
| **DEBT-03** | **P1** | Open | `internal/middleware/cors.go:48-50` | `strings.HasPrefix(origin, "http://localhost")` 会误放行 `http://localhost.evil.com` 等前缀伪造域名。 | 改为 `url.Parse` 解析 `Scheme` 和 `Hostname()`，精确比对 `hostname == "localhost" || hostname == "127.0.0.1"`。 |
| **DEBT-04** | **P1** | Open | `internal/pkg/jwt.go:37-39` | `jwt.ParseWithClaims` 的 keyfunc 未校验签名算法是否为 `*jwt.SigningMethodHMAC`（HS256），建议补全防算法混淆防御。 | 在回调内判断 `if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok`（或配合 `jwt.WithValidMethods([]string{"HS256"})`）。 |
| **DEBT-05** | **P1** | Open | `internal/usecase/ai_usecase.go:83,104` | 先 `os.WriteFile` 落盘，再检查 SHA-256 缓存和扣减用户日配额；额度耗尽的用户仍可无限往 `./uploads` 写盘。且大模型调用失败后未退还配额、未清理孤儿图片。 | 顺序调整为“验 Magic Bytes → 算 SHA-256 查缓存 → 未命中先校验/预扣配额 → 调模型 → 成功后落盘（或失败回滚文件与配额）”。 |
| **DEBT-06** | **P1** | Open | `config.yaml`, `config.prod.yaml`, `docker-compose.prod.yml` | 仓库未初始化 `.git` 且无 `.gitignore`；YAML 与 Compose 中含明文默认数据库密码、JWT 密钥和邀请码（包括占位密钥）。 | 执行 `git init` 并配置 `.gitignore` 排除 `.env` / 真实配置 / `kitchen-server.exe` / `uploads/*` / `.reviews/`；生产改用 `.env` + 环境变量注入并轮换密码。 |
| **DEBT-07** | **P2** | Open | `internal/usecase/order_usecase.go:34,51,56` | 订单金额使用 `float64`；未合并同 `dish_id` 重复项；`orderNo` 在同毫秒同 `userID%10000` 下存在极小碰撞概率。 | 进阶可改用 `int64`（分）或 `shopspring/decimal`；合并重复菜品数量；订单号引入随机后缀或雪花 ID。 |
| **DEBT-08** | **P2** | Open | `internal/usecase/dish_usecase.go:114-125,330` | `attachLikeInfo` 循环调用 `SCard/SIsMember`（Redis N+1 RTT）；`GetHotRanking` 循环调用 `FindByID`（MySQL N+1 查询）。 | Redis 改用 `Pipeline`；排行回表改用 `FindByIDs` 单条 `WHERE id IN (...)`。 |
| **DEBT-09** | **P2** | Open | `internal/controller/order_controller.go:69`, `internal/controller/dish_controller.go:72,88,104` | 错误码语义不够精确：订单越权返回 `400`，菜品不存在/Redis 故障/非法 URL 在部分接口统一返回 `403`。 | 引入哨兵错误（如 `ErrNotFound` / `ErrForbidden` / `ErrBadRequest` / `ErrConflict`）映射准确 HTTP 与业务状态码。 |
| **DEBT-10** | **P2** | Open | 全局测试覆盖 | 仅 `internal/ai` 与 `internal/pkg` 有单元测试；核心 `usecase`、`middleware`、`repository`、`controller` 暂无自动化测试。 | 按风险优先级补测：订单快照与状态乐观锁 → CORS/JWT/安全头中间件 → AI 缓存/配额/防落盘泄漏。 |
| **DEBT-11** | **P2** | Open | `Dockerfile:9,28,43` | 基础镜像使用浮动标签 `golang:alpine` / `alpine:latest`（不可复现构建），运行容器默认为 `root` 用户。 | 锁定主次版本与 digest；创建非 root 用户运行二进制并收紧目录权限。 |
| **DEBT-12** | **P3** | Open | `cmd/api/main.go:25-27` | `pprof` 虽然仅绑 `127.0.0.1:6061`，但在生产中无开关控制。 | 增加 `ENABLE_PPROF` 配置开关，生产按需启用。 |
| **DEBT-13** | **P3** | Open | `internal/middleware/security.go:14` | CSP 中保留了 `style-src 'self' 'unsafe-inline'`（当前部分空态提示含内联 style 属性），未来可进一步收敛。 | 将 `web/js/app.js` 里的少量 `style="..."` 迁移为 CSS class 后移除 `'unsafe-inline'`。 |
| **DEBT-14** | **P3** | Open | 工作区根目录 | `kitchen-server.exe`（约 51MB）直接位于根目录，尚未配置 Gitignore。 | 纳入 `.gitignore` 并建议统一输出至 `bin/` 目录。 |
