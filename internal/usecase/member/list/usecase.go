package list

import (
	"context"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase lists members, optionally excluding the owner rooted in trusted
// configuration.
type Usecase struct {
	members   repository.MemberRepository
	creatorID int64
}

// NewUsecase builds the listing over the roster, carrying the creator identity
// used when the owner is excluded.
func NewUsecase(members repository.MemberRepository, creatorID int64) *Usecase {
	return &Usecase{members: members, creatorID: creatorID}
}

// Execute lists members matching the request. An empty result is not an error.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	members, err := u.members.List(ctx, repository.MemberFilter{
		Role:           req.Role,
		Active:         req.Active,
		Reserved:       req.Reserved,
		ExcludeCreator: req.ExcludeCreator,
		CreatorID:      u.creatorID,
	})
	if err != nil {
		return Response{}, err
	}

	return Response{Members: members}, nil
}
