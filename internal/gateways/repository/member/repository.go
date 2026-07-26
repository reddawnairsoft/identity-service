package member

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/sql"
)

var _ repository.MemberRepository = (*Repository)(nil)

// Repository stores the roster in PostgreSQL.
type Repository struct {
	queries sql.Querier
}

// NewRepository builds a repository over a connection pool.
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{queries: sql.New(db)}
}

// NewWithQuerier builds a repository over a given query set, whether that set is
// bound to a pool, to a single transaction, or to a stand-in used for testing.
func NewWithQuerier(queries sql.Querier) *Repository {
	return &Repository{queries: queries}
}

// GetByTelegramID looks a member up by Telegram identity.
func (r *Repository) GetByTelegramID(ctx context.Context, telegramID int64) (model.Member, error) {
	row, err := r.queries.GetMemberByTelegramID(ctx, telegramID)
	if err != nil {
		return model.Member{}, translate(err)
	}

	return toDomain(row), nil
}

// GetByCallsign looks a member up by the comparison form of a call sign. Rows
// of members who left carry no call sign, so they never match.
func (r *Repository) GetByCallsign(ctx context.Context, normalized string) (model.Member, error) {
	row, err := r.queries.GetMemberByCallsign(ctx, &normalized)
	if err != nil {
		return model.Member{}, translate(err)
	}

	return toDomain(row), nil
}

// List returns the members matching the filter.
func (r *Repository) List(ctx context.Context, filter repository.MemberFilter) ([]model.Member, error) {
	rows, err := r.queries.ListMembers(ctx, toListParams(filter))
	if err != nil {
		return nil, translate(err)
	}

	members := make([]model.Member, 0, len(rows))
	for i := range rows {
		members = append(members, toDomain(rows[i]))
	}

	return members, nil
}

// Insert writes a member who is not on the roster yet.
func (r *Repository) Insert(ctx context.Context, member model.Member, at time.Time) (model.Member, error) {
	row, err := r.queries.InsertMember(ctx, toInsertParams(member, at))
	if err != nil {
		return model.Member{}, translate(err)
	}

	return toDomain(row), nil
}

// Reactivate brings back a member who left. The access level and the exemption
// are left as they were, because returning restores standing rather than
// granting it.
func (r *Repository) Reactivate(
	ctx context.Context,
	telegramID int64,
	callsign model.Callsign,
	profile model.Profile,
	at time.Time,
) (model.Member, error) {
	row, err := r.queries.ReactivateMember(ctx, toReactivateParams(telegramID, callsign, profile, at))
	if err != nil {
		return model.Member{}, translate(err)
	}

	return toDomain(row), nil
}

// SetRole changes the access level.
func (r *Repository) SetRole(
	ctx context.Context,
	telegramID int64,
	role model.Role,
	at time.Time,
) (model.Member, error) {
	row, err := r.queries.SetRole(ctx, sql.SetRoleParams{
		TelegramID: telegramID,
		Role:       int16(role),
		UpdatedAt:  at,
	})
	if err != nil {
		return model.Member{}, translate(err)
	}

	return toDomain(row), nil
}

// SetReserved changes exemption from surveys.
func (r *Repository) SetReserved(
	ctx context.Context,
	telegramID int64,
	reserved bool,
	at time.Time,
) (model.Member, error) {
	row, err := r.queries.SetReserved(ctx, sql.SetReservedParams{
		TelegramID: telegramID,
		Reserved:   reserved,
		UpdatedAt:  at,
	})
	if err != nil {
		return model.Member{}, translate(err)
	}

	return toDomain(row), nil
}

// SetCallsign assigns a new call sign. Only an active member holds one, so the
// query matches nothing for anyone who has left.
func (r *Repository) SetCallsign(
	ctx context.Context,
	telegramID int64,
	callsign model.Callsign,
	at time.Time,
) (model.Member, error) {
	columns := splitCallsign(callsign)

	row, err := r.queries.SetCallsign(ctx, sql.SetCallsignParams{
		TelegramID:         telegramID,
		Callsign:           columns.display,
		CallsignNormalized: columns.normalized,
		UpdatedAt:          at,
	})
	if err != nil {
		return model.Member{}, translateGuardedWrite(err)
	}

	return toDomain(row), nil
}

// UpdateProfile refreshes the fields mirrored from the Telegram account.
func (r *Repository) UpdateProfile(
	ctx context.Context,
	telegramID int64,
	profile model.Profile,
	at time.Time,
) (model.Member, error) {
	row, err := r.queries.UpdateProfile(ctx, sql.UpdateProfileParams{
		TelegramID: telegramID,
		FirstName:  profile.FirstName,
		LastName:   profile.LastName,
		Username:   profile.Username,
		UpdatedAt:  at,
	})
	if err != nil {
		return model.Member{}, translate(err)
	}

	return toDomain(row), nil
}

// Deactivate marks a member as gone and releases the call sign held.
func (r *Repository) Deactivate(
	ctx context.Context,
	telegramID int64,
	at time.Time,
) (model.Member, error) {
	row, err := r.queries.DeactivateMember(ctx, sql.DeactivateMemberParams{
		TelegramID:    telegramID,
		DeactivatedAt: &at,
	})
	if err != nil {
		return model.Member{}, translateGuardedWrite(err)
	}

	return toDomain(row), nil
}

// DeactivateAll empties the roster, releasing every call sign, and reports how
// many members it touched. The owner named in trusted configuration is kept.
func (r *Repository) DeactivateAll(ctx context.Context, creatorID int64, at time.Time) (int64, error) {
	count, err := r.queries.DeactivateAllMembers(ctx, sql.DeactivateAllMembersParams{
		StampedAt: &at,
		CreatorID: creatorID,
	})
	if err != nil {
		return 0, translate(err)
	}

	return count, nil
}
