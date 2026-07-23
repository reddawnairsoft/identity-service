package get

import (
	"context"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase looks a member up by Telegram identity.
type Usecase struct {
	members repository.MemberRepository
}

// NewUsecase builds the lookup over the roster.
func NewUsecase(members repository.MemberRepository) *Usecase {
	return &Usecase{members: members}
}

// Execute returns the member, passing the roster's not-found error through
// unchanged rather than translating it to a transport status.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	member, err := u.members.GetByTelegramID(ctx, req.TelegramID)
	if err != nil {
		return Response{}, err
	}

	return Response{Member: member}, nil
}
