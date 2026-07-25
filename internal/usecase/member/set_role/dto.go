package set_role

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request carries the identity of the member whose access level changes and the
// level to assign.
type Request struct {
	TelegramID int64
	Role       model.Role
}

// Response carries the updated member.
type Response struct {
	Member model.Member
}
