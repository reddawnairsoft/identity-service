package list_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/list"
)

const creatorID = 777

func TestUsecaseExecutePropagatesFilter(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	role := model.RoleAdmin
	active := true
	reserved := false

	want := repository.MemberFilter{
		Role:           &role,
		Active:         &active,
		Reserved:       &reserved,
		ExcludeCreator: true,
		CreatorID:      creatorID,
	}
	repo.EXPECT().List(gomock.Any(), want).Return([]model.Member{{TelegramID: 1}}, nil)

	resp, err := list.NewUsecase(repo, creatorID).Execute(context.Background(), list.Request{
		Role:           &role,
		Active:         &active,
		Reserved:       &reserved,
		ExcludeCreator: true,
	})

	require.NoError(t, err)
	require.Len(t, resp.Members, 1)
}

func TestUsecaseExecuteEmptyResultIsNotError(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	want := repository.MemberFilter{CreatorID: creatorID}
	repo.EXPECT().List(gomock.Any(), want).Return(nil, nil)

	resp, err := list.NewUsecase(repo, creatorID).Execute(context.Background(), list.Request{})

	require.NoError(t, err)
	require.Empty(t, resp.Members)
}
