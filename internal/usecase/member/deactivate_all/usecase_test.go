package deactivate_all_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	deactivateall "github.com/reddawnairsoft/identity-service/internal/usecase/member/deactivate_all"
)

const creatorID = 777

// errStorage stands for a failure the roster reports and this layer only passes
// on.
var errStorage = errors.New("connection refused")

func TestExecuteReportsHowManyLeft(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		DeactivateAll(gomock.Any(), int64(creatorID), gomock.Any()).
		Return(int64(3), nil)

	resp, err := deactivateall.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivateall.Request{},
	)

	require.NoError(t, err)
	require.Equal(t, int64(3), resp.Count)
}

func TestExecuteAcceptsEmptyRoster(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		DeactivateAll(gomock.Any(), int64(creatorID), gomock.Any()).
		Return(int64(0), nil)

	resp, err := deactivateall.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivateall.Request{},
	)

	require.NoError(t, err)
	require.Zero(t, resp.Count)
}

func TestExecutePropagatesStorageFailure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		DeactivateAll(gomock.Any(), int64(creatorID), gomock.Any()).
		Return(int64(0), errStorage)

	_, err := deactivateall.NewUsecase(repo, creatorID).Execute(
		context.Background(),
		deactivateall.Request{},
	)

	require.ErrorIs(t, err, errStorage)
}
