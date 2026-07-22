package get

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request asks for a member by Telegram identity.
type Request struct {
	TelegramID int64
}

// Response carries the member found.
type Response struct {
	Member model.Member
}
