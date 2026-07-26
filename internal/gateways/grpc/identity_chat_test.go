package grpc_test

import (
	"context"
	"testing"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
)

func TestBindChatReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().GetBound(gomock.Any()).Return(model.Chat{}, repository.ErrChatNotBound)
	chats.EXPECT().
		Bind(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Chat{TelegramID: -100500, ChatType: "supergroup", Title: "Отряд", Active: true}, nil)

	resp, err := newService(repo, chats).BindChat(context.Background(), &identityv1.BindChatRequest{
		TelegramId: -100500,
		ChatType:   "supergroup",
		Title:      "Отряд",
	})

	require.NoError(t, err)
	require.Equal(t, "Отряд", resp.GetChat().GetTitle())
}

func TestBindChatAnotherChatMapsToAlreadyExists(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		GetBound(gomock.Any()).
		Return(model.Chat{TelegramID: -100999, Active: true}, nil)

	_, err := newService(repo, chats).BindChat(context.Background(), &identityv1.BindChatRequest{
		TelegramId: -100500,
	})

	require.Equal(t, codes.AlreadyExists, status.Code(err))
}

func TestBindChatSameChatKeepsThread(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	thread := int64(7)
	chats.EXPECT().
		GetBound(gomock.Any()).
		Return(model.Chat{TelegramID: -100500, ThreadID: &thread, Active: true}, nil)
	chats.EXPECT().
		UpdateDetails(gomock.Any(), "supergroup", "Новый отряд").
		Return(model.Chat{TelegramID: -100500, Title: "Новый отряд", ThreadID: &thread, Active: true}, nil)

	resp, err := newService(repo, chats).BindChat(context.Background(), &identityv1.BindChatRequest{
		TelegramId: -100500,
		ChatType:   "supergroup",
		Title:      "Новый отряд",
	})

	require.NoError(t, err)
	require.Equal(t, int64(7), resp.GetChat().GetThreadId())
}

func TestUnbindChatReturnsCount(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().Unbind(gomock.Any()).Return(int64(1), nil)

	resp, err := newService(repo, chats).UnbindChat(context.Background(), &identityv1.UnbindChatRequest{})

	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetUnboundCount())
}

func TestGetBoundChatReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		GetBound(gomock.Any()).
		Return(model.Chat{TelegramID: -100500, Title: "Отряд", Active: true}, nil)

	resp, err := newService(repo, chats).GetBoundChat(context.Background(), &identityv1.GetBoundChatRequest{})

	require.NoError(t, err)
	require.Equal(t, int64(-100500), resp.GetChat().GetTelegramId())
}

func TestGetBoundChatMissingMapsToNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().GetBound(gomock.Any()).Return(model.Chat{}, repository.ErrChatNotBound)

	_, err := newService(repo, chats).GetBoundChat(context.Background(), &identityv1.GetBoundChatRequest{})

	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestSetThreadReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	thread := int64(7)
	chats.EXPECT().
		SetThread(gomock.Any(), int64(7)).
		Return(model.Chat{TelegramID: -100500, ThreadID: &thread, Active: true}, nil)

	resp, err := newService(repo, chats).SetThread(context.Background(), &identityv1.SetThreadRequest{
		ThreadId: 7,
	})

	require.NoError(t, err)
	require.Equal(t, int64(7), resp.GetChat().GetThreadId())
}

func TestSetThreadZeroMapsToInvalidArgument(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	_, err := newService(repo, chats).SetThread(context.Background(), &identityv1.SetThreadRequest{
		ThreadId: 0,
	})

	require.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestSetThreadWithoutBindingMapsToFailedPrecondition(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		SetThread(gomock.Any(), int64(7)).
		Return(model.Chat{}, repository.ErrChatNotBound)

	_, err := newService(repo, chats).SetThread(context.Background(), &identityv1.SetThreadRequest{
		ThreadId: 7,
	})

	require.Equal(t, codes.FailedPrecondition, status.Code(err))
}

func TestClearThreadReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().
		ClearThread(gomock.Any()).
		Return(model.Chat{TelegramID: -100500, Active: true}, nil)

	resp, err := newService(repo, chats).ClearThread(context.Background(), &identityv1.ClearThreadRequest{})

	require.NoError(t, err)
	require.Nil(t, resp.GetChat().ThreadId)
}

func TestClearThreadMasksStorageFailure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)
	chats := mock.NewMockChatRepository(ctrl)

	chats.EXPECT().ClearThread(gomock.Any()).Return(model.Chat{}, errStorage)

	_, err := newService(repo, chats).ClearThread(context.Background(), &identityv1.ClearThreadRequest{})

	require.Equal(t, codes.Internal, status.Code(err))
	require.NotContains(t, status.Convert(err).Message(), "connection refused")
}
