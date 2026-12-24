# 🍳 香香小厨房（V1–V8 全栈智能与安全加固版）

基于 **Go + Gin + GORM + MySQL 8 + Redis 7 + 多模态视觉大模型** 构建的个人私房点餐与智能菜谱管理全栈项目。从基础 CRUD 一路演进到**数据库事务、Redis 缓存与排行、双校验鉴权与 Lua 限流、生产优雅停机、纵深安全加固、AI 拍照自动识菜存配料、以及 Apple HIG 极简美学前端**。

---

## 1. 版本演进与专项技术文档导航（V2–V8 全覆盖）

每一阶段均包含**架构流程图、代码设计权衡、逐行代码解析与大厂面试高频 QA**：

| 版本 | 主题 | 核心能力与技术亮点 | 专项文档 |
| --- | --- | --- | --- |
| **V1** | 基础全栈闭环 | 邀请码注册（`bcrypt` 加盐加密）、JWT 登录、菜品 CRUD 与搜索、图片上传 | 见源码注释 |
| **V2** | 真实订单与事务 | `orders` + `order_items` 主从表、GORM 事务原子下单、价格快照、状态机流转 | [V2-真实订单与事务闭环.md](./docs/V2-真实订单与事务闭环.md) |
| **V3** | Redis 缓存与互动 | Cache-Aside 列表缓存、随机 TTL 防雪崩、写删缓存、Set 去重点赞、ZSet 热门排行榜 | [V3-Redis缓存点赞与排行榜.md](./docs/V3-Redis缓存点赞与排行榜.md) |
| **V4** | 安全鉴权与限流 | JWT + Redis 在线态双校验（真退出 & 单点互踢）、Redis + Lua 原子 IP 限流、`PUT` 编辑菜品 | [V4-安全鉴权与Lua限流.md](./docs/V4-安全鉴权与Lua限流.md) |
| **V5** | 生产工程化部署 | `SIGINT/SIGTERM` 优雅停机、MySQL 连接池调优、本地 `pprof` 剖析、Docker 多阶段构建与健康检查编排 | [V5-生产工程化与Docker部署.md](./docs/V5-生产工程化与Docker部署.md) |
| **V6** | 纵深安全与并发防线 | CSP 安全头、白名单 CORS、Magic Bytes 验图、XSS/SSRF 白名单、登录防爆破锁定、IDOR 封堵、Lua 原子点赞、`SCAN` 替换 `KEYS`、订单乐观锁 | [V6-安全加固与并发防线.md](./docs/V6-安全加固与并发防线.md) |
| **V7** | AI 拍照识菜与配料库 | OpenAI 兼容多模态视觉适配器（Qwen-VL/豆包/GPT-4o）+ 零 Key Mock 兜底、SHA-256 图片内容缓存、Lua 日配额防刷、结构化配料存储与「冰箱食材反查菜谱」 | [V7-AI视觉识菜与配料引擎.md](./docs/V7-AI视觉识菜与配料引擎.md) |
| **V8** | Apple 极简美学重构 | Apple HIG Design Tokens、毛玻璃导航与浮层、全线性 SVG 图标、响应式 3 列杂志画廊、零内联事件委托（100% 兼容严格 CSP）、AI 流动光晕扫描动效 | [V8-Apple极简风前端重构.md](./docs/V8-Apple极简风前端重构.md) |

---

## 2. 整体分层架构

