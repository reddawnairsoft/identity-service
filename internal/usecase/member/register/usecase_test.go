package register_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain"
	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/register"
)

const creatorID = 777

func request() register.Request {
	return register.Request{
		TelegramID: 42,
		Callsign:   "Барс",
		FirstName:  "Иван",
		LastName:   "Петров",
		Username:   "ivan",
	}
}

func TestExecuteRegistersUnknownMemberAsUser(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, domain.ErrMemberNotFound)
	repo.EXPECT().
		Upsert(gomock.Any(), gomock.Cond(func(member model.Member) bool {
			return member.TelegramID == 42 &&
				member.Callsign.Display() == "Барс" &&
				member.Callsign.Normalized() == "барс" &&
				member.Role == model.RoleUser
		}), gomock.Any()).
		Return(model.Member{TelegramID: 42, Role: model.RoleUser, Active: true}, nil)

	resp, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), request())

	require.NoError(t, err)
	require.Equal(t, int64(42), resp.Member.TelegramID)
}

func TestExecuteGivesUnknownOwnerFullControlOnInsert(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	req := request()
	req.TelegramID = creatorID

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(creatorID)).
		Return(model.Member{}, domain.ErrMemberNotFound)
	repo.EXPECT().
		Upsert(gomock.Any(), gomock.Cond(func(member model.Member) bool {
			return member.Role == model.RoleCreator
		}), gomock.Any()).
		Return(model.Member{TelegramID: creatorID, Role: model.RoleCreator, Active: true}, nil)

	resp, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, model.RoleCreator, resp.Member.Role)
}

func TestExecuteLiftsStoredOwnerToFullControlWithOneStamp(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	req := request()
	req.TelegramID = creatorID

	stored := model.Member{TelegramID: creatorID, Role: model.RoleUser, Active: false}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(creatorID)).Return(stored, nil)

	var roleAt time.Time

	repo.EXPECT().
		SetRole(gomock.Any(), int64(creatorID), model.RoleCreator, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ int64, _ model.Role, at time.Time) (model.Member, error) {
			roleAt = at

			return model.Member{TelegramID: creatorID, Role: model.RoleCreator, Active: false}, nil
		})
	repo.EXPECT().
		Upsert(gomock.Any(), gomock.Cond(func(member model.Member) bool {
			return member.Role == model.RoleCreator
		}), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ model.Member, at time.Time) (model.Member, error) {
			require.True(t, at.Equal(roleAt))

			return model.Member{TelegramID: creatorID, Role: model.RoleCreator, Active: true}, nil
		})

	resp, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, model.RoleCreator, resp.Member.Role)
}

func TestExecuteLiftsOwnerEvenWhenRenamingIsRefused(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	req := request()
	req.TelegramID = creatorID

	stored := model.Member{
		TelegramID: creatorID,
		Callsign:   model.RestoreCallsign("Рэмбо", "рэмбо"),
		Role:       model.RoleUser,
		Active:     true,
	}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(creatorID)).Return(stored, nil)

	lifted := stored
	lifted.Role = model.RoleCreator
	repo.EXPECT().
		SetRole(gomock.Any(), int64(creatorID), model.RoleCreator, gomock.Any()).
		Return(lifted, nil)

	_, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), req)

	require.ErrorIs(t, err, domain.ErrCallsignChangeNotAllowed)
}

func TestExecuteLiftsOwnerWhoRegistersWithTheSameCallsign(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	req := request()
	req.TelegramID = creatorID

	stored := model.Member{
		TelegramID: creatorID,
		Callsign:   model.RestoreCallsign("барс", "барс"),
		Role:       model.RoleUser,
		Active:     true,
	}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(creatorID)).Return(stored, nil)

	lifted := stored
	lifted.Role = model.RoleCreator
	repo.EXPECT().
		SetRole(gomock.Any(), int64(creatorID), model.RoleCreator, gomock.Any()).
		Return(lifted, nil)
	repo.EXPECT().
		UpdateProfile(gomock.Any(), int64(creatorID), gomock.Any(), gomock.Any()).
		Return(lifted, nil)

	resp, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, model.RoleCreator, resp.Member.Role)
}

func TestExecuteLeavesOwnerAloneWhenLevelAlreadyHeld(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	req := request()
	req.TelegramID = creatorID

	stored := model.Member{
		TelegramID: creatorID,
		Callsign:   model.RestoreCallsign("Барс", "барс"),
		Role:       model.RoleCreator,
		Active:     true,
	}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(creatorID)).Return(stored, nil)
	repo.EXPECT().
		UpdateProfile(gomock.Any(), int64(creatorID), gomock.Any(), gomock.Any()).
		Return(stored, nil)

	_, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), req)

	require.NoError(t, err)
}

func TestExecuteBringsBackMemberWhoLeftWithNewCallsign(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	stored := model.Member{TelegramID: 42, Role: model.RoleAdmin, Active: false}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(stored, nil)
	repo.EXPECT().
		Upsert(gomock.Any(), gomock.Cond(func(member model.Member) bool {
			return member.Callsign.Normalized() == "барс" && member.Role == model.RoleAdmin
		}), gomock.Any()).
		Return(model.Member{TelegramID: 42, Role: model.RoleAdmin, Active: true}, nil)

	_, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), request())

	require.NoError(t, err)
}

func TestExecuteRefreshesProfileWhenCallsignMatchesInAnyCase(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	stored := model.Member{
		TelegramID: 42,
		Callsign:   model.RestoreCallsign("барс", "барс"),
		Active:     true,
	}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(stored, nil)
	repo.EXPECT().
		UpdateProfile(gomock.Any(), int64(42), model.Profile{
			FirstName: "Иван",
			LastName:  "Петров",
			Username:  "ivan",
		}, gomock.Any()).
		Return(model.Member{TelegramID: 42, Active: true}, nil)

	_, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), request())

	require.NoError(t, err)
}

func TestExecuteRefusesRenamingActiveMember(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	stored := model.Member{
		TelegramID: 42,
		Callsign:   model.RestoreCallsign("Рэмбо", "рэмбо"),
		Active:     true,
	}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(stored, nil)

	_, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), request())

	require.ErrorIs(t, err, domain.ErrCallsignChangeNotAllowed)
}

func TestExecuteRejectsUnusableCallsignBeforeReading(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	req := request()
	req.Callsign = "  "

	_, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), req)

	require.ErrorIs(t, err, model.ErrInvalidCallsign)
}

func TestExecutePropagatesTakenCallsign(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, domain.ErrMemberNotFound)
	repo.EXPECT().
		Upsert(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Member{}, domain.ErrCallsignTaken)

	_, err := register.NewUsecase(repo, creatorID).Execute(context.Background(), request())

	require.ErrorIs(t, err, domain.ErrCallsignTaken)
}
