package deactivate_all

import (
	"context"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase empties the roster in one act.
type Usecase struct {
	members   repository.MemberRepository
	creatorID int64
}

// NewUsecase builds the reset over the roster, carrying the owner identity taken
// from trusted configuration.
func NewUsecase(members repository.MemberRepository, creatorID int64) *Usecase {
	return &Usecase{members: members, creatorID: creatorID}
}

// Execute marks every member as gone and releases every call sign. The owner
// stays: full control is rooted in trusted configuration, and a roster reset
// must not leave the service without it.
func (u *Usecase) Execute(ctx context.Context, _ Request) (Response, error) {
	at := time.Now()

	count, err := u.members.DeactivateAll(ctx, u.creatorID, at)
	if err != nil {
		return Response{}, err
	}

	return Response{Count: count}, nil
}
