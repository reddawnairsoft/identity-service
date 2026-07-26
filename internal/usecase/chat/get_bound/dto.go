package get_bound

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries no input: there is at most one binding to read.
type Request struct{}

// Response carries the bound chat.
type Response struct {
	Chat model.Chat
}
