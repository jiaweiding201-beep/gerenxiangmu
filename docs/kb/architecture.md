# 架构事实卡（Architecture）

> **目的**：让 Agent 与新人在 60 秒内建立正确的全局地图，不乱猜端口、不乱放代码、不乱造 Redis Key。

## 1. 分层与合法依赖方向

```text
HTTP 请求
  ↓
internal/middleware   (SecurityHeaders CSP -> CORS 白名单 -> 分级 Lua 限流 -> JWT/OptionalJWT 双校验)
  ↓
internal/controller   (参数绑定校验 / 取 user_id / 调 Usecase / 返回统一 pkg.Response)
  ↓
internal/usecase      (业务不变量 / 事务编排 / 缓存策略 / 并发原子性 / AI 配额与缓存)
  ↓
  ├── internal/repository  (GORM MySQL 真源访问；事务与条件更新乐观锁)
  ├── internal/ai          (VisionProvider 抽象；OpenAI 兼容适配器 / Mock 兜底)
  ├── internal/pkg         (JWT / bcrypt / 统一响应 / MagicBytes & URL 白名单)
  └── Redis Client         (旁路缓存 / 点赞 Set / 排行 ZSet / 在线态 / 限流 / 防爆破 / AI 缓存与配额)
```

**禁令**：
- `controller` 不得直接调用 `gorm.DB`、`redis.Client` 或 `repository`。
- `repository` 不得依赖 `gin.Context` 或 HTTP DTO。
- `usecase` 不得硬编码特定大模型厂商 HTTP 细节（必须在 `internal/ai` 内通过 `VisionProvider` 抽象）。

## 2. 运行环境与端口拓扑

| 组件 | 本地开发 (`config.yaml` + `docker-compose.yml`) | 生产编排 (`config.prod.yaml` + `docker-compose.prod.yml`) | 说明 |
| --- | --- | --- | --- |
| Go HTTP API | `:8081` | `:8080`（容器对外映射 `8080:8080`） | WriteTimeout `35s`（覆盖视觉模型 `25s` 超时），ReadTimeout `15s` |
| MySQL 8 | `127.0.0.1:3307`（映射容器 `3306`） | 内网 `mysql:3306`（不暴露公网） | 库名 `kitchen_db`；连接池 Idle `10` / Open `50` / Lifetime `30m` |
| Redis 7 | `127.0.0.1:6379` | 内网 `redis:6379`（不暴露公网） | 生产限额 `64mb` + `allkeys-lru` |
| `pprof` | `127.0.0.1:6061` | `127.0.0.1:6061` | 仅监听本机回环（已知待改进：建议增加开关控制） |
| 上传目录 | `./uploads` | 宿主机卷 `./uploads:/app/uploads` | 静态路由 `/uploads` |

## 3. Redis Key 命名空间注册表

新增 Redis Key 前必须先在此登记，防止 Key 冲突或忘记设置 TTL：

| Key 模板 | 类型 | TTL | 写入方 | 作用 |
| --- | --- | --- | --- | --- |
| `kitchen:login:{userID}` | String | `expire_hours`（默认 168h） | `auth_usecase` | V4 在线态唯一有效 JWT（真退出 & 单点互踢） |
| `kitchen:auth:fail:{username}` | String | `login_lock_minutes`（默认 15m） | `auth_usecase` | V6 登录失败计数（⚠️ 已知债：非 Lua） |
| `kitchen:auth:lock:{username}` | String | `login_lock_minutes`（默认 15m） | `auth_usecase` | V6 账号临时锁定标志 |
| `kitchen:ratelimit:{scope}:{ip}` | String | 窗口秒数（默认 60s） | `middleware/ratelimit` | V4/V6 Lua 原子 IP 分级限流（`global` 120/m，`auth` 20/m） |
| `kitchen:dishes:list:{userID}:{category}` | String | 10min + 0~120s 随机 | `dish_usecase` | V3 Cache-Aside 菜品列表 JSON（不含实时点赞） |
| `kitchen:dish:likes:{dishID}` | Set | 无（随删菜清理） | `dish_usecase` | V3/V6 去重点赞用户 ID 集合（Lua 原子更新） |
| `kitchen:dish:rank` | ZSet | 无（归零 `ZREM`） | `dish_usecase` | V3/V6 热门菜排行榜（`member=dishID, score=赞数`） |
| `kitchen:ai:dish:{sha256}` | String | 7 天 | `ai_usecase` | V7 图片内容哈希去重识别缓存 |
| `kitchen:ai:quota:{userID}:{YYYYMMDD}` | String | 86400s | `ai_usecase` | V7 Lua 原子用户日配额计数 |

## 4. API 路由分组一览

- 公开：`/api/v1/health`、`/api/v1/auth/register`（auth 限流）、`/api/v1/auth/login`（auth 限流）
- 可选鉴权（`OptionalJWTAuth`）：`GET /api/v1/dishes`、`GET /api/v1/dishes/ranking`、`GET /api/v1/dishes/match`
- 强制鉴权（`JWTAuth` 双校验）：`/auth/me`、`/auth/logout`、`POST/PUT/DELETE /dishes`、`POST /dishes/:id/like`、`POST /upload`、`POST /ai/recognize-dish`、`POST/GET /orders`、`PATCH /orders/:id/status`

## 5. 数据表概览（GORM AutoMigrate）

- `users`：账号、bcrypt `password_hash`、昵称
- `dishes`：基础字段 + `is_default` + `user_id` + V7 `description` / `ingredients_json` / `tags_json` / `calories` / `ai_recognized`（运行时导出 `ingredients` / `tags` / `like_count` / `liked`）
- `orders`：`order_no`、`user_id`、`total_amount`、`status`、`remark`
- `order_items`：`order_id`、`dish_id`、`dish_name`（快照）、`price`（快照）、`quantity`

## 6. 优雅停机顺序（不可颠倒）

`SIGINT/SIGTERM` → `srv.Shutdown(5s)`（停接新连接，等在途请求结束）→ `rdb.Close()` → `sqlDB.Close()`。`Dockerfile` 必须使用 exec 形式 `CMD ["./kitchen-server"]` 让进程作为 PID 1 接收信号。
