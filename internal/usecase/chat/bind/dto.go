package bind

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries the chat to bind: its identity and the fields mirrored from
// the chat itself.
type Request struct {
	TelegramID int64
	ChatType   string
	Title      string
}

// Response carries the bound chat.
type Response struct {
	Chat model.Chat
}
