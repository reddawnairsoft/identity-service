package grpc

import (
	"testing"
	"time"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"
	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

const (
	createdEpoch   = int64(1_600_000_000)
	updatedEpoch   = int64(1_600_000_500)
	qualifiedEpoch = int64(1_700_000_000)
)

func TestMemberToProtoFullMember(t *testing.T) {
	qualified := time.Unix(qualifiedEpoch, 0)
	member := model.Member{
		TelegramID:     5,
		Callsign:       model.RestoreCallsign("ChillGuy", "chillguy"),
		Role:           model.RoleAdmin,
		FirstName:      "Ada",
		LastName:       "Byron",
		Username:       "ada",
		Active:         true,
		Reserved:       true,
		CreatedAt:      time.Unix(createdEpoch, 0),
		UpdatedAt:      time.Unix(updatedEpoch, 0),
		QualifiedUntil: &qualified,
	}

	out := memberToProto(member)

	require.Equal(t, int64(5), out.GetTelegramId())
	require.Equal(t, "ChillGuy", out.GetCallsign())
	require.Equal(t, identityv1.Role_ROLE_ADMIN, out.GetRole())
	require.Equal(t, "Ada", out.GetFirstName())
	require.True(t, out.GetActive())
	require.True(t, out.GetReserved())
	require.Equal(t, createdEpoch, out.GetCreatedAt())
	require.Equal(t, updatedEpoch, out.GetUpdatedAt())
	require.NotNil(t, out.QualifiedUntil)
	require.Equal(t, qualifiedEpoch, out.GetQualifiedUntil())
}

func TestMemberToProtoDepartedMember(t *testing.T) {
	member := model.Member{
		TelegramID: 9,
		Active:     false,
		CreatedAt:  time.Unix(createdEpoch, 0),
		UpdatedAt:  time.Unix(updatedEpoch, 0),
	}

	out := memberToProto(member)

	require.Empty(t, out.GetCallsign())
	require.Nil(t, out.QualifiedUntil)
}

func TestListRequestFromProtoRejectsUnknownRole(t *testing.T) {
	bad := identityv1.Role(99)

	_, err := listRequestFromProto(&identityv1.ListMembersRequest{Role: &bad})

	require.Error(t, err)
}
