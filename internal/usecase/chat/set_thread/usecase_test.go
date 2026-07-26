package set_thread_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	setthread "github.com/reddawnairsoft/identity-service/internal/usecase/chat/set_thread"
)

func TestExecuteStoresThread(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	thread := int64(7)
	chats.EXPECT().
		SetThread(gomock.Any(), int64(7)).
		Return(model.Chat{TelegramID: -100500, ThreadID: &thread, Active: true}, nil)

	resp, err := setthread.NewUsecase(chats).Execute(
		context.Background(),
		setthread.Request{ThreadID: 7},
	)

	require.NoError(t, err)
	require.NotNil(t, resp.Chat.ThreadID)
	require.Equal(t, int64(7), *resp.Chat.ThreadID)
}

func TestExecuteRefusesZeroBeforeWriting(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	// No expectation on the store: unusable input must be refused before the
	// chat is touched, and gomock fails the test if it is touched anyway.
	chats := mock.NewMockChatRepository(ctrl)

	_, err := setthread.NewUsecase(chats).Execute(
		context.Background(),
		setthread.Request{ThreadID: 0},
	)

	require.ErrorIs(t, err, model.ErrInvalidThreadID)
}

func TestExecuteRefusesNegativeBeforeWriting(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	_, err := setthread.NewUsecase(chats).Execute(
		context.Background(),
		setthread.Request{ThreadID: -1},
	)

	require.ErrorIs(t, err, model.ErrInvalidThreadID)
}

func TestExecutePropagatesMissingBinding(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		SetThread(gomock.Any(), int64(7)).
		Return(model.Chat{}, repository.ErrChatNotBound)

	_, err := setthread.NewUsecase(chats).Execute(
		context.Background(),
		setthread.Request{ThreadID: 7},
	)

	require.ErrorIs(t, err, repository.ErrChatNotBound)
}
