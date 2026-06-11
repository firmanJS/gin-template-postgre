package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fimz/gin-postgre-template/internal/config"
	"github.com/fimz/gin-postgre-template/internal/database"
	"github.com/fimz/gin-postgre-template/internal/pkg/logger"
	"github.com/fimz/gin-postgre-template/internal/transport"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logrus.WithError(err).Fatal("failed to load config")
	}

	logCloser := logger.Init(logger.Config{
		AppEnv:    cfg.AppEnv,
		LogFile:   cfg.LogFile,
		LogLevel:  cfg.LogLevel,
		MaxSize:   cfg.LogMaxSize,
		MaxAge:    cfg.LogMaxAge,
		MaxBackup: cfg.LogMaxBackup,
		Compress:  cfg.LogCompress,
	})
	defer func() {
		if logCloser != nil {
			logCloser.Close()
		}
	}()

	db, err := database.Connect(cfg.DSN())
	if err != nil {
		logrus.WithError(err).Fatal("failed to connect database")
	}
	defer db.Close()

	r := transport.NewRouter(db, cfg)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logrus.WithField("port", cfg.AppPort).Info("server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.WithError(err).Fatal("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.WithError(err).Fatal("server forced to shutdown")
	}

	logrus.Info("server exited gracefully")
}
