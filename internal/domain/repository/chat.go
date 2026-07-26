package repository

import (
	"context"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

//go:generate mockgen -source=chat.go -destination=mock/chat.go -package=mock

// ChatRepository stores the single bound chat.
type ChatRepository interface {
	// Bind writes the chat to bind, replacing whatever was stored before, and
	// dates the row with the given moment.
	Bind(ctx context.Context, chat model.Chat, at time.Time) (model.Chat, error)
	// UpdateDetails refreshes the fields mirrored from the chat itself, leaving
	// the binding and the topic thread as they are.
	UpdateDetails(ctx context.Context, chatType, title string) (model.Chat, error)
	// GetBound returns the currently bound chat.
	GetBound(ctx context.Context) (model.Chat, error)
	// Unbind releases the binding and reports how many chats it touched.
	Unbind(ctx context.Context) (int64, error)
	// SetThread stores the topic thread to post into. The identifier is expected
	// to be positive: zero is indistinguishable from an unset field, and storing
	// it would record absence as a value.
	SetThread(ctx context.Context, threadID int64) (model.Chat, error)
	// ClearThread drops the stored topic thread.
	ClearThread(ctx context.Context) (model.Chat, error)
}
