package get_by_callsign

import (
	"context"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase looks a member up by a call sign given in any letter case.
type Usecase struct {
	members repository.MemberRepository
}

// NewUsecase builds the lookup over the roster.
func NewUsecase(members repository.MemberRepository) *Usecase {
	return &Usecase{members: members}
}

// Execute derives the comparison form from the raw input and looks the member
// up by it. Input that cannot serve as a call sign is refused before the roster
// is touched.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	callsign, err := model.NewCallsign(req.Callsign)
	if err != nil {
		return Response{}, err
	}

	member, err := u.members.GetByCallsign(ctx, callsign.Normalized())
	if err != nil {
		return Response{}, err
	}

	return Response{Member: member}, nil
}
