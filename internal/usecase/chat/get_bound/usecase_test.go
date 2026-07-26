package get_bound_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	getbound "github.com/reddawnairsoft/identity-service/internal/usecase/chat/get_bound"
)

// errStorage stands for a failure of unknown origin, which this layer only
// passes on.
var errStorage = errors.New("connection refused")

func TestExecuteReturnsBoundChat(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		GetBound(gomock.Any()).
		Return(model.Chat{TelegramID: -100500, Title: "Отряд", Active: true}, nil)

	resp, err := getbound.NewUsecase(chats).Execute(context.Background(), getbound.Request{})

	require.NoError(t, err)
	require.Equal(t, "Отряд", resp.Chat.Title)
}

func TestExecuteAnswersWithItsOwnRefusal(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().GetBound(gomock.Any()).Return(model.Chat{}, repository.ErrChatNotBound)

	_, err := getbound.NewUsecase(chats).Execute(context.Background(), getbound.Request{})

	// A read of something absent is not the same fact as a write blocked by
	// absence, and the two answer with different codes; keeping the identities
	// apart is what lets the table tell them apart.
	require.ErrorIs(t, err, getbound.ErrChatNotBound)
	require.NotErrorIs(t, err, repository.ErrChatNotBound)
}

func TestExecutePropagatesStorageFailure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().GetBound(gomock.Any()).Return(model.Chat{}, errStorage)

	_, err := getbound.NewUsecase(chats).Execute(context.Background(), getbound.Request{})

	require.ErrorIs(t, err, errStorage)
	require.NotErrorIs(t, err, getbound.ErrChatNotBound)
}
