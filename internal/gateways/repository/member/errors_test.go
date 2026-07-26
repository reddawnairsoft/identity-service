package member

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

	require.ErrorIs(t, translate(pgx.ErrNoRows), repository.ErrMemberNotFound)
}

func TestTranslateMapsCallsignConflict(t *testing.T) {
	t.Parallel()

	err := &pgconn.PgError{
		Code:           pgerrcode.UniqueViolation,
		ConstraintName: "members_callsign_normalized_key",
	}

	require.ErrorIs(t, translate(err), repository.ErrCallsignTaken)
}

func TestTranslateMapsIdentityConflict(t *testing.T) {
	t.Parallel()

	err := &pgconn.PgError{
		Code:           pgerrcode.UniqueViolation,
		ConstraintName: "members_pkey",
	}

	// The row was absent when the decision was made and is there now, which is a
	// clash rather than a taken call sign.
	require.ErrorIs(t, translate(err), repository.ErrMemberStateChanged)
	require.NotErrorIs(t, translate(err), repository.ErrCallsignTaken)
}

func TestTranslateLeavesOtherConstraintAlone(t *testing.T) {
	t.Parallel()

	err := &pgconn.PgError{
		Code:           pgerrcode.UniqueViolation,
		ConstraintName: "members_some_future_key",
	}

	assert.Equal(t, error(err), translate(err))
}

func TestTranslateLeavesOtherCodeAlone(t *testing.T) {
	t.Parallel()

	err := &pgconn.PgError{
		Code:           pgerrcode.CheckViolation,
		ConstraintName: "members_callsign_normalized_key",
	}

	assert.Equal(t, error(err), translate(err))
}

func TestTranslateLeavesUnrelatedErrorAlone(t *testing.T) {
	t.Parallel()

	assert.Equal(t, errConnectionReset, translate(errConnectionReset))
}
