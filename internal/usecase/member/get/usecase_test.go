package get_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/get"
)

const telegramID = 42

func TestUsecaseExecuteReturnsMember(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	want := model.Member{TelegramID: telegramID, FirstName: "Ada", Active: true}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(telegramID)).Return(want, nil)

	resp, err := get.NewUsecase(repo).Execute(context.Background(), get.Request{TelegramID: telegramID})

	require.NoError(t, err)
	require.Equal(t, want, resp.Member)
}

func TestUsecaseExecutePropagatesNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(telegramID)).Return(model.Member{}, repository.ErrMemberNotFound)

	_, err := get.NewUsecase(repo).Execute(context.Background(), get.Request{TelegramID: telegramID})

	require.ErrorIs(t, err, repository.ErrMemberNotFound)
}
