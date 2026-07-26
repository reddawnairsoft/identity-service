package member

import (
	"time"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/sql"
)

// toDomain rebuilds a member from a stored row. Both call sign forms are
// restored as they were written: a value accepted once stays readable even if
// the rules for new call signs tighten later.
func toDomain(row sql.Member) model.Member {
	member := model.Member{
		TelegramID:     row.TelegramID,
		Role:           model.Role(row.Role),
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		Username:       row.Username,
		Active:         row.Active,
		Reserved:       row.Reserved,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		DeactivatedAt:  row.DeactivatedAt,
		QualifiedUntil: row.QualifiedUntil,
	}

	if row.Callsign != nil && row.CallsignNormalized != nil {
		member.Callsign = model.RestoreCallsign(*row.Callsign, *row.CallsignNormalized)
	}

	return member
}

// callsignColumns is how a call sign lands in storage: the form shown to people
// and the form uniqueness is decided on. Both hold nothing once a call sign is
// released, which is the state the schema requires of everyone who has left.
type callsignColumns struct {
	display    *string
	normalized *string
}

// splitCallsign prepares a call sign for storage.
func splitCallsign(callsign model.Callsign) callsignColumns {
	if callsign.IsZero() {
		return callsignColumns{}
	}

	shown := callsign.Display()
	compared := callsign.Normalized()

	return callsignColumns{display: &shown, normalized: &compared}
}

// toInsertParams prepares a first registration. One timestamp fills both
// created_at and updated_at, so on insert they cannot drift apart.
func toInsertParams(member model.Member, at time.Time) sql.InsertMemberParams {
	columns := splitCallsign(member.Callsign)

	return sql.InsertMemberParams{
		TelegramID:         member.TelegramID,
		Callsign:           columns.display,
		CallsignNormalized: columns.normalized,
		Role:               int16(member.Role),
		FirstName:          member.FirstName,
		LastName:           member.LastName,
		Username:           member.Username,
		CreatedAt:          at,
	}
}

// toReactivateParams prepares a return to the roster. The access level and the
// exemption are not among the arguments, so the columns holding them cannot be
// rewritten here.
func toReactivateParams(
	telegramID int64,
	callsign model.Callsign,
	profile model.Profile,
	at time.Time,
) sql.ReactivateMemberParams {
	columns := splitCallsign(callsign)

	return sql.ReactivateMemberParams{
		TelegramID:         telegramID,
		Callsign:           columns.display,
		CallsignNormalized: columns.normalized,
		FirstName:          profile.FirstName,
		LastName:           profile.LastName,
		Username:           profile.Username,
		UpdatedAt:          at,
	}
}

// toListParams narrows a listing. An unset filter stays empty and the query
// leaves that dimension alone.
func toListParams(filter repository.MemberFilter) sql.ListMembersParams {
	params := sql.ListMembersParams{
		Active:         filter.Active,
		Reserved:       filter.Reserved,
		ExcludeCreator: filter.ExcludeCreator,
		CreatorID:      filter.CreatorID,
	}

	if filter.Role != nil {
		role := int16(*filter.Role)
		params.Role = &role
	}

	return params
}
