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

func TestTranslateLeavesSingletonConflictAlone(t *testing.T) {
	t.Parallel()

	// Binding upserts the singleton row, so a primary-key conflict cannot arise
	// from it. Should one ever appear, it is a fault rather than a refusal and
	// must not be dressed up as one.
	err := &pgconn.PgError{Code: pgerrcode.UniqueViolation, ConstraintName: "chats_pkey"}

	assert.Equal(t, error(err), translate(err))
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
