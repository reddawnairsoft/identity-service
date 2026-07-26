package model

import (
	"fmt"
	"time"
)

// Chat is the single chat the roster is bound to.
type Chat struct {
	TelegramID int64
	ChatType   string
	Title      string
	ThreadID   *int64
	Active     bool
	CreatedAt  time.Time
}

// ValidateThreadID refuses an identifier that cannot belong to a topic thread.
// Thread identifiers are positive, and zero is indistinguishable from an unset
// field, so storing it would record absence as a value.
func ValidateThreadID(threadID int64) error {
	if threadID <= 0 {
		return fmt.Errorf("%w: %d", ErrInvalidThreadID, threadID)
	}

	return nil
}
