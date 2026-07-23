package get_by_callsign_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	getbycallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/get_by_callsign"
)

func TestUsecaseExecuteLooksUpByComparisonForm(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	want := model.Member{TelegramID: 7, Active: true}
	repo.EXPECT().GetByCallsign(gomock.Any(), "chillguy").Return(want, nil)

	resp, err := getbycallsign.NewUsecase(repo).Execute(
		context.Background(),
		getbycallsign.Request{Callsign: "ChiLLgUy"},
	)

	require.NoError(t, err)
	require.Equal(t, want, resp.Member)
}

func TestUsecaseExecuteRejectsEmptyBeforeRepository(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := getbycallsign.NewUsecase(repo).Execute(
		context.Background(),
		getbycallsign.Request{Callsign: ""},
	)

	require.ErrorIs(t, err, model.ErrInvalidCallsign)
}

func TestUsecaseExecuteRejectsMixedScriptBeforeRepository(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := getbycallsign.NewUsecase(repo).Execute(
		context.Background(),
		getbycallsign.Request{Callsign: "abвг"},
	)

	require.ErrorIs(t, err, model.ErrMixedScriptCallsign)
}
