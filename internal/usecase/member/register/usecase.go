package register

import (
	"context"
	"errors"
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
)

// Usecase registers a participant or brings back one who left. Full control is
// rooted in trusted configuration, so the identity named there always ends up
// holding it.
type Usecase struct {
	tx        repository.TxManager
	creatorID int64
}

// NewUsecase builds the registration, carrying the owner identity taken from
// trusted configuration.
func NewUsecase(tx repository.TxManager, creatorID int64) *Usecase {
	return &Usecase{tx: tx, creatorID: creatorID}
}

// Execute stores the registration. Reconciling the owner's level and writing the
// registration itself are two statements that mean one thing, so they run
// together or not at all: a failure partway must not leave a level granted
// against a registration that never landed.
func (u *Usecase) Execute(ctx context.Context, req Request) (Response, error) {
	callsign, err := model.NewCallsign(req.Callsign)
	if err != nil {
		return Response{}, err
	}

	at := time.Now()

	var stored model.Member

	err = u.tx.Atomic(ctx, func(members repository.MemberRepository) error {
		var err error

		stored, err = u.apply(ctx, members, req, callsign, at)

		return err
	})
	if err != nil {
		return Response{}, err
	}

	return Response{Member: stored}, nil
}

// apply reads the current state and writes what it calls for.
func (u *Usecase) apply(
	ctx context.Context,
	members repository.MemberRepository,
	req Request,
	callsign model.Callsign,
	at time.Time,
) (model.Member, error) {
	existing, err := members.GetByTelegramID(ctx, req.TelegramID)
	if err != nil && !errors.Is(err, repository.ErrMemberNotFound) {
		return model.Member{}, err
	}

	known := err == nil

	// A stored row of the identity named in trusted configuration must carry full
	// control. Reconciling it before the write means every registration that
	// succeeds leaves the level correct, whichever form the write takes; a
	// brand-new row gets the level on insert instead. A registration that is
	// refused writes nothing at all, this reconciliation included.
	if known && req.TelegramID == u.creatorID && existing.Role != model.RoleCreator {
		existing, err = members.SetRole(ctx, req.TelegramID, model.RoleCreator, at)
		if err != nil {
			return model.Member{}, err
		}
	}

	return u.store(ctx, members, req, callsign, existing, known, at)
}

// store writes the registration in the form the current state calls for. An
// active member keeps the call sign held: registering again refreshes the
// profile, and a different call sign is refused because renaming is a separate
// act. Everyone else is written anew, which also brings back whoever had left.
// A call sign already held elsewhere is rejected by the uniqueness of its
// comparison form, which is a property of the whole roster and cannot be decided
// from a single member.
func (u *Usecase) store(
	ctx context.Context,
	members repository.MemberRepository,
	req Request,
	callsign model.Callsign,
	existing model.Member,
	known bool,
	at time.Time,
) (model.Member, error) {
	if known && existing.Active {
		if existing.Callsign.Normalized() != callsign.Normalized() {
			return model.Member{}, ErrCallsignChangeNotAllowed
		}

		return members.UpdateProfile(ctx, req.TelegramID, profileOf(req), at)
	}

	// A row that exists is brought back, which is how the level and the exemption
	// it already holds survive; a row that does not exist is written from scratch,
	// and only there is a level assigned at all.
	if known {
		return members.Reactivate(ctx, req.TelegramID, callsign, profileOf(req), at)
	}

	return members.Insert(ctx, model.Member{
		TelegramID: req.TelegramID,
		Callsign:   callsign,
		Role:       u.roleFor(req.TelegramID),
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		Username:   req.Username,
	}, at)
}

// profileOf reads the fields mirrored from the Telegram account out of a request.
func profileOf(req Request) model.Profile {
	return model.Profile{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Username:  req.Username,
	}
}

// roleFor decides the access level a brand-new row starts from: the base level,
// unless the row belongs to the owner named in trusted configuration.
func (u *Usecase) roleFor(telegramID int64) model.Role {
	if telegramID == u.creatorID {
		return model.RoleCreator
	}

	return model.RoleUser
}
