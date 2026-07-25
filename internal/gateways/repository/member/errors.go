package member

import (
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// callsignConstraint guards uniqueness of the comparison form of a call sign.
const callsignConstraint = "members_callsign_normalized_key"

// translate turns a storage failure into a domain error. The constraint name
// carries the meaning: the SQLSTATE class alone does not say which uniqueness
// was broken. Anything unrecognised passes through untouched.
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrMemberNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == pgerrcode.UniqueViolation &&
		pgErr.ConstraintName == callsignConstraint {
		return repository.ErrCallsignTaken
	}

	return err
}

// translateGuardedWrite turns a storage failure of a write that carries its own
// condition into a domain error. Matching no row means the condition stopped
// holding between the decision and the write, which is a different fact from the
// member being absent; collapsing the two would report a missing member about
// one that is plainly there.
func translateGuardedWrite(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrMemberStateChanged
	}

	return translate(err)
}
