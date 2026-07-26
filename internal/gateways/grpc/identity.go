package grpc

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"

	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/bind"
	clearthread "github.com/reddawnairsoft/identity-service/internal/usecase/chat/clear_thread"
	getbound "github.com/reddawnairsoft/identity-service/internal/usecase/chat/get_bound"
	setthread "github.com/reddawnairsoft/identity-service/internal/usecase/chat/set_thread"
	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/unbind"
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
	bindChat            *bind.Usecase
	unbindChat          *unbind.Usecase
	getBoundChat        *getbound.Usecase
	setThread           *setthread.Usecase
	clearThread         *clearthread.Usecase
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
	bindChat *bind.Usecase,
	unbindChat *unbind.Usecase,
	getBoundChat *getbound.Usecase,
	setThread *setthread.Usecase,
	clearThread *clearthread.Usecase,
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
		bindChat:            bindChat,
		unbindChat:          unbindChat,
		getBoundChat:        getBoundChat,
		setThread:           setThread,
		clearThread:         clearThread,
	}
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
