package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Env           string
	Addr          string
	PublicBaseURL string
	AdminToken    string

	MySQL MySQLConfig

	CORS CORSConfig
}

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	Params   string
}

type CORSConfig struct {
	AllowOrigins []string
}

func Load() Config {
	cfg := Config{
		Env:           getEnv("APP_ENV", "dev"),
		Addr:          getEnv("APP_ADDR", ":8080"),
		PublicBaseURL: getEnv("APP_PUBLIC_BASE_URL", "http://localhost:3000"),
		AdminToken:    getEnv("ADMIN_TOKEN", "devtoken"),
		MySQL: MySQLConfig{
			Host:     getEnv("MYSQL_HOST", "127.0.0.1"),
			Port:     getEnv("MYSQL_PORT", "3306"),
			User:     getEnv("MYSQL_USER", "gaokao"),
			Password: getEnv("MYSQL_PASSWORD", "gaokao"),
			Database: getEnv("MYSQL_DATABASE", "gaokao"),
			Params:   getEnv("MYSQL_PARAMS", "charset=utf8mb4&parseTime=True&loc=Local"),
		},
	}

	cfg.CORS = CORSConfig{
		AllowOrigins: splitComma(getEnv("CORS_ALLOW_ORIGINS", "http://localhost:3000")),
	}

	return cfg
}

func (c Config) MySQLDSN() string {
	// user:pass@tcp(host:port)/db?params
	auth := c.MySQL.User
	if c.MySQL.Password != "" {
		auth = fmt.Sprintf("%s:%s", c.MySQL.User, c.MySQL.Password)
	}
	return fmt.Sprintf("%s@tcp(%s:%s)/%s?%s", auth, c.MySQL.Host, c.MySQL.Port, c.MySQL.Database, c.MySQL.Params)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitComma(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
