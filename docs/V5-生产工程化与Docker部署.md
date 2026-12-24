# V5 阶段文档：生产工程化（优雅停机、连接池、pprof 与 Docker Compose 编排）

> **核心目标**：让项目具备真正上线生产环境的能力——发布重启不丢请求、数据库高并发稳如磐石、线上性能可观测、容器镜像极致精简一键部署。

---

## 1. 涉及源码与配置文件一览

| 模块 | 文件路径 | 核心职责 |
| --- | --- | --- |
| 程序入口 | `cmd/api/main.go` | 开启本地 `pprof`、内嵌 `time/tzdata`、工作目录自适应 |
| 服务生命周期 | `internal/server/server.go` | 依赖注入、HTTP 超时防护、`SIGINT/SIGTERM` 优雅停机 |
| 路由与探活 | `internal/server/router.go` | `/api/v1/health` 真实探活、静态资源与接口路由装配 |
| 数据库连接池 | `internal/provider/mysql.go` | `SetMaxIdleConns` / `SetMaxOpenConns` / `SetConnMaxLifetime` 调优 |
| 镜像构建 | `Dockerfile` | 多阶段构建（`golang:alpine` 编译 → `alpine:latest` 极简运行） |
| 生产编排 | `docker-compose.prod.yml` | MySQL 健康检查 + 内存优化、Redis LRU 限额、服务依赖编排 |

---

## 2. 优雅停机（Graceful Shutdown）完整时序

线上发版、重启或 `docker stop` 容器时，如果直接暴力 `kill -9`，正在写入一半的下单事务会被强行掐断，导致客户端报 502 甚至连接泄漏。

V5 在 `internal/server/server.go` 中实现了标准的 Go 优雅停机流程：

```mermaid
sequenceDiagram
    participant OS as 操作系统 / Docker
    participant Main as 主 Goroutine
    participant HTTP as http.Server
    participant DB as Redis & MySQL

    Note over Main,HTTP: HTTP 服务在独立子 goroutine 中 ListenAndServe()
    Main->>Main: 阻塞在 <-quit 等待 SIGINT / SIGTERM
    OS->>Main: 发送 SIGTERM（如 docker stop 或 Ctrl+C）
    Main->>HTTP: 调用 srv.Shutdown(ctx[5s])
    Note over HTTP: 1. 立刻停止接收新连接<br/>2. 等待正在处理的请求（如在途下单）正常响应完毕
    HTTP-->>Main: 返回 nil（所有在途请求已安全结束）
    Main->>DB: 先关闭 Redis 连接池 rdb.Close()
    Main->>DB: 再关闭 MySQL 连接池 sqlDB.Close()
    Main-->>OS: 进程退出码 0 安全退出
```

**三个容易踩坑的细节（代码里已全部规避）**：
1. `quit := make(chan os.Signal, 1)` 必须带缓冲，否则信号到达瞬间若接收方未就绪可能丢失信号；
2. 子协程中必须过滤 `errors.Is(err, http.ErrServerClosed)`，因为 `srv.Shutdown` 会让 `ListenAndServe` 正常返回该错误；
3. **释放顺序绝对不能反**：必须先等 `srv.Shutdown(ctx)` 处理完所有 HTTP 请求，再去关 Redis 和 MySQL 连接池，否则在途请求会报连接已关闭错误！

---

## 3. MySQL 连接池参数调优详解（`internal/provider/mysql.go`）

| 参数设置 | 当前值 | 作用与调优逻辑 |
| --- | --- | --- |
| `SetMaxIdleConns` | `10` | 池中常驻的空闲热连接数。设太小会导致突发流量频繁新建 TCP 连接；设太大则长期空占 MySQL 内存。 |
| `SetMaxOpenConns` | `50` | 允许同时打开的最大连接总数。防止高并发请求瞬间把 MySQL `max_connections` 打满导致全站不可用。 |
| `SetConnMaxLifetime` | `30 * time.Minute` | 单条连接的最长复用寿命。主动在撞上 MySQL 服务端 `wait_timeout` 之前平滑淘汰旧连接，杜绝偶发 `invalid connection / broken pipe` 报错。 |

