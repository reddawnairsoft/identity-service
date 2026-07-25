package deactivate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain"
	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/deactivate"
)

const creatorID = 777

func TestExecuteMarksMemberAsGone(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		Deactivate(gomock.Any(), int64(42), gomock.Any()).
		Return(model.Member{TelegramID: 42, Active: false}, nil)

	resp, err := deactivate.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivate.Request{TelegramID: 42},
	)

	require.NoError(t, err)
	require.False(t, resp.Member.Active)
}

func TestExecuteProtectsOwnerBeforeReading(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := deactivate.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivate.Request{TelegramID: creatorID},
	)

	require.ErrorIs(t, err, domain.ErrCannotChangeCreator)
}

func TestExecuteRepeatsWithoutWritingWhenAlreadyGone(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	stored := model.Member{TelegramID: 42, Active: false}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(stored, nil)

	resp, err := deactivate.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivate.Request{TelegramID: 42},
	)

	require.NoError(t, err)
	require.Equal(t, stored, resp.Member)
}

func TestExecutePropagatesMissingMember(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, domain.ErrMemberNotFound)

	_, err := deactivate.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivate.Request{TelegramID: 42},
	)

	require.ErrorIs(t, err, domain.ErrMemberNotFound)
}
