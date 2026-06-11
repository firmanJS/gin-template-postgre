package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Config struct {
	AppEnv    string
	LogFile   string
	LogLevel  string
	MaxSize   int
	MaxAge    int
	MaxBackup int
	Compress  bool
}

func Init(cfg Config) io.Closer {
	if cfg.LogFile == "" {
		cfg.LogFile = "logs/app.log"
	}

	dir := filepath.Dir(cfg.LogFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create log dir: %v\n", err)
	}

	lj := &lumberjack.Logger{
		Filename:   cfg.LogFile,
		MaxSize:    cfg.MaxSize,
		MaxAge:     cfg.MaxAge,
		MaxBackups: cfg.MaxBackup,
		Compress:   cfg.Compress,
	}

	if cfg.AppEnv == "development" {
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
			ForceColors:   true,
		})
	} else {
		logrus.SetFormatter(&logrus.JSONFormatter{})
	}

	logrus.SetOutput(io.MultiWriter(os.Stdout, lj))

	lvl, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		lvl = logrus.InfoLevel
	}
	logrus.SetLevel(lvl)

	logrus.WithFields(logrus.Fields{
		"file":     cfg.LogFile,
		"env":      cfg.AppEnv,
		"max_mb":   cfg.MaxSize,
		"max_age":  cfg.MaxAge,
		"backups":  cfg.MaxBackup,
		"compress": cfg.Compress,
	}).Info("logger initialized")

	return lj
}
