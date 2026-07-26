package bind_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/bind"
)

// errStorage stands for a failure of unknown origin, which this layer only
// passes on.
var errStorage = errors.New("connection refused")

func request() bind.Request {
	return bind.Request{TelegramID: -100500, ChatType: "supergroup", Title: "Отряд"}
}

func TestExecuteBindsWhenNothingIsBound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().GetBound(gomock.Any()).Return(model.Chat{}, repository.ErrChatNotBound)
	chats.EXPECT().
		Bind(gomock.Any(), gomock.Cond(func(bound model.Chat) bool {
			return bound.TelegramID == -100500 &&
				bound.ChatType == "supergroup" &&
				bound.Title == "Отряд"
		}), gomock.Any()).
		Return(model.Chat{TelegramID: -100500, Active: true}, nil)

	resp, err := bind.NewUsecase(chats).Execute(context.Background(), request())

	require.NoError(t, err)
	require.Equal(t, int64(-100500), resp.Chat.TelegramID)
}

func TestExecuteRefreshesDetailsOfTheSameChat(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	thread := int64(7)
	bound := model.Chat{TelegramID: -100500, Title: "Отряд", ThreadID: &thread, Active: true}
	chats.EXPECT().GetBound(gomock.Any()).Return(bound, nil)
	// Refreshing the title must not go through Bind: that path drops the topic
	// thread, which still belongs to this very chat.
	chats.EXPECT().
		UpdateDetails(gomock.Any(), "supergroup", "Новый отряд").
		Return(model.Chat{TelegramID: -100500, Title: "Новый отряд", ThreadID: &thread, Active: true}, nil)

	req := request()
	req.Title = "Новый отряд"

	resp, err := bind.NewUsecase(chats).Execute(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, "Новый отряд", resp.Chat.Title)
	require.NotNil(t, resp.Chat.ThreadID)
}

func TestExecuteRefusesAnotherChat(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		GetBound(gomock.Any()).
		Return(model.Chat{TelegramID: -100999, Active: true}, nil)

	_, err := bind.NewUsecase(chats).Execute(context.Background(), request())

	require.ErrorIs(t, err, bind.ErrChatAlreadyBound)
}

func TestExecutePropagatesReadFailure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().GetBound(gomock.Any()).Return(model.Chat{}, errStorage)

	_, err := bind.NewUsecase(chats).Execute(context.Background(), request())

	require.ErrorIs(t, err, errStorage)
}

func TestExecutePropagatesWriteFailure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().GetBound(gomock.Any()).Return(model.Chat{}, repository.ErrChatNotBound)
	chats.EXPECT().Bind(gomock.Any(), gomock.Any(), gomock.Any()).Return(model.Chat{}, errStorage)

	_, err := bind.NewUsecase(chats).Execute(context.Background(), request())

	require.ErrorIs(t, err, errStorage)
}

func TestExecutePropagatesRefreshFailure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		GetBound(gomock.Any()).
		Return(model.Chat{TelegramID: -100500, Active: true}, nil)
	chats.EXPECT().
		UpdateDetails(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Chat{}, errStorage)

	_, err := bind.NewUsecase(chats).Execute(context.Background(), request())

	require.ErrorIs(t, err, errStorage)
}

func TestExecuteRefusesWhenBindingWasReleasedMeanwhile(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		GetBound(gomock.Any()).
		Return(model.Chat{TelegramID: -100500, Active: true}, nil)
	// The refresh carries no condition, so it lands on a row released in the
	// meantime and comes back inactive. Answering with it would report a binding
	// that no longer holds.
	chats.EXPECT().
		UpdateDetails(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Chat{TelegramID: -100500, Active: false}, nil)

	_, err := bind.NewUsecase(chats).Execute(context.Background(), request())

	require.ErrorIs(t, err, repository.ErrChatNotBound)
}
