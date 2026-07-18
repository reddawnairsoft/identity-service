package logger

import "errors"

// ErrUnknownLevel reports a level name that has no slog counterpart.
var ErrUnknownLevel = errors.New("unknown log level")
