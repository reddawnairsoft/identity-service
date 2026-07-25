package set_role

import "errors"

var (
	// ErrCannotChangeCreator reports an attempt to alter the level of the identity
	// named in trusted configuration.
	ErrCannotChangeCreator = errors.New("creator cannot be changed")
	// ErrCannotAssignCreator reports an attempt to grant full control through the
	// roster, which is not where full control comes from.
	ErrCannotAssignCreator = errors.New("creator role cannot be assigned")
)
