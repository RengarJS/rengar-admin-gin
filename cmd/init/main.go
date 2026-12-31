package main

import (
	"context"
	"flag"
	"log"

	"rengari-admin-gin/internal/config"
	"rengari-admin-gin/internal/database"
	"rengari-admin-gin/internal/initcmd"
	jwtutil "rengari-admin-gin/internal/pkg/jwt"
	"rengari-admin-gin/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {
	task := flag.String("task", "", "初始化任务: sync_data | sync_api | sync_user")
	flag.Parse()

	if *task == "" {
		log.Fatal("请通过 -task 指定任务名：sync_data | sync_api | sync_user")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	ctx := context.Background()

	switch *task {
	case "sync_data":
		if err := initcmd.SyncData(cfg); err != nil {
			log.Fatalf("sync_data 执行失败: %v", err)
		}
	case "sync_api":
		db, err := database.NewMySQL(cfg.Database)
		if err != nil {
			log.Fatalf("MySQL 连接失败: %v", err)
		}
		redisClient := database.NewRedis(cfg.Redis)
		defer redisClient.Close()
		jwtManager, err := jwtutil.NewManager(cfg.JWT, redisClient)
		if err != nil {
			log.Fatalf("初始化 JWT 管理器失败: %v", err)
		}
		_, routes := router.New(gin.ReleaseMode, router.Dependencies{
			DB:         db,
			Redis:      redisClient,
			JWTManager: jwtManager,
		})
		if err := initcmd.SyncAPI(ctx, db, routes); err != nil {
			log.Fatalf("sync_api 执行失败: %v", err)
		}
	case "sync_user":
		db, err := database.NewMySQL(cfg.Database)
		if err != nil {
			log.Fatalf("MySQL 连接失败: %v", err)
		}
		if err := initcmd.SyncUser(ctx, db); err != nil {
			log.Fatalf("sync_user 执行失败: %v", err)
		}
	default:
		log.Fatalf("未知任务 %q，可选值：sync_data | sync_api | sync_user", *task)
	}
}
