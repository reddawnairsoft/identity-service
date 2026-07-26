package unbind_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/unbind"
)

// errStorage stands for a failure of unknown origin, which this layer only
// passes on.
var errStorage = errors.New("connection refused")

func TestExecuteReportsHowManyWereReleased(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().Unbind(gomock.Any()).Return(int64(1), nil)

	resp, err := unbind.NewUsecase(chats).Execute(context.Background(), unbind.Request{})

	require.NoError(t, err)
	require.Equal(t, int64(1), resp.Count)
}

func TestExecuteAcceptsNothingToRelease(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().Unbind(gomock.Any()).Return(int64(0), nil)

	// Nothing to release means the aim is already reached, so this is a success.
	resp, err := unbind.NewUsecase(chats).Execute(context.Background(), unbind.Request{})

	require.NoError(t, err)
	require.Zero(t, resp.Count)
}

func TestExecutePropagatesStorageFailure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().Unbind(gomock.Any()).Return(int64(0), errStorage)

	_, err := unbind.NewUsecase(chats).Execute(context.Background(), unbind.Request{})

	require.ErrorIs(t, err, errStorage)
}
