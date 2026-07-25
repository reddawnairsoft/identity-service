package deactivate

import "errors"

// ErrCannotDeactivateCreator reports an attempt to remove the identity named in
// trusted configuration from the roster.
var ErrCannotDeactivateCreator = errors.New("creator cannot be deactivated")