```mermaid
flowchart TB
    Web["V8 Apple 极简前端 (响应式画廊 / AI 光晕识图 / 零内联 CSP 合规)"]
    Web --> MW["V4/V6 安全网关层 (SecurityHeaders CSP / 白名单 CORS / 分级 Lua 限流 / JWT+Redis 双校验)"]
    MW --> Ctrl["Controller 层 (Auth / Dish / Order / V6 Upload / V7 AI)"]
    Ctrl --> UC["Usecase 业务层 (订单快照+乐观锁 / Cache-Aside / Lua 原子点赞 / AI 配额与缓存 / 食材匹配)"]
    UC --> AI["V7 VisionProvider (OpenAI 兼容多模态大模型 / 零 Key Mock 兜底)"]
    UC --> Repo["Repository 仓储层 (GORM 事务 / Preload / 条件更新)"]
    UC --> Redis[("Redis 7: 列表缓存 / Set点赞 / ZSet排行 / 在线态 / 限流 / 防爆破锁定 / AI SHA-256缓存与日配额")]
    Repo --> MySQL[("MySQL 8: users / dishes(含结构化配料与热量) / orders / order_items")]
```

---

## 3. 目录结构说明

```text
.
├── cmd/api/main.go                 # 程序入口：目录自适应、V5 本地 pprof、加载配置启动服务
├── docs/                           # V2–V8 共 7 篇专项技术文档与面试复盘资料
├── internal/
│   ├── ai/                         # V7 多模态视觉识菜引擎（VisionProvider 接口、OpenAI 兼容适配器、Mock 演示引擎）
│   ├── config/                     # YAML 配置解析 + V6 环境变量敏感密钥覆写
│   ├── constant/                   # 业务状态码、Context 键名、订单状态常量
│   ├── controller/                 # HTTP 接口层（Auth / Dish / Order / V6 Upload / V7 AI）
│   ├── dto/                        # 请求入参校验与响应出参结构体（含 AI 识菜与食材匹配响应）
│   ├── entity/                     # GORM 数据库实体（Dish 扩展结构化配料、标签、热量、简介与 AI 标识）
│   ├── middleware/                 # V6 SecurityHeaders(CSP)、白名单 CORS、分级 Lua 限流、V4 双校验鉴权
│   ├── pkg/                        # JWT、bcrypt、统一响应、V6 MagicBytes 与安全图片 URL 白名单校验器
│   ├── provider/                   # MySQL 连接池调优/平滑迁移/种子数据、Redis 探活
│   ├── repository/                 # 数据库持久化层（V2 事务原子下单、V6 订单乐观锁条件更新）
│   ├── server/                     # 全模块依赖注入、TrustedProxies 安全路由装配、V5 优雅停机
│   └── usecase/                    # 核心业务逻辑（含 V6 防爆破/Lua原子赞/SCAN清缓存、V7 AI 识菜/冰箱配菜）
├── web/                            # V8 Apple 极简风前端（index.html / style.css / app.js / assets）
├── config.yaml                     # 本地开发配置（端口 8081，含 security 与 ai 配置段）
├── config.prod.yaml                # 生产容器配置（端口 8080）
├── docker-compose.yml              # 本地开发依赖编排（MySQL + Redis）
├── docker-compose.prod.yml         # V5 生产一键部署编排（含健康检查依赖链）
└── Dockerfile                      # V5 多阶段构建极简镜像
```

---

## 4. 快速启动

### 方式一：本地开发运行（端口 `8081`）
```bash
# 1. 启动本地 MySQL 与 Redis 容器
docker compose up -d

# 2. （可选）注入真实多模态大模型 Key，不设则自动使用内置 Mock 演示引擎
# PowerShell:
#   $env:AI_BASE_URL="https://dashscope.aliyuncs.com/compatible-mode/v1"
#   $env:AI_MODEL="qwen-vl-plus"
#   $env:AI_API_KEY="sk-your-key"

# 3. 编译并启动 Go 服务
go build -o kitchen-server ./cmd/api
./kitchen-server
```
启动后访问：
- 前端页面：`http://localhost:8081`
- 健康检查：`http://localhost:8081/api/v1/health`
- pprof 监控：`http://127.0.0.1:6061/debug/pprof/`

### 方式二：V5 生产 Docker Compose 一键部署（端口 `8080`）
```bash
docker compose -f docker-compose.prod.yml up -d --build
```
