package deactivate

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries the identity of the member leaving the roster.
type Request struct {
	TelegramID int64
}

// Response carries the member as stored after the act.
type Response struct {
	Member model.Member
}
