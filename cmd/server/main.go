package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/image-excel-service/internal/config"
	"github.com/example/image-excel-service/internal/db"
	"github.com/example/image-excel-service/internal/httpserver"
	"github.com/example/image-excel-service/internal/logger"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	_ = godotenv.Load()
	_ = godotenv.Load(".env.example")

	if os.Getenv("JWT_SECRET") == "" {
		defaultSecret := "defaultsecretkey"
		os.Setenv("JWT_SECRET", defaultSecret)
		fmt.Println("[INFO] JWT_SECRET not set. Using default:", defaultSecret)
	}

	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Errorf("config load error: %w", err))
	}

	// Logger
	log := logger.New(cfg.Env)
	defer func() { _ = log.Sync() }()

	if err := os.MkdirAll(cfg.UploadsDir, 0o755); err != nil {
		log.Fatal("failed to create uploads dir", zap.Error(err))
	}

	conn, err := db.Open(cfg)
	if err != nil {
		log.Fatal("database open error", zap.Error(err))
	}
	if err := db.RunMigrations(cfg, conn, log); err != nil {
		log.Fatal("migrations failed", zap.Error(err))
	}

	router := httpserver.NewRouter(cfg, log, conn)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr(),
		Handler:           router,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Sugar().Infow("server starting", "addr", cfg.HTTPAddr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server shutdown error", zap.Error(err))
	}
	log.Info("server stopped")
}
