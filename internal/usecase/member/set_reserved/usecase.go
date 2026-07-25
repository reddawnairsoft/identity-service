package set_reserved

import (
	"context"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase changes exemption from surveys.
type Usecase struct {
	members repository.MemberRepository
}

// NewUsecase builds the exemption change over the roster.
func NewUsecase(members repository.MemberRepository) *Usecase {
	return &Usecase{members: members}
}

// Execute applies the exemption. Someone who has left takes no part in surveys
// at all, so exempting them carries no meaning.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	at := time.Now()

	existing, err := u.members.GetByTelegramID(ctx, req.TelegramID)
	if err != nil {
		return Response{}, err
	}

	if !existing.Active {
		return Response{}, domain.ErrMemberInactive
	}

	member, err := u.members.SetReserved(ctx, req.TelegramID, req.Reserved, at)
	if err != nil {
		return Response{}, err
	}

	return Response{Member: member}, nil
}
