package grpc

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"

	"github.com/reddawnairsoft/identity-service/internal/domain"
	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/get"
	getbycallsign "github.com/reddawnairsoft/identity-service/internal/usecase/member/get_by_callsign"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/list"
)

// IdentityService serves the roster over gRPC. Not-yet-implemented RPCs answer
// Unimplemented through the embedded stub instead of panicking.
type IdentityService struct {
	identityv1.UnimplementedIdentityServiceServer

	log                 *slog.Logger
	getMember           *get.Usecase
	getMemberByCallsign *getbycallsign.Usecase
	listMembers         *list.Usecase
}

// NewIdentityService wires the read usecases behind the gRPC surface.
func NewIdentityService(
	log *slog.Logger,
	getMember *get.Usecase,
	getMemberByCallsign *getbycallsign.Usecase,
	listMembers *list.Usecase,
) *IdentityService {
	return &IdentityService{
		log:                 log,
		getMember:           getMember,
		getMemberByCallsign: getMemberByCallsign,
		listMembers:         listMembers,
	}
}

// GetMember returns a member by Telegram identity.
func (s *IdentityService) GetMember(
	ctx context.Context,
	req *identityv1.GetMemberRequest,
) (*identityv1.GetMemberResponse, error) {
	resp, err := s.getMember.Execute(ctx, get.Request{TelegramID: req.GetTelegramId()})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrMemberNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			s.log.ErrorContext(ctx, "get member", slog.Any("error", err))

			return nil, status.Error(codes.Internal, "internal error")
		}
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
		switch {
		case errors.Is(err, model.ErrInvalidCallsign), errors.Is(err, model.ErrMixedScriptCallsign):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case errors.Is(err, domain.ErrMemberNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			s.log.ErrorContext(ctx, "get member by callsign", slog.Any("error", err))

			return nil, status.Error(codes.Internal, "internal error")
		}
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
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	resp, err := s.listMembers.Execute(ctx, listReq)
	if err != nil {
		s.log.ErrorContext(ctx, "list members", slog.Any("error", err))

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &identityv1.ListMembersResponse{Members: membersToProto(resp.Members)}, nil
}
