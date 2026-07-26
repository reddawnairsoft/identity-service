package bind

import "errors"

// ErrChatAlreadyBound reports an attempt to bind a chat while another one holds
// the binding. Releasing the current one is a separate act.
var ErrChatAlreadyBound = errors.New("chat is already bound")
