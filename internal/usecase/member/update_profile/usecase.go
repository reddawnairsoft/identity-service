package update_profile

import (
	"context"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase refreshes the fields mirrored from the Telegram account.
type Usecase struct {
	members repository.MemberRepository
}

// NewUsecase builds the profile refresh over the roster.
func NewUsecase(members repository.MemberRepository) *Usecase {
	return &Usecase{members: members}
}

// Execute stores the mirrored fields. These change outside the roster and carry
// no standing, so they are refreshed for a member who has left as well: what is
// stored stays true, and returning finds it current.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	at := time.Now()

	if _, err := u.members.GetByTelegramID(ctx, req.TelegramID); err != nil {
		return Response{}, err
	}

	member, err := u.members.UpdateProfile(ctx, req.TelegramID, model.Profile{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Username:  req.Username,
	}, at)
	if err != nil {
		return Response{}, err
	}

	return Response{Member: member}, nil
}
