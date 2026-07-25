package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

func TestEnsureActiveAcceptsMemberInTheRoster(t *testing.T) {
	t.Parallel()

	require.NoError(t, model.Member{TelegramID: 42, Active: true}.EnsureActive())
}

func TestEnsureActiveRefusesMemberWhoLeft(t *testing.T) {
	t.Parallel()

	err := model.Member{TelegramID: 42, Active: false}.EnsureActive()

	require.ErrorIs(t, err, model.ErrMemberInactive)
}
