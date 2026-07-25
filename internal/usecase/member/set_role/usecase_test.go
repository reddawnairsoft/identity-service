package set_role_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	setrole "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_role"
)

const creatorID = 777

func TestExecuteChangesRole(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetRole(gomock.Any(), int64(42), model.RoleAdmin, gomock.Any()).
		Return(model.Member{TelegramID: 42, Role: model.RoleAdmin, Active: true}, nil)

	resp, err := setrole.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		setrole.Request{TelegramID: 42, Role: model.RoleAdmin},
	)

	require.NoError(t, err)
	require.Equal(t, model.RoleAdmin, resp.Member.Role)
}

func TestExecuteProtectsOwnerBeforeReading(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := setrole.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		setrole.Request{TelegramID: creatorID, Role: model.RoleUser},
	)

	require.ErrorIs(t, err, setrole.ErrCannotChangeCreator)
}

func TestExecuteRefusesToGrantFullControl(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := setrole.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		setrole.Request{TelegramID: 42, Role: model.RoleCreator},
	)

	require.ErrorIs(t, err, setrole.ErrCannotAssignCreator)
}

func TestExecuteRefusesLevelOutsideTheDefinedSet(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := setrole.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		setrole.Request{TelegramID: 42, Role: model.RoleUnknown},
	)

	require.ErrorIs(t, err, model.ErrInvalidRole)
}

func TestExecuteRefusesMemberWhoLeft(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: false}, nil)

	_, err := setrole.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		setrole.Request{TelegramID: 42, Role: model.RoleAdmin},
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

	_, err := setrole.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		setrole.Request{TelegramID: 42, Role: model.RoleAdmin},
	)

	require.ErrorIs(t, err, repository.ErrMemberNotFound)
}
