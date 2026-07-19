package model

import "fmt"

// Role is an access level. Values mirror identity.v1.Role and the smallint
// stored in the registry; the width matches storage so no narrowing is needed.
type Role int16

const (
	// RoleUnknown is the zero value and is never assigned deliberately.
	RoleUnknown Role = 0
	// RoleUser is the base access level.
	RoleUser Role = 1
	// RoleAdmin is elevated access, below full control.
	RoleAdmin Role = 2
	// RoleCreator is full control, rooted in trusted configuration.
	RoleCreator Role = 3
)

// NewRole converts a raw number into an access level, refusing anything outside
// the defined set.
func NewRole(raw int32) (Role, error) {
	switch raw {
	case int32(RoleUser):
		return RoleUser, nil
	case int32(RoleAdmin):
		return RoleAdmin, nil
	case int32(RoleCreator):
		return RoleCreator, nil
	default:
		return RoleUnknown, fmt.Errorf("%w: %d", ErrInvalidRole, raw)
	}
}

// IsAssignable reports whether the role may be granted through the registry.
// Full control is rooted in configuration, so it is never handed out this way.
func (r Role) IsAssignable() bool {
	switch r {
	case RoleUser, RoleAdmin:
		return true
	case RoleUnknown, RoleCreator:
		return false
	default:
		return false
	}
}

// IsKnown reports whether the role belongs to the defined set.
func (r Role) IsKnown() bool {
	switch r {
	case RoleUser, RoleAdmin, RoleCreator:
		return true
	case RoleUnknown:
		return false
	default:
		return false
	}
}
