package main

import (
	"github.com/fimz/gin-postgre-template/internal/config"
	"github.com/fimz/gin-postgre-template/internal/database"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logrus.WithError(err).Fatal("failed to load config")
	}

	db, err := database.Connect(cfg.DSN())
	if err != nil {
		logrus.WithError(err).Fatal("failed to connect database")
	}
	defer db.Close()

	if err := database.RunMigrations(db, cfg.DBMigrateDir); err != nil {
		logrus.WithError(err).Fatal("failed to run migrations")
	}
}
