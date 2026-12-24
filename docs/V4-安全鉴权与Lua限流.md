# V4 阶段文档：JWT + Redis 双校验鉴权、Lua 原子限流与菜品编辑闭环

> **核心目标**：解决纯无状态 JWT “无法主动下线、无法互踢”的工业界痛点，落地 **Redis + Lua 原子限流** 防刷防爆破，并补齐私房菜 `PUT` 编辑闭环。

---

## 1. 涉及源码文件一览

| 分层 | 文件路径 | 核心职责 |
| --- | --- | --- |
| 常量层 | `internal/constant/constant.go` | 定义 `CodeUnauthorized(401)`、`CodeForbidden(403)`、`CodeTooMany(429)` 等业务码 |
| 工具层 | `internal/pkg/jwt.go` | 基于 `HS256` 签发与校验 JWT 签名和过期时间 |
| 中间件层 | `internal/middleware/auth.go` | `JWTAuth` / `OptionalJWTAuth`：JWT 验签 + Redis 在线态双校验 |
| 中间件层 | `internal/middleware/ratelimit.go` | `RateLimitByIP`：基于 Redis + Lua 脚本的原子 IP 限流 |
| 业务层 | `internal/usecase/auth_usecase.go` | 登录写在线态、退出删在线态（真下线） |
| 业务层 | `internal/usecase/dish_usecase.go` | `UpdateDish`：权限校验 + 编辑私房菜 + 清理缓存 |

---

## 2. JWT + Redis 双校验：实现“真退出”与“单点互踢”

### 2.1 纯 JWT 的天然痛点
传统纯 JWT 是完全无状态的：只要服务端签发了有效期 7 天的 Token，即使前端点击“退出登录”把本地 Token 删了，**如果黑客提前截获了该 Token，在剩余 7 天内依然畅通无阻**；服务端也无法实现“新设备登录踢掉旧设备”。

### 2.2 V4 双校验机制设计
在 Redis 中维护唯一在线态映射：`kitchen:login:{userID} -> 最新有效 Token 字符串`（TTL 与 JWT 过期时间一致）。

```mermaid
sequenceDiagram
    participant DevA as 旧设备 A
    participant DevB as 新设备 B
    participant API as JWTAuth 中间件
    participant R as Redis

    DevA->>API: POST /auth/login
    API->>R: SET kitchen:login:1 TokenA (TTL 168h)
    DevA->>API: 携带 TokenA 访问接口
    API->>R: GET kitchen:login:1 == TokenA ✅ 放行

    Note over DevB,R: 场景一：新设备登录（单点互踢）
    DevB->>API: POST /auth/login
    API->>R: SET kitchen:login:1 TokenB (覆盖 TokenA)
    DevA->>API: 携带旧 TokenA 访问
    API->>R: GET kitchen:login:1 (TokenB != TokenA) ❌ 返回 401 提示已在其他设备登录

    Note over DevB,R: 场景二：主动退出（真下线）
    DevB->>API: POST /auth/logout
    API->>R: DEL kitchen:login:1
    DevB->>API: 再次携带未过期的 TokenB 访问
    API->>R: GET kitchen:login:1 (Key 不存在) ❌ 返回 401 立刻作废
```

### 2.3 `OptionalJWTAuth` 可选鉴权的巧妙之处
`GET /api/v1/dishes` 需要同时服务两种角色：
- **未登录游客**：无需拦截，返回系统默认招牌菜；
- **已登录用户**：既要看到系统招牌菜，又要看到自己私房菜和每道菜的个人点赞红心。

`OptionalJWTAuth` 会尝试解析 Token 并校验 Redis 在线态：校验通过则把 `user_id` 注入 `gin.Context`；校验失败或未带 Token 则静默按游客（`user_id = 0`）放行。

---

## 3. Redis + Lua 原子脚本 IP 限流

### 3.1 为什么必须把 `INCR` 和 `EXPIRE` 放进 Lua 脚本？
假设不用 Lua，而是 Go 代码连发两条命令：
```go
count, _ := rdb.Incr(ctx, key).Result() // 命令 1：成功，count=1
// ⚠️ 假如就在这一纳秒，Go 进程崩溃或网络断开！
rdb.Expire(ctx, key, time.Minute)       // 命令 2：永远没发出去！
```
结果：`key` 变成**永不过期**，后续该 IP 请求累加到 120 后将被**永久封禁死锁**！

将两条命令合入一段 **Lua 脚本** 后，Redis 单线程会像事务一样原子执行整段脚本，中途不会被其他命令插队，也不会只执行一半：

```lua
local current = redis.call("INCR", KEYS[1]) -- 原子自增计数（首次创建为 1）
if current == 1 then                        -- 仅窗口首次请求时设置过期时间
    redis.call("EXPIRE", KEYS[1], ARGV[1])  -- 例如 60 秒后自动过期清零
end
return current                              -- 返回当前窗口累计请求数
```

### 3.2 为什么采用 Fail-Open（异常降级放行）？
在 `internal/middleware/ratelimit.go` 中，当 `rateLimitLua.Run(...)` 报错（如 Redis 抖动）时，中间件选择直接 `c.Next()` 放行：
- 对于非资金核心的普通业务，**保证主业务可用性**优先于严格限流；
- 限流触发时返回标准 **HTTP 429 Too Many Requests** + 业务码 `429` 并调用 `c.Abort()` 阻断后续处理。

---

## 4. 私房菜编辑闭环（`PUT /api/v1/dishes/:id`）

V4 补齐了菜品的 `Update` 能力，在 `DishUsecase.UpdateDish` 中执行了严格的三重保障：
1. **存在性校验**：菜品不存在直接报错；
2. **双层权限守卫**：
   - `if dish.IsDefault` -> 禁止修改系统默认招牌菜；
   - `if dish.UserID != userID` -> 禁止越权修改他人私房菜；
3. **缓存同步失效**：更新 MySQL 成功后立即调用 `clearUserDishCache(ctx, userID)`，确保刷新页面立即看到新菜名/新价格/新封面。

---

## 5. 面试高频追问与进阶优化方向

1. **问：固定窗口限流有什么缺陷？怎么升级？**
   - 答：存在**窗口临界突刺问题**（例如第 59 秒请求 120 次、第 61 秒再请求 120 次，短短 2 秒内放过了 240 次）。进阶方案是在 Lua 脚本中用 **Redis ZSet 实现滑动窗口限流**，或使用 **令牌桶算法（Token Bucket）** 平滑突发流量。
2. **问：如果以后要支持“手机 + 电脑同时登录，且能单独踢掉某一台设备”怎么改？**
   - 答：把当前 `String` 结构 `kitchen:login:{userID} -> token` 升级为 `Set` 或 `Hash`（按 `jti` 令牌 ID 区分设备），或者引入短期 Access Token + 长期 Refresh Token 分离机制。
3. **问：限流用了 `c.ClientIP()`，挂了 Nginx 反向代理后要注意什么？**
   - 答：必须在 Gin 中调用 `r.SetTrustedProxies([]string{"127.0.0.1", "内网网段"})` 明确信任代理 IP，否则攻击者直接伪造 `X-Forwarded-For` 请求头即可绕过 IP 限流。
