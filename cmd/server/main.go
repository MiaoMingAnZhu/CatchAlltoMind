// cmd/server/main.go
package main

import (
	"fmt"
	"log"

	"github.com/CatchAlltoMind/internal/api"
	"github.com/CatchAlltoMind/internal/config"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化 API 服务器
	server := api.NewServer(cfg)

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("服务器启动在 http://localhost%s", addr)
	if err := server.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
