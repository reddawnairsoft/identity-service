package model_test

import (
	"testing"

	identityv1 "github.com/reddawnairsoft/api-proto/domain/identity/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

// Roles are stored and transmitted as the same numbers, so conversion is a
// plain cast. This guards that assumption.
func TestRoleNumbersMatchTheContract(t *testing.T) {
	t.Parallel()

	assert.Equal(t, int(identityv1.Role_ROLE_UNKNOWN), int(model.RoleUnknown))
	assert.Equal(t, int(identityv1.Role_ROLE_USER), int(model.RoleUser))
	assert.Equal(t, int(identityv1.Role_ROLE_ADMIN), int(model.RoleAdmin))
	assert.Equal(t, int(identityv1.Role_ROLE_CREATOR), int(model.RoleCreator))
}

func TestNewRole(t *testing.T) {
	t.Parallel()

	role, err := model.NewRole(int32(identityv1.Role_ROLE_ADMIN))
	require.NoError(t, err)
	assert.Equal(t, model.RoleAdmin, role)

	for _, raw := range []int32{0, -1, 4, 99} {
		role, err = model.NewRole(raw)

		require.ErrorIs(t, err, model.ErrInvalidRole)
		assert.Equal(t, model.RoleUnknown, role)
	}
}

func TestRoleIsAssignable(t *testing.T) {
	t.Parallel()

	assert.True(t, model.RoleUser.IsAssignable())
	assert.True(t, model.RoleAdmin.IsAssignable())
	assert.False(t, model.RoleCreator.IsAssignable(), "full control comes from configuration")
	assert.False(t, model.RoleUnknown.IsAssignable())
	assert.False(t, model.Role(99).IsAssignable())
}

func TestRoleIsKnown(t *testing.T) {
	t.Parallel()

	assert.True(t, model.RoleUser.IsKnown())
	assert.True(t, model.RoleAdmin.IsKnown())
	assert.True(t, model.RoleCreator.IsKnown())
	assert.False(t, model.RoleUnknown.IsKnown())
	assert.False(t, model.Role(99).IsKnown())
}
