package clear_thread

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries no input: there is at most one thread stored, and dropping it
// needs nothing to be named.
type Request struct{}

// Response carries the updated chat.
type Response struct {
	Chat model.Chat
}
