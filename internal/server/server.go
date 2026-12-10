package server

import (
	"fmt"
	"log"

	"gerenxiangmu/internal/config"
	"gerenxiangmu/internal/controller"
	"gerenxiangmu/internal/provider"
	"gerenxiangmu/internal/repository"
	"gerenxiangmu/internal/usecase"
)

// Run 组装所有模块并启动 HTTP 服务
func Run(cfg *config.Config) error {
	// 1. 初始化基础设施（MySQL + Redis）
	db, err := provider.NewMySQL(cfg.MySQL)
	if err != nil {
		return err
	}
	rdb, err := provider.NewRedis(cfg.Redis)
	if err != nil {
		return err
	}

	// 2. 逐层装配依赖：Repository -> Usecase -> Controller
	userRepo := repository.NewUserRepository(db)
	dishRepo := repository.NewDishRepository(db)

	authUsecase := usecase.NewAuthUsecase(userRepo, rdb, cfg.Auth)
	dishUsecase := usecase.NewDishUsecase(dishRepo)

	handlers := Handlers{
		Auth:   controller.NewAuthController(authUsecase),
		Dish:   controller.NewDishController(dishUsecase),
		Upload: controller.NewUploadController(cfg.Upload.Dir),
	}

	// 3. 注册路由并启动监听
	router := SetupRouter(cfg, db, rdb, handlers)
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("🍳 香香小厨房后端已启动！浏览器打开: http://localhost%s\n", addr)
	return router.Run(addr)
}