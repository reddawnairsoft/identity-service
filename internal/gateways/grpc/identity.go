package grpc

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"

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

// IdentityService serves the roster over gRPC. Not-yet-implemented RPCs answer
// Unimplemented through the embedded stub instead of panicking.
type IdentityService struct {
	identityv1.UnimplementedIdentityServiceServer

	log                 *slog.Logger
	getMember           *get.Usecase
	getMemberByCallsign *getbycallsign.Usecase
	listMembers         *list.Usecase
	registerMember      *register.Usecase
	setRole             *setrole.Usecase
	setReserved         *setreserved.Usecase
	setCallsign         *setcallsign.Usecase
	updateProfile       *updateprofile.Usecase
	deactivateMember    *deactivate.Usecase
	deactivateAll       *deactivateall.Usecase
}

// NewIdentityService wires the roster usecases behind the gRPC surface.
func NewIdentityService(
	log *slog.Logger,
	getMember *get.Usecase,
	getMemberByCallsign *getbycallsign.Usecase,
	listMembers *list.Usecase,
	registerMember *register.Usecase,
	setRole *setrole.Usecase,
	setReserved *setreserved.Usecase,
	setCallsign *setcallsign.Usecase,
	updateProfile *updateprofile.Usecase,
	deactivateMember *deactivate.Usecase,
	deactivateAll *deactivateall.Usecase,
) *IdentityService {
	return &IdentityService{
		log:                 log,
		getMember:           getMember,
		getMemberByCallsign: getMemberByCallsign,
		listMembers:         listMembers,
		registerMember:      registerMember,
		setRole:             setRole,
		setReserved:         setReserved,
		setCallsign:         setCallsign,
		updateProfile:       updateProfile,
		deactivateMember:    deactivateMember,
		deactivateAll:       deactivateAll,
	}
}

// GetMember returns a member by Telegram identity.
func (s *IdentityService) GetMember(
	ctx context.Context,
	req *identityv1.GetMemberRequest,
) (*identityv1.GetMemberResponse, error) {
	resp, err := s.getMember.Execute(ctx, get.Request{TelegramID: req.GetTelegramId()})
	if err != nil {
		return nil, s.fail(ctx, "get member", err)
	}

	return &identityv1.GetMemberResponse{Member: memberToProto(resp.Member)}, nil
}

// GetMemberByCallsign returns a member by a call sign given in any letter case.
func (s *IdentityService) GetMemberByCallsign(
	ctx context.Context,
	req *identityv1.GetMemberByCallsignRequest,
) (*identityv1.GetMemberByCallsignResponse, error) {
	resp, err := s.getMemberByCallsign.Execute(ctx, getbycallsign.Request{Callsign: req.GetCallsign()})
	if err != nil {
		return nil, s.fail(ctx, "get member by callsign", err)
	}

	return &identityv1.GetMemberByCallsignResponse{Member: memberToProto(resp.Member)}, nil
}

// ListMembers returns the members matching the filter. An empty result is a
// success with an empty list.
func (s *IdentityService) ListMembers(
	ctx context.Context,
	req *identityv1.ListMembersRequest,
) (*identityv1.ListMembersResponse, error) {
	listReq, err := listRequestFromProto(req)
	if err != nil {
		return nil, s.fail(ctx, "list members", err)
	}

	resp, err := s.listMembers.Execute(ctx, listReq)
	if err != nil {
		return nil, s.fail(ctx, "list members", err)
	}

	return &identityv1.ListMembersResponse{Members: membersToProto(resp.Members)}, nil
}

// RegisterMember stores a registration and returns the member as stored.
func (s *IdentityService) RegisterMember(
	ctx context.Context,
	req *identityv1.RegisterMemberRequest,
) (*identityv1.RegisterMemberResponse, error) {
	resp, err := s.registerMember.Execute(ctx, registerRequestFromProto(req))
	if err != nil {
		return nil, s.fail(ctx, "register member", err)
	}

	return &identityv1.RegisterMemberResponse{Member: memberToProto(resp.Member)}, nil
}

