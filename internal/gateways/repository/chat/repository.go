package chat

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/sql"
)

var _ repository.ChatRepository = (*Repository)(nil)

// Repository stores the single bound chat in PostgreSQL.
type Repository struct {
	queries sql.Querier
}

// NewRepository builds a repository over a connection pool.
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{queries: sql.New(db)}
}

// NewWithQuerier builds a repository over a given query set, whether that set is
// bound to a pool, to a single transaction, or to a stand-in used for testing.
func NewWithQuerier(queries sql.Querier) *Repository {
	return &Repository{queries: queries}
}

// Bind writes the chat to bind, replacing whatever was stored before and
// dropping the topic thread, which belonged to the previous chat.
func (r *Repository) Bind(ctx context.Context, boundChat model.Chat, at time.Time) (model.Chat, error) {
	row, err := r.queries.BindChat(ctx, sql.BindChatParams{
		TelegramID: boundChat.TelegramID,
		ChatType:   boundChat.ChatType,
		Title:      boundChat.Title,
		CreatedAt:  at,
	})
	if err != nil {
		return model.Chat{}, translate(err)
	}

	return toDomain(row), nil
}

// UpdateDetails refreshes the fields mirrored from the chat itself. The binding
// and the topic thread are not among the arguments, so neither can be rewritten
// here.
func (r *Repository) UpdateDetails(ctx context.Context, chatType, title string) (model.Chat, error) {
	row, err := r.queries.UpdateChatDetails(ctx, sql.UpdateChatDetailsParams{
		ChatType: chatType,
		Title:    title,
	})
	if err != nil {
		return model.Chat{}, translate(err)
	}

	return toDomain(row), nil
}

// GetBound returns the currently bound chat.
func (r *Repository) GetBound(ctx context.Context) (model.Chat, error) {
	row, err := r.queries.GetBoundChat(ctx)
	if err != nil {
		return model.Chat{}, translate(err)
	}

	return toDomain(row), nil
}

// Unbind releases the binding and reports how many chats it touched. The row
// stays behind so that rebinding reuses it.
func (r *Repository) Unbind(ctx context.Context) (int64, error) {
	count, err := r.queries.UnbindChat(ctx)
	if err != nil {
		return 0, translate(err)
	}

	return count, nil
}

// SetThread stores the topic thread to post into.
func (r *Repository) SetThread(ctx context.Context, threadID int64) (model.Chat, error) {
	row, err := r.queries.SetThread(ctx, &threadID)
	if err != nil {
		return model.Chat{}, translate(err)
	}

	return toDomain(row), nil
}

// ClearThread drops the stored topic thread.
func (r *Repository) ClearThread(ctx context.Context) (model.Chat, error) {
	row, err := r.queries.ClearThread(ctx)
	if err != nil {
		return model.Chat{}, translate(err)
	}

	return toDomain(row), nil
}
