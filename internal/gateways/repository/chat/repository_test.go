package chat_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/chat"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/mocks"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/sql"
)

// testAt is the moment every write in these tests is dated with, so that the
// stamp reaching the query can be compared instead of merely being present.
var testAt = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func storedChat() sql.Chat {
	return sql.Chat{
		ID:         1,
		TelegramID: -100500,
		ChatType:   "supergroup",
		Title:      "Отряд",
		Active:     true,
		CreatedAt:  time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC),
	}
}

func TestBindStoresChat(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		BindChat(gomock.Any(), gomock.Cond(func(params sql.BindChatParams) bool {
			return params.TelegramID == -100500 &&
				params.ChatType == "supergroup" &&
				params.CreatedAt.Equal(testAt)
		})).
		Return(storedChat(), nil)

	got, err := chat.NewWithQuerier(querier).Bind(context.Background(), model.Chat{
		TelegramID: -100500,
		ChatType:   "supergroup",
		Title:      "Отряд",
	}, testAt)

	require.NoError(t, err)
	assert.Equal(t, int64(-100500), got.TelegramID)
	assert.True(t, got.Active)
}

func TestBindLeavesSingletonConflictAlone(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	pgErr := &pgconn.PgError{Code: pgerrcode.UniqueViolation, ConstraintName: "chats_pkey"}
	querier.EXPECT().
		BindChat(gomock.Any(), gomock.Any()).
		Return(sql.Chat{}, pgErr)

	// Refusing a second chat is decided above this layer, on the state it read;
	// the write itself upserts the singleton row and cannot raise this conflict.
	// Were it ever raised, it would be a fault, not a refusal.
	_, err := chat.NewWithQuerier(querier).Bind(context.Background(), model.Chat{}, testAt)

	require.ErrorIs(t, err, pgErr)
}

func TestGetBoundReturnsChat(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().GetBoundChat(gomock.Any()).Return(storedChat(), nil)

	got, err := chat.NewWithQuerier(querier).GetBound(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "Отряд", got.Title)
	assert.Nil(t, got.ThreadID)
}

func TestGetBoundMapsMissingRow(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().GetBoundChat(gomock.Any()).Return(sql.Chat{}, pgx.ErrNoRows)

	_, err := chat.NewWithQuerier(querier).GetBound(context.Background())

	require.ErrorIs(t, err, repository.ErrChatNotBound)
}

func TestUnbindReturnsCount(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().UnbindChat(gomock.Any()).Return(int64(1), nil)

	count, err := chat.NewWithQuerier(querier).Unbind(context.Background())

	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
}

func TestUnbindReportsNothingToRelease(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().UnbindChat(gomock.Any()).Return(int64(0), nil)

	count, err := chat.NewWithQuerier(querier).Unbind(context.Background())

	require.NoError(t, err)
	assert.Zero(t, count)
}

func TestSetThreadStoresIdentifier(t *testing.T) {
	t.Parallel()

	stored := storedChat()
	thread := int64(7)
	stored.ThreadID = &thread

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().SetThread(gomock.Any(), &thread).Return(stored, nil)

	got, err := chat.NewWithQuerier(querier).SetThread(context.Background(), 7)

	require.NoError(t, err)
	require.NotNil(t, got.ThreadID)
	assert.Equal(t, int64(7), *got.ThreadID)
}

func TestSetThreadMapsMissingBinding(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().SetThread(gomock.Any(), gomock.Any()).Return(sql.Chat{}, pgx.ErrNoRows)

	_, err := chat.NewWithQuerier(querier).SetThread(context.Background(), 7)

	require.ErrorIs(t, err, repository.ErrChatNotBound)
}

func TestClearThreadDropsIdentifier(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().ClearThread(gomock.Any()).Return(storedChat(), nil)

	got, err := chat.NewWithQuerier(querier).ClearThread(context.Background())

	require.NoError(t, err)
	assert.Nil(t, got.ThreadID)
}

func TestUpdateDetailsPassesBothFields(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		UpdateChatDetails(gomock.Any(), gomock.Cond(func(params sql.UpdateChatDetailsParams) bool {
			return params.ChatType == "supergroup" && params.Title == "Новый отряд"
		})).
		Return(storedChat(), nil)

	got, err := chat.NewWithQuerier(querier).
		UpdateDetails(context.Background(), "supergroup", "Новый отряд")

	require.NoError(t, err)
	assert.Equal(t, int64(-100500), got.TelegramID)
}

func TestUpdateDetailsMapsMissingBinding(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		UpdateChatDetails(gomock.Any(), gomock.Any()).
		Return(sql.Chat{}, pgx.ErrNoRows)

	_, err := chat.NewWithQuerier(querier).UpdateDetails(context.Background(), "group", "Отряд")

	require.ErrorIs(t, err, repository.ErrChatNotBound)
}