同时 DSN 中配置了 `charset=utf8mb4&parseTime=True&loc=Local`，配合 `cmd/api/main.go` 匿名导入 `_ "time/tzdata"` 与容器 `ENV TZ=Asia/Shanghai`，彻底根治容器内常见的时间差 8 小时问题。

---

## 4. `pprof` 线上性能诊断（`cmd/api/main.go`）

V5 仅在本地回环地址 `127.0.0.1:6061` 开启了 `pprof`（**不监听 `0.0.0.0`，避免把内部堆栈暴露到公网**）：

```go
// 匿名导入自动注册 /debug/pprof/* 路由到 http.DefaultServeMux
import _ "net/http/pprof"

// 独立协程监听本机回环端口
go func() {
	_ = http.ListenAndServe("127.0.0.1:6061", nil)
}()
```

**常用排查命令（面试实操必备）**：
- 浏览器概览：`http://127.0.0.1:6061/debug/pprof/`
- 采样 30 秒 CPU 热点：`go tool pprof http://127.0.0.1:6061/debug/pprof/profile?seconds=30`
- 排查内存泄漏（Heap）：`go tool pprof http://127.0.0.1:6061/debug/pprof/heap`
- 排查协程泄漏（Goroutine 数量暴涨）：访问 `http://127.0.0.1:6061/debug/pprof/goroutine?debug=1`

---

## 5. Docker 多阶段构建与生产 Compose 编排

### 5.1 为什么 `Dockerfile` 采用两阶段构建？
- **阶段 1（`golang:alpine AS builder`）**：包含完整的 Go 编译器与源码，执行 `CGO_ENABLED=0 GOOS=linux go build -o kitchen-server ./cmd/api` 编译出零外部依赖的静态二进制；且先单独 `COPY go.mod go.sum` + `go mod download`，利用 Docker 层缓存大幅加速二次构建。
- **阶段 2（`alpine:latest`）**：仅拷贝单个二进制 `kitchen-server` + `web/` 静态文件，镜像体积从 **~800MB 骤降至 ~25MB**，且容器内不含源码与编译器，安全性极高。
- **为什么 `CMD ["./kitchen-server"]` 必须用 JSON 数组（exec 形式）？**
  - Exec 形式让 `kitchen-server` 直接成为容器 `PID 1`，能够直接接收 `docker stop` 发来的 `SIGTERM` 信号触发优雅停机；若写成 shell 形式，信号会被 `/bin/sh` 吞掉导致优雅停机失效。

### 5.2 `docker-compose.prod.yml` 生产级亮点
1. **网络最小暴露原则**：只映射 `app` 的 `8080:8080`，MySQL `3306` 和 Redis `6379` 仅在 Compose 内部桥接网络互通，不对外暴露公网端口。
2. **启动编排健康依赖**：MySQL 配置 `healthcheck`（`mysqladmin ping`），`app` 通过 `depends_on: mysql: condition: service_healthy` 确保数据库完全就绪后才拉起 Go 进程，避免启动竞态报错。
3. **轻量云服务器内存保护**：
   - MySQL 开启 `--innodb-buffer-pool-size=128M --performance-schema=OFF`，防止 2G 内存小服务器 OOM；
   - Redis 开启 `--maxmemory 64mb --maxmemory-policy allkeys-lru`，缓存写满时自动淘汰最久未用 Key 而不崩溃。
4. **配置与数据解耦**：通过 `./config.prod.yaml:/app/config.yaml:ro` 只读挂载配置，改密码或密钥无需重新编译镜像；MySQL/Redis 与 `./uploads` 全部挂载持久化卷，容器升级不丢数据。
