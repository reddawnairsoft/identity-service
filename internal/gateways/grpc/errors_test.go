package grpc

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/reddawnairsoft/identity-service/internal/domain"
	"github.com/reddawnairsoft/identity-service/internal/domain/model"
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
		"missing member":      {domain.ErrMemberNotFound, codes.NotFound},
		"member who left":     {domain.ErrMemberInactive, codes.FailedPrecondition},
		"renaming refused":    {domain.ErrCallsignChangeNotAllowed, codes.FailedPrecondition},
		"callsign taken":      {domain.ErrCallsignTaken, codes.AlreadyExists},
		"owner untouchable":   {domain.ErrCannotChangeCreator, codes.PermissionDenied},
		"control not granted": {domain.ErrCannotAssignCreator, codes.PermissionDenied},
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

	wrapped := fmt.Errorf("look up member: %w", domain.ErrMemberNotFound)

	mapped := mapError(wrapped)

	require.Equal(t, codes.NotFound, status.Code(mapped))
	require.Equal(t, wrapped.Error(), status.Convert(mapped).Message())
}
