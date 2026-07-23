package list

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request narrows a member listing. A nil field leaves that dimension
// unrestricted.
type Request struct {
	Role           *model.Role
	Active         *bool
	Reserved       *bool
	ExcludeCreator bool
}

// Response carries the members matching the request.
type Response struct {
	Members []model.Member
}
