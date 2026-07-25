package grpc_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository/mock"
	appgrpc "github.com/reddawnairsoft/identity-service/internal/gateways/grpc"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/deactivate"
	deactivateall "github.com/reddawnairsoft/identity-service/internal/usecase/member/deactivate_all"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/get"
	getbycallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/get_by_callsign"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/list"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/register"
	setcallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_callsign"
	setreserved "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_reserved"
	setrole "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_role"
	updateprofile "github.com/reddawnairsoft/identity-service/internal/usecase/member/update_profile"
)

const svcCreatorID = 777

// errStorage stands for a failure of unknown origin, the kind whose message must
// stay inside the process.
var errStorage = errors.New("connection refused")

// directTx runs a unit of work against one roster without a database behind it,
// so that a handler test observes the calls the operation makes rather than the
// transaction that would carry them.
type directTx struct {
	members repository.MemberRepository
}

func (d directTx) Atomic(_ context.Context, work func(repository.MemberRepository) error) error {
	return work(d.members)
}

func newService(repo *mock.MockMemberRepository) *appgrpc.IdentityService {
	log := slog.New(slog.DiscardHandler)

	return appgrpc.NewIdentityService(
		log,
		get.NewUsecase(repo),
		getbycallsign.NewUsecase(repo),
		list.NewUsecase(repo, svcCreatorID),
		register.NewUsecase(directTx{members: repo}, svcCreatorID),
		setrole.NewUsecase(repo, svcCreatorID),
		setreserved.NewUsecase(repo),
		setcallsign.NewUsecase(repo),
		updateprofile.NewUsecase(repo),
		deactivate.NewUsecase(repo, svcCreatorID),
		deactivateall.NewUsecase(repo, svcCreatorID),
	)
}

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

	resp, err := newService(repo).GetMember(context.Background(), &identityv1.GetMemberRequest{TelegramId: 5})

	require.NoError(t, err)
	require.Equal(t, "ChillGuy", resp.GetMember().GetCallsign())
}

func TestGetMemberNotFoundMapsToNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	repo.EXPECT().GetByTelegramID(gomock.Any(), int64(5)).Return(model.Member{}, repository.ErrMemberNotFound)

	_, err := newService(repo).GetMember(context.Background(), &identityv1.GetMemberRequest{TelegramId: 5})

	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestGetMemberByCallsignNormalizesInput(t *testing.T) {
	t.Parallel()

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
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := newService(repo).GetMemberByCallsign(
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

	resp, err := newService(repo).ListMembers(context.Background(), &identityv1.ListMembersRequest{})

	require.NoError(t, err)
	require.Empty(t, resp.GetMembers())
}

func TestListMembersBadRoleFilterMapsToInvalidArgument(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	bad := identityv1.Role(99)

	_, err := newService(repo).ListMembers(context.Background(), &identityv1.ListMembersRequest{Role: &bad})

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
		Upsert(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Member{
			TelegramID: 42,
			Callsign:   model.RestoreCallsign("ChillGuy", "chillguy"),
			Role:       model.RoleUser,
			Active:     true,
		}, nil)

	resp, err := newService(repo).RegisterMember(context.Background(), &identityv1.RegisterMemberRequest{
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

	_, err := newService(repo).RegisterMember(context.Background(), &identityv1.RegisterMemberRequest{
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
		Upsert(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(model.Member{}, repository.ErrCallsignTaken)

	_, err := newService(repo).RegisterMember(context.Background(), &identityv1.RegisterMemberRequest{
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

	resp, err := newService(repo).SetRole(context.Background(), &identityv1.SetRoleRequest{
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

	_, err := newService(repo).SetRole(context.Background(), &identityv1.SetRoleRequest{
		TelegramId: svcCreatorID,
		Role:       identityv1.Role_ROLE_USER,
	})

	require.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestSetRoleUnknownRoleMapsToInvalidArgument(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := newService(repo).SetRole(context.Background(), &identityv1.SetRoleRequest{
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

	resp, err := newService(repo).SetReserved(context.Background(), &identityv1.SetReservedRequest{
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

	_, err := newService(repo).SetReserved(context.Background(), &identityv1.SetReservedRequest{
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

	resp, err := newService(repo).SetCallsign(context.Background(), &identityv1.SetCallsignRequest{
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

	_, err := newService(repo).SetCallsign(context.Background(), &identityv1.SetCallsignRequest{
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

	resp, err := newService(repo).UpdateProfile(context.Background(), &identityv1.UpdateProfileRequest{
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

	resp, err := newService(repo).DeactivateMember(context.Background(), &identityv1.DeactivateMemberRequest{
		TelegramId: 42,
	})

	require.NoError(t, err)
	require.False(t, resp.GetMember().GetActive())
}

func TestDeactivateMemberOwnerMapsToPermissionDenied(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mock.NewMockMemberRepository(ctrl)

	_, err := newService(repo).DeactivateMember(context.Background(), &identityv1.DeactivateMemberRequest{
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

	_, err := newService(repo).DeactivateMember(context.Background(), &identityv1.DeactivateMemberRequest{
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

	resp, err := newService(repo).DeactivateAllMembers(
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

	_, err := newService(repo).DeactivateAllMembers(
		context.Background(),
		&identityv1.DeactivateAllMembersRequest{},
	)

	require.Equal(t, codes.Internal, status.Code(err))
	require.NotContains(t, status.Convert(err).Message(), "connection refused")
}
