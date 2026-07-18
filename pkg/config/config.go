// Package config exposes the environment-driven settings of the process.
package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// Config carries every setting read from the environment at startup.
type Config struct {
	ServiceName string `env:"SERVICE_NAME"          envDefault:"identity-service"`
	Env         string `env:"ENV"                   envDefault:"local"`
	LogLevel    string `env:"LOG_LEVEL"             envDefault:"info"`
	GRPCAddress string `env:"GRPC_PORT"             envDefault:":50051"`
	DatabaseDSN string `env:"DATABASE_DSN,required"`
	CreatorID   int64  `env:"CREATOR_ID,required"`
}

// Load reads and validates the configuration, failing fast on missing values.
func Load() (*Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return nil, fmt.Errorf("parse environment: %w", err)
	}

	return &cfg, nil
}
