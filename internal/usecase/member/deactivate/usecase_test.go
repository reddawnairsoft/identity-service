package deactivate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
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

	require.ErrorIs(t, err, deactivate.ErrCannotDeactivateCreator)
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

func TestExecuteSettlesWhenAnotherWriterGotThereFirst(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	gone := model.Member{TelegramID: 42, Active: false}
	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		Deactivate(gomock.Any(), int64(42), gomock.Any()).
		Return(model.Member{}, repository.ErrMemberStateChanged)
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(gone, nil)

	resp, err := deactivate.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivate.Request{TelegramID: 42},
	)

	require.NoError(t, err)
	require.Equal(t, gone, resp.Member)
}

func TestExecuteReportsClashWhenMemberIsActiveAgain(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	active := model.Member{TelegramID: 42, Active: true}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(active, nil)
	repo.EXPECT().
		Deactivate(gomock.Any(), int64(42), gomock.Any()).
		Return(model.Member{}, repository.ErrMemberStateChanged)
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(active, nil)

	_, err := deactivate.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivate.Request{TelegramID: 42},
	)

	require.ErrorIs(t, err, repository.ErrMemberStateChanged)
}

func TestExecutePropagatesMissingMember(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)

	_, err := deactivate.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivate.Request{TelegramID: 42},
	)

	require.ErrorIs(t, err, repository.ErrMemberNotFound)
}
