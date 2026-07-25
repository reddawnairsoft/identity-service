package grpc

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/deactivate"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/register"
	setrole "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_role"
)

// mapError turns a failure raised anywhere below into a gRPC status. A failure
// of unknown origin yields nil: its message may carry storage details that must
// not leave the process, so masking and logging it belongs one level up, where
// the logger lives.
func mapError(err error) error {
	switch {
	case errors.Is(err, repository.ErrMemberNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, model.ErrMemberInactive),
		errors.Is(err, register.ErrCallsignChangeNotAllowed):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrCallsignTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	// Aborted is the code for a failed test-and-set: the decision was overtaken,
	// and repeating the whole read-decide-write sequence is what resolves it.
	case errors.Is(err, repository.ErrMemberStateChanged):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, setrole.ErrCannotChangeCreator),
		errors.Is(err, setrole.ErrCannotAssignCreator),
		errors.Is(err, deactivate.ErrCannotDeactivateCreator):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, model.ErrInvalidCallsign),
		errors.Is(err, model.ErrMixedScriptCallsign),
		errors.Is(err, model.ErrInvalidRole):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return nil
	}
}
