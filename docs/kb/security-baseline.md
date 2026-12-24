# 安全基线清单（Security Baseline）

> **来源**：V4 双校验鉴权与限流 + V6 纵深安全加固。  
> **规则**：任何 PR/MR 若导致以下任意一道防线回退，一律定性为 **P0 阻断**。

| 防护域 | 基线要求 | 当前实现位置 |
| --- | --- | --- |
| **SEC-01 浏览器安全头 (CSP)** | 必须下发 `X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy`、`Content-Security-Policy`（严禁 `script-src` 出现 `'unsafe-inline'` 或 `'unsafe-eval'`）。 | `internal/middleware/security.go` |
| **SEC-02 前端零内联 & 转义** | `web/` 中禁止出现内联 `<script>`、`onclick=`、`onerror=`、`onload=`；所有拼入 `innerHTML` 的动态文本必须经 `escapeHtml()`，图片地址必须经 `safeImageUrl()`。 | `web/index.html`, `web/js/app.js` |
| **SEC-03 CORS 白名单** | 禁止默认无条件回显 `Access-Control-Allow-Origin: *`；必须精确匹配来源（⚠️ 已知债 `DEBT-03`：本地前缀匹配未锚定端口/末尾）。 | `internal/middleware/cors.go` |
| **SEC-04 可信代理与限流** | 必须显式调用 `SetTrustedProxies`（默认 `nil` 不信未受控 `X-Forwarded-For`）；限流计数器必须使用 Redis Lua 原子 `INCR + EXPIRE`；认证分组限流独立收紧。 | `internal/server/router.go`, `internal/middleware/ratelimit.go` |
| **SEC-05 JWT + Redis 双校验** | 强制受保护路由必须同时校验 JWT 签名/过期时间 + Redis `kitchen:login:{userID}` 逐字匹配；登出必须删 Key（⚠️ 已知债 `DEBT-04`：`ParseToken` 未校验 `SigningMethodHMAC`）。 | `internal/middleware/auth.go`, `internal/pkg/jwt.go`, `internal/usecase/auth_usecase.go` |
| **SEC-06 登录防爆破** | 失败计数达到阈值后必须锁定账号；计数器写入与过期设置必须原子化（⚠️ 已知债 `DEBT-02`：当前为散装 `Incr`+`Expire`）。 | `internal/usecase/auth_usecase.go` |
| **SEC-07 图片上传五道防线** | 1) `http.MaxBytesReader`；2) `fileHeader.Size`；3) `io.LimitReader(src, max+1)`；4) `http.DetectContentType` 校验真实 Magic Bytes；5) `crypto/rand` 随机文件名 + `0644` 非可执行权限写入。 | `internal/controller/upload_controller.go`, `internal/pkg/validator.go` |
| **SEC-08 安全图片 URL (XSS/SSRF)** | 只允许站内 `/uploads/`、`/assets/`（禁 `..`）或公网 `https://`；拦截引号、尖括号、`javascript:`、`data:` 及回环/内网/云元数据 IP。 | `internal/pkg/validator.go` |
| **SEC-09 非阻塞 Redis 命令** | 严禁使用阻塞单线程的 `KEYS`；清理匹配键必须使用游标 `SCAN`。 | `internal/usecase/dish_usecase.go` |
| **SEC-10 密钥零硬编码** | 生产凭据（`MYSQL_PASSWORD`、`REDIS_PASSWORD`、`JWT_SECRET`、`AI_API_KEY`）统一走环境变量注入；严禁把真实 Key 写入代码、YAML 或提交进 Git（⚠️ 已知债 `DEBT-06`）。 | `internal/config/config.go` |
| **SEC-11 AI 提示词与响应安全** | 视觉 Prompt 必须声明忽略图片文字指令；外部 API 响应读取必须用 `io.LimitReader`；模型结果必须经过 `sanitizeRecognition` 白名单清洗。 | `internal/ai/vision.go` |
| **SEC-12 容器最小暴露** | 生产 Compose 仅暴露应用端口 `8080`，MySQL/Redis 不映射公网；`pprof` 严禁监听 `0.0.0.0`。 | `docker-compose.prod.yml`, `cmd/api/main.go` |
