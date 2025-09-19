package config

import (
	"log"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	HTTPPort          string        `envconfig:"HTTP_PORT" default:"8080"`
	RedisAddr         string        `envconfig:"REDIS_ADDR" default:"localhost:6379"`
	RedisPassword     string        `envconfig:"REDIS_PASSWORD" default:""`
	RedisDB           int           `envconfig:"REDIS_DB" default:"0"`
	CacheTTL   time.Duration `envconfig:"CACHE_TTL" default:"10s"`
	HistoryTTL time.Duration `envconfig:"HISTORY_TTL" default:"86400s"`
}

func LoadConfig() *Config {
	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatalf("Ошибка при загрузке конфигурации: %v", err)
	}
	return &cfg
}