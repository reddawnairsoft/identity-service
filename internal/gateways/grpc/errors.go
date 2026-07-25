package grpc

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/reddawnairsoft/identity-service/internal/domain"
	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

// mapError turns a domain failure into a gRPC status. A failure of unknown
// origin yields nil: its message may carry storage details that must not leave
// the process, so masking and logging it belongs one level up, where the logger
// lives.
func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrMemberNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrMemberInactive),
		errors.Is(err, domain.ErrCallsignChangeNotAllowed):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrCallsignTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrCannotChangeCreator),
		errors.Is(err, domain.ErrCannotAssignCreator):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, model.ErrInvalidCallsign),
		errors.Is(err, model.ErrMixedScriptCallsign),
		errors.Is(err, model.ErrInvalidRole):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return nil
	}
}
