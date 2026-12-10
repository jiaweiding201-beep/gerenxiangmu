package server

import (
	"gerenxiangmu/internal/config"
	"gerenxiangmu/internal/controller"
	"gerenxiangmu/internal/middleware"
	"gerenxiangmu/internal/pkg"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Handlers struct {
	Auth   *controller.AuthController
	Dish   *controller.DishController
	Upload *controller.UploadController
}

func SetupRouter(cfg *config.Config, db *gorm.DB, rdb *redis.Client, h Handlers) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	// 1. 托管静态前端页面和图片（浏览器直接打开 http://localhost:8080 就能看到网页！）
	r.Static("/uploads", cfg.Upload.Dir)
	r.Static("/assets", "./web/assets")
	r.Static("/css", "./web/css")
	r.Static("/js", "./web/js")
	r.StaticFile("/", "./web/index.html")

	// 2. API v1 接口分组
	v1 := r.Group("/api/v1")
	{
		// 健康检查（检查 MySQL 和 Redis 是否正常）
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
			pkg.Success(c, gin.H{"mysql": mysqlStatus, "redis": redisStatus})
		})

		// 公开认证接口（不需要登录）
		auth := v1.Group("/auth")
		{
			auth.POST("/register", h.Auth.Register)
			auth.POST("/login", h.Auth.Login)
		}

		// 菜品列表：可选鉴权（游客看默认菜，登录用户看默认菜+自己加的菜）
		v1.GET("/dishes", middleware.OptionalJWTAuth(cfg.Auth.JWTSecret), h.Dish.List)

		// 需要登录鉴权的接口
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.Auth.JWTSecret))
		{
			protected.GET("/auth/me", h.Auth.Me)
			protected.POST("/dishes", h.Dish.Create)
			protected.DELETE("/dishes/:id", h.Dish.Delete)
			protected.POST("/upload", h.Upload.UploadImage)
		}
	}

	return r
}