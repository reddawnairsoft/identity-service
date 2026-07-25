package set_reserved

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries the identity of the member whose exemption changes and the
// state to apply.
type Request struct {
	TelegramID int64
	Reserved   bool
}

// Response carries the updated member.
type Response struct {
	Member model.Member
}
