# 云服务器部署用 Dockerfile（在 1Panel / 宝塔面板的 Docker 界面直接构建）
FROM golang:alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
ENV GOTOOLCHAIN=auto
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o kitchen-server ./cmd/api

FROM alpine:latest
WORKDIR /app
RUN apk add --no-cache tzdata ca-certificates
ENV TZ=Asia/Shanghai
COPY --from=builder /app/kitchen-server .
COPY config.yaml .
COPY web ./web
RUN mkdir -p ./uploads
EXPOSE 8080
CMD ["./kitchen-server"]
