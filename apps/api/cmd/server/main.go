package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gaokao-zhiyuan/internal/config"
	"gaokao-zhiyuan/internal/db"
	ih "gaokao-zhiyuan/internal/http"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // 本地开发用，生产环境建议用容器/平台注入环境变量

	cfg := config.Load()

	gdb, err := db.ConnectMySQL(cfg)
	if err != nil {
		log.Fatalf("mysql connect failed: %v", err)
	}

	router := ih.NewRouter(ih.Deps{
		Config: cfg,
		DB:     gdb,
	})

	srv := &http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	go func() {
		log.Printf("api listening on %s (env=%s)\n", cfg.Addr, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
	log.Println("server exiting")
}
