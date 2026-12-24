// Package main 是香香小厨房后端服务的唯一程序入口（支持 V1-V5 全部特性）。
package main

import (
	"log"             // 引入标准日志包，用于输出启动阶段致命错误
	"net/http"        // 引入标准 HTTP 包，用于为 pprof 诊断服务启动独立本地监听
	_ "net/http/pprof" // V5：匿名导入 pprof，自动向 http.DefaultServeMux 注册 /debug/pprof/* 性能分析路由
	"os"              // 引入操作系统包，检测配置文件路径并在需要时切换工作目录
	_ "time/tzdata"   // V5：将 IANA 时区数据库静态打入二进制，确保在极简 Alpine 容器中也能正确识别 Asia/Shanghai 时区

	"gerenxiangmu/internal/config" // 引入配置加载模块
	"gerenxiangmu/internal/server" // 引入 HTTP 服务装配与优雅停机启动器
)

// pprofAddr 限定 pprof 仅监听本机回环地址，防止线上公网直接访问性能诊断端点造成信息泄露（V5 安全最佳实践）。
const pprofAddr = "127.0.0.1:6061"

// main 负责校正工作目录、异步拉起本地 pprof 监控、加载配置并启动业务 HTTP 服务。
func main() {
	// 若开发者在 cmd/api 目录下直接运行 `go run .`，当前目录找不到 config.yaml，则自动回退两级到项目根目录
	if _, err := os.Stat("config.yaml"); os.IsNotExist(err) {
		_ = os.Chdir("../..")
	}

	// V5：在独立 goroutine 中开启 pprof 性能剖析端口（访问 http://127.0.0.1:6061/debug/pprof/ 查看 CPU/内存/协程堆栈）
	go func() {
		_ = http.ListenAndServe(pprofAddr, nil) // 传入 nil 表示复用挂满 pprof 路由的 http.DefaultServeMux
	}()

	// 读取并解析项目根目录下的 config.yaml 配置文件
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err) // 配置缺失或语法错误时立即终止进程（fail-fast）
	}

	// 装配 MySQL、Redis、各业务模块及路由，并阻塞运行直至收到停机信号优雅退出
	if err := server.Run(cfg); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
