// Package middleware 定义挂接在 Gin 路由上的横切中间件。
package middleware

import (
	"fmt"      // 引入格式化包，拼接客户端 IP 与场景分组对应的限流 Key
	"net/http" // 引入标准 HTTP 状态码（429 Too Many Requests）
	"time"     // 引入时间包，用于接收时间窗口长度

	"gerenxiangmu/internal/constant" // 引入 429 业务错误码常量
	"gerenxiangmu/internal/pkg"      // 引入统一 JSON 响应结构

	"github.com/gin-gonic/gin"     // 引入 Gin Web 框架
	"github.com/redis/go-redis/v9" // 引入 Redis 客户端执行 Lua 脚本
)

// rateLimitKeyFmt 为基于“业务场景 + 客户端 IP”的限流计数器 Key 模板（V6 升级支持分级限流）。
// 示例：全局接口使用 kitchen:ratelimit:global:127.0.0.1，登录注册使用 kitchen:ratelimit:auth:127.0.0.1。
const rateLimitKeyFmt = "kitchen:ratelimit:%s:%s"

// rateLimitLua 是 V4/V6 固定窗口限流的 Redis + Lua 原子脚本。
// 为什么必须用 Lua 而不是两条独立命令？避免 INCR 后进程崩溃导致 EXPIRE 丢失，造成该 IP 永久被限流死锁。
var rateLimitLua = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])      -- 原子地将当前 IP 的访问计数 +1（Key 不存在时自动初始化为 1）
if current == 1 then                             -- 仅在窗口内第一次请求时设置过期时间，固定窗口时长
    redis.call("EXPIRE", KEYS[1], ARGV[1])       -- 设置 Key 在 ARGV[1] 秒后自动过期清零，开启下一个统计窗口
end
return current                                   -- 返回当前窗口内累计请求次数给 Go 侧判断是否超限
`)

// RateLimitByIP 保持 V4 兼容签名，默认挂在 "global" 限流分组下。
func RateLimitByIP(rdb *redis.Client, limit int64, window time.Duration) gin.HandlerFunc {
	return RateLimitByIPWithScope(rdb, "global", limit, window) // 委托给支持分组的 V6 限流中间件
}

// RateLimitByIPWithScope 返回一个按业务场景隔离的 Redis + Lua 原子 IP 限流中间件（V6 分级限流）。
// 例如：全局读接口每分钟 120 次，高危登录/注册接口单独收紧到每分钟 20 次，防止撞库和邀请码爆破。
func RateLimitByIPWithScope(rdb *redis.Client, scope string, limit int64, window time.Duration) gin.HandlerFunc {
	windowSeconds := int(window.Seconds()) // 将时间窗口转换为整数秒
	if windowSeconds <= 0 {
		windowSeconds = 60 // 防御性兜底为 60 秒
	}
	if scope == "" {
		scope = "global" // 未传分组名时默认归入 global
	}

	return func(c *gin.Context) {
		if rdb == nil { // 未初始化 Redis 时直接放行
			c.Next()
			return
		}

		key := fmt.Sprintf(rateLimitKeyFmt, scope, c.ClientIP()) // 构造“分组 + 客户端真实 IP”独立限流键
		// 执行 Lua 原子脚本（go-redis 内部自动复用 EVALSHA 缓存，减少带宽消耗）
		count, err := rateLimitLua.Run(c.Request.Context(), rdb, []string{key}, windowSeconds).Int64()
		if err != nil {
			c.Next() // Fail-Open 降级策略：Redis 短暂异常时不阻断主业务流量
			return
		}

		if count > limit { // 超过该分组在当前时间窗口内的最大请求次数，立即拦截
			c.JSON(http.StatusTooManyRequests, pkg.Response{
				Code: constant.CodeTooMany, // 返回业务码 429
				Msg:  "操作太频繁啦，请稍后再试～",
			})
			c.Abort() // 终止请求链
			return
		}

		c.Next() // 未超限，放行
	}
}
