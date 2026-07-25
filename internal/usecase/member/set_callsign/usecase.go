package set_callsign

import (
	"context"
	"errors"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase assigns a new call sign.
type Usecase struct {
	members repository.MemberRepository
}

// NewUsecase builds the renaming over the roster.
func NewUsecase(members repository.MemberRepository) *Usecase {
	return &Usecase{members: members}
}

// Execute assigns the call sign. Input that cannot serve as one is refused
// before the roster is touched, and only an active member holds a call sign at
// all. The shown form is rewritten even when the comparison form stays the same,
// because letter case is part of what a call sign looks like. A call sign
// already held elsewhere is rejected by the uniqueness of its comparison form,
// which is a property of the whole roster and cannot be decided from a single
// member.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	callsign, err := model.NewCallsign(req.Callsign)
	if err != nil {
		return Response{}, err
	}

	at := time.Now()

	existing, err := u.members.GetByTelegramID(ctx, req.TelegramID)
	if err != nil {
		return Response{}, err
	}

	if err := existing.EnsureActive(); err != nil {
		return Response{}, err
	}

	member, err := u.members.SetCallsign(ctx, req.TelegramID, callsign, at)
	if errors.Is(err, repository.ErrMemberStateChanged) {
		return Response{}, u.explain(ctx, req.TelegramID)
	}

	if err != nil {
		return Response{}, err
	}

	return Response{Member: member}, nil
}

// explain names what stands in the way after the decision was overtaken. A
// member who is gone by now holds no call sign at all, which the request cannot
// overcome by being repeated; anything else is a genuine clash.
func (u *Usecase) explain(ctx context.Context, telegramID int64) error {
	existing, err := u.members.GetByTelegramID(ctx, telegramID)
	if err != nil {
		return err
	}

	if err := existing.EnsureActive(); err != nil {
		return err
	}

	return repository.ErrMemberStateChanged
}
