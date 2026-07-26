package set_thread

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries the topic thread to post into.
type Request struct {
	ThreadID int64
}

// Response carries the updated chat.
type Response struct {
	Chat model.Chat
}
