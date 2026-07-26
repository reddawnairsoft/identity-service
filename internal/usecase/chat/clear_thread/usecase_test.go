package clear_thread_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	clearthread "github.com/reddawnairsoft/identity-service/internal/usecase/chat/clear_thread"
)

func TestExecuteDropsThread(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		ClearThread(gomock.Any()).
		Return(model.Chat{TelegramID: -100500, Active: true}, nil)

	resp, err := clearthread.NewUsecase(chats).Execute(
		context.Background(),
		clearthread.Request{},
	)

	require.NoError(t, err)
	require.Nil(t, resp.Chat.ThreadID)
}

func TestExecutePropagatesMissingBinding(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().ClearThread(gomock.Any()).Return(model.Chat{}, repository.ErrChatNotBound)

	_, err := clearthread.NewUsecase(chats).Execute(
		context.Background(),
		clearthread.Request{},
	)

	require.ErrorIs(t, err, repository.ErrChatNotBound)
}
