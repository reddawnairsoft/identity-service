package register_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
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

// runInTx builds a transaction manager that hands the work the given roster, so
// that a test observes the same calls the operation makes inside a transaction.
func runInTx(ctrl *gomock.Controller, repo *mock.MockMemberRepository) *mock.MockTxManager {
	tx := mock.NewMockTxManager(ctrl)
	tx.EXPECT().
		Atomic(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, work func(repository.MemberRepository) error) error {
			return work(repo)
		})

	return tx
}

func TestExecuteRegistersUnknownMemberAsUser(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)
	repo.EXPECT().
		Insert(gomock.Any(), gomock.Cond(func(member model.Member) bool {
			return member.TelegramID == 42 &&
				member.Callsign.Display() == "Барс" &&
				member.Callsign.Normalized() == "барс" &&
				member.Role == model.RoleUser
		}), gomock.Any()).
		Return(model.Member{TelegramID: 42, Role: model.RoleUser, Active: true}, nil)

	resp, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), request())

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
		Return(model.Member{}, repository.ErrMemberNotFound)
	repo.EXPECT().
		Insert(gomock.Any(), gomock.Cond(func(member model.Member) bool {
			return member.Role == model.RoleCreator
		}), gomock.Any()).
		Return(model.Member{TelegramID: creatorID, Role: model.RoleCreator, Active: true}, nil)

	resp, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), req)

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
		Reactivate(gomock.Any(), int64(creatorID), gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(
			_ context.Context,
			_ int64,
			_ model.Callsign,
			_ model.Profile,
			at time.Time,
		) (model.Member, error) {
			require.True(t, at.Equal(roleAt))

			return model.Member{TelegramID: creatorID, Role: model.RoleCreator, Active: true}, nil
		})

	resp, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, model.RoleCreator, resp.Member.Role)
}

// The reconciliation is attempted before the call sign is judged, so the refusal
// below does not depend on the level being wrong. What the transaction does with
// the attempted write on a failed path is the manager's concern, not this one's:
// it is discarded.
func TestExecuteReconcilesOwnerLevelBeforeRefusingRename(t *testing.T) {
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

	_, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), req)

	require.ErrorIs(t, err, register.ErrCallsignChangeNotAllowed)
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

	resp, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), req)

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

	_, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), req)

	require.NoError(t, err)
}

func TestExecuteBringsBackMemberWhoLeftWithNewCallsign(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	stored := model.Member{TelegramID: 42, Role: model.RoleAdmin, Active: false}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(stored, nil)
	// The level is not among the arguments, so returning cannot rewrite it — the
	// stored RoleAdmin survives because the write has no way to touch it.
	repo.EXPECT().
		Reactivate(gomock.Any(), int64(42), gomock.Cond(func(callsign model.Callsign) bool {
			return callsign.Normalized() == "барс" && callsign.Display() == "Барс"
		}), model.Profile{FirstName: "Иван", LastName: "Петров", Username: "ivan"}, gomock.Any()).
		Return(model.Member{TelegramID: 42, Role: model.RoleAdmin, Active: true}, nil)

	resp, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), request())

	require.NoError(t, err)
	require.Equal(t, model.RoleAdmin, resp.Member.Role)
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

	_, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), request())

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

	_, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), request())

	require.ErrorIs(t, err, register.ErrCallsignChangeNotAllowed)
}

func TestExecuteRejectsUnusableCallsignBeforeReading(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)

	req := request()
	req.Callsign = "  "

	// No expectation on the manager: unusable input must be refused before a
	// transaction is opened, and gomock fails the test if one is opened anyway.
	tx := mock.NewMockTxManager(ctrl)

	_, err := register.NewUsecase(tx, creatorID).Execute(context.Background(), req)

	require.ErrorIs(t, err, model.ErrInvalidCallsign)
}

func TestExecutePropagatesTakenCallsign(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)
	repo.EXPECT().
		Insert(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Member{}, repository.ErrCallsignTaken)

	_, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), request())

	require.ErrorIs(t, err, repository.ErrCallsignTaken)
}

func TestExecuteReportsOvertakenDecisionOnIdentityConflict(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	// The read said the member is absent; by the time the insert ran, somebody
	// had registered the same person. The write is the only place that finds out.
	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)
	repo.EXPECT().
		Insert(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Member{}, repository.ErrMemberStateChanged)

	_, err := register.NewUsecase(runInTx(ctrl, repo), creatorID).Execute(context.Background(), request())

	require.ErrorIs(t, err, repository.ErrMemberStateChanged)
	require.NotErrorIs(t, err, repository.ErrCallsignTaken)
}
