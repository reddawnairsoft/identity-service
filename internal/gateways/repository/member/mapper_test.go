package member

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/domain/repository"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/sql"
)

func TestToDomainCarriesBothCallsignForms(t *testing.T) {
	t.Parallel()

	moment := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)
	display, normalized := "Бармалей", "бармалей"

	got := toDomain(sql.Member{
		TelegramID:         42,
		Callsign:           &display,
		CallsignNormalized: &normalized,
		Role:               2,
		FirstName:          "Иван",
		Active:             true,
		CreatedAt:          moment,
		UpdatedAt:          moment,
	})

	assert.Equal(t, int64(42), got.TelegramID)
	assert.Equal(t, "Бармалей", got.Callsign.Display())
	assert.Equal(t, "бармалей", got.Callsign.Normalized())
	assert.Equal(t, model.RoleAdmin, got.Role)
	assert.Equal(t, "Иван", got.FirstName)
	assert.True(t, got.Active)
}

func TestToDomainTreatsMissingCallsignAsReleased(t *testing.T) {
	t.Parallel()

	got := toDomain(sql.Member{TelegramID: 42, Active: false})

	assert.True(t, got.Callsign.IsZero())
}

func TestToInsertParamsSplitsCallsign(t *testing.T) {
	t.Parallel()

	callsign, err := model.NewCallsign("Барс")
	require.NoError(t, err)

	moment := time.Date(2026, 7, 19, 12, 0, 0, 0, time.UTC)

	params := toInsertParams(model.Member{
		TelegramID: 42,
		Callsign:   callsign,
		Role:       model.RoleUser,
	}, moment)

	require.NotNil(t, params.Callsign)
	require.NotNil(t, params.CallsignNormalized)
	assert.Equal(t, "Барс", *params.Callsign)
	assert.Equal(t, "барс", *params.CallsignNormalized)
	assert.Equal(t, int16(1), params.Role)
	assert.Equal(t, moment, params.CreatedAt)
}

func TestToInsertParamsLeavesReleasedCallsignEmpty(t *testing.T) {
	t.Parallel()

	params := toInsertParams(model.Member{TelegramID: 42}, time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC))

	assert.Nil(t, params.Callsign)
	assert.Nil(t, params.CallsignNormalized)
}

func TestToListParamsPassesFiltersThrough(t *testing.T) {
	t.Parallel()

	role := model.RoleAdmin
	active := true

	params := toListParams(repository.MemberFilter{
		Role:           &role,
		Active:         &active,
		ExcludeCreator: true,
		CreatorID:      7,
	})

	require.NotNil(t, params.Role)
	assert.Equal(t, int16(2), *params.Role)
	require.NotNil(t, params.Active)
	assert.True(t, *params.Active)
	assert.Nil(t, params.Reserved)
	assert.True(t, params.ExcludeCreator)
	assert.Equal(t, int64(7), params.CreatorID)
}

func TestToListParamsLeavesUnsetFiltersEmpty(t *testing.T) {
	t.Parallel()

	params := toListParams(repository.MemberFilter{})

	assert.Nil(t, params.Role)
	assert.Nil(t, params.Active)
	assert.Nil(t, params.Reserved)
	assert.False(t, params.ExcludeCreator)
}

func TestToReactivateParamsCarriesCallsignProfileAndStamp(t *testing.T) {
	t.Parallel()

	moment := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

	callsign, err := model.NewCallsign("Барс")
	require.NoError(t, err)

	params := toReactivateParams(42, callsign, model.Profile{
		FirstName: "Иван",
		LastName:  "Петров",
		Username:  "ivan",
	}, moment)

	assert.Equal(t, int64(42), params.TelegramID)
	require.NotNil(t, params.Callsign)
	require.NotNil(t, params.CallsignNormalized)
	assert.Equal(t, "Барс", *params.Callsign)
	assert.Equal(t, "барс", *params.CallsignNormalized)
	assert.Equal(t, "Иван", params.FirstName)
	assert.Equal(t, "Петров", params.LastName)
	assert.Equal(t, "ivan", params.Username)
	assert.True(t, params.UpdatedAt.Equal(moment))
}
