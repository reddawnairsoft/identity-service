package get_by_callsign

import "github.com/reddawnairsoft/identity-service/internal/domain/model"

// Request asks for a member by a call sign as typed, in any letter case.
type Request struct {
	Callsign string
}

// Response carries the member found.
type Response struct {
	Member model.Member
}
