package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

func TestValidateThreadIDAcceptsPositive(t *testing.T) {
	t.Parallel()

	require.NoError(t, model.ValidateThreadID(1))
	require.NoError(t, model.ValidateThreadID(9_223_372_036_854_775_807))
}

func TestValidateThreadIDRefusesZero(t *testing.T) {
	t.Parallel()

	// Zero is what an unset field looks like on the wire, so it is absence
	// pretending to be a value.
	require.ErrorIs(t, model.ValidateThreadID(0), model.ErrInvalidThreadID)
}

func TestValidateThreadIDRefusesNegative(t *testing.T) {
	t.Parallel()

	require.ErrorIs(t, model.ValidateThreadID(-1), model.ErrInvalidThreadID)
}
