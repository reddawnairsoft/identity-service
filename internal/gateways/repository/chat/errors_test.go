package chat

import (
	"errors"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// errConnectionReset stands in for any failure the translation must not touch.
var errConnectionReset = errors.New("connection reset")

func TestTranslateMapsMissingRow(t *testing.T) {
	t.Parallel()

	require.ErrorIs(t, translate(pgx.ErrNoRows), repository.ErrChatNotBound)
}

func TestTranslateMapsSecondChat(t *testing.T) {
	t.Parallel()

	err := &pgconn.PgError{Code: pgerrcode.UniqueViolation, ConstraintName: "chats_pkey"}

	require.ErrorIs(t, translate(err), repository.ErrChatAlreadyBound)
}

func TestTranslateLeavesOtherConstraintAlone(t *testing.T) {
	t.Parallel()

	err := &pgconn.PgError{Code: pgerrcode.UniqueViolation, ConstraintName: "chats_id_check"}

	assert.Equal(t, error(err), translate(err))
}

func TestTranslateLeavesUnrelatedErrorAlone(t *testing.T) {
	t.Parallel()

	assert.Equal(t, errConnectionReset, translate(errConnectionReset))
}
