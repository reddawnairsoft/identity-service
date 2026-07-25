package register

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries a registration: the identity, the call sign to hold and the
// fields mirrored from the Telegram account.
type Request struct {
	TelegramID int64
	Callsign   string
	FirstName  string
	LastName   string
	Username   string
}

// Response carries the stored member.
type Response struct {
	Member model.Member
}
