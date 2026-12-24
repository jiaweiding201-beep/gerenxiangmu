// Package provider 负责初始化底层基础设施客户端（MySQL、Redis）。
package provider

import (
	"context" // 引入上下文包，用于控制 Redis 连通性探活的超时时间
	"fmt"     // 引入格式化包，用于包装启动错误上下文
	"log"     // 引入日志包，输出连接成功提示
	"time"    // 引入时间包，设置 Ping 超时时长

	"gerenxiangmu/internal/config" // 引入 Redis 配置结构体

	"github.com/redis/go-redis/v9" // 引入官方主流 Go Redis 客户端 v9
)

// NewRedis 根据配置创建 Redis 客户端并通过 Ping 验证连通性（V3/V4 缓存、点赞、排行榜、在线态、限流的底座）。
func NewRedis(cfg config.RedisConfig) (*redis.Client, error) {
	// 初始化 Redis 客户端实例（内部自带并发安全的连接池，默认按 CPU 核数自动伸缩）
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,     // Redis 服务地址，如 127.0.0.1:6379 或容器名 redis:6379
		Password: cfg.Password, // Redis 认证密码，本地开发默认为空字符串
		DB:       cfg.DB,       // 使用的逻辑数据库编号（0~15），默认 0 号库
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second) // 构造 3 秒超时上下文，防止 Redis 不可达时启动进程无限卡死
	defer cancel()                                                          // 函数返回时立即释放超时上下文底层 timer 资源

	// 主动发送 PING 命令验证网络与认证是否正常（NewClient 本身是惰性建连，必须显式 Ping 才能 fail-fast）
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("连接 Redis 失败（请确认 Docker 里的 Redis 已启动）: %w", err)
	}

	log.Println("[Redis] 连接成功") // 输出启动成功日志
	return rdb, nil               // 返回可全局复用的 Redis 客户端指针
}
