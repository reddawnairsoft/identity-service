package set_role

import (
	"context"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain"
	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase changes the access level of a member.
type Usecase struct {
	members   repository.MemberRepository
	creatorID int64
}

// NewUsecase builds the level change over the roster, carrying the owner
// identity taken from trusted configuration.
func NewUsecase(members repository.MemberRepository, creatorID int64) *Usecase {
	return &Usecase{members: members, creatorID: creatorID}
}

// Execute assigns the level. The owner is untouchable and full control is never
// handed out here, because it is rooted in trusted configuration rather than in
// the roster. A member who has left holds no level worth changing.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	if req.TelegramID == u.creatorID {
		return Response{}, domain.ErrCannotChangeCreator
	}

	// A level outside the defined set is a malformed request, not a refusal to
	// grant control, and the two answer differently. Checking it here keeps the
	// distinction whatever the level came from.
	if !req.Role.IsKnown() {
		return Response{}, model.ErrInvalidRole
	}

	if !req.Role.IsAssignable() {
		return Response{}, domain.ErrCannotAssignCreator
	}

	at := time.Now()

	existing, err := u.members.GetByTelegramID(ctx, req.TelegramID)
	if err != nil {
		return Response{}, err
	}

	if !existing.Active {
		return Response{}, domain.ErrMemberInactive
	}

	member, err := u.members.SetRole(ctx, req.TelegramID, req.Role, at)
	if err != nil {
		return Response{}, err
	}

	return Response{Member: member}, nil
}
