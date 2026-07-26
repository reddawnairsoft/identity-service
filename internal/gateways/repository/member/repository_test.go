package member_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	domainrepo "github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/member"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/mocks"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/sql"
)

// testAt is the moment every write in these tests is dated with, so that the
// stamp reaching the query can be compared instead of merely being present.
var testAt = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func storedMember() sql.Member {
	moment := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)
	display, normalized := "Бармалей", "бармалей"

	return sql.Member{
		TelegramID:         42,
		Callsign:           &display,
		CallsignNormalized: &normalized,
		Role:               1,
		Active:             true,
		CreatedAt:          moment,
		UpdatedAt:          moment,
	}
}

func TestGetByTelegramIDReturnsMember(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		GetMemberByTelegramID(gomock.Any(), int64(42)).
		Return(storedMember(), nil)

	got, err := member.NewWithQuerier(querier).GetByTelegramID(context.Background(), 42)

	require.NoError(t, err)
	assert.Equal(t, int64(42), got.TelegramID)
	assert.Equal(t, "Бармалей", got.Callsign.Display())
}

func TestGetByTelegramIDMapsMissingRow(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		GetMemberByTelegramID(gomock.Any(), int64(42)).
		Return(sql.Member{}, pgx.ErrNoRows)

	_, err := member.NewWithQuerier(querier).GetByTelegramID(context.Background(), 42)

	require.ErrorIs(t, err, domainrepo.ErrMemberNotFound)
}

func TestGetByCallsignQueriesNormalizedForm(t *testing.T) {
	t.Parallel()

	normalized := "бармалей"

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		GetMemberByCallsign(gomock.Any(), &normalized).
		Return(storedMember(), nil)

	got, err := member.NewWithQuerier(querier).GetByCallsign(context.Background(), "бармалей")

	require.NoError(t, err)
	assert.Equal(t, "бармалей", got.Callsign.Normalized())
}

func TestListPassesFiltersAndMapsRows(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		ListMembers(gomock.Any(), gomock.Cond(func(params sql.ListMembersParams) bool {
			return params.ExcludeCreator && params.CreatorID == 7 && params.Role == nil
		})).
		Return([]sql.Member{storedMember()}, nil)

	got, err := member.NewWithQuerier(querier).List(context.Background(), domainrepo.MemberFilter{
		ExcludeCreator: true,
		CreatorID:      7,
	})

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, int64(42), got[0].TelegramID)
}

