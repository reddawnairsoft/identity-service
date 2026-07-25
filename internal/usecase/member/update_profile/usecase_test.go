package update_profile_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	updateprofile "github.com/reddawnairsoft/identity-service/internal/usecase/member/update_profile"
)

func request() updateprofile.Request {
	return updateprofile.Request{
		TelegramID: 42,
		FirstName:  "Иван",
		LastName:   "Петров",
		Username:   "ivan",
	}
}

func TestExecuteMirrorsProfile(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		UpdateProfile(gomock.Any(), int64(42), model.Profile{
			FirstName: "Иван",
			LastName:  "Петров",
			Username:  "ivan",
		}, gomock.Any()).
		Return(model.Member{TelegramID: 42, FirstName: "Иван", Active: true}, nil)

	resp, err := updateprofile.NewUsecase(repo).Execute(context.Background(), request())

	require.NoError(t, err)
	require.Equal(t, "Иван", resp.Member.FirstName)
}

func TestExecuteMirrorsProfileOfMemberWhoLeft(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: false}, nil)
	repo.EXPECT().
		UpdateProfile(gomock.Any(), int64(42), gomock.Any(), gomock.Any()).
		Return(model.Member{TelegramID: 42, Active: false}, nil)

	_, err := updateprofile.NewUsecase(repo).Execute(context.Background(), request())

	require.NoError(t, err)
}

func TestExecutePropagatesMissingMember(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)

	_, err := updateprofile.NewUsecase(repo).Execute(context.Background(), request())

	require.ErrorIs(t, err, repository.ErrMemberNotFound)
}
