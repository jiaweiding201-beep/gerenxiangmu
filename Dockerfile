# ==============================================================================
# V5 生产级多阶段构建 Dockerfile
# 设计目标：构建阶段使用完整 Go 工具链编译，运行阶段仅保留轻量 Alpine + 单个静态二进制，
# 将最终镜像体积从 ~800MB 压缩至 ~25MB，同时大幅缩减容器攻击面。
# ==============================================================================

# ---------- 第一阶段（构建阶段）：编译 Go 静态可执行文件 ----------
# 基于轻量级 golang:alpine 镜像作为构建环境，并命名为 builder
FROM golang:alpine AS builder
# 指定容器内的编译工作目录
WORKDIR /app
# 配置国内 Go 模块代理加速依赖拉取，失败时回退直连
ENV GOPROXY=https://goproxy.cn,direct
# 允许 Go 自动匹配 go.mod 所需的工具链版本
ENV GOTOOLCHAIN=auto
# 先单独拷贝依赖清单文件，充分利用 Docker 构建层缓存（业务代码修改时无需重复下载依赖）
COPY go.mod go.sum ./
# 下载项目全部第三方依赖包
RUN go mod download
# 拷贝项目全部源代码到构建目录
COPY . .
# 关闭 CGO 并指定目标系统为 Linux，编译生成零动态库依赖的静态二进制文件 kitchen-server
RUN CGO_ENABLED=0 GOOS=linux go build -o kitchen-server ./cmd/api

# ---------- 第二阶段（运行阶段）：极简生产运行镜像 ----------
# 基于仅约 7MB 的 alpine:latest 镜像，彻底剥离 Go 编译器与源码
FROM alpine:latest
# 指定运行时工作目录
WORKDIR /app
# 设置容器默认时区为东八区（上海），配合 main.go 内嵌的 time/tzdata 确保日志和订单时间准确
ENV TZ=Asia/Shanghai
# 仅从第一阶段 builder 拷贝编译好的单个可执行文件
COPY --from=builder /app/kitchen-server .
# 拷贝默认配置文件（生产编排时会通过只读卷挂载 config.prod.yaml 覆盖此文件）
COPY config.yaml .
# 拷贝前端静态资源目录（HTML/CSS/JS/默认图片）
COPY web ./web
# 预先创建用户图片上传目录，保证容器启动后即可正常写入
RUN mkdir -p ./uploads
# 声明容器对外提供 HTTP 服务的端口（文档化元数据）
EXPOSE 8080
# 以 exec 形式启动后端服务，确保进程作为 PID 1 直接接收 Docker 发送的 SIGTERM 实现 V5 优雅停机
CMD ["./kitchen-server"]
