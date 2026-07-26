package grpc

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/usecase/chat/bind"
	getbound "github.com/reddawnairsoft/identity-service/internal/usecase/chat/get_bound"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/deactivate"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/register"
	setrole "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_role"
)

// errStorage stands for a failure of unknown origin, the kind that must not
// reach the wire as it is.
var errStorage = errors.New("connection refused")

func TestMapErrorAssignsCodes(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		err  error
		want codes.Code
	}{
		"missing member":      {repository.ErrMemberNotFound, codes.NotFound},
		"member who left":     {model.ErrMemberInactive, codes.FailedPrecondition},
		"renaming refused":    {register.ErrCallsignChangeNotAllowed, codes.FailedPrecondition},
		"callsign taken":      {repository.ErrCallsignTaken, codes.AlreadyExists},
		"decision overtaken":  {repository.ErrMemberStateChanged, codes.Aborted},
		"owner untouchable":   {setrole.ErrCannotChangeCreator, codes.PermissionDenied},
		"control not granted": {setrole.ErrCannotAssignCreator, codes.PermissionDenied},
		"owner stays":         {deactivate.ErrCannotDeactivateCreator, codes.PermissionDenied},
		"chat already bound":  {bind.ErrChatAlreadyBound, codes.AlreadyExists},
		"no chat to read":     {getbound.ErrChatNotBound, codes.NotFound},
		"binding required":    {repository.ErrChatNotBound, codes.FailedPrecondition},
		"unusable thread":     {model.ErrInvalidThreadID, codes.InvalidArgument},
		"unusable callsign":   {model.ErrInvalidCallsign, codes.InvalidArgument},
		"mixed scripts":       {model.ErrMixedScriptCallsign, codes.InvalidArgument},
		"unknown role":        {model.ErrInvalidRole, codes.InvalidArgument},
	}

	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mapped := mapError(testCase.err)

			require.Equal(t, testCase.want, status.Code(mapped))
			require.Equal(t, testCase.err.Error(), status.Convert(mapped).Message())
		})
	}
}

func TestMapErrorLeavesUnknownFailureUntranslated(t *testing.T) {
	t.Parallel()

	require.NoError(t, mapError(errStorage))
}

func TestMapErrorRecognisesWrappedFailure(t *testing.T) {
	t.Parallel()

	wrapped := fmt.Errorf("look up member: %w", repository.ErrMemberNotFound)

	mapped := mapError(wrapped)

	require.Equal(t, codes.NotFound, status.Code(mapped))
	require.Equal(t, wrapped.Error(), status.Convert(mapped).Message())
}