func TestListReturnsEmptySliceWhenNothingMatches(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().ListMembers(gomock.Any(), gomock.Any()).Return(nil, nil)

	got, err := member.NewWithQuerier(querier).List(context.Background(), domainrepo.MemberFilter{})

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestInsertWritesBothCallsignFormsAndOneStamp(t *testing.T) {
	t.Parallel()

	callsign, err := model.NewCallsign("Барс")
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		InsertMember(gomock.Any(), gomock.Cond(func(params sql.InsertMemberParams) bool {
			return params.TelegramID == 42 &&
				params.Callsign != nil && *params.Callsign == "Барс" &&
				params.CallsignNormalized != nil && *params.CallsignNormalized == "барс" &&
				params.CreatedAt.Equal(testAt)
		})).
		Return(storedMember(), nil)

	_, err = member.NewWithQuerier(querier).Insert(context.Background(), model.Member{
		TelegramID: 42,
		Callsign:   callsign,
		Role:       model.RoleUser,
	}, testAt)

	require.NoError(t, err)
}

func TestInsertMapsCallsignConflict(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		InsertMember(gomock.Any(), gomock.Any()).
		Return(sql.Member{}, &pgconn.PgError{
			Code:           pgerrcode.UniqueViolation,
			ConstraintName: "members_callsign_normalized_key",
		})

	_, err := member.NewWithQuerier(querier).
		Insert(context.Background(), model.Member{TelegramID: 42}, testAt)

	require.ErrorIs(t, err, domainrepo.ErrCallsignTaken)
}

func TestSetRolePassesRoleThrough(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		SetRole(gomock.Any(), gomock.Cond(func(params sql.SetRoleParams) bool {
			return params.TelegramID == 42 && params.Role == int16(model.RoleAdmin) &&
				params.UpdatedAt.Equal(testAt)
		})).
		Return(storedMember(), nil)

	_, err := member.NewWithQuerier(querier).SetRole(context.Background(), 42, model.RoleAdmin, testAt)

	require.NoError(t, err)
}

func TestSetReservedPassesFlag(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		SetReserved(gomock.Any(), gomock.Cond(func(params sql.SetReservedParams) bool {
			return params.TelegramID == 42 && params.Reserved && params.UpdatedAt.Equal(testAt)
		})).
		Return(storedMember(), nil)

	_, err := member.NewWithQuerier(querier).SetReserved(context.Background(), 42, true, testAt)

	require.NoError(t, err)
}

func TestSetCallsignWritesBothForms(t *testing.T) {
	t.Parallel()

	callsign, err := model.NewCallsign("Барс")
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		SetCallsign(gomock.Any(), gomock.Cond(func(params sql.SetCallsignParams) bool {
			return params.Callsign != nil && *params.Callsign == "Барс" &&
				params.CallsignNormalized != nil && *params.CallsignNormalized == "барс" &&
				params.UpdatedAt.Equal(testAt)
		})).
		Return(storedMember(), nil)

	_, err = member.NewWithQuerier(querier).SetCallsign(context.Background(), 42, callsign, testAt)

	require.NoError(t, err)
}

func TestUpdateProfilePassesFields(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		UpdateProfile(gomock.Any(), gomock.Cond(func(params sql.UpdateProfileParams) bool {
			return params.FirstName == "Иван" && params.Username == "ivan" &&
				params.UpdatedAt.Equal(testAt)
		})).
		Return(storedMember(), nil)

	_, err := member.NewWithQuerier(querier).UpdateProfile(context.Background(), 42, model.Profile{
		FirstName: "Иван",
		Username:  "ivan",
	}, testAt)

	require.NoError(t, err)
}

func TestDeactivateClearsBothCallsignColumns(t *testing.T) {
	t.Parallel()

	cleared := storedMember()
	cleared.Active = false
	cleared.Callsign = nil
	cleared.CallsignNormalized = nil

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		DeactivateMember(gomock.Any(), gomock.Cond(func(params sql.DeactivateMemberParams) bool {
			return params.TelegramID == 42 &&
				params.DeactivatedAt != nil && params.DeactivatedAt.Equal(testAt)
		})).
		Return(cleared, nil)

	got, err := member.NewWithQuerier(querier).Deactivate(context.Background(), 42, testAt)

	require.NoError(t, err)
	assert.True(t, got.Callsign.IsZero())
	assert.False(t, got.Active)
}

func TestDeactivateReportsOvertakenDecision(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		DeactivateMember(gomock.Any(), gomock.Any()).
		Return(sql.Member{}, pgx.ErrNoRows)

	_, err := member.NewWithQuerier(querier).Deactivate(context.Background(), 42, testAt)

	require.ErrorIs(t, err, domainrepo.ErrMemberStateChanged)
	require.NotErrorIs(t, err, domainrepo.ErrMemberNotFound)
}

func TestSetCallsignReportsOvertakenDecision(t *testing.T) {
	t.Parallel()

	callsign, err := model.NewCallsign("Барс")
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		SetCallsign(gomock.Any(), gomock.Any()).
		Return(sql.Member{}, pgx.ErrNoRows)

	_, err = member.NewWithQuerier(querier).SetCallsign(context.Background(), 42, callsign, testAt)

	require.ErrorIs(t, err, domainrepo.ErrMemberStateChanged)
	require.NotErrorIs(t, err, domainrepo.ErrMemberNotFound)
}

func TestGuardedWriteStillMapsCallsignConflict(t *testing.T) {
	t.Parallel()

	callsign, err := model.NewCallsign("Барс")
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		SetCallsign(gomock.Any(), gomock.Any()).
		Return(sql.Member{}, &pgconn.PgError{
			Code:           pgerrcode.UniqueViolation,
			ConstraintName: "members_callsign_normalized_key",
		})

	_, err = member.NewWithQuerier(querier).SetCallsign(context.Background(), 42, callsign, testAt)

	require.ErrorIs(t, err, domainrepo.ErrCallsignTaken)
}

func TestDeactivateAllSparesOwnerAndReturnsCount(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		DeactivateAllMembers(gomock.Any(), gomock.Cond(func(params sql.DeactivateAllMembersParams) bool {
			return params.CreatorID == 7 && params.StampedAt != nil && params.StampedAt.Equal(testAt)
		})).
		Return(int64(3), nil)

	count, err := member.NewWithQuerier(querier).DeactivateAll(context.Background(), 7, testAt)

	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestReactivateWritesCallsignAndStamp(t *testing.T) {
	t.Parallel()

	callsign, err := model.NewCallsign("Барс")
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		ReactivateMember(gomock.Any(), gomock.Cond(func(params sql.ReactivateMemberParams) bool {
			return params.TelegramID == 42 &&
				params.Callsign != nil && *params.Callsign == "Барс" &&
				params.CallsignNormalized != nil && *params.CallsignNormalized == "барс" &&
				params.FirstName == "Иван" && params.Username == "ivan" &&
				params.UpdatedAt.Equal(testAt)
		})).
		Return(storedMember(), nil)

	_, err = member.NewWithQuerier(querier).Reactivate(context.Background(), 42, callsign, model.Profile{
		FirstName: "Иван",
		Username:  "ivan",
	}, testAt)

	require.NoError(t, err)
}

func TestReactivateReportsMissingRow(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		ReactivateMember(gomock.Any(), gomock.Any()).
		Return(sql.Member{}, pgx.ErrNoRows)

	_, err := member.NewWithQuerier(querier).
		Reactivate(context.Background(), 42, model.Callsign{}, model.Profile{}, testAt)

	require.ErrorIs(t, err, domainrepo.ErrMemberNotFound)
}

func TestInsertReportsOvertakenDecisionOnIdentityConflict(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	querier := mocks.NewMockQuerier(ctrl)
	querier.EXPECT().
		InsertMember(gomock.Any(), gomock.Any()).
		Return(sql.Member{}, &pgconn.PgError{
			Code:           pgerrcode.UniqueViolation,
			ConstraintName: "members_pkey",
		})

	_, err := member.NewWithQuerier(querier).
		Insert(context.Background(), model.Member{TelegramID: 42}, testAt)

	require.ErrorIs(t, err, domainrepo.ErrMemberStateChanged)
	require.NotErrorIs(t, err, domainrepo.ErrCallsignTaken)
}
