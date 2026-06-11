package database

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func Connect(dsn string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	logrus.Info("database connected")

	return db, nil
}

func RunMigrations(db *sqlx.DB, migrateDir string) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		filename TEXT NOT NULL,
		applied_at TIMESTAMP DEFAULT NOW()
	)`); err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	entries, err := os.ReadDir(migrateDir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, f := range files {
		var applied int
		err := db.Get(&applied, `SELECT COUNT(*) FROM schema_migrations WHERE filename = $1`, f)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", f, err)
		}
		if applied > 0 {
			logrus.WithField("migration", f).Info("migration already applied, skipping")
			continue
		}

		content, err := os.ReadFile(filepath.Join(migrateDir, f))
		if err != nil {
			return fmt.Errorf("read migration file %s: %w", f, err)
		}

		statements := strings.Split(string(content), ";")
		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("run migration %s: %w", f, err)
			}
		}

		if _, err := db.Exec(`INSERT INTO schema_migrations (version, filename) VALUES ($1, $2)`,
			len(files), f); err != nil {
			return fmt.Errorf("record migration %s: %w", f, err)
		}

		logrus.WithField("migration", f).Info("migration applied")
	}

	logrus.Info("all migrations up to date")

	return nil
}
