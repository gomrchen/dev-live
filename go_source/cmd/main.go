package main

import (
	"context"
	"log"
	"os"

	config "go_source/internal/config"
	"go_source/internal/task"
	wsLib "go_source/library/ws"
	"go_source/router"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/frame/g"
)

func main() {
	if err := config.ValidateSecurity(); err != nil {
		log.Fatalf("security configuration invalid: %v", err)
	}

	// 多节点 WebSocket 广播：WS_BUS=redis 时启用 Redis 总线（发布端），否则单机 no-op
	if os.Getenv("WS_BUS") == "redis" {
		wsLib.SetBus(wsLib.NewRedisBus(os.Getenv("WS_BUS_CHANNEL")))
	}
	wsLib.StartBus()

	s := g.Server()
	router.Register(s)
	task.Register(context.Background())
	s.Run()
}
