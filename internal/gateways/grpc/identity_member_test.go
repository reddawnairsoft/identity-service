package grpc_test

import (
	"context"
	"testing"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
)

func TestGetMemberReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	member := model.Member{
		TelegramID: 5,
		Callsign:   model.RestoreCallsign("ChillGuy", "chillguy"),
		Role:       model.RoleUser,
		Active:     true,
	}
	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(5)).Return(member, nil)

	resp, err := newMemberService(ctrl, repo).GetMember(context.Background(), &identityv1.GetMemberRequest{TelegramId: 5})

	require.NoError(t, err)
	require.Equal(t, "ChillGuy", resp.GetMember().GetCallsign())
}

func TestGetMemberNotFoundMapsToNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(5)).Return(model.Member{}, repository.ErrMemberNotFound)

	_, err := newMemberService(ctrl, repo).GetMember(context.Background(), &identityv1.GetMemberRequest{TelegramId: 5})

	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestGetMemberByCallsignNormalizesInput(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().GetByCallsign(gomock.Any(), "chillguy").Return(model.Member{TelegramID: 5}, nil)

	_, err := newMemberService(ctrl, repo).GetMemberByCallsign(
		context.Background(),
		&identityv1.GetMemberByCallsignRequest{Callsign: "ChiLLgUy"},
	)

	require.NoError(t, err)
}

func TestGetMemberByCallsignInvalidInputMapsToInvalidArgument(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := newMemberService(ctrl, repo).GetMemberByCallsign(
		context.Background(),
		&identityv1.GetMemberByCallsignRequest{Callsign: ""},
	)

	require.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestListMembersEmptyResultIsOK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, nil)

	resp, err := newMemberService(ctrl, repo).ListMembers(context.Background(), &identityv1.ListMembersRequest{})

	require.NoError(t, err)
	require.Empty(t, resp.GetMembers())
}

func TestListMembersBadRoleFilterMapsToInvalidArgument(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	bad := identityv1.Role(99)

	_, err := newMemberService(ctrl, repo).ListMembers(context.Background(), &identityv1.ListMembersRequest{Role: &bad})

	require.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestRegisterMemberReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)
	repo.EXPECT().
		Insert(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Member{
			TelegramID: 42,
			Callsign:   model.RestoreCallsign("ChillGuy", "chillguy"),
			Role:       model.RoleUser,
			Active:     true,
		}, nil)

	resp, err := newMemberService(ctrl, repo).RegisterMember(context.Background(), &identityv1.RegisterMemberRequest{
		TelegramId: 42,
		Callsign:   "ChillGuy",
	})

	require.NoError(t, err)
	require.Equal(t, "ChillGuy", resp.GetMember().GetCallsign())
}

func TestRegisterMemberRenamingMapsToFailedPrecondition(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{
			TelegramID: 42,
			Callsign:   model.RestoreCallsign("Rambo", "rambo"),
			Active:     true,
		}, nil)

	_, err := newMemberService(ctrl, repo).RegisterMember(context.Background(), &identityv1.RegisterMemberRequest{
		TelegramId: 42,
		Callsign:   "ChillGuy",
	})

	require.Equal(t, codes.FailedPrecondition, status.Code(err))
}

func TestRegisterMemberTakenCallsignMapsToAlreadyExists(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)
	repo.EXPECT().
		Insert(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Member{}, repository.ErrCallsignTaken)

	_, err := newMemberService(ctrl, repo).RegisterMember(context.Background(), &identityv1.RegisterMemberRequest{
		TelegramId: 42,
		Callsign:   "ChillGuy",
	})

	require.Equal(t, codes.AlreadyExists, status.Code(err))
}

func TestSetRoleReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetRole(gomock.Any(), int64(42), model.RoleAdmin, gomock.Any()).
		Return(model.Member{TelegramID: 42, Role: model.RoleAdmin, Active: true}, nil)

	resp, err := newMemberService(ctrl, repo).SetRole(context.Background(), &identityv1.SetRoleRequest{
		TelegramId: 42,
		Role:       identityv1.Role_ROLE_ADMIN,
	})

	require.NoError(t, err)
	require.Equal(t, identityv1.Role_ROLE_ADMIN, resp.GetMember().GetRole())
}

