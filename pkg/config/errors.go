package config

import "errors"

// ErrInvalidCreatorID reports an owner identity that cannot belong to anyone.
var ErrInvalidCreatorID = errors.New("creator id must be positive")
