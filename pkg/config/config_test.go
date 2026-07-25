package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/pkg/config"
)

func TestLoadReadsSettings(t *testing.T) {
	t.Setenv("DATABASE_DSN", "postgres://localhost/identity")
	t.Setenv("CREATOR_ID", "777")

	cfg, err := config.Load()

	require.NoError(t, err)
	require.Equal(t, int64(777), cfg.CreatorID)
}

func TestLoadRefusesZeroCreatorID(t *testing.T) {
	t.Setenv("DATABASE_DSN", "postgres://localhost/identity")
	t.Setenv("CREATOR_ID", "0")

	_, err := config.Load()

	require.ErrorIs(t, err, config.ErrInvalidCreatorID)
}

func TestLoadRefusesNegativeCreatorID(t *testing.T) {
	t.Setenv("DATABASE_DSN", "postgres://localhost/identity")
	t.Setenv("CREATOR_ID", "-5")

	_, err := config.Load()

	require.ErrorIs(t, err, config.ErrInvalidCreatorID)
}
