// Package server 负责依赖注入装配、HTTP 路由注册以及 V5 生产级优雅停机生命周期管理。
package server

import (
	"context"   // 引入上下文包，控制优雅停机最长宽限超时
	"errors"    // 引入错误判断包，识别主动关闭触发的 http.ErrServerClosed
	"fmt"       // 引入格式化包，拼装监听端口地址
	"log"       // 引入日志包，输出服务启动与停机日志
	"net/http"  // 引入标准 HTTP Server
	"os"        // 引入操作系统信号类型
	"os/signal" // 引入系统信号监听包
	"syscall"   // 引入 SIGINT / SIGTERM 信号常量
	"time"      // 引入时间包，设置 HTTP 超时与停机宽限时长

	"gerenxiangmu/internal/ai"         // 引入 V7 多模态视觉识菜引擎工厂
	"gerenxiangmu/internal/config"     // 引入全局配置对象
	"gerenxiangmu/internal/controller" // 引入全部 HTTP 控制器
	"gerenxiangmu/internal/provider"   // 引入 MySQL 与 Redis 基础设施初始化器
	"gerenxiangmu/internal/repository" // 引入数据仓储层
	"gerenxiangmu/internal/usecase"    // 引入核心业务逻辑层
)

// 服务运行期超时与停机宽限常量（V5/V7 调优：WriteTimeout 放宽至 35s 以完整覆盖视觉大模型 25s 推理周期）。
const (
	httpReadTimeout  = 15 * time.Second // 读取完整 HTTP 请求（含 5MB 图片上传）的超时上限
	httpWriteTimeout = 35 * time.Second // 写出 HTTP 响应的超时上限（兼容 V7 大模型多模态识图耗时）
	shutdownTimeout  = 5 * time.Second  // 收到停机信号后等待在途请求完成的最大宽限时间
)

// Run 完成“基础设施初始化 -> V1-V7 全模块依赖注入 -> 启动 HTTP 服务 -> 监听信号优雅停机”全生命周期管理。
func Run(cfg *config.Config) error {
	// 1. 初始化底层基础设施：MySQL（含连接池调优、V7 表字段平滑迁移与默认菜品）和 Redis
	db, err := provider.NewMySQL(cfg.MySQL)
	if err != nil {
		return err
	}
	rdb, err := provider.NewRedis(cfg.Redis)
	if err != nil {
		return err
	}

	// 2. 分层依赖注入（由底层向顶层逐层组装：Repository/Provider -> Usecase -> Controller）
	userRepo := repository.NewUserRepository(db)
	dishRepo := repository.NewDishRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	visionProvider := ai.NewVisionProvider(cfg.AI) // V7：自动装配 OpenAI 兼容视觉大模型或本地 Mock 演示引擎

	authUsecase := usecase.NewAuthUsecase(userRepo, rdb, cfg.Auth, cfg.Security)        // 含 V4 在线态与 V6 防爆破锁定
	dishUsecase := usecase.NewDishUsecase(dishRepo, rdb)                                // 含 V3 缓存/排行、V6 Lua 原子赞、V7 食材匹配
	orderUsecase := usecase.NewOrderUsecase(orderRepo, dishRepo)                        // 含 V2 事务快照与 V6 乐观锁状态流转
	aiUsecase := usecase.NewAIUsecase(visionProvider, rdb, cfg.AI, cfg.Upload)          // V7：含 SHA-256 缓存与日配额防刷

	handlers := Handlers{
		Auth:   controller.NewAuthController(authUsecase),
		Dish:   controller.NewDishController(dishUsecase),
		Upload: controller.NewUploadController(cfg.Upload.Dir, cfg.Upload.MaxSizeMB),
		Order:  controller.NewOrderController(orderUsecase),
		AI:     controller.NewAIController(aiUsecase, cfg.Upload.MaxSizeMB),
	}

	// 3. 构建 Gin 路由引擎，并包装为支持读写超时与优雅停机的标准 *http.Server
	router := SetupRouter(cfg, db, rdb, handlers)
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  httpReadTimeout,
		WriteTimeout: httpWriteTimeout,
	}

	// 4. 在独立子 goroutine 中启动 HTTP 监听，主 goroutine 阻塞等待系统停机信号
	go func() {
		log.Printf("🍳 香香小厨房 V1-V8 完整版已启动！AI 引擎: [%s] | 访问: http://localhost%s\n", visionProvider.Name(), addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("服务异常退出: %v", err)
		}
	}()

	// 5. V5 优雅停机：捕获终端 Ctrl+C（SIGINT）与容器停止信号（SIGTERM）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("收到停机信号，正在优雅关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	// 先停 HTTP 入口等待在途请求完成，再依次关闭 Redis 与 MySQL 连接池
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("强制关闭 HTTP 服务: %v\n", err)
	}
	_ = rdb.Close()
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}

	log.Println("服务已安全退出！")
	return nil
}
