package get_bound

import "errors"

// ErrChatNotBound reports that there is no bound chat to read. Absence of a
// resource being read answers differently from a write that requires one, which
// is why this refusal is separate from the one the store reports.
var ErrChatNotBound = errors.New("no chat is bound")