// SetRole changes the access level of a member.
func (s *IdentityService) SetRole(
	ctx context.Context,
	req *identityv1.SetRoleRequest,
) (*identityv1.SetRoleResponse, error) {
	setRoleReq, err := setRoleRequestFromProto(req)
	if err != nil {
		return nil, s.fail(ctx, "set role", err)
	}

	resp, err := s.setRole.Execute(ctx, setRoleReq)
	if err != nil {
		return nil, s.fail(ctx, "set role", err)
	}

	return &identityv1.SetRoleResponse{Member: memberToProto(resp.Member)}, nil
}

// SetReserved changes exemption from surveys.
func (s *IdentityService) SetReserved(
	ctx context.Context,
	req *identityv1.SetReservedRequest,
) (*identityv1.SetReservedResponse, error) {
	resp, err := s.setReserved.Execute(ctx, setreserved.Request{
		TelegramID: req.GetTelegramId(),
		Reserved:   req.GetReserved(),
	})
	if err != nil {
		return nil, s.fail(ctx, "set reserved", err)
	}

	return &identityv1.SetReservedResponse{Member: memberToProto(resp.Member)}, nil
}

// SetCallsign assigns a new call sign to an active member.
func (s *IdentityService) SetCallsign(
	ctx context.Context,
	req *identityv1.SetCallsignRequest,
) (*identityv1.SetCallsignResponse, error) {
	resp, err := s.setCallsign.Execute(ctx, setcallsign.Request{
		TelegramID: req.GetTelegramId(),
		Callsign:   req.GetCallsign(),
	})
	if err != nil {
		return nil, s.fail(ctx, "set callsign", err)
	}

	return &identityv1.SetCallsignResponse{Member: memberToProto(resp.Member)}, nil
}

// UpdateProfile refreshes the fields mirrored from the Telegram account.
func (s *IdentityService) UpdateProfile(
	ctx context.Context,
	req *identityv1.UpdateProfileRequest,
) (*identityv1.UpdateProfileResponse, error) {
	resp, err := s.updateProfile.Execute(ctx, updateProfileRequestFromProto(req))
	if err != nil {
		return nil, s.fail(ctx, "update profile", err)
	}

	return &identityv1.UpdateProfileResponse{Member: memberToProto(resp.Member)}, nil
}

// DeactivateMember removes a member from the roster and releases the call sign
// held.
func (s *IdentityService) DeactivateMember(
	ctx context.Context,
	req *identityv1.DeactivateMemberRequest,
) (*identityv1.DeactivateMemberResponse, error) {
	resp, err := s.deactivateMember.Execute(ctx, deactivate.Request{TelegramID: req.GetTelegramId()})
	if err != nil {
		return nil, s.fail(ctx, "deactivate member", err)
	}

	return &identityv1.DeactivateMemberResponse{Member: memberToProto(resp.Member)}, nil
}

// DeactivateAllMembers empties the roster and reports how many members left it.
func (s *IdentityService) DeactivateAllMembers(
	ctx context.Context,
	_ *identityv1.DeactivateAllMembersRequest,
) (*identityv1.DeactivateAllMembersResponse, error) {
	resp, err := s.deactivateAll.Execute(ctx, deactivateall.Request{})
	if err != nil {
		return nil, s.fail(ctx, "deactivate all members", err)
	}

	return &identityv1.DeactivateAllMembersResponse{DeactivatedCount: resp.Count}, nil
}

// fail renders a failure for the wire. A domain failure carries its own status;
// anything else is recorded and masked, so that storage details stay inside.
func (s *IdentityService) fail(ctx context.Context, operation string, err error) error {
	if mapped := mapError(err); mapped != nil {
		return mapped
	}

	s.log.ErrorContext(ctx, operation, slog.Any("error", err))

	return status.Error(codes.Internal, "internal error")
}
