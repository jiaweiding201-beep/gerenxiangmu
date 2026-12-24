// Package server 负责 HTTP 路由编排、中间件挂载以及服务生命周期管理。
package server

import (
	"time" // 引入时间包，指定限流窗口时长

	"gerenxiangmu/internal/config"     // 引入全局配置
	"gerenxiangmu/internal/controller" // 引入全部业务控制器（含 V7 AIController）
	"gerenxiangmu/internal/middleware" // 引入安全头、白名单 CORS、分级限流、双校验鉴权中间件
	"gerenxiangmu/internal/pkg"        // 引入统一 JSON 响应工具

	"github.com/gin-gonic/gin"     // 引入 Gin Web 框架
	"github.com/redis/go-redis/v9" // 引入 Redis 客户端
	"gorm.io/gorm"                 // 引入 GORM 数据库连接
)

// Handlers 聚合所有 HTTP 业务控制器，避免 SetupRouter 参数列表过长。
type Handlers struct {
	Auth   *controller.AuthController   // 注册、登录、个人信息、V4 退出登录控制器
	Dish   *controller.DishController   // 菜品列表/增删改、V3 点赞/排行、V7 冰箱食材匹配控制器
	Upload *controller.UploadController // V6 加固版图片上传控制器
	Order  *controller.OrderController  // V2/V6 订单下单、查询与并发安全状态流转控制器
	AI     *controller.AIController     // V7 AI 拍照识菜控制器
}

// SetupRouter 装配 V6 安全中间件、静态资源服务以及 V1-V7 全量 /api/v1 接口路由。
func SetupRouter(cfg *config.Config, db *gorm.DB, rdb *redis.Client, h Handlers) *gin.Engine {
	r := gin.Default() // 创建默认 Gin 引擎（含 Logger 与 Panic Recovery 中间件）

	// V6 安全加固：显式配置可信代理列表，防止客户端伪造 X-Forwarded-For 绕过 IP 限流
	if len(cfg.Security.TrustedProxies) > 0 {
		_ = r.SetTrustedProxies(cfg.Security.TrustedProxies)
	} else {
		_ = r.SetTrustedProxies(nil) // 默认不盲信任何未受控的代理头，直接取真实 TCP 对端 IP
	}

	r.Use(middleware.SecurityHeaders())                   // V6：注入 CSP / X-Frame-Options / nosniff 等浏览器纵深安全头
	r.Use(middleware.CORS(cfg.Security.AllowedOrigins))   // V6：白名单跨域校验，替代宽泛 "*"

	// 静态文件托管（单二进制一体部署前端页面、样式、脚本与图片）
	r.Static("/uploads", cfg.Upload.Dir) // 用户上传的菜品图片目录
	r.Static("/assets", "./web/assets")  // 系统内置默认图片目录
	r.Static("/css", "./web/css")        // V8 Apple 极简风样式目录
	r.Static("/js", "./web/js")          // 前端交互脚本目录
	r.StaticFile("/", "./web/index.html") // 根路径返回前端入口 HTML

	// /api/v1 接口根分组：统一挂载全局 IP 限流（每分钟 120 次）
	v1 := r.Group("/api/v1")
	v1.Use(middleware.RateLimitByIPWithScope(rdb, "global", 120, time.Minute))
	{
		// 健康检查接口：探测 MySQL、Redis 实时状态及当前 V7 AI 识菜引擎状态
		v1.GET("/health", func(c *gin.Context) {
			mysqlStatus := "ok"
			sqlDB, err := db.DB()
			if err != nil || sqlDB.Ping() != nil {
				mysqlStatus = "error"
			}
			redisStatus := "ok"
			if rdb.Ping(c.Request.Context()).Err() != nil {
				redisStatus = "error"
			}
			aiMode := "mock"
			if cfg.AI.APIKey != "" && cfg.AI.Provider != "mock" {
				aiMode = cfg.AI.Model
			}
			pkg.Success(c, gin.H{
				"mysql": mysqlStatus,
				"redis": redisStatus,
				"ai":    aiMode,
			})
		})

		// V6 认证高危分组：单独叠加更严格的 IP 限流（默认每分钟 20 次），有效抵御撞库与邀请码爆破
		auth := v1.Group("/auth")
		auth.Use(middleware.RateLimitByIPWithScope(rdb, "auth", cfg.Security.AuthRatePerMinute, time.Minute))
		{
			auth.POST("/register", h.Auth.Register) // 邀请码注册
			auth.POST("/login", h.Auth.Login)       // 登录（含 V6 连续输错 5 次锁定 + V4 Redis 在线态）
		}

		// 公开/半公开菜品查询接口（挂载 OptionalJWTAuth 识别已登录用户以展示私房菜与个人点赞态）
		v1.GET("/dishes", middleware.OptionalJWTAuth(cfg.Auth.JWTSecret, rdb), h.Dish.List)
		v1.GET("/dishes/ranking", middleware.OptionalJWTAuth(cfg.Auth.JWTSecret, rdb), h.Dish.HotRanking)        // V6 隐私隔离热门榜
		v1.GET("/dishes/match", middleware.OptionalJWTAuth(cfg.Auth.JWTSecret, rdb), h.Dish.MatchByIngredients) // V7 按冰箱食材匹配菜谱

		// 受保护路由组：强制执行 V4 JWT + Redis 在线态双校验
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.Auth.JWTSecret, rdb))
		{
			// 账号会话接口
			protected.GET("/auth/me", h.Auth.Me)          // 获取当前登录用户信息
			protected.POST("/auth/logout", h.Auth.Logout) // V4：真退出下线

			// 菜品管理与互动接口
			protected.POST("/dishes", h.Dish.Create)             // 新增私房菜（支持 V7 配料/标签/热量）
			protected.PUT("/dishes/:id", h.Dish.Update)          // 编辑本人私房菜
			protected.DELETE("/dishes/:id", h.Dish.Delete)       // 删除本人私房菜
			protected.POST("/dishes/:id/like", h.Dish.ToggleLike) // V6 归属校验 + Lua 原子点赞

			// 媒体上传与 V7 AI 智能识菜接口
			protected.POST("/upload", h.Upload.UploadImage)           // V6 Magic Bytes + 大小限制图片上传
			protected.POST("/ai/recognize-dish", h.AI.RecognizeDish) // V7 传图自动识别菜名、配料、热量与分类

			// V2/V6 订单闭环接口
			protected.POST("/orders", h.Order.Create)                   // 事务原子下单 + 价格快照
			protected.GET("/orders", h.Order.List)                      // 查询历史订单
			protected.PATCH("/orders/:id/status", h.Order.UpdateStatus) // V6 乐观锁条件更新状态流转
		}
	}

	return r
}
