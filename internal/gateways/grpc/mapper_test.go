package grpc

import (
	"testing"
	"time"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"
	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/usecase/member/register"
	setrole "github.com/reddawnairsoft/identity-service/internal/usecase/member/set_role"
	updateprofile "github.com/reddawnairsoft/identity-service/internal/usecase/member/update_profile"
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

func TestRegisterRequestFromProtoCarriesEveryField(t *testing.T) {
	got := registerRequestFromProto(&identityv1.RegisterMemberRequest{
		TelegramId: 42,
		Callsign:   "ChillGuy",
		FirstName:  "Ada",
		LastName:   "Lovelace",
		Username:   "ada",
	})

	require.Equal(t, register.Request{
		TelegramID: 42,
		Callsign:   "ChillGuy",
		FirstName:  "Ada",
		LastName:   "Lovelace",
		Username:   "ada",
	}, got)
}

func TestSetRoleRequestFromProtoBuildsRole(t *testing.T) {
	got, err := setRoleRequestFromProto(&identityv1.SetRoleRequest{
		TelegramId: 42,
		Role:       identityv1.Role_ROLE_ADMIN,
	})

	require.NoError(t, err)
	require.Equal(t, setrole.Request{TelegramID: 42, Role: model.RoleAdmin}, got)
}

func TestSetRoleRequestFromProtoRejectsUnknownRole(t *testing.T) {
	_, err := setRoleRequestFromProto(&identityv1.SetRoleRequest{
		TelegramId: 42,
		Role:       identityv1.Role_ROLE_UNKNOWN,
	})

	require.ErrorIs(t, err, model.ErrInvalidRole)
}

func TestSetRoleRequestFromProtoRejectsRoleOutsideTheSet(t *testing.T) {
	_, err := setRoleRequestFromProto(&identityv1.SetRoleRequest{
		TelegramId: 42,
		Role:       identityv1.Role(99),
	})

	require.ErrorIs(t, err, model.ErrInvalidRole)
}

func TestUpdateProfileRequestFromProtoCarriesMirroredFields(t *testing.T) {
	got := updateProfileRequestFromProto(&identityv1.UpdateProfileRequest{
		TelegramId: 42,
		FirstName:  "Ada",
		LastName:   "Lovelace",
		Username:   "ada",
	})

	require.Equal(t, updateprofile.Request{
		TelegramID: 42,
		FirstName:  "Ada",
		LastName:   "Lovelace",
		Username:   "ada",
	}, got)
}

// The role travels as a plain cast in both directions, which holds only while
// the numbers on the wire and in the roster are the same. This is the place
// that relies on it, so this is the place that guards it.
func TestRoleNumbersMatchTheContract(t *testing.T) {
	require.Equal(t, int(identityv1.Role_ROLE_UNKNOWN), int(model.RoleUnknown))
	require.Equal(t, int(identityv1.Role_ROLE_USER), int(model.RoleUser))
	require.Equal(t, int(identityv1.Role_ROLE_ADMIN), int(model.RoleAdmin))
	require.Equal(t, int(identityv1.Role_ROLE_CREATOR), int(model.RoleCreator))
}

func TestChatToProtoCarriesEveryField(t *testing.T) {
	thread := int64(7)
	created := time.Unix(createdEpoch, 0)

	got := chatToProto(model.Chat{
		TelegramID: -100500,
		ChatType:   "supergroup",
		Title:      "Отряд",
		ThreadID:   &thread,
		Active:     true,
		CreatedAt:  created,
	})

	require.Equal(t, int64(-100500), got.GetTelegramId())
	require.Equal(t, "supergroup", got.GetChatType())
	require.Equal(t, "Отряд", got.GetTitle())
	require.NotNil(t, got.ThreadId)
	require.Equal(t, int64(7), got.GetThreadId())
	// The wire message must not alias the domain value: sharing the pointer would
	// let a later change to one show up in the other.
	require.NotSame(t, &thread, got.ThreadId)
	require.Equal(t, createdEpoch, got.GetCreatedAt())
}

func TestChatToProtoLeavesThreadAbsent(t *testing.T) {
	got := chatToProto(model.Chat{TelegramID: -100500, CreatedAt: time.Unix(createdEpoch, 0)})

	// Absence must stay absence on the wire: zero would read as a real thread.
	require.Nil(t, got.ThreadId)
}
