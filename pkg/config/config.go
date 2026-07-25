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

	// A required variable is only asserted to be present, and an unset Telegram
	// identity reads as zero on the wire. Left unchecked, a zero here would make
	// every request that omits an identity look like it came from the owner.
	if cfg.CreatorID <= 0 {
		return nil, fmt.Errorf("%w: %d", ErrInvalidCreatorID, cfg.CreatorID)
	}

	return &cfg, nil
}
