package main

import (
	"log"
	"os"
	_ "time/tzdata"

	"gerenxiangmu/internal/config"
	"gerenxiangmu/internal/server"
)

func main() {
	// 如果在 VS Code 里直接从 cmd/api 目录点调试，自动切回项目根目录，避免找不到 config.yaml 和 web/
	if _, err := os.Stat("config.yaml"); os.IsNotExist(err) {
		_ = os.Chdir("../..")
	}

	// 1. 读取项目根目录的 config.yaml
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 2. 启动后端服务
	if err := server.Run(cfg); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}