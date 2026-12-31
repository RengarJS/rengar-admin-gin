package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"rengari-admin-gin/internal/config"
	"rengari-admin-gin/internal/database"
	jwtutil "rengari-admin-gin/internal/pkg/jwt"
	"rengari-admin-gin/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ 加载配置失败: %v", err)
	}
	log.Printf("🚀 Current environment: %s (server.mode=%s)", cfg.Env, cfg.Server.Mode)

	db, err := database.NewMySQL(cfg.Database)
	if err != nil {
		log.Fatalf("❌ MySQL 连接失败: %v", err)
	}
	log.Printf("✅ MySQL 连接成功: %s:%d/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.Database)

	redisClient := database.NewRedis(cfg.Redis)
	defer redisClient.Close()

	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	if err := redisClient.Ping(pingCtx); err != nil {
		log.Printf("❌ Redis 连接失败: %v（请检查 Redis 服务是否正常运行）", err)
	} else {
		log.Printf("✅ Redis 连接成功: %s:%d (DB %d)", cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.DB)
	}
	cancelPing()

	jwtManager, err := jwtutil.NewManager(cfg.JWT, redisClient)
	if err != nil {
		log.Fatalf("❌ 初始化 JWT 管理器失败: %v", err)
	}

	engine, _ := router.New(cfg.Server.Mode, router.Dependencies{
		DB:         db,
		Redis:      redisClient,
		JWTManager: jwtManager,
	})

	srv := &http.Server{
		Addr:              cfg.Server.Addr(),
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("🌐 Server listening on http://%s", cfg.Server.Addr())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("❌ HTTP 服务启动失败: %v", err)
		}
	}()

	quitCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-quitCtx.Done()

	log.Println("🛑 Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("⚠️ Server forced to shutdown: %v", err)
	}
}
