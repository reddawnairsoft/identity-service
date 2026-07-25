package chat

import (
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// singletonConstraint guards the invariant that a single row holds the binding.
const singletonConstraint = "chats_pkey"

// translate turns a storage failure into a domain error. The constraint name
// carries the meaning: the SQLSTATE class alone does not say which uniqueness
// was broken. Anything unrecognised passes through untouched.
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrChatNotBound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == pgerrcode.UniqueViolation &&
		pgErr.ConstraintName == singletonConstraint {
		return repository.ErrChatAlreadyBound
	}

	return err
}