func TestSetRoleOwnerMapsToPermissionDenied(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := newMemberService(ctrl, repo).SetRole(context.Background(), &identityv1.SetRoleRequest{
		TelegramId: svcCreatorID,
		Role:       identityv1.Role_ROLE_USER,
	})

	require.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestSetRoleUnknownRoleMapsToInvalidArgument(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := newMemberService(ctrl, repo).SetRole(context.Background(), &identityv1.SetRoleRequest{
		TelegramId: 42,
		Role:       identityv1.Role_ROLE_UNKNOWN,
	})

	require.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestSetReservedReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetReserved(gomock.Any(), int64(42), true, gomock.Any()).
		Return(model.Member{TelegramID: 42, Active: true, Reserved: true}, nil)

	resp, err := newMemberService(ctrl, repo).SetReserved(context.Background(), &identityv1.SetReservedRequest{
		TelegramId: 42,
		Reserved:   true,
	})

	require.NoError(t, err)
	require.True(t, resp.GetMember().GetReserved())
}

func TestSetReservedInactiveMapsToFailedPrecondition(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: false}, nil)

	_, err := newMemberService(ctrl, repo).SetReserved(context.Background(), &identityv1.SetReservedRequest{
		TelegramId: 42,
		Reserved:   true,
	})

	require.Equal(t, codes.FailedPrecondition, status.Code(err))
}

func TestSetCallsignReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetCallsign(gomock.Any(), int64(42), gomock.Any(), gomock.Any()).
		Return(model.Member{
			TelegramID: 42,
			Callsign:   model.RestoreCallsign("RAMBO", "rambo"),
			Active:     true,
		}, nil)

	resp, err := newMemberService(ctrl, repo).SetCallsign(context.Background(), &identityv1.SetCallsignRequest{
		TelegramId: 42,
		Callsign:   "RAMBO",
	})

	require.NoError(t, err)
	require.Equal(t, "RAMBO", resp.GetMember().GetCallsign())
}

func TestSetCallsignTakenMapsToAlreadyExists(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		SetCallsign(gomock.Any(), int64(42), gomock.Any(), gomock.Any()).
		Return(model.Member{}, repository.ErrCallsignTaken)

	_, err := newMemberService(ctrl, repo).SetCallsign(context.Background(), &identityv1.SetCallsignRequest{
		TelegramId: 42,
		Callsign:   "Rambo",
	})

	require.Equal(t, codes.AlreadyExists, status.Code(err))
}

func TestUpdateProfileReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		UpdateProfile(gomock.Any(), int64(42), model.Profile{FirstName: "Max"}, gomock.Any()).
		Return(model.Member{TelegramID: 42, FirstName: "Max", Active: true}, nil)

	resp, err := newMemberService(ctrl, repo).UpdateProfile(context.Background(), &identityv1.UpdateProfileRequest{
		TelegramId: 42,
		FirstName:  "Max",
	})

	require.NoError(t, err)
	require.Equal(t, "Max", resp.GetMember().GetFirstName())
}

func TestDeactivateMemberReturnsProto(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{TelegramID: 42, Active: true}, nil)
	repo.EXPECT().
		Deactivate(gomock.Any(), int64(42), gomock.Any()).
		Return(model.Member{TelegramID: 42, Active: false}, nil)

	resp, err := newMemberService(ctrl, repo).DeactivateMember(context.Background(), &identityv1.DeactivateMemberRequest{
		TelegramId: 42,
	})

	require.NoError(t, err)
	require.False(t, resp.GetMember().GetActive())
}

func TestDeactivateMemberOwnerMapsToPermissionDenied(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := newMemberService(ctrl, repo).DeactivateMember(context.Background(), &identityv1.DeactivateMemberRequest{
		TelegramId: svcCreatorID,
	})

	require.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestDeactivateMemberMissingMapsToNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		GetByTelegramID(gomock.Any(), int64(42)).
		Return(model.Member{}, repository.ErrMemberNotFound)

	_, err := newMemberService(ctrl, repo).DeactivateMember(context.Background(), &identityv1.DeactivateMemberRequest{
		TelegramId: 42,
	})

	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestDeactivateAllMembersReturnsCount(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		DeactivateAll(gomock.Any(), int64(svcCreatorID), gomock.Any()).
		Return(int64(3), nil)

	resp, err := newMemberService(ctrl, repo).DeactivateAllMembers(
		context.Background(),
		&identityv1.DeactivateAllMembersRequest{},
	)

	require.NoError(t, err)
	require.Equal(t, int64(3), resp.GetDeactivatedCount())
}

func TestDeactivateAllMembersMasksStorageFailure(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().
		DeactivateAll(gomock.Any(), int64(svcCreatorID), gomock.Any()).
		Return(int64(0), errStorage)

	_, err := newMemberService(ctrl, repo).DeactivateAllMembers(
		context.Background(),
		&identityv1.DeactivateAllMembersRequest{},
	)

	require.Equal(t, codes.Internal, status.Code(err))
	require.NotContains(t, status.Convert(err).Message(), "connection refused")
}
