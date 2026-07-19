package repository

import (
	"context"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
)

//go:generate mockgen -source=member.go -destination=mock/member.go -package=mock

// MemberFilter narrows a member listing. A nil field leaves that dimension
// unrestricted.
type MemberFilter struct {
	Role           *model.Role
	Active         *bool
	Reserved       *bool
	ExcludeCreator bool
	CreatorID      int64
}

// MemberRepository stores the roster.
type MemberRepository interface {
	// Upsert registers a member or reactivates an existing one, leaving role and
	// reservation as they were.
	Upsert(ctx context.Context, member model.Member) (model.Member, error)
	// GetByTelegramID looks a member up by Telegram identity.
	GetByTelegramID(ctx context.Context, telegramID int64) (model.Member, error)
	// GetByCallsign looks a member up by the comparison form of a call sign.
	GetByCallsign(ctx context.Context, normalized string) (model.Member, error)
	// List returns the members matching the filter.
	List(ctx context.Context, filter MemberFilter) ([]model.Member, error)
	// SetRole changes the access level.
	SetRole(ctx context.Context, telegramID int64, role model.Role) (model.Member, error)
	// SetReserved changes exemption from surveys.
	SetReserved(ctx context.Context, telegramID int64, reserved bool) (model.Member, error)
	// SetCallsign assigns a new call sign to an active member.
	SetCallsign(ctx context.Context, telegramID int64, callsign model.Callsign) (model.Member, error)
	// UpdateProfile refreshes the fields mirrored from the Telegram account.
	UpdateProfile(ctx context.Context, telegramID int64, profile model.Profile) (model.Member, error)
	// Deactivate marks a member as gone and releases the call sign held.
	Deactivate(ctx context.Context, telegramID int64) (model.Member, error)
	// DeactivateAll empties the roster, releasing every call sign, and reports how
	// many members it touched.
	DeactivateAll(ctx context.Context, excludeCreator bool, creatorID int64) (int64, error)
}
