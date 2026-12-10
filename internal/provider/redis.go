package provider

import (
	"context"
	"fmt"
	"log"
	"time"

	"gerenxiangmu/internal/config"

	"github.com/redis/go-redis/v9"
)

// NewRedis 初始化 Redis 连接
func NewRedis(cfg config.RedisConfig) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("连接 Redis 失败（请确认 Docker 里的 Redis 已启动）: %w", err)
	}

	log.Println("[Redis] 连接成功")
	return rdb, nil
}