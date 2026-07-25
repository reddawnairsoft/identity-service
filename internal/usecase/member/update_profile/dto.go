package update_profile

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries the identity of the member and the fields mirrored from the
// Telegram account.
type Request struct {
	TelegramID int64
	FirstName  string
	LastName   string
	Username   string
}

// Response carries the updated member.
type Response struct {
	Member model.Member
}
