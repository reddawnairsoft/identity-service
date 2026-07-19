package model

import "time"

// Chat is the single chat the roster is bound to.
type Chat struct {
	TelegramID int64
	ChatType   string
	Title      string
	ThreadID   *int64
	Active     bool
	CreatedAt  time.Time
}
