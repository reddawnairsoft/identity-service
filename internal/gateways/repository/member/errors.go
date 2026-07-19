package member

import (
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/reddawnairsoft/identity-service/internal/domain"
)

// callsignConstraint guards uniqueness of the comparison form of a call sign.
const callsignConstraint = "members_callsign_normalized_key"

// translate turns a storage failure into a domain error. The constraint name
// carries the meaning: the SQLSTATE class alone does not say which uniqueness
// was broken. Anything unrecognised passes through untouched.
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrMemberNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == pgerrcode.UniqueViolation &&
		pgErr.ConstraintName == callsignConstraint {
		return domain.ErrCallsignTaken
	}

	return err
}
