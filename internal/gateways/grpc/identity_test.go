package grpc_test

import (
	"context"
	"log/slog"
	"testing"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/reddawnairsoft/identity-service/internal/domain"
	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	appgrpc "github.com/reddawnairsoft/identity-service/internal/gateways/grpc"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/get"
	getbycallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/get_by_callsign"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/list"
)

const svcCreatorID = 777

func newService(repo *mock.MockMemberRepository) *appgrpc.IdentityService {
	log := slog.New(slog.DiscardHandler)

	return appgrpc.NewIdentityService(
		log,
		get.NewUsecase(repo),
		getbycallsign.NewUsecase(repo),
		list.NewUsecase(repo, svcCreatorID),
	)
}

func TestGetMemberReturnsProto(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	member := model.Member{
		TelegramID: 5,
		Callsign:   model.RestoreCallsign("ChillGuy", "chillguy"),
		Role:       model.RoleUser,
		Active:     true,
	}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(5)).Return(member, nil)

	resp, err := newService(repo).GetMember(context.Background(), &identityv1.GetMemberRequest{TelegramId: 5})

	require.NoError(t, err)
	require.Equal(t, "ChillGuy", resp.GetMember().GetCallsign())
}

func TestGetMemberNotFoundMapsToNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(5)).Return(model.Member{}, domain.ErrMemberNotFound)

	_, err := newService(repo).GetMember(context.Background(), &identityv1.GetMemberRequest{TelegramId: 5})

	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestGetMemberByCallsignNormalizesInput(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().GetByCallsign(gomock.Any(), "chillguy").Return(model.Member{TelegramID: 5}, nil)

	_, err := newService(repo).GetMemberByCallsign(
		context.Background(),
		&identityv1.GetMemberByCallsignRequest{Callsign: "ChiLLgUy"},
	)

	require.NoError(t, err)
}

func TestGetMemberByCallsignInvalidInputMapsToInvalidArgument(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := newService(repo).GetMemberByCallsign(
		context.Background(),
		&identityv1.GetMemberByCallsignRequest{Callsign: ""},
	)

	require.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestListMembersEmptyResultIsOK(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, nil)

	resp, err := newService(repo).ListMembers(context.Background(), &identityv1.ListMembersRequest{})

	require.NoError(t, err)
	require.Empty(t, resp.GetMembers())
}

func TestListMembersBadRoleFilterMapsToInvalidArgument(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	bad := identityv1.Role(99)

	_, err := newService(repo).ListMembers(context.Background(), &identityv1.ListMembersRequest{Role: &bad})

	require.Equal(t, codes.InvalidArgument, status.Code(err))
}
