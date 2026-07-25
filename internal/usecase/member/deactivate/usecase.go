package deactivate

import (
	"context"
	"errors"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase removes a member from the roster without erasing the row.
type Usecase struct {
	members   repository.MemberRepository
	creatorID int64
}

// NewUsecase builds the removal over the roster, carrying the owner identity
// taken from trusted configuration.
func NewUsecase(members repository.MemberRepository, creatorID int64) *Usecase {
	return &Usecase{members: members, creatorID: creatorID}
}

// Execute marks the member as gone and releases the call sign held. Someone who
// already left is returned as stored: the act has no second effect, and
// reporting a failure would make a repeated command look like a problem.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	if req.TelegramID == u.creatorID {
		return Response{}, ErrCannotDeactivateCreator
	}

	at := time.Now()

	existing, err := u.members.GetByTelegramID(ctx, req.TelegramID)
	if err != nil {
		return Response{}, err
	}

	if !existing.Active {
		return Response{Member: existing}, nil
	}

	member, err := u.members.Deactivate(ctx, req.TelegramID, at)
	if errors.Is(err, repository.ErrMemberStateChanged) {
		return u.settle(ctx, req.TelegramID)
	}

	if err != nil {
		return Response{}, err
	}

	return Response{Member: member}, nil
}

// settle answers from what is stored after the decision was overtaken. A member
// who is gone by now is the outcome this act aims at, so it counts as reached;
// any other state is a genuine clash and is reported as one.
func (u *Usecase) settle(ctx context.Context, telegramID int64) (Response, error) {
	existing, err := u.members.GetByTelegramID(ctx, telegramID)
	if err != nil {
		return Response{}, err
	}

	if existing.Active {
		return Response{}, repository.ErrMemberStateChanged
	}

	return Response{Member: existing}, nil
}
