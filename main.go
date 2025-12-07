package main

import (
	"_go/internal/cache"
	"_go/internal/config"
	"_go/internal/db"
	"_go/internal/logger"
	"_go/internal/models"
	"_go/internal/router"
	"context"
	"net/http"
	"os"
	"time"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.Env)
	ctx := context.Background()
	rds, rdsErr := cache.NewRedis(cfg)
	if rdsErr != nil {
		log.Error("redis_connect_error", rdsErr)
	}
	sqlDB, gErr := db.NewMySQL(cfg)
	if gErr != nil {
		log.Error("mysql_connect_error", gErr)
	}
	if sqlDB != nil {
		_ = sqlDB.AutoMigrate(&models.User{})
	}
	eng := router.New(log, cfg, rds, sqlDB)
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: eng, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	log.Info("server_start", map[string]any{"url": "http://localhost:" + cfg.Port})
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("server_error", err)
		os.Exit(1)
	}
	_ = ctx
}
