package register

import "errors"

// ErrCallsignChangeNotAllowed reports an attempt to rename through registration,
// which is not the path a rename takes.
var ErrCallsignChangeNotAllowed = errors.New("callsign change is not allowed here")
