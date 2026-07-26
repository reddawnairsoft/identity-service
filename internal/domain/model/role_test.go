package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

// The numbers are the stored representation and are relied upon elsewhere, so
// they are pinned here as literals rather than derived from anything.
func TestRoleNumbersAreStable(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 0, int(model.RoleUnknown))
	assert.Equal(t, 1, int(model.RoleUser))
	assert.Equal(t, 2, int(model.RoleAdmin))
	assert.Equal(t, 3, int(model.RoleCreator))
}

func TestNewRole(t *testing.T) {
	t.Parallel()

	role, err := model.NewRole(2)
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
