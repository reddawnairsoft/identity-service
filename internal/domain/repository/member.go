package repository

import (
	"context"
	"time"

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

// MemberRepository stores the roster. Every write is dated with the moment it
// belongs to, which is decided above this layer.
type MemberRepository interface {
	// Insert writes a member who is not on the roster yet.
	Insert(ctx context.Context, member model.Member, at time.Time) (model.Member, error)
	// Reactivate brings back a member who left. It takes only what it writes: the
	// access level and the exemption are absent because coming back restores
	// standing rather than granting it, and what is not passed cannot be rewritten.
	Reactivate(
		ctx context.Context,
		telegramID int64,
		callsign model.Callsign,
		profile model.Profile,
		at time.Time,
	) (model.Member, error)
	// GetByTelegramID looks a member up by Telegram identity.
	GetByTelegramID(ctx context.Context, telegramID int64) (model.Member, error)
	// GetByCallsign looks a member up by the comparison form of a call sign.
	GetByCallsign(ctx context.Context, normalized string) (model.Member, error)
	// List returns the members matching the filter.
	List(ctx context.Context, filter MemberFilter) ([]model.Member, error)
	// SetRole changes the access level.
	SetRole(ctx context.Context, telegramID int64, role model.Role, at time.Time) (model.Member, error)
	// SetReserved changes exemption from surveys.
	SetReserved(ctx context.Context, telegramID int64, reserved bool, at time.Time) (model.Member, error)
	// SetCallsign assigns a new call sign to an active member.
	SetCallsign(ctx context.Context, telegramID int64, callsign model.Callsign, at time.Time) (model.Member, error)
	// UpdateProfile refreshes the fields mirrored from the Telegram account.
	UpdateProfile(ctx context.Context, telegramID int64, profile model.Profile, at time.Time) (model.Member, error)
	// Deactivate marks a member as gone and releases the call sign held.
	Deactivate(ctx context.Context, telegramID int64, at time.Time) (model.Member, error)
	// DeactivateAll empties the roster except the owner named in trusted
	// configuration, releasing every call sign, and reports how many members it
	// touched.
	DeactivateAll(ctx context.Context, creatorID int64, at time.Time) (int64, error)
}
