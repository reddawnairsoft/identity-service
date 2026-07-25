package set_reserved_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	setreserved "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_reserved"
)

func TestExecuteChangesReservation(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetReserved(gomock.Any(), int64(42), true, gomock.Any()).
		Return(model.Member{TelegramID: 42, Active: true, Reserved: true}, nil)

	resp, err := setreserved.NewUsecase(repo).Execute(
		context.Background(),
		setreserved.Request{TelegramID: 42, Reserved: true},
	)

	require.NoError(t, err)
	require.True(t, resp.Member.Reserved)
}

func TestExecuteExemptsOwnerLikeAnyoneElse(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(777)).
		Return(model.Member{TelegramID: 777, Role: model.RoleCreator, Active: true}, nil)
	repo.EXPECT().
		SetReserved(gomock.Any(), int64(777), true, gomock.Any()).
		Return(model.Member{TelegramID: 777, Role: model.RoleCreator, Active: true, Reserved: true}, nil)

	resp, err := setreserved.NewUsecase(repo).Execute(
		context.Background(),
		setreserved.Request{TelegramID: 777, Reserved: true},
	)

	require.NoError(t, err)
	require.True(t, resp.Member.Reserved)
}

func TestExecuteRefusesMemberWhoLeft(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: false}, nil)

	_, err := setreserved.NewUsecase(repo).Execute(
		context.Background(),
		setreserved.Request{TelegramID: 42, Reserved: true},
	)

	require.ErrorIs(t, err, model.ErrMemberInactive)
}

func TestExecutePropagatesMissingMember(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)

	_, err := setreserved.NewUsecase(repo).Execute(
		context.Background(),
		setreserved.Request{TelegramID: 42, Reserved: false},
	)

	require.ErrorIs(t, err, repository.ErrMemberNotFound)
}
