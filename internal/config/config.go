package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort      string
	AppEnv       string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	DBSSLMode    string
	DBMigrateDir string
	LogFile      string
	LogLevel     string
	LogMaxSize   int
	LogMaxAge    int
	LogMaxBackup int
	LogCompress  bool
	CSPDirective string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	cfg := &Config{
		AppPort:      getEnv("APP_PORT", "8080"),
		AppEnv:       getEnv("APP_ENV", "development"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "5432"),
		DBUser:       getEnv("DB_USER", "postgres"),
		DBPassword:   getEnv("DB_PASSWORD", "postgres"),
		DBName:       getEnv("DB_NAME", "gin_template"),
		DBSSLMode:    getEnv("DB_SSLMODE", "disable"),
		DBMigrateDir: getEnv("DB_MIGRATE_DIR", "migrations"),
		LogFile:      getEnv("LOG_FILE", "logs/app.log"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
		LogMaxSize:   getEnvInt("LOG_MAX_SIZE", 100),
		LogMaxAge:    getEnvInt("LOG_MAX_AGE", 30),
		LogMaxBackup: getEnvInt("LOG_MAX_BACKUP", 7),
		LogCompress:  getEnv("LOG_COMPRESS", "true") == "true",
		CSPDirective: getEnv("CSP_DIRECTIVE", ""),
	}

	return cfg, nil
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n := 0
	fmt.Sscanf(v, "%d", &n)
	return n
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
