package chat

import (
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// translate turns a storage failure into a domain error. A singleton row that
// matches nothing means no chat is bound, whether one was bound earlier or never
// at all. Anything unrecognised passes through untouched.
func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrChatNotBound
	}

	return err
}
