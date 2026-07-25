package set_callsign

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries the identity of the member being renamed and the raw call
// sign to assign.
type Request struct {
	TelegramID int64
	Callsign   string
}

// Response carries the updated member.
type Response struct {
	Member model.Member
}
