package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Port       string     `envconfig:"HTTP_PORT"          default:":8080"`
	DBHost     string     `envconfig:"DB_HOST"            default:"localhost"`
	DBPort     string     `envconfig:"DB_PORT"            default:"5432"`
	DBUsername string     `envconfig:"DB_USERNAME"        default:"postgres"`
	DBPassword string     `envconfig:"DB_PASSWORD"        default:"postgres"`
	DBName     string     `envconfig:"DB_NAME"            default:"postgres"`
	LogLevel   slog.Level `envconfig:"LOG_LEVEL" default:"info"`
	SSLMode    string     `envconfig:"SSL_MODE"           default:"disable"`
	Workers    int        `envconfig:"WORKERS" default:"5"`
}

func MustParseConfig() (*Config, error) {
	var c Config
	if err := godotenv.Load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load .env: %s", err)
		}
	}
	if err := envconfig.Process("", &c); err != nil {
		return nil, fmt.Errorf("process envconfig: %s", err)
	}
	return &c, nil
}
