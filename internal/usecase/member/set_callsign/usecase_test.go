package set_callsign_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	setcallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_callsign"
)

func TestExecuteAssignsCallsign(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetCallsign(gomock.Any(), int64(42), gomock.Cond(func(callsign model.Callsign) bool {
			return callsign.Display() == "Рэмбо" && callsign.Normalized() == "рэмбо"
		}), gomock.Any()).
		Return(model.Member{TelegramID: 42, Active: true}, nil)

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: "Рэмбо"},
	)

	require.NoError(t, err)
}

func TestExecuteRewritesShownFormOnCaseChange(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	stored := model.Member{
		TelegramID: 42,
		Callsign:   model.RestoreCallsign("Рэмбо", "рэмбо"),
		Active:     true,
	}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(stored, nil)
	repo.EXPECT().
		SetCallsign(gomock.Any(), int64(42), gomock.Cond(func(callsign model.Callsign) bool {
			return callsign.Display() == "РЭМБО"
		}), gomock.Any()).
		Return(model.Member{TelegramID: 42, Active: true}, nil)

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: "РЭМБО"},
	)

	require.NoError(t, err)
}

func TestExecuteRejectsUnusableCallsignBeforeReading(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: ""},
	)

	require.ErrorIs(t, err, model.ErrInvalidCallsign)
}

func TestExecuteRejectsMixedScriptBeforeReading(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: "abвг"},
	)

	require.ErrorIs(t, err, model.ErrMixedScriptCallsign)
}

func TestExecuteRefusesMemberWhoLeft(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: false}, nil)

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: "Рэмбо"},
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

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: "Рэмбо"},
	)

	require.ErrorIs(t, err, repository.ErrMemberNotFound)
}

func TestExecuteNamesInactivityWhenDecisionWasOvertaken(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetCallsign(gomock.Any(), int64(42), gomock.Any(), gomock.Any()).
		Return(model.Member{}, repository.ErrMemberStateChanged)
	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: false}, nil)

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: "Рэмбо"},
	)

	require.ErrorIs(t, err, model.ErrMemberInactive)
	require.NotErrorIs(t, err, repository.ErrMemberNotFound)
}

func TestExecuteReportsClashWhenMemberIsStillActive(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	active := model.Member{TelegramID: 42, Active: true}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(active, nil)
	repo.EXPECT().
		SetCallsign(gomock.Any(), int64(42), gomock.Any(), gomock.Any()).
		Return(model.Member{}, repository.ErrMemberStateChanged)
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(42)).Return(active, nil)

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: "Рэмбо"},
	)

	require.ErrorIs(t, err, repository.ErrMemberStateChanged)
}

func TestExecutePropagatesTakenCallsign(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetCallsign(gomock.Any(), int64(42), gomock.Any(), gomock.Any()).
		Return(model.Member{}, repository.ErrCallsignTaken)

	_, err := setcallsign.NewUsecase(repo).Execute(
		context.Background(),
		setcallsign.Request{TelegramID: 42, Callsign: "Рэмбо"},
	)

	require.ErrorIs(t, err, repository.ErrCallsignTaken)
}
